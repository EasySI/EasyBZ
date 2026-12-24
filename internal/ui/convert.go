package ui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/imageconv"
	"github.com/EasySI/EasyBZ/internal/media"
	"github.com/EasySI/EasyBZ/internal/video"
)

// imageConvResult is delivered by the background converter to the UI goroutine.
type imageConvResult struct {
	id    int
	path  string
	bytes int64
	err   error
}

// convertPageState owns every transient value of the image-format page.
type convertPageState struct {
	path   string
	infoOK bool
	width  int
	height int
	size   int64
	srcFmt string
	srcErr string

	qualityInit bool
	fmtInit     bool

	running  bool
	jobID    int
	resultCh chan imageConvResult
	outPath  string
	outBytes int64
	errMsg   string
}

// openConvertPage switches to the image-format conversion page.
func (u *UI) openConvertPage() {
	u.ensureConvertEditors()
	u.screen = ScreenImageConv
}

// closeConvertPage returns to the welcome screen. An in-flight conversion keeps
// running; its result arrives on the buffered channel and is drained next frame.
func (u *UI) closeConvertPage() {
	u.screen = ScreenWelcome
}

func (u *UI) ensureConvertEditors() {
	v := &u.conv
	if v.resultCh == nil {
		v.resultCh = make(chan imageConvResult, 1)
	}
	if !v.qualityInit {
		u.ed("conv.quality").SetText("90")
		v.qualityInit = true
	}
	if !v.fmtInit {
		u.setSel("conv.fmt", 0)
		v.fmtInit = true
	}
	if i := u.sel("conv.fmt"); i < 0 || i >= len(imageconv.Formats) {
		u.setSel("conv.fmt", 0)
	}
}

func (u *UI) pickConvertImage() {
	start := ""
	if u.conv.path != "" {
		start = filepath.Dir(u.conv.path)
	}
	u.openBrowseFile(start, media.Extensions, u.selectConvertImage)
}

func (u *UI) selectConvertImage(path string) {
	if path == "" {
		return
	}
	u.ensureConvertEditors()
	v := &u.conv
	v.path = path
	v.outPath = ""
	v.outBytes = 0
	v.errMsg = ""
	v.srcErr = ""

	if w, h, err := media.Config(path); err != nil {
		v.infoOK = false
		v.srcErr = err.Error()
	} else {
		v.infoOK = true
		v.width, v.height = w, h
	}
	v.size = 0
	if st, err := os.Stat(path); err == nil {
		v.size = st.Size()
	}
	v.srcFmt = imageconv.FormatName(path)

	u.ed("conv.outdir").SetText(filepath.Dir(path))
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	u.ed("conv.name").SetText(name)

	// Default to a different format: PNG sources become JPEG, everything else
	// becomes PNG (the most interoperable choice).
	idx := 0
	if f, ok := imageconv.FormatByExt(filepath.Ext(path)); ok && f.Ext == "png" {
		idx = 1
	}
	u.setSel("conv.fmt", idx)
}

func (u *UI) convertOutDir() string {
	return strings.TrimSpace(u.ed("conv.outdir").Text())
}

// convertBaseName returns the file name without a known image extension, so a
// user typing "photo.png" does not end up with "photo.png.jpg".
func (u *UI) convertBaseName() string {
	name := strings.TrimSpace(u.ed("conv.name").Text())
	if name == "" {
		return ""
	}
	if ext := filepath.Ext(name); ext != "" {
		if _, ok := imageconv.FormatByExt(ext); ok {
			name = strings.TrimSuffix(name, ext)
		}
	}
	// Keep the result inside the chosen directory: drop any path separators the
	// user may have typed.
	name = filepath.Base(name)
	if name == "." || name == ".." {
		return ""
	}
	return strings.TrimSpace(name)
}

func (u *UI) convertFormat() imageconv.Format {
	return u.selectedFormat("conv.fmt")
}

// selectedFormat resolves the format chip index stored under key.
func (u *UI) selectedFormat(key string) imageconv.Format {
	i := u.sel(key)
	if i < 0 || i >= len(imageconv.Formats) {
		i = 0
	}
	return imageconv.Formats[i]
}

func (u *UI) convertQuality() (int, error) {
	if !imageconv.NeedsQuality(u.convertFormat().Ext) {
		return 0, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(u.ed("conv.quality").Text()))
	if err != nil || n < 1 || n > 100 {
		return 0, fmt.Errorf("质量需为 1–100 的整数")
	}
	return n, nil
}

// convertTargetPath is the destination shown to the user before conversion.
func (u *UI) convertTargetPath() string {
	dir := u.convertOutDir()
	name := u.convertBaseName()
	if dir == "" || name == "" {
		return ""
	}
	return filepath.Join(dir, name+"."+u.convertFormat().Ext)
}

func (u *UI) startImageConvert() {
	v := &u.conv
	if v.running {
		return
	}
	if !v.infoOK {
		u.notify(noticeAmber, "alert", "请先选择一张图片")
		return
	}
	dst := u.convertTargetPath()
	if dst == "" {
		u.notify(noticeAmber, "alert", "请填写输出目录和文件名")
		return
	}
	quality, err := u.convertQuality()
	if err != nil {
		u.notify(noticeAmber, "alert", err.Error())
		return
	}
	if err := ensureDir(filepath.Dir(dst)); err != nil {
		u.report("创建输出目录", err)
		return
	}
	dst = uniqueImagePath(dst)

	ffmpeg := ""
	if u.convertFormat().Ext == "webp" {
		if tools, err := video.Detect(); err == nil {
			ffmpeg = tools.FFmpeg
		}
	}

	v.running = true
	v.jobID++
	seq := v.jobID
	v.errMsg = ""
	v.outPath = ""
	v.outBytes = 0
	ch := v.resultCh
	input := v.path
	format := u.convertFormat().Ext

	go func() {
		res, err := imageconv.Convert(imageconv.Options{
			Input: input, Output: dst, Format: format, Quality: quality, FFmpeg: ffmpeg,
		})
		ch <- imageConvResult{id: seq, path: res.Path, bytes: res.Bytes, err: err}
		if u.onDecoded != nil {
			u.onDecoded()
		}
	}()
}

// drainImageConv folds background conversion results into UI state. It runs on
// the UI goroutine at the top of every frame.
func (u *UI) drainImageConv() {
	v := &u.conv
	if v.resultCh == nil {
		return
	}
	for {
		select {
		case r := <-v.resultCh:
			if r.id != v.jobID {
				continue
			}
			v.running = false
			if r.err != nil {
				v.errMsg = r.err.Error()
				u.report("图片格式转换", r.err)
				continue
			}
			v.outPath = r.path
			v.outBytes = r.bytes
			u.notify(noticeGreen, "check", "转换完成："+filepath.Base(r.path))
		default:
			return
		}
	}
}

// ---------- layout ----------

func (u *UI) convertPage(gtx layout.Context) layout.Dimensions {
	u.ensureConvertEditors()
	title := "图片格式转换"
	if u.conv.path != "" {
		title = filepath.Base(u.conv.path)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		rigid(u.titleBar(title, "")),
		rigid(u.menuBar()),
		flexed(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(14), Bottom: unit.Dp(14), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						flexed(u.convertPreview()),
						gapW(14),
						rigid(convertFixedWidth(gtx, 344, u.convertRightPanel())),
					)
				})
		}),
	)
}

func convertFixedWidth(gtx layout.Context, dp unit.Dp, w layout.Widget) layout.Widget {
	px := gtx.Dp(dp)
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = px
		gtx.Constraints.Max.X = px
		return w(gtx)
	}
}

func (u *UI) convertPreview() layout.Widget {
	return u.card(0, 0, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		if size.X <= 0 || size.Y <= 0 {
			return layout.Dimensions{Size: size}
		}
		dst := image.Rect(0, 0, size.X, size.Y)
		defer clip.UniformRRect(dst, gtx.Dp(10)).Push(gtx.Ops).Pop()
		paint.FillShape(gtx.Ops, c(0x0a0f1d), clip.Rect(dst).Op())

		v := &u.conv
		if v.path != "" {
			if img, ok := u.imageOp(v.path); ok {
				sceneContain(gtx, img, dst)
				return layout.Dimensions{Size: size}
			}
		}
		ck := u.clk("conv.stage")
		if u.clicked(gtx, ck) {
			u.pickConvertImage()
		}
		msg, sub := "点击选择图片", "支持 JPEG / PNG / GIF / BMP / TIFF / WebP"
		if v.path != "" {
			msg, sub = "正在载入预览…", ""
		}
		return ck.Layout(gtx, u.convertPrompt("image", msg, sub))
	})
}

// convertPrompt centres an icon tile, a title and an optional note inside the
// preview stage.
func (u *UI) convertPrompt(iconName, msg, sub string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = gtx.Constraints.Max
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return u.box(boxStyle{minW: 64, minH: 64, radius: 32,
						bg: withA(u.pal.White, 0x14), midX: true},
						u.icon(iconName, 26, withA(u.pal.White, 0xd0)))(gtx)
				}),
				gapH(12),
				rigid(u.text(14, font.SemiBold, withA(u.pal.White, 0xd8), msg)),
				gapH(5),
				rigid(func(gtx layout.Context) layout.Dimensions {
					if sub == "" {
						return layout.Dimensions{}
					}
					return u.limitWidth(unit.Dp(420), u.textTrunc(10.5, font.Normal, withA(u.pal.White, 0x80), sub, 2))(gtx)
				}),
			)
		})
	}
}

func (u *UI) convertRightPanel() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		items := []layout.Widget{
			u.convertSourceCard(),
			u.convertSettingsCard(),
			u.convertResultCard(),
		}
		l := u.ls("conv.right")
		return l.Layout(gtx, len(items), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(12)}.Layout(gtx, items[i])
		})
	}
}

func (u *UI) convertSourceCard() layout.Widget {
	v := &u.conv
	pickLabel := "选择图片"
	if v.path != "" {
		pickLabel = "更换图片"
	}
	name, dims, fmtName := "—", "—", "—"
	if v.path != "" {
		name = filepath.Base(v.path)
		fmtName = v.srcFmt
	}
	if v.infoOK {
		dims = fmt.Sprintf("%d × %d", v.width, v.height)
	}
	children := []layout.FlexChild{
		rigid(u.text(13, font.SemiBold, u.pal.Text, "源图片")),
		gapH(10),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				flexed(u.button("conv.pick", pickLabel, "folder", btnSecondary, btnNormal,
					func() { u.pickConvertImage() })),
			)
		}),
		gapH(12),
		rigid(u.videoStatRow("文件名", name)), gapH(5),
		rigid(u.videoStatRow("格式", fmtName)), gapH(5),
		rigid(u.videoStatRow("尺寸", dims)), gapH(5),
		rigid(u.videoStatRow("大小", fmtSize(v.size))),
	}
	if v.srcErr != "" {
		children = append(children, gapH(10),
			rigid(u.notice(noticeAmber, "alert", "无法读取该图片："+v.srcErr)))
	}
	return u.card(14, 14, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (u *UI) convertSettingsCard() layout.Widget {
	v := &u.conv
	f := u.convertFormat()
	children := []layout.FlexChild{
		rigid(u.text(13, font.SemiBold, u.pal.Text, "输出设置")),
		gapH(10),
		rigid(u.field("输出格式", u.formatChips("conv.fmt"))),
	}
	if imageconv.NeedsQuality(f.Ext) {
		children = append(children, gapH(12),
			rigid(u.field("图片质量（1–100）", func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(convertFixedWidth(gtx, 96, u.inputField("conv.quality", "", "1–100"))),
					gapW(8),
					rigid(u.text(11, font.Normal, u.pal.Text3, "数值越大越清晰")),
				)
			})))
	}
	target := u.convertTargetPath()
	if target == "" {
		target = "—"
	}
	children = append(children,
		gapH(12),
		rigid(u.field("输出目录", u.convertDirInput())),
		gapH(12),
		rigid(u.field("文件名", func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				flexed(u.inputField("conv.name", "", "文件名（不含扩展名）")),
				gapW(8),
				rigid(u.text(12, font.Medium, u.pal.Text3, "."+f.Ext)),
			)
		})),
		gapH(10),
		rigid(u.text(10.5, font.Normal, u.pal.Text3, "输出到")),
		gapH(3),
		rigid(u.textTrunc(10.5, font.Normal, u.pal.Text2, target, 3)),
	)
	if f.Ext == "webp" {
		if tools, err := video.Detect(); err != nil || tools.FFmpeg == "" {
			children = append(children, gapH(10),
				rigid(u.notice(noticeAmber, "alert", "输出 WebP 需要安装 ffmpeg，未检测到时请改用其他格式。")))
		}
	}
	btnLabel := "开始转换"
	if v.running {
		btnLabel = "转换中…"
	}
	children = append(children, gapH(14),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				flexed(u.button("conv.start", btnLabel, "save", btnPrimary, btnNormal,
					func() { u.startImageConvert() })),
			)
		}))
	if v.running {
		children = append(children, gapH(10),
			rigid(u.notice(noticeBlue, "info", "正在转换，请稍候…")))
	}
	return u.card(14, 14, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

// convertDirInput renders the output-directory editor with the browse button
// embedded inside the field, flush against its right edge.
func (u *UI) convertDirInput() layout.Widget {
	ed := u.ed("conv.outdir")
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minH: 36, padX: 5, radius: 8, bg: u.pal.Panel,
			border: u.pal.Border2, fillX: true}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				flexed(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(4)}.Layout(gtx,
						func(gtx layout.Context) layout.Dimensions {
							e := material.Editor(u.theme, ed, "输入或选择输出目录")
							e.TextSize = unit.Sp(12.5)
							e.Color = u.pal.Text
							e.HintColor = u.pal.Text3
							e.Font.Typeface = fontFamily
							// Fill the flexed width so an empty editor stays focusable.
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return e.Layout(gtx)
						})
				}),
				rigid(u.iconButton("conv.outbrowse", "folder", 28, u.pal.Text2, func() {
					u.openBrowse(u.convertOutDir(), ModalNone, func(dir string) {
						u.ed("conv.outdir").SetText(dir)
					})
				})),
			)
		})(gtx)
	}
}

// formatChips lays the image output formats out as a 3-column grid of toggle
// chips bound to the int selector stored under key. The grid fits the narrow
// settings column better than a segmented bar.
func (u *UI) formatChips(key string) layout.Widget {
	sel := u.sel(key)
	chip := func(i int) layout.FlexChild {
		f := imageconv.Formats[i]
		on := i == sel
		bg, border, fg := u.pal.Panel2, u.pal.Border, u.pal.Text2
		if on {
			bg, border, fg = u.pal.PrimarySoft, u.pal.Primary, u.pal.Primary
		}
		return flexed(u.clickBox(key+"."+f.Ext,
			boxStyle{minH: 34, padX: 8, radius: 8, bg: bg, border: border, midX: true, fillX: true},
			func() { u.setSel(key, i) },
			u.text(11.5, font.Medium, fg, f.Name)))
	}
	rows := make([]layout.FlexChild, 0, 5)
	for r := 0; r < 2; r++ {
		if r > 0 {
			rows = append(rows, gapH(8))
		}
		cols := make([]layout.FlexChild, 0, 5)
		for c := 0; c < 3; c++ {
			i := r*3 + c
			if c > 0 {
				cols = append(cols, gapW(8))
			}
			if i >= len(imageconv.Formats) {
				cols = append(cols, flexed(func(gtx layout.Context) layout.Dimensions {
					return layout.Dimensions{}
				}))
				continue
			}
			cols = append(cols, chip(i))
		}
		rows = append(rows, rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, cols...)
		}))
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	}
}

func (u *UI) convertResultCard() layout.Widget {
	v := &u.conv
	status := "未选择图片"
	switch {
	case v.running:
		status = "转换中…"
	case v.errMsg != "":
		status = "失败"
	case v.outPath != "":
		status = "已完成"
	case v.infoOK:
		status = "待转换"
	}
	out := v.outPath
	if out == "" {
		out = "—"
	}
	children := []layout.FlexChild{
		rigid(u.text(13, font.SemiBold, u.pal.Text, "转换结果")),
		gapH(8),
		rigid(u.videoStatRow("状态", status)), gapH(5),
		rigid(u.videoStatRow("输出大小", fmtSize(v.outBytes))), gapH(8),
		rigid(u.text(10.5, font.Normal, u.pal.Text3, "输出文件")),
		gapH(3),
		rigid(u.textTrunc(10.5, font.Normal, u.pal.Text2, out, 3)),
	}
	if v.errMsg != "" {
		children = append(children, gapH(10),
			rigid(u.notice(noticeAmber, "alert", v.errMsg)))
	} else if v.outPath != "" {
		children = append(children, gapH(10),
			rigid(u.notice(noticeGreen, "check", "转换完成，可在输出目录查看。")))
	}
	return u.card(14, 14, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

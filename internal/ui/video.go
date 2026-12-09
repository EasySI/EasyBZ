package ui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/config"
	"github.com/EasySI/EasyBZ/internal/imageconv"
	"github.com/EasySI/EasyBZ/internal/video"
)

// videoFile is one extracted image shown in the left-hand list.
type videoFile struct {
	path string
	name string
	at   time.Duration // source timestamp of the sampled frame
}

type videoProbeResult struct {
	seq  int
	path string
	info video.Info
	err  error
}

type videoExtractResult struct {
	seq      int
	interval int
	res      video.Result
	err      error
}

type videoGrabResult struct {
	seq int
	img *image.RGBA
	err error
}

// videoPageState owns every transient value of the video-to-images page.
type videoPageState struct {
	toolChecked bool
	tools       video.Tools
	toolErr     error

	path    string
	info    video.Info
	infoOK  bool
	probing bool
	probeID int
	probeCh chan videoProbeResult

	intervalInit bool
	fmtInit      bool
	outFor       string // video path the output editor was last defaulted for

	running    bool
	runID      int
	cancel     context.CancelFunc
	progress   float32
	done       int
	progressCh chan video.Progress
	extractCh  chan videoExtractResult

	files      []videoFile
	outDir     string
	lastErr    string
	listHidden bool // left output-images panel collapsed

	player     *video.Player
	playing    bool
	pos        time.Duration
	frame      sceneImage
	hasFrame   bool
	frameGen   uint64
	previewW   int
	previewH   int
	previewFPS float64
	grabID     int
	grabCh     chan videoGrabResult
}

func (u *UI) videoEnsureChans() {
	v := &u.vid
	if v.probeCh == nil {
		v.probeCh = make(chan videoProbeResult, 1)
	}
	if v.progressCh == nil {
		v.progressCh = make(chan video.Progress, 8)
	}
	if v.extractCh == nil {
		v.extractCh = make(chan videoExtractResult, 1)
	}
	if v.grabCh == nil {
		v.grabCh = make(chan videoGrabResult, 1)
	}
}

// openVideoPage switches to the video page, detecting ffmpeg on first use.
func (u *UI) openVideoPage() {
	u.stopVideoPlayback()
	u.ensureVideoEditors()
	u.screen = ScreenVideo
	if _, err := u.videoTools(); err != nil {
		u.modal = ModalVideoTools
	}
}

// closeVideoPage stops playback/extraction and returns to the welcome screen.
func (u *UI) closeVideoPage() {
	u.stopVideoPlayback()
	if u.vid.cancel != nil {
		u.vid.cancel()
		u.vid.cancel = nil
	}
	u.vid.running = false
	u.screen = ScreenWelcome
}

// Close releases every background resource. It is called when the window is
// destroyed so no ffmpeg child process outlives the application.
func (u *UI) Close() {
	u.stopVideoPlayback()
	if u.vid.cancel != nil {
		u.vid.cancel()
		u.vid.cancel = nil
	}
}

func (u *UI) videoTools() (video.Tools, error) {
	v := &u.vid
	if !v.toolChecked {
		v.toolChecked = true
		v.tools, v.toolErr = video.Detect()
	}
	return v.tools, v.toolErr
}

func (u *UI) recheckVideoTools() {
	video.ResetDetection()
	u.vid.toolChecked = false
	u.vid.tools, u.vid.toolErr = video.Detect()
	if u.vid.toolErr == nil {
		u.modal = ModalNone
		u.notify(noticeGreen, "check", "已检测到 ffmpeg，可以开始转换")
	} else {
		u.notify(noticeAmber, "alert", "仍未找到 ffmpeg，请安装后重试")
	}
}

func (u *UI) ensureVideoEditors() {
	v := &u.vid
	if !v.intervalInit {
		n := u.cfg.VideoInterval
		if n < 1 {
			n = 5
		}
		u.ed("video.interval").SetText(strconv.Itoa(n))
		v.intervalInit = true
	}
	if !v.fmtInit {
		idx := 0
		if f, ok := imageconv.FormatByExt(u.cfg.VideoFormat); ok {
			for i, x := range imageconv.Formats {
				if x.Ext == f.Ext {
					idx = i
					break
				}
			}
		}
		u.setSel("video.fmt", idx)
		v.fmtInit = true
	}
	if i := u.sel("video.fmt"); i < 0 || i >= len(imageconv.Formats) {
		u.setSel("video.fmt", 0)
	}
}

func (u *UI) videoInterval() (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(u.ed("video.interval").Text()))
	if err != nil || n < 1 {
		return 0, fmt.Errorf("帧间隔需为不小于 1 的整数")
	}
	if n > 100000 {
		return 0, fmt.Errorf("帧间隔过大")
	}
	return n, nil
}

func (u *UI) videoOutRoot() string {
	return strings.TrimSpace(u.ed("video.outdir").Text())
}

// videoDirInput renders the output-root editor with the browse action embedded
// inside the field, flush against its right edge.
func (u *UI) videoDirInput() layout.Widget {
	ed := u.ed("video.outdir")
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
				rigid(u.iconButton("video.outbrowse", "folder", 28, u.pal.Text2, func() {
					u.openBrowse(u.videoOutRoot(), ModalNone, func(dir string) {
						u.ed("video.outdir").SetText(dir)
						u.vid.outFor = u.vid.path
					})
				})),
			)
		})(gtx)
	}
}

// pickVideoFile asks the in-app file browser for a video. It prompts for the
// ffmpeg dependency first so the user knows why conversion needs it.
func (u *UI) pickVideoFile() {
	if _, err := u.videoTools(); err != nil {
		u.modal = ModalVideoTools
		return
	}
	start := ""
	if u.vid.path != "" {
		start = filepath.Dir(u.vid.path)
	}
	u.openBrowseFile(start, video.Extensions, u.selectVideo)
}

func (u *UI) selectVideo(path string) {
	v := &u.vid
	if path == "" {
		return
	}
	u.stopVideoPlayback()
	u.videoEnsureChans()
	v.probeID++
	v.grabID++
	v.probing = true
	v.path = path
	v.info = video.Info{}
	v.infoOK = false
	v.hasFrame = false
	v.frame = sceneImage{}
	v.pos = 0
	v.files = nil
	v.outDir = ""
	v.outFor = ""
	v.lastErr = ""
	seq := v.probeID
	go func() {
		info, err := video.Probe(path)
		v.probeCh <- videoProbeResult{seq: seq, path: path, info: info, err: err}
		if u.onDecoded != nil {
			u.onDecoded()
		}
	}()
}

func (u *UI) applyVideoInfo(r videoProbeResult) {
	v := &u.vid
	v.probing = false
	if r.err != nil {
		v.infoOK = false
		v.info = video.Info{}
		v.lastErr = r.err.Error()
		u.report("读取视频", r.err)
		return
	}
	v.info = r.info
	v.infoOK = true
	v.previewW, v.previewH = video.PreviewSize(r.info.Width, r.info.Height, 1280)
	v.previewFPS = video.PreviewFPS(r.info.FPS)
	if v.outFor != r.path {
		root := filepath.Dir(r.path)
		u.ed("video.outdir").SetText(root)
		v.outFor = r.path
	}
	u.grabVideoFrame(0)
}

func (u *UI) grabVideoFrame(at time.Duration) {
	v := &u.vid
	if !v.infoOK || v.player != nil {
		return
	}
	u.videoEnsureChans()
	v.grabID++
	seq := v.grabID
	ff, path := v.tools.FFmpeg, v.path
	w, h := v.previewW, v.previewH
	go func() {
		img, err := video.GrabFrame(ff, path, at, w, h)
		v.grabCh <- videoGrabResult{seq: seq, img: img, err: err}
	}()
}

func (u *UI) startVideoPlayback(at time.Duration) {
	v := &u.vid
	if !v.infoOK {
		return
	}
	if at < 0 {
		at = 0
	}
	if at >= v.info.Duration-100*time.Millisecond {
		at = 0
	}
	p, err := video.StartPlayer(v.tools.FFmpeg, v.path, v.previewW, v.previewH, v.previewFPS, at)
	if err != nil {
		u.report("播放视频", err)
		return
	}
	p.Notify = u.onDecoded
	v.player = p
	v.playing = true
	v.pos = at
	v.frameGen = 0
	v.grabID++ // discard any preview grab still in flight
}

func (u *UI) toggleVideoPlayback() {
	v := &u.vid
	if !v.infoOK {
		return
	}
	if v.playing {
		u.stopVideoPlayback()
		return
	}
	u.startVideoPlayback(v.pos)
}

func (u *UI) stopVideoPlayback() {
	v := &u.vid
	if v.player != nil {
		v.player.Close()
		v.player = nil
	}
	v.playing = false
}

func (u *UI) seekVideo(delta time.Duration) {
	v := &u.vid
	if !v.infoOK {
		return
	}
	at := v.pos + delta
	if at < 0 {
		at = 0
	}
	if at > v.info.Duration {
		at = v.info.Duration
	}
	wasPlaying := v.playing
	u.stopVideoPlayback()
	v.pos = at
	if wasPlaying {
		u.startVideoPlayback(at)
	} else {
		u.grabVideoFrame(at)
	}
}

func (u *UI) startVideoExtract() {
	v := &u.vid
	if _, err := u.videoTools(); err != nil {
		u.modal = ModalVideoTools
		return
	}
	if v.running {
		return
	}
	if !v.infoOK {
		u.notify(noticeAmber, "alert", "请先导入一个视频文件")
		return
	}
	iv, err := u.videoInterval()
	if err != nil {
		u.notify(noticeAmber, "alert", err.Error())
		return
	}
	root := u.videoOutRoot()
	if root == "" {
		root = filepath.Dir(v.path)
		u.ed("video.outdir").SetText(root)
	}
	if err := ensureDir(root); err != nil {
		u.report("创建输出目录", err)
		return
	}

	u.videoEnsureChans()
	u.stopVideoPlayback()
	v.runID++
	seq := v.runID
	v.running = true
	v.progress = 0
	v.done = 0
	v.files = nil
	v.outDir = ""
	v.lastErr = ""
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel = cancel

	format := u.selectedFormat("video.fmt")
	u.cfg.VideoInterval = iv
	u.cfg.VideoFormat = format.Ext
	if err := config.Save(u.cfg); err != nil {
		log.Printf("easybz: save config: %v", err)
	}

	opts := video.ExtractOptions{
		FFmpeg:   v.tools.FFmpeg,
		Input:    v.path,
		OutRoot:  root,
		Interval: iv,
		Format:   format.Ext,
		Quality:  0, // Extract picks the format-appropriate default
		Total:    v.info.Duration,
		Frames:   v.info.Frames,
	}
	progressCh, extractCh := v.progressCh, v.extractCh
	go func() {
		res, err := video.Extract(ctx, opts, func(p video.Progress) {
			select {
			case progressCh <- p:
			default:
			}
		})
		extractCh <- videoExtractResult{seq: seq, interval: iv, res: res, err: err}
	}()
}

func (u *UI) cancelVideoExtract() {
	if u.vid.cancel != nil {
		u.vid.cancel()
	}
}

func ensureDir(dir string) error {
	if dir == "" {
		return fmt.Errorf("输出目录为空")
	}
	return os.MkdirAll(dir, 0o755)
}

// drainVideo folds background probe/extract/player events into UI state. It
// runs on the UI goroutine at the top of every frame.
func (u *UI) drainVideo() {
	v := &u.vid
	for {
		select {
		case r := <-v.probeCh:
			if r.seq != v.probeID {
				continue
			}
			u.applyVideoInfo(r)
		case p := <-v.progressCh:
			if p.Ratio >= 0 {
				v.progress = p.Ratio
			}
			if p.Done > 0 {
				v.done = p.Done
			}
		case r := <-v.extractCh:
			if r.seq != v.runID {
				continue
			}
			u.finishVideoExtract(r)
		case r := <-v.grabCh:
			if r.seq != v.grabID {
				continue
			}
			if r.err != nil {
				v.lastErr = r.err.Error()
				u.report("取帧", r.err)
			} else if r.img != nil {
				v.frame = sceneImage{op: paint.NewImageOp(r.img), size: r.img.Bounds().Size()}
				v.hasFrame = true
			}
		default:
			goto player
		}
	}
player:
	if v.player == nil {
		return
	}
	f, ok := v.player.Latest()
	if !ok || f.Gen <= v.frameGen {
		return
	}
	v.frameGen = f.Gen
	switch {
	case f.Err != nil:
		u.report("播放视频", f.Err)
		u.stopVideoPlayback()
	case f.Done:
		v.playing = false
		v.pos = v.info.Duration
		v.player.Close()
		v.player = nil
	case f.Image != nil:
		v.frame = sceneImage{op: paint.NewImageOp(f.Image), size: f.Image.Bounds().Size()}
		v.hasFrame = true
		if f.At > v.pos {
			v.pos = f.At
		}
	}
}

func (u *UI) finishVideoExtract(r videoExtractResult) {
	v := &u.vid
	v.running = false
	v.cancel = nil
	if r.res.Dir != "" {
		v.outDir = r.res.Dir
	}
	fps := v.info.FPS
	if fps <= 0 {
		fps = 25
	}
	v.files = v.files[:0]
	for i, p := range r.res.Files {
		at := time.Duration(float64(i*r.interval) / fps * float64(time.Second))
		v.files = append(v.files, videoFile{path: p, name: filepath.Base(p), at: at})
	}
	switch {
	case r.err == context.Canceled:
		u.notify(noticeAmber, "alert", fmt.Sprintf("已取消，保留已生成的 %d 张图片", len(v.files)))
	case r.err != nil:
		v.lastErr = r.err.Error()
		u.report("视频转图片", r.err)
	default:
		v.progress = 1
		u.notify(noticeGreen, "check", fmt.Sprintf("转换完成，共生成 %d 张图片", len(v.files)))
	}
}

// ---------- layout ----------

func (u *UI) videoPage(gtx layout.Context) layout.Dimensions {
	u.ensureVideoEditors()
	title := "视频转图片"
	if u.vid.path != "" {
		title = filepath.Base(u.vid.path)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		rigid(u.titleBar(title, "")),
		rigid(u.menuBar()),
		flexed(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(14), Bottom: unit.Dp(14), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(func(gtx layout.Context) layout.Dimensions {
							if _, err := u.videoTools(); err == nil {
								return layout.Dimensions{}
							}
							return u.videoToolsNotice()(gtx)
						}),
						gapH(12),
						flexed(func(gtx layout.Context) layout.Dimensions {
							children := []layout.FlexChild{}
							if u.vid.listHidden {
								children = append(children,
									rigid(videoFixedWidth(gtx, 44, u.videoListRail())),
									gapW(14))
							} else {
								children = append(children,
									rigid(videoFixedWidth(gtx, 300, u.videoLeftPanel())),
									gapW(14))
							}
							children = append(children,
								flexed(u.videoCenterPanel()),
								gapW(14),
								rigid(videoFixedWidth(gtx, 320, u.videoRightPanel())))
							return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, children...)
						}),
					)
				})
		}),
	)
}

func videoFixedWidth(gtx layout.Context, dp unit.Dp, w layout.Widget) layout.Widget {
	px := gtx.Dp(dp)
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = px
		gtx.Constraints.Max.X = px
		return w(gtx)
	}
}

func (u *UI) videoToolsNotice() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		bg, border, fg := u.noticeColors(noticeAmber)
		return u.box(boxStyle{fillX: true, minH: 40, padX: 12, padY: 8, radius: 8,
			bg: bg, border: border}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.icon("alert", 16, fg)),
				gapW(9),
				flexed(u.text(11.5, font.Normal, fg, "未检测到视频处理组件 ffmpeg/ffprobe，请先安装后再使用视频转图片功能。")),
				gapW(8),
				rigid(u.button("video.install", "安装方法", "info", btnSecondary, btnSmall,
					func() { u.modal = ModalVideoTools })),
				gapW(6),
				rigid(u.button("video.recheck", "重新检测", "check", btnSecondary, btnSmall,
					func() { u.recheckVideoTools() })),
			)
		})(gtx)
	}
}

func (u *UI) videoLeftPanel() layout.Widget {
	return u.card(12, 12, func(gtx layout.Context) layout.Dimensions {
		files := u.vid.files
		head := u.row(layout.Middle,
			rigid(u.text(13, font.SemiBold, u.pal.Text, "输出图片")),
			spacerFlex(),
			rigid(u.pill(fmt.Sprintf("%d 张", len(files)), pillIndigo, false)),
			gapW(2),
			rigid(u.iconButton("video.list.toggle", "arrowLeft", 26, u.pal.Text3,
				func() { u.vid.listHidden = true })),
		)
		body := func(gtx layout.Context) layout.Dimensions {
			if len(files) == 0 {
				return u.videoEmptyHint("转换完成后，生成的图片会列在这里")(gtx)
			}
			l := u.ls("video.files")
			return l.Layout(gtx, len(files), func(gtx layout.Context, i int) layout.Dimensions {
				return u.videoFileRow(files[i])(gtx)
			})
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(head),
			gapH(10),
			flexed(body),
		)
	})
}

// videoListRail is the slim strip shown when the output-images panel is
// collapsed; its top button expands the panel again.
func (u *UI) videoListRail() layout.Widget {
	return u.card(6, 10, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.iconButton("video.list.toggle", "arrowRight", 28, u.pal.Text2,
				func() { u.vid.listHidden = false })),
			gapH(10),
			rigid(u.icon("image", 16, u.pal.Text3)),
			spacerFlex(),
		)
	})
}

func (u *UI) videoEmptyHint(msg string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			spacerFlex(),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return u.box(boxStyle{minW: 52, minH: 52, radius: 26, bg: u.pal.Panel2,
					border: u.pal.Border2, midX: true}, u.icon("image", 24, u.pal.Text3))(gtx)
			}),
			gapH(10),
			rigid(u.limitWidth(unit.Dp(220), u.textTrunc(11, font.Normal, u.pal.Text3, msg, 2))),
			spacerFlex(),
		)
	}
}

func (u *UI) videoFileRow(f videoFile) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		thumbW, thumbH := gtx.Dp(76), gtx.Dp(44)
		return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return u.box(boxStyle{fillX: true, minH: 52, padX: 6, padY: 5, radius: 7, bg: u.pal.Panel2},
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(func(gtx layout.Context) layout.Dimensions {
							dst := image.Rect(0, 0, thumbW, thumbH)
							defer clip.UniformRRect(dst, gtx.Dp(5)).Push(gtx.Ops).Pop()
							if img, ok := u.thumbOp(f.path); ok {
								sceneCover(gtx, img, dst)
							} else {
								paint.FillShape(gtx.Ops, u.pal.Panel3, clip.Rect(dst).Op())
							}
							return layout.Dimensions{Size: dst.Size()}
						}),
						gapW(9),
						flexed(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								rigid(u.textTrunc(11.5, font.SemiBold, u.pal.Text, f.name, 1)),
								gapH(3),
								rigid(u.text(10, font.Normal, u.pal.Text3, fmtClock(f.at))),
							)
						}),
					)
				})(gtx)
		})
	}
}

func (u *UI) videoCenterPanel() layout.Widget {
	return u.card(0, 0, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			flexed(u.videoStage),
			rigid(u.videoControls()),
		)
	})
}

func (u *UI) videoStage(gtx layout.Context) layout.Dimensions {
	v := &u.vid
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{Size: size}
	}
	dst := image.Rect(0, 0, size.X, size.Y)
	defer clip.UniformRRect(dst, gtx.Dp(10)).Push(gtx.Ops).Pop()
	paint.FillShape(gtx.Ops, c(0x0a0f1d), clip.Rect(dst).Op())

	if v.hasFrame && v.frame.size.X > 0 {
		sceneContain(gtx, v.frame, dst)
		return layout.Dimensions{Size: size}
	}

	ck := u.clk("video.stage")
	if u.clicked(gtx, ck) {
		if v.infoOK {
			u.toggleVideoPlayback()
		} else {
			u.pickVideoFile()
		}
	}
	msg := "点击导入视频文件"
	sub := "支持 MP4 / MOV / MKV / AVI / WebM 等 ffmpeg 可解析的格式"
	if v.probing {
		msg = "正在读取视频信息…"
		sub = ""
	} else if v.infoOK {
		msg, sub = "点击播放", ""
	}
	return ck.Layout(gtx, u.videoStagePrompt(
		withA(u.pal.White, 0x14), withA(u.pal.White, 0xd0),
		withA(u.pal.White, 0xd8), withA(u.pal.White, 0x80), msg, sub))
}

// videoStagePrompt centres an icon tile, a title and an optional note both
// horizontally and vertically inside the stage.
func (u *UI) videoStagePrompt(tileBg, iconCol, titleCol, subCol color.NRGBA, msg, sub string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		// Force the centring container to fill the stage so the natural-sized
		// content is centred against the whole area, not its own width. A flexed
		// child's cross-axis Min is 0, so without this Stack shrinks to the
		// content and stays left-aligned.
		gtx.Constraints.Min = gtx.Constraints.Max
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return u.box(boxStyle{minW: 64, minH: 64, radius: 32, bg: tileBg, midX: true},
						u.icon("play", 26, iconCol))(gtx)
				}),
				gapH(12),
				rigid(u.text(14, font.SemiBold, titleCol, msg)),
				gapH(5),
				rigid(func(gtx layout.Context) layout.Dimensions {
					if sub == "" {
						return layout.Dimensions{}
					}
					return u.limitWidth(unit.Dp(420), u.textTrunc(10.5, font.Normal, subCol, sub, 2))(gtx)
				}),
			)
		})
	}
}

func (u *UI) videoControls() layout.Widget {
	v := &u.vid
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(12), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				playLabel, playIcon := "播放", "play"
				if v.playing {
					playLabel, playIcon = "停止", "stop"
				}
				posRatio := float32(0)
				if v.info.Duration > 0 {
					posRatio = float32(v.pos) / float32(v.info.Duration)
					if posRatio > 1 {
						posRatio = 1
					}
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					rigid(u.row(layout.Middle,
						rigid(u.button("video.back5", "5s", "arrowLeft", btnSecondary, btnSmall,
							func() { u.seekVideo(-5 * time.Second) })),
						gapW(8),
						rigid(u.button("video.play", playLabel, playIcon, btnPrimary, btnSmall,
							func() { u.toggleVideoPlayback() })),
						gapW(8),
						rigid(u.button("video.fwd5", "5s", "arrowRight", btnSecondary, btnSmall,
							func() { u.seekVideo(5 * time.Second) })),
						spacerFlex(),
						rigid(u.text(11.5, font.Normal, u.pal.Text3,
							fmtClock(v.pos)+" / "+fmtClock(v.info.Duration))),
					)),
					gapH(9),
					rigid(u.progress(posRatio, 4)),
				)
			})
	}
}

func (u *UI) videoRightPanel() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		items := []layout.Widget{
			u.videoSettingsCard(),
			u.videoInfoCard(),
			u.videoResultCard(),
		}
		l := u.ls("video.right")
		return l.Layout(gtx, len(items), func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(12)}.Layout(gtx, items[i])
		})
	}
}

func (u *UI) videoSettingsCard() layout.Widget {
	v := &u.vid
	return u.card(14, 14, func(gtx layout.Context) layout.Dimensions {
		importLabel := "导入视频"
		if v.path != "" {
			importLabel = "更换视频"
		}
		estimate := "—"
		if v.infoOK {
			if iv, err := u.videoInterval(); err == nil {
				estimate = fmt.Sprintf("%d 张", video.EstimateCount(v.info.Frames, iv))
			}
		}
		children := []layout.FlexChild{
			rigid(u.text(13, font.SemiBold, u.pal.Text, "转换设置")),
			gapH(10),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					flexed(u.button("video.pick", importLabel, "folder", btnSecondary, btnNormal,
						func() { u.pickVideoFile() })),
				)
			}),
			gapH(12),
			rigid(u.field("帧间隔（每 N 帧取一张）", func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(videoFixedWidth(gtx, 96, u.inputField("video.interval", "", "如 5"))),
					gapW(8),
					rigid(u.text(11.5, font.Normal, u.pal.Text3, "帧")),
					spacerFlex(),
					rigid(u.text(11, font.Normal, u.pal.Text3, "预计 "+estimate)),
				)
			})),
			gapH(12),
			rigid(u.field("输出格式", u.formatChips("video.fmt"))),
			gapH(12),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					rigid(u.fieldLabel("输出根目录")),
					rigid(u.text(10.5, font.Normal, u.pal.Text3, "图片输出到该目录下的 images 子目录")),
					gapH(6),
					rigid(u.videoDirInput()),
				)
			}),
			gapH(14),
		}
		if v.running {
			children = append(children,
				rigid(u.row(layout.Middle,
					flexed(u.progress(v.progress, 6)),
					gapW(10),
					rigid(u.text(11, font.Medium, u.pal.Primary, fmt.Sprintf("%d%%", int(v.progress*100)))),
				)),
				gapH(9),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						flexed(u.button("video.cancel", "取消转换", "close", btnDanger, btnNormal,
							func() { u.cancelVideoExtract() })),
					)
				}),
			)
		} else {
			children = append(children,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						flexed(u.button("video.start", "开始转换", "play", btnPrimary, btnNormal,
							func() { u.startVideoExtract() })),
					)
				}),
			)
		}
		if v.lastErr != "" {
			children = append(children, gapH(10),
				rigid(u.notice(noticeAmber, "alert", v.lastErr)))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (u *UI) videoInfoCard() layout.Widget {
	v := &u.vid
	return u.card(14, 14, func(gtx layout.Context) layout.Dimensions {
		rows := []layout.FlexChild{
			rigid(u.text(13, font.SemiBold, u.pal.Text, "视频信息")),
			gapH(8),
		}
		info := v.info
		add := func(label, value string) {
			rows = append(rows, rigid(u.videoStatRow(label, value)), gapH(5))
		}
		// Always render every row so the card reserves its full height before a
		// video is imported; values fall back to "—" until probing succeeds.
		status := "未导入视频"
		if v.probing {
			status = "读取中…"
		} else if v.infoOK {
			status = "已就绪"
		}
		add("状态", status)
		dur, res, fps, frames, size := "—", "—", "—", "—", "—"
		if v.infoOK {
			dur = fmtClock(info.Duration)
			res = fmt.Sprintf("%d × %d", info.Width, info.Height)
			fps = fmtFPS(info.FPS)
			frames = fmt.Sprintf("%d", info.Frames)
			size = fmtSize(info.Size)
		}
		add("时长", dur)
		add("分辨率", res)
		add("帧率", fps)
		add("总帧数", frames)
		add("文件大小", size)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	})
}

func (u *UI) videoResultCard() layout.Widget {
	v := &u.vid
	return u.card(14, 14, func(gtx layout.Context) layout.Dimensions {
		iv := "—"
		if n, err := u.videoInterval(); err == nil {
			iv = fmt.Sprintf("每 %d 帧", n)
		}
		fmtName := u.selectedFormat("video.fmt").Name
		status := "待转换"
		switch {
		case v.running:
			status = fmt.Sprintf("转换中 %d%%", int(v.progress*100))
		case v.lastErr != "":
			status = "失败"
		case len(v.files) > 0:
			status = "已完成"
		case v.infoOK:
			status = "待转换"
		default:
			status = "未导入视频"
		}
		outDir := v.outDir
		if outDir == "" {
			if root := u.videoOutRoot(); root != "" {
				outDir = filepath.Join(root, "images")
			} else {
				outDir = "—"
			}
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.text(13, font.SemiBold, u.pal.Text, "转换统计")),
			gapH(8),
			rigid(u.videoStatRow("帧间隔", iv)), gapH(5),
			rigid(u.videoStatRow("输出格式", fmtName)), gapH(5),
			rigid(u.videoStatRow("已生成", fmt.Sprintf("%d 张", len(v.files)))), gapH(5),
			rigid(u.videoStatRow("状态", status)), gapH(8),
			rigid(u.text(10.5, font.Normal, u.pal.Text3, "图片所在目录")), gapH(3),
			rigid(u.textTrunc(10.5, font.Normal, u.pal.Text2, outDir, 3)),
		)
	})
}

func (u *UI) videoStatRow(label, value string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.text(11, font.Normal, u.pal.Text3, label)),
			spacerFlex(),
			rigid(u.text(11, font.Medium, u.pal.Text2, value)),
		)
	}
}

// videoToolsModal explains how to install ffmpeg/ffprobe.
func (u *UI) modalVideoTools(gtx layout.Context) layout.Dimensions {
	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.notice(noticeAmber, "alert", "视频转图片需要系统提供 ffmpeg 和 ffprobe，未在 PATH 中找到。")),
			gapH(14),
			rigid(u.text(12, font.SemiBold, u.pal.Text, "安装方法")),
			gapH(8),
			rigid(u.videoToolCmd("Windows", "winget install Gyan.FFmpeg")),
			gapH(6),
			rigid(u.videoToolCmd("macOS", "brew install ffmpeg")),
			gapH(6),
			rigid(u.videoToolCmd("Linux", "sudo apt install ffmpeg  /  sudo dnf install ffmpeg")),
			gapH(12),
			rigid(u.text(11, font.Normal, u.pal.Text3,
				"安装后重启终端与 EasyBZ；也可把 ffmpeg 所在目录加入 PATH，或设置环境变量 EASYBZ_FFMPEG 指向该目录。")),
		)
	})
	foot := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			spacerFlex(),
			rigid(u.button("video.tools.close", "关闭", "", btnSecondary, btnNormal,
				func() { u.modal = ModalNone })),
			gapW(10),
			rigid(u.button("video.tools.recheck", "重新检测", "check", btnPrimary, btnNormal,
				func() { u.recheckVideoTools() })),
		)
	}
	return u.modalShell(680, 420, "alert", "缺少视频处理组件", "安装 ffmpeg 后即可使用", body, foot)(gtx)
}

func (u *UI) videoToolCmd(osName, cmd string) layout.Widget {
	return u.box(boxStyle{fillX: true, minH: 34, padX: 11, padY: 8, radius: 7, bg: u.pal.Panel2,
		border: u.pal.Border}, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.text(11, font.SemiBold, u.pal.Text2, osName)),
			gapW(10),
			flexed(u.textTrunc(11.5, font.Normal, u.pal.Text, cmd, 1)),
		)
	})
}

// ---------- formatting ----------

func fmtClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Seconds() + 0.5)
	h := s / 3600
	m := (s % 3600) / 60
	sec := s % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%02d:%02d", m, sec)
}

func fmtFPS(f float64) string {
	if f <= 0 {
		return "—"
	}
	s := strconv.FormatFloat(f, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return s + " fps"
}

func fmtSize(n int64) string {
	if n <= 0 {
		return "—"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for n/div >= unit && exp < 3 {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// sceneContain draws img centred inside dst, preserving aspect ratio.
func sceneContain(gtx layout.Context, img sceneImage, dst image.Rectangle) {
	if img.size.X == 0 || img.size.Y == 0 || dst.Empty() {
		return
	}
	sx := float32(dst.Dx()) / float32(img.size.X)
	sy := float32(dst.Dy()) / float32(img.size.Y)
	s := sx
	if sy < sx {
		s = sy
	}
	w := int(float32(img.size.X) * s)
	h := int(float32(img.size.Y) * s)
	ox := dst.Min.X + (dst.Dx()-w)/2
	oy := dst.Min.Y + (dst.Dy()-h)/2
	defer clip.Rect(dst).Push(gtx.Ops).Pop()
	off := op.Offset(image.Pt(ox, oy)).Push(gtx.Ops)
	tr := op.Affine(f32.NewAffine2D(s, 0, 0, 0, s, 0)).Push(gtx.Ops)
	img.op.Filter = paint.FilterLinear
	img.op.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	tr.Pop()
	off.Pop()
}

package ui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/EasySI/EasyBZ/internal/domain"
)

// lmSwatchHex are the selectable label colours, as stored in project.json.
var lmSwatchHex = []string{
	"#f97316", "#3b82f6", "#10b981", "#ef4444",
	"#8b5cf6", "#ec4899", "#06b6d4", "#f59e0b",
}

var lmSwatchCol = []color.NRGBA{
	c(0xf97316), c(0x3b82f6), c(0x10b981), c(0xef4444),
	c(0x8b5cf6), c(0xec4899), c(0x06b6d4), c(0xf59e0b),
}

func lmColorIndex(hex string) int {
	h := strings.ToLower(strings.TrimSpace(hex))
	for i, s := range lmSwatchHex {
		if s == h {
			return i
		}
	}
	return -1
}

// lmEnsuredSel returns the selected label index, clamping it into range.
func (u *UI) lmEnsuredSel() int {
	if u.sess == nil || u.sess.Project == nil {
		return -1
	}
	n := len(u.sess.Project.Labels)
	if n == 0 {
		return -1
	}
	sel := u.sel("lm.sel")
	if sel < 0 || sel >= n {
		sel = 0
		u.setSel("lm.sel", 0)
	}
	return sel
}

// lmSyncEditors loads the selected label into the editor fields when the
// selection changes.
func (u *UI) lmSyncEditors(sel int) {
	if sel < 0 {
		return
	}
	if u.sel("lm.loaded") == sel+1 {
		return
	}
	l := u.sess.Project.Labels[sel]
	u.ed("lm.name").SetText(l.Name)
	u.ed("lm.hotkey").SetText(l.Hotkey)
	ci := lmColorIndex(l.Color)
	if ci < 0 {
		ci = sel % len(lmSwatchHex)
	}
	u.setSel("lm.color", ci)
	u.setSel("lm.loaded", sel+1)
}

func (u *UI) lmCounts() map[string]int {
	m := map[string]int{}
	if u.sess == nil {
		return m
	}
	for _, rec := range u.sess.Records {
		for _, a := range rec.Annotations {
			m[a.Label]++
		}
	}
	return m
}

// modalLabelLive renders the session-backed label manager.
func (u *UI) modalLabelLive(gtx layout.Context) layout.Dimensions {
	sel := u.lmEnsuredSel()
	u.lmSyncEditors(sel)
	n := 0
	if u.sess.Project != nil {
		n = len(u.sess.Project.Labels)
	}
	body := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			rigid(fixedW(unit.Dp(300), u.lmLiveSide())),
			flexed(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(16), Bottom: unit.Dp(16), Left: unit.Dp(20), Right: unit.Dp(20)}.
					Layout(gtx, u.lmLiveEditor(sel))
			}),
		)
	}
	foot := u.footRow("",
		u.button("lm.delete", "删除标签", "trash", btnDanger, btnNormal, u.lmDelete),
		u.cancelButton(),
		u.button("lm.save", "保存标签集", "check", btnPrimary, btnNormal, u.lmSave))
	return u.modalShell(920, 720, "tag", "标签管理",
		fmt.Sprintf("%s · %d 个标签", u.sess.Title(), n), body, foot)(gtx)
}

func (u *UI) lmLiveSide() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		var labels []domain.Label
		if u.sess.Project != nil {
			labels = u.sess.Project.Labels
		}
		sel := u.lmEnsuredSel()
		counts := u.lmCounts()
		q := strings.ToLower(strings.TrimSpace(u.ed("lm.search").Text()))

		children := make([]layout.FlexChild, 0, len(labels)+3)
		children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(8), Left: unit.Dp(14), Right: unit.Dp(14)}.
				Layout(gtx, u.searchField("lm.search", "搜索标签…"))
		}))

		list := make([]layout.FlexChild, 0, len(labels)*2+1)
		for i, l := range labels {
			if q != "" && !strings.Contains(strings.ToLower(l.Name), q) {
				continue
			}
			i, l := i, l
			col := parseColor(l.Color, paletteColor(i))
			list = append(list, rigid(u.lmLiveRow(i, l.Name, col, l.Hotkey, counts[l.Name], i == sel)))
		}
		if len(list) == 0 {
			list = append(list, rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14), Top: unit.Dp(6)}.Layout(gtx,
					u.text(11.5, font.Normal, u.pal.Text3, "暂无标签"))
			}))
		}
		list = append(list, gapH(4))
		list = append(list, rigid(u.clickBox("lm.new", boxStyle{minH: 32, padX: 8, radius: 8,
			border: u.pal.Border2, hover: u.pal.Panel2, fillX: true}, u.lmAdd,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.icon("plus", 13, u.pal.Text3)),
					gapW(6),
					rigid(u.text(11.5, font.Normal, u.pal.Text3, "新建标签")),
				)
			})))
		children = append(children, flexed(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list...)
			})
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (u *UI) lmLiveRow(idx int, name string, col color.NRGBA, hotkey string, use int, active bool) layout.Widget {
	bg := u.pal.Panel
	if active {
		bg = u.pal.PrimarySoft
	}
	return u.clickBox("lm.lrow."+itoa(idx), boxStyle{minH: 34, padX: 9, radius: 8, bg: bg, fillX: true,
		hover: u.pal.Panel2}, func() {
		u.setSel("lm.sel", idx)
		u.setSel("lm.loaded", 0) // force editor reload
	}, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.swatch(12, col)),
			gapW(9),
			rigid(u.text(12, font.SemiBold, u.pal.Text, name)),
			spacerFlex(),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return pxW(gtx.Dp(44), u.textEnd(10, font.Normal, u.pal.Text3, itoa(use)))(gtx)
			}),
			gapW(4),
			rigid(u.keySmall(hotkey)),
		)
	})
}

func (u *UI) lmLiveEditor(sel int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if sel < 0 {
			return layout.Inset{Top: unit.Dp(12)}.Layout(gtx, u.notice(noticeBlue, "info",
				"此项目还没有标签。点击左侧「新建标签」开始创建。"))
		}
		var l domain.Label
		if u.sess.Project != nil && sel < len(u.sess.Project.Labels) {
			l = u.sess.Project.Labels[sel]
		}
		cur := u.sel("lm.color")
		swatches := make([]layout.FlexChild, 0, len(lmSwatchCol)*2)
		for i, col := range lmSwatchCol {
			if i > 0 {
				swatches = append(swatches, gapW(7))
			}
			i, col := i, col
			swatches = append(swatches, rigid(u.clickBox("lm.color."+itoa(i),
				boxStyle{minW: 28, minH: 28, radius: 8}, func() { u.setSel("lm.color", i) },
				u.swatchSelectable("lm.col."+itoa(i), col, i == cur))))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.cols(16, u.lmLiveFields(swatches), u.lmPreviewCol(l))),
			rigid(u.sectionTitle("属性")),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return u.notice(noticeBlue, "info",
					"修改标签名称并保存后，会同步更新该项目内引用该标签的所有标注。")(gtx)
			}),
		)
	}
}

func (u *UI) lmLiveFields(swatches []layout.FlexChild) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.modalField("标签名称", unit.Dp(12), u.inputField("lm.name", "", "例如 person"))),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Start}.Layout(gtx,
					rigid(pxW(gtx.Dp(110), u.modalField("快捷键", unit.Dp(12), u.inputField("lm.hotkey", "", "如 1")))),
				)
			}),
			rigid(u.modalField("颜色", unit.Dp(14), func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, swatches...)
			})),
		)
	}
}

// lmPreviewCol shows a small tag preview for the selected label.
func (u *UI) lmPreviewCol(l domain.Label) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		col := parseColor(l.Color, paletteColor(0))
		name := l.Name
		if name == "" {
			name = "label"
		}
		return u.box(boxStyle{radius: 10, bg: u.pal.Panel2, border: u.pal.Border, padX: 13, padY: 13},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					rigid(u.text(10.5, font.Normal, u.pal.Text3, "画布预览")),
					gapH(9),
					rigid(func(gtx layout.Context) layout.Dimensions {
						w := maxWidth(gtx)
						h := gtx.Dp(96)
						fillRR(gtx, image.Pt(w, h), gtx.Dp(8), c(0xe3e8ef))
						bw, bh := gtx.Dp(78), gtx.Dp(52)
						x0 := (w - bw) / 2
						y0 := (h - bh) / 2
						strokeRR(gtx, image.Pt(bw, bh), 0, 2, col, withA(col, 0x1a))
						tag := u.box(boxStyle{padX: 6, padY: 2, radius: 3, bg: col},
							u.text(9.5, font.SemiBold, u.pal.White, name))
						macro := op.Record(gtx.Ops)
						td := tag(gtx)
						call := macro.Stop()
						px := x0
						py := y0 - td.Size.Y - 2
						if py < 0 {
							py = y0
						}
						off := op.Offset(image.Pt(px, py)).Push(gtx.Ops)
						call.Add(gtx.Ops)
						off.Pop()
						return layout.Dimensions{Size: image.Pt(w, h)}
					}),
				)
			})(gtx)
	}
}

func (u *UI) lmAdd() {
	if u.sess == nil || u.sess.Project == nil {
		return
	}
	labels := u.sess.Project.Labels
	// Pick a unique default name.
	base := "label"
	name := base
	for i := 1; ; i++ {
		dup := false
		for _, l := range labels {
			if l.Name == name {
				dup = true
				break
			}
		}
		if !dup {
			break
		}
		name = fmt.Sprintf("%s_%d", base, i)
	}
	l := domain.Label{
		Name:   name,
		Color:  lmSwatchHex[len(labels)%len(lmSwatchHex)],
		Hotkey: fmt.Sprintf("%d", len(labels)+1),
	}
	u.sess.Project.Labels = append(u.sess.Project.Labels, l)
	u.setSel("lm.sel", len(u.sess.Project.Labels)-1)
	u.setSel("lm.loaded", 0)
	_ = u.sess.SaveProject()
}

func (u *UI) lmDelete() {
	if u.sess == nil || u.sess.Project == nil {
		return
	}
	sel := u.lmEnsuredSel()
	if sel < 0 {
		return
	}
	labels := u.sess.Project.Labels
	u.sess.Project.Labels = append(labels[:sel:sel], labels[sel+1:]...)
	if u.labelIdx >= len(u.sess.Project.Labels) {
		u.labelIdx = len(u.sess.Project.Labels) - 1
	}
	if u.labelIdx < 0 {
		u.labelIdx = 0
	}
	u.setSel("lm.sel", sel)
	u.setSel("lm.loaded", 0)
	_ = u.sess.SaveProject()
}

func (u *UI) lmSave() {
	if u.sess == nil || u.sess.Project == nil {
		return
	}
	sel := u.lmEnsuredSel()
	if sel < 0 {
		u.closeModal()
		return
	}
	lbl := &u.sess.Project.Labels[sel]
	oldName := lbl.Name
	name := strings.TrimSpace(u.ed("lm.name").Text())
	if name != "" {
		lbl.Name = name
	}
	lbl.Hotkey = strings.TrimSpace(u.ed("lm.hotkey").Text())
	if ci := u.sel("lm.color"); ci >= 0 && ci < len(lmSwatchHex) {
		lbl.Color = lmSwatchHex[ci]
	}
	if oldName != "" && lbl.Name != oldName {
		for _, rec := range u.sess.Records {
			changed := false
			for i := range rec.Annotations {
				if rec.Annotations[i].Label == oldName {
					rec.Annotations[i].Label = lbl.Name
					changed = true
				}
			}
			if changed {
				_ = u.sess.WS.SaveRecord(rec)
			}
		}
	}
	_ = u.sess.SaveProject()
	u.closeModal()
}

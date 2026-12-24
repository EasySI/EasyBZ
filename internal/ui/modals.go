package ui

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/EasySI/EasyBZ/internal/domain"
)

// ---------- shared dialog helpers ----------

// pxW clamps a widget to a fixed pixel width.
func pxW(w int, child layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = w
		gtx.Constraints.Max.X = w
		return child(gtx)
	}
}

// cols lays out equal-width widgets with a fixed gap.
func (u *UI) cols(gap unit.Dp, ws ...layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		n := len(ws)
		if n == 0 {
			return layout.Dimensions{}
		}
		g := gtx.Dp(gap)
		w := (maxWidth(gtx) - g*(n-1)) / n
		children := make([]layout.FlexChild, 0, n*2)
		for i, wdg := range ws {
			if i > 0 {
				children = append(children, gapW(gap))
			}
			wdg := wdg
			children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = w
				gtx.Constraints.Max.X = w
				return wdg(gtx)
			}))
		}
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, children...)
	}
}

// modalField renders a labelled control with a bottom margin.
func (u *UI) modalField(label string, mb unit.Dp, ctrl layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: mb}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				rigid(u.fieldLabel(label)),
				rigid(ctrl),
			)
		})
	}
}

// inputGroup pairs a text input with a trailing action button.
func (u *UI) inputGroup(input, btn layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			flexed(input),
			gapW(8),
			rigid(btn),
		)
	}
}

// footRow builds a dialog footer: hint on the left, buttons on the right.
func (u *UI) footRow(hint string, buttons ...layout.Widget) func(layout.Context) layout.Dimensions {
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(buttons)*2+2)
		if hint != "" {
			children = append(children, rigid(u.text(11, font.Normal, u.pal.Text3, hint)))
		}
		children = append(children, spacerFlex())
		for i, b := range buttons {
			if i > 0 {
				children = append(children, gapW(10))
			}
			children = append(children, rigid(b))
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
	}
}

func (u *UI) cancelButton() layout.Widget {
	return u.button("modal.cancel", "取消", "", btnSecondary, btnNormal, func() { u.closeModal() })
}

func (u *UI) primaryButton(key, label, iconName string) layout.Widget {
	return u.button(key, label, iconName, btnPrimary, btnNormal, func() { u.closeModal() })
}

// ---------- 02 · new project ----------

func (u *UI) modalNewProject(gtx layout.Context) layout.Dimensions {
	u.ensureNPLabels()
	content := func(gtx layout.Context) layout.Dimensions {
		kind := u.sel("np.kind")
		store := u.sel("np.store")
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.cols(12,
				u.modalField("工作区名称", unit.Dp(13), u.inputField("np.name", "", "例如 城市道路检测")),
				u.modalField("标注任务", unit.Dp(13), u.segmented("np.task", []string{"目标检测", "图像分割", "其他"})),
			)),
			rigid(u.modalField("保存位置", unit.Dp(15), u.inputGroup(
				u.inputField("np.path", "", "留空则保存到默认目录"),
				u.button("np.browse", "浏览", "folder", btnSecondary, btnNormal, func() {
					u.openBrowse(u.ed("np.path").Text(), ModalNewProject, func(dir string) {
						u.ed("np.path").SetText(dir)
					})
				})))),
			rigid(u.modalField("标注类型", unit.Dp(15), u.cols(8,
				u.radioCard("np.kind.0", kind == 0, "矩形框检测", "快速框选目标，适合车辆、行人等检测任务",
					func() { u.setSel("np.kind", 0) }),
				u.radioCard("np.kind.1", kind == 1, "多边形分割", "精细轮廓与像素掩码，适合语义分割",
					func() { u.setSel("np.kind", 1) }),
				u.radioCard("np.kind.2", kind == 2, "关键点 / 折线", "骨架节点、车道线与轨迹标注",
					func() { u.setSel("np.kind", 2) }),
			))),
			rigid(u.newProjectLabels()),
			rigid(u.modalField("", unit.Dp(10), u.sectionTitle("图片导入"))),
			rigid(u.cols(8,
				u.radioCard("np.store.0", store == 0, "复制到工作区", "图片与标注集中存放，工作区可整体迁移",
					func() { u.setSel("np.store", 0) }),
				u.radioCard("np.store.1", store == 1, "引用原位置", "节省磁盘空间，请不要移动或删除原文件夹",
					func() { u.setSel("np.store", 1) }),
			)),
			gapH(14),
			rigid(u.statStrip([]statCell{
				{label: "标签数量", value: itoa(len(u.npLabels))},
				{label: "标注任务", value: npTaskName(u.sel("np.task"))},
				{label: "图片存储", value: npStoreName(u.sel("np.store"))},
				{label: "保存位置", value: u.npPathShort()},
			})),
		)
	}
	// The form grows as labels are added, so give the body a scroll viewport.
	body := func(gtx layout.Context) layout.Dimensions {
		l := u.ls("np.scroll")
		return l.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			return modalBodyPad(content)(gtx)
		})
	}
	foot := u.footRow("将自动生成 project.easybz 与缩略图目录",
		u.cancelButton(),
		u.button("np.create", "创建工作区", "arrowRight", btnPrimary, btnNormal, func() { u.createProject() }))
	return u.modalShell(780, 700, "plus", "新建工作区", "数据全部保存在本地，不依赖网络或账号", body, foot)(gtx)
}

// npDefaultLabels is intentionally empty: a new workspace starts with no
// predefined labels so the user defines the exact label set for their task.
var npDefaultLabels []domain.Label

// ensureNPLabels lazily starts the editable label set for the new-project form.
func (u *UI) ensureNPLabels() {
	if u.npInited {
		return
	}
	u.npLabels = append([]domain.Label(nil), npDefaultLabels...)
	u.npInited = true
}

func (u *UI) npAddLabel() {
	i := len(u.npLabels)
	u.npLabels = append(u.npLabels, domain.Label{
		Name:   fmt.Sprintf("label_%d", i+1),
		Color:  lmSwatchHex[i%len(lmSwatchHex)],
		Hotkey: itoa(i + 1),
	})
	u.setSel("np.labelsel", len(u.npLabels))
}

func (u *UI) npDeleteLabel() {
	sel := u.sel("np.labelsel")
	if sel <= 0 || sel > len(u.npLabels) {
		return
	}
	u.npLabels = append(u.npLabels[:sel-1], u.npLabels[sel:]...)
	u.setSel("np.labelsel", 0)
}

func (u *UI) npClearLabels() {
	u.npLabels = nil
	u.setSel("np.labelsel", 0)
	u.setSel("np.editloaded", 0)
}

// npSyncEditor loads the selected label into the inline editor on selection
// change, then commits the editor contents back onto the label every frame.
func (u *UI) npSyncEditor(sel int) {
	if sel <= 0 || sel > len(u.npLabels) {
		u.setSel("np.editloaded", 0)
		return
	}
	l := &u.npLabels[sel-1]
	if u.sel("np.editloaded") != sel {
		u.ed("np.editname").SetText(l.Name)
		u.ed("np.edithotkey").SetText(l.Hotkey)
		ci := lmColorIndex(l.Color)
		if ci < 0 {
			ci = 0
		}
		u.setSel("np.editcolor", ci)
		u.setSel("np.editloaded", sel)
		return
	}
	if name := strings.TrimSpace(u.ed("np.editname").Text()); name != "" {
		l.Name = name
	}
	l.Hotkey = strings.TrimSpace(u.ed("np.edithotkey").Text())
	if ci := u.sel("np.editcolor"); ci >= 0 && ci < len(lmSwatchHex) {
		l.Color = lmSwatchHex[ci]
	}
}

// npLabelEditor renders the inline name / hotkey / color editor for the
// currently selected label.
func (u *UI) npLabelEditor(sel int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		swatches := make([]layout.FlexChild, 0, len(lmSwatchCol)*2)
		for i := range lmSwatchCol {
			i := i
			if i > 0 {
				swatches = append(swatches, gapW(8))
			}
			swatches = append(swatches, rigid(u.clickBox("np.editcol."+itoa(i),
				boxStyle{padX: 1, padY: 1, radius: 8},
				func() { u.setSel("np.editcolor", i) },
				u.swatchSelectable("", lmSwatchCol[i], u.sel("np.editcolor") == i))))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			gapH(12),
			rigid(u.box(boxStyle{radius: 9, bg: u.pal.Panel2, border: u.pal.Border, padX: 12, padY: 12},
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								rigid(u.text(11.5, font.SemiBold, u.pal.Text2, "编辑标签")),
								spacerFlex(),
								rigid(u.text(10.5, font.Normal, u.pal.Text3, "名称 / 快捷键 / 颜色")),
							)
						}),
						gapH(9),
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								rigid(u.text(11, font.Normal, u.pal.Text2, "名称")),
								gapW(8),
								flexed(u.inputField("np.editname", "", "标签名称")),
								gapW(12),
								rigid(u.text(11, font.Normal, u.pal.Text2, "快捷键")),
								gapW(8),
								rigid(pxW(gtx.Dp(64), u.inputField("np.edithotkey", "", "如 1"))),
							)
						}),
						gapH(10),
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								rigid(u.text(11, font.Normal, u.pal.Text2, "颜色")),
								gapW(10),
								rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, swatches...)
								}),
							)
						}),
					)
				})),
		)
	}
}

func npTaskName(i int) string {
	switch i {
	case 1:
		return "图像分割"
	case 2:
		return "关键点/折线"
	default:
		return "目标检测"
	}
}

func npStoreName(i int) string {
	if i == 1 {
		return "引用原位置"
	}
	return "复制到工作区"
}

// npPathShort summarises the chosen save location for the stat strip.
func (u *UI) npPathShort() string {
	p := strings.TrimSpace(u.ed("np.path").Text())
	if p == "" {
		return "默认位置"
	}
	if base := filepath.Base(filepath.Clean(p)); base != "" && base != "." && base != "/" {
		return base
	}
	return p
}

func (u *UI) newProjectLabels() layout.Widget {
	u.ensureNPLabels()
	return func(gtx layout.Context) layout.Dimensions {
		sel := u.sel("np.labelsel")
		u.npSyncEditor(sel)
		items := make([]layout.Widget, 0, len(u.npLabels)+1)
		for i, l := range u.npLabels {
			i, l := i, l
			items = append(items, u.labelChip("np.chip."+itoa(i), l.Name,
				parseColor(l.Color, paletteColor(i)), l.Hotkey, sel == i+1,
				func() { u.setSel("np.labelsel", i+1) }))
		}
		items = append(items, u.addChip("np.addlabel", "添加标签", u.npAddLabel))

		rows := make([]layout.FlexChild, 0, len(items))
		for i := 0; i < len(items); i += 3 {
			end := min(i+3, len(items))
			children := make([]layout.FlexChild, 0, 6)
			g := gtx.Dp(6)
			w := (maxWidth(gtx) - 2*g) / 3
			for j := i; j < end; j++ {
				if j > i {
					children = append(children, gapW(6))
				}
				it := items[j]
				children = append(children, rigid(pxW(w, it)))
			}
			children = append(children, spacerFlex())
			if len(rows) > 0 {
				rows = append(rows, gapH(6))
			}
			rows = append(rows, rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, children...)
			}))
		}

		del := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
		if sel > 0 && sel <= len(u.npLabels) {
			del = u.clickBox("np.dellabel", boxStyle{minH: 20, padX: 6, radius: 5, hover: u.pal.RedSoft},
				u.npDeleteLabel, u.text(11, font.SemiBold, u.pal.RedText, "删除"))
		}

		editor := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
		if sel > 0 && sel <= len(u.npLabels) {
			editor = u.npLabelEditor(sel)
		}

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.text(12, font.SemiBold, u.pal.Text2, "标签集")),
					gapW(7),
					rigid(u.badge(itoa(len(u.npLabels)))),
					spacerFlex(),
					rigid(del),
					gapW(10),
					rigid(u.clickBox("np.resetlabels", boxStyle{minH: 20, padX: 6, radius: 5, hover: u.pal.Panel3},
						u.npClearLabels, u.text(11, font.SemiBold, u.pal.Text3, "清空"))),
				)
			}),
			gapH(6),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
			}),
			rigid(editor),
			gapH(13),
		)
	}
}

// addChip renders a dashed "add" tile (solid border approximation).
func (u *UI) addChip(key, label string, on func()) layout.Widget {
	return u.clickBox(key, boxStyle{minH: 30, padX: 8, radius: 7, border: u.pal.Border2,
		hover: u.pal.Panel2, fillX: true}, on, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.icon("plus", 12, u.pal.Text3)),
			gapW(6),
			rigid(u.text(11.5, font.Normal, u.pal.Text3, label)),
		)
	})
}

// ---------- 06 · label manager ----------

func (u *UI) modalLabel(gtx layout.Context) layout.Dimensions {
	if u.sess != nil {
		return u.modalLabelLive(gtx)
	}
	return u.modalLabelDemo(gtx)
}

func (u *UI) modalLabelDemo(gtx layout.Context) layout.Dimensions {
	body := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			rigid(fixedW(unit.Dp(300), u.lmSide())),
			flexed(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(16), Bottom: unit.Dp(16), Left: unit.Dp(20), Right: unit.Dp(20)}.
					Layout(gtx, u.lmEditor())
			}),
		)
	}
	foot := u.footRow("",
		u.button("lm.delete", "删除标签", "trash", btnDanger, btnNormal, nil),
		u.cancelButton(),
		u.primaryButton("lm.save", "保存标签集", "check"))
	return u.modalShell(920, 720, "tag", "标签管理", "城市道路检测数据集 · 6 个标签", body, foot)(gtx)
}

func (u *UI) lmSide() layout.Widget {
	type row struct {
		name string
		col  color.NRGBA
		use  string
		key  string
	}
	rows := []row{
		{"person", c(0xf97316), "1,284", "1"},
		{"car", c(0x3b82f6), "3,906", "2"},
		{"bicycle", c(0x10b981), "842", "3"},
		{"traffic_light", c(0xef4444), "1,120", "4"},
		{"bus", c(0x8b5cf6), "318", "5"},
		{"dog", c(0xec4899), "47", "6"},
	}
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(rows)+3)
		children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(8), Left: unit.Dp(14), Right: unit.Dp(14)}.
				Layout(gtx, u.searchField("lm.search", "搜索标签…"))
		}))
		list := make([]layout.FlexChild, 0, len(rows)*2+1)
		list = append(list, rigid(u.lmRow("lm.row.person", rows[0], true)))
		for _, r := range rows[1:] {
			r := r
			list = append(list, rigid(u.lmRow("lm.row."+r.name, r, false)))
		}
		list = append(list, gapH(4))
		list = append(list, rigid(u.clickBox("lm.new", boxStyle{minH: 32, padX: 8, radius: 8,
			border: u.pal.Border2, hover: u.pal.Panel2, fillX: true}, nil, func(gtx layout.Context) layout.Dimensions {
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
		children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(14), Right: unit.Dp(14)}.
				Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						flexed(u.button("lm.import", "导入标签集", "download", btnSecondary, btnSmall, nil)),
						gapW(8),
						flexed(u.button("lm.export", "导出", "upload", btnSecondary, btnSmall, nil)),
					)
				})
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (u *UI) lmRow(key string, r struct {
	name string
	col  color.NRGBA
	use  string
	key  string
}, active bool) layout.Widget {
	bg := u.pal.Panel
	if active {
		bg = u.pal.PrimarySoft
	}
	return u.clickBox(key, boxStyle{minH: 34, padX: 9, radius: 8, bg: bg, fillX: true,
		hover: u.pal.Panel2}, nil, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.swatch(12, r.col)),
			gapW(9),
			rigid(u.text(12, font.SemiBold, u.pal.Text, r.name)),
			spacerFlex(),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return pxW(gtx.Dp(44), u.textEnd(10, font.Normal, u.pal.Text3, r.use))(gtx)
			}),
			gapW(4),
			rigid(u.keySmall(r.key)),
		)
	})
}

func (u *UI) lmEditor() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.cols(16, u.lmFields(), u.lmPreview())),
			rigid(u.sectionTitle("属性")),
			rigid(u.attrTable()),
			gapH(8),
			rigid(u.button("lm.addattr", "添加属性", "plus", btnGhost, btnSmall, nil)),
			rigid(func(gtx layout.Context) layout.Dimensions {
				paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, maxWidth(gtx), 1)).Op())
				return layout.Dimensions{Size: image.Pt(maxWidth(gtx), 1)}
			}),
			gapH(14),
			rigid(u.cols(12,
				u.toggleRow("lm.visible", "默认可见", true),
				u.toggleRow("lm.lock", "创建后锁定", false),
			)),
			gapH(14),
			rigid(u.notice(noticeBlue, "info", "重命名标签会同步更新该标签下所有已完成标注，不会影响已导出的数据集。")),
		)
	}
}

func (u *UI) lmFields() layout.Widget {
	names := []color.NRGBA{c(0xf97316), c(0x3b82f6), c(0x10b981), c(0xef4444), c(0x8b5cf6), c(0xec4899), c(0x06b6d4), c(0xf59e0b)}
	return func(gtx layout.Context) layout.Dimensions {
		swatches := make([]layout.FlexChild, 0, len(names)*2)
		for i, col := range names {
			if i > 0 {
				swatches = append(swatches, gapW(7))
			}
			active := i == 0
			col := col
			swatches = append(swatches, rigid(u.swatchSelectable("lm.color."+itoa(i), col, active)))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.modalField("标签名称", unit.Dp(12), u.inputField("lm.name", "person", "例如 person"))),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Start}.Layout(gtx,
					rigid(pxW(gtx.Dp(110), u.modalField("快捷键", unit.Dp(12), u.inputField("lm.hotkey", "1", "如 1")))),
					gapW(10),
					flexed(u.modalField("默认形状", unit.Dp(12),
						u.selectBox("lm.shape", []string{"矩形框", "多边形", "关键点"}))),
				)
			}),
			rigid(u.modalField("颜色", unit.Dp(14), func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, swatches...)
			})),
		)
	}
}

func (u *UI) swatchSelectable(key string, col color.NRGBA, active bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		sz := gtx.Dp(24)
		if active {
			strokeRR(gtx, image.Pt(sz+4, sz+4), gtx.Dp(8), 2, u.pal.Primary, color.NRGBA{})
			off := op.Offset(image.Pt(2, 2)).Push(gtx.Ops)
			defer off.Pop()
			fillRR(gtx, image.Pt(sz, sz), gtx.Dp(7), col)
		} else {
			fillRR(gtx, image.Pt(sz, sz), gtx.Dp(7), col)
			return layout.Dimensions{Size: image.Pt(sz, sz)}
		}
		return layout.Dimensions{Size: image.Pt(sz+4, sz+4)}
	}
}

func (u *UI) lmPreview() layout.Widget {
	orange := c(0xf97316)
	return func(gtx layout.Context) layout.Dimensions {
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
						off := op.Offset(image.Pt(x0, y0)).Push(gtx.Ops)
						strokeRR(gtx, image.Pt(bw, bh), 0, 2, orange, withA(orange, 0x1a))
						off.Pop()
						// label tag above the box
						tag := u.box(boxStyle{padX: 6, padY: 2, radius: 3, bg: orange},
							u.text(9.5, font.SemiBold, u.pal.White, "person"))
						mtx := gtx
						mtx.Constraints.Min = image.Point{}
						macro := op.Record(gtx.Ops)
						d := tag(mtx)
						call := macro.Stop()
						toff := op.Offset(image.Pt(x0-2, y0-d.Size.Y)).Push(gtx.Ops)
						call.Add(gtx.Ops)
						toff.Pop()
						// two corner handles
						hsz := gtx.Dp(9)
						for _, hp := range []image.Point{{x0 + bw - hsz/2, y0 - hsz/2}, {x0 + bw - hsz/2, y0 + bh - hsz/2}} {
							hoff := op.Offset(hp).Push(gtx.Ops)
							strokeRR(gtx, image.Pt(hsz, hsz), 2, 2, orange, u.pal.White)
							hoff.Pop()
						}
						return layout.Dimensions{Size: image.Pt(w, h)}
					}),
					gapH(10),
					rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							rigid(u.text(10.5, font.Normal, u.pal.Text3, "使用次数")),
							spacerFlex(),
							rigid(u.text(10.5, font.SemiBold, u.pal.Text, "1,284")),
						)
					}),
				)
			})(gtx)
	}
}

func (u *UI) attrTable() layout.Widget {
	type attr struct{ name, typ, def string }
	rows := []attr{
		{"遮挡", "布尔", "否"},
		{"截断", "布尔", "否"},
		{"清晰度", "枚举 · 高 / 中 / 低", "高"},
	}
	rowW := func(name, typ, def string, head bool) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			bg := u.pal.Panel
			if head {
				bg = u.pal.Panel2
			}
			tc, tw := u.pal.Text, font.Normal
			if head {
				tc, tw = u.pal.Text3, font.SemiBold
			}
			return u.box(boxStyle{minH: 30, padX: 10, bg: bg, fillX: true}, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					flexed(func(gl layout.Context) layout.Dimensions {
						return u.text(ifelseF(head, 10, 11.5), tw, tc, name)(gl)
					}),
					flexed(func(gl layout.Context) layout.Dimensions {
						return u.text(ifelseF(head, 10, 11.5), ifelseW(head, font.SemiBold, font.Normal), u.pal.Text3, typ)(gl)
					}),
					flexed(func(gl layout.Context) layout.Dimensions {
						return u.text(11.5, font.Normal, u.pal.Text, def)(gl)
					}),
					rigid(func(gl layout.Context) layout.Dimensions {
						if head {
							return layout.Dimensions{}
						}
						return u.icon("close", 12, u.pal.Text3)(gl)
					}),
				)
			})(gtx)
		}
	}
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(rows)*2+1)
		children = append(children, rigid(rowW("属性名", "类型", "默认值", true)))
		for i, r := range rows {
			if i > 0 {
				children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
					paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, maxWidth(gtx), 1)).Op())
					return layout.Dimensions{Size: image.Pt(maxWidth(gtx), 1)}
				}))
			}
			r := r
			children = append(children, rigid(rowW(r.name, r.typ, r.def, false)))
		}
		return u.strokeCard(9, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})(gtx)
	}
}

func ifelseF(cond bool, a, b float32) float32 {
	if cond {
		return a
	}
	return b
}

func ifelseW(cond bool, a, b font.Weight) font.Weight {
	if cond {
		return a
	}
	return b
}

// itoa is a tiny helper to avoid importing strconv in call sites.
func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return string(rune('0'+i/10)) + string(rune('0'+i%10))
}

// ---------- 07 · import ----------

func (u *UI) modalImport(gtx layout.Context) layout.Dimensions {
	sub := "将新图片添加到当前工作区"
	if u.sess == nil {
		sub = "选择一个图片文件夹以创建工作区"
	}
	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.importPicker()),
			gapH(14),
			rigid(u.notice(noticeBlue, "info",
				"支持的图片格式：JPG、PNG、BMP、WEBP。已导入过的图片会被跳过，不会重复添加。")),
			gapH(10),
			rigid(u.notice(noticeBlue, "info",
				"若所选文件夹内包含 YOLO / COCO / LabelMe / VOC 标注文件，将连同标注一并导入。")),
		)
	})
	foot := u.footRow("选择文件夹后立即开始导入",
		u.cancelButton(),
		u.button("im.start", "选择文件夹并导入", "arrowRight", btnPrimary, btnNormal,
			func() { u.openBrowse("", ModalImport, u.openOrImportFolder) }))
	return u.modalShell(840, 640, "download", "导入图片", sub, body, foot)(gtx)
}

// importPicker is the static, honest call-to-action shown in the import dialog.
func (u *UI) importPicker() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{radius: 11, bg: u.pal.Panel2, border: u.pal.Border2, padX: 22, padY: 26,
			fillX: true, midX: true}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return u.box(boxStyle{minW: 46, minH: 46, radius: 13, bg: u.pal.PrimarySoft, midX: true},
						u.icon("folder", 23, u.pal.Primary))(gtx)
				}),
				gapH(10),
				rigid(u.text(13, font.SemiBold, u.pal.Text, "选择一个包含图片的文件夹")),
				gapH(4),
				rigid(u.text(11, font.Normal, u.pal.Text3, "子文件夹会被递归扫描并添加到工作区")),
				gapH(13),
				rigid(u.button("im.folder", "选择文件夹", "folder", btnSecondary, btnNormal,
					func() { u.openBrowse("", ModalImport, u.openOrImportFolder) })),
			)
		})(gtx)
	}
}

// ---------- 08 · export ----------

func (u *UI) modalExport(gtx layout.Context) layout.Dimensions {
	if u.sess == nil {
		body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
			// Keep the notice at its natural height. Wrapping it directly as the
			// fill body made the box stretch to the flex share and then add its
			// own padding on top, overflowing and clipping the footer buttons.
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				rigid(u.notice(noticeAmber, "alert", "请先新建或打开一个工作区，然后再导出标注。")),
			)
		})
		foot := u.footRow("", u.cancelButton())
		return u.modalShell(840, 660, "upload", "导出标注", "未打开工作区", body, foot)(gtx)
	}
	st := u.sess.Compute()
	n := u.exportImageCount()
	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		fmtSel := u.sel("ex.format")
		formats := []struct {
			name, sub, icon string
		}{
			{"YOLO", ".txt · 检测", "fileText"},
			{"COCO", ".json · 通用", "database"},
			{"LabelMe", ".json · 多边形", "tag"},
			{"Pascal VOC", ".xml · 检测", "fileText"},
		}
		cards := make([]layout.Widget, 0, len(formats))
		for i, f := range formats {
			i, f := i, f
			cards = append(cards, u.formatCard("ex.fmt."+itoa(i), f.name, f.sub, f.icon, fmtSel == i,
				func() { u.setSel("ex.format", i) }))
		}
		rangeOpts := []string{
			fmt.Sprintf("仅已完成（%d 张）", st.Done),
			fmt.Sprintf("已完成 + 进行中（%d 张）", st.Done+st.InProgress),
			fmt.Sprintf("全部图片（%d 张）", st.Total),
			"当前图片",
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.sectionTitle("导出格式")),
			rigid(u.cols(8, cards...)),
			gapH(14),
			rigid(u.cols(12,
				u.modalField("导出范围", unit.Dp(12), u.selectBox("ex.range", rangeOpts)),
				u.modalField("标签类别", unit.Dp(12), func(gtx layout.Context) layout.Dimensions {
					return u.box(boxStyle{minH: 36, padX: 11, radius: 8, bg: u.pal.Panel,
						border: u.pal.Border2, fillX: true}, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							flexed(u.text(12.5, font.Normal, u.pal.Text,
								fmt.Sprintf("%d 个标签", len(u.sess.Project.Labels)))),
							rigid(u.icon("tag", 14, u.pal.Text3)),
						)
					})(gtx)
				}),
			)),
			rigid(u.modalField("输出目录", unit.Dp(12), u.inputGroup(
				u.inputField("ex.path", "", "选择或输入导出目录"),
				u.button("ex.browse", "浏览", "folder", btnSecondary, btnNormal, func() {
					u.openBrowse(u.ed("ex.path").Text(), ModalExport, func(dir string) {
						u.ed("ex.path").SetText(dir)
					})
				})))),
			rigid(u.cols(16,
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(u.checkRow("ex.copYimg", "复制图片到输出目录", true)),
						gapH(14),
						rigid(u.notice(noticeGreen, "check",
							fmt.Sprintf("将导出 %d 张图片、%d 个标签类别。", n, len(u.sess.Project.Labels)))),
					)
				},
				u.treePreview(fmtSel, u.ed("ex.path").Text(), n),
			)),
		)
	})
	foot := u.footRow("导出不会修改原始工作区数据",
		u.cancelButton(),
		u.button("ex.run", "开始导出", "upload", btnPrimary, btnNormal, func() { u.doExport() }))
	sub := fmt.Sprintf("%s · 已完成 %d / %d", u.sess.Title(), st.Done, st.Total)
	return u.modalShell(840, 660, "upload", "导出标注", sub, body, foot)(gtx)
}

func (u *UI) formatCard(key, name, sub, iconName string, active bool, on func()) layout.Widget {
	bg := u.pal.Panel
	border := u.pal.Border
	if active {
		bg = u.pal.PrimarySoft
		border = u.pal.Primary
	}
	return u.clickBox(key, boxStyle{radius: 9, bg: bg, border: border, padX: 10, padY: 10, fillX: true, midX: true}, on,
		func(gtx layout.Context) layout.Dimensions {
			ibg := u.pal.Panel3
			icol := u.pal.Text2
			if active {
				ibg = u.pal.Primary
				icol = u.pal.White
			}
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return u.box(boxStyle{minW: 26, minH: 26, radius: 7, bg: ibg, midX: true},
						u.icon(iconName, 14, icol))(gtx)
				}),
				gapH(6),
				rigid(u.text(12, font.Bold, u.pal.Text, name)),
				gapH(2),
				rigid(u.text(9.5, font.Normal, u.pal.Text3, sub)),
			)
		})
}

func (u *UI) treePreview(formatIdx int, dir string, n int) layout.Widget {
	root := "export"
	if d := strings.TrimSpace(dir); d != "" {
		if base := filepath.Base(filepath.Clean(d)); base != "" && base != "." {
			root = base
		}
	}
	labels := 0
	if u.sess != nil {
		labels = len(u.sess.Project.Labels)
	}
	var tree string
	switch formatIdx {
	case 1: // COCO
		tree = fmt.Sprintf("%s/\n├── images/  (%d 张)\n└── annotations.json  (%d 类)", root, n, labels)
	case 2: // LabelMe
		tree = fmt.Sprintf("%s/\n├── images/  (%d 张)\n└── *.json  (%d 类)", root, n, labels)
	case 3: // VOC
		tree = fmt.Sprintf("%s/\n├── JPEGImages/  (%d 张)\n└── Annotations/*.xml  (%d 类)", root, n, labels)
	default: // YOLO
		tree = fmt.Sprintf("%s/\n├── images/  (%d 张)\n├── labels/*.txt\n└── data.yaml  (%d 类)", root, n, labels)
	}
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{radius: 9, bg: u.pal.Panel2, border: u.pal.Border, padX: 12, padY: 10, fillX: true},
			func(gtx layout.Context) layout.Dimensions {
				return u.label(10.5, font.Normal, u.pal.Text2, tree).Layout(gtx)
			})(gtx)
	}
}

// gradientTile paints a gradient rounded square with centred content.
func (u *UI) gradientTile(size int, radius int, c1, c2 color.NRGBA, content layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		sz := gtx.Dp(unit.Dp(size))
		gradientRR(gtx, image.Pt(sz, sz), radius, c1, c2)
		macro := op.Record(gtx.Ops)
		mtx := gtx
		mtx.Constraints.Min = image.Point{}
		mtx.Constraints.Max = image.Pt(sz, sz)
		d := layout.Center.Layout(mtx, content)
		call := macro.Stop()
		off := op.Offset(image.Pt((sz-d.Size.X)/2, (sz-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: image.Pt(sz, sz)}
	}
}

package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/EasySI/EasyBZ/internal/domain"
)

// appMark draws the generated application icon at size. It falls back to the
// drawn letter mark when the embedded icon cannot be loaded.
func (u *UI) appMark(size int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if !u.markOK {
			return u.logo(size, float32(size)*0.43, "e")(gtx)
		}
		sceneFill(gtx, u.mark, image.Rect(0, 0, size, size))
		return layout.Dimensions{Size: image.Pt(size, size)}
	}
}

// logo paints the rounded gradient app mark.
func (u *UI) logo(size int, fontPx float32, letter string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := u.label(fontPx, font.Bold, u.pal.White, letter)
		macro := op.Record(gtx.Ops)
		ld := l.Layout(gtx)
		call := macro.Stop()
		gradientRR(gtx, image.Pt(size, size), size*7/24, c(0x6366f1), c(0x06b6d4))
		off := op.Offset(image.Pt((size-ld.Size.X)/2, (size-ld.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: image.Pt(size, size)}
	}
}

// bar renders a full-width chrome bar of the given height with a bottom border.
func (u *UI) bar(height unit.Dp, content layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		d := u.box(boxStyle{minH: height, bg: u.pal.Panel}, content)(gtx)
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, d.Size.Y-1, d.Size.X, d.Size.Y)).Op())
		return d
	}
}

// titleBar renders the window title bar. project may be empty on the welcome
// screen, which hides the project pill.
func (u *UI) titleBar(project, save string) layout.Widget {
	return u.bar(40, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			pill := func(gtx layout.Context) layout.Dimensions {
				if project == "" {
					return layout.Dimensions{}
				}
				return u.box(boxStyle{minH: 21, padX: 9, radius: 6, bg: u.pal.Panel3},
					func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							rigid(u.dot(6, u.pal.Green)),
							gapW(6),
							rigid(u.text(11.5, font.Normal, u.pal.Text2, project)),
						)
					})(gtx)
			}
			var saveW layout.Widget
			if save != "" {
				saveW = u.iconText("check", 13, 6, u.pal.Green,
					u.text(11.5, font.Normal, u.pal.Text3, save))
			} else {
				saveW = func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
			}
			// The central strip is the drag handle for a frameless window.
			center := func(gtx layout.Context) layout.Dimensions {
				dims := layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.appMark(24)),
					gapW(10),
					rigid(u.text(13, font.SemiBold, u.pal.Text, "Easy标注")),
					gapW(10),
					rigid(pill),
					gapW(12),
					rigid(saveW),
					spacerFlex(),
				)
				if !u.nativeDecor {
					defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
					system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
				}
				return dims
			}
			children := make([]layout.FlexChild, 0, 12)
			if project != "" {
				children = append(children,
					rigid(u.iconButton("title.back", "arrowLeft", 30, u.pal.Text2,
						func() { u.titleBack() })), gapW(6))
			}
			children = append(children, layout.Flexed(1, center))
			// Only draw the custom window buttons when the OS is not drawing
			// its own title bar; otherwise they would duplicate the native ones.
			if !u.nativeDecor {
				children = append(children, rigid(u.windowControls()))
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})
	})
}

func (u *UI) windowControls() layout.Widget {
	maxAction := system.ActionMaximize
	if u.winMax {
		maxAction = system.ActionUnmaximize
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.winButton("win.min", "minimize", false, system.ActionMinimize)),
			gapW(2),
			rigid(u.winButton("win.max", "maximize", false, maxAction)),
			gapW(2),
			rigid(u.winButton("win.close", "close", true, system.ActionClose)),
		)
	}
}

func (u *UI) winButton(key, iconName string, close bool, action system.Action) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk(key)
		if u.clicked(gtx, ck) && u.winAction != nil {
			u.winAction(action)
		}
		bg := color.NRGBA{}
		col := u.pal.Text3
		if ck.Hovered() {
			col = u.pal.Text
			bg = u.pal.Panel3
			if close {
				bg = u.pal.RedSoft
				col = c(0xdc2626)
			}
		}
		return ck.Layout(gtx, u.box(boxStyle{minW: 38, minH: 28, radius: 6, bg: bg, midX: true},
			u.icon(iconName, 15, col)))
	}
}

// menuBar renders the application menu strip.
func (u *UI) menuBar() layout.Widget {
	return u.bar(36, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			menu := func(idx int, name string) layout.Widget {
				open := u.menus == idx
				bg := color.NRGBA{}
				fg := u.pal.Text2
				if open {
					bg = u.pal.Panel3
					fg = u.pal.Text
				}
				return u.clickBox("menu."+name, boxStyle{minH: 26, padX: 10, radius: 6, bg: bg, hover: u.pal.Panel3},
					func() {
						if u.menus == idx {
							u.menus = 0
						} else {
							u.menus = idx
						}
					}, u.text(12.5, font.Normal, fg, name))
			}
			themeIcon := "moon"
			if u.dark {
				themeIcon = "sun"
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(menu(1, "文件")),
				rigid(menu(2, "编辑")),
				rigid(menu(3, "视图")),
				rigid(menu(4, "标注")),
				rigid(menu(5, "帮助")),
				spacerFlex(),
				rigid(u.clickBox("menubar.help", boxStyle{minH: 24, padX: 4, radius: 5, hover: u.pal.Panel3},
					func() { u.modal = ModalShortcuts },
					func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							rigid(u.keySmall("F1")), gapW(5),
							rigid(u.text(11.5, font.Normal, u.pal.Text3, "快捷键")),
						)
					})),
				gapW(14),
				rigid(u.clickBox("menubar.theme", boxStyle{minW: 26, minH: 26, radius: 6, hover: u.pal.Panel3, midX: true},
					func() { u.toggleTheme() },
					u.icon(themeIcon, 16, u.pal.Text3))),
				gapW(6),
				rigid(u.clickBox("menubar.settings", boxStyle{minW: 26, minH: 26, radius: 6, hover: u.pal.Panel3, midX: true},
					func() { u.modal = ModalSettings },
					u.icon("settings", 16, u.pal.Text3))),
			)
		})
	})
}

func (u *UI) keySmall(text string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minW: 18, minH: 18, padX: 4, radius: 4, bg: u.pal.Panel3, border: u.pal.Border2, midX: true},
			u.text(9.5, font.SemiBold, u.pal.Text3, text))(gtx)
	}
}

// statusBar lays out the bottom status strip with groups separated by rules.
func (u *UI) statusBar(left, right []layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		d := u.box(boxStyle{minH: 30, bg: u.pal.Panel}, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				children := make([]layout.FlexChild, 0, len(left)*2+len(right)*2+2)
				for i, w := range left {
					if i > 0 {
						children = append(children, gapW(14))
					}
					children = append(children, rigid(w))
				}
				children = append(children, spacerFlex())
				for i, w := range right {
					if i > 0 {
						children = append(children, gapW(14))
					}
					children = append(children, rigid(w))
				}
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
			})
		})(gtx)
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, d.Size.X, 1)).Op())
		return d
	}
}

func (u *UI) statusSep() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, 1, 12)).Op())
		return layout.Dimensions{Size: image.Pt(1, 12)}
	}
}

func (u *UI) statusText(s string) layout.Widget {
	return u.text(10.5, font.Normal, u.pal.Text3, s)
}

func (u *UI) statusBold(s string) layout.Widget {
	return u.text(10.5, font.Medium, u.pal.Text2, s)
}

func (u *UI) statusSaved(time string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.dot(6, u.pal.Green)),
			gapW(6),
			rigid(u.text(10.5, font.Normal, u.pal.GreenText, "已保存")),
		)
	}
}

// ---------- top menu dropdowns ----------

type menuItem struct {
	key, label, hint string
	sep              bool
	on               func()
}

// menuDismiss closes the open menu when clicking anywhere below the menu bar.
func (u *UI) menuDismiss() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		top := gtx.Dp(76)
		W, H := gtx.Constraints.Max.X, gtx.Constraints.Max.Y
		ck := u.clk("menu.dismiss")
		if u.clicked(gtx, ck) {
			u.menus = 0
		}
		off := op.Offset(image.Pt(0, top)).Push(gtx.Ops)
		ck.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(W, H-top)}
		})
		off.Pop()
		return layout.Dimensions{Size: image.Pt(W, H)}
	}
}

func (u *UI) menuPopup() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		defs := u.menuDefs()
		if u.menus < 1 || u.menus > len(defs) {
			return layout.Dimensions{}
		}
		items := defs[u.menus-1]
		x := gtx.Dp(unit.Dp(10 + (u.menus-1)*46))
		y := gtx.Dp(unit.Dp(76))
		w := gtx.Dp(unit.Dp(224))
		off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
		defer off.Pop()
		d := u.box(boxStyle{minW: unit.Dp(224), radius: 9, bg: u.pal.Panel, border: u.pal.Border2,
			padX: 5, padY: 5}, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = w
			gtx.Constraints.Max.X = w
			children := make([]layout.FlexChild, 0, len(items)*2)
			for _, it := range items {
				it := it
				if it.sep {
					children = append(children, rigid(u.hdivider(w-10, u.pal.Border)))
					continue
				}
				fg := u.pal.Text
				if it.on == nil {
					fg = u.pal.Text3
				}
				children = append(children, rigid(u.clickBox("menu.item."+it.key,
					boxStyle{minH: 30, padX: 9, radius: 6, hover: u.pal.Panel2, fillX: true},
					func() {
						if it.on != nil {
							it.on()
						}
						u.menus = 0
					},
					func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							rigid(u.text(12, font.Normal, fg, it.label)),
							spacerFlex(),
							rigid(u.text(10.5, font.Normal, u.pal.Text3, it.hint)),
						)
					})))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})(gtx)
		return d
	}
}

func (u *UI) menuDefs() [][]menuItem {
	hasSess := u.sess != nil
	maybe := func(ok bool, f func()) func() {
		if ok {
			return f
		}
		return nil
	}
	cross := u.initBool("view.cross", false)
	onOff := func(b bool) string {
		if b {
			return "开"
		}
		return "关"
	}
	file := []menuItem{
		{key: "new", label: "新建工作区", on: func() { u.modal = ModalNewProject }},
		{key: "open", label: "打开工作区…", on: func() { u.openBrowse("", ModalNone, u.openOrImportFolder) }},
		{sep: true},
		{key: "import", label: "导入图片…", hint: "Ctrl+I", on: u.startImport},
		{key: "convert", label: "图片格式转换…", on: func() { u.openConvertPage() }},
		{key: "export", label: "导出标注…", hint: "Ctrl+E", on: maybe(hasSess, func() { u.modal = ModalExport })},
		{key: "save", label: "立即保存", hint: "Ctrl+S", on: maybe(hasSess, u.saveNow)},
		{sep: true},
		{key: "crop", label: "裁剪并另存为图片…", on: maybe(hasSess, u.startCrop)},
		{key: "bake", label: "标注另存为图片…", on: maybe(hasSess, u.bakeCurrent)},
		{sep: true},
		{key: "welcome", label: "返回欢迎页", on: func() { u.closeToWelcome() }},
	}
	edit := []menuItem{
		{key: "undo", label: "撤销", hint: "Ctrl+Z", on: maybe(hasSess, u.undo)},
		{key: "redo", label: "重做", hint: "Ctrl+Shift+Z", on: maybe(hasSess, u.redo)},
		{sep: true},
		{key: "del", label: "删除选中对象", hint: "Del", on: maybe(hasSess, u.deleteSelected)},
	}
	view := []menuItem{
		{key: "zin", label: "放大", hint: "Ctrl++", on: func() { u.zoomStep(25) }},
		{key: "zout", label: "缩小", hint: "Ctrl+-", on: func() { u.zoomStep(-25) }},
		{key: "fit", label: "适应窗口", on: func() { u.zoomPct = 100 }},
		{sep: true},
		{key: "stats", label: "统计与质检", on: maybe(hasSess, u.openStatistics)},
		{sep: true},
		{key: "cross", label: "显示十字线", hint: onOff(cross.Value), on: func() { cross.Value = !cross.Value }},
		{sep: true},
		{key: "theme", label: "切换主题", on: func() { u.toggleTheme() }},
	}
	var ann []menuItem
	for i, t := range toolsForMode(u.mode) {
		i := i
		ann = append(ann, menuItem{key: "tool" + itoa(i), label: t.label, hint: t.key,
			on: maybe(hasSess, func() { u.tool = i })})
	}
	ann = append(ann,
		menuItem{sep: true},
		menuItem{key: "labels", label: "管理标签…", on: maybe(hasSess, func() { u.modal = ModalLabel })},
		menuItem{key: "done", label: "完成并下一张", hint: "Enter",
			on: maybe(hasSess, func() { u.statusAndNext(domain.StatusDone) })},
		menuItem{key: "skip", label: "跳过当前图片",
			on: maybe(hasSess, func() { u.statusAndNext(domain.StatusSkipped) })},
	)
	help := []menuItem{
		{key: "keys", label: "快捷键", hint: "F1", on: func() { u.modal = ModalShortcuts }},
		{key: "about", label: "关于 Easy标注", on: func() { u.modal = ModalAbout }},
	}
	return [][]menuItem{file, edit, view, ann, help}
}

package ui

import (
	"image"
	"image/color"
	"runtime"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"github.com/EasySI/EasyBZ/internal/config"
	"github.com/EasySI/EasyBZ/internal/version"
)

// ---------- 10 · settings ----------

func (u *UI) modalSettings(gtx layout.Context) layout.Dimensions {
	nav := []struct{ icon, label string }{
		{"sliders", "常规"},
		{"palette", "外观"},
		{"database", "存储与备份"},
		{"keyboard", "快捷键"},
		{"info", "关于"},
	}
	cur := u.sel("set.nav")
	body := func(gtx layout.Context) layout.Dimensions {
		items := make([]layout.FlexChild, 0, len(nav)+1)
		for i, it := range nav {
			i, it := i, it
			items = append(items, rigid(u.settingsNavItem("set.nav."+it.label, it.icon, it.label, i == cur,
				func() { u.setSel("set.nav", i) })))
		}
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			rigid(fixedW(unit.Dp(196), func(gtx layout.Context) layout.Dimensions {
				return u.box(boxStyle{bg: u.pal.Panel2, fillX: true}, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(12), Left: unit.Dp(10), Right: unit.Dp(10)}.
						Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx, items...)
						})
				})(gtx)
			})),
			flexed(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(14), Bottom: unit.Dp(14), Left: unit.Dp(22), Right: unit.Dp(22)}.
					Layout(gtx, u.settingsContent())
			}),
		)
	}
	foot := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.button("set.reset", "恢复默认", "history", btnGhost, btnNormal, func() { u.resetSettings() })),
			spacerFlex(),
			rigid(u.cancelButton()),
			gapW(10),
			rigid(u.button("set.save", "保存设置", "check", btnPrimary, btnNormal, func() { u.saveSettings() })),
		)
	}
	return u.modalShell(840, 680, "settings", "设置", "偏好保存在本地，随工作区独立生效", body, foot)(gtx)
}

func (u *UI) settingsNavItem(key, iconName, label string, active bool, on func()) layout.Widget {
	bg := color.NRGBA{}
	fg := u.pal.Text2
	w := font.Normal
	if active {
		bg = u.pal.Panel
		fg = u.pal.Primary
		w = font.SemiBold
	}
	return u.clickBox(key, boxStyle{minH: 34, padX: 10, radius: 7, bg: bg, hover: u.pal.Panel3, fillX: true},
		on, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.icon(iconName, 15, fg)),
				gapW(9),
				rigid(u.text(12, w, fg, label)),
			)
		})
}

// settingsContent renders the panel for the currently selected settings tab.
func (u *UI) settingsContent() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		var group layout.Widget
		switch u.sel("set.nav") {
		case 1:
			group = u.settingGroup("外观", []layout.Widget{
				u.settingRow("主题", "深色模式适合长时间标注",
					u.segmented("set.theme", []string{"浅色", "深色", "跟随系统"})),
			})
		case 2:
			cfgPath, err := config.Path()
			if err != nil {
				cfgPath = "不可用"
			}
			root := "未打开工作区"
			if u.sess != nil && u.sess.WS != nil {
				root = u.sess.WS.Root
			}
			group = u.settingGroup("存储与备份", []layout.Widget{
				u.settingRow("配置文件", "主题与偏好保存在此文件", u.settingValue(cfgPath)),
				u.settingRow("当前工作区", "图片与标注数据的目录", u.settingValue(root)),
			})
		case 3:
			group = u.settingGroup("快捷键", []layout.Widget{
				u.settingRow("键盘操作一览", "查看全部快捷键与鼠标操作",
					u.button("set.shortcuts", "查看快捷键", "keyboard", btnSecondary, btnSmall,
						func() { u.modal = ModalShortcuts })),
			})
		case 4:
			group = u.settingGroup("关于 Easy标注", []layout.Widget{
				u.settingRow("版本", runtime.GOOS+" / "+runtime.GOARCH, u.settingValue(version.Version)),
				u.settingRow("更多信息", "许可、依赖与项目信息",
					u.button("set.about", "打开关于", "info", btnSecondary, btnSmall,
						func() { u.modal = ModalAbout })),
			})
		default:
			group = u.settingGroup("常规", []layout.Widget{
				u.settingRow("缩略图大小", "图像列表缩略图的缓存尺寸",
					u.segmented("set.thumb", []string{"120 px", "160 px", "240 px"})),
			})
		}
		return group(gtx)
	}
}

// settingValue renders a read-only text value for a setting row.
func (u *UI) settingValue(s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(260))
		return u.box(boxStyle{minH: 32, padX: 9, radius: 7, bg: u.pal.Panel2, border: u.pal.Border},
			func(gtx layout.Context) layout.Dimensions {
				return u.textTrunc(11, font.Normal, u.pal.Text2, s, 1)(gtx)
			})(gtx)
	}
}

func (u *UI) settingGroup(title string, rows []layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(rows)+1)
		children = append(children, rigid(u.sectionTitle(title)))
		for _, r := range rows {
			children = append(children, rigid(r))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (u *UI) settingRow(title, desc string, control layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w := maxWidth(gtx)
		d := layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					flexed(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							rigid(u.text(12, font.Medium, u.pal.Text, title)),
							gapH(2),
							rigid(u.text(10.5, font.Normal, u.pal.Text3, desc)),
						)
					}),
					gapW(14),
					rigid(control),
				)
			})
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, d.Size.Y-1, w, d.Size.Y)).Op())
		return d
	}
}

// ---------- 11 · shortcuts ----------

// scEntry is one shortcut row and scGroup a titled cluster of them.
type scEntry struct {
	label string
	keys  []string
}

type scGroup struct {
	title string
	rows  []scEntry
}

// shortcutGroups lists only the bindings actually handled by the app.
func shortcutGroups() []scGroup {
	return []scGroup{
		{"导航", []scEntry{
			{"上一张图片", []string{"A", "~或", "←"}},
			{"下一张图片", []string{"D", "~或", "→"}},
		}},
		{"工具", []scEntry{
			{"选择 / 移动", []string{"V"}},
			{"矩形框", []string{"R"}},
			{"多边形", []string{"P"}},
			{"关键点", []string{"K"}},
			{"折线", []string{"L"}},
		}},
		{"标签", []scEntry{
			{"按序号选择标签", []string{"1", "~…", "9"}},
		}},
		{"编辑", []scEntry{
			{"撤销", []string{"Ctrl", "~+", "Z"}},
			{"重做", []string{"Ctrl", "~+", "Y"}},
			{"删除选中对象", []string{"Del", "~或", "⌫"}},
			{"完成当前多边形", []string{"双击", "~或", "右键", "~或", "Enter"}},
			{"取消当前操作", []string{"Esc"}},
		}},
		{"文件", []scEntry{
			{"立即保存", []string{"Ctrl", "~+", "S"}},
		}},
		{"鼠标", []scEntry{
			{"拖拽绘制矩形", []string{"拖动"}},
			{"选择 / 移动对象", []string{"单击", "~+", "拖动"}},
			{"多边形逐点添加", []string{"单击"}},
			{"完成多边形", []string{"双击", "~或", "右键", "~或", "点首点"}},
			{"滚轮缩放画布", []string{"滚轮"}},
			{"放大后平移", []string{"长按拖动"}},
		}},
	}
}

// filterShortcuts keeps the rows whose label or keys match the query.
func filterShortcuts(groups []scGroup, query string) []scGroup {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return groups
	}
	var out []scGroup
	for _, g := range groups {
		var rows []scEntry
		for _, r := range g.rows {
			hay := strings.ToLower(r.label)
			for _, k := range r.keys {
				hay += " " + strings.ToLower(strings.TrimPrefix(k, "~"))
			}
			if strings.Contains(hay, query) {
				rows = append(rows, r)
			}
		}
		if len(rows) > 0 {
			out = append(out, scGroup{title: g.title, rows: rows})
		}
	}
	return out
}

func (u *UI) modalShortcuts(gtx layout.Context) layout.Dimensions {
	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		groups := filterShortcuts(shortcutGroups(), u.ed("sc.search").Text())
		col := func(gs []scGroup) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				children := make([]layout.FlexChild, 0, len(gs)*2)
				for i, g := range gs {
					g := g
					if i > 0 {
						children = append(children, gapH(12))
					}
					rows := make([]layout.Widget, 0, len(g.rows))
					for _, r := range g.rows {
						rows = append(rows, u.scRow(r.label, r.keys))
					}
					children = append(children, rigid(u.scGroup(g.title, rows)))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
			}
		}
		mid := (len(groups) + 1) / 2
		var leftGs, rightGs []scGroup
		if len(groups) > 0 {
			leftGs, rightGs = groups[:mid], groups[mid:]
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.searchField("sc.search", "搜索操作或按键…")),
			gapH(12),
			rigid(u.cols(22, col(leftGs), col(rightGs))),
		)
	})
	foot := u.footRow("快捷键为固定方案，暂不支持自定义",
		u.primaryButton("sc.ok", "知道了", ""))
	return u.modalShell(840, 720, "keyboard", "快捷键", "键盘流操作，尽量不离开画布", body, foot)(gtx)
}

func (u *UI) scGroup(title string, rows []layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(rows)+2)
		children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(7)}.Layout(gtx, u.text(10.5, font.Bold, u.pal.Text3, title))
		}))
		for _, r := range rows {
			children = append(children, rigid(r))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (u *UI) scRow(label string, keys []string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w := maxWidth(gtx)
		d := layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				children := make([]layout.FlexChild, 0, len(keys)*2+2)
				children = append(children, rigid(u.text(11.5, font.Normal, u.pal.Text2, label)))
				children = append(children, spacerFlex())
				for _, k := range keys {
					k := k
					if len(k) > 0 && k[0] == '~' {
						children = append(children, rigid(u.text(9, font.Normal, u.pal.Text3, k[1:])))
					} else {
						children = append(children, rigid(u.keyCap(k)))
					}
				}
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
			})
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, d.Size.Y-1, w, d.Size.Y)).Op())
		return d
	}
}

// ---------- 12 · AI assist ----------

func (u *UI) modalAI(gtx layout.Context) layout.Dimensions {
	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.notice(noticeAmber, "sparkles", "AI 辅助标注尚未实现，当前版本需要手动标注。")),
			gapH(12),
			rigid(u.notice(noticeBlue, "cpu", "未来版本计划在本地运行模型，图片不会上传到任何服务器。")),
		)
	})
	foot := u.footRow("", u.primaryButton("ai.ok", "知道了", ""))
	return u.modalShell(560, 320, "sparkles", "AI 辅助标注", "开发中", body, foot)(gtx)
}

// ---------- 13 · about ----------

func (u *UI) modalAbout(gtx layout.Context) layout.Dimensions {
	body := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = 0
		return layout.Inset{Top: unit.Dp(26), Bottom: unit.Dp(26), Left: unit.Dp(32), Right: unit.Dp(32)}.
			Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = 0
				para := u.label(12, font.Normal, u.pal.Text2, "　　Easy标注（EasyBZ）是一款为个人打造、开箱即用的跨平台图像标注工具。基于纯 Go 构建，完全离线运行，无需账号、无需联网，隐私可控；所有图片与标注数据均保存在本地工作区，随开随用、迁移便捷。内置矩形框、多边形、关键点与折线等常用工具，覆盖目标检测、实例分割与掩码标注等多种任务；键盘流快捷键搭配滚轮缩放与长按拖拽平移，标注高效而流畅。原生兼容 YOLO / COCO / LabelMe / Pascal VOC，导入即用、导出即训。")
				para.Alignment = text.Start
				para.LineHeightScale = 1.5 // 1.5x line spacing for readability
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return u.gradientTile(62, gtx.Dp(17), u.pal.Primary, u.pal.Cyan,
							u.text(27, font.Bold, u.pal.White, "E"))(gtx)
					}),
					gapH(12),
					rigid(u.text(21, font.Bold, u.pal.Text, "Easy标注")),
					gapH(3),
					rigid(u.text(11, font.Normal, u.pal.Text3, "EASYBZ · 个人版")),
					gapH(10),
					rigid(u.pill(version.Version, pillIndigo, false)),
					gapH(16),
					rigid(func(gtx layout.Context) layout.Dimensions {
						// Span the full inner width so the paragraph is left-aligned
						// against the dialog padding instead of centered.
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return para.Layout(gtx)
					}),
					gapH(18),
					rigid(u.aboutList()),
					gapH(16),
					rigid(u.text(10.5, font.Normal, u.pal.Text3, "Made for solo annotators · 完全本地运行")),
				)
			})
	}
	foot := u.footRow("@(C)Copyright 2027-2037, Mr.WenC", u.primaryButton("ab.close", "关闭", ""))
	return u.modalShell(680, 660, "info", "关于", "EasyBZ · Easy标注", body, foot)(gtx)
}

func (u *UI) aboutList() layout.Widget {
	rows := [][2]string{
		{"版本号", version.Version},
		{"发布日期", version.ReleaseDate},
		{"平台", runtime.GOOS + " / " + runtime.GOARCH},
		{"开源许可", "MIT License"},
	}
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(rows)*2)
		for i, r := range rows {
			if i > 0 {
				children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
					paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, maxWidth(gtx), 1)).Op())
					return layout.Dimensions{Size: image.Pt(maxWidth(gtx), 1)}
				}))
			}
			r := r
			children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
				return u.box(boxStyle{minH: 32, padX: 12, bg: u.pal.Panel2, fillX: true},
					func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							rigid(u.text(11, font.Normal, u.pal.Text3, r[0])),
							spacerFlex(),
							rigid(u.text(11, font.Medium, u.pal.Text, r[1])),
						)
					})(gtx)
			}))
		}
		return u.strokeCard(10, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})(gtx)
	}
}

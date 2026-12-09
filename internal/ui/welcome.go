package ui

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/EasySI/EasyBZ/internal/session"
	"github.com/EasySI/EasyBZ/internal/version"
)

// recentInfo summarises a workspace shown on the welcome screen.
type recentInfo struct {
	title   string
	total   int
	done    int
	annos   int
	updated string
	ok      bool
}

// recentStats loads a recent workspace once and caches the summary.
func (u *UI) recentStats(path string) recentInfo {
	if ri, ok := u.recentCache[path]; ok {
		return ri
	}
	ri := recentInfo{title: filepath.Base(filepath.Clean(path))}
	if s, err := session.Open(path); err == nil {
		st := s.Compute()
		ri.title = s.Title()
		ri.total = st.Total
		ri.done = st.Done
		ri.annos = st.Annotations
		ri.ok = true
		if !s.Project.UpdatedAt.IsZero() {
			ri.updated = s.Project.UpdatedAt.Local().Format("01-02 15:04")
		}
	}
	u.recentCache[path] = ri
	return ri
}

func (u *UI) openWorkspace(mode WorkspaceMode, project string) {
	u.mode = mode
	u.project = project
	u.screen = ScreenWorkspace
	switch mode {
	case ModeSegmentation:
		u.tool = 2
	case ModeMask:
		u.tool = 1
	default:
		u.tool = 1
	}
	u.setSel("ws.tab", 0)
	u.setSel("ws.label", 0)
}

func (u *UI) welcome(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		rigid(u.titleBar("", "")),
		flexed(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				rigid(u.welcomeLeft()),
				flexed(u.welcomeRight()),
			)
		}),
	)
}

func (u *UI) welcomeLeft() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w := gtx.Dp(552)
		gtx.Constraints.Min.X = w
		gtx.Constraints.Max.X = w
		h := gtx.Constraints.Max.Y
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				return u.welcomeLeftBG(gtx)
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				if img, ok := u.scenes["welcome_art"]; ok {
					off := op.Offset(image.Pt(w-448, h-88-290)).Push(gtx.Ops)
					sceneFill(gtx, img, image.Rect(0, 0, 460, 290))
					off.Pop()
				}
				return layout.Dimensions{}
			}),
			layout.Stacked(u.welcomeLeftContent()),
		)
	}
}

func (u *UI) welcomeLeftBG(gtx layout.Context) layout.Dimensions {
	w := maxWidth(gtx)
	h := gtx.Constraints.Max.Y
	gradientRR(gtx, image.Pt(w, h), 0, c(0x312e81), c(0x0f172a))
	defer clip.Rect(image.Rect(0, 0, w, h)).Push(gtx.Ops).Pop()
	// Cyan glow in the upper right.
	glowR := 240
	cx, cy := w-60, -40
	paint.FillShape(gtx.Ops, withA(c(0x22d3ee), 0x24),
		clip.UniformRRect(image.Rect(cx-glowR, cy-glowR, cx+glowR, cy+glowR), glowR).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, withA(c(0x22d3ee), 0x20),
		clip.UniformRRect(image.Rect(cx-160, cy-160, cx+160, cy+160), 160).Op(gtx.Ops))
	// Faint grid.
	grid := withA(u.pal.White, 0x12)
	for x := 34; x < w; x += 34 {
		paint.FillShape(gtx.Ops, grid, clip.Rect(image.Rect(x, 0, x+1, h)).Op())
	}
	for y := 34; y < h; y += 34 {
		paint.FillShape(gtx.Ops, grid, clip.Rect(image.Rect(0, y, w, y+1)).Op())
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

func (u *UI) welcomeLeftContent() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(52), Bottom: unit.Dp(52), Left: unit.Dp(52), Right: unit.Dp(40)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.appMark(46)),
						gapW(12),
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								rigid(u.text(21, font.Bold, u.pal.White, "Easy标注")),
								rigid(u.text(10.5, font.Normal, withA(u.pal.White, 0x8c), "EASYBZ")),
							)
						}),
					)
				}),
				gapH(54),
				rigid(u.text(42, font.Bold, u.pal.White, "让标注")),
				rigid(u.gradientText("快一点，再快一点", 42, font.Bold, c(0xa5b4fc), c(0x67e8f9))),
				gapH(16),
				rigid(u.limitWidth(390, func(gtx layout.Context) layout.Dimensions {
					l := u.label(13.5, font.Normal, withA(u.pal.White, 0xad),
						"为个人而生的跨平台图像标注工具。纯 Go 构建，完全离线，键盘流操作，兼容主流数据集格式，内置视频抽帧与图片格式转换。")
					return l.Layout(gtx)
				})),
				gapH(22),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.featureChip("cpu", "纯 Go · 轻量")),
						gapW(8),
						rigid(u.featureChip("database", "本地优先")),
						gapW(8),
						rigid(u.featureChip("globe", "三平台")),
						gapW(8),
						rigid(u.featureChip("layers", "多格式")),
					)
				}),
				spacerFlex(),
				rigid(func(gtx layout.Context) layout.Dimensions {
					dim := withA(u.pal.White, 0x73)
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.text(10.5, font.Normal, dim, version.Version)),
						gapW(12),
						rigid(u.dot(3, dim)),
						gapW(12),
						rigid(u.text(10.5, font.Normal, dim, "Windows / Linux / macOS")),
					)
				}),
			)
		})
	}
}

func (u *UI) gradientText(s string, size float32, weight font.Weight, c1, c2 color.NRGBA) layout.Widget {
	runes := []rune(s)
	children := make([]layout.FlexChild, 0, len(runes))
	for i, r := range runes {
		t := float32(0)
		if len(runes) > 1 {
			t = float32(i) / float32(len(runes)-1)
		}
		children = append(children, rigid(u.text(size, weight, mix(c1, c2, t), string(r))))
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
	}
}

func (u *UI) featureChip(iconName, label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		col := withA(u.pal.White, 0xd1)
		return u.box(boxStyle{minH: 28, padX: 10, radius: 14,
			bg: withA(u.pal.White, 0x17), border: withA(u.pal.White, 0x21)}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.icon(iconName, 13, c(0x67e8f9))),
				gapW(6),
				rigid(u.text(11, font.Normal, col, label)),
			)
		})(gtx)
	}
}

func (u *UI) limitWidth(dp unit.Dp, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(dp))
		gtx.Constraints.Min.X = 0
		return w(gtx)
	}
}

func (u *UI) welcomeRight() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(46), Bottom: unit.Dp(30), Left: unit.Dp(54), Right: unit.Dp(54)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				rigid(u.text(25, font.Bold, u.pal.Text, "开始标注")),
				gapH(6),
				rigid(u.text(12.5, font.Normal, u.pal.Text3, "选择最近的工作区，或创建新的标注项目。")),
				gapH(22),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.button("welcome.new", "新建工作区", "plus", btnPrimary, btnLarge,
							func() { u.modal = ModalNewProject })),
						gapW(10),
						rigid(u.button("welcome.open", "打开工作区", "folder", btnSecondary, btnLarge,
							func() { u.openBrowse("", ModalNone, u.openOrImportFolder) })),
						gapW(10),
						rigid(u.button("welcome.video", "视频转图片", "play", btnSoft, btnLarge,
							func() { u.openVideoPage() })),
						gapW(10),
						rigid(u.button("welcome.convert", "图片格式转换", "image", btnSoft, btnLarge,
							func() { u.openConvertPage() })),
					)
				}),
				gapH(28),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.text(11, font.Bold, u.pal.Text3, "最近的工作区")),
						spacerFlex(),
						rigid(u.clickBox("welcome.all", boxStyle{padX: 2, minH: 18, hover: u.pal.Panel3},
							func() { u.openBrowse("", ModalNone, u.openOrImportFolder) },
							u.text(11.5, font.SemiBold, u.pal.Primary, "查看全部 →"))),
					)
				}),
				gapH(10),
				rigid(u.welcomeRecents()),
				gapH(14),
				rigid(u.noticeBlue()),
				gapH(22),
				rigid(u.text(11, font.Bold, u.pal.Text3, "快速上手")),
				gapH(10),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						flexed(u.quickCard("welcome.quick1", "folder", u.pal.PrimarySoft, u.pal.Primary,
							"导入图片", "选择图片文件夹，自动建立工作区",
							u.startImport)),
						gapW(10),
						flexed(u.quickCard("welcome.quick2", "keyboard", u.pal.GreenSoft, u.pal.Green,
							"键盘流标注", "数字键切标签，R / P / K 快速建形",
							func() { u.modal = ModalShortcuts })),
						gapW(10),
						flexed(u.quickCard("welcome.quick3", "upload", u.pal.AmberSoft, u.pal.Amber,
							"一键导出", "YOLO / COCO / LabelMe / VOC",
							func() { u.modal = ModalExport })),
					)
				}),
				spacerFlex(),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.footLink("welcome.settings", "settings", "设置", func() { u.modal = ModalSettings })),
						gapW(18),
						rigid(u.footLink("welcome.about", "info", "关于", func() { u.modal = ModalAbout })),
						spacerFlex(),
						rigid(u.keySmall("F1")),
						gapW(6),
						rigid(u.text(11, font.Normal, u.pal.Text3, "快捷键")),
						gapW(18),
						rigid(u.text(11, font.Normal, u.pal.Text3, "简体中文")),
					)
				}),
			)
		})
	}
}

// welcomeRecents renders the saved recent workspaces, or a hint when empty.
func (u *UI) welcomeRecents() layout.Widget {
	paths := u.cfg.RecentProjects
	if len(paths) > 3 {
		paths = paths[:3]
	}
	return func(gtx layout.Context) layout.Dimensions {
		if len(paths) == 0 {
			return u.box(boxStyle{fillX: true, minH: 84, padX: 14, padY: 14, radius: 11,
				bg: u.pal.Panel2, border: u.pal.Border}, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.text(12, font.Medium, u.pal.Text2, "还没有打开过工作区")),
					gapH(4),
					rigid(u.text(10.5, font.Normal, u.pal.Text3, "新建工作区或打开一个已有文件夹即可开始标注。")),
				)
			})(gtx)
		}
		children := make([]layout.FlexChild, 0, len(paths)*2)
		for i, p := range paths {
			i, p := i, p
			if i > 0 {
				children = append(children, gapH(9))
			}
			ri := u.recentStats(p)
			pct := float32(0)
			if ri.total > 0 {
				pct = float32(ri.done) / float32(ri.total)
			}
			status, statusKind := "工作区", pillGray
			if !ri.ok {
				status = "无法读取"
			} else if ri.total > 0 && ri.done >= ri.total {
				status, statusKind = "已完成", pillGreen
			} else if ri.done > 0 {
				status, statusKind = "进行中", pillAmber
			}
			pctLabel := "—"
			meta := ""
			if ri.ok && ri.total > 0 {
				pctLabel = fmt.Sprintf("%d / %d", ri.done, ri.total)
				meta = fmt.Sprintf("%d 张", ri.total)
			}
			children = append(children, rigid(u.recentCard("welcome.recent."+p, "street", ri.title, statusKind,
				status, p, pct, pctLabel, meta, ri.updated,
				func() { u.openWorkspacePath(p) })))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (u *UI) recentCard(key, scene, name string, pk pillKind, status, path string, pct float32, pctLabel, meta, when string, on func()) layout.Widget {
	return u.clickBox(key, boxStyle{fillX: true, minH: 84, padX: 10, radius: 11, bg: u.pal.Panel,
		border: u.pal.Border, hover: u.pal.Panel2}, on, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				defer clip.UniformRRect(image.Rect(0, 0, 112, 63), 7).Push(gtx.Ops).Pop()
				if img, ok := u.scenes[scene]; ok {
					sceneCover(gtx, img, image.Rect(0, 0, 112, 63))
				}
				return layout.Dimensions{Size: image.Pt(112, 63)}
			}),
			gapW(12),
			flexed(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							rigid(u.textTrunc(12.5, font.SemiBold, u.pal.Text, name, 1)),
							gapW(7),
							rigid(u.pill(status, pk, false)),
						)
					}),
					gapH(2),
					rigid(u.textTrunc(10.5, font.Normal, u.pal.Text3, path, 1)),
					gapH(7),
					rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							flexed(u.progress(pct, 4)),
							gapW(8),
							rigid(u.text(10, font.Normal, u.pal.Text3, pctLabel)),
						)
					}),
				)
			}),
			gapW(12),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.End}.Layout(gtx,
					rigid(u.text(11, font.SemiBold, u.pal.Text2, meta)),
					gapH(2),
					rigid(u.text(10, font.Normal, u.pal.Text3, when)),
				)
			}),
		)
	})
}

func (u *UI) noticeBlue() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{fillX: true, minH: 38, padX: 11, padY: 9, radius: 8,
			bg: u.pal.BlueSoft, border: withA(u.pal.Blue, 0x55)}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.icon("info", 15, u.pal.BlueText)),
				gapW(9),
				rigid(u.text(11, font.Normal, u.pal.BlueText, "使用「导入图片」选择图片文件夹，即可创建工作区并开始标注。")),
			)
		})(gtx)
	}
}

func (u *UI) quickCard(key, iconName string, iconBG, iconFG color.NRGBA, title, desc string, on func()) layout.Widget {
	return u.clickBox(key, boxStyle{fillX: true, minH: 104, padX: 13, padY: 13, radius: 11,
		bg: u.pal.Panel2, border: u.pal.Border, hover: u.pal.Panel3}, on, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return u.box(boxStyle{minW: 28, minH: 28, radius: 8, bg: iconBG, midX: true}, u.icon(iconName, 15, iconFG))(gtx)
			}),
			gapH(10),
			rigid(u.text(12, font.SemiBold, u.pal.Text, title)),
			gapH(4),
			rigid(u.text(10.5, font.Normal, u.pal.Text3, desc)),
		)
	})
}

func (u *UI) footLink(key, iconName, label string, on func()) layout.Widget {
	return u.clickBox(key, boxStyle{padX: 3, minH: 20, radius: 5, hover: u.pal.Panel3}, on,
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.icon(iconName, 14, u.pal.Text2)),
				gapW(5),
				rigid(u.text(11, font.Medium, u.pal.Text2, label)),
			)
		})
}

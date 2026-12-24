package ui

import (
	"image"
	"image/color"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/EasySI/EasyBZ/internal/domain"
)

type wsTool struct {
	label, icon, key string
}

type wsLabel struct {
	name   string
	col    color.NRGBA
	hotkey string
	active bool
}

type wsThumb struct {
	name, sub, count, kind string
	scene                  string
	path                   string // absolute image path for the real thumbnail
	recIndex               int    // index into the live session records
	done, active           bool
}

type wsRow struct {
	id               string
	name, meta, icon string
	col              color.NRGBA
	active           bool
}

type wsSpec struct {
	project, saveTime string
	mode              WorkspaceMode

	fileName, dims, countBadge, indexLabel string
	progressPct                            float32
	progLeft, progRight                    string
	filterTotal, filterOpen                string
	filterProg, filterDone                 string

	thumbScene string
	thumbs     []wsThumb

	statusLabel string
	statusKind  pillKind
	visible     string

	tools      []wsTool
	toolActive int

	canvasIcons1, canvasIcons2 []string
	zoom, coordX, coordY       string

	tab0 string

	labels  []wsLabel
	objName string
	objSub  string
	objIcon string
	objCol  color.NRGBA
	objPill string
	props   [4][2]string
	rows    []wsRow
}

// workspaceSpec returns the data model for the workspace screen. When a project
// is open it is derived from the live session; otherwise the bundled demo data
// keeps the design-preview screenshots intact.
func (u *UI) workspaceSpec() wsSpec {
	if u.sess != nil {
		return u.liveSpec()
	}
	return u.demoSpec()
}

func (u *UI) demoSpec() wsSpec {
	orange := c(0xf97316)
	switch u.mode {
	case ModeSegmentation:
		return wsSpec{
			project: "城市道路分割数据集", saveTime: "15:06", mode: u.mode,
			fileName: "segment_000076.jpg", dims: "1920 × 1080", countBadge: "76 / 240",
			indexLabel: "第 76 / 240 张", progressPct: 0.31,
			progLeft: "已标注 74", progRight: "进行中 3",
			filterTotal: "全部 240", filterOpen: "未标注 163", filterProg: "进行中 3", filterDone: "已完成 74",
			thumbScene: "street",
			thumbs: []wsThumb{
				{"segment_000076.jpg", "1920 × 1080 · 15:05", "4 个区域", "polygon", "street", "", 0, true, true},
				{"segment_000075.jpg", "1920 × 1080 · 15:04", "5 个区域", "polygon", "street", "", 0, true, false},
				{"segment_000074.jpg", "1920 × 1080 · 15:03", "2 个区域", "polygon", "street", "", 0, false, false},
				{"segment_000073.jpg", "1920 × 1080 · 15:02", "4 个区域", "polygon", "street", "", 0, true, false},
			},
			statusLabel: "已完成", statusKind: pillGreen, visible: "标注可见",
			tools: []wsTool{
				{"选择", "cursor", "V"}, {"矩形", "square", "R"}, {"多边形", "polygon", "P"},
				{"关键点", "point", "K"}, {"折线", "polyline", "L"}, {"掩码", "brush", "B"},
			},
			toolActive:   2,
			canvasIcons1: []string{"cursor", "move", "wand"},
			canvasIcons2: []string{"zoomOut", "zoomIn", "fit"},
			zoom:         "100%", coordX: "428", coordY: "487",
			tab0: "标注",
			labels: []wsLabel{
				{"car", orange, "1", false}, {"person", c(0xec4899), "2", false},
				{"road", c(0x10b981), "3", true}, {"building", c(0x3b82f6), "4", false},
				{"tree", c(0x8b5cf6), "5", false}, {"sky", c(0xef4444), "6", false},
			},
			objName: "road", objSub: "多边形 · 8 个顶点", objIcon: "polygon", objCol: c(0x10b981), objPill: "0.99",
			props: [4][2]string{{"顶点数", "8"}, {"覆盖面积", "41.2%"}, {"遮挡", "否"}, {"来源", "手动"}},
			rows: []wsRow{
				{"", "road", "8 顶点", "polygon", c(0x10b981), true},
				{"", "car", "6 顶点", "polygon", orange, false},
				{"", "building", "4 顶点", "polygon", c(0x3b82f6), false},
				{"", "person", "6 顶点", "polygon", c(0xec4899), false},
				{"", "tree", "7 顶点", "polygon", c(0x8b5cf6), false},
			},
		}
	case ModeMask:
		return wsSpec{
			project: "无人机水体分割", saveTime: "21:47", mode: u.mode,
			fileName: "uav_0431.jpg", dims: "4096 × 3072", countBadge: "431 / 1024",
			indexLabel: "第 431 / 1024 张", progressPct: 0.42,
			progLeft: "已标注 428", progRight: "进行中 5",
			filterTotal: "全部 1024", filterOpen: "未标注 591", filterProg: "进行中 5", filterDone: "已完成 428",
			thumbScene: "aerial",
			thumbs: []wsThumb{
				{"uav_0431.jpg", "4096 × 3072 · 21:46", "2 个掩码", "brush", "aerial", "", 0, false, true},
				{"uav_0430.jpg", "4096 × 3072 · 21:45", "3 个掩码", "brush", "aerial", "", 0, true, false},
				{"uav_0429.jpg", "4096 × 3072 · 21:44", "2 个掩码", "brush", "aerial", "", 0, true, false},
				{"uav_0428.jpg", "4096 × 3072 · 21:43", "1 个掩码", "brush", "aerial", "", 0, false, false},
			},
			statusLabel: "进行中", statusKind: pillAmber, visible: "掩码 62%",
			tools: []wsTool{
				{"选择", "cursor", "V"}, {"画笔", "brush", "B"}, {"橡皮", "eraser", "E"},
				{"多边形", "polygon", "P"}, {"关键点", "point", "K"}, {"折线", "polyline", "L"},
			},
			toolActive:   1,
			canvasIcons1: []string{"cursor", "brush", "eraser"},
			canvasIcons2: []string{"zoomOut", "zoomIn", "fit"},
			zoom:         "64%", coordX: "1268", coordY: "2432",
			tab0: "掩码",
			labels: []wsLabel{
				{"water", c(0x22d3ee), "1", true}, {"vegetation", c(0x10b981), "2", false},
				{"field", c(0xf59e0b), "3", false}, {"building", c(0x3b82f6), "4", false},
				{"road", c(0xa3a3a3), "5", false}, {"boat", c(0xec4899), "6", false},
			},
			objName: "water", objSub: "像素掩码 · 画笔", objIcon: "brush", objCol: c(0x22d3ee), objPill: "0.97",
			props: [4][2]string{{"像素数", "593,204"}, {"覆盖率", "28.6%"}, {"羽化", "2 px"}, {"来源", "半自动"}},
			rows: []wsRow{
				{"", "water", "28.6%", "brush", c(0x22d3ee), true},
				{"", "vegetation", "6.2%", "brush", c(0x10b981), false},
			},
		}
	default:
		return wsSpec{
			project: "城市道路检测数据集", saveTime: "14:32", mode: ModeDetection,
			fileName: "frame_000128.jpg", dims: "1920 × 1080", countBadge: "128 / 300",
			indexLabel: "第 128 / 300 张", progressPct: 0.69,
			progLeft: "已标注 208", progRight: "进行中 8",
			filterTotal: "全部 300", filterOpen: "未标注 84", filterProg: "进行中 8", filterDone: "已完成 208",
			thumbScene: "street",
			thumbs: []wsThumb{
				{"frame_000128.jpg", "1920 × 1080 · 14:31", "5 个对象", "square", "street", "", 0, true, true},
				{"frame_000127.jpg", "1920 × 1080 · 14:30", "3 个对象", "square", "street", "", 0, true, false},
				{"frame_000126.jpg", "1920 × 1080 · 14:29", "0 个对象", "square", "street", "", 0, false, false},
				{"frame_000125.jpg", "1920 × 1080 · 14:28", "4 个对象", "square", "street", "", 0, true, false},
			},
			statusLabel: "已完成", statusKind: pillGreen, visible: "标注可见",
			tools: []wsTool{
				{"选择", "cursor", "V"}, {"矩形", "square", "R"}, {"多边形", "polygon", "P"},
				{"关键点", "point", "K"}, {"折线", "polyline", "L"}, {"旋转框", "rotate", "O"},
			},
			toolActive:   1,
			canvasIcons1: []string{"cursor", "move"},
			canvasIcons2: []string{"zoomOut", "zoomIn", "fit"},
			zoom:         "87%", coordX: "842", coordY: "396",
			tab0: "标注",
			labels: []wsLabel{
				{"person", orange, "1", true}, {"car", c(0x3b82f6), "2", false},
				{"bicycle", c(0x10b981), "3", false}, {"traffic_light", c(0xef4444), "4", false},
				{"bus", c(0x8b5cf6), "5", false}, {"dog", c(0xec4899), "6", false},
			},
			objName: "person", objSub: "矩形框 · 手动标注", objIcon: "square", objCol: orange, objPill: "0.94",
			props: [4][2]string{{"x / y", "1318, 664"}, {"宽 × 高", "96 × 270"}, {"遮挡", "否"}, {"来源", "手动"}},
			rows: []wsRow{
				{"", "person", "96 × 270", "square", orange, true},
				{"", "car", "420 × 182", "square", c(0x3b82f6), false},
				{"", "traffic_light", "34 × 170", "square", c(0xef4444), false},
				{"", "bicycle", "144 × 84", "square", c(0x10b981), false},
				{"", "car", "314 × 121", "square", c(0x60a5fa), false},
			},
		}
	}
}

func (u *UI) workspace(gtx layout.Context) layout.Dimensions {
	spec := u.workspaceSpec()
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		rigid(u.titleBar(spec.project, "已自动保存 "+spec.saveTime)),
		rigid(u.menuBar()),
		rigid(u.wsToolbar(spec)),
		flexed(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				rigid(fixedW(258, u.wsLeft(spec))),
				flexed(u.wsCanvasWrap(spec)),
				rigid(fixedW(322, u.wsRight(spec))),
			)
		}),
	)
}

func fixedW(dp unit.Dp, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		px := gtx.Dp(dp)
		gtx.Constraints.Min.X = px
		gtx.Constraints.Max.X = px
		return w(gtx)
	}
}

// ---------- toolbar ----------

func (u *UI) wsToolbar(spec wsSpec) layout.Widget {
	return u.bar(56, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			children := make([]layout.FlexChild, 0, len(spec.tools)+10)
			for i, tool := range spec.tools {
				tool := tool
				active := i == spec.toolActive
				children = append(children, rigid(u.wsToolButton(tool, active, func() { u.tool = i })))
				children = append(children, gapW(5))
			}
			children = append(children, rigid(u.vdivider(24, u.pal.Border)), gapW(6))
			children = append(children, rigid(u.iconButton("ws.undo", "undo", 34, u.pal.Text2, func() { u.undo() })), gapW(2))
			children = append(children, rigid(u.iconButton("ws.redo", "redo", 34, u.pal.Text2, func() { u.redo() })), gapW(6))
			children = append(children, rigid(u.vdivider(24, u.pal.Border)), gapW(6))
			children = append(children, rigid(u.zoomPill(spec.zoom)))
			children = append(children, gapW(6))
			crossB := u.initBool("view.cross", false)
			crossCol := u.pal.Text2
			if crossB.Value {
				crossCol = u.pal.Primary
			}
			children = append(children, rigid(u.iconButton("ws.fit", "fit", 34, u.pal.Text2, func() { u.zoomPct = 100 })), gapW(2))
			children = append(children, rigid(u.iconButton("ws.cross", "crosshair", 34, crossCol,
				func() { crossB.Value = !crossB.Value })))
			children = append(children, spacerFlex())
			children = append(children, rigid(u.button("ws.stats", "统计", "chart", btnGhost, btnNormal,
				u.openStatistics)), gapW(8))
			children = append(children, rigid(u.button("ws.crop", "裁剪", "scan", btnGhost, btnNormal,
				u.startCrop)), gapW(8))
			children = append(children, rigid(u.button("ws.import", "导入", "download", btnGhost, btnNormal,
				u.startImport)), gapW(8))
			children = append(children, rigid(u.button("ws.export", "导出", "upload", btnPrimary, btnNormal,
				func() { u.modal = ModalExport })))
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})
	})
}

func (u *UI) wsToolButton(tool wsTool, active bool, on func()) layout.Widget {
	bg := color.NRGBA{}
	border := color.NRGBA{}
	fg := u.pal.Text2
	tw := font.Normal
	if active {
		bg = u.pal.PrimarySoft
		border = u.pal.PrimaryBorder
		fg = u.pal.Primary
		tw = font.SemiBold
	}
	return u.clickBox("tool."+tool.label, boxStyle{minH: 38, padX: 10, radius: 9,
		bg: bg, border: border, hover: u.pal.Panel3}, on, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.icon(tool.icon, 17, fg)),
			gapW(7),
			rigid(u.text(12, tw, fg, tool.label)),
			gapW(3),
			rigid(u.box(boxStyle{minH: 17, padX: 4, radius: 4, bg: u.pal.Panel3, midX: true},
				u.text(10, font.Normal, u.pal.Text3, tool.key))),
		)
	})
}

func (u *UI) zoomPill(label string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minH: 34, radius: 8, bg: u.pal.Panel, border: u.pal.Border2},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.zoomBtn("zoomOut", func() { u.zoomStep(-25) })),
					rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Dp(50)
						gtx.Constraints.Max.X = gtx.Dp(50)
						gtx.Constraints.Min.Y = gtx.Dp(32)
						return layout.Center.Layout(gtx, u.text(11.5, font.Normal, u.pal.Text2, label))
					}),
					rigid(u.zoomBtn("zoomIn", func() { u.zoomStep(25) })),
				)
			})(gtx)
	}
}

func (u *UI) zoomBtn(name string, on func()) layout.Widget {
	return u.clickBox("zoom."+name, boxStyle{minW: 30, minH: 32, radius: 7, hover: u.pal.Panel3, midX: true},
		on, u.icon(name, 15, u.pal.Text2))
}

// zoomStep adjusts the canvas zoom by delta percent, clamped to [10, 400].
func (u *UI) zoomStep(delta int) {
	z := u.zoomPct
	if z <= 0 {
		z = 100
	}
	z += delta
	if z < 10 {
		z = 10
	}
	if z > 400 {
		z = 400
	}
	u.zoomPct = z
}

// ---------- left sidebar ----------

func (u *UI) wsLeft(spec wsSpec) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		H := gtx.Constraints.Max.Y
		paint.FillShape(gtx.Ops, u.pal.Panel, clip.Rect(image.Rect(0, 0, gtx.Constraints.Max.X, H)).Op())
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(gtx.Constraints.Max.X-1, 0, gtx.Constraints.Max.X, H)).Op())

		header := func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(13), Bottom: unit.Dp(9), Left: unit.Dp(14), Right: unit.Dp(14)}.
				Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								rigid(u.text(12.5, font.SemiBold, u.pal.Text, "图像")),
								spacerFlex(),
								rigid(u.box(boxStyle{minH: 20, padX: 8, radius: 10, bg: u.pal.Panel3},
									u.text(10.5, font.SemiBold, u.pal.Text2, spec.countBadge))),
							)
						}),
						gapH(9),
						rigid(u.progress(spec.progressPct, 5)),
						gapH(6),
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
								rigid(u.text(10.5, font.Normal, u.pal.Text3, spec.progLeft)),
								spacerFlex(),
								rigid(u.text(10.5, font.Normal, u.pal.Text3, spec.progRight)),
							)
						}),
					)
				})
		}
		search := func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14), Bottom: unit.Dp(8)}.Layout(gtx,
				u.searchField("ws.search", "搜索文件名…"))
		}
		filters := func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14), Bottom: unit.Dp(10)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					f := u.sel("ws.filter")
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.filterChip("ws.f0", spec.filterTotal, 0, f == 0)),
						gapW(4),
						rigid(u.filterChip("ws.f1", spec.filterOpen, 1, f == 1)),
						gapW(4),
						rigid(u.filterChip("ws.f2", spec.filterProg, 2, f == 2)),
						gapW(4),
						rigid(u.filterChip("ws.f3", spec.filterDone, 3, f == 3)),
					)
				})
		}

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(header),
			rigid(search),
			rigid(filters),
			flexed(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					l := u.ls("ws.thumbs")
					return l.Layout(gtx, len(spec.thumbs), func(gtx layout.Context, i int) layout.Dimensions {
						t := spec.thumbs[i]
						return layout.Inset{Bottom: unit.Dp(9)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							W := maxWidth(gtx)
							key := t.path
							if key == "" {
								key = t.name
							}
							tg := u.tag("thumb." + key)
							area := clip.Rect(image.Rect(0, 0, W, 156)).Push(gtx.Ops)
							event.Op(gtx.Ops, tg)
							for {
								ev, ok := gtx.Event(pointer.Filter{Target: tg, Kinds: pointer.Press})
								if !ok {
									break
								}
								pe, ok := ev.(pointer.Event)
								if !ok {
									continue
								}
								if pe.Buttons.Contain(pointer.ButtonPrimary) {
									u.selectThumb(t)
									gtx.Execute(op.InvalidateCmd{})
								}
							}
							d := u.thumbsCardBody(gtx, t)
							area.Pop()
							return d
						})
					})
				})
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, gtx.Constraints.Max.X, 1)).Op())
				return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(14), Right: unit.Dp(14)}.
					Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return u.button("ws.importimg", "导入图片", "plus", btnSecondary, btnSmall,
							u.startImport)(gtx)
					})
			}),
		)
	}
}

func (u *UI) filterChip(key, label string, value int, active bool) layout.Widget {
	bg := color.NRGBA{}
	border := color.NRGBA{}
	fg := u.pal.Text2
	tw := font.Normal
	if active {
		bg = u.pal.PrimarySoft
		border = u.pal.PrimaryBorder
		fg = u.pal.Primary
		tw = font.SemiBold
	}
	return u.clickBox(key, boxStyle{minH: 24, padX: 6, radius: 7, bg: bg, border: border},
		func() { u.setSel("ws.filter", value) }, func(gtx layout.Context) layout.Dimensions {
			return u.text(10.5, tw, fg, label)(gtx)
		})
}

func (u *UI) thumbsCardBody(gtx layout.Context, t wsThumb) layout.Dimensions {
	{
		W := maxWidth(gtx)
		H := 112 + 44
		bg := u.pal.Panel
		border := u.pal.Border
		if t.active {
			border = u.pal.Primary
		}
		strokeRR(gtx, image.Pt(W, H), 10, 1, border, bg)
		rr := clip.UniformRRect(image.Rect(0, 0, W, H), 10).Push(gtx.Ops)

		if img, ok := u.thumbOp(t.path); ok {
			sceneCover(gtx, img, image.Rect(0, 0, W, 112))
		} else if img, ok := u.scenes[t.scene]; ok {
			sceneCover(gtx, img, image.Rect(0, 0, W, 112))
		}
		// count badge
		bw := u.measure(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.icon(t.kind, 11, u.pal.White)),
				gapW(4),
				rigid(u.text(9.5, font.Normal, u.pal.White, t.count)),
			)
		})
		u.drawAt(gtx, image.Pt(7, 7), func(gtx layout.Context) layout.Dimensions {
			return u.box(boxStyle{minH: unit.Dp(bw.Size.Y), padX: 6, radius: 5, bg: withA(c(0x111827), 0x9e), midX: true},
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.icon(t.kind, 11, u.pal.White)),
						gapW(4),
						rigid(u.text(9.5, font.Normal, u.pal.White, t.count)),
					)
				})(gtx)
		})
		// status dot
		statusCol := u.pal.Green
		if !t.done {
			statusCol = u.pal.Amber
		}
		u.drawAt(gtx, image.Pt(W-15, 112-15), func(gtx layout.Context) layout.Dimensions {
			paint.FillShape(gtx.Ops, u.pal.White, clip.UniformRRect(image.Rect(0, 0, 10, 10), 5).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, statusCol, clip.UniformRRect(image.Rect(1, 1, 9, 9), 4).Op(gtx.Ops))
			return layout.Dimensions{Size: image.Pt(10, 10)}
		})

		// meta row
		u.drawAt(gtx, image.Pt(9, 112+7), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				flexed(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(u.textTrunc(11.5, font.Medium, u.pal.Text, t.name, 1)),
						gapH(1),
						rigid(u.text(10, font.Normal, u.pal.Text3, t.sub)),
					)
				}),
				rigid(func(gtx layout.Context) layout.Dimensions {
					if t.done {
						return u.icon("check", 13, u.pal.Green)(gtx)
					}
					return u.text(10, font.Normal, u.pal.Text3, "进行中")(gtx)
				}),
			)
		})

		rr.Pop()
		if t.active {
			paint.FillShape(gtx.Ops, withA(u.pal.Primary, 0x33),
				clip.Rect(image.Rect(-2, -2, W+2, 1)).Op())
		}
		return layout.Dimensions{Size: image.Pt(W, H)}
	}
}

// ---------- canvas ----------

func (u *UI) wsCanvasWrap(spec wsSpec) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.canvasTop(spec)),
			flexed(u.canvasArea(spec)),
			rigid(u.wsStatusBar(spec)),
		)
	}
}

func (u *UI) canvasTop(spec wsSpec) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		d := u.box(boxStyle{minH: 42, bg: u.pal.Panel}, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.icon("image", 15, u.pal.Text3)),
						gapW(8),
						rigid(u.text(11.5, font.SemiBold, u.pal.Text, spec.fileName)),
						gapW(10),
						rigid(u.pill(spec.statusLabel, spec.statusKind, true)),
						gapW(10),
						rigid(u.text(11, font.Normal, u.pal.Text3, spec.dims)),
						spacerFlex(),
						rigid(u.box(boxStyle{minH: 19, padX: 8, radius: 10, bg: u.pal.Panel3},
							func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
									rigid(u.icon("eye", 11, u.pal.Text2)),
									gapW(5),
									rigid(u.text(10.5, font.SemiBold, u.pal.Text2, spec.visible)),
								)
							})),
						gapW(12),
						rigid(u.text(11, font.Normal, u.pal.Text3, spec.indexLabel)),
					)
				})
		})(gtx)
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, d.Size.Y-1, d.Size.X, d.Size.Y)).Op())
		return d
	}
}

func (u *UI) canvasArea(spec wsSpec) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		W, H := gtx.Constraints.Max.X, gtx.Constraints.Max.Y
		bg := u.pal.Canvas
		paint.FillShape(gtx.Ops, bg, clip.Rect(image.Rect(0, 0, W, H)).Op())
		rec := u.currentRecord()
		aspect := 16.0 / 9.0
		if rec != nil && rec.Width > 0 && rec.Height > 0 {
			aspect = float64(rec.Width) / float64(rec.Height)
		}
		// Fit to the full work area so the image reaches the canvas edges rather
		// than sitting inside an inset padding ring.
		maxW, maxH := W, H
		fw := maxW
		fh := int(float64(fw) / aspect)
		if fh > maxH {
			fh = maxH
			fw = int(float64(fh) * aspect)
		}
		// Apply zoom on top of the fit size (100% == fit).
		if scale := float64(u.zoomPct) / 100; scale > 0 && scale != 1 {
			fw = int(float64(fw) * scale)
			fh = int(float64(fh) * scale)
		}
		if fw < 10 || fh < 10 {
			return layout.Dimensions{Size: image.Pt(W, H)}
		}

		// Viewport is the visible working area. The image is clipped to it so a
		// zoomed frame never spills into the side panels, and it defines how far
		// a zoomed image may be panned. It spans the whole canvas so a zoomed
		// image fills the work area edge to edge.
		vp := image.Rect(0, 0, W, H)
		fx, fy := u.canvasFramePos(W, H, vp, fw, fh)
		canPan := fw > vp.Dx() || fh > vp.Dy()

		// A primary press held long enough on a pannable image enters pan mode
		// before the pointer even moves, so the grab cursor shows on long-press.
		if u.canvas.pressActive && u.canvas.panCandidate && !u.canvas.panning &&
			!u.canvas.movedEarly && gtx.Now.Sub(u.canvas.pressWall) >= 250*time.Millisecond {
			u.beginPan(u.canvas.downPos)
		}

		// Frame shadow + image, clipped to the viewport.
		vpClip := clip.Rect(vp).Push(gtx.Ops)
		off := op.Offset(image.Pt(fx, fy)).Push(gtx.Ops)
		shadow(gtx, image.Pt(fw, fh), 2)
		frameClip := clip.UniformRRect(image.Rect(0, 0, fw, fh), 2).Push(gtx.Ops)
		if rec != nil {
			if img, ok := u.imageOp(u.recImagePath(rec)); ok {
				sceneFill(gtx, img, image.Rect(0, 0, fw, fh))
			} else {
				paint.FillShape(gtx.Ops, c(0x1f2430), clip.Rect(image.Rect(0, 0, fw, fh)).Op())
			}
			u.drawReal(gtx, rec, fw, fh)
			u.drawCropOverlay(gtx, rec, fw, fh)
		} else if u.sess == nil {
			scene := "street"
			if u.mode == ModeMask {
				scene = "aerial"
			}
			if img, ok := u.scenes[scene]; ok {
				sceneFill(gtx, img, image.Rect(0, 0, fw, fh))
			}
			switch u.mode {
			case ModeSegmentation:
				u.drawSegmentation(gtx, fw, fh)
			case ModeMask:
				u.drawMask(gtx, fw, fh)
			default:
				u.drawDetection(gtx, fw, fh)
			}
		} else {
			// A real workspace with no images: show an empty-state prompt with
			// an upload glyph instead of demo art. The whole frame is a click
			// target that starts the import flow, matching the hint text.
			paint.FillShape(gtx.Ops, c(0x1f2430), clip.Rect(image.Rect(0, 0, fw, fh)).Op())
			prompt := func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.box(boxStyle{minW: 56, minH: 56, radius: 28,
						bg: withA(u.pal.Primary, 0x2e), midX: true}, u.icon("upload", 26, c(0xa5b4fc)))),
					gapH(14),
					rigid(u.text(13, font.Normal, withA(u.pal.White, 0xcc), "此工作区暂无图片，点击此处导入图片")),
				)
			}
			pw := u.measure(gtx, prompt)
			u.drawAt(gtx, image.Pt((fw-pw.Size.X)/2, (fh-pw.Size.Y)/2), prompt)
			empty := u.clk("ws.emptyimport")
			if u.clicked(gtx, empty) {
				u.startImport()
			}
			empty.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Pt(fw, fh)
				gtx.Constraints.Max = image.Pt(fw, fh)
				return layout.Dimensions{Size: image.Pt(fw, fh)}
			})
		}
		// Crosshair at the pointer position.
		if rec != nil && u.canvas.hover && u.initBool("view.cross", false).Value {
			ccx := int(float64(u.canvas.px) / float64(imgW(rec, fw)) * float64(fw))
			ccy := int(float64(u.canvas.py) / float64(imgH(rec, fh)) * float64(fh))
			cl := withA(u.pal.Primary, 0x99)
			paintFillRect(gtx, image.Rect(ccx, 0, ccx+1, fh), cl)
			paintFillRect(gtx, image.Rect(0, ccy, fw, ccy+1), cl)
		}
		frameClip.Pop()
		off.Pop()
		vpClip.Pop()

		// Register the visible part of the frame as the canvas input area, in
		// canvas coordinates, so zoom/pan don't move the hit target into the
		// sidebars. With no image there is nothing for the canvas to handle, and
		// its non-pass input area would shadow the empty-state import target
		// drawn above, so it is only registered when a record is active.
		if hit := image.Rect(fx, fy, fx+fw, fy+fh).Intersect(vp); rec != nil && !hit.Empty() {
			area := clip.Rect(hit).Push(gtx.Ops)
			// Show a grab-hand cursor while the image is panned. On X11/Wayland
			// Gio maps CursorGrabbing to the four-way "move" cursor, so use
			// CursorGrab, which maps to the "hand1" hand cursor.
			if u.canvas.panning {
				pointer.CursorGrab.Add(gtx.Ops)
			}
			event.Op(gtx.Ops, &u.canvas)
			area.Pop()
		}

		if rec != nil {
			u.handleCanvasInput(gtx, rec, W, H, fw, fh, fx, fy, canPan)
		}

		toolsW := u.measure(gtx, u.canvasTools(spec))
		u.drawAt(gtx, image.Pt(16, H-16-toolsW.Size.Y), u.canvasTools(spec))
		infoW := u.measure(gtx, u.canvasInfo(spec))
		u.drawAt(gtx, image.Pt(W-16-infoW.Size.X, H-16-infoW.Size.Y), u.canvasInfo(spec))

		if rec != nil && u.crop.active {
			bar := u.cropBar()
			bd := u.measure(gtx, bar)
			u.drawAt(gtx, image.Pt((W-bd.Size.X)/2, 16), bar)
		}

		return layout.Dimensions{Size: image.Pt(W, H)}
	}
}

// canvasFramePos returns the on-canvas top-left corner of the image frame,
// applying and clamping the pan offset. A zoomed frame is kept covering the
// viewport; a frame smaller than the viewport stays centred.
func (u *UI) canvasFramePos(W, H int, vp image.Rectangle, fw, fh int) (int, int) {
	cfx, cfy := (W-fw)/2, (H-fh)/2
	fx := cfx + int(math.Round(u.canvas.panX))
	fy := cfy + int(math.Round(u.canvas.panY))
	if fw <= vp.Dx() {
		fx = vp.Min.X + (vp.Dx()-fw)/2
	} else {
		fx = min(fx, vp.Min.X)
		fx = max(fx, vp.Max.X-fw)
	}
	if fh <= vp.Dy() {
		fy = vp.Min.Y + (vp.Dy()-fh)/2
	} else {
		fy = min(fy, vp.Min.Y)
		fy = max(fy, vp.Max.Y-fh)
	}
	u.canvas.panX = float64(fx - cfx)
	u.canvas.panY = float64(fy - cfy)
	return fx, fy
}

func (u *UI) canvasTools(spec wsSpec) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		var children []layout.FlexChild
		kind := u.activeToolKind()
		addIcons := func(names []string) {
			for _, n := range names {
				n := n
				on := u.canvasIconAction(n)
				if on == nil {
					continue
				}
				if len(children) > 0 {
					children = append(children, gapW(2))
				}
				col := u.pal.Text2
				if kind == n {
					col = u.pal.Primary
				}
				children = append(children, rigid(u.iconButton("ct."+n, n, 30, col, on)))
			}
		}
		addIcons(spec.canvasIcons1)
		children = append(children, rigid(u.vdivider(18, u.pal.Border)), gapW(6))
		addIcons(spec.canvasIcons2)
		return u.box(boxStyle{minH: 38, padX: 4, radius: 10, bg: u.pal.Panel, border: u.pal.Border},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
			})(gtx)
	}
}

// canvasIconAction maps a canvas-overlay icon to its real action. Icons with
// no implemented behaviour return nil and are skipped by canvasTools.
func (u *UI) canvasIconAction(name string) func() {
	switch name {
	case "cursor", "square", "polygon", "point", "polyline", "rotate", "brush", "eraser":
		return func() { u.selectToolByIcon(name) }
	case "zoomOut":
		return func() { u.zoomStep(-25) }
	case "zoomIn":
		return func() { u.zoomStep(25) }
	case "fit":
		return func() { u.zoomPct = 100 }
	}
	return nil
}

func (u *UI) canvasInfo(spec wsSpec) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		cell := func(label, val string) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.text(10.5, font.Normal, u.pal.Text2, label)),
					gapW(4),
					rigid(u.text(10.5, font.Medium, u.pal.Text, val)),
				)
			}
		}
		return u.box(boxStyle{minH: 32, padX: 11, radius: 9, bg: u.pal.Panel, border: u.pal.Border},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(cell("x ", spec.coordX)),
					gapW(12),
					rigid(cell("y ", spec.coordY)),
					gapW(12),
					rigid(cell("缩放 ", spec.zoom)),
				)
			})(gtx)
	}
}

func (u *UI) wsStatusBar(spec wsSpec) layout.Widget {
	left := []layout.Widget{
		u.statusSaved(""),
		u.statusText("自动保存 " + spec.saveTime + ":08"),
		u.statusSep(),
		u.statusText("项目：" + spec.project),
		u.statusSep(),
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.statusText("图像 ")),
				rigid(u.statusBold(spec.countBadge)),
			)
		},
	}
	right := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.statusText("坐标 ")),
				rigid(u.statusBold(spec.coordX+", "+spec.coordY)),
			)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.statusText("缩放 ")),
				rigid(u.statusBold(spec.zoom)),
			)
		},
		u.statusText(spec.dims),
		u.statusText("简体中文"),
	}
	return u.statusBar(left, right)
}

// ---------- annotations ----------

func outlineRect(gtx layout.Context, r image.Rectangle, w int, col color.NRGBA) {
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+w)).Op())
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(r.Min.X, r.Max.Y-w, r.Max.X, r.Max.Y)).Op())
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(r.Min.X, r.Min.Y, r.Min.X+w, r.Max.Y)).Op())
	paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(r.Max.X-w, r.Min.Y, r.Max.X, r.Max.Y)).Op())
}

func (u *UI) drawDetection(gtx layout.Context, fw, fh int) {
	type box struct {
		x, y, w, h float32
		col        color.NRGBA
		name, sc   string
		below      bool
		selected   bool
	}
	boxes := []box{
		{0.248, 0.726, 0.219, 0.207, c(0x3b82f6), "car", "0.98", false, false},
		{0.521, 0.846, 0.157, 0.109, c(0x60a5fa), "car", "0.91", true, false},
		{0.763, 0.778, 0.150, 0.152, c(0x10b981), "bicycle", "0.88", false, false},
		{0.882, 0.404, 0.037, 0.374, c(0xef4444), "traffic_light", "", false, false},
		{0.686, 0.615, 0.050, 0.250, c(0xf97316), "person", "0.94", false, true},
	}
	for _, b := range boxes {
		r := image.Rect(int(b.x*float32(fw)), int(b.y*float32(fh)),
			int((b.x+b.w)*float32(fw)), int((b.y+b.h)*float32(fh)))
		paint.FillShape(gtx.Ops, withA(b.col, 0x18), clip.Rect(r).Op())
		outlineRect(gtx, r, 2, b.col)
		label := b.name
		if b.sc != "" {
			label += " " + b.sc
		}
		u.annoLabel(gtx, r, label, b.col, b.below, b.selected)
		if b.selected {
			u.handles(gtx, r, b.col)
		}
	}
}

func (u *UI) annoLabel(gtx layout.Context, r image.Rectangle, label string, col color.NRGBA, below, selected bool) {
	d := u.measure(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: unit.Dp(8), Right: unit.Dp(8), Top: unit.Dp(3), Bottom: unit.Dp(3)}.
			Layout(gtx, u.text(10.5, font.SemiBold, u.pal.White, label))
	})
	w := d.Size.X
	h := d.Size.Y
	y := r.Min.Y - h
	if below {
		y = r.Max.Y
	}
	x := r.Min.X - 2
	off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	fillRR(gtx, image.Pt(w, h), 4, col)
	u.box(boxStyle{minH: unit.Dp(h), padY: unit.Dp(3), padX: unit.Dp(8)}, func(gtx layout.Context) layout.Dimensions {
		return u.text(10.5, font.SemiBold, u.pal.White, label)(gtx)
	})(gtx)
	off.Pop()
}

func (u *UI) handles(gtx layout.Context, r image.Rectangle, col color.NRGBA) {
	toPx := func(pt image.Point) image.Point { return pt }
	cx, cy := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
	pts := []image.Point{
		{r.Min.X, r.Min.Y}, {r.Max.X, r.Min.Y}, {r.Min.X, r.Max.Y}, {r.Max.X, r.Max.Y},
		{cx, r.Min.Y}, {cx, r.Max.Y}, {r.Min.X, cy}, {r.Max.X, cy},
	}
	for _, p := range pts {
		p = toPx(p)
		off := op.Offset(image.Pt(p.X-5, p.Y-5)).Push(gtx.Ops)
		paint.FillShape(gtx.Ops, u.pal.White, clip.Rect(image.Rect(0, 0, 10, 10)).Op())
		paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, 0, 10, 2)).Op())
		paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, 8, 10, 10)).Op())
		paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, 0, 2, 10)).Op())
		paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(8, 0, 10, 10)).Op())
		off.Pop()
	}
}

func (u *UI) drawSegmentation(gtx layout.Context, fw, fh int) {
	type poly struct {
		pts  []f32.Point
		col  color.NRGBA
		name string
		sub  string
		lx   float32
		ly   float32
		sel  bool
	}
	scale := func(pts ...[2]float32) []f32.Point {
		out := make([]f32.Point, 0, len(pts))
		for _, p := range pts {
			out = append(out, f32.Pt(p[0]/960*float32(fw), p[1]/540*float32(fh)))
		}
		return out
	}
	polys := []poly{
		{scale([2]float32{6, 446}, [2]float32{954, 446}, [2]float32{952, 532}, [2]float32{6, 532}),
			c(0x10b981), "road", "可行驶区域", 0.012, 0.824, true},
		{scale([2]float32{58, 92}, [2]float32{186, 92}, [2]float32{190, 238}, [2]float32{62, 242}),
			c(0x3b82f6), "building", "", 0.064, 0.132, false},
		{scale([2]float32{70, 352}, [2]float32{96, 322}, [2]float32{130, 318}, [2]float32{152, 340}, [2]float32{150, 378}, [2]float32{118, 396}, [2]float32{84, 388}),
			c(0x8b5cf6), "tree", "", 0.078, 0.572, false},
		{scale([2]float32{302, 474}, [2]float32{322, 446}, [2]float32{414, 442}, [2]float32{446, 462}, [2]float32{444, 504}, [2]float32{316, 506}),
			c(0xf97316), "car", "0.96", 0.316, 0.988, false},
		{scale([2]float32{700, 352}, [2]float32{724, 354}, [2]float32{730, 392}, [2]float32{726, 470}, [2]float32{704, 472}, [2]float32{698, 394}),
			c(0xec4899), "person", "", 0.730, 0.642, false},
	}
	for _, p := range polys {
		fillPolygon(gtx, p.pts, withA(p.col, 0x30))
		strokePolygon(gtx, p.pts, 2, p.col)
		vr := float32(3.2)
		if p.sel {
			vr = 4.5
		}
		for _, pt := range p.pts {
			fillCircle(gtx, pt, vr+1.5, p.col)
			fillCircle(gtx, pt, vr, u.pal.White)
		}
		if p.sel && len(p.pts) >= 2 {
			for i := 0; i < len(p.pts); i++ {
				a := p.pts[i]
				b := p.pts[(i+1)%len(p.pts)]
				mid := f32.Pt((a.X+b.X)/2, (a.Y+b.Y)/2)
				fillCircle(gtx, mid, 3.4, u.pal.White)
			}
		}
		u.segLabel(gtx, int(p.lx*float32(fw)), int(p.ly*float32(fh)), p.name, p.sub, p.col)
	}
}

func (u *UI) segLabel(gtx layout.Context, x, y int, name, sub string, col color.NRGBA) {
	widget := func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{rigid(u.text(10, font.SemiBold, u.pal.White, name))}
		if sub != "" {
			children = append(children, gapW(5), rigid(u.text(9, font.Normal, withA(u.pal.White, 0xcc), sub)))
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
	}
	d := u.measure(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: unit.Dp(7), Right: unit.Dp(7), Top: unit.Dp(3), Bottom: unit.Dp(3)}.Layout(gtx, widget)
	})
	off := op.Offset(image.Pt(x, y-d.Size.Y)).Push(gtx.Ops)
	fillRR(gtx, image.Pt(d.Size.X, d.Size.Y), 3, col)
	u.box(boxStyle{minH: unit.Dp(d.Size.Y), padX: unit.Dp(7), padY: unit.Dp(3)}, widget)(gtx)
	off.Pop()
}

func (u *UI) drawMask(gtx layout.Context, fw, fh int) {
	cyan := c(0x22d3ee)
	blob := ellipsePoints(f32.Pt(0.28*float32(fw), 0.80*float32(fh)), 0.22*float32(fw), 0.16*float32(fh), 30)
	fillPolygon(gtx, blob, withA(cyan, 0x5c))
	strokePolygon(gtx, blob, 1.6, cyan)
	blob2 := ellipsePoints(f32.Pt(0.235*float32(fw), 0.745*float32(fh)), 0.05*float32(fw), 0.04*float32(fh), 20)
	fillPolygon(gtx, blob2, withA(cyan, 0x58))
	strokePolygon(gtx, blob2, 1.2, cyan)

	// Brush cursor.
	bx, by := 0.31*float32(fw), 0.79*float32(fh)
	fillCircle(gtx, f32.Pt(bx, by), 22, withA(u.pal.White, 0x10))
	strokeCircle(gtx, f32.Pt(bx, by), 22, 2, u.pal.White)
	fillCircle(gtx, f32.Pt(bx, by), 1.5, u.pal.White)

	u.segLabel(gtx, int(0.09*float32(fw)), int(0.64*float32(fh)), "water", "0.97", c(0x0891b2))
}

// ---------- right sidebar ----------

func (u *UI) wsRight(spec wsSpec) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		H := gtx.Constraints.Max.Y
		W := gtx.Constraints.Max.X
		paint.FillShape(gtx.Ops, u.pal.Panel, clip.Rect(image.Rect(0, 0, W, H)).Op())
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, 1, H)).Op())

		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.rpTabs(spec)),
			flexed(func(gtx layout.Context) layout.Dimensions {
				children := make([]layout.FlexChild, 0, 8)
				switch u.sel("ws.tab") {
				case 1:
					children = append(children, rigid(u.labelsSection(spec)))
				case 2:
					children = append(children, rigid(u.imageInfoSection(spec)))
				default:
					children = append(children,
						rigid(u.labelsSection(spec)),
						rigid(u.objSection(spec)),
						rigid(u.listSection(spec)),
					)
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, W, 1)).Op())
				return layout.Inset{Top: unit.Dp(10), Bottom: unit.Dp(10), Left: unit.Dp(14), Right: unit.Dp(14)}.
					Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							flexed(u.button("rp.base64", "生成 Base64", "", btnSecondary, btnSmall,
								u.base64Current)),
							gapW(6),
							flexed(u.button("rp.skip", "跳过", "", btnSecondary, btnSmall,
								func() { u.statusAndNext(domain.StatusSkipped) })),
							gapW(6),
							flexed(u.button("rp.next", "完成并下一张", "", btnPrimary, btnSmall,
								func() { u.statusAndNext(domain.StatusDone) })),
						)
					})
			}),
		)
	}
}

func (u *UI) rpTabs(spec wsSpec) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		tabs := []string{spec.tab0, "标签", "图像信息"}
		sel := u.sel("ws.tab")
		if sel >= len(tabs) {
			sel = 0
		}
		children := make([]layout.FlexChild, 0, len(tabs))
		for i, name := range tabs {
			i, name := i, name
			active := i == sel
			fg := u.pal.Text3
			fw := font.Medium
			if active {
				fg = u.pal.Primary
				fw = font.SemiBold
			}
			children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
				return u.clickBox("ws.tab."+name, boxStyle{minH: 38, padX: 10}, func() { u.setSel("ws.tab", i) },
					func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(11), Bottom: unit.Dp(9)}.Layout(gtx,
									u.text(12, fw, fg, name))
							}),
							rigid(func(gtx layout.Context) layout.Dimensions {
								if !active {
									return layout.Dimensions{}
								}
								paint.FillShape(gtx.Ops, u.pal.Primary, clip.Rect(image.Rect(0, 0, maxWidth(gtx), 2)).Op())
								return layout.Dimensions{Size: image.Pt(0, 2)}
							}),
						)
					})(gtx)
			}))
		}
		return func(gtx layout.Context) layout.Dimensions {
			d := u.box(boxStyle{minH: 40, bg: u.pal.Panel}, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
					func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
					})
			})(gtx)
			paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, d.Size.Y-1, d.Size.X, d.Size.Y)).Op())
			return d
		}(gtx)
	}
}

func (u *UI) rpSection(title, right string, content layout.Widget) layout.Widget {
	var rw layout.Widget
	if right != "" {
		rw = u.text(10.5, font.SemiBold, u.pal.Primary, right)
	}
	return u.rpSectionW(title, rw, content)
}

// rpSectionW is rpSection with a custom widget in the header's right slot,
// used for clickable actions like "管理标签".
func (u *UI) rpSectionW(title string, right layout.Widget, content layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		W := maxWidth(gtx)
		d := layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(12), Left: unit.Dp(14), Right: unit.Dp(14)}.
			Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				head := []layout.FlexChild{rigid(u.text(10.5, font.Bold, u.pal.Text3, title)), spacerFlex()}
				if right != nil {
					head = append(head, rigid(right))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, head...)
					}),
					gapH(8),
					rigid(content),
				)
			})
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, d.Size.Y-1, W, d.Size.Y)).Op())
		return d
	}
}

func (u *UI) labelsSection(spec wsSpec) layout.Widget {
	cols := 2
	if spec.mode == ModeMask {
		cols = 3
	}
	manage := u.clickBox("ws.manage", boxStyle{padX: 2, minH: 18, radius: 4, hover: u.pal.Panel3},
		func() {
			if u.sess != nil {
				u.modal = ModalLabel
			}
		},
		u.text(10.5, font.SemiBold, u.pal.Primary, "管理标签"))
	return u.rpSectionW("标签", manage, func(gtx layout.Context) layout.Dimensions {
		rows := (len(spec.labels) + cols - 1) / cols
		children := make([]layout.FlexChild, 0, rows*2)
		for r := 0; r < rows; r++ {
			if r > 0 {
				children = append(children, gapH(6))
			}
			cells := make([]layout.FlexChild, 0, cols*2)
			for c := 0; c < cols; c++ {
				idx := r*cols + c
				if c > 0 {
					cells = append(cells, gapW(6))
				}
				if idx >= len(spec.labels) {
					cells = append(cells, spacerFlex())
					continue
				}
				l := spec.labels[idx]
				cells = append(cells, flexed(u.labelChip("ws.label."+l.name, l.name, l.col, l.hotkey, l.active,
					func() { u.labelIdx = idx; u.setSel("ws.label", idx) })))
			}
			children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, cells...)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

// imageInfoSection shows the active image's real metadata for the 图像信息 tab.
func (u *UI) imageInfoSection(spec wsSpec) layout.Widget {
	pairs := [][2]string{
		{"文件名", spec.fileName},
		{"尺寸", spec.dims},
		{"进度", spec.indexLabel},
		{"状态", spec.statusLabel},
		{"项目", spec.project},
		{"自动保存", spec.saveTime},
	}
	return u.rpSection("图像信息", "", func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(pairs)*2)
		for i := 0; i < len(pairs); i += 2 {
			if i > 0 {
				children = append(children, gapH(7))
			}
			b := [2]string{"", ""}
			if i+1 < len(pairs) {
				b = pairs[i+1]
			}
			children = append(children, rigid(u.propRow(pairs[i], b)))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (u *UI) objSection(spec wsSpec) layout.Widget {
	rightLabel := "矩形框"
	if spec.mode == ModeSegmentation {
		rightLabel = "多边形"
	}
	if spec.mode == ModeMask {
		rightLabel = "掩码"
	}
	return u.rpSection("选中对象", rightLabel, func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minH: 44, padX: 10, padY: 10, radius: 9, bg: u.pal.Panel2, border: u.pal.Border,
			fillX: true}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.box(boxStyle{minW: 28, minH: 28, radius: 7, bg: u.pal.PrimarySoft, midX: true},
							u.icon(spec.objIcon, 15, u.pal.Primary))),
						gapW(8),
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								rigid(u.text(12.5, font.SemiBold, u.pal.Text, spec.objName)),
								gapH(1),
								rigid(u.text(10, font.Normal, u.pal.Text3, spec.objSub)),
							)
						}),
						spacerFlex(),
						rigid(u.pill(spec.objPill, pillGreen, false)),
					)
				}),
				gapH(10),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(u.propRow(spec.props[0], spec.props[1])),
						gapH(7),
						rigid(u.propRow(spec.props[2], spec.props[3])),
					)
				}),
				gapH(6),
				rigid(u.toggleRow("obj.visible", "标注可见", true)),
			)
		})(gtx)
	})
}

func (u *UI) propRow(a, b [2]string) layout.Widget {
	cell := func(p [2]string) layout.Widget {
		return u.box(boxStyle{minH: 36, padX: 8, padY: 5, radius: 7, bg: u.pal.Panel, border: u.pal.Border,
			fillX: true}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				rigid(u.text(9.5, font.Normal, u.pal.Text3, p[0])),
				gapH(1),
				rigid(u.text(11, font.SemiBold, u.pal.Text, p[1])),
			)
		})
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			flexed(cell(a)),
			gapW(10),
			flexed(cell(b)),
		)
	}
}

func (u *UI) listSection(spec wsSpec) layout.Widget {
	return u.rpSection("标注列表", "", func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(spec.rows)*2)
		for i, row := range spec.rows {
			row := row
			if i > 0 {
				children = append(children, gapH(2))
			}
			children = append(children, rigid(u.objRow(row, func() {
				if row.id != "" {
					u.selAnn = row.id
				}
			})))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

func (u *UI) objRow(row wsRow, on func()) layout.Widget {
	bg := color.NRGBA{}
	if row.active {
		bg = u.pal.PrimarySoft
	}
	key := "ws.row." + row.id
	if row.id == "" {
		key = "ws.row." + row.name + row.meta
	}
	return u.clickBox(key, boxStyle{minH: 32, padX: 7, radius: 7, bg: bg}, on,
		func(gtx layout.Context) layout.Dimensions {
			children := []layout.FlexChild{
				rigid(func(gtx layout.Context) layout.Dimensions {
					paint.FillShape(gtx.Ops, row.col, clip.UniformRRect(image.Rect(0, 0, 3, 22), 2).Op(gtx.Ops))
					return layout.Dimensions{Size: image.Pt(3, 22)}
				}),
				gapW(8),
				rigid(u.box(boxStyle{minW: 20, minH: 20, radius: 5, bg: u.pal.Panel3, midX: true},
					u.icon(row.icon, 12, u.pal.Text2))),
				gapW(8),
				rigid(u.text(11.5, font.Medium, u.pal.Text, row.name)),
				spacerFlex(),
				rigid(u.text(10, font.Normal, u.pal.Text3, row.meta)),
			}
			// Real annotations get a per-row delete button; demo rows (no id) do not.
			if row.id != "" {
				children = append(children, gapW(2),
					rigid(u.iconButton("ws.row.del."+row.id, "trash", 26, u.pal.Text3,
						func() { u.deleteAnnotation(row.id) })))
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})
}

// measure records a widget to discover its intrinsic size. The minimum
// constraint is cleared so overlays can report their natural size instead of
// inheriting the full canvas rectangle.
func (u *UI) measure(gtx layout.Context, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	macro := op.Record(gtx.Ops)
	d := w(gtx)
	macro.Stop()
	return d
}

// drawAt renders w at an absolute offset within the current coordinate space.
func (u *UI) drawAt(gtx layout.Context, pt image.Point, w layout.Widget) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	off := op.Offset(pt).Push(gtx.Ops)
	d := w(gtx)
	off.Pop()
	return d
}

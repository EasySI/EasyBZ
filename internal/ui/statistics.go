package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// statistics renders the analytics & QA page.
func (u *UI) statistics(gtx layout.Context) layout.Dimensions {
	// Build the snapshot once per visit; openStatistics drops it so a return to
	// the page recomputes, but an ordinary frame reuses it.
	if u.stats == nil {
		u.stats = u.computeStats()
	}
	sd := u.stats
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		rigid(u.titleBar(sd.title, "已自动保存 "+sd.updated)),
		rigid(u.menuBar()),
		flexed(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(22), Left: unit.Dp(28), Right: unit.Dp(28)}.Layout(gtx, u.statsBody())
		}),
		rigid(u.statusBar(
			[]layout.Widget{
				u.statusSaved(""),
				u.statusText("自动保存 " + sd.updated),
				u.statusSep(),
				u.statusText("项目：" + sd.title),
			},
			[]layout.Widget{
				u.statusPair("标注对象", comma(sd.annos), u.pal.Text),
				u.statusPair("标签", fmt.Sprintf("%d", len(sd.labels)), u.pal.Text),
				u.statusText("简体中文"),
			},
		)),
	)
}

// statusPair renders "label value" with the value emphasised.
func (u *UI) statusPair(label, value string, valueCol color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.text(10.5, font.Normal, valueCol, label)),
			gapW(3),
			rigid(u.text(10.5, font.Bold, valueCol, value)),
		)
	}
}

func (u *UI) statsBody() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.statsHead()),
			gapH(18),
			rigid(u.kpiRow()),
			gapH(12),
			rigid(u.chartsRow()),
			gapH(12),
			rigid(u.issuesCard()),
		)
	}
}

func (u *UI) statsHead() layout.Widget {
	sd := u.statsOr()
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					rigid(u.text(21, font.Bold, u.pal.Text, "统计与质检")),
					gapH(3),
					rigid(u.text(11, font.Normal, u.pal.Text3, sd.title+" · 最近更新 "+sd.updated)),
				)
			}),
			spacerFlex(),
			rigid(u.button("stats.back", "返回标注", "arrowLeft", btnSecondary, btnNormal,
				func() { u.screen = ScreenWorkspace })),
			gapW(8),
			rigid(u.button("stats.export", "导出标注", "download", btnPrimary, btnNormal,
				func() { u.modal = ModalExport })),
		)
	}
}

type kpiData struct {
	icon   string
	iconC  color.NRGBA
	label  string
	value  string
	small  string
	trend  string
	trendC color.NRGBA
}

func (u *UI) kpiRow() layout.Widget {
	sd := u.statsOr()
	items := []kpiData{
		{"check", u.pal.Green, "已完成图片", fmt.Sprintf("%d", sd.done),
			fmt.Sprintf("/ %d", sd.total), fmt.Sprintf("进行中 %d 张", sd.inprog), u.pal.GreenText},
		{"square", u.pal.Primary, "标注对象", comma(sd.annos), "",
			fmt.Sprintf("平均每张 %.1f 个", sd.avg), u.pal.GreenText},
		{"clock", u.pal.Amber, "未标注图片", fmt.Sprintf("%d", sd.unlabeled),
			"/ " + fmt.Sprintf("%d", sd.total), fmt.Sprintf("已完成 %d 张", sd.done), u.pal.GreenText},
		{"alert", u.pal.Red, "空标注图片", fmt.Sprintf("%d", sd.emptyDone), "",
			"已标记完成但无对象", c(0xb45309)},
	}
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(items)*2)
		for i, it := range items {
			if i > 0 {
				children = append(children, gapW(12))
			}
			it := it
			children = append(children, flexed(u.kpiCard(it)))
		}
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, children...)
	}
}

func (u *UI) kpiCard(it kpiData) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return u.card(14, 14, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.icon(it.icon, 13, it.iconC)),
						gapW(6),
						rigid(u.text(11, font.Normal, u.pal.Text3, it.label)),
					)
				}),
				gapH(7),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Baseline}.Layout(gtx,
						rigid(u.text(27, font.Bold, u.pal.Text, it.value)),
						rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: unit.Dp(4), Bottom: unit.Dp(4)}.Layout(gtx,
								u.text(12, font.Medium, u.pal.Text3, it.small))
						}),
					)
				}),
				gapH(4),
				rigid(u.text(10, font.Normal, it.trendC, it.trend)),
			)
		})(gtx)
	}
}

func (u *UI) chartsRow() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		total := maxWidth(gtx)
		left := int(float32(total-12) * 1.55 / 2.55)
		h := gtx.Dp(240)
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(left, h))
				return u.card(16, 14, u.barChart())(gtx)
			}),
			gapW(12),
			flexed(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = h
				gtx.Constraints.Max.Y = h
				return u.donutCard()(gtx)
			}),
		)
	}
}

type barData struct {
	name string
	col  color.NRGBA
	pct  float32
	val  string
}

func (u *UI) barChart() layout.Widget {
	sd := u.statsOr()
	bars := sd.labels
	if len(bars) == 0 {
		bars = []barData{{name: "—", col: u.pal.Text3, pct: 0, val: "0"}}
	}
	return func(gtx layout.Context) layout.Dimensions {
		head := layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout
		children := make([]layout.FlexChild, 0, len(bars)+3)
		children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
			return head(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(u.text(13.5, font.Bold, u.pal.Text, "各类别标注数量")),
						gapH(2),
						rigid(u.text(10.5, font.Normal, u.pal.Text3,
							fmt.Sprintf("共 %d 个标签 · %s 个对象", len(sd.labels), comma(sd.annos)))),
					)
				}),
				spacerFlex(),
				rigid(u.pill("按数量排序", pillGray, false)),
			)
		}))
		children = append(children, gapH(12))
		for _, b := range bars {
			children = append(children, rigid(u.barRow(b)))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (u *UI) barRow(b barData) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(96), gtx.Dp(16)))
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							rigid(u.swatch(9, b.col)),
							gapW(7),
							rigid(u.text(11, font.Normal, u.pal.Text2, b.name)),
						)
					}),
					gapW(10),
					flexed(func(gtx layout.Context) layout.Dimensions {
						w := maxWidth(gtx)
						h := gtx.Dp(8)
						fillRR(gtx, image.Pt(w, h), h/2, u.pal.Panel3)
						fw := int(float32(w) * b.pct)
						if fw < h && fw > 0 {
							fw = h
						}
						fillRR(gtx, image.Pt(fw, h), h/2, b.col)
						return layout.Dimensions{Size: image.Pt(w, h)}
					}),
					gapW(10),
					rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(44), gtx.Dp(16)))
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							flexed(func(gtx layout.Context) layout.Dimensions {
								return u.textEnd(11, font.Medium, u.pal.Text2, b.val)(gtx)
							}),
						)
					}),
				)
			})
	}
}

func (u *UI) donutCard() layout.Widget {
	sd := u.statsOr()
	return func(gtx layout.Context) layout.Dimensions {
		return u.card(16, 14, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(u.text(13.5, font.Bold, u.pal.Text, "标注进度")),
						gapH(2),
						rigid(u.text(10.5, font.Normal, u.pal.Text3, fmt.Sprintf("%d 张图片", sd.total))),
					)
				}),
				gapH(12),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.donutChart()),
						gapW(22),
						flexed(u.donutLegend()),
					)
				}),
				gapH(12),
				rigid(u.notice(noticeBlue, "sparkles", sparseLabelHint(sd.labels))),
			)
		})(gtx)
	}
}

// sparseLabelHint surfaces the least-represented label, if any.
func sparseLabelHint(bars []barData) string {
	if len(bars) == 0 {
		return "暂无标注对象，开始标注后这里会显示类别分布建议。"
	}
	min := bars[len(bars)-1]
	return fmt.Sprintf("%s 类别样本偏少（%s 个），建议补充类似场景图片。", min.name, min.val)
}

func (u *UI) donutChart() layout.Widget {
	sd := u.statsOr()
	return func(gtx layout.Context) layout.Dimensions {
		sz := gtx.Dp(132)
		ctr := f32.Pt(float32(sz)/2, float32(sz)/2)
		rOut := float32(sz) / 2
		rIn := rOut - float32(gtx.Dp(18))
		start := float32(-math.Pi / 2)
		full := float32(2 * math.Pi)

		doneFrac := sd.pct
		if doneFrac < 0 {
			doneFrac = 0
		}
		if doneFrac > 1 {
			doneFrac = 1
		}
		progFrac := float32(0)
		if sd.total > 0 {
			progFrac = float32(sd.inprog) / float32(sd.total)
		}
		if doneFrac+progFrac > 1 {
			progFrac = 1 - doneFrac
		}

		fillCircle(gtx, ctr, rOut, u.pal.Panel3)
		a1 := start + full*doneFrac
		a2 := a1 + full*progFrac
		if doneFrac > 0 {
			ringSegment(gtx, ctr, rIn, rOut, start, a1, u.pal.Primary)
		}
		if progFrac > 0 {
			ringSegment(gtx, ctr, rIn, rOut, a1, a2, u.pal.Amber)
		}
		fillCircle(gtx, ctr, rIn, u.pal.Panel)

		macro := op.Record(gtx.Ops)
		d := layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.text(24, font.Bold, u.pal.Text, fmt.Sprintf("%d%%", int(doneFrac*100+0.5)))),
			gapH(1),
			rigid(u.text(9.5, font.Normal, u.pal.Text3, "已完成")),
		)
		call := macro.Stop()
		off := op.Offset(image.Pt((sz-d.Size.X)/2, (sz-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: image.Pt(sz, sz)}
	}
}

func (u *UI) donutLegend() layout.Widget {
	sd := u.statsOr()
	row := func(col color.NRGBA, label, val string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.dot(8, col)),
				gapW(7),
				rigid(u.text(11, font.Normal, u.pal.Text2, label)),
				spacerFlex(),
				rigid(u.text(11, font.SemiBold, u.pal.Text, val)),
			)
		}
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(row(u.pal.Primary, "已完成", comma(sd.done))),
			gapH(8),
			rigid(row(u.pal.Amber, "进行中", comma(sd.inprog))),
			gapH(8),
			rigid(row(u.pal.Border2, "未开始", comma(sd.unlabeled))),
			gapH(8),
			rigid(func(gtx layout.Context) layout.Dimensions {
				paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, maxWidth(gtx), 1)).Op())
				return layout.Inset{Top: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.text(11, font.Normal, u.pal.Text3, "剩余图片")),
						spacerFlex(),
						rigid(u.text(11, font.SemiBold, u.pal.Text, comma(sd.unlabeled+sd.inprog))),
					)
				})
			}),
		)
	}
}

type issueData struct {
	icon, title, count, desc, action string
	iconC                            color.NRGBA
}

func (u *UI) issuesCard() layout.Widget {
	sd := u.statsOr()
	var issues []issueData
	if sd.emptyDone > 0 {
		issues = append(issues, issueData{"alert", "空标注图片", fmt.Sprintf("%d 张", sd.emptyDone),
			"图片标记为已完成，但没有任何标注对象", "", u.pal.Amber})
	}
	if len(sd.labels) > 0 {
		issues = append(issues, issueData{"info", "类别分布", fmt.Sprintf("%d 个标签", len(sd.labels)),
			"样本较少的类别建议补充图片", "", u.pal.Primary})
	}
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(issues)+1)
		children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
			paint.FillShape(gtx.Ops, u.pal.Panel, clip.Rect(image.Rect(0, 0, maxWidth(gtx), 1)).Op())
			return layout.Inset{Left: unit.Dp(16), Right: unit.Dp(16), Top: unit.Dp(12), Bottom: unit.Dp(12)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						rigid(u.text(13.5, font.Bold, u.pal.Text, "质检问题")),
						gapW(8),
						rigid(u.badge(fmt.Sprintf("%d", len(issues)))),
						spacerFlex(),
					)
				})
		}))
		if len(issues) == 0 {
			issues = append(issues, issueData{"check", "未发现问题", "", "当前工作区的标注状态良好", "", u.pal.Green})
		}
		for i, it := range issues {
			it := it
			last := i == len(issues)-1
			children = append(children, rigid(u.issueRow(it, last)))
		}
		return u.strokeCard(11, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})(gtx)
	}
}

func (u *UI) issueRow(it issueData, last bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return func(gtx layout.Context) layout.Dimensions {
			d := layout.Inset{Left: unit.Dp(16), Right: unit.Dp(16), Top: unit.Dp(9), Bottom: unit.Dp(9)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						flexed(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								rigid(u.icon(it.icon, 14, it.iconC)),
								gapW(8),
								rigid(u.text(11.5, font.Medium, u.pal.Text, it.title)),
							)
						}),
						rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(100), gtx.Dp(16)))
							return u.text(11.5, font.Normal, u.pal.Text3, it.count)(gtx)
						}),
						flexed(func(gtx layout.Context) layout.Dimensions {
							return u.text(10.5, font.Normal, u.pal.Text3, it.desc)(gtx)
						}),
						rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(70), gtx.Dp(16)))
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								flexed(func(gtx layout.Context) layout.Dimensions {
									return u.textEnd(11, font.SemiBold, u.pal.Primary, it.action)(gtx)
								}),
							)
						}),
					)
				})
			if !last {
				paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, d.Size.Y-1, d.Size.X, d.Size.Y)).Op())
			}
			return d
		}(gtx)
	}
}

// ---------- shared card helpers ----------

// card draws a padded panel with a soft shadow and hairline border. The
// content is stretched to the full available width minus padding.
func (u *UI) card(padX, padY unit.Dp, content layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		px, py := gtx.Dp(padX), gtx.Dp(padY)
		w := maxWidth(gtx)
		inner := gtx
		inner.Constraints.Min.X = 0
		inner.Constraints.Max.X = max(0, w-2*px)
		macro := op.Record(gtx.Ops)
		d := content(inner)
		call := macro.Stop()
		h := d.Size.Y + 2*py
		radius := gtx.Dp(11)
		shadow(gtx, image.Pt(w, h), radius)
		strokeRR(gtx, image.Pt(w, h), radius, 1, u.pal.Border, u.pal.Panel)
		off := op.Offset(image.Pt(px, py)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

// strokeCard draws a full-width bordered panel without padding; the content
// controls its own insets.
func (u *UI) strokeCard(radiusDP unit.Dp, content layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w := maxWidth(gtx)
		inner := gtx
		inner.Constraints.Min.X = 0
		inner.Constraints.Max.X = w
		macro := op.Record(gtx.Ops)
		d := content(inner)
		call := macro.Stop()
		radius := gtx.Dp(radiusDP)
		shadow(gtx, image.Pt(w, d.Size.Y), radius)
		strokeRR(gtx, image.Pt(w, d.Size.Y), radius, 1, u.pal.Border, u.pal.Panel)
		call.Add(gtx.Ops)
		return layout.Dimensions{Size: image.Pt(w, d.Size.Y)}
	}
}

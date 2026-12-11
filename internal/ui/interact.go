package ui

import (
	"image"
	"image/color"
	"log"
	"math"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/EasySI/EasyBZ/internal/domain"
)

// ---------- coordinate mapping ----------

func imgSize(rec *domain.ImageRecord, fw, fh int) (float64, float64) {
	iw, ih := float64(fw), float64(fh)
	if rec != nil {
		if rec.Width > 0 {
			iw = float64(rec.Width)
		}
		if rec.Height > 0 {
			ih = float64(rec.Height)
		}
	}
	return iw, ih
}

func (u *UI) toFrame(rec *domain.ImageRecord, fw, fh int, p domain.Point) f32.Point {
	iw, ih := imgSize(rec, fw, fh)
	return f32.Pt(float32(p.X/iw)*float32(fw), float32(p.Y/ih)*float32(fh))
}

func (u *UI) frameRect(rec *domain.ImageRecord, fw, fh int, r domain.Rect) image.Rectangle {
	iw, ih := imgSize(rec, fw, fh)
	return image.Rect(
		int(r.MinX/iw*float64(fw)), int(r.MinY/ih*float64(fh)),
		int(r.MaxX/iw*float64(fw)), int(r.MaxY/ih*float64(fh)),
	)
}

func (u *UI) frameToImg(rec *domain.ImageRecord, fw, fh int, p f32.Point) domain.Point {
	iw, ih := imgSize(rec, fw, fh)
	x := float64(p.X) / float64(fw) * iw
	y := float64(p.Y) / float64(fh) * ih
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x > iw {
		x = iw
	}
	if y > ih {
		y = ih
	}
	return domain.Point{X: x, Y: y}
}

// ---------- real annotation rendering ----------

func (u *UI) drawReal(gtx layout.Context, rec *domain.ImageRecord, fw, fh int) {
	if u.initBool("obj.visible", true).Value {
		for i := range rec.Annotations {
			a := rec.Annotations[i]
			u.drawOneAnnotation(gtx, rec, a, fw, fh, a.ID == u.selAnn)
		}
	}
	u.drawInProgress(gtx, rec, fw, fh)
}

func (u *UI) drawOneAnnotation(gtx layout.Context, rec *domain.ImageRecord, a domain.Annotation, fw, fh int, selected bool) {
	col := u.labelColor(a.Label)
	switch a.Type {
	case domain.ShapeRectangle:
		if len(a.Points) < 2 {
			return
		}
		r := u.frameRect(rec, fw, fh, domain.NewRect(a.Points[0], a.Points[1]))
		paintFill(gtx, r, withA(col, 0x18))
		outlineRect(gtx, r, 2, col)
		u.annoLabel(gtx, r, a.Label, col, false, selected)
		if selected {
			u.handles(gtx, r, col)
		}

	case domain.ShapeRotatedRect:
		if a.Center == nil || a.Size == nil {
			return
		}
		pts := rotatedCorners(a)
		fp := make([]f32.Point, 0, 4)
		for _, p := range pts {
			fp = append(fp, u.toFrame(rec, fw, fh, p))
		}
		fillPolygon(gtx, fp, withA(col, 0x18))
		strokePolygon(gtx, fp, 2, col)
		r := u.frameRect(rec, fw, fh, a.Bounds())
		u.annoLabel(gtx, r, a.Label, col, false, selected)
		if selected {
			for _, p := range fp {
				fillCircle(gtx, p, 4, u.pal.White)
				fillCircle(gtx, p, 2.5, col)
			}
		}

	case domain.ShapePolygon, domain.ShapePolyline:
		if len(a.Points) < 2 {
			return
		}
		fp := make([]f32.Point, 0, len(a.Points))
		for _, p := range a.Points {
			fp = append(fp, u.toFrame(rec, fw, fh, p))
		}
		if a.Type == domain.ShapePolygon && len(fp) >= 3 {
			fillPolygon(gtx, fp, withA(col, 0x30))
			strokePolygon(gtx, fp, 2, col)
		} else {
			strokePolyline(gtx, fp, 2, col)
		}
		for _, p := range fp {
			r := float32(3.2)
			if selected {
				r = 4.5
			}
			fillCircle(gtx, p, r+1.5, col)
			fillCircle(gtx, p, r, u.pal.White)
		}
		if len(fp) > 0 {
			b := u.frameRect(rec, fw, fh, a.Bounds())
			_ = b
			u.segLabel(gtx, int(fp[0].X), int(fp[0].Y)-6, a.Label, "", col)
		}

	case domain.ShapePoint:
		if len(a.Points) == 0 {
			return
		}
		p := u.toFrame(rec, fw, fh, a.Points[0])
		fillCircle(gtx, p, 6, withA(col, 0x33))
		fillCircle(gtx, p, 3.5, col)
		u.segLabel(gtx, int(p.X)+8, int(p.Y)-6, a.Label, "", col)

	case domain.ShapeMask:
		// While erasing this mask, the in-memory buffer is drawn instead so the
		// erased pixels disappear live without rewriting the file every frame.
		if u.canvas.mask.active && u.canvas.mask.erase && a.ID == u.canvas.mask.targetID {
			return
		}
		if abs := u.maskAbsPath(a.MaskPath); abs != "" {
			if img, ok := u.imageOp(abs); ok {
				sceneFill(gtx, img, image.Rect(0, 0, fw, fh))
			}
		}
		r := u.frameRect(rec, fw, fh, a.Bounds())
		if r.Empty() {
			return
		}
		outlineDashed(gtx, r, col)
		u.annoLabel(gtx, r, a.Label, col, true, selected)
	}
}

func rotatedCorners(a domain.Annotation) []domain.Point {
	cx, cy := a.Center.X, a.Center.Y
	hw, hh := a.Size.W/2, a.Size.H/2
	rad := a.Angle * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	local := [][2]float64{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}}
	out := make([]domain.Point, 0, 4)
	for _, l := range local {
		out = append(out, domain.Point{
			X: cx + l[0]*cos - l[1]*sin,
			Y: cy + l[0]*sin + l[1]*cos,
		})
	}
	return out
}

// paintFillRect fills an axis-aligned rectangle with a solid colour.
func paintFillRect(gtx layout.Context, r image.Rectangle, col color.NRGBA) {
	if r.Empty() {
		return
	}
	paint.FillShape(gtx.Ops, col, clip.Rect(r).Op())
}

// paintFill fills an axis-aligned rectangle with a translucent colour.
func paintFill(gtx layout.Context, r image.Rectangle, col color.NRGBA) {
	if r.Empty() {
		return
	}
	paintFillRect(gtx, r, col)
}

func (u *UI) drawInProgress(gtx layout.Context, rec *domain.ImageRecord, fw, fh int) {
	// The live brush/eraser layer, uploaded fresh each frame while dragging.
	if u.canvas.mask.active && u.canvas.mask.buf != nil {
		layer := sceneImage{op: paint.NewImageOp(u.canvas.mask.buf), size: u.canvas.mask.buf.Bounds().Size()}
		sceneFill(gtx, layer, image.Rect(0, 0, fw, fh))
	}
	col := u.labelColor(u.currentLabelName())
	if u.canvas.drawing {
		r := u.frameRect(rec, fw, fh, domain.NewRect(u.canvas.start, u.canvas.cur))
		paintFill(gtx, r, withA(col, 0x18))
		outlineRect(gtx, r, 2, col)
		u.handles(gtx, r, col)
	}
	if len(u.canvas.poly) > 0 {
		fp := make([]f32.Point, 0, len(u.canvas.poly)+1)
		for _, p := range u.canvas.poly {
			fp = append(fp, u.toFrame(rec, fw, fh, p))
		}
		if u.canvas.hover {
			tail := f32.Pt(float32(u.canvas.px)/float32(imgW(rec, fw))*float32(fw),
				float32(u.canvas.py)/float32(imgH(rec, fh))*float32(fh))
			fp = append(fp, tail)
		}
		if len(fp) >= 2 {
			strokePolyline(gtx, fp, 1.6, col)
		}
		for _, p := range fp {
			fillCircle(gtx, p, 3.5, col)
		}
	}
}

func imgW(rec *domain.ImageRecord, fw int) int {
	if rec != nil && rec.Width > 0 {
		return rec.Width
	}
	return fw
}

func imgH(rec *domain.ImageRecord, fh int) int {
	if rec != nil && rec.Height > 0 {
		return rec.Height
	}
	return fh
}

// outlineDashed approximates a dashed outline for masks we cannot paint.
func outlineDashed(gtx layout.Context, r image.Rectangle, col color.NRGBA) {
	const dash = 6
	for x := r.Min.X; x < r.Max.X; x += dash * 2 {
		x2 := min(x+dash, r.Max.X)
		paintFillRect(gtx, image.Rect(x, r.Min.Y, x2, r.Min.Y+1), col)
		paintFillRect(gtx, image.Rect(x, r.Max.Y-1, x2, r.Max.Y), col)
	}
	for y := r.Min.Y; y < r.Max.Y; y += dash * 2 {
		y2 := min(y+dash, r.Max.Y)
		paintFillRect(gtx, image.Rect(r.Min.X, y, r.Min.X+1, y2), col)
		paintFillRect(gtx, image.Rect(r.Max.X-1, y, r.Max.X, y2), col)
	}
}

// ---------- input ----------

func (u *UI) activeToolKind() string {
	tools := toolsForMode(u.mode)
	if u.tool < 0 || u.tool >= len(tools) {
		return "cursor"
	}
	return tools[u.tool].icon
}

func (u *UI) handleCanvasInput(gtx layout.Context, rec *domain.ImageRecord, W, H, fw, fh, fx, fy int, canPan bool) {
	tag := &u.canvas
	kind := u.activeToolKind()
	origin := f32.Pt(float32(fx), float32(fy))

	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target: tag,
			Kinds:  pointer.Press | pointer.Release | pointer.Drag | pointer.Move | pointer.Scroll,
			// Scroll ranges default to {0,0}, which makes Gio clamp every wheel
			// event to zero before delivery. Declare a wide range so the canvas
			// actually receives the wheel delta and can zoom.
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
		})
		if !ok {
			break
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		canvasPos := pe.Position
		ip := u.frameToImg(rec, fw, fh, canvasPos.Sub(origin))
		u.canvas.px = int(ip.X)
		u.canvas.py = int(ip.Y)
		u.canvas.hover = true

		// In crop mode a drag selects a region instead of drawing annotations;
		// scroll still zooms through to the normal handler below.
		if u.crop.active {
			switch pe.Kind {
			case pointer.Press:
				if pe.Buttons.Contain(pointer.ButtonSecondary) {
					u.crop = cropState{}
					gtx.Execute(op.InvalidateCmd{})
				} else if pe.Buttons.Contain(pointer.ButtonPrimary) {
					gtx.Execute(key.FocusCmd{Tag: tag})
					u.crop.dragging = true
					u.crop.start = ip
					u.crop.cur = ip
					u.crop.have = false
					gtx.Execute(op.InvalidateCmd{})
				}
				continue
			case pointer.Drag:
				if u.crop.dragging {
					u.crop.cur = ip
					gtx.Execute(op.InvalidateCmd{})
				}
				continue
			case pointer.Release:
				if u.crop.dragging {
					u.crop.dragging = false
					r := domain.NewRect(u.crop.start, ip)
					if r.MaxX-r.MinX >= 2 && r.MaxY-r.MinY >= 2 {
						u.crop.r = r
						u.crop.have = true
					}
					gtx.Execute(op.InvalidateCmd{})
				}
				continue
			}
		}

		switch pe.Kind {
		case pointer.Scroll:
			if pe.Scroll.Y != 0 {
				u.zoomAtCursor(canvasPos, W, H, fw, fh, fx, fy, pe.Scroll.Y)
				gtx.Execute(op.InvalidateCmd{})
			}
		case pointer.Press:
			gtx.Execute(key.FocusCmd{Tag: tag})
			u.canvas.pressAddedVertex = false
			u.canvas.pressPointAnn = ""
			u.canvas.panning = false
			// A primary press on a zoomed frame may turn into a long-press pan.
			// Brush/eraser strokes own the drag, so they never enter pan mode.
			u.canvas.panCandidate = canPan && pe.Buttons.Contain(pointer.ButtonPrimary) &&
				kind != "brush" && kind != "eraser"
			u.canvas.downPos = canvasPos
			u.canvas.downTime = pe.Time
			u.canvas.movedEarly = !u.canvas.panCandidate
			u.canvas.pressActive = false
			if kind == "polygon" || kind == "polyline" {
				// Right-click finishes an in-progress polygon/polyline.
				if pe.Buttons.Contain(pointer.ButtonSecondary) {
					u.finishPolygon()
					continue
				}
				// Double-click, or clicking the first vertex, also finishes it.
				if u.handlePolyPress(rec, fw, fh, pe, ip) {
					continue
				}
			}
			u.canvasPress(rec, ip, kind)
			// Track this press for long-press panning and ask for a frame at the
			// threshold so the grab cursor can appear while the pointer is still.
			if u.canvas.panCandidate {
				u.canvas.pressActive = true
				u.canvas.pressWall = gtx.Now
				gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(250 * time.Millisecond)})
			}
		case pointer.Drag:
			if u.canvas.panning {
				u.canvas.panX += float64(canvasPos.X - u.canvas.panLast.X)
				u.canvas.panY += float64(canvasPos.Y - u.canvas.panLast.Y)
				u.canvas.panLast = canvasPos
				gtx.Execute(op.InvalidateCmd{})
				continue
			}
			if u.canvas.panCandidate && !u.canvas.movedEarly {
				moved := math.Hypot(float64(canvasPos.X-u.canvas.downPos.X),
					float64(canvasPos.Y-u.canvas.downPos.Y))
				if moved < 4 {
					continue
				}
				if pe.Time-u.canvas.downTime >= 250*time.Millisecond {
					u.beginPan(canvasPos)
					gtx.Execute(op.InvalidateCmd{})
					continue
				}
				u.canvas.movedEarly = true
			}
			if u.canvas.mask.active {
				u.maskPaint(ip)
				gtx.Execute(op.InvalidateCmd{})
			}
			if u.canvas.drawing {
				u.canvas.cur = ip
			}
			if u.canvas.moving {
				u.canvasDragMove(rec, ip)
			}
		case pointer.Release:
			wasPanning := u.canvas.panning
			u.canvas.panning = false
			u.canvas.panCandidate = false
			u.canvas.pressActive = false
			u.canvas.pressAddedVertex = false
			u.canvas.pressPointAnn = ""
			if !wasPanning {
				u.canvasRelease(rec, ip)
			}
		case pointer.Move:
			// hover position already recorded
		}
	}

	u.handleCanvasKeys(gtx)
}

// beginPan starts panning a zoomed image and cancels whatever the initiating
// press had started, so a long-press never edits the annotation.
func (u *UI) beginPan(canvasPos f32.Point) {
	u.canvas.panning = true
	u.canvas.panLast = canvasPos
	u.canvas.drawing = false
	u.canvas.moving = false
	u.cancelMask()
	if u.canvas.pressAddedVertex && len(u.canvas.poly) > 0 {
		u.canvas.poly = u.canvas.poly[:len(u.canvas.poly)-1]
		u.canvas.pressAddedVertex = false
	}
	if u.canvas.pressPointAnn != "" {
		u.deleteAnnotation(u.canvas.pressPointAnn)
		u.canvas.pressPointAnn = ""
	}
}

// zoomAtCursor zooms by one step around the pointer so the image point under
// the cursor stays put.
func (u *UI) zoomAtCursor(canvasPos f32.Point, W, H, fw, fh, fx, fy int, scrollY float32) {
	if fw <= 0 || fh <= 0 {
		return
	}
	step := 10
	if scrollY > 0 {
		step = -step // scrolling down zooms out
	}
	newZoom := u.zoomPct + step
	if newZoom < 10 {
		newZoom = 10
	}
	if newZoom > 400 {
		newZoom = 400
	}
	if newZoom == u.zoomPct {
		return
	}
	u0 := (float64(canvasPos.X) - float64(fx)) / float64(fw)
	v0 := (float64(canvasPos.Y) - float64(fy)) / float64(fh)
	scale := float64(newZoom) / float64(max(u.zoomPct, 1))
	fw2 := float64(fw) * scale
	fh2 := float64(fh) * scale
	fx2 := float64(canvasPos.X) - u0*fw2
	fy2 := float64(canvasPos.Y) - v0*fh2
	u.canvas.panX = fx2 - (float64(W)-fw2)/2
	u.canvas.panY = fy2 - (float64(H)-fh2)/2
	u.zoomPct = newZoom
}

// handlePolyPress reports whether the press finished the in-progress polygon
// (and so should not add another vertex). A press finishes the shape when it is
// a double-click on the last vertex or a click on the first vertex.
func (u *UI) handlePolyPress(rec *domain.ImageRecord, fw, fh int, pe pointer.Event, ip domain.Point) bool {
	const (
		doubleClickWindow = 350 * time.Millisecond
		doubleClickSlop   = 8.0 // frame pixels
	)
	dt := pe.Time - u.canvas.lastPressTime
	nearLast := u.frameDist(rec, fw, fh, ip, u.canvas.lastPressPos) <= doubleClickSlop
	doubleClick := len(u.canvas.poly) > 0 && dt >= 0 && dt <= doubleClickWindow && nearLast

	u.canvas.lastPressTime = pe.Time
	u.canvas.lastPressPos = ip

	if doubleClick {
		u.finishPolygon()
		return true
	}
	if u.canvas.polyKind != "polyline" && u.polyNearFirst(rec, fw, fh, ip) {
		u.finishPolygon()
		return true
	}
	return false
}

// polyNearFirst reports whether p is close enough to the first vertex to close
// the polygon. It requires at least three vertices, the minimum for a polygon.
func (u *UI) polyNearFirst(rec *domain.ImageRecord, fw, fh int, p domain.Point) bool {
	const closeSlop = 10.0 // frame pixels
	return len(u.canvas.poly) >= 3 && u.frameDist(rec, fw, fh, p, u.canvas.poly[0]) <= closeSlop
}

// frameDist returns the distance between two image points in frame pixels.
func (u *UI) frameDist(rec *domain.ImageRecord, fw, fh int, a, b domain.Point) float64 {
	fa := u.toFrame(rec, fw, fh, a)
	fb := u.toFrame(rec, fw, fh, b)
	dx := float64(fa.X - fb.X)
	dy := float64(fa.Y - fb.Y)
	return math.Hypot(dx, dy)
}

func (u *UI) canvasPress(rec *domain.ImageRecord, ip domain.Point, kind string) {
	switch kind {
	case "square":
		u.canvas.drawing = true
		u.canvas.start = ip
		u.canvas.cur = ip
		u.selAnn = ""
	case "polygon", "polyline":
		u.canvas.poly = append(u.canvas.poly, ip)
		u.canvas.polyKind = kind
		u.canvas.pressAddedVertex = true
	case "point":
		ann := domain.NewAnnotation("", domain.ShapePoint, u.currentLabelName(), []domain.Point{ip})
		u.commit(ann)
		u.canvas.pressPointAnn = u.selAnn
	case "cursor":
		u.selAnn = u.hitTest(rec, ip)
		if u.selAnn != "" {
			u.beginMove(rec, ip)
		}
	case "brush":
		u.startBrush(rec, ip)
	case "eraser":
		u.startEraser(rec, ip)
	default:
		// rotate has no commit path in this build.
	}
}

func (u *UI) canvasRelease(rec *domain.ImageRecord, ip domain.Point) {
	if u.canvas.mask.active {
		u.finishMask(rec)
	}
	if u.canvas.drawing {
		u.canvas.drawing = false
		start, cur := u.canvas.start, ip
		dx := math.Abs(cur.X - start.X)
		dy := math.Abs(cur.Y - start.Y)
		if dx >= 2 && dy >= 2 {
			ann := domain.NewAnnotation("", domain.ShapeRectangle, u.currentLabelName(),
				[]domain.Point{start, cur})
			u.commit(ann)
		}
	}
	if u.canvas.moving {
		u.canvas.moving = false
		u.persistCurrent()
	}
}

func (u *UI) beginMove(rec *domain.ImageRecord, ip domain.Point) {
	for i := range rec.Annotations {
		a := &rec.Annotations[i]
		if a.ID != u.selAnn {
			continue
		}
		if a.Type == domain.ShapeMask {
			// Moving a mask would desync its bitmap from the annotation bounds;
			// only the eraser edits masks in this build.
			return
		}
		u.pushUndo(rec.Annotations)
		u.canvas.moving = true
		u.canvas.moveStart = ip
		u.canvas.movePts = append([]domain.Point(nil), a.Points...)
		if a.Center != nil {
			c := *a.Center
			u.canvas.moveCenter = &c
		} else {
			u.canvas.moveCenter = nil
		}
		return
	}
}

func (u *UI) canvasDragMove(rec *domain.ImageRecord, ip domain.Point) {
	dx := ip.X - u.canvas.moveStart.X
	dy := ip.Y - u.canvas.moveStart.Y
	for i := range rec.Annotations {
		a := &rec.Annotations[i]
		if a.ID != u.selAnn {
			continue
		}
		if len(u.canvas.movePts) == len(a.Points) {
			for j := range a.Points {
				a.Points[j] = domain.Point{X: u.canvas.movePts[j].X + dx, Y: u.canvas.movePts[j].Y + dy}
			}
		}
		if u.canvas.moveCenter != nil && a.Center != nil {
			a.Center.X = u.canvas.moveCenter.X + dx
			a.Center.Y = u.canvas.moveCenter.Y + dy
		}
		return
	}
}

// pointInPolygon reports whether p lies inside the closed polygon using the
// even-odd (ray casting) rule. Degenerate polygons always report false.
func pointInPolygon(pts []domain.Point, p domain.Point) bool {
	if len(pts) < 3 {
		return false
	}
	inside := false
	j := len(pts) - 1
	for i := 0; i < len(pts); i++ {
		xi, yi := pts[i].X, pts[i].Y
		xj, yj := pts[j].X, pts[j].Y
		if (yi > p.Y) != (yj > p.Y) {
			x := (xj-xi)*(p.Y-yi)/(yj-yi) + xi
			if p.X < x {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

// hitTest returns the topmost annotation under ip. Polygons and rotated
// rectangles use exact point-in-polygon testing so clicks in their empty
// corners do not select them; other shapes keep the cheap bounding-box test.
func (u *UI) hitTest(rec *domain.ImageRecord, ip domain.Point) string {
	if rec == nil {
		return ""
	}
	for i := len(rec.Annotations) - 1; i >= 0; i-- {
		a := rec.Annotations[i]
		switch a.Type {
		case domain.ShapePolygon:
			if pointInPolygon(a.Points, ip) {
				return a.ID
			}
			continue
		case domain.ShapeRotatedRect:
			if a.Center != nil && a.Size != nil && pointInPolygon(rotatedCorners(a), ip) {
				return a.ID
			}
			continue
		}
		b := a.Bounds()
		if ip.X >= b.MinX && ip.X <= b.MaxX && ip.Y >= b.MinY && ip.Y <= b.MaxY {
			return a.ID
		}
	}
	return ""
}

func (u *UI) handleCanvasKeys(gtx layout.Context) {
	// Plain (unmodified) keys.
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &u.canvas})
		if !ok {
			break
		}
		ke, ok := ev.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		if ke.Modifiers&(key.ModCtrl|key.ModAlt|key.ModSuper) != 0 {
			continue
		}
		u.handlePlainKey(ke)
	}
	// Ctrl-modified keys (save / undo / redo).
	ctrl := key.ModCtrl
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &u.canvas, Required: ctrl})
		if !ok {
			break
		}
		ke, ok := ev.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		u.handleCtrlKey(ke)
	}
	// Ctrl+Shift-modified keys (redo).
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &u.canvas, Required: key.ModCtrl | key.ModShift})
		if !ok {
			break
		}
		ke, ok := ev.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		if name := strings.ToUpper(string(ke.Name)); name == "Z" {
			u.redo()
		}
	}
}

func (u *UI) handlePlainKey(ke key.Event) {
	switch ke.Name {
	case key.NameDeleteForward, key.NameDeleteBackward:
		u.deleteSelected()
	case key.NameEnter, key.NameReturn:
		u.finishPolygon()
	case key.NameEscape:
		u.canvas.poly = nil
		u.canvas.drawing = false
		u.canvas.moving = false
		u.cancelMask()
		u.selAnn = ""
	case key.NameLeftArrow:
		u.prevImage()
	case key.NameRightArrow:
		u.nextImage()
	default:
		name := strings.ToUpper(string(ke.Name))
		if len(name) == 1 && name[0] >= '1' && name[0] <= '9' {
			u.selectLabel(int(name[0] - '1'))
			return
		}
		switch name {
		case "A":
			u.prevImage()
		case "D":
			u.nextImage()
		case "V":
			u.selectToolByIcon("cursor")
		case "R":
			u.selectToolByIcon("square")
		case "P":
			u.selectToolByIcon("polygon")
		case "K":
			u.selectToolByIcon("point")
		case "L":
			u.selectToolByIcon("polyline")
		case "O":
			u.selectToolByIcon("rotate")
		case "B":
			u.selectToolByIcon("brush")
		case "E":
			u.selectToolByIcon("eraser")
		}
	}
}

func (u *UI) handleCtrlKey(ke key.Event) {
	switch strings.ToUpper(string(ke.Name)) {
	case "S":
		u.saveNow()
	case "Z":
		u.undo()
	case "Y":
		u.redo()
	}
}

func (u *UI) finishPolygon() {
	if len(u.canvas.poly) < 2 {
		u.canvas.poly = nil
		return
	}
	typ := domain.ShapePolygon
	closed := true
	if u.canvas.polyKind == "polyline" {
		typ = domain.ShapePolyline
		closed = false
	}
	if typ == domain.ShapePolygon && len(u.canvas.poly) >= 3 {
		ann := domain.NewAnnotation("", typ, u.currentLabelName(),
			append([]domain.Point(nil), u.canvas.poly...))
		ann.Closed = closed
		u.commit(ann)
	}
	u.canvas.poly = nil
	// Invalidate the last press so the click that ended this shape cannot be
	// mistaken for the first half of a double-click on the next shape.
	u.canvas.lastPressTime = -time.Second
}

func (u *UI) commit(ann domain.Annotation) {
	if u.sess == nil {
		return
	}
	if rec := u.sess.Current(); rec != nil {
		u.pushUndo(rec.Annotations)
	}
	if err := u.sess.AddAnnotation(ann); err != nil {
		log.Printf("easybz: add annotation: %v", err)
		return
	}
	if rec := u.sess.Current(); rec != nil && len(rec.Annotations) > 0 {
		u.selAnn = rec.Annotations[len(rec.Annotations)-1].ID
	}
}

func (u *UI) persistCurrent() {
	if u.sess == nil {
		return
	}
	if err := u.sess.SaveCurrent(); err != nil {
		log.Printf("easybz: save current: %v", err)
	}
}

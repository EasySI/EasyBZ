package ui

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/EasySI/EasyBZ/internal/config"
	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/session"
	"github.com/EasySI/EasyBZ/internal/store"
)

// recImagePath resolves the absolute on-disk path of a record's image.
func (u *UI) recImagePath(rec *domain.ImageRecord) string {
	if rec == nil || u.sess == nil || u.sess.WS == nil {
		return ""
	}
	return u.sess.WS.ResolveImage(rec)
}

// selectThumb switches the active image in the live session.
func (u *UI) selectThumb(t wsThumb) {
	if u.sess == nil {
		return
	}
	if t.recIndex < 0 || t.recIndex >= len(u.sess.Records) {
		return
	}
	u.sess.Index = t.recIndex
	u.selAnn = ""
	u.canvas = canvasState{}
	u.crop = cropState{}
	u.resetHistory()
}

// openSession installs a freshly opened workspace and resets transient state.
func (u *UI) openSession(s *session.Session, mode WorkspaceMode) {
	// Release decoded images from any previously open project before
	// installing the new one.
	u.clearImageCache()
	u.sess = s
	u.mode = mode
	u.project = s.Title()
	u.screen = ScreenWorkspace
	u.modal = ModalNone
	u.tool = 1
	if mode == ModeSegmentation {
		u.tool = 2
	}
	u.labelIdx = 0
	u.selAnn = ""
	u.canvas = canvasState{}
	u.crop = cropState{}
	u.resetHistory()
	u.setSel("ws.tab", 0)
	u.setSel("ws.label", 0)
	u.rememberRecent(s.WS.Root)
}

// openWorkspacePath opens the workspace rooted at root.
func (u *UI) openWorkspacePath(root string) {
	if strings.TrimSpace(root) == "" {
		return
	}
	s, err := session.Open(root)
	if err != nil {
		u.report("打开工作区", err)
		return
	}
	u.openSession(s, inferMode(s))
}

// inferMode guesses the workspace mode from the shapes already present.
func inferMode(s *session.Session) WorkspaceMode {
	var rect, poly, mask int
	for _, rec := range s.Records {
		for _, a := range rec.Annotations {
			switch a.Type {
			case domain.ShapeMask:
				mask++
			case domain.ShapePolygon:
				poly++
			case domain.ShapeRectangle, domain.ShapeRotatedRect:
				rect++
			}
		}
	}
	switch {
	case mask > 0 && mask >= poly:
		return ModeMask
	case poly > rect:
		return ModeSegmentation
	default:
		return ModeDetection
	}
}

// recentAlive reports whether p still looks like a workspace: an existing
// directory that contains the project manifest. I/O errors other than
// "not exist" keep the entry, so a transient failure does not silently drop a
// workspace from the list.
func recentAlive(p string) bool {
	st, err := os.Stat(p)
	if err != nil {
		return !os.IsNotExist(err)
	}
	if !st.IsDir() {
		return false
	}
	if _, err := os.Stat(filepath.Join(p, store.ProjectFileName)); err != nil {
		return !os.IsNotExist(err)
	}
	return true
}

// pruneRecents drops remembered workspaces that no longer exist on disk so the
// welcome page stops listing deleted or moved projects. It persists the cleaned
// list only when something was removed.
func (u *UI) pruneRecents() {
	paths := u.cfg.RecentProjects
	if len(paths) == 0 {
		return
	}
	out := paths[:0]
	for _, p := range paths {
		if recentAlive(p) {
			out = append(out, p)
			continue
		}
		delete(u.recentCache, p)
	}
	u.cfg.RecentProjects = out
	if len(out) == len(paths) {
		return
	}
	if err := config.Save(u.cfg); err != nil {
		log.Printf("easybz: save config: %v", err)
	}
}

// rememberRecent records root at the head of the recent-projects list.
func (u *UI) rememberRecent(root string) {
	root = filepath.Clean(root)
	out := []string{root}
	for _, p := range u.cfg.RecentProjects {
		if filepath.Clean(p) != root {
			out = append(out, p)
		}
		if len(out) >= 8 {
			break
		}
	}
	u.cfg.RecentProjects = out
	delete(u.recentCache, root)
	if err := config.Save(u.cfg); err != nil {
		log.Printf("easybz: save config: %v", err)
	}
}

// closeToWelcome leaves the workspace for the welcome screen, refreshing the
// cached recent-project summaries so they reflect the work just done.
func (u *UI) closeToWelcome() {
	u.screen = ScreenWelcome
	u.clearImageCache()
	u.recentCache = make(map[string]recentInfo)
	u.pruneRecents()
}

// openStatistics switches to the analytics & QA page. It is a no-op without an
// open workspace, since the page is derived entirely from the live session.
func (u *UI) openStatistics() {
	if u.sess == nil {
		return
	}
	u.stats = nil // force a fresh snapshot on the next frame
	u.screen = ScreenStatistics
}

// titleBack handles the title-bar back arrow: from the statistics page it
// returns to the workspace, otherwise it returns to the welcome screen.
func (u *UI) titleBack() {
	switch u.screen {
	case ScreenStatistics:
		u.screen = ScreenWorkspace
		return
	case ScreenVideo:
		u.closeVideoPage()
		return
	case ScreenImageConv:
		u.closeConvertPage()
		return
	}
	u.closeToWelcome()
}

func statusInfo(st domain.ImageStatus) (string, pillKind) {
	switch st {
	case domain.StatusDone:
		return "已完成", pillGreen
	case domain.StatusInProgress:
		return "进行中", pillAmber
	case domain.StatusSkipped:
		return "已跳过", pillGray
	default:
		return "未标注", pillGray
	}
}

func shapeIcon(t domain.ShapeType) string {
	switch t {
	case domain.ShapePolygon:
		return "polygon"
	case domain.ShapePoint:
		return "point"
	case domain.ShapePolyline:
		return "polyline"
	case domain.ShapeRotatedRect:
		return "rotate"
	case domain.ShapeMask:
		return "brush"
	default:
		return "square"
	}
}

// labelColor resolves the display colour for a label name.
func (u *UI) labelColor(name string) color.NRGBA {
	if u.sess != nil {
		for i, l := range u.sess.Project.Labels {
			if l.Name == name {
				return parseColor(l.Color, paletteColor(i))
			}
		}
	}
	h := 0
	for _, r := range name {
		h = h*31 + int(r)
	}
	return paletteColor(h)
}

// toolsForMode lists the shape tools that actually create annotations. Rotated
// rect still has no commit path, so it is not offered; brush and eraser are
// limited to the modes that actually edit masks.
func toolsForMode(mode WorkspaceMode) []wsTool {
	switch mode {
	case ModeMask:
		return []wsTool{
			{"选择", "cursor", "V"}, {"画笔", "brush", "B"}, {"橡皮", "eraser", "E"},
			{"多边形", "polygon", "P"}, {"关键点", "point", "K"}, {"折线", "polyline", "L"},
		}
	case ModeSegmentation:
		return []wsTool{
			{"选择", "cursor", "V"}, {"矩形", "square", "R"}, {"多边形", "polygon", "P"},
			{"关键点", "point", "K"}, {"折线", "polyline", "L"}, {"掩码", "brush", "B"},
		}
	default:
		return []wsTool{
			{"选择", "cursor", "V"}, {"矩形", "square", "R"}, {"多边形", "polygon", "P"},
			{"关键点", "point", "K"}, {"折线", "polyline", "L"},
		}
	}
}

func canvasIconsForMode(mode WorkspaceMode) (a, b []string) {
	zoom := []string{"zoomOut", "zoomIn", "fit"}
	switch mode {
	case ModeMask:
		return []string{"cursor", "brush", "eraser"}, zoom
	case ModeSegmentation:
		return []string{"cursor", "square", "polygon", "brush"}, zoom
	default:
		return []string{"cursor", "square", "polygon"}, zoom
	}
}

// liveSpec derives the workspace view model from the open session.
func (u *UI) liveSpec() wsSpec {
	s := u.sess
	st := s.Compute()
	n := len(s.Records)
	idx := s.Index
	rec := s.Current()

	fileName, dims := "—", "—"
	statusLabel, statusKind := "未标注", pillGray
	countBadge := fmt.Sprintf("0 / %d", n)
	indexLabel := fmt.Sprintf("第 0 / %d 张", n)
	if n == 0 {
		indexLabel = "暂无图片"
	}
	if rec != nil {
		fileName = filepath.Base(rec.Path)
		if rec.Width > 0 && rec.Height > 0 {
			dims = fmt.Sprintf("%d × %d", rec.Width, rec.Height)
		}
		statusLabel, statusKind = statusInfo(rec.Status)
		countBadge = fmt.Sprintf("%d / %d", idx+1, n)
		indexLabel = fmt.Sprintf("第 %d / %d 张", idx+1, n)
	}

	// Labels.
	labels := make([]wsLabel, 0, len(s.Project.Labels))
	for i, l := range s.Project.Labels {
		labels = append(labels, wsLabel{
			name:   l.Name,
			col:    parseColor(l.Color, paletteColor(i)),
			hotkey: l.Hotkey,
			active: i == u.labelIdx,
		})
	}
	if len(labels) == 0 {
		labels = append(labels, wsLabel{name: "object", col: paletteColor(0), hotkey: "1", active: true})
	}
	if u.labelIdx < 0 || u.labelIdx >= len(labels) {
		u.labelIdx = 0
		for i := range labels {
			labels[i].active = i == 0
		}
	}

	// Tools.
	tools := toolsForMode(u.mode)
	if u.tool < 0 || u.tool >= len(tools) {
		u.tool = 0
	}
	ci1, ci2 := canvasIconsForMode(u.mode)

	tab0 := "标注"
	if u.mode == ModeMask {
		tab0 = "掩码"
	}

	// Selected/primary annotation metadata.
	obj := u.objInfo(rec)
	rows := u.rowsFor(rec)

	thumbScene := "street"
	if u.mode == ModeMask {
		thumbScene = "aerial"
	}

	zoom := u.zoomPct
	if zoom <= 0 {
		zoom = 100
	}
	cx, cy := u.canvas.px, u.canvas.py

	visible := "标注可见"
	if u.mode == ModeMask {
		visible = "掩码可见"
	}

	saveTime := ""
	if rec != nil && !rec.UpdatedAt.IsZero() {
		saveTime = rec.UpdatedAt.Local().Format("15:04")
	} else if !s.Project.UpdatedAt.IsZero() {
		saveTime = s.Project.UpdatedAt.Local().Format("15:04")
	}
	if saveTime == "" {
		saveTime = "--:--"
	}

	return wsSpec{
		project: s.Title(), saveTime: saveTime, mode: u.mode,
		fileName: fileName, dims: dims, countBadge: countBadge, indexLabel: indexLabel,
		progressPct: float32(st.DoneRatio()),
		progLeft:    fmt.Sprintf("已标注 %d", st.Done),
		progRight:   fmt.Sprintf("进行中 %d", st.InProgress),
		filterTotal: fmt.Sprintf("全部 %d", st.Total),
		filterOpen:  fmt.Sprintf("未标注 %d", st.Unlabeled),
		filterProg:  fmt.Sprintf("进行中 %d", st.InProgress),
		filterDone:  fmt.Sprintf("已完成 %d", st.Done),
		thumbScene:  thumbScene,
		thumbs:      u.buildThumbs(idx, n),
		statusLabel: statusLabel, statusKind: statusKind, visible: visible,
		tools: tools, toolActive: u.tool,
		canvasIcons1: ci1, canvasIcons2: ci2,
		zoom: fmt.Sprintf("%d%%", zoom), coordX: fmt.Sprintf("%d", cx), coordY: fmt.Sprintf("%d", cy),
		tab0:    tab0,
		labels:  labels,
		objName: obj.name, objSub: obj.sub, objIcon: obj.icon, objCol: obj.col, objPill: obj.pill,
		props: obj.props,
		rows:  rows,
	}
}

type objMeta struct {
	name, sub, pill, icon string
	col                   color.NRGBA
	props                 [4][2]string
}

func (u *UI) objInfo(rec *domain.ImageRecord) objMeta {
	empty := objMeta{
		name: "—", sub: "未选中对象", icon: "cursor", col: u.pal.Text3, pill: "",
		props: [4][2]string{{"对象", "0"}, {"类型", "—"}, {"来源", "手动"}, {"坐标", "—"}},
	}
	if rec == nil {
		return empty
	}
	var a *domain.Annotation
	for i := range rec.Annotations {
		if rec.Annotations[i].ID == u.selAnn {
			a = &rec.Annotations[i]
			break
		}
	}
	if a == nil && len(rec.Annotations) > 0 {
		a = &rec.Annotations[0]
	}
	if a == nil {
		empty.props[0] = [2]string{"对象", "0"}
		return empty
	}
	col := u.labelColor(a.Label)
	b := a.Bounds()
	icon := shapeIcon(a.Type)
	sub := typeName(a.Type)
	pill := ""
	if a.Confidence != nil {
		pill = fmt.Sprintf("%.2f", *a.Confidence)
	}
	props := [4][2]string{}
	switch a.Type {
	case domain.ShapeRectangle, domain.ShapeRotatedRect:
		props = [4][2]string{
			{"x / y", fmt.Sprintf("%d, %d", int(b.MinX), int(b.MinY))},
			{"宽 × 高", fmt.Sprintf("%d × %d", int(b.Width()), int(b.Height()))},
			{"类型", "矩形框"},
			{"来源", "手动"},
		}
	case domain.ShapePolygon:
		props = [4][2]string{
			{"顶点数", fmt.Sprintf("%d", len(a.Points))},
			{"类型", "多边形"},
			{"闭合", "是"},
			{"来源", "手动"},
		}
	case domain.ShapePoint:
		if len(a.Points) == 1 {
			props[0] = [2]string{"坐标", fmt.Sprintf("%d, %d", int(a.Points[0].X), int(a.Points[0].Y))}
		}
		props[1] = [2]string{"类型", "关键点"}
		props[2] = [2]string{"可见", boolStr(a.Visible)}
		props[3] = [2]string{"来源", "手动"}
	default:
		props = [4][2]string{
			{"坐标", fmt.Sprintf("%d, %d", int(b.MinX), int(b.MinY))},
			{"类型", typeName(a.Type)},
			{"可见", boolStr(a.Visible)},
			{"来源", "手动"},
		}
	}
	return objMeta{
		name: a.Label, sub: sub, pill: pill, icon: icon, col: col, props: props,
	}
}

func boolStr(b bool) string {
	if b {
		return "是"
	}
	return "否"
}

func typeName(t domain.ShapeType) string {
	switch t {
	case domain.ShapeRectangle:
		return "矩形框"
	case domain.ShapePolygon:
		return "多边形"
	case domain.ShapePoint:
		return "关键点"
	case domain.ShapePolyline:
		return "折线"
	case domain.ShapeRotatedRect:
		return "旋转框"
	case domain.ShapeMask:
		return "掩码"
	default:
		return string(t)
	}
}

func (u *UI) rowsFor(rec *domain.ImageRecord) []wsRow {
	if rec == nil {
		return nil
	}
	out := make([]wsRow, 0, len(rec.Annotations))
	for _, a := range rec.Annotations {
		out = append(out, wsRow{
			id:     a.ID,
			name:   a.Label,
			meta:   rowMeta(a),
			icon:   shapeIcon(a.Type),
			col:    u.labelColor(a.Label),
			active: a.ID == u.selAnn,
		})
		if len(out) >= 200 {
			break
		}
	}
	return out
}

func rowMeta(a domain.Annotation) string {
	b := a.Bounds()
	switch a.Type {
	case domain.ShapeRectangle, domain.ShapeRotatedRect:
		return fmt.Sprintf("%d × %d", int(b.Width()), int(b.Height()))
	case domain.ShapePolygon:
		return fmt.Sprintf("%d 顶点", len(a.Points))
	case domain.ShapePoint:
		return "关键点"
	case domain.ShapePolyline:
		return fmt.Sprintf("%d 点", len(a.Points))
	case domain.ShapeMask:
		return "掩码"
	default:
		return typeName(a.Type)
	}
}

// buildThumbs maps live records to sidebar thumbnails. Large sessions are
// windowed around the active index to bound per-frame work and decode cost.
func (u *UI) buildThumbs(idx, n int) []wsThumb {
	if n == 0 {
		return nil
	}
	vis := u.visibleIndices()
	if len(vis) == 0 {
		return nil
	}
	// Window a large filtered set around the active image.
	pos := 0
	for i, vi := range vis {
		if vi >= idx {
			pos = i
			break
		}
		pos = i + 1
	}
	start, end := 0, len(vis)
	if len(vis) > 240 {
		start = pos - 60
		if start < 0 {
			start = 0
		}
		end = start + 240
		if end > len(vis) {
			end = len(vis)
			start = end - 240
			if start < 0 {
				start = 0
			}
		}
	}
	out := make([]wsThumb, 0, end-start)
	for _, vi := range vis[start:end] {
		rec := u.sess.Records[vi]
		out = append(out, u.thumbSpec(vi, rec, vi == idx))
	}
	return out
}

func (u *UI) thumbSpec(i int, rec *domain.ImageRecord, active bool) wsThumb {
	name := filepath.Base(rec.Path)
	sub := "—"
	if rec.Width > 0 && rec.Height > 0 {
		sub = fmt.Sprintf("%d × %d", rec.Width, rec.Height)
	}
	if !rec.UpdatedAt.IsZero() {
		sub += " · " + rec.UpdatedAt.Local().Format("15:04")
	}
	kind := "square"
	unit := "个对象"
	switch u.mode {
	case ModeSegmentation:
		kind = "polygon"
		unit = "个区域"
	case ModeMask:
		kind = "brush"
		unit = "个掩码"
	}
	if len(rec.Annotations) > 0 {
		kind = shapeIcon(rec.Annotations[0].Type)
	}
	count := fmt.Sprintf("%d %s", len(rec.Annotations), unit)
	scene := "street"
	if u.mode == ModeMask {
		scene = "aerial"
	}
	return wsThumb{
		name: name, sub: sub, count: count, kind: kind,
		scene: scene, path: u.recImagePath(rec), recIndex: i,
		done: rec.Status == domain.StatusDone, active: active,
	}
}

// currentLabelName returns the label new annotations should receive.
func (u *UI) currentLabelName() string {
	if u.sess == nil || len(u.sess.Project.Labels) == 0 {
		return "object"
	}
	if u.labelIdx < 0 || u.labelIdx >= len(u.sess.Project.Labels) {
		return u.sess.Project.Labels[0].Name
	}
	return u.sess.Project.Labels[u.labelIdx].Name
}

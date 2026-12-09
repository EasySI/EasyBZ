package ui

import (
	"path/filepath"
	"strings"

	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/session"
)

// cloneAnnotations makes a deep-enough copy for undo snapshots: point slices
// and the geometry pointers are duplicated so later in-place edits do not
// mutate the snapshot.
func cloneAnnotations(in []domain.Annotation) []domain.Annotation {
	if len(in) == 0 {
		return nil
	}
	out := make([]domain.Annotation, len(in))
	copy(out, in)
	for i := range out {
		if in[i].Points != nil {
			out[i].Points = append([]domain.Point(nil), in[i].Points...)
		}
		if in[i].Center != nil {
			c := *in[i].Center
			out[i].Center = &c
		}
		if in[i].Size != nil {
			s := *in[i].Size
			out[i].Size = &s
		}
		if in[i].Confidence != nil {
			f := *in[i].Confidence
			out[i].Confidence = &f
		}
	}
	return out
}

// resetHistory drops the undo/redo stacks, e.g. when the active image changes.
func (u *UI) resetHistory() {
	u.undoStk = nil
	u.redoStk = nil
}

// pushUndo records the pre-edit annotation list and clears the redo stack.
func (u *UI) pushUndo(cur []domain.Annotation) {
	u.undoStk = append(u.undoStk, cloneAnnotations(cur))
	if len(u.undoStk) > 100 {
		u.undoStk = u.undoStk[len(u.undoStk)-100:]
	}
	u.redoStk = nil
}

func (u *UI) canUndo() bool { return len(u.undoStk) > 0 }
func (u *UI) canRedo() bool { return len(u.redoStk) > 0 }

// undo restores the previous annotation snapshot on the current image.
func (u *UI) undo() {
	rec := u.currentRecord()
	if rec == nil || len(u.undoStk) == 0 {
		return
	}
	u.redoStk = append(u.redoStk, cloneAnnotations(rec.Annotations))
	last := len(u.undoStk) - 1
	rec.Annotations = u.undoStk[last]
	u.undoStk = u.undoStk[:last]
	u.selAnn = ""
	if u.sess != nil {
		if err := u.sess.SaveCurrent(); err != nil {
			u.report("保存标注", err)
		}
	}
}

// redo re-applies the most recently undone snapshot.
func (u *UI) redo() {
	rec := u.currentRecord()
	if rec == nil || len(u.redoStk) == 0 {
		return
	}
	u.undoStk = append(u.undoStk, cloneAnnotations(rec.Annotations))
	last := len(u.redoStk) - 1
	rec.Annotations = u.redoStk[last]
	u.redoStk = u.redoStk[:last]
	u.selAnn = ""
	if u.sess != nil {
		if err := u.sess.SaveCurrent(); err != nil {
			u.report("保存标注", err)
		}
	}
}

// visibleCache memoises the record indices matching the current search and
// status filter, so the sidebar and navigation do not rescan every frame.
type visibleCache struct {
	valid   bool
	sess    *session.Session
	rev     uint64
	query   string // trimmed, before lowercasing
	filter  int
	indices []int
}

// recMatches reports whether rec passes the status filter and lowercase query.
func recMatches(rec *domain.ImageRecord, query string, filter int) bool {
	if rec == nil {
		return false
	}
	if query != "" && !strings.Contains(strings.ToLower(filepath.Base(rec.Path)), query) {
		return false
	}
	switch filter {
	case 1:
		return rec.Status == domain.StatusUnlabeled
	case 2:
		return rec.Status == domain.StatusInProgress
	case 3:
		return rec.Status == domain.StatusDone
	}
	return true
}

// visibleIndices returns the record indices passing the current filter/search.
// The result is cached and only rebuilt when the query, filter or session
// contents change.
func (u *UI) visibleIndices() []int {
	if u.sess == nil {
		return nil
	}
	query := strings.TrimSpace(u.ed("ws.search").Text())
	filter := u.sel("ws.filter")
	rev := u.sess.Revision()
	c := &u.vis
	if c.valid && c.sess == u.sess && c.rev == rev && c.query == query && c.filter == filter {
		return c.indices
	}
	q := strings.ToLower(query)
	out := make([]int, 0, len(u.sess.Records))
	for i, rec := range u.sess.Records {
		if recMatches(rec, q, filter) {
			out = append(out, i)
		}
	}
	c.valid, c.sess, c.rev, c.query, c.filter, c.indices = true, u.sess, rev, query, filter, out
	return out
}

// gotoIndex switches the active image, resetting transient state and history.
func (u *UI) gotoIndex(i int) {
	if u.sess == nil || len(u.sess.Records) == 0 {
		return
	}
	n := len(u.sess.Records)
	i = ((i % n) + n) % n
	u.sess.Index = i
	u.selAnn = ""
	u.canvas = canvasState{}
	u.resetHistory()
}

// nextImage advances to the next image visible under the current filter.
func (u *UI) nextImage() {
	if u.sess == nil || len(u.sess.Records) == 0 {
		return
	}
	vis := u.visibleIndices()
	if len(vis) == 0 {
		return
	}
	cur := u.sess.Index
	for _, i := range vis {
		if i > cur {
			u.gotoIndex(i)
			return
		}
	}
	u.gotoIndex(vis[0])
}

// prevImage moves to the previous image visible under the current filter.
func (u *UI) prevImage() {
	if u.sess == nil || len(u.sess.Records) == 0 {
		return
	}
	vis := u.visibleIndices()
	if len(vis) == 0 {
		return
	}
	cur := u.sess.Index
	for i := len(vis) - 1; i >= 0; i-- {
		if vis[i] < cur {
			u.gotoIndex(vis[i])
			return
		}
	}
	u.gotoIndex(vis[len(vis)-1])
}

func (u *UI) setStatus(st domain.ImageStatus) {
	if u.sess == nil {
		return
	}
	if err := u.sess.SetStatus(st); err != nil {
		u.report("更新状态", err)
	}
}

// statusAndNext marks the current image and advances to the next one.
func (u *UI) statusAndNext(st domain.ImageStatus) {
	if u.sess == nil {
		return
	}
	if err := u.sess.SetStatus(st); err != nil {
		u.report("更新状态", err)
	}
	u.nextImage()
}

func (u *UI) saveNow() {
	if u.sess == nil {
		return
	}
	if err := u.sess.SaveCurrent(); err != nil {
		u.report("保存标注", err)
		return
	}
	if err := u.sess.SaveProject(); err != nil {
		u.report("保存项目", err)
		return
	}
	u.notify(noticeGreen, "check", "保存成功")
}

// deleteAnnotation removes the annotation with the given id, recording it for undo.
func (u *UI) deleteAnnotation(id string) {
	if id == "" || u.sess == nil {
		return
	}
	if rec := u.sess.Current(); rec != nil {
		u.pushUndo(rec.Annotations)
	}
	if err := u.sess.DeleteAnnotation(id); err != nil {
		u.report("删除标注", err)
	}
	if u.selAnn == id {
		u.selAnn = ""
	}
}

// deleteSelected removes the active annotation, recording it for undo.
func (u *UI) deleteSelected() {
	u.deleteAnnotation(u.selAnn)
}

// selectToolByIcon activates the current-mode tool whose icon matches.
func (u *UI) selectToolByIcon(icon string) {
	tools := toolsForMode(u.mode)
	for i, t := range tools {
		if t.icon == icon {
			u.tool = i
			return
		}
	}
}

// selectLabel chooses a project label by index.
func (u *UI) selectLabel(i int) {
	if u.sess == nil || i < 0 || i >= len(u.sess.Project.Labels) {
		return
	}
	u.labelIdx = i
	u.setSel("ws.label", i)
}

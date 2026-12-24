package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/paint"

	"github.com/EasySI/EasyBZ/internal/config"
	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/formats"
	"github.com/EasySI/EasyBZ/internal/session"
	"github.com/EasySI/EasyBZ/internal/store"
)

// report logs a failed operation and surfaces a short toast so an error that
// previously only reached the log is visible. The toast states only that it
// failed; details stay in the log.
func (u *UI) report(action string, err error) {
	if err == nil {
		return
	}
	log.Printf("easybz: %s: %v", action, err)
	u.notify(noticeAmber, "alert", action+"失败")
}

// opOutcome is the result of a background operation. When err is non-nil the
// operation failed; otherwise msg (with kind/icon) is shown as a toast.
type opOutcome struct {
	kind noticeKind
	icon string
	msg  string
	err  error
}

// pendingOp is a background operation queued to start on the next frame.
type pendingOp struct {
	label string
	work  func() opOutcome
	done  func(opOutcome) // runs on the UI goroutine
}

// opResult carries a finished operation back to the UI goroutine.
type opResult struct {
	label string
	out   opOutcome
	done  func(opOutcome)
}

// beginOp queues work to run on a background goroutine while the UI shows a
// blocking progress screen. The work starts on the next frame so the frame that
// triggered it finishes without racing the worker; while busy is set the UI
// renders only the progress screen and never reads session state, so the worker
// may safely mutate the session. done runs on the UI goroutine afterwards.
func (u *UI) beginOp(label string, work func() opOutcome, done func(opOutcome)) {
	if u.busy != "" || u.queued != nil {
		return
	}
	u.busy = label
	u.queued = &pendingOp{label: label, work: work, done: done}
	if u.onDecoded != nil {
		u.onDecoded() // schedule the frame that starts the work
	}
}

// drainOps starts any queued operation and applies finished ones, always on the
// UI goroutine.
func (u *UI) drainOps() {
	if p := u.queued; p != nil {
		u.queued = nil
		if u.opDone == nil {
			u.opDone = make(chan opResult, 4)
		}
		go func() {
			out := p.work()
			u.opDone <- opResult{label: p.label, out: out, done: p.done}
			if u.onDecoded != nil {
				u.onDecoded()
			}
		}()
	}
	if u.opDone == nil {
		return
	}
	for {
		select {
		case r := <-u.opDone:
			u.busy = ""
			if r.done != nil {
				r.done(r.out)
			} else if r.out.err != nil {
				u.report(r.label, r.out.err)
			} else if r.out.msg != "" {
				u.notify(r.out.kind, r.out.icon, r.out.msg)
			}
		default:
			return
		}
	}
}

// busyOverlay renders the blocking progress screen shown during a background
// import or export.
func (u *UI) busyOverlay(gtx layout.Context) layout.Dimensions {
	paint.Fill(gtx.Ops, u.pal.BG)
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.text(14, font.Bold, u.pal.Text, u.busy+"…")),
			gapH(6),
			rigid(u.text(11.5, font.Normal, u.pal.Text3, "正在处理，请稍候")),
		)
	})
}

// defaultRoot picks a fresh workspace directory under the user's home folder.
func defaultRoot(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "新建工作区"
	}
	base := "EasyBZ"
	if home, err := os.UserHomeDir(); err == nil {
		base = filepath.Join(home, "EasyBZ")
	}
	root := filepath.Join(base, name)
	for i := 1; ; i++ {
		if _, err := os.Stat(filepath.Join(root, store.ProjectFileName)); os.IsNotExist(err) {
			if _, err2 := os.Stat(root); os.IsNotExist(err2) {
				return root
			}
		}
		root = filepath.Join(base, fmt.Sprintf("%s-%d", name, i))
	}
}

// sameFolder reports whether a and b resolve to the same directory. Windows
// paths are compared case-insensitively.
func sameFolder(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return false
	}
	return strings.EqualFold(filepath.Clean(absA), filepath.Clean(absB))
}

// createProject reads the new-project form and materialises a workspace.
func (u *UI) createProject() {
	name := strings.TrimSpace(u.ed("np.name").Text())
	if name == "" {
		name = "新建工作区"
	}
	root := strings.TrimSpace(u.ed("np.path").Text())
	if root == "" {
		root = defaultRoot(name)
	} else if _, err := os.Stat(filepath.Join(root, store.ProjectFileName)); err == nil {
		// An existing workspace was chosen: open it instead of clobbering it.
		u.openWorkspacePath(root)
		return
	}
	copyImages := u.sel("np.store") == 0
	s, err := session.Create(root, name, "", copyImages)
	if err != nil {
		u.report("新建工作区", err)
		return
	}
	// Persist the label set configured in the form onto the new project.
	u.ensureNPLabels()
	u.npSyncEditor(u.sel("np.labelsel")) // commit any in-flight edits
	s.Project.Labels = append([]domain.Label(nil), u.npLabels...)
	if err := s.SaveProject(); err != nil {
		u.report("保存项目标签", err)
	}
	u.npInited = false
	u.setSel("np.labelsel", 0)
	mode := ModeDetection
	switch u.sel("np.kind") {
	case 1:
		mode = ModeSegmentation
	case 2:
		mode = ModeMask
	}
	u.openSession(s, mode)
	u.notify(noticeGreen, "check", "创建成功")
}

// startImport begins the import flow. With a workspace already open there is
// nothing to explain, so it goes straight to the folder picker; without one it
// shows the dialog whose explanatory copy also covers creating a workspace.
func (u *UI) startImport() {
	if u.sess != nil {
		u.openBrowse("", ModalNone, u.openOrImportFolder)
		return
	}
	u.modal = ModalImport
}

// openOrImportFolder inspects a chosen directory: an existing workspace is
// opened, an annotation dataset is imported, and anything else is treated as a
// folder of images to add to a (possibly newly created) workspace.
func (u *UI) openOrImportFolder(dir string) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, store.ProjectFileName)); err == nil {
		// Picking the folder of the workspace that is already open means the
		// user wants its images imported, not a reload of the same workspace;
		// reopening would make the import dialog appear to do nothing.
		if u.sess != nil && sameFolder(dir, u.sess.WS.Root) {
			u.importImages(dir)
			return
		}
		u.openWorkspacePath(dir)
		return
	}
	if f, ok := detectFormat(dir); ok {
		u.importDataset(dir, f)
		return
	}
	u.importImages(dir)
}

// detectFormat recognises a supported annotation dataset layout in dir. It is
// deliberately conservative so an ordinary image folder is never mistaken for
// a dataset by a stray XML or JSON file.
func detectFormat(dir string) (formats.Format, bool) {
	if _, err := os.Stat(filepath.Join(dir, "annotations.json")); err == nil {
		return formats.FormatCOCO, true
	}
	if _, err := os.Stat(filepath.Join(dir, "data.yaml")); err == nil {
		return formats.FormatYOLO, true
	}
	if _, err := os.Stat(filepath.Join(dir, "classes.txt")); err == nil {
		if fi, err := os.Stat(filepath.Join(dir, "labels")); err == nil && fi.IsDir() {
			return formats.FormatYOLO, true
		}
	}
	// Pascal VOC conventionally nests XML under Annotations/.
	if fi, err := os.Stat(filepath.Join(dir, "Annotations")); err == nil && fi.IsDir() {
		return formats.FormatVOC, true
	}
	var labelMe bool
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || labelMe {
			return nil
		}
		if strings.ToLower(filepath.Ext(path)) != ".json" {
			return nil
		}
		data, rerr := os.ReadFile(path)
		if rerr == nil && strings.Contains(string(data), "\"shapes\"") &&
			strings.Contains(string(data), "\"imagePath\"") {
			labelMe = true
		}
		return nil
	})
	if labelMe {
		return formats.FormatLabelMe, true
	}
	return "", false
}

// importImages adds every supported image under dir to the current workspace,
// creating a referencing workspace first when none is open. The scan and copy
// run in the background so the window stays responsive.
func (u *UI) importImages(dir string) {
	if u.sess == nil {
		name := filepath.Base(filepath.Clean(dir))
		var created *session.Session
		u.beginOp("导入图片", func() opOutcome {
			s, err := session.Create(defaultRoot(name), name, dir, false)
			if err != nil {
				return opOutcome{err: err}
			}
			created = s
			return opOutcome{kind: noticeGreen, icon: "check", msg: "导入成功"}
		}, func(out opOutcome) {
			if out.err != nil {
				u.reportImport(out.err)
				return
			}
			u.openSession(created, inferMode(created))
			u.notify(out.kind, out.icon, out.msg)
		})
		return
	}
	u.beginOp("导入图片", func() opOutcome {
		added, err := u.sess.ImportFolder(dir)
		if err != nil {
			return opOutcome{err: err}
		}
		if added == 0 {
			return opOutcome{kind: noticeAmber, icon: "info", msg: "这些图片已在工作区中"}
		}
		return opOutcome{kind: noticeGreen, icon: "check", msg: fmt.Sprintf("已导入 %d 张图片", added)}
	}, func(out opOutcome) {
		if out.err != nil {
			u.reportImport(out.err)
			return
		}
		u.afterImport()
		u.notify(out.kind, out.icon, out.msg)
	})
}

// reportImport surfaces import failures, giving the common "nothing usable in
// this folder" case a clearer message than the generic failure toast.
func (u *UI) reportImport(err error) {
	if errors.Is(err, session.ErrNoImages) {
		u.notify(noticeAmber, "info", "没有找到支持的图片（JPG / PNG / BMP / GIF / TIFF / WebP）")
		return
	}
	u.report("导入图片", err)
}

// importDataset reads an external annotation dataset and merges it into the
// current workspace (creating one first when needed). Parsing and merging run
// in the background so a large dataset does not freeze the window.
func (u *UI) importDataset(dir string, f formats.Format) {
	var (
		newSess *session.Session
		created bool
	)
	u.beginOp("导入数据集", func() opOutcome {
		records, err := formats.Import(context.Background(), f, dir, formats.ImportOptions{})
		if err != nil {
			return opOutcome{err: err}
		}
		s := u.sess
		if s == nil {
			name := filepath.Base(filepath.Clean(dir))
			// Create empty and let MergeRecords add the records so the parsed
			// annotations are preserved (ImportFolder would strip them).
			s, err = session.Create(defaultRoot(name), name, "", false)
			if err != nil {
				return opOutcome{err: err}
			}
			created = true
		}
		if _, err := s.MergeRecords(records); err != nil {
			return opOutcome{err: err}
		}
		newSess = s
		return opOutcome{kind: noticeGreen, icon: "check", msg: "导入成功"}
	}, func(out opOutcome) {
		if out.err != nil {
			u.report("导入数据集", out.err)
			return
		}
		if created {
			u.openSession(newSess, inferMode(newSess))
			u.mode = inferMode(u.sess)
			u.tool = 1
			if u.mode == ModeSegmentation {
				u.tool = 2
			}
		}
		u.afterImport()
		u.notify(out.kind, out.icon, out.msg)
	})
}

// afterImport resets the active-index view and leaves the import dialog.
func (u *UI) afterImport() {
	u.modal = ModalNone
	if u.sess == nil {
		return
	}
	u.selAnn = ""
	u.canvas = canvasState{}
}

// doExport writes the current project to the format selected in the export
// dialog.
func (u *UI) doExport() {
	if u.sess == nil {
		return
	}
	f := formatFromIndex(u.sel("ex.format"))
	dir := strings.TrimSpace(u.ed("ex.path").Text())
	if dir == "" {
		dir = filepath.Join(defaultRoot(u.sess.Title()), "export-"+string(f))
	}
	images := make([]domain.ImageRecord, 0, len(u.sess.Records))
	// Range: 0 = done only, 1 = done + in progress, 2 = all, 3 = current image.
	scope := u.sel("ex.range")
	for _, rec := range u.sess.Records {
		if !u.exportIncludes(rec, scope) {
			continue
		}
		r := *rec
		r.Path = u.sess.WS.ResolveImage(rec)
		images = append(images, r)
	}
	opts := formats.ExportOptions{
		CopyImages: u.bl("ex.copYimg").Value,
		OnlyDone:   scope == 0,
	}
	// Snapshot the project so the worker reads an immutable copy.
	project := *u.sess.Project
	project.Labels = append([]domain.Label(nil), project.Labels...)
	u.beginOp("导出标注", func() opOutcome {
		if err := formats.Export(context.Background(), f, dir, &project, images, opts); err != nil {
			return opOutcome{err: err}
		}
		return opOutcome{kind: noticeGreen, icon: "check", msg: "导出成功"}
	}, func(out opOutcome) {
		if out.err != nil {
			u.report("导出", out.err)
			return
		}
		u.closeModal()
		u.notify(out.kind, out.icon, out.msg)
	})
}

// exportIncludes reports whether rec is in the export scope selected in the
// export dialog.
func (u *UI) exportIncludes(rec *domain.ImageRecord, scope int) bool {
	switch scope {
	case 0:
		return rec.Status == domain.StatusDone
	case 1:
		return rec.Status == domain.StatusDone || rec.Status == domain.StatusInProgress
	case 2:
		return true
	case 3:
		return u.sess != nil && rec == u.sess.Current()
	}
	return true
}

// exportImageCount counts the images that would be exported under the current
// range selection.
func (u *UI) exportImageCount() int {
	if u.sess == nil {
		return 0
	}
	scope := u.sel("ex.range")
	n := 0
	for _, rec := range u.sess.Records {
		if u.exportIncludes(rec, scope) {
			n++
		}
	}
	return n
}

func formatFromIndex(i int) formats.Format {
	switch i {
	case 1:
		return formats.FormatCOCO
	case 2:
		return formats.FormatLabelMe
	case 3:
		return formats.FormatVOC
	default:
		return formats.FormatYOLO
	}
}

// saveSettings persists the settings form and applies the chosen theme.
func (u *UI) saveSettings() {
	switch u.sel("set.theme") {
	case 1:
		u.cfg.Theme = "dark"
	case 2:
		u.cfg.Theme = "system"
	default:
		u.cfg.Theme = "light"
	}
	switch u.sel("set.thumb") {
	case 1:
		u.cfg.ThumbnailSize = 160
	case 2:
		u.cfg.ThumbnailSize = 240
	default:
		u.cfg.ThumbnailSize = 120
	}
	u.syncTheme()
	if err := config.Save(u.cfg); err != nil {
		u.report("保存设置", err)
	}
	u.closeModal()
}

// thumbSel maps a thumbnail size in pixels to its segmented-control index.
func thumbSel(n int) int {
	switch n {
	case 120:
		return 0
	case 240:
		return 2
	default:
		return 1
	}
}

// resetSettings restores factory defaults for the settings form.
func (u *UI) resetSettings() {
	def := config.Default()
	u.cfg.Theme = def.Theme
	u.cfg.ThumbnailSize = def.ThumbnailSize
	u.syncTheme()
	_ = config.Save(u.cfg)
	u.setSel("set.theme", 0)
	u.setSel("set.thumb", thumbSel(def.ThumbnailSize))
	u.setSel("set.nav", 0)
	u.closeModal()
}

// syncTheme recomputes u.dark from the configured preference, resolving
// "system" through the OS dark-mode setting.
func (u *UI) syncTheme() {
	if u.cfg.Theme == "system" {
		u.dark = systemPrefersDark()
		return
	}
	u.dark = u.cfg.Theme == "dark"
}

// toggleTheme flips between light and dark and persists the choice.
func (u *UI) toggleTheme() {
	u.dark = !u.dark
	if u.dark {
		u.cfg.Theme = "dark"
		u.setSel("set.theme", 1)
	} else {
		u.cfg.Theme = "light"
		u.setSel("set.theme", 0)
	}
	if err := config.Save(u.cfg); err != nil {
		u.report("保存设置", err)
	}
}

// statsData is the per-frame snapshot rendered by the statistics page. It is
// derived from the live session, or from the bundled demo figures when no
// workspace is open (so the screenshot test still renders fully).
type statsData struct {
	title, updated                                            string
	total, done, inprog, unlabeled, skipped, emptyDone, annos int
	pct                                                       float32
	avg                                                       float64
	labels                                                    []barData
}

func (u *UI) computeStats() *statsData {
	if u.sess == nil {
		return &statsData{title: "未打开工作区", updated: "--:--"}
	}
	st := u.sess.Compute()
	sd := &statsData{
		title: u.sess.Title(), updated: "--:--",
		total: st.Total, done: st.Done, inprog: st.InProgress, unlabeled: st.Unlabeled,
		skipped: st.Skipped, emptyDone: st.EmptyDone, annos: st.Annotations,
		pct: float32(st.DoneRatio()), avg: st.AvgPerImage(),
	}
	if !u.sess.Project.UpdatedAt.IsZero() {
		sd.updated = u.sess.Project.UpdatedAt.Local().Format("15:04")
	}
	max := 0
	for _, lc := range st.Labels {
		if lc.Count > max {
			max = lc.Count
		}
	}
	sd.labels = make([]barData, 0, len(st.Labels))
	for _, lc := range st.Labels {
		p := float32(0)
		if max > 0 {
			p = float32(lc.Count) / float32(max)
		}
		sd.labels = append(sd.labels, barData{
			name: lc.Name, col: u.labelColor(lc.Name), pct: p, val: comma(lc.Count),
		})
	}
	return sd
}

func (u *UI) statsOr() *statsData {
	if u.stats != nil {
		return u.stats
	}
	return u.computeStats()
}

// comma formats an integer with thousands separators.
func comma(n int) string {
	s := fmt.Sprintf("%d", n)
	neg := ""
	if strings.HasPrefix(s, "-") {
		neg, s = "-", s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return neg + b.String()
}

package ui

import (
	"image"
	"image/color"
	"log"
	"time"

	"gioui.org/f32"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/config"
	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/session"
)

// canvasState holds the transient pointer/drawing state for the active image.
type canvasState struct {
	// rectangle drag
	drawing bool
	start   domain.Point
	cur     domain.Point

	// polygon build-up
	poly     []domain.Point
	polyKind string

	// last primary press, used to detect a double-click that finishes a polygon
	lastPressTime time.Duration
	lastPressPos  domain.Point

	// panning of a zoomed image
	panX, panY   float64
	panning      bool
	panCandidate bool
	movedEarly   bool
	downPos      f32.Point
	downTime     time.Duration
	panLast      f32.Point

	// long-press recognition: a primary press held on a pannable image turns
	// into pan mode once pressWall+250ms elapses, even while stationary, so the
	// grab cursor appears immediately on long-press.
	pressActive bool
	pressWall   time.Time

	// tool side effects of the current press, undone if it turns into a pan
	pressAddedVertex bool
	pressPointAnn    string

	// move drag on the selected annotation
	moving     bool
	moveStart  domain.Point
	movePts    []domain.Point
	moveCenter *domain.Point

	// brush / eraser mask stroke
	mask maskState

	// last pointer position in image pixels, for the status bar
	px, py int
	hover  bool

	// re-registered every frame; a stable address is all Gio needs.
	tag byte
}

// maskState tracks an in-progress brush or eraser stroke. buf is the
// image-sized RGBA layer being edited; for a brush it starts empty and is
// committed as a new mask, for an eraser it is the target mask loaded from
// disk and rewritten on release.
type maskState struct {
	active     bool
	erase      bool
	buf        *image.RGBA
	col        color.NRGBA
	label      string
	targetID   string // eraser: annotation being thinned
	imgW, imgH int    // image pixel dimensions, for buffer mapping
	last       domain.Point
	hasLast    bool
}

// Screen identifies the top-level page being shown.
type Screen int

const (
	ScreenWelcome Screen = iota
	ScreenWorkspace
	ScreenStatistics
	ScreenVideo
	ScreenImageConv
)

// WorkspaceMode selects the annotation workspace variant.
type WorkspaceMode int

const (
	ModeDetection WorkspaceMode = iota
	ModeSegmentation
	ModeMask
)

// Modal identifies an overlay dialog.
type Modal int

const (
	ModalNone Modal = iota
	ModalNewProject
	ModalImport
	ModalExport
	ModalSettings
	ModalShortcuts
	ModalAI
	ModalLabel
	ModalAbout
	ModalBrowse
	ModalBase64
	ModalSaved
	ModalVideoTools
)

// base64State holds the generated data URI for the image shown in the dialog.
type base64State struct {
	name, path, mime, uri, err string
	size                       int64
	copied, wantCopy           bool
}

// savedImageInfo holds the output path shown after a crop is saved.
type savedImageInfo struct {
	path             string
	copied, wantCopy bool
}

// UI owns all widget state for a single window.
type UI struct {
	theme  *material.Theme
	icons  *iconSet
	scenes sceneSet
	mark   sceneImage // application icon used for in-app brand marks
	markOK bool

	pal     Palette
	dark    bool
	fontOK  bool
	screen  Screen
	modal   Modal
	mode    WorkspaceMode
	project string
	tool    int
	zoomPct int
	menus   int // open top-menu dropdown (1-based); 0 = none

	// Window chrome. winAction is installed by the app to drive the native
	// window; nativeDecor reports whether the OS still draws its own title bar
	// (so the custom window buttons should be hidden).
	winAction   func(system.Action)
	nativeDecor bool
	winMax      bool

	clicks  map[string]*widget.Clickable
	editors map[string]*widget.Editor
	bools   map[string]*widget.Bool
	floats  map[string]*widget.Float
	lists   map[string]*layout.List
	ints    map[string]int

	boolInit map[string]bool

	// Live data bindings.
	cfg  config.Config
	sess *session.Session

	imgs     map[string]sceneImage // full images keyed by absolute path
	thumbs   map[string]sceneImage // thumbnails keyed by absolute path
	imgLRU   keyLRU                // last-use order for imgs, drives eviction
	thumbLRU keyLRU                // last-use order for thumbs, drives eviction
	results  chan decodeResult     // completed background decodes
	jobs     chan decodeJob        // decode work queue feeding the worker pool
	pending  map[string]bool       // decode keys currently in flight
	// onDecoded schedules a redraw after a background decode finishes; set by
	// the app via SetInvalidate.
	onDecoded func()

	recentCache map[string]recentInfo // summary of recent workspaces, keyed by path
	vis         visibleCache          // memoised filtered image indices

	browse       *browseState
	browseBack   Modal
	browseOnPick func(string)

	vid  videoPageState   // video-to-images page state
	conv convertPageState // image format conversion page state

	ptrTags map[string]*int // stable pointer event targets keyed by widget
	b64     base64State     // image data URI shown in the Base64 dialog
	saved   savedImageInfo  // output path shown after saving a crop

	// Transient top-of-window message surfaced after an operation. Failures
	// that previously only went to the log show here so the user notices them.
	toastMsg   string
	toastKind  noticeKind
	toastIcon  string
	toastUntil time.Time

	// Background import/export. busy holds the progress label while one runs;
	// queued is launched at the start of the next frame (so the frame that
	// triggered it finishes without racing the worker); opDone delivers the
	// finished outcome back to the UI goroutine.
	busy   string
	queued *pendingOp
	opDone chan opResult

	selAnn   string // selected annotation id, "" for none
	labelIdx int    // selected project label index
	canvas   canvasState
	crop     cropState

	// Pending state for the new-project form.
	npLabels []domain.Label // editable label set, persisted on create
	npInited bool

	stats *statsData // snapshot computed once per statistics frame

	undoStk [][]domain.Annotation // per-image undo history (most recent last)
	redoStk [][]domain.Annotation
}

// New builds the UI and installs the bundled font into the material theme.
func New(theme *material.Theme) *UI {
	mark, markOK := loadAppMark()
	u := &UI{
		theme:       theme,
		icons:       loadIconSet(),
		scenes:      loadScenes(),
		mark:        mark,
		markOK:      markOK,
		screen:      ScreenWelcome,
		zoomPct:     100,
		clicks:      make(map[string]*widget.Clickable),
		editors:     make(map[string]*widget.Editor),
		bools:       make(map[string]*widget.Bool),
		floats:      make(map[string]*widget.Float),
		lists:       make(map[string]*layout.List),
		ints:        make(map[string]int),
		boolInit:    make(map[string]bool),
		imgs:        make(map[string]sceneImage),
		thumbs:      make(map[string]sceneImage),
		results:     make(chan decodeResult, 128),
		pending:     make(map[string]bool),
		recentCache: make(map[string]recentInfo),
		ptrTags:     make(map[string]*int),
	}
	if cfg, err := config.Load(); err == nil {
		u.cfg = cfg
	} else {
		u.cfg = config.Default()
	}
	u.pruneRecents()
	u.syncTheme()
	switch u.cfg.Theme {
	case "dark":
		u.setSel("set.theme", 1)
	case "system":
		u.setSel("set.theme", 2)
	default:
		u.setSel("set.theme", 0)
	}
	u.setSel("set.thumb", thumbSel(u.cfg.ThumbnailSize))
	if shaper, err := loadShaper(); err != nil {
		log.Printf("easybz: load bundled fonts: %v", err)
	} else {
		theme.Shaper = shaper
		theme.Face = fontFamily
		u.fontOK = true
	}
	theme.TextSize = 13
	u.applyTheme()
	return u
}

// currentRecord returns the active image record, if a session is open.
func (u *UI) currentRecord() *domain.ImageRecord {
	if u.sess == nil {
		return nil
	}
	return u.sess.Current()
}

// SetWindowAction installs the callback used by the custom title-bar buttons.
func (u *UI) SetWindowAction(fn func(system.Action)) { u.winAction = fn }

// SetInvalidate installs a callback that schedules a new frame. Background
// image decodes call it so freshly decoded images replace their placeholders.
func (u *UI) SetInvalidate(fn func()) { u.onDecoded = fn }

// SetWindowState records whether the platform draws native decorations and
// whether the window is currently maximized.
func (u *UI) SetWindowState(decorated, maximized bool) {
	u.nativeDecor = decorated
	u.winMax = maximized
}

func (u *UI) applyTheme() {
	if u.dark {
		u.pal = darkPalette()
	} else {
		u.pal = lightPalette()
	}
	u.theme.Palette.Bg = u.pal.Panel
	u.theme.Palette.Fg = u.pal.Text
	u.theme.Palette.ContrastBg = u.pal.Primary
	u.theme.Palette.ContrastFg = u.pal.White
}

// tag returns a stable pointer used as a pointer-event target.
func (u *UI) tag(key string) *int {
	t, ok := u.ptrTags[key]
	if !ok {
		t = new(int)
		u.ptrTags[key] = t
	}
	return t
}

func (u *UI) clk(key string) *widget.Clickable {
	c, ok := u.clicks[key]
	if !ok {
		c = new(widget.Clickable)
		u.clicks[key] = c
	}
	return c
}

func (u *UI) ed(key string) *widget.Editor {
	ed, ok := u.editors[key]
	if !ok {
		ed = &widget.Editor{SingleLine: true}
		u.editors[key] = ed
	}
	return ed
}

func (u *UI) bl(key string) *widget.Bool {
	b, ok := u.bools[key]
	if !ok {
		b = new(widget.Bool)
		u.bools[key] = b
	}
	return b
}

// initBool returns the persistent switch for key, applying initial once.
func (u *UI) initBool(key string, initial bool) *widget.Bool {
	b := u.bl(key)
	if !u.boolInit[key] {
		b.Value = initial
		u.boolInit[key] = true
	}
	return b
}

func (u *UI) fl(key string) *widget.Float {
	f, ok := u.floats[key]
	if !ok {
		f = new(widget.Float)
		u.floats[key] = f
	}
	return f
}

func (u *UI) ls(key string) *layout.List {
	l, ok := u.lists[key]
	if !ok {
		l = &layout.List{Axis: layout.Vertical}
		u.lists[key] = l
	}
	return l
}

func (u *UI) sel(key string) int { return u.ints[key] }
func (u *UI) setSel(key string, v int) {
	u.ints[key] = v
}

// Layout renders one frame.
func (u *UI) Layout(gtx layout.Context) layout.Dimensions {
	u.drainDecodes()
	u.drainVideo()
	u.drainImageConv()
	u.drainOps()
	u.applyTheme()
	// While a background import/export runs, render only the progress screen so
	// the UI goroutine never touches session state the worker is mutating.
	if u.busy != "" {
		return u.busyOverlay(gtx)
	}
	if !u.toastVisible() {
		return u.layoutFrame(gtx)
	}
	// Stack the transient toast above whatever screen or modal is showing.
	return layout.Stack{}.Layout(gtx,
		layout.Stacked(u.layoutFrame),
		layout.Stacked(u.toastOverlay()),
	)
}

// layoutFrame renders the current screen (and any open modal/menu).
func (u *UI) layoutFrame(gtx layout.Context) layout.Dimensions {
	paint.Fill(gtx.Ops, u.pal.BG)
	base := u.baseScreen()
	if u.modal != ModalNone {
		u.menus = 0
	}
	if u.modal == ModalNone {
		if u.menus != 0 {
			return layout.Stack{}.Layout(gtx,
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					return base(gtx)
				}),
				layout.Stacked(u.menuDismiss()),
				layout.Stacked(u.menuPopup()),
			)
		}
		return base(gtx)
	}
	return layout.Stack{}.Layout(gtx,
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return base(gtx.Disabled())
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			paint.FillShape(gtx.Ops, withA(u.pal.Black, 0x9a), clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Op())
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
		layout.Stacked(u.overlayDismiss()),
		layout.Stacked(u.modalWidget()),
	)
}

func (u *UI) overlayDismiss() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk("modal.dismiss")
		if u.clicked(gtx, ck) {
			u.closeModal()
		}
		return ck.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: gtx.Constraints.Max}
		})
	}
}

func (u *UI) closeModal() {
	// Release the generated data URI so a closed Base64 dialog does not keep a
	// potentially large string alive.
	if u.modal == ModalBase64 {
		u.b64 = base64State{}
	}
	u.modal = ModalNone
}

func (u *UI) baseScreen() layout.Widget {
	switch u.screen {
	case ScreenWorkspace:
		return u.workspace
	case ScreenStatistics:
		return u.statistics
	case ScreenVideo:
		return u.videoPage
	case ScreenImageConv:
		return u.convertPage
	default:
		return u.welcome
	}
}

func (u *UI) modalWidget() layout.Widget {
	switch u.modal {
	case ModalNewProject:
		return u.modalNewProject
	case ModalImport:
		return u.modalImport
	case ModalExport:
		return u.modalExport
	case ModalSettings:
		return u.modalSettings
	case ModalShortcuts:
		return u.modalShortcuts
	case ModalAI:
		return u.modalAI
	case ModalLabel:
		return u.modalLabel
	case ModalAbout:
		return u.modalAbout
	case ModalBrowse:
		return u.modalBrowse
	case ModalBase64:
		return u.modalBase64
	case ModalSaved:
		return u.modalSaved
	case ModalVideoTools:
		return u.modalVideoTools
	default:
		return func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
	}
}

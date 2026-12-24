package ui

import (
	"os"
	"path/filepath"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
)

// browseState is the transient state of the in-app file/directory picker.
type browseState struct {
	dir     string
	entries []string // sub-directories
	err     string

	fileMode bool     // choose a file instead of a directory
	files    []string // candidate files, filtered by exts unless showAll
	exts     []string
	showAll  bool
	onFile   func(string)
}

// openBrowse opens the directory picker at start. When the user confirms,
// onPick is called with the chosen directory and back becomes the active modal.
func (u *UI) openBrowse(start string, back Modal, onPick func(string)) {
	if start == "" || start == "/home/user/datasets/road-detection" {
		if home, err := os.UserHomeDir(); err == nil {
			start = home
		}
	}
	u.browseBack = back
	u.browseOnPick = onPick
	u.browse = &browseState{}
	u.navigateBrowse(start)
	u.modal = ModalBrowse
}

// openBrowseFile opens the file picker filtered to exts. Clicking a file calls
// onPick and closes the dialog.
func (u *UI) openBrowseFile(start string, exts []string, onPick func(string)) {
	if start == "" {
		if home, err := os.UserHomeDir(); err == nil {
			start = home
		}
	}
	u.browseBack = ModalNone
	u.browseOnPick = nil
	u.browse = &browseState{fileMode: true, exts: exts, onFile: onPick}
	u.navigateBrowse(start)
	u.modal = ModalBrowse
}

func (u *UI) pickBrowseFile(path string) {
	on := u.browse.onFile
	u.browse = nil
	u.modal = ModalNone
	if on != nil {
		on(path)
	}
}

func (u *UI) navigateBrowse(dir string) {
	if u.browse == nil {
		u.browse = &browseState{}
	}
	abs, err := filepath.Abs(dir)
	if err == nil {
		dir = abs
	}
	entries, derr := os.ReadDir(dir)
	ed := u.ed("browse.path")
	ed.SetText(dir)
	if derr != nil {
		u.browse.dir = dir
		u.browse.entries = nil
		u.browse.err = derr.Error()
		return
	}
	dirs := make([]string, 0, len(entries))
	var files []string
	for _, e := range entries {
		// Windows junctions and directory symlinks (e.g. OneDrive's "Known
		// Folder Move" Pictures/Desktop/Documents) are reported as symlinks by
		// ReadDir, not directories; os.Stat tells whether they point at a dir.
		isDir := e.IsDir()
		if !isDir && e.Type()&os.ModeSymlink != 0 {
			if st, serr := os.Stat(filepath.Join(dir, e.Name())); serr == nil && st.IsDir() {
				isDir = true
			}
		}
		if isDir {
			dirs = append(dirs, e.Name())
			continue
		}
		if u.browse.fileMode && matchExt(e.Name(), u.browse.exts, u.browse.showAll) {
			files = append(files, e.Name())
		}
	}
	u.browse.dir = dir
	u.browse.entries = dirs
	u.browse.files = files
	u.browse.err = ""
}

func matchExt(name string, exts []string, all bool) bool {
	if all {
		return true
	}
	if strings.HasPrefix(name, ".") {
		return false
	}
	ext := strings.ToLower(filepath.Ext(name))
	for _, e := range exts {
		if ext == strings.ToLower(e) {
			return true
		}
	}
	return false
}

// toggleBrowseAll switches between the extension filter and every file.
func (u *UI) toggleBrowseAll() {
	if u.browse == nil {
		return
	}
	u.browse.showAll = !u.browse.showAll
	u.navigateBrowse(u.browse.dir)
}

func (u *UI) browseUp() {
	if u.browse == nil {
		return
	}
	u.navigateBrowse(filepath.Dir(u.browse.dir))
}

func (u *UI) confirmBrowse() {
	if u.browse == nil {
		return
	}
	dir := u.browse.dir
	back := u.browseBack
	on := u.browseOnPick
	u.browse = nil
	u.browseOnPick = nil
	u.modal = back
	if on != nil {
		on(dir)
	}
}

func (u *UI) cancelBrowse() {
	u.browse = nil
	u.browseOnPick = nil
	u.modal = u.browseBack
}

func (u *UI) modalBrowse(gtx layout.Context) layout.Dimensions {
	if u.browse == nil {
		u.browse = &browseState{}
	}
	b := u.browse
	// Snapshot the listing: a click on an entry navigates mid-layout and swaps
	// b.entries, so the list must iterate a stable slice for this frame.
	dir := b.dir
	entries := append([]string(nil), b.entries...)
	files := append([]string(nil), b.files...)

	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.iconButton("browse.up", "arrowLeft", 36, u.pal.Text2, func() { u.browseUp() })),
					gapW(8),
					flexed(u.inputField("browse.path", b.dir, "输入文件夹路径")),
					gapW(8),
					rigid(u.button("browse.go", "转到", "arrowRight", btnSecondary, btnNormal, func() {
						u.navigateBrowse(u.ed("browse.path").Text())
					})),
				)
			}),
			gapH(10),
			rigid(func(gtx layout.Context) layout.Dimensions {
				if b.err == "" {
					return layout.Dimensions{}
				}
				return u.notice(noticeAmber, "alert", b.err)(gtx)
			}),
			gapH(8),
			flexed(func(gtx layout.Context) layout.Dimensions {
				l := u.ls("browse.list")
				total := len(entries) + len(files)
				return l.Layout(gtx, total, func(gtx layout.Context, i int) layout.Dimensions {
					if i < len(entries) {
						name := entries[i]
						return u.clickBox("browse.dir."+dir+"/"+name,
							boxStyle{minH: 34, padX: 9, radius: 7, hover: u.pal.Panel2, fillX: true},
							func() { u.navigateBrowse(filepath.Join(dir, name)) },
							func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
									rigid(u.icon("folder", 15, u.pal.Primary)),
									gapW(9),
									rigid(u.textTrunc(12, font.Normal, u.pal.Text, name, 1)),
								)
							})(gtx)
					}
					name := files[i-len(entries)]
					full := filepath.Join(dir, name)
					return u.clickBox("browse.file."+full,
						boxStyle{minH: 34, padX: 9, radius: 7, hover: u.pal.Panel2, fillX: true},
						func() { u.pickBrowseFile(full) },
						func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								rigid(u.icon("play", 15, u.pal.Text2)),
								gapW(9),
								flexed(u.textTrunc(12, font.Normal, u.pal.Text, name, 1)),
								rigid(u.pill(strings.ToUpper(strings.TrimPrefix(filepath.Ext(name), ".")), pillGray, false)),
							)
						})(gtx)
				})
			}),
		)
	})

	foot := func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			rigid(u.textTrunc(10.5, font.Normal, u.pal.Text3, "当前位置："+b.dir, 1)),
			spacerFlex(),
		}
		if b.fileMode {
			allLabel := "显示全部文件"
			if b.showAll {
				allLabel = "仅显示视频"
			}
			children = append(children,
				rigid(u.button("browse.all", allLabel, "list", btnGhost, btnSmall,
					func() { u.toggleBrowseAll() })),
				gapW(10),
				rigid(u.button("browse.cancel", "取消", "", btnSecondary, btnNormal, func() { u.cancelBrowse() })),
			)
		} else {
			children = append(children,
				rigid(u.button("browse.cancel", "取消", "", btnSecondary, btnNormal, func() { u.cancelBrowse() })),
				gapW(10),
				rigid(u.button("browse.pick", "选择此文件夹", "check", btnPrimary, btnNormal, func() { u.confirmBrowse() })),
			)
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
	}
	if b.fileMode {
		return u.modalShell(760, 620, "play", "选择视频文件", "支持多种视频格式，点击文件即可导入", body, foot)(gtx)
	}
	return u.modalShell(760, 620, "folder", "选择文件夹", "浏览本机目录并选择", body, foot)(gtx)
}

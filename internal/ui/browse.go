package ui

import (
	"os"
	"path/filepath"

	"gioui.org/font"
	"gioui.org/layout"
)

// browseState is the transient state of the in-app directory picker.
type browseState struct {
	dir     string
	entries []string
	err     string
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
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	u.browse.dir = dir
	u.browse.entries = dirs
	u.browse.err = ""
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

	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.iconButton("browse.up", "arrowLeft", 36, u.pal.Text2, func() { u.browseUp() })),
					gapW(8),
					flexed(u.inputField("browse.path", b.dir)),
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
				return l.Layout(gtx, len(entries), func(gtx layout.Context, i int) layout.Dimensions {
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
				})
			}),
		)
	})

	foot := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.textTrunc(10.5, font.Normal, u.pal.Text3, "当前位置："+b.dir, 1)),
			spacerFlex(),
			rigid(u.button("browse.cancel", "取消", "", btnSecondary, btnNormal, func() { u.cancelBrowse() })),
			gapW(10),
			rigid(u.button("browse.pick", "选择此文件夹", "check", btnPrimary, btnNormal, func() { u.confirmBrowse() })),
		)
	}
	return u.modalShell(760, 620, "folder", "选择文件夹", "浏览本机目录并选择", body, foot)(gtx)
}

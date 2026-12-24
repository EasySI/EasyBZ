package ui

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
)

// ---------- Base64 dialog ----------

// base64Current opens the dialog for whichever image is active in the editor.
func (u *UI) base64Current() {
	rec := u.currentRecord()
	if rec == nil {
		return
	}
	u.startBase64(u.recImagePath(rec), filepath.Base(rec.Path))
}

func mimeForPath(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".bmp":
		return "image/bmp"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	default:
		return "application/octet-stream"
	}
}

func humanBytes(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.2f MB", float64(n)/(1024*1024))
	}
}

// startBase64 reads the image and builds its data URI for the dialog.
// wrapPreview hard-wraps an unbroken blob (no spaces to break on) into lines of
// per characters, capped at maxLines lines with a trailing ellipsis. This keeps
// the longest Data URI from overflowing the dialog horizontally or vertically.
func wrapPreview(s string, per, maxLines int) string {
	var b strings.Builder
	lines := 0
	for len(s) > 0 {
		if lines == maxLines {
			b.WriteString(" …")
			break
		}
		if lines > 0 {
			b.WriteByte('\n')
		}
		n := per
		if len(s) < n {
			n = len(s)
		}
		b.WriteString(s[:n])
		s = s[n:]
		lines++
	}
	return b.String()
}

// maxBase64File bounds the image the Base64 tool will read into memory and hold
// as a data URI. Beyond this the generated string is large enough to risk a
// noticeable allocation for no practical benefit, so it is refused.
const maxBase64File = 32 << 20 // 32 MiB

func (u *UI) startBase64(path, name string) {
	u.b64 = base64State{name: name, path: path}
	if fi, err := os.Stat(path); err != nil {
		u.b64.err = err.Error()
	} else if fi.Size() > maxBase64File {
		u.b64.err = fmt.Sprintf("图片过大（%s），工具上限 %s", humanBytes(fi.Size()), humanBytes(maxBase64File))
	} else if data, err := os.ReadFile(path); err != nil {
		u.b64.err = err.Error()
	} else {
		u.b64.mime = mimeForPath(path)
		u.b64.size = int64(len(data))
		u.b64.uri = "data:" + u.b64.mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	u.modal = ModalBase64
}

func (u *UI) modalBase64(gtx layout.Context) layout.Dimensions {
	// The copy button only sets a flag; the clipboard command must be issued
	// during layout, so fulfil it at the start of the next frame.
	if u.b64.wantCopy {
		if u.b64.uri != "" {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text",
				Data: io.NopCloser(strings.NewReader(u.b64.uri))})
			u.b64.copied = true
		}
		u.b64.wantCopy = false
	}

	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, 8)
		if u.b64.err != "" {
			children = append(children, rigid(u.notice(noticeAmber, "alert", "读取图片失败："+u.b64.err)))
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		}
		if u.b64.copied {
			children = append(children,
				rigid(u.notice(noticeGreen, "check", "已复制到剪贴板，可直接粘贴使用。")),
				gapH(12))
		}
		children = append(children,
			rigid(u.notice(noticeBlue, "info", "已生成 Data URI，可直接用于 <img src> 或 CSS background。")),
			gapH(14),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.badge(u.b64.mime)),
					gapW(10),
					rigid(u.text(11, font.Normal, u.pal.Text3, "原始 "+humanBytes(u.b64.size))),
					gapW(10),
					rigid(u.text(11, font.Normal, u.pal.Text3, fmt.Sprintf("Base64 %d 字符", len(u.b64.uri)))),
				)
			}),
			gapH(12),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return u.box(boxStyle{radius: 8, bg: u.pal.Panel2, border: u.pal.Border,
					padX: 12, padY: 12, fillX: true}, func(gtx layout.Context) layout.Dimensions {
					return u.text(10.5, font.Normal, u.pal.Text2, wrapPreview(u.b64.uri, 76, 14))(gtx)
				})(gtx)
			}),
		)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
	foot := u.footRow("完整内容请点击「复制 Data URI」写入剪贴板",
		u.cancelButton(),
		u.button("b64.copy", "复制 Data URI", "fileText", btnPrimary, btnNormal, func() { u.b64.wantCopy = true }),
	)
	return u.modalShell(760, 560, "fileText", "图片 Base64", u.b64.name, body, foot)(gtx)
}

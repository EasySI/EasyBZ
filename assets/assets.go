// Package assets embeds the runtime resources used by the user interface:
// CJK fonts, the icon atlas and the illustration scenes.
package assets

import "embed"

// FS holds the embedded UI resources.
//
//go:embed fonts/*.otf ui/*.png scenes/*.png icons/*.png
var FS embed.FS

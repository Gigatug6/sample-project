// Package content embeds the tutorial Markdown files into the binary.
package content

import "embed"

// FS holds everything under tutorials/. Layout:
//
//	tutorials/<slug>/tutorial.yml   metadata (title, summary, category, position)
//	tutorials/<slug>/NN-name.md     one file per step, ordered by file name
//
//go:embed tutorials
var FS embed.FS

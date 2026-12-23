// Package frontend embeds the built UI into the binary.
package frontend

import "embed"

// Dist holds the output of `npm run build` under dist/; before the first build only dist/.gitkeep is there.
//
//go:embed all:dist
var Dist embed.FS

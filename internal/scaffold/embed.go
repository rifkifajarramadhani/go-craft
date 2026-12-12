package scaffold

import "embed"

// assets contains the embedded base template and composable overlays.
//
//go:embed all:_assets
var assets embed.FS

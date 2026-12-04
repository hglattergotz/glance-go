// Package web holds the static frontend embedded in the glance binary.
// web/ui is the Vite project. `npm run build` there writes web/dist.
package web

import "embed"

// Dist is the static site. Paths are relative to this directory, so files
// are addressed as dist/index.html and dist/manage/index.html.
//
//go:embed all:dist
var Dist embed.FS

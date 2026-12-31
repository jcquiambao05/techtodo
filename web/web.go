// Package web holds the built web page inside the Go binary.
package web

import (
	"embed"
	"io/fs"
)

// dist is created by "npm run build". The "all:" prefix includes .gitkeep,
// so Go code still compiles before the first build.
//
//go:embed all:dist
var dist embed.FS

// Files returns the built web page, with index.html at the top level.
func Files() fs.FS {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // Not possible: "dist" is a fixed, valid path.
	}
	return files
}

package frontend

import (
	"embed"
	"io/fs"
)

// Assets contains the embedded frontend demo assets.
//
//go:embed static
var Assets embed.FS

// StaticFS returns the static asset sub-filesystem used by the demo server.
func StaticFS() fs.FS {
	staticFS, err := fs.Sub(Assets, "static")
	if err != nil {
		panic(err)
	}
	return staticFS
}

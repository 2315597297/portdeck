package server

import (
	"embed"
	"io/fs"
)

//go:embed all:uidist
var embeddedUIFS embed.FS

func builtinUIFS() fs.FS {
	sub, err := fs.Sub(embeddedUIFS, "uidist")
	if err != nil {
		return embeddedUIFS
	}
	return sub
}

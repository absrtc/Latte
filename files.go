package latte

import (
	"embed"
	"io/fs"
	"os"
	"sort"
)

//go:embed all:assets scripts
var embedded embed.FS

type overlay struct{ disk, built fs.FS }

func Files() fs.FS {
	return overlay{disk: os.DirFS("."), built: embedded}
}

func (o overlay) Open(name string) (fs.File, error) {
	if f, err := o.disk.Open(name); err == nil {
		return f, nil
	}
	return o.built.Open(name)
}

func (o overlay) ReadDir(name string) ([]fs.DirEntry, error) {
	seen := map[string]fs.DirEntry{}
	for _, src := range []fs.FS{o.built, o.disk} {
		entries, _ := fs.ReadDir(src, name)
		for _, e := range entries {
			seen[e.Name()] = e
		}
	}
	if len(seen) == 0 {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	out := make([]fs.DirEntry, 0, len(seen))
	for _, e := range seen {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, nil
}

package main

import (
	"os"
	"path/filepath"
	"strings"
)

const maxScanDepth = 3

type App struct {
	Name string
	Path string
}

func scanApps(roots []string) []App {
	var apps []App
	seen := map[string]bool{}
	for _, root := range roots {
		scanDir(root, 0, &apps, seen)
	}
	return apps
}

func scanDir(dir string, depth int, apps *[]App, seen map[string]bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		switch {
		case info.IsDir() && strings.HasSuffix(name, ".app"):
			addApp(apps, seen, strings.TrimSuffix(name, ".app"), path)
		case info.IsDir():
			if depth+1 < maxScanDepth {
				scanDir(path, depth+1, apps, seen)
			}
		case info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0:
			addApp(apps, seen, name, path)
		}
	}
}

func addApp(apps *[]App, seen map[string]bool, name, path string) {
	if seen[path] {
		return
	}
	seen[path] = true
	*apps = append(*apps, App{Name: name, Path: path})
}

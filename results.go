package main

import (
	"os"
	"path/filepath"
	"strings"
)

const editorScript = `if [ -n "$EDITOR" ]; then eval "$EDITOR \"\$1\""; else open -t "$1"; fi`

type Result struct {
	Title   string
	Icon    string
	Command []string
}

func results(apps []App, query string, limit int) []Result {
	if found, ok := commandResults(query); ok {
		return found
	}
	var found []Result
	for _, app := range search(apps, query, limit) {
		found = append(found, Result{
			Title:   app.Name,
			Icon:    app.Path,
			Command: []string{"open", app.Path},
		})
	}
	return found
}

func commandResults(query string) ([]Result, bool) {
	prefix, arg, ok := strings.Cut(strings.TrimSpace(query), ":")
	if !ok {
		return nil, false
	}
	arg = strings.TrimSpace(arg)
	var result *Result
	switch prefix {
	case "w":
		result = webResult(arg)
	case "f":
		result = finderResult(arg)
	case "e":
		result = editorResult(arg)
	default:
		return nil, false
	}
	if result == nil {
		return nil, true
	}
	return []Result{*result}, true
}

func webResult(arg string) *Result {
	if arg == "" {
		return nil
	}
	url := arg
	if !strings.Contains(url, "://") {
		url = "https://" + url
	}
	return &Result{
		Title:   "Open " + url,
		Command: []string{"open", url},
	}
}

func finderResult(arg string) *Result {
	if arg == "" {
		return nil
	}
	path := resolvePath(arg)
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	command := []string{"open", "-R", path}
	if info.IsDir() {
		command = []string{"open", path}
	}
	return &Result{
		Title:   "Show " + arg + " in Finder",
		Icon:    path,
		Command: command,
	}
}

func editorResult(arg string) *Result {
	if arg == "" {
		return nil
	}
	path := resolvePath(arg)
	return &Result{
		Title:   "Edit " + arg,
		Icon:    path,
		Command: []string{userShell(), "-ilc", editorScript, "qml", path},
	}
}

func resolvePath(arg string) string {
	path := expandHome(arg)
	if filepath.IsAbs(path) {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path)
}

func userShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	return "/bin/zsh"
}

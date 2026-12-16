package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestResultsApps(t *testing.T) {
	got := results(testApps, "saf", 8)
	want := []Result{{Title: "Safari", Icon: "/Applications/Safari.app", Command: []string{"open", "/Applications/Safari.app"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("results = %v, want %v", got, want)
	}
}

func TestResultsUnknownPrefixSearchesApps(t *testing.T) {
	if got := results(testApps, "x:saf", 8); len(got) != 0 {
		t.Errorf("expected no result, got %v", got)
	}
}

func TestWebResult(t *testing.T) {
	cases := map[string][]string{
		"w:google.com":          {"open", "https://google.com"},
		"w: google.com/search":  {"open", "https://google.com/search"},
		"w:http://localhost:80": {"open", "http://localhost:80"},
	}
	for query, want := range cases {
		got := results(testApps, query, 8)
		if len(got) != 1 || !reflect.DeepEqual(got[0].Command, want) {
			t.Errorf("results(%q) = %v, want command %v", query, got, want)
		}
	}
	if got := results(testApps, "w:", 8); len(got) != 0 {
		t.Errorf("expected no result for empty url, got %v", got)
	}
}

func TestFinderResult(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	got := results(testApps, "f:"+dir, 8)
	if len(got) != 1 || !reflect.DeepEqual(got[0].Command, []string{"open", dir}) {
		t.Errorf("directory: got %v", got)
	}
	got = results(testApps, "f:"+file, 8)
	if len(got) != 1 || !reflect.DeepEqual(got[0].Command, []string{"open", "-R", file}) {
		t.Errorf("file: got %v", got)
	}
	if got := results(testApps, "f:"+filepath.Join(dir, "missing"), 8); len(got) != 0 {
		t.Errorf("missing path: got %v", got)
	}
}

func TestFinderResultExpandsHome(t *testing.T) {
	home, _ := os.UserHomeDir()
	for _, query := range []string{"f:~", "f:~/", "f:."} {
		got := results(testApps, query, 8)
		if len(got) != 1 || got[0].Icon != filepath.Clean(home) {
			t.Errorf("results(%q) = %v, want icon %s", query, got, home)
		}
	}
}

func TestEditorResult(t *testing.T) {
	home, _ := os.UserHomeDir()
	got := results(testApps, "e:~/.config/nvim/init.lua", 8)
	if len(got) != 1 {
		t.Fatalf("expected one result, got %v", got)
	}
	command := got[0].Command
	if command[len(command)-1] != filepath.Join(home, ".config", "nvim", "init.lua") {
		t.Errorf("unexpected target in %v", command)
	}
}

func TestEditorScriptQuotesPath(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	out := filepath.Join(t.TempDir(), "out")
	target := "/tmp/a dir/it's $HOME.txt"
	cmd := exec.Command("sh", "-c", editorScript, "qml", target)
	cmd.Env = append(os.Environ(), "EDITOR=printf %s >"+out)
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != target {
		t.Errorf("editor received %q, want %q", data, target)
	}
}

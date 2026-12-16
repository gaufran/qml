package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanApps(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, "Helium.app", "Contents", "MacOS"))
	mustMkdir(t, filepath.Join(root, "Utilities", "Terminal.app"))
	mustMkdir(t, filepath.Join(root, ".Hidden.app"))
	mustWrite(t, filepath.Join(root, "Helium.app", "Contents", "MacOS", "helium"), 0o755)
	mustWrite(t, filepath.Join(root, "tool"), 0o755)
	mustWrite(t, filepath.Join(root, "notes.txt"), 0o644)

	apps := scanApps([]string{root, root, filepath.Join(root, "missing")})
	names := map[string]bool{}
	for _, a := range apps {
		names[a.Name] = true
	}
	for _, want := range []string{"Helium", "Terminal", "tool"} {
		if !names[want] {
			t.Errorf("missing %q in %v", want, apps)
		}
	}
	if len(apps) != 3 {
		t.Errorf("expected 3 apps, got %v", apps)
	}
}

func TestLoadConfigCreatesDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "qml", "config.json")
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config not written: %v", err)
	}
	if len(cfg.Paths) == 0 || cfg.MaxResults <= 0 {
		t.Errorf("unexpected default config %+v", cfg)
	}
	for _, p := range cfg.Paths {
		if p[0] == '~' {
			t.Errorf("path not expanded: %s", p)
		}
	}
}

func TestLoadConfigReadsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"paths":["~/.local/bin","/usr/bin"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	home, _ := os.UserHomeDir()
	if cfg.Paths[0] != filepath.Join(home, ".local", "bin") || cfg.Paths[1] != "/usr/bin" {
		t.Errorf("unexpected paths %v", cfg.Paths)
	}
	if cfg.MaxResults != defaultConfig().MaxResults {
		t.Errorf("unexpected maxResults %d", cfg.MaxResults)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, nil, mode); err != nil {
		t.Fatal(err)
	}
}

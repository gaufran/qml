package main

import "testing"

var testApps = []App{
	{Name: "Visual Studio Code", Path: "/Applications/Visual Studio Code.app"},
	{Name: "Helium", Path: "/Applications/Helium.app"},
	{Name: "Hello", Path: "/usr/local/bin/hello"},
	{Name: "Safari", Path: "/Applications/Safari.app"},
	{Name: "System Settings", Path: "/System/Applications/System Settings.app"},
	{Name: "IntelliJ IDEA", Path: "/Applications/IntelliJ IDEA.app"},
	{Name: "Slack", Path: "/Applications/Slack.app"},
}

func TestSearch(t *testing.T) {
	cases := []struct {
		query string
		first string
	}{
		{"vsc", "Visual Studio Code"},
		{"hel", "Hello"},
		{"heli", "Helium"},
		{"saf", "Safari"},
		{"ss", "System Settings"},
		{"sett", "System Settings"},
		{"ii", "IntelliJ IDEA"},
		{"vscode", "Visual Studio Code"},
		{"slk", "Slack"},
	}
	for _, c := range cases {
		got := search(testApps, c.query, 8)
		if len(got) == 0 || got[0].Name != c.first {
			t.Errorf("search(%q) = %v, want first %q", c.query, got, c.first)
		}
	}
}

func TestSearchNoMatch(t *testing.T) {
	if got := search(testApps, "zzz", 8); len(got) != 0 {
		t.Errorf("expected no result, got %v", got)
	}
	if got := search(testApps, "  ", 8); len(got) != 0 {
		t.Errorf("expected no result for blank query, got %v", got)
	}
}

func TestSearchLimit(t *testing.T) {
	if got := search(testApps, "e", 2); len(got) != 2 {
		t.Errorf("expected 2 results, got %d", len(got))
	}
}

func TestSplitWords(t *testing.T) {
	got := splitWords("IntelliJ IDEA-ce_2024")
	want := []string{"intelli", "j", "idea", "ce", "2024"}
	if len(got) != len(want) {
		t.Fatalf("splitWords = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitWords = %v, want %v", got, want)
		}
	}
}

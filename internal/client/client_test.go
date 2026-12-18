package client

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestURI(t *testing.T) {
	tests := []struct{ root, want string }{
		{"/Users/a/projects/webapp", "gitkraken://repo/Users/a/projects/webapp"},
		{"/tmp/a b#c?d%e", "gitkraken://repo/tmp/a%20b%23c%3Fd%25e"},
		{"/x/-dash", "gitkraken://repo/x/-dash"},
	}
	for _, tt := range tests {
		if got := URI(tt.root); got != tt.want {
			t.Errorf("URI(%q) = %q, want %q", tt.root, got, tt.want)
		}
	}
}

func TestDetectOS(t *testing.T) {
	for _, v := range []string{MacOS, Linux, WSL} {
		if got, err := DetectOS(v); err != nil || got != v {
			t.Errorf("DetectOS(%q) = %q, %v", v, got, err)
		}
	}
	if _, err := DetectOS("windows"); err == nil {
		t.Error("DetectOS(windows) must fail")
	}
	if got, err := DetectOS(""); err != nil || got == "" {
		t.Errorf("DetectOS(\"\") = %q, %v", got, err)
	}
}

func TestActivateScript(t *testing.T) {
	got := activateScript("it's (x)")
	if !strings.Contains(got, "$w.AppActivate('it''s (x)')") {
		t.Errorf("activateScript = %q", got)
	}
}

func TestSourcegitWindowTitle(t *testing.T) {
	home := t.TempDir()
	e := Env{OS: WSL, Home: home, Getenv: func(string) string { return "" }}
	if got := sourcegitWindowTitle(e, "/src/proj"); got != "proj - Default" {
		t.Errorf("without preferences: %q", got)
	}
	dir := filepath.Join(home, ".config", "SourceGit")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	prefs := `{
  "RepositoryNodes": [
    {"Id": "group", "Name": "Group", "SubNodes": [
      {"Id": "/src/proj", "Name": "Renamed", "SubNodes": []}
    ]}
  ],
  "Workspaces": [
    {"Name": "Default", "IsActive": false},
    {"Name": "Work", "IsActive": true}
  ]
}`
	if err := os.WriteFile(filepath.Join(dir, "preference.json"), []byte(prefs), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := sourcegitWindowTitle(e, "/src/proj"); got != "Renamed - Work" {
		t.Errorf("renamed node, second workspace: %q", got)
	}
	if got := sourcegitWindowTitle(e, "/src/other"); got != "other - Work" {
		t.Errorf("unknown repository: %q", got)
	}
}

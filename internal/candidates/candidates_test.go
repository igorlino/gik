package candidates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		path  string
		words []string
		want  bool
	}{
		{"/home/a/projects/webapp", nil, true},
		{"/home/a/projects/webapp", []string{"webapp"}, true},
		{"/home/a/projects/webapp", []string{"WEBAPP"}, true},
		{"/home/a/projects/webapp", []string{"web"}, true},
		{"/home/a/projects/webapp", []string{"proj", "wz"}, false},
		{"/home/a/projects/webapp", []string{"proj", "app"}, true},
		{"/home/a/projects/webapp", []string{"projects"}, false}, // last word must be in the basename
		{"/home/a/projects/webapp", []string{"webapp", "proj"}, false},
		{"/home/a/projects/mywebapp", []string{"webapp"}, true},
		{"/home/webapp/x", []string{"webapp"}, false},
	}
	for _, tt := range tests {
		if got := Match(tt.path, tt.words); got != tt.want {
			t.Errorf("Match(%q, %q) = %v, want %v", tt.path, tt.words, got, tt.want)
		}
	}
}

func TestFirst(t *testing.T) {
	repos := []Repo{{Path: "/a/mywebapp"}, {Path: "/a/webapp"}}
	if r, ok := First(repos, []string{"webapp"}); !ok || r.Path != "/a/mywebapp" {
		t.Errorf("First = %v, %v; want the first match in list order", r, ok)
	}
	if _, ok := First(repos, []string{"nope"}); ok {
		t.Error("First must report no match")
	}
}

// world builds a temp root with repos and GitKraken state from testdata.
func world(t *testing.T) (root, home string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home = filepath.Join(root, "home")
	for _, d := range []string{"gk-tab", "gk-mapped", "shared", "z1", "dirs/b", "dirs/a"} {
		if err := os.MkdirAll(filepath.Join(root, d, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// A plain directory in GIK_ROOTS is not a repo.
	if err := os.MkdirAll(filepath.Join(root, "dirs", "plain"), 0o755); err != nil {
		t.Fatal(err)
	}
	copyFixture(t, "profile.json", filepath.Join(home, ".gitkraken", "profiles", "abc123", "profile"), root)
	copyFixture(t, "repoMapping.json", filepath.Join(home, ".gk", "repoMapping.json"), root)
	return root, home
}

func copyFixture(t *testing.T, name, dst, root string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	b = []byte(strings.ReplaceAll(string(b), "@ROOT@", root))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func fakeZoxide(t *testing.T, lines ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "zoxide")
	script := "#!/bin/sh\ncat <<'EOF'\n" + strings.Join(lines, "\n") + "\nEOF\n"
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func paths(repos []Repo) []string {
	var out []string
	for _, r := range repos {
		out = append(out, r.Path+" "+r.Source)
	}
	return out
}

func TestListOrderDedupeAndFilter(t *testing.T) {
	root, home := world(t)
	z := fakeZoxide(t,
		root+"/shared/", // trailing slash, same as the GitKraken entry
		root+"/z1",
		root+"/dirs", // not a repo
		"relative/path",
	)
	got := paths(List(Config{Home: home, Roots: root + "/dirs", Zoxide: z}))
	want := []string{
		root + "/shared z",
		root + "/z1 z",
		root + "/dirs/a dir",
		root + "/dirs/b dir",
		root + "/gk-tab gk",
	}
	// repoMapping is a map, so its order is not fixed: check it apart.
	if len(got) != len(want)+1 {
		t.Fatalf("List = %q", got)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("List[%d] = %q, want %q (all: %q)", i, got[i], w, got)
		}
	}
	if got[len(want)] != root+"/gk-mapped gk" {
		t.Errorf("last = %q, want the mapped repo", got[len(want)])
	}
}

func TestListTildeRoot(t *testing.T) {
	root, home := world(t)
	if err := os.MkdirAll(filepath.Join(home, "code", "r", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := List(Config{Home: home, Roots: "~/code"})
	if len(got) == 0 || got[0].Path != filepath.Join(home, "code", "r") || got[0].Name != "r" {
		t.Errorf("List = %v (root %s)", got, root)
	}
}

func TestCorruptGitKrakenState(t *testing.T) {
	root, home := world(t)
	prof := filepath.Join(home, ".gitkraken", "profiles", "abc123", "profile")
	if err := os.WriteFile(prof, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".gk", "repoMapping.json"), []byte(`[1,2]`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := paths(List(Config{Home: home, Zoxide: fakeZoxide(t, root+"/z1")}))
	if len(got) != 1 || got[0] != root+"/z1 z" {
		t.Errorf("List = %q, want only the zoxide entry", got)
	}
}

func TestMissingStateAndZoxide(t *testing.T) {
	home := t.TempDir()
	if got := List(Config{Home: home}); len(got) != 0 {
		t.Errorf("List = %v, want empty", got)
	}
	if got := List(Config{Home: home, Zoxide: "/nonexistent/zoxide"}); len(got) != 0 {
		t.Errorf("List = %v, want empty when zoxide fails", got)
	}
}

func TestHasSource(t *testing.T) {
	if (Config{}).HasSource() {
		t.Error("empty config must have no source")
	}
	if !(Config{Roots: "/x"}).HasSource() || !(Config{Zoxide: "/z"}).HasSource() {
		t.Error("zoxide or GIK_ROOTS is a source")
	}
}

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
		mkRepo(t, filepath.Join(root, d))
	}
	// A plain directory in GIK_ROOTS is not a repo.
	if err := os.MkdirAll(filepath.Join(root, "dirs", "plain"), 0o755); err != nil {
		t.Fatal(err)
	}
	copyFixture(t, "profile.json", filepath.Join(home, ".gitkraken", "profiles", "abc123", "profile"), root)
	copyFixture(t, "repoMapping.json", filepath.Join(home, ".gk", "repoMapping.json"), root)
	return root, home
}

// mkRepo makes dir look like a git work tree root: a .git directory with a
// HEAD file, which is what isRepo checks.
func mkRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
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
	mkRepo(t, filepath.Join(home, "code", "r"))
	got := List(Config{Home: home, Roots: "~/code"})
	if len(got) == 0 || got[0].Path != filepath.Join(home, "code", "r") || got[0].Name != "r" {
		t.Errorf("List = %v (root %s)", got, root)
	}
}

// A .git that git would not open is not a repo: a parent of real repos can
// hold a .git directory that only other tools wrote into (gk, fsmonitor).
// A .git file is a linked worktree or a submodule when it names a git dir.
func TestListGitEntryShapes(t *testing.T) {
	root, _ := world(t)
	mk := func(rel string) string {
		d := filepath.Join(root, "shapes", rel)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		return d
	}
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk("stray/.git/gk")
	mk("stray/.git/fsmonitor--daemon")
	mk("empty/.git")
	mk("headdir/.git/HEAD") // HEAD is a directory, not a file
	mkRepo(t, filepath.Join(root, "shapes", "main"))
	wtGit := mk("main/.git/worktrees/wt")
	write(filepath.Join(wtGit, "HEAD"), "ref: refs/heads/wt\n")
	write(filepath.Join(mk("wt-abs"), ".git"), "gitdir: "+wtGit+"\n")
	write(filepath.Join(mk("wt-rel"), ".git"), "gitdir: ../main/.git/worktrees/wt\n")
	write(filepath.Join(mk("wt-gone"), ".git"), "gitdir: "+filepath.Join(root, "nowhere")+"\n")
	write(filepath.Join(mk("junk-file"), ".git"), "not a gitdir line\n")
	if err := os.Symlink(filepath.Join(root, "shapes", "main", ".git"), filepath.Join(mk("dotgit-link"), ".git")); err != nil {
		t.Fatal(err)
	}

	got := paths(List(Config{Home: t.TempDir(), Roots: root + "/shapes"}))
	want := []string{
		root + "/shapes/dotgit-link dir",
		root + "/shapes/main dir",
		root + "/shapes/wt-abs dir",
		root + "/shapes/wt-rel dir",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("List = %q, want %q", got, want)
	}
}

// The same repo reached through a symlink is listed once, in the form of the
// first source: on macOS zoxide stores /private/var/... and GIK_ROOTS may
// name /var/....
func TestListDedupesSymlinks(t *testing.T) {
	root, home := world(t)
	if err := os.Symlink(filepath.Join(root, "dirs"), filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	z := fakeZoxide(t, root+"/dirs/a")
	got := paths(List(Config{Home: home, Roots: root + "/linked", Zoxide: z}))
	want := []string{root + "/dirs/a z", root + "/linked/b dir"}
	if len(got) < 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("List = %q, want it to start with %q", got, want)
	}
	for _, g := range got {
		if g == root+"/linked/a dir" {
			t.Errorf("List = %q: %s/linked/a is the zoxide entry again", got, root)
		}
	}
}

// repoMapping.json is a JSON object: its entries are read in key order, so a
// query matches the same repo on every run.
func TestListGitKrakenMappingOrder(t *testing.T) {
	root, home := world(t)
	var body []string
	var want []string
	for _, k := range []string{"e", "c", "a", "d", "b"} {
		mkRepo(t, filepath.Join(root, "mapped", k))
		body = append(body, `"github.com/example/`+k+`": {"paths": ["`+root+`/mapped/`+k+`"]}`)
	}
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		want = append(want, root+"/mapped/"+k+" gk")
	}
	if err := os.WriteFile(filepath.Join(home, ".gk", "repoMapping.json"), []byte("{"+strings.Join(body, ",")+"}"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		var got []string
		for _, g := range paths(List(Config{Home: home})) {
			if strings.HasPrefix(g, root+"/mapped/") {
				got = append(got, g)
			}
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Fatalf("run %d: List = %q, want %q", i, got, want)
		}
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

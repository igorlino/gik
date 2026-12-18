package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gikBin is the binary under test, built once in TestMain. gitDir holds
// only a link to the real git, so PATH in a test can offer git without the
// zoxide, fzf or clients that may live next to it.
var gikBin, gitDir string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "gik-test-")
	if err != nil {
		panic(err)
	}
	gikBin = filepath.Join(tmp, "gik")
	if out, err := exec.Command("go", "build", "-ldflags", "-X main.version=9.8.7-test", "-o", gikBin, ".").CombinedOutput(); err != nil {
		panic(fmt.Sprintf("build: %v\n%s", err, out))
	}
	if err := os.Symlink(gikBin, filepath.Join(tmp, "giki")); err != nil {
		panic(err)
	}
	gitDir = filepath.Join(tmp, "gitbin")
	git, err := exec.LookPath("git")
	if err != nil {
		panic("git is needed to run the tests")
	}
	if err := os.Mkdir(gitDir, 0o755); err != nil {
		panic(err)
	}
	if err := os.Symlink(git, filepath.Join(gitDir, "git")); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(tmp)
	os.Exit(code)
}

// sandbox is one test's world: a temp HOME, a bin directory for stubs, a
// log directory where stubs record their arguments, and the environment
// that gik runs with. Nothing from the real environment leaks in.
type sandbox struct {
	t                     *testing.T
	root, home, bin, logs string
	env                   map[string]string
}

func newSandbox(t *testing.T) *sandbox {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := &sandbox{t: t, root: root, home: filepath.Join(root, "home"), bin: filepath.Join(root, "bin"), logs: filepath.Join(root, "logs")}
	for _, d := range []string{s.home, s.bin, s.logs} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	s.env = map[string]string{
		"HOME":                s.home,
		"PATH":                s.bin + ":" + gitDir,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIK_OS":              "macos",
		"GIK_LOG":             s.logs,
	}
	return s
}

// stub writes an executable named name into the sandbox bin directory. It
// appends one argument per line to logs/<name> (with a "--" line between
// calls), then runs body.
func (s *sandbox) stub(name, body string) string {
	s.t.Helper()
	p := filepath.Join(s.bin, name)
	script := fmt.Sprintf("#!/bin/sh\nfor a in \"$@\"; do printf '%%s\\n' \"$a\"; done >> %q\necho -- >> %q\n%s\n",
		filepath.Join(s.logs, name), filepath.Join(s.logs, name), body)
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		s.t.Fatal(err)
	}
	return p
}

// calls returns the argument lists a stub was called with.
func (s *sandbox) calls(name string) [][]string {
	b, err := os.ReadFile(filepath.Join(s.logs, name))
	if err != nil {
		return nil
	}
	var out [][]string
	var cur []string
	for _, l := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		if l == "--" {
			out = append(out, cur)
			cur = nil
			continue
		}
		cur = append(cur, l)
	}
	return out
}

// waitCalls waits for a detached stub to record its arguments.
func (s *sandbox) waitCalls(name string) [][]string {
	s.t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if c := s.calls(name); len(c) > 0 {
			return c
		}
		time.Sleep(20 * time.Millisecond)
	}
	s.t.Fatalf("%s was not called", name)
	return nil
}

// gitKraken installs a fake macOS GitKraken.app and an open stub.
func (s *sandbox) gitKraken() {
	s.t.Helper()
	app := filepath.Join(s.root, "Applications", "GitKraken.app")
	if err := os.MkdirAll(app, 0o755); err != nil {
		s.t.Fatal(err)
	}
	s.env["GIK_APP_GITKRAKEN"] = app
	s.stub("open", "")
}

func (s *sandbox) git(dir string, args ...string) {
	s.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "HOME="+s.home, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		s.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// repo creates a repository at root/rel, with one commit unless empty.
func (s *sandbox) repo(rel string, empty bool) string {
	s.t.Helper()
	dir := filepath.Join(s.root, rel)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.t.Fatal(err)
	}
	s.git(dir, "init", "-q")
	if !empty {
		s.git(dir, "commit", "-q", "--allow-empty", "-m", "init")
	}
	return dir
}

func (s *sandbox) mkdir(rel string) string {
	s.t.Helper()
	dir := filepath.Join(s.root, rel)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.t.Fatal(err)
	}
	return dir
}

type result struct {
	stdout, stderr string
	code           int
}

func (s *sandbox) run(dir string, args ...string) result {
	return s.runAs(gikBin, dir, args...)
}

func (s *sandbox) runAs(bin, dir string, args ...string) result {
	s.t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Stdin = nil
	for k, v := range s.env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		s.t.Fatal(err)
	}
	return result{out.String(), errb.String(), code}
}

func expect(t *testing.T, r result, code int, stdout string, stderrHas ...string) {
	t.Helper()
	if r.code != code {
		t.Errorf("exit = %d, want %d\nstdout: %s\nstderr: %s", r.code, code, r.stdout, r.stderr)
	}
	if stdout != "*" && r.stdout != stdout {
		t.Errorf("stdout = %q, want %q", r.stdout, stdout)
	}
	for _, s := range stderrHas {
		if !strings.Contains(r.stderr, s) {
			t.Errorf("stderr = %q, want it to contain %q", r.stderr, s)
		}
	}
}

// --- Task 1: resolve the repo root and launch ---

func TestDryRunResolvesRoot(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo("proj", false)
	sub := s.mkdir("proj/a/b")

	expect(t, s.run(repo, "-n"), 0, repo+"\n")
	expect(t, s.run(sub, "-n"), 0, repo+"\n")
	expect(t, s.run(sub, "-n", "."), 0, repo+"\n")
	expect(t, s.run(s.root, "-n", repo+"/a"), 0, repo+"\n")
	expect(t, s.run(s.root, "--dry-run", "proj"), 0, repo+"\n")
	expect(t, s.run(sub, "-n", "../.."), 0, repo+"\n")
}

func TestDryRunNeedsNoClient(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo("proj", false)
	r := s.run(repo, "-n")
	expect(t, r, 0, repo+"\n")
	if r.stderr != "" {
		t.Errorf("stderr = %q, want empty", r.stderr)
	}
}

func TestFlagsAfterWords(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo("proj", false)
	expect(t, s.run(s.root, "proj", "-n"), 0, repo+"\n")
}

func TestPathThatStartsWithDash(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo("-dash", false)
	expect(t, s.run(s.root, "-n", "./-dash"), 0, repo+"\n")

	s.gitKraken()
	expect(t, s.run(repo), 0, "")
	calls := s.calls("open")
	if len(calls) != 1 || calls[0][0] != "gitkraken://repo"+repo {
		t.Errorf("open calls = %q", calls)
	}
}

func TestFileResolvesThroughItsDirectory(t *testing.T) {
	s := newSandbox(t)
	repo := s.repo("proj", false)
	if err := os.WriteFile(filepath.Join(repo, "README.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	expect(t, s.run(repo, "-n", "README.md"), 0, repo+"\n")
}

func TestLaunchMacOSGitKraken(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	repo := s.repo("my repo#1", false)
	sub := s.mkdir("my repo#1/scripts")
	s.stub("zoxide", "")

	r := s.run(sub)
	expect(t, r, 0, "", "opening "+repo+" in GitKraken (repo root of scripts/)")
	open := s.calls("open")
	if len(open) != 1 || len(open[0]) != 1 {
		t.Fatalf("open calls = %q", open)
	}
	if want := "gitkraken://repo" + strings.ReplaceAll(strings.ReplaceAll(repo, " ", "%20"), "#", "%23"); open[0][0] != want {
		t.Errorf("uri = %q, want %q", open[0][0], want)
	}
	z := s.calls("zoxide")
	if len(z) != 1 || strings.Join(z[0], " ") != "add "+repo {
		t.Errorf("zoxide calls = %q, want [add %s]", z, repo)
	}
}

func TestStatusUsesTilde(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	repo := filepath.Join(s.home, "code", "proj")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	s.git(repo, "init", "-q")
	s.git(repo, "commit", "-q", "--allow-empty", "-m", "init")
	expect(t, s.run(repo), 0, "", "gik: opening ~/code/proj in GitKraken\n")
}

func TestLaunchWithoutZoxide(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	repo := s.repo("proj", false)
	expect(t, s.run(repo), 0, "", "opening")
	if len(s.calls("open")) != 1 {
		t.Error("open was not called")
	}
}

func TestNotARepo(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	dir := s.mkdir("plain")
	expect(t, s.run(dir), 1, "", "gik: "+dir+" is not inside a git repository\n", "try: giki\n")
	expect(t, s.run(dir, "-n"), 1, "", "is not inside a git repository")
	if len(s.calls("open")) != 0 {
		t.Error("open must not run for a non-repo")
	}
}

func TestMissingPath(t *testing.T) {
	s := newSandbox(t)
	expect(t, s.run(s.root, "-n", "./nope"), 1, "", "nope: no such file or directory")
}

func TestBareRepo(t *testing.T) {
	s := newSandbox(t)
	dir := s.mkdir("bare.git")
	s.git(dir, "init", "-q", "--bare")
	expect(t, s.run(dir, "-n"), 1, "", "is a bare repository; git clients need a work tree")
}

func TestEmptyRepoWarns(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	repo := s.repo("empty", true)
	expect(t, s.run(repo), 0, "", "has no commits; GitKraken will offer to create one")
	if len(s.calls("open")) != 1 {
		t.Error("open was not called")
	}
}

func TestLaunchFails(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	s.env["GIK_OPEN"] = s.stub("bad-open", "echo 'denied by sandbox' >&2; exit 1")
	repo := s.repo("proj", false)
	expect(t, s.run(repo), 1, "", "gik: launch failed (sandboxed?)", "denied by sandbox")
}

func TestGitKrakenMissing(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_APP_GITKRAKEN"] = filepath.Join(s.root, "nowhere", "GitKraken.app")
	repo := s.repo("proj", false)
	expect(t, s.run(repo, "-c", "gitkraken"), 4, "", "GitKraken not found — run: brew install --cask gitkraken")
}

func TestGitMissing(t *testing.T) {
	s := newSandbox(t)
	s.env["PATH"] = s.bin
	dir := s.mkdir("x")
	expect(t, s.run(dir, "-n"), 4, "", "git not found — run: xcode-select --install")
}

func TestUsageErrors(t *testing.T) {
	s := newSandbox(t)
	for _, args := range [][]string{{"-x"}, {"--nope"}, {"-c"}, {"-v"}, {"-j"}, {"-C", "foo"}} {
		r := s.run(s.root, args...)
		expect(t, r, 2, "", "usage: gik")
	}
	expect(t, s.run(s.root, "-n", "-c", "emacs"), 2, "", "unknown client 'emacs' (gitkraken, sourcegit, lazygit)")
	s.env["GIK_OS"] = "beos"
	expect(t, s.run(s.root, "-n"), 2, "", "GIK_OS must be")
}

func TestHelpAndVersion(t *testing.T) {
	s := newSandbox(t)
	r := s.run(s.root, "-h")
	expect(t, r, 0, "*")
	if !strings.HasPrefix(r.stdout, "gik - open a git repository") || !strings.Contains(r.stdout, "Examples:") {
		t.Errorf("help = %q", r.stdout)
	}
	if strings.Index(r.stdout, "Examples:") > strings.Index(r.stdout, "Flags:") {
		t.Error("help must show the examples before the flags")
	}
	r = s.run(s.root, "--version")
	expect(t, r, 0, "gik 9.8.7-test\n") // stamped by -ldflags, as the release build does
}

// TestNoThirdPartyModules keeps gik on the standard library: go.mod must
// not require anything.
func TestNoThirdPartyModules(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "require") {
		t.Errorf("go.mod requires a module; gik uses the standard library only:\n%s", b)
	}
}

// --- Task 2: candidate list ---

// zoxideStub makes a fake zoxide whose query --list prints the given paths.
func (s *sandbox) zoxideStub(paths ...string) {
	s.t.Helper()
	// Stubs see only the sandbox PATH, so they use shell built-ins only.
	body := "[ \"$1\" = query ] || exit 0\n"
	for _, p := range paths {
		body += "printf '%s\\n' '" + strings.ReplaceAll(p, "'", `'\''`) + "'\n"
	}
	s.stub("zoxide", body)
}

func TestListSources(t *testing.T) {
	s := newSandbox(t)
	a := s.repo("z/a", false)
	b := s.repo("roots/b", false)
	c := s.repo("roots/c", false)
	s.zoxideStub(a+"/", b)
	s.env["GIK_ROOTS"] = filepath.Join(s.root, "roots")

	expect(t, s.run(s.root, "-l"), 0, a+"\n"+b+"\n"+c+"\n")
	expect(t, s.run(s.root, "-l", "-v"), 0, a+"\tz\n"+b+"\tz\n"+c+"\tdir\n")
	expect(t, s.run(s.root, "-l", "c"), 0, c+"\n")

	r := s.run(s.root, "-l", "-j")
	expect(t, r, 0, "*")
	var got []map[string]string
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
		t.Fatalf("-l -j is not JSON: %v\n%s", err, r.stdout)
	}
	if len(got) != 3 {
		t.Fatalf("-l -j = %v", got)
	}
	for _, e := range got {
		if e["path"] == "" || e["name"] == "" || e["source"] == "" {
			t.Errorf("entry %v lacks path, name or source", e)
		}
	}
	if got[0]["name"] != "a" || got[2]["source"] != "dir" {
		t.Errorf("-l -j = %v", got)
	}
}

func TestListEmptyJSONIsArray(t *testing.T) {
	s := newSandbox(t)
	s.zoxideStub()
	expect(t, s.run(s.root, "-l", "-j"), 0, "[]\n")
}

func TestListWithoutZoxide(t *testing.T) {
	s := newSandbox(t)
	b := s.repo("roots/b", false)
	s.env["GIK_ROOTS"] = filepath.Join(s.root, "roots")
	r := s.run(s.root, "-l")
	expect(t, r, 0, b+"\n")
	if r.stderr != "" {
		t.Errorf("stderr = %q, want empty", r.stderr)
	}
}

func TestListNoSources(t *testing.T) {
	s := newSandbox(t)
	expect(t, s.run(s.root, "-l"), 1, "", "gik: no repo sources — install zoxide or set GIK_ROOTS")
	expect(t, s.run(s.root, "-n", "foo"), 1, "", "no repo sources")
}

func TestListGitKrakenOnly(t *testing.T) {
	s := newSandbox(t)
	a := s.repo("a", false)
	if err := os.MkdirAll(filepath.Join(s.home, ".gk"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := `{"x": {"paths": ["` + a + `"]}}`
	if err := os.WriteFile(filepath.Join(s.home, ".gk", "repoMapping.json"), []byte(m), 0o644); err != nil {
		t.Fatal(err)
	}
	expect(t, s.run(s.root, "-l", "-v"), 0, a+"\tgk\n")
}

func TestListLatency(t *testing.T) {
	if testing.Short() {
		t.Skip("latency test")
	}
	s := newSandbox(t)
	var paths []string
	for i := 0; i < 100; i++ {
		d := s.mkdir(fmt.Sprintf("many/r%03d/.git", i))
		if err := os.WriteFile(filepath.Join(d, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, filepath.Dir(d))
	}
	s.zoxideStub(paths...)
	s.run(s.root, "-l") // warm the cache
	start := time.Now()
	r := s.run(s.root, "-l")
	if d := time.Since(start); d > 150*time.Millisecond {
		t.Errorf("gik -l took %v for 100 repos, want under 150ms", d)
	}
	if n := strings.Count(r.stdout, "\n"); n != 100 {
		t.Errorf("listed %d repos, want 100", n)
	}
}

// --- Task 3: query matching and the fzf picker ---

func TestQuery(t *testing.T) {
	s := newSandbox(t)
	w := s.repo("p/mywebapp", false)
	tz := s.repo("p/webapp", false)
	other := s.repo("work/Other-Repo", false)
	s.zoxideStub(w, tz, other)

	expect(t, s.run(s.root, "-n", "webapp"), 0, w+"\n") // first match in frecency order
	expect(t, s.run(s.root, "-n", "p", "webapp"), 0, w+"\n")
	expect(t, s.run(s.root, "-n", "work", "other"), 0, other+"\n")
	expect(t, s.run(s.root, "-n", "OTHER-repo"), 0, other+"\n")
}

func TestQueryLaunchHasNoSubdirNote(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	tz := s.repo("p/webapp", false)
	s.zoxideStub(tz)
	r := s.run(s.root, "webapp")
	expect(t, r, 0, "", "opening "+tz+" in GitKraken\n")
}

func TestDoubleDashForcesQuery(t *testing.T) {
	s := newSandbox(t)
	tz := s.repo("p/webapp", false)
	s.repo("here/webapp", false)
	s.zoxideStub(tz)
	here := filepath.Join(s.root, "here")

	// Without --, ./webapp exists and wins.
	expect(t, s.run(here, "-n", "webapp"), 0, filepath.Join(here, "webapp")+"\n")
	expect(t, s.run(here, "-n", "--", "webapp"), 0, tz+"\n")
}

func TestQueryNoMatch(t *testing.T) {
	s := newSandbox(t)
	s.zoxideStub(s.repo("p/webapp", false))
	expect(t, s.run(s.root, "-n", "foo"), 1, "", "gik: no repo matches 'foo'\n", "try: giki foo\n")
	expect(t, s.run(s.root, "-n", "foo", "bar"), 1, "", "no repo matches 'foo bar'", "try: giki foo bar")
}

// fzfStub makes a fake fzf that records its arguments and prints the line
// of standard input that holds pick (or exits with code, when non-zero).
func (s *sandbox) fzfStub(pick string, code int) {
	s.t.Helper()
	body := fmt.Sprintf("found=''\nwhile IFS= read -r l; do case \"$l\" in *%s) found=\"$l\";; esac; done\n", pick)
	if code != 0 {
		body += fmt.Sprintf("exit %d", code)
	} else {
		body += "printf '%s\\n' \"$found\""
	}
	s.stub("fzf", body)
}

func TestPicker(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	a := s.repo("p/alpha", false)
	b := s.repo("p/beta", false)
	s.zoxideStub(a, b)
	s.fzfStub("beta", 0)
	s.env["GIK_ASSUME_TTY"] = "1"

	r := s.run(s.root, "-i", "be")
	expect(t, r, 0, "", "opening "+b)
	calls := s.calls("fzf")
	if len(calls) != 1 {
		t.Fatalf("fzf calls = %q", calls)
	}
	args := strings.Join(calls[0], " ")
	if !strings.Contains(args, "--query be") || !strings.Contains(args, "--preview") {
		t.Errorf("fzf args = %q", args)
	}
	if open := s.calls("open"); len(open) != 1 || open[0][0] != "gitkraken://repo"+b {
		t.Errorf("open calls = %q", open)
	}
}

func TestGikiIsGikI(t *testing.T) {
	s := newSandbox(t)
	a := s.repo("p/alpha", false)
	s.zoxideStub(a)
	s.fzfStub("alpha", 0)
	s.env["GIK_ASSUME_TTY"] = "1"
	giki := filepath.Join(filepath.Dir(gikBin), "giki")
	expect(t, s.runAs(giki, s.root, "-n"), 0, a+"\n")
	if len(s.calls("fzf")) != 1 {
		t.Error("giki must run the picker")
	}
}

func TestPickerCancelled(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	s.zoxideStub(s.repo("p/alpha", false))
	s.env["GIK_ASSUME_TTY"] = "1"
	for _, code := range []int{1, 130} {
		s.fzfStub("alpha", code)
		r := s.run(s.root, "-i")
		expect(t, r, 130, "")
		if r.stderr != "" {
			t.Errorf("fzf exit %d: stderr = %q, want silence", code, r.stderr)
		}
	}
	if len(s.calls("open")) != 0 {
		t.Error("a cancelled pick must not launch")
	}
}

func TestPickerNeedsTerminal(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	s.zoxideStub(s.repo("p/alpha", false))
	s.fzfStub("alpha", 0)
	expect(t, s.run(s.root, "-i"), 2, "", "gik: -i needs a terminal; use gik -n <query>")
	if len(s.calls("fzf")) != 0 {
		t.Error("fzf must not run without a terminal")
	}
}

func TestPickerNeedsFzf(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	s.zoxideStub(s.repo("p/alpha", false))
	s.env["GIK_ASSUME_TTY"] = "1"
	expect(t, s.run(s.root, "-i"), 4, "", "gik: fzf not found — run: brew install fzf")
}

func TestPlainGikNeedsNoFzf(t *testing.T) {
	s := newSandbox(t)
	s.gitKraken()
	repo := s.repo("p/alpha", false)
	expect(t, s.run(repo, "."), 0, "", "opening")
}

// --- Task 4: clients ---

// stubAt writes a recording stub at path; its log is logs/<name>.
func (s *sandbox) stubAt(path, name, body string) string {
	s.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		s.t.Fatal(err)
	}
	script := fmt.Sprintf("#!/bin/sh\nfor a in \"$@\"; do printf '%%s\\n' \"$a\"; done >> %q\necho -- >> %q\n%s\n",
		filepath.Join(s.logs, name), filepath.Join(s.logs, name), body)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		s.t.Fatal(err)
	}
	return path
}

func argv(c [][]string) string {
	var parts []string
	for _, a := range c {
		parts = append(parts, strings.Join(a, " "))
	}
	return strings.Join(parts, " | ")
}

func TestClientsOnLinux(t *testing.T) {
	for _, osName := range []string{"linux", "wsl"} {
		t.Run(osName, func(t *testing.T) {
			s := newSandbox(t)
			s.env["GIK_OS"] = osName
			s.env["DISPLAY"] = ":0"
			repo := s.repo("proj", false)

			s.stub("gitkraken", "")
			s.stub("powershell.exe", "")
			expect(t, s.run(repo, "-c", "gitkraken"), 0, "", "opening "+repo+" in GitKraken")
			if got := argv(s.waitCalls("gitkraken")); got != "-p "+repo {
				t.Errorf("gitkraken argv = %q", got)
			}
			if osName == "linux" && len(s.calls("powershell.exe")) != 0 {
				t.Error("powershell.exe must run only on WSL")
			}

			s.stub("sourcegit", "")
			expect(t, s.run(repo, "-c", "sourcegit"), 0, "", "in SourceGit")
			if got := argv(s.waitCalls("sourcegit")); got != repo {
				t.Errorf("sourcegit argv = %q", got)
			}

			s.stub("lazygit", "")
			s.env["GIK_ASSUME_TTY"] = "1"
			expect(t, s.run(repo, "-c", "lazygit"), 0, "", "in lazygit")
			if got := argv(s.calls("lazygit")); got != "-p "+repo {
				t.Errorf("lazygit argv = %q", got)
			}
		})
	}
}

// On WSL, gik asks Windows to bring the GitKraken window to the front:
// GitKraken opens the tab only once its window has focus.
func TestGitKrakenFocusOnWSL(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_OS"] = "wsl"
	s.env["DISPLAY"] = ":0"
	s.env["WSL_DISTRO_NAME"] = "Distro-1"
	s.stub("gitkraken", "")
	s.stub("powershell.exe", "")
	repo := s.repo("proj", false)
	expect(t, s.run(repo), 0, "", "in GitKraken")
	calls := s.waitCalls("powershell.exe")
	if len(calls) != 1 || len(calls[0]) != 4 || calls[0][2] != "-Command" ||
		!strings.Contains(calls[0][3], "AppActivate('GitKraken Desktop (Distro-1)')") {
		t.Errorf("powershell.exe argv = %q", argv(calls))
	}
}

// GIK_NO_FOCUS=1 turns the WSL focus helper off; without WSL_DISTRO_NAME the
// title has no distro suffix (AppActivate also matches a title's start).
func TestFocusOptions(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_OS"] = "wsl"
	s.env["DISPLAY"] = ":0"
	s.stub("gitkraken", "")
	s.stub("powershell.exe", "")
	repo := s.repo("proj", false)

	s.env["GIK_NO_FOCUS"] = "1"
	expect(t, s.run(repo), 0, "", "in GitKraken")
	s.waitCalls("gitkraken")
	time.Sleep(200 * time.Millisecond)
	if c := s.calls("powershell.exe"); len(c) != 0 {
		t.Errorf("GIK_NO_FOCUS=1 still ran powershell.exe: %q", argv(c))
	}

	delete(s.env, "GIK_NO_FOCUS")
	expect(t, s.run(repo), 0, "", "in GitKraken")
	calls := s.waitCalls("powershell.exe")
	if len(calls) != 1 || !strings.Contains(calls[0][3], "AppActivate('GitKraken Desktop')") {
		t.Errorf("powershell.exe argv = %q", argv(calls))
	}
}

// On WSL, gik asks Windows to bring the SourceGit window to the front. Its
// title names the repository and the active workspace.
func TestSourceGitFocusOnWSL(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_OS"] = "wsl"
	s.env["DISPLAY"] = ":0"
	s.env["WSL_DISTRO_NAME"] = "Distro-1"
	s.stub("sourcegit", "")
	s.stub("powershell.exe", "")
	repo := s.repo("proj", false)
	expect(t, s.run(repo, "-c", "sourcegit"), 0, "", "in SourceGit")
	calls := s.waitCalls("powershell.exe")
	if len(calls) != 1 || len(calls[0]) != 4 || !strings.Contains(calls[0][3], "AppActivate('proj - Default (Distro-1)')") {
		t.Errorf("powershell.exe argv = %q", argv(calls))
	}
}

func TestGitKrakenUserInstallOnLinux(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_OS"] = "wsl"
	s.env["WAYLAND_DISPLAY"] = "wayland-0"
	s.stubAt(filepath.Join(s.home, "Applications", "gitkraken", "bin", "gitkraken"), "gk-user", "")
	repo := s.repo("proj", false)
	expect(t, s.run(repo), 0, "", "in GitKraken")
	if got := argv(s.waitCalls("gk-user")); got != "-p "+repo {
		t.Errorf("argv = %q", got)
	}
}

func TestSourceGitOnMacOS(t *testing.T) {
	s := newSandbox(t)
	app := filepath.Join(s.root, "Applications", "SourceGit.app")
	s.stubAt(filepath.Join(app, "Contents", "MacOS", "SourceGit"), "SourceGit", "")
	s.env["GIK_APP_SOURCEGIT"] = app
	repo := s.repo("proj", false)
	expect(t, s.run(repo, "-c", "sourcegit"), 0, "", "in SourceGit")
	if got := argv(s.waitCalls("SourceGit")); got != repo {
		t.Errorf("argv = %q", got)
	}
	if len(s.calls("open")) != 0 {
		t.Error("SourceGit must not go through open")
	}
}

func TestClientSelection(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_OS"] = "linux"
	s.env["DISPLAY"] = ":0"
	s.env["GIK_ASSUME_TTY"] = "1"
	repo := s.repo("proj", false)
	s.stub("sourcegit", "")
	s.stub("lazygit", "")

	// Default order skips the missing GitKraken.
	expect(t, s.run(repo), 0, "", "in SourceGit")
	// GIK_CLIENT beats the default order, -c beats GIK_CLIENT.
	s.env["GIK_CLIENT"] = "lazygit"
	expect(t, s.run(repo), 0, "", "in lazygit")
	expect(t, s.run(repo, "-c", "sourcegit"), 0, "", "in SourceGit")
}

func TestClientErrors(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_OS"] = "linux"
	s.env["DISPLAY"] = ":0"
	repo := s.repo("proj", false)

	expect(t, s.run(repo, "-c", "emacs"), 2, "", "gik: unknown client 'emacs' (gitkraken, sourcegit, lazygit)")
	expect(t, s.run(repo), 4, "", "gik: no git client found — install one of: gitkraken, sourcegit, lazygit", "try: gik -C")

	// A named client that is missing does not fall back to another one.
	s.stub("lazygit", "")
	expect(t, s.run(repo, "-c", "sourcegit"), 4, "", "SourceGit not found — get it from https://github.com/sourcegit-scm/sourcegit/releases")
	s.env["GIK_CLIENT"] = "gitkraken"
	expect(t, s.run(repo), 4, "", "GitKraken not found — get it from https://www.gitkraken.com/download")
	if len(s.calls("lazygit")) != 0 {
		t.Error("gik must not fall back to lazygit")
	}
}

func TestLazygitNeedsTerminal(t *testing.T) {
	s := newSandbox(t)
	s.stub("lazygit", "")
	repo := s.repo("proj", false)
	expect(t, s.run(repo, "-c", "lazygit"), 2, "", "gik: lazygit needs a terminal; use gik -n <query>")
	if len(s.calls("lazygit")) != 0 {
		t.Error("lazygit must not start without a terminal")
	}
	expect(t, s.run(repo, "-n", "-c", "lazygit"), 0, repo+"\n")
}

func TestGUINeedsDisplayOnLinux(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_OS"] = "linux"
	s.stub("gitkraken", "")
	repo := s.repo("proj", false)
	expect(t, s.run(repo), 1, "", "GitKraken needs a display, but DISPLAY and WAYLAND_DISPLAY are unset", "try: gik -c lazygit")
	if len(s.calls("gitkraken")) != 0 {
		t.Error("gitkraken must not start without a display")
	}
}

func TestSelfCheck(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_OS"] = "linux"
	s.stub("lazygit", "")
	s.stub("fzf", "")

	r := s.run(s.root, "-C")
	expect(t, r, 0, "*")
	for _, want := range []string{
		"clients\n",
		"gitkraken  missing    https://www.gitkraken.com/download",
		"lazygit    installed  (default)",
		"tools\n",
		"git        installed\n",
		"fzf        installed  needed for: giki, gik -i",
		"zoxide     missing    needed for: frecency repo list — brew install zoxide",
	} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("gik -C lacks %q:\n%s", want, r.stdout)
		}
	}

	r = s.run(s.root, "-C", "-j")
	expect(t, r, 0, "*")
	var got struct {
		Clients []struct {
			Name      string `json:"name"`
			Installed bool   `json:"installed"`
			Default   bool   `json:"default"`
			Hint      string `json:"hint"`
		} `json:"clients"`
		Tools []struct {
			Name      string `json:"name"`
			Installed bool   `json:"installed"`
			NeededFor string `json:"needed_for"`
			Hint      string `json:"hint"`
		} `json:"tools"`
	}
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
		t.Fatalf("-C -j: %v\n%s", err, r.stdout)
	}
	if len(got.Clients) != 3 || len(got.Tools) != 3 {
		t.Fatalf("-C -j = %+v", got)
	}
	if c := got.Clients[2]; c.Name != "lazygit" || !c.Installed || !c.Default || c.Hint != "" {
		t.Errorf("lazygit = %+v", c)
	}
	if tl := got.Tools[2]; tl.Name != "zoxide" || tl.Installed || tl.Hint != "brew install zoxide" {
		t.Errorf("zoxide = %+v", tl)
	}
}

func TestSelfCheckMacOSHints(t *testing.T) {
	s := newSandbox(t)
	s.env["GIK_APP_GITKRAKEN"] = filepath.Join(s.root, "none")
	s.env["GIK_APP_SOURCEGIT"] = filepath.Join(s.root, "none")
	r := s.run(s.root, "-C")
	expect(t, r, 0, "*")
	for _, want := range []string{"brew install --cask gitkraken", "brew install --cask sourcegit", "brew install lazygit"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("gik -C lacks %q:\n%s", want, r.stdout)
		}
	}
}

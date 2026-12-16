// Command gik opens the git repository of a directory, a path or a query in
// a git client: GitKraken, SourceGit or lazygit. Run as giki (or gik -i), it
// lets the user pick a known repository with fzf first.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/igorlino/gik/internal/candidates"
	"github.com/igorlino/gik/internal/client"
	"github.com/igorlino/gik/internal/picker"
	"github.com/igorlino/gik/internal/resolve"
	"github.com/igorlino/gik/internal/tty"
)

// version is set by the release build (-ldflags "-X main.version=...").
var version = ""

var (
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
)

const usageLine = "usage: gik [-n] [-c client] [path | query...]   (gik -h for help)\n"

const help = `gik - open a git repository in a git client

Examples:
  gik                  open the repo of the current directory
  gik ../other         open the repo that holds a path
  gik webapp            open the best match from the known repos
  giki                 pick a known repo with fzf (same as gik -i)
  giki webapp           pick, starting with the query "webapp"
  gik -c lazygit .     open in lazygit
  gik -n webapp         print the repo root, open nothing
  gik -l -j            list the known repos as JSON
  gik -C               check the clients and helper tools

Usage:
  gik [flags] [path | query...]
  gik [flags] -- query...     read the words as a query, even if a directory has that name

  A path is ".", "..", a word that starts with "/", "./", "../" or "~", or an
  existing file or directory. Any other words are a query: they match the
  known repos like zoxide keywords (in order, case-insensitive, the last word
  within the last path component), and the first match wins.

Flags:
  -n, --dry-run        print the resolved repo root on stdout, open nothing
  -i, --interactive    pick a known repo with fzf
  -c, --client NAME    gitkraken, sourcegit or lazygit
  -l, --list           list the known repos (filtered by a query, if given)
  -v, --verbose        with -l: add the source column (z, dir or gk)
  -j, --json           with -l or -C: print JSON
  -C, --check          show the installed clients and helper tools
  -h, --help           show this help
      --version        print the version

Known repos, in this order: zoxide (frecency), the child repos of each
directory in GIK_ROOTS, and the repos GitKraken Desktop remembers.

Environment:
  GIK_CLIENT   client to use when -c is not given (default: the first
               installed of gitkraken, sourcegit, lazygit)
  GIK_ROOTS    directories whose child repos are known, separated by ':'

Exit codes:
  0 ok, 1 not found or launch failed, 2 usage or no terminal,
  4 a needed program is missing, 130 the picker was cancelled
`

type options struct {
	dryRun, interactive, list, verbose, json, check, help, version bool
	client                                                         string
	words                                                          []string
	forceQuery                                                     bool
}

func main() { os.Exit(run(os.Args)) }

func run(argv []string) int {
	o, err := parse(argv[1:])
	if err != nil {
		fmt.Fprintf(stderr, "gik: %v\n%s", err, usageLine)
		return 2
	}
	if o.help {
		fmt.Fprint(stdout, help)
		return 0
	}
	if o.version {
		fmt.Fprintln(stdout, "gik", versionString())
		return 0
	}
	if filepath.Base(argv[0]) == "giki" {
		o.interactive = true
	}
	return report(dispatch(o))
}

// parse reads flags anywhere among the words, as most CLIs do. Words after
// "--" are always a query.
func parse(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("gik", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	bools := []struct {
		p     *bool
		names []string
	}{
		{&o.dryRun, []string{"n", "dry-run"}},
		{&o.interactive, []string{"i", "interactive"}},
		{&o.list, []string{"l", "list"}},
		{&o.verbose, []string{"v", "verbose"}},
		{&o.json, []string{"j", "json"}},
		{&o.check, []string{"C", "check"}},
		{&o.help, []string{"h", "help"}},
		{&o.version, []string{"version"}},
	}
	for _, b := range bools {
		for _, n := range b.names {
			fs.BoolVar(b.p, n, false, "")
		}
	}
	fs.StringVar(&o.client, "c", "", "")
	fs.StringVar(&o.client, "client", "", "")

	rest := args
	for len(rest) > 0 {
		if err := fs.Parse(rest); err != nil {
			return o, err
		}
		left := fs.Args()
		if used := len(rest) - len(left); used > 0 && rest[used-1] == "--" {
			o.forceQuery = true
			o.words = append(o.words, left...)
			break
		}
		if len(left) == 0 {
			break
		}
		o.words = append(o.words, left[0])
		rest = left[1:]
	}

	switch {
	case o.verbose && !o.list:
		return o, errors.New("-v works only with -l")
	case o.json && !o.list && !o.check:
		return o, errors.New("-j works only with -l or -C")
	case o.check && len(o.words) > 0:
		return o, errors.New("-C takes no arguments")
	}
	return o, nil
}

// exitError carries the exit code and the lines to print on stderr.
type exitError struct {
	code  int
	lines []string
}

func (e *exitError) Error() string { return strings.Join(e.lines, "\n") }

func fail(code int, format string, a ...any) *exitError {
	return &exitError{code: code, lines: []string{"gik: " + fmt.Sprintf(format, a...)}}
}

func (e *exitError) try(s string) *exitError {
	e.lines = append(e.lines, "try: "+s)
	return e
}

func report(err error) int {
	if err == nil {
		return 0
	}
	var e *exitError
	if errors.As(err, &e) {
		for _, l := range e.lines {
			fmt.Fprintln(stderr, l)
		}
		return e.code
	}
	fmt.Fprintln(stderr, "gik:", err)
	return 1
}

func dispatch(o options) error {
	env, err := client.NewEnv()
	if err != nil {
		return fail(2, "%v", err)
	}
	switch {
	case o.check:
		return check(env, o.json)
	case o.list:
		return list(env, o)
	}

	// Pick the client before resolving, so a missing client fails fast and
	// a TUI client without a terminal is refused before any work.
	var c client.Client
	var bin string
	if o.dryRun {
		if o.client != "" {
			if _, ok := client.ByName(o.client); !ok {
				return selectFail(env, &client.SelectError{Unknown: o.client})
			}
		}
	} else {
		if c, bin, err = client.Select(env, o.client); err != nil {
			return selectFail(env, err)
		}
		if c.TUI && !tty.Interactive() {
			return fail(2, "%s needs a terminal; use gik -n <query>", c.Title)
		}
	}

	repo, err := target(env, o)
	if err != nil {
		return err
	}
	if o.dryRun {
		fmt.Fprintln(stdout, repo.Root)
		return nil
	}
	return launch(env, c, bin, repo)
}

// target resolves what the words point to: the cwd, a path, the first
// matching known repo, or the repo picked with fzf.
func target(env client.Env, o options) (resolve.Repo, error) {
	if o.interactive {
		return pick(env, o.words)
	}
	if !o.forceQuery {
		switch {
		case len(o.words) == 0:
			return resolveRepo(env, ".", true)
		case len(o.words) == 1 && isPath(o.words[0]):
			return resolveRepo(env, expandHome(env, o.words[0]), true)
		}
	}
	repos, err := known(env)
	if err != nil {
		return resolve.Repo{}, err
	}
	r, ok := candidates.First(repos, o.words)
	if !ok {
		q := strings.Join(o.words, " ")
		return resolve.Repo{}, fail(1, "no repo matches '%s'", q).try("giki " + q)
	}
	return resolveRepo(env, r.Path, false)
}

func pick(env client.Env, words []string) (resolve.Repo, error) {
	if !tty.Interactive() {
		return resolve.Repo{}, fail(2, "-i needs a terminal; use gik -n <query>")
	}
	fzf, err := exec.LookPath("fzf")
	if err != nil {
		return resolve.Repo{}, fail(4, "fzf not found — run: brew install fzf")
	}
	repos, err := known(env)
	if err != nil {
		return resolve.Repo{}, err
	}
	paths := make([]string, len(repos))
	for i, r := range repos {
		paths[i] = r.Path
	}
	choice, err := picker.Pick(fzf, paths, strings.Join(words, " "))
	if errors.Is(err, picker.ErrCancelled) {
		return resolve.Repo{}, &exitError{code: 130}
	}
	if err != nil {
		return resolve.Repo{}, fail(1, "fzf failed: %v", err)
	}
	return resolveRepo(env, choice, false)
}

// isPath tells a path from a query word.
func isPath(w string) bool {
	switch {
	case w == "." || w == ".." || w == "~":
		return true
	case strings.HasPrefix(w, "/"), strings.HasPrefix(w, "./"), strings.HasPrefix(w, "../"), strings.HasPrefix(w, "~/"):
		return true
	}
	_, err := os.Stat(w)
	return err == nil
}

func resolveRepo(env client.Env, path string, fromPath bool) (resolve.Repo, error) {
	repo, err := resolve.Root(path)
	var re *resolve.Error
	if errors.As(err, &re) {
		p := tilde(env, re.Path)
		switch re.Kind {
		case resolve.NoDir:
			return repo, fail(1, "%s: no such file or directory", p)
		case resolve.Bare:
			return repo, fail(1, "%s is a bare repository; git clients need a work tree", p)
		case resolve.GitMissing:
			return repo, fail(4, "git not found — run: %s", toolHint(env, "git"))
		default:
			return repo, fail(1, "%s is not inside a git repository", p).try("giki")
		}
	}
	if err != nil {
		return repo, err
	}
	if !fromPath {
		repo.Sub = ""
	}
	return repo, nil
}

func launch(env client.Env, c client.Client, bin string, repo resolve.Repo) error {
	status := fmt.Sprintf("gik: opening %s in %s", tilde(env, repo.Root), c.Title)
	if repo.Sub != "" {
		status += fmt.Sprintf(" (repo root of %s/)", repo.Sub)
	}
	warn := func() {
		if !repo.NoCommits {
			return
		}
		if c.Name == "gitkraken" {
			fmt.Fprintf(stderr, "gik: %s has no commits; GitKraken will offer to create one\n", tilde(env, repo.Root))
		} else {
			fmt.Fprintf(stderr, "gik: %s has no commits\n", tilde(env, repo.Root))
		}
	}

	if c.TUI {
		// lazygit replaces this process, so record the visit first.
		fmt.Fprintln(stderr, status)
		warn()
		zoxideAdd(repo.Root)
	}
	if err := c.Launch(env, bin, repo.Root); err != nil {
		if errors.Is(err, client.ErrNoDisplay) {
			return fail(1, "%s needs a display, but DISPLAY and WAYLAND_DISPLAY are unset", c.Title).try("gik -c lazygit")
		}
		return fail(1, "launch failed (sandboxed?): %v", err)
	}
	fmt.Fprintln(stderr, status)
	warn()
	zoxideAdd(repo.Root)
	return nil
}

// zoxideAdd raises the repo in zoxide's frecency list, when zoxide exists.
func zoxideAdd(root string) {
	if z, err := exec.LookPath("zoxide"); err == nil {
		_ = exec.Command(z, "add", root).Run()
	}
}

// known returns the candidate repos. It fails only when there is nothing to
// list from at all.
func known(env client.Env) ([]candidates.Repo, error) {
	cfg := candidates.Config{Home: env.Home, Roots: os.Getenv("GIK_ROOTS")}
	if z, err := exec.LookPath("zoxide"); err == nil {
		cfg.Zoxide = z
	}
	repos := candidates.List(cfg)
	if len(repos) == 0 && !cfg.HasSource() {
		return nil, fail(1, "no repo sources — install zoxide or set GIK_ROOTS")
	}
	return repos, nil
}

func list(env client.Env, o options) error {
	repos, err := known(env)
	if err != nil {
		return err
	}
	out := []candidates.Repo{}
	for _, r := range repos {
		if candidates.Match(r.Path, o.words) {
			out = append(out, r)
		}
	}
	if o.json {
		return writeJSON(out)
	}
	for _, r := range out {
		if o.verbose {
			fmt.Fprintf(stdout, "%s\t%s\n", r.Path, r.Source)
		} else {
			fmt.Fprintln(stdout, r.Path)
		}
	}
	return nil
}

type clientStatus struct {
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	Default   bool   `json:"default"`
	Hint      string `json:"hint,omitempty"`
}

type toolStatus struct {
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	NeededFor string `json:"needed_for"`
	Hint      string `json:"hint,omitempty"`
}

// check is the self-check (-C). It is a report, so it always exits 0.
func check(env client.Env, asJSON bool) error {
	def := client.Default(env)
	var clients []clientStatus
	for _, c := range client.All {
		s := clientStatus{Name: c.Name, Installed: c.Detect(env) != "", Default: c.Name == def}
		if !s.Installed {
			s.Hint = c.Hint(env)
		}
		clients = append(clients, s)
	}
	var tools []toolStatus
	for _, t := range []struct{ name, neededFor string }{
		{"git", "everything"},
		{"fzf", "giki, gik -i"},
		{"zoxide", "frecency repo list"},
	} {
		_, err := exec.LookPath(t.name)
		s := toolStatus{Name: t.name, Installed: err == nil, NeededFor: t.neededFor}
		if !s.Installed {
			s.Hint = toolHint(env, t.name)
		}
		tools = append(tools, s)
	}

	if asJSON {
		return writeJSON(struct {
			Clients []clientStatus `json:"clients"`
			Tools   []toolStatus   `json:"tools"`
		}{clients, tools})
	}
	fmt.Fprintln(stdout, "clients")
	for _, c := range clients {
		note := c.Hint
		if c.Default {
			note = "(default)"
		}
		checkLine(c.Name, c.Installed, note)
	}
	fmt.Fprintln(stdout, "tools")
	for _, t := range tools {
		note := ""
		if t.Name != "git" {
			note = "needed for: " + t.NeededFor
		}
		if t.Hint != "" {
			if note != "" {
				note += " — "
			}
			note += t.Hint
		}
		checkLine(t.Name, t.Installed, note)
	}
	return nil
}

func checkLine(name string, installed bool, note string) {
	fmt.Fprintln(stdout, strings.TrimRight(fmt.Sprintf("  %-10s %-10s %s", name, state(installed), note), " "))
}

func state(installed bool) string {
	if installed {
		return "installed"
	}
	return "missing"
}

func toolHint(env client.Env, name string) string {
	if name == "git" && env.OS == client.MacOS {
		return "xcode-select --install"
	}
	if name == "git" {
		return "sudo apt install git"
	}
	return "brew install " + name
}

func selectFail(env client.Env, err error) error {
	var se *client.SelectError
	if !errors.As(err, &se) {
		return fail(1, "%v", err)
	}
	switch {
	case se.Unknown != "":
		return fail(2, "%s", se.Error())
	case se.Missing != nil:
		hint := se.Missing.Hint(env)
		if strings.HasPrefix(hint, "http") {
			return fail(4, "%s not found — get it from %s", se.Missing.Title, hint)
		}
		return fail(4, "%s not found — run: %s", se.Missing.Title, hint)
	default:
		return fail(4, "no git client found — install one of: %s", strings.Join(client.Names(), ", ")).try("gik -C")
	}
}

func writeJSON(v any) error {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func tilde(env client.Env, p string) string {
	if env.Home == "" || env.Home == "/" {
		return p
	}
	if p == env.Home {
		return "~"
	}
	if strings.HasPrefix(p, env.Home+"/") {
		return "~" + p[len(env.Home):]
	}
	return p
}

func expandHome(env client.Env, p string) string {
	if p == "~" {
		return env.Home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(env.Home, p[2:])
	}
	return p
}

func versionString() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return strings.TrimPrefix(bi.Main.Version, "v")
	}
	return "dev"
}

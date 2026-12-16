package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// --- Task 5: completions ---

var completionDir, _ = filepath.Abs(filepath.Join("..", "..", "completions"))

// The repo candidates come from gik -l. Without that call the completion
// silently falls back to directories, so check for it explicitly.
func TestCompletionsCallGikList(t *testing.T) {
	for _, f := range []string{"_gik", "gik.bash"} {
		b, err := os.ReadFile(filepath.Join(completionDir, f))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "gik -l") {
			t.Errorf("%s does not call gik -l", f)
		}
	}
}

// completionSandbox puts a fake gik on PATH that lists two repos.
func completionSandbox(t *testing.T) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	stub := "#!/bin/sh\n[ \"$1\" = -l ] || exit 0\nprintf '%s\\n' /r/projects/webapp '/r/my work/Mywebapp' /r/other\n"
	if err := os.WriteFile(filepath.Join(dir, "gik"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, []string{"PATH=" + dir + ":/usr/bin:/bin", "HOME=/r"}
}

func runShell(t *testing.T, shell string, env []string, script string) string {
	t.Helper()
	sh, err := exec.LookPath(shell)
	if err != nil {
		t.Fatalf("%s is needed for this test", shell)
	}
	args := []string{"-c", script}
	if shell == "zsh" {
		args = []string{"-f", "-c", script}
	}
	cmd := exec.Command(sh, args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", shell, err, out)
	}
	return string(out)
}

func TestBashCompletion(t *testing.T) {
	_, env := completionSandbox(t)
	src := filepath.Join(completionDir, "gik.bash")
	complete := func(words ...string) string {
		script := "source '" + src + "'\n" +
			"COMP_WORDS=(" + quoteWords(words) + "); COMP_CWORD=" + strconv.Itoa(len(words)-1) + "\n" +
			"_gik; printf '%s\\n' \"${COMPREPLY[@]}\""
		return runShell(t, "bash", env, script)
	}

	if got := runShell(t, "bash", env, "source '"+src+"'; complete -p gik giki"); !strings.Contains(got, "-F _gik gik") || !strings.Contains(got, "-F _gik giki") {
		t.Errorf("complete -p = %q", got)
	}
	if got := complete("gik", "WEB"); got != "/r/projects/webapp\n/r/my work/Mywebapp\n" {
		t.Errorf("repos = %q", got)
	}
	if got := complete("gik", "-c", "s"); got != "sourcegit\n" {
		t.Errorf("clients = %q", got)
	}
	if got := complete("gik", "--js"); got != "--json\n" {
		t.Errorf("flags = %q", got)
	}
}

func TestZshCompletion(t *testing.T) {
	_, env := completionSandbox(t)
	// Run _gik outside a completion widget: compadd and _files are replaced
	// by functions that print what they get.
	complete := func(prefix string, words ...string) string {
		script := "fpath=('" + completionDir + "' $fpath)\n" +
			"compadd() { print -rl -- \"$@\" }\n_files() { print -r -- _files }\n" +
			"autoload -Uz _gik\n" +
			"words=(" + quoteWords(words) + "); CURRENT=" + strconv.Itoa(len(words)) + "; PREFIX='" + prefix + "'\n" +
			"_gik"
		return runShell(t, "zsh", env, script)
	}

	if got := complete("web", "gik", "web"); got != "-U\n--\n/r/projects/webapp\n/r/my work/Mywebapp\n" {
		t.Errorf("repos = %q", got)
	}
	if got := complete("s", "gik", "-c", "s"); !strings.Contains(got, "sourcegit") {
		t.Errorf("clients = %q", got)
	}
	if got := complete("./", "gik", "./"); got != "_files\n" {
		t.Errorf("path = %q", got)
	}
	if got := complete("zzz", "gik", "zzz"); got != "_files\n" {
		t.Errorf("no match = %q", got)
	}

	// compinit registers _gik for both commands through #compdef.
	script := "fpath=('" + completionDir + "' $fpath); autoload -Uz compinit; compinit -u -D; print -r -- $_comps[gik] $_comps[giki]"
	// Only the last line counts: a broken file elsewhere in the host's fpath
	// makes compinit warn, which is not ours to fix.
	got := strings.TrimRight(runShell(t, "zsh", env, script), "\n")
	if got = got[strings.LastIndex(got, "\n")+1:]; got != "_gik _gik" {
		t.Errorf("_comps = %q", got)
	}
}

func quoteWords(words []string) string {
	q := make([]string, len(words))
	for i, w := range words {
		q[i] = "'" + w + "'"
	}
	return strings.Join(q, " ")
}

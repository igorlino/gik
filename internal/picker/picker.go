// Package picker lets the user choose a repository with fzf.
package picker

import (
	"errors"
	"os"
	"os/exec"
	"strings"
)

// ErrCancelled means the user left fzf without choosing.
var ErrCancelled = errors.New("cancelled")

// preview shows the branch, the number of changed files, and the last three
// commits of the highlighted repository. fzf runs it with $SHELL, which Pick
// sets to /bin/sh, so the user's login shell does not matter.
const preview = `git -C {} branch --show-current 2>/dev/null; ` +
	`printf '%s changed\n\n' "$(git -C {} status --porcelain 2>/dev/null | wc -l | tr -d ' ')"; ` +
	`git -C {} log --oneline -3 2>/dev/null`

// Pick runs fzf over paths with query as the start text and returns the
// chosen path. fzf draws on the terminal itself; only the choice comes back.
func Pick(fzf string, paths []string, query string) (string, error) {
	cmd := exec.Command(fzf,
		"--query", query,
		"--prompt", "gik> ",
		"--height", "60%",
		"--reverse",
		"--preview", preview,
		"--preview-window", "right,50%",
	)
	cmd.Env = append(os.Environ(), "SHELL=/bin/sh")
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\n") + "\n")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	choice := strings.TrimRight(string(out), "\n")
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			// fzf: 1 no match, 130 interrupted (Esc, Ctrl-C).
			return "", ErrCancelled
		}
		return "", err
	}
	if choice == "" {
		return "", ErrCancelled
	}
	return choice, nil
}

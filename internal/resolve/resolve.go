// Package resolve finds the work tree root of the git repository that holds a
// directory, and checks that a git client can open it.
package resolve

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Repo is a resolved work tree.
type Repo struct {
	// Root is the absolute path of the work tree, as git reports it.
	Root string
	// Sub is the start directory relative to Root, or "" when it is Root.
	Sub string
	// NoCommits is true when HEAD does not point to a commit yet.
	NoCommits bool
}

// Kind tells why a directory could not be resolved.
type Kind int

const (
	// NoDir means the path does not exist.
	NoDir Kind = iota + 1
	// NotRepo means the path is not inside a git work tree.
	NotRepo
	// Bare means the path is a bare repository, which has no work tree.
	Bare
	// GitMissing means the git program was not found.
	GitMissing
)

// Error is returned by Root.
type Error struct {
	Kind Kind
	Path string
	Err  error
}

func (e *Error) Error() string {
	switch e.Kind {
	case NoDir:
		return e.Path + ": no such file or directory"
	case Bare:
		return e.Path + " is a bare repository"
	case GitMissing:
		return "git not found"
	default:
		return e.Path + " is not inside a git repository"
	}
}

func (e *Error) Unwrap() error { return e.Err }

// Root resolves the work tree that holds path. A file resolves through its
// directory.
func Root(path string) (Repo, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return Repo{}, &Error{Kind: NoDir, Path: path, Err: err}
	}
	fi, err := os.Stat(abs)
	if err != nil {
		return Repo{}, &Error{Kind: NoDir, Path: abs, Err: err}
	}
	if !fi.IsDir() {
		abs = filepath.Dir(abs)
	}

	top, err := git(abs, "rev-parse", "--show-toplevel")
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return Repo{}, &Error{Kind: GitMissing, Path: abs, Err: err}
		}
		if bare, berr := git(abs, "rev-parse", "--is-bare-repository"); berr == nil && bare == "true" {
			return Repo{}, &Error{Kind: Bare, Path: abs}
		}
		return Repo{}, &Error{Kind: NotRepo, Path: abs, Err: err}
	}

	repo := Repo{Root: filepath.Clean(top)}
	if _, err := git(repo.Root, "rev-parse", "--verify", "-q", "HEAD"); err != nil {
		repo.NoCommits = true
	}

	// git reports the root with symlinks resolved (macOS: /tmp is
	// /private/tmp), so resolve the start directory the same way.
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		if rel, err := filepath.Rel(repo.Root, real); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			repo.Sub = rel
		}
	}
	return repo, nil
}

// git runs git -C dir with args and returns stdout without the final newline.
// dir is always absolute, so it can never be read as an option.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\n"), err
}

// Package candidates builds the list of known repositories: zoxide
// (frecency order), the children of GIK_ROOTS, and the repositories that
// GitKraken Desktop remembers.
package candidates

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Sources of a candidate, as -l -v prints them.
const (
	Zoxide    = "z"
	Roots     = "dir"
	GitKraken = "gk"
)

// Repo is one candidate.
type Repo struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	Source string `json:"source"`
}

// Config says where to look.
type Config struct {
	// Home is the home directory (GitKraken state lives below it).
	Home string
	// Roots is GIK_ROOTS: directories separated by ':'.
	Roots string
	// Zoxide is the zoxide program, or "" when it is not installed.
	Zoxide string
}

// HasSource is false when there is nothing to list from: no zoxide and no
// GIK_ROOTS. GitKraken state alone does not count, because it is a best
// effort source that is often empty.
func (c Config) HasSource() bool { return c.Zoxide != "" || strings.TrimSpace(c.Roots) != "" }

// List returns the candidates: zoxide first, then GIK_ROOTS, then GitKraken.
// Paths are cleaned and deduplicated (the first source wins), and only
// directories that hold a .git entry are kept. Errors in any source are
// ignored: that source then adds nothing.
func List(c Config) []Repo {
	var out []Repo
	seen := map[string]bool{}
	add := func(src string, paths []string) {
		for _, p := range paths {
			p = clean(p)
			if p == "" || seen[p] {
				continue
			}
			seen[p] = true
			if isRepo(p) {
				out = append(out, Repo{Path: p, Name: filepath.Base(p), Source: src})
			}
		}
	}
	add(Zoxide, zoxideRepos(c.Zoxide))
	add(Roots, rootRepos(c.Home, c.Roots))
	add(GitKraken, gitKrakenRepos(c.Home))
	return out
}

func clean(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || !filepath.IsAbs(p) {
		return ""
	}
	return filepath.Clean(p)
}

func isRepo(p string) bool {
	fi, err := os.Stat(p)
	if err != nil || !fi.IsDir() {
		return false
	}
	_, err = os.Lstat(filepath.Join(p, ".git"))
	return err == nil
}

func zoxideRepos(bin string) []string {
	if bin == "" {
		return nil
	}
	out, err := exec.Command(bin, "query", "--list").Output()
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimRight(string(out), "\n"), "\n")
}

func rootRepos(home, roots string) []string {
	var out []string
	for _, r := range strings.Split(roots, ":") {
		r = strings.TrimSpace(r)
		if r == "~" {
			r = home
		} else if strings.HasPrefix(r, "~/") {
			r = filepath.Join(home, r[2:])
		}
		if r == "" || !filepath.IsAbs(r) {
			continue
		}
		entries, err := os.ReadDir(r)
		if err != nil {
			continue
		}
		for _, e := range entries {
			out = append(out, filepath.Join(r, e.Name()))
		}
	}
	return out
}

// gitKrakenRepos reads GitKraken Desktop's own state. The format is
// undocumented, so it is decoded loosely: an unexpected shape adds nothing.
//
//	~/.gitkraken/profiles/<id>/profile  .tabInfo.tabs[].repoPath
//	~/.gk/repoMapping.json              .<any>.paths[]
func gitKrakenRepos(home string) []string {
	if home == "" {
		return nil
	}
	var out []string
	profiles, _ := filepath.Glob(filepath.Join(home, ".gitkraken", "profiles", "*", "profile"))
	for _, f := range profiles {
		var v any
		if !readJSON(f, &v) {
			continue
		}
		tabInfo, _ := field(v, "tabInfo").(map[string]any)
		tabs, _ := field(tabInfo, "tabs").([]any)
		for _, t := range tabs {
			if p, ok := field(t, "repoPath").(string); ok {
				out = append(out, p)
			}
		}
	}
	var mapping map[string]any
	if readJSON(filepath.Join(home, ".gk", "repoMapping.json"), &mapping) {
		for _, entry := range mapping {
			paths, _ := field(entry, "paths").([]any)
			for _, p := range paths {
				if s, ok := p.(string); ok {
					out = append(out, s)
				}
			}
		}
	}
	return out
}

func readJSON(path string, v any) bool {
	b, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(b, v) == nil
}

func field(v any, key string) any {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return m[key]
}

// Match reports whether path matches the query words, as zoxide matches its
// keywords: case-insensitive, in order, and the last word must match within
// the last path component.
func Match(path string, words []string) bool {
	if len(words) == 0 {
		return true
	}
	p := strings.ToLower(path)
	pos := 0
	for i, w := range words {
		w = strings.ToLower(w)
		if i == len(words)-1 {
			start := len(p) - len(filepath.Base(p))
			if pos > start {
				start = pos
			}
			return strings.Contains(p[start:], w)
		}
		j := strings.Index(p[pos:], w)
		if j < 0 {
			return false
		}
		pos += j + len(w)
	}
	return true
}

// First returns the first candidate that matches the words.
func First(repos []Repo, words []string) (Repo, bool) {
	for _, r := range repos {
		if Match(r.Path, words) {
			return r, true
		}
	}
	return Repo{}, false
}

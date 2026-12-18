package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"unicode"
)

// The documentation tests keep the Markdown pages honest: links resolve,
// every flag and setting is documented in docs/usage.md, and the README
// stays a front page. AGENTS.md says which page owns which fact.

// repoRoot is the repository, seen from cmd/gik.
const repoRoot = "../.."

// maxReadmeWords keeps the README a front page. When it fails, move the
// detail to a page in docs/; do not raise the limit.
const maxReadmeWords = 750

// testOnlyVars are read by gik but exist for the tests, not for users.
var testOnlyVars = map[string]bool{
	"GIK_OS":         true, // pretend to run on macos, linux or wsl
	"GIK_OPEN":       true, // the macOS opener, instead of open
	"GIK_ASSUME_TTY": true, // treat stdin and stdout as a terminal
}

func readDoc(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// markdownFiles are the pages a reader can follow links between.
func markdownFiles(t *testing.T) []string {
	t.Helper()
	files := []string{"README.md", "CONTRIBUTING.md", "SECURITY.md", "CHANGELOG.md", "AGENTS.md"}
	for _, pattern := range []string{"docs/*.md", "skills/*/SKILL.md"} {
		matches, err := filepath.Glob(filepath.Join(repoRoot, pattern))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range matches {
			rel, _ := filepath.Rel(repoRoot, m)
			files = append(files, filepath.ToSlash(rel))
		}
	}
	return files
}

// outsideFences drops the fenced code blocks of a Markdown page.
func outsideFences(text string) []string {
	var lines []string
	fenced := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if !fenced {
			lines = append(lines, line)
		}
	}
	return lines
}

var (
	mdLink  = regexp.MustCompile(`\]\(([^)\s]+)\)|(?:src|srcset)="([^":]+)"`)
	heading = regexp.MustCompile(`^#{1,6}\s+(.+)$`)
)

// anchors are the GitHub anchors of the headings of a Markdown page.
func anchors(text string) map[string]bool {
	set := map[string]bool{}
	for _, line := range outsideFences(text) {
		m := heading.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		var b strings.Builder
		for _, r := range strings.ToLower(m[1]) {
			switch {
			case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
				b.WriteRune(r)
			case r == ' ':
				b.WriteRune('-')
			}
		}
		set[b.String()] = true
	}
	return set
}

// A relative link must point at a file that exists, and an anchor at a
// heading of that file. A skill is installed without this repository, so it
// links only to its own files or to a full URL.
func TestRelativeLinksResolve(t *testing.T) {
	for _, file := range markdownFiles(t) {
		text := readDoc(t, file)
		for _, line := range outsideFences(text) {
			for _, m := range mdLink.FindAllStringSubmatch(line, -1) {
				link := m[1] + m[2]
				if strings.Contains(link, "://") || strings.HasPrefix(link, "mailto:") {
					continue
				}
				target, anchor, _ := strings.Cut(link, "#")
				targetText := text
				if target != "" {
					path := filepath.Join(repoRoot, filepath.Dir(file), target)
					if strings.HasPrefix(file, "skills/") {
						skillDir := filepath.Join(repoRoot, filepath.Dir(file))
						if rel, err := filepath.Rel(skillDir, path); err != nil || strings.HasPrefix(rel, "..") {
							t.Errorf("%s: the link %s leaves the skill: use a full URL", file, link)
							continue
						}
					}
					b, err := os.ReadFile(path)
					if err != nil {
						if _, statErr := os.Stat(path); statErr != nil {
							t.Errorf("%s: the link %s points at a missing file", file, link)
						}
						continue
					}
					targetText = string(b)
				}
				if anchor != "" && (target == "" || strings.HasSuffix(target, ".md")) && !anchors(targetText)[anchor] {
					t.Errorf("%s: the link %s points at a missing heading", file, link)
				}
			}
		}
	}
}

var (
	helpFlag = regexp.MustCompile(`^\s+(?:(-[A-Za-z]), )?(--[a-z-]+)`)
	envVar   = regexp.MustCompile(`GIK_[A-Z_]*[A-Z]`)
)

// Every flag that gik -h lists has a row in the Flags table of docs/usage.md.
func TestEveryFlagIsDocumented(t *testing.T) {
	out, err := exec.Command(gikBin, "-h").CombinedOutput()
	if err != nil {
		t.Fatalf("gik -h: %v\n%s", err, out)
	}
	usage := readDoc(t, "docs/usage.md")
	inFlags, n := false, 0
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "Flags:") {
			inFlags = true
			continue
		}
		if inFlags && line != "" && !strings.HasPrefix(line, " ") {
			break
		}
		m := helpFlag.FindStringSubmatch(line)
		if !inFlags || m == nil {
			continue
		}
		n++
		for _, flag := range m[1:] {
			if flag != "" && !strings.Contains(usage, "`"+flag+"`") && !strings.Contains(usage, "`"+flag+" ") {
				t.Errorf("docs/usage.md does not document the flag %s", flag)
			}
		}
	}
	if n == 0 {
		t.Fatalf("found no flags in gik -h:\n%s", out)
	}
}

// Every GIK_ variable the code reads is in the Environment table of
// docs/usage.md, unless it exists for the tests, and every variable the
// page names is still read by the code.
func TestEveryVariableIsDocumented(t *testing.T) {
	read := map[string]bool{}
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range regexp.MustCompile(`"(GIK_[A-Z_]+)"`).FindAllStringSubmatch(string(b), -1) {
				read[m[1]] = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(read) == 0 {
		t.Fatal("found no GIK_ variables in the code")
	}
	usage := readDoc(t, "docs/usage.md")
	documented := map[string]bool{}
	for _, v := range envVar.FindAllString(usage, -1) {
		documented[v] = true
	}
	var names []string
	for v := range read {
		names = append(names, v)
	}
	sort.Strings(names)
	for _, v := range names {
		if !testOnlyVars[v] && !documented[v] {
			t.Errorf("docs/usage.md does not document %s", v)
		}
	}
	for v := range documented {
		if !read[v] {
			t.Errorf("docs/usage.md names %s, which the code no longer reads", v)
		}
	}
}

// The README stays a front page. It counts words, not lines, because the
// Markdown style puts one sentence on each line.
// A line that is only an image, in Markdown or in HTML, is not counted: its alt text is read by screen
// readers in place of the image, and the budget must not make it shorter.
func TestReadmeBudget(t *testing.T) {
	n := 0
	for _, line := range strings.Split(readDoc(t, "README.md"), "\n") {
		if imageLine.MatchString(line) || htmlImageLine.MatchString(line) {
			continue
		}
		for _, f := range strings.Fields(line) {
			if strings.IndexFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
				n++
			}
		}
	}
	if n > maxReadmeWords {
		t.Errorf("README.md has %d words (limit %d): move the detail to a page in docs/", n, maxReadmeWords)
	}
}

// exitCodes are the codes in the first column of the table under the
// "## Exit codes" heading of a Markdown page.
func exitCodes(t *testing.T, rel string) []string {
	t.Helper()
	var codes []string
	in := false
	for _, line := range strings.Split(readDoc(t, rel), "\n") {
		if strings.HasPrefix(line, "#") {
			in = strings.TrimSpace(strings.TrimLeft(line, "#")) == "Exit codes"
			continue
		}
		if !in || !strings.HasPrefix(line, "| ") {
			continue
		}
		cell := strings.TrimSpace(strings.Split(line, "|")[1])
		if cell != "" && strings.Trim(cell, "0123456789") == "" {
			codes = append(codes, cell)
		}
	}
	if len(codes) == 0 {
		t.Fatalf("%s has no exit codes table", rel)
	}
	return codes
}

// The README, the gik-cli skill and gik -h list the same exit codes.
func TestExitCodesAgree(t *testing.T) {
	readme := strings.Join(exitCodes(t, "README.md"), " ")
	if skill := strings.Join(exitCodes(t, "skills/gik-cli/SKILL.md"), " "); skill != readme {
		t.Errorf("exit codes: README.md has %s, skills/gik-cli/SKILL.md has %s", readme, skill)
	}
	out, err := exec.Command(gikBin, "-h").CombinedOutput()
	if err != nil {
		t.Fatalf("gik -h: %v\n%s", err, out)
	}
	_, help, ok := strings.Cut(string(out), "Exit codes:")
	if !ok {
		t.Fatal("gik -h has no Exit codes section")
	}
	var codes []string
	for _, m := range regexp.MustCompile(`(?:^|,)\s*(\d+) `).FindAllStringSubmatch(strings.Join(strings.Fields(help), " "), -1) {
		codes = append(codes, m[1])
	}
	if got := strings.Join(codes, " "); got != readme {
		t.Errorf("exit codes: README.md has %s, gik -h has %s", readme, got)
	}
}

var (
	htmlImageLine = regexp.MustCompile(`^<a [^>]*>(<picture>)?(<source [^>]*>)*<img [^>]*>(</picture>)?</a>$`)
	imageLine     = regexp.MustCompile(`^\[?!\[[^\]]*\]\([^)]*\)(\]\([^)]*\))?$`)
	repoLink      = regexp.MustCompile(`https://github\.com/igorlino/gik/blob/main/([^"#]+)(?:#([^"]+))?"`)
	localRef      = regexp.MustCompile(`(?:href|src)="([^":#/][^":#]*)"`)
	siteTab       = regexp.MustCompile(`role="tab"[^>]*>([^<]+)</button>`)
	demoTab       = regexp.MustCompile(`"tab": "([^"]+)"`)
)

// The website links to files of this repository, and loads its own assets.
// llms.txt is copied into the site when it is deployed.
func TestSiteLinksResolve(t *testing.T) {
	page := readDoc(t, "site/index.html")
	for _, m := range repoLink.FindAllStringSubmatch(page, -1) {
		b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(m[1])))
		if err != nil {
			t.Errorf("site/index.html: the link to %s does not resolve", m[1])
			continue
		}
		if m[2] != "" && !anchors(string(b))[m[2]] {
			t.Errorf("site/index.html: the link to %s#%s points at a missing heading", m[1], m[2])
		}
	}
	for _, m := range localRef.FindAllStringSubmatch(page, -1) {
		path := filepath.Join(repoRoot, "site", filepath.FromSlash(m[1]))
		if m[1] == "llms.txt" {
			path = filepath.Join(repoRoot, "llms.txt")
		}
		if _, err := os.Stat(path); err != nil {
			t.Errorf("site/index.html: %s does not exist", m[1])
		}
	}
}

// The website has one tab per demo that has a tab, in the same order and
// with the same label.
func TestSiteTabsMatchTheDemos(t *testing.T) {
	tabs := siteTab.FindAllStringSubmatch(readDoc(t, "site/index.html"), -1)
	demos := demoTab.FindAllStringSubmatch(readDoc(t, "site/demo.js"), -1)
	if len(tabs) == 0 || len(tabs) != len(demos) {
		t.Fatalf("site/index.html has %d tabs and site/demo.js has %d demos with a tab", len(tabs), len(demos))
	}
	for i, tab := range tabs {
		if tab[1] != demos[i][1] {
			t.Errorf("tab %d is %q but its demo is %q", i+1, tab[1], demos[i][1])
		}
	}
}

// The README banner is drawn from the current docs/assets/banner.txt.
func TestBannerIsCurrent(t *testing.T) {
	txt := readDoc(t, "docs/assets/banner.txt")
	if !strings.Contains(readDoc(t, "docs/assets/banner.svg"), fmt.Sprintf("banner.txt sha256:%x", sha256.Sum256([]byte(txt)))) {
		t.Error("docs/assets/banner.svg was not drawn from the current banner.txt: run just banner")
	}
}

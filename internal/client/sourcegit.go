package client

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// sourcegit opens SourceGit (MIT). Its README documents `<exec> <DIR>`, which
// hands the directory to a running instance or starts a new one. On macOS
// the program inside the app bundle is called directly, because
// `open -a SourceGit --args` passes no arguments to an app that already runs.
//
// A running SourceGit opens the tab at once, but under WSLg Windows does not
// let it take the focus. windowTitle, which names the repository and the
// workspace, lets Launch bring the window to the front.
var sourcegit = Client{
	Name:  "sourcegit",
	Title: "SourceGit",
	detect: func(e Env) string {
		if e.OS == MacOS {
			app := findApp(e, "GIK_APP_SOURCEGIT", "/Applications/SourceGit.app", "~/Applications/SourceGit.app")
			if app == "" {
				return ""
			}
			if bin := filepath.Join(app, "Contents", "MacOS", "SourceGit"); isExecutable(bin) {
				return bin
			}
			return ""
		}
		return findBin(e, "GIK_BIN_SOURCEGIT", "sourcegit", "/opt/sourcegit/sourcegit")
	},
	launch: func(e Env, bin, root string) error {
		return startDetached(bin, root)
	},
	windowTitle: sourcegitWindowTitle,
	hint: func(e Env) string {
		if e.OS == MacOS {
			return "brew install --cask sourcegit"
		}
		return "https://github.com/sourcegit-scm/sourcegit/releases"
	},
}

// sourcegitPrefs is the part of SourceGit's preference.json that sets the
// window title.
type sourcegitPrefs struct {
	RepositoryNodes []sourcegitNode
	Workspaces      []struct {
		Name     string
		IsActive bool
	}
}

type sourcegitNode struct {
	ID       string `json:"Id"`
	Name     string
	SubNodes []sourcegitNode
}

// sourcegitWindowTitle is the title SourceGit gives its window once root is
// the active tab: "<node name> - <workspace name>". The node name is the
// folder name unless the user renamed the repository in SourceGit; the
// workspace is the active one, "Default" when there is none.
func sourcegitWindowTitle(e Env, root string) string {
	page, workspace := filepath.Base(root), "Default"
	dir := e.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		dir = filepath.Join(e.Home, ".config")
	}
	b, err := os.ReadFile(filepath.Join(dir, "SourceGit", "preference.json"))
	if err != nil {
		return page + " - " + workspace
	}
	var p sourcegitPrefs
	if json.Unmarshal(b, &p) != nil {
		return page + " - " + workspace
	}
	if n := findSourcegitNode(p.RepositoryNodes, root); n != nil && n.Name != "" {
		page = n.Name
	}
	for i, w := range p.Workspaces {
		if (w.IsActive || i == 0) && w.Name != "" {
			workspace = w.Name
		}
		if w.IsActive {
			break
		}
	}
	return page + " - " + workspace
}

func findSourcegitNode(nodes []sourcegitNode, id string) *sourcegitNode {
	for i := range nodes {
		if nodes[i].ID == id {
			return &nodes[i]
		}
		if n := findSourcegitNode(nodes[i].SubNodes, id); n != nil {
			return n
		}
	}
	return nil
}

package client

import "path/filepath"

// sourcegit opens SourceGit (MIT). Its README documents `<exec> <DIR>`, which
// hands the directory to a running instance or starts a new one. On macOS
// the program inside the app bundle is called directly, because
// `open -a SourceGit --args` passes no arguments to an app that already runs.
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
	hint: func(e Env) string {
		if e.OS == MacOS {
			return "brew install --cask sourcegit"
		}
		return "https://github.com/sourcegit-scm/sourcegit/releases"
	},
}

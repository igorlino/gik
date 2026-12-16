package client

import (
	"net/url"
	"strings"
)

// gitkraken opens GitKraken Desktop. On macOS it uses the gitkraken:// URL
// scheme, as GitKraken's own CLI does; on Linux and WSL2 (WSLg) it runs the
// gitkraken program with -p.
var gitkraken = Client{
	Name:  "gitkraken",
	Title: "GitKraken",
	detect: func(e Env) string {
		if e.OS == MacOS {
			return findApp(e, "GIK_APP_GITKRAKEN", "/Applications/GitKraken.app", "~/Applications/GitKraken.app")
		}
		return findBin(e, "GIK_BIN_GITKRAKEN", "gitkraken", "~/Applications/gitkraken/bin/gitkraken")
	},
	launch: func(e Env, bin, root string) error {
		if e.OS == MacOS {
			return runOpener(e, URI(root))
		}
		return startDetached(bin, "-p", root)
	},
	hint: func(e Env) string {
		if e.OS == MacOS {
			return "brew install --cask gitkraken"
		}
		return "https://www.gitkraken.com/download"
	},
}

// URI is the gitkraken:// address that opens root in GitKraken. Each path
// segment is percent-encoded, so space, #, ? and % survive; / stays as is.
func URI(root string) string {
	seg := strings.Split(root, "/")
	for i, s := range seg {
		seg[i] = url.PathEscape(s)
	}
	return "gitkraken://repo" + strings.Join(seg, "/")
}

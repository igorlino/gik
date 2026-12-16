package client

import (
	"os"
	"syscall"
)

// lazygit opens lazygit (MIT), a terminal UI. gik replaces itself with
// lazygit, so lazygit owns the terminal and its exit code is gik's.
var lazygit = Client{
	Name:  "lazygit",
	Title: "lazygit",
	TUI:   true,
	detect: func(e Env) string {
		return findBin(e, "GIK_BIN_LAZYGIT", "lazygit")
	},
	launch: func(_ Env, bin, root string) error {
		return syscall.Exec(bin, []string{"lazygit", "-p", root}, os.Environ())
	},
	hint: func(Env) string { return "brew install lazygit" },
}

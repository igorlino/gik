// Package tty tells whether gik runs in an interactive terminal.
package tty

import "os"

// Interactive is true when standard input and standard output are both
// terminals. GIK_ASSUME_TTY=1 forces true, for tests.
func Interactive() bool {
	if os.Getenv("GIK_ASSUME_TTY") == "1" {
		return true
	}
	return IsTerminal(os.Stdin.Fd()) && IsTerminal(os.Stdout.Fd())
}

// IsTerminal asks the kernel for the terminal settings of fd. A
// character-device test is not enough: /dev/null is a character device too.
func IsTerminal(fd uintptr) bool { return isTerminal(fd) }

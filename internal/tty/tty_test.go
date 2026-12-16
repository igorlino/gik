package tty

import (
	"os"
	"testing"
)

func TestDevNullIsNotATerminal(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if IsTerminal(f.Fd()) {
		t.Error("/dev/null must not count as a terminal")
	}
}

func TestPipeIsNotATerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if IsTerminal(r.Fd()) {
		t.Error("a pipe must not count as a terminal")
	}
}

func TestAssumeTTY(t *testing.T) {
	t.Setenv("GIK_ASSUME_TTY", "1")
	if !Interactive() {
		t.Error("GIK_ASSUME_TTY=1 must force Interactive")
	}
}

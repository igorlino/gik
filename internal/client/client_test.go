package client

import "testing"

func TestURI(t *testing.T) {
	tests := []struct{ root, want string }{
		{"/Users/a/projects/webapp", "gitkraken://repo/Users/a/projects/webapp"},
		{"/tmp/a b#c?d%e", "gitkraken://repo/tmp/a%20b%23c%3Fd%25e"},
		{"/x/-dash", "gitkraken://repo/x/-dash"},
	}
	for _, tt := range tests {
		if got := URI(tt.root); got != tt.want {
			t.Errorf("URI(%q) = %q, want %q", tt.root, got, tt.want)
		}
	}
}

func TestDetectOS(t *testing.T) {
	for _, v := range []string{MacOS, Linux, WSL} {
		if got, err := DetectOS(v); err != nil || got != v {
			t.Errorf("DetectOS(%q) = %q, %v", v, got, err)
		}
	}
	if _, err := DetectOS("windows"); err == nil {
		t.Error("DetectOS(windows) must fail")
	}
	if got, err := DetectOS(""); err != nil || got == "" {
		t.Errorf("DetectOS(\"\") = %q, %v", got, err)
	}
}

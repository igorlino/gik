// Package client knows the git clients gik can open a repository in: how to
// find each one, how to launch it, and how to install it.
package client

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

// Operating systems, as gik names them.
const (
	MacOS = "macos"
	Linux = "linux"
	WSL   = "wsl"
)

// Env is what a client needs to know about the machine.
type Env struct {
	OS     string
	Home   string
	Getenv func(string) string
}

// NewEnv reads the environment of this process. GIK_OS overrides the
// detected operating system.
func NewEnv() (Env, error) {
	e := Env{Getenv: os.Getenv}
	e.Home, _ = os.UserHomeDir()
	osName, err := DetectOS(os.Getenv("GIK_OS"))
	e.OS = osName
	return e, err
}

// DetectOS returns MacOS, Linux or WSL. A non-empty override wins.
func DetectOS(override string) (string, error) {
	switch override {
	case MacOS, Linux, WSL:
		return override, nil
	case "":
	default:
		return "", fmt.Errorf("GIK_OS must be %s, %s or %s, not %q", MacOS, Linux, WSL, override)
	}
	switch runtime.GOOS {
	case "darwin":
		return MacOS, nil
	case "linux":
		if v, err := os.ReadFile("/proc/version"); err == nil && strings.Contains(strings.ToLower(string(v)), "microsoft") {
			return WSL, nil
		}
		return Linux, nil
	}
	return "", fmt.Errorf("unsupported operating system %q", runtime.GOOS)
}

// Client is one git client.
type Client struct {
	// Name is what -c and GIK_CLIENT take.
	Name string
	// Title is the product name used in messages.
	Title string
	// TUI clients run in the terminal and replace the gik process.
	TUI bool

	detect func(e Env) string
	launch func(e Env, bin, root string) error
	hint   func(e Env) string
	// windowTitle is the title of the client's window once root is open.
	// On WSL, Launch uses it to bring the window to the front, because
	// WSLg does not let a client take the focus itself. Nil for clients
	// without a window.
	windowTitle func(e Env, root string) string
}

// Detect returns the program or app bundle of the client, or "" when it is
// not installed.
func (c Client) Detect(e Env) string { return c.detect(e) }

// Launch opens root in the client found at bin. For a TUI client it returns
// only on failure. On WSL it then brings a GUI client's window to the front.
func (c Client) Launch(e Env, bin, root string) error {
	if !c.TUI && e.OS != MacOS && e.Getenv("DISPLAY") == "" && e.Getenv("WAYLAND_DISPLAY") == "" {
		return ErrNoDisplay
	}
	if err := c.launch(e, bin, root); err != nil {
		return err
	}
	if e.OS == WSL && c.windowTitle != nil {
		focusWSLWindow(e, c.windowTitle(e, root))
	}
	return nil
}

// Hint is the command or page that installs the client on this OS.
func (c Client) Hint(e Env) string { return c.hint(e) }

// ErrNoDisplay means a GUI client cannot start on Linux because neither
// DISPLAY nor WAYLAND_DISPLAY is set.
var ErrNoDisplay = fmt.Errorf("no display: DISPLAY and WAYLAND_DISPLAY are unset")

// All lists the clients in default order: the first installed one is used
// when neither -c nor GIK_CLIENT names one.
var All = []Client{gitkraken, sourcegit, lazygit}

// Names returns the client names in default order.
func Names() []string {
	n := make([]string, len(All))
	for i, c := range All {
		n[i] = c.Name
	}
	return n
}

// ByName finds a client.
func ByName(name string) (Client, bool) {
	for _, c := range All {
		if c.Name == name {
			return c, true
		}
	}
	return Client{}, false
}

// SelectError tells why no client could be selected.
type SelectError struct {
	// Unknown is set when the name is not a client.
	Unknown string
	// Missing is set when the named client is not installed.
	Missing *Client
}

func (e *SelectError) Error() string {
	switch {
	case e.Unknown != "":
		return fmt.Sprintf("unknown client '%s' (%s)", e.Unknown, strings.Join(Names(), ", "))
	case e.Missing != nil:
		return e.Missing.Title + " not found"
	default:
		return "no git client found"
	}
}

// Select picks the client: name (from -c), then GIK_CLIENT, then the first
// installed one. A client that is named but not installed is an error; gik
// never falls back to another client silently.
func Select(e Env, name string) (Client, string, error) {
	if name == "" {
		name = e.Getenv("GIK_CLIENT")
	}
	if name != "" {
		c, ok := ByName(name)
		if !ok {
			return Client{}, "", &SelectError{Unknown: name}
		}
		bin := c.Detect(e)
		if bin == "" {
			return Client{}, "", &SelectError{Missing: &c}
		}
		return c, bin, nil
	}
	for _, c := range All {
		if bin := c.Detect(e); bin != "" {
			return c, bin, nil
		}
	}
	return Client{}, "", &SelectError{}
}

// Default returns the name of the client Select would pick without -c, or ""
// when none is installed or GIK_CLIENT names a client that is missing.
func Default(e Env) string {
	c, _, err := Select(e, "")
	if err != nil {
		return ""
	}
	return c.Name
}

// findBin looks for a program: the override variable first (when set, it is
// the only place looked at), then PATH, then the extra paths. A leading ~/
// in an extra path is the home directory.
func findBin(e Env, override, name string, extra ...string) string {
	if v := e.Getenv(override); v != "" {
		if isExecutable(v) {
			return v
		}
		return ""
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, p := range extra {
		p = expandHome(e, p)
		if isExecutable(p) {
			return p
		}
	}
	return ""
}

// findApp looks for a macOS app bundle: the override variable first (when
// set, it is the only place looked at), then the given paths.
func findApp(e Env, override string, paths ...string) string {
	if v := e.Getenv(override); v != "" {
		paths = []string{v}
	}
	for _, p := range paths {
		p = expandHome(e, p)
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			return p
		}
	}
	return ""
}

func expandHome(e Env, p string) string {
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(e.Home, p[2:])
	}
	return p
}

func isExecutable(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0
}

// startDetached starts a GUI program in its own session with no terminal
// input or output, and does not wait for it.
func startDetached(bin string, args ...string) error {
	cmd := exec.Command(bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// focusWSLWindow asks Windows, through powershell.exe, to bring the WSLg
// window with the given title to the front. It does not wait: a helper
// process retries for up to 20 seconds, so a client that is still starting
// gets the focus once its window appears. The helper gives up as soon as
// another window takes the front, so it never pulls the user away from
// what they moved on to. GIK_NO_FOCUS=1 turns it off. Without powershell.exe
// it does nothing.
func focusWSLWindow(e Env, title string) {
	if v := e.Getenv("GIK_NO_FOCUS"); v != "" && v != "0" {
		return
	}
	ps, err := exec.LookPath("powershell.exe")
	if err != nil {
		// Without appendWindowsPath, Windows programs are not on PATH, but
		// interop still runs them (WSL_INTEROP is set when it is on).
		ps = windowsPowerShell
		if e.Getenv("WSL_INTEROP") == "" || !isExecutable(ps) {
			return
		}
	}
	if d := e.Getenv("WSL_DISTRO_NAME"); d != "" {
		title += " (" + d + ")"
	}
	_ = startDetached(ps, "-NoProfile", "-NonInteractive", "-Command", activateScript(title))
}

// windowsPowerShell is where Windows keeps powershell.exe, seen from WSL.
var windowsPowerShell = "/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe"

// activateScript is the PowerShell script that activates the window whose
// title is, starts with or ends with title, retrying every 250 ms for up to
// 20 seconds. It stops early when the foreground window changes from the one
// in front when it started: the user moved on, or the window came up and
// took the focus by itself.
func activateScript(title string) string {
	quoted := "'" + strings.ReplaceAll(title, "'", "''") + "'"
	return "Add-Type -Namespace Gik -Name W -MemberDefinition " +
		"'[DllImport(\"user32.dll\")] public static extern System.IntPtr GetForegroundWindow();'; " +
		"$start = [Gik.W]::GetForegroundWindow(); " +
		"$w = New-Object -ComObject WScript.Shell; " +
		"for ($i = 0; $i -lt 80; $i++) { " +
		"if ([Gik.W]::GetForegroundWindow() -ne $start) { exit 2 }; " +
		"if ($w.AppActivate(" + quoted + ")) { exit 0 }; " +
		"Start-Sleep -Milliseconds 250 }; " +
		"exit 1"
}

// runOpener runs the macOS opener (GIK_OPEN, default open) and waits for it.
func runOpener(e Env, args ...string) error {
	opener := e.Getenv("GIK_OPEN")
	if opener == "" {
		opener = "open"
	}
	out, err := exec.Command(opener, args...).CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
	}
	return err
}

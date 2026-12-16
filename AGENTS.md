# AGENTS.md

`gik` is a Go CLI (standard library only) that opens a git repository in GitKraken, SourceGit or lazygit.

- Layout: `cmd/gik` (flags, dispatch, exit codes), `internal/resolve` (repo root), `internal/candidates` (known repos, query matching), `internal/client` (one file per client), `internal/picker` (fzf), `internal/tty` (terminal check).
- Never add a module to `go.mod`; `TestNoThirdPartyModules` fails if one appears.
- Start programs with `os/exec` and an argument list, never through a shell.
- Tests run the built binary in a sandbox (`cmd/gik/main_test.go`): temp `HOME`, a `PATH` with only stubs and git, and stubs that record their arguments.
  Never start a real client in a test.
- Results go to stdout, messages to stderr.
  Keep the exit codes in the README table.
- Run `just check` before every commit.
  Use Conventional Commits.
- Public repository: no private repository names, hosts or paths in code, fixtures, issues or commits.

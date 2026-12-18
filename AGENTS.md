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

## Documentation

Every fact has one page that owns it; other pages link to it.
The README is a front page: what `gik` is, why, how to start, where to read more.

| When you change... | Update |
| --- | --- |
| A flag | `gik -h` in `cmd/gik`, then the Flags table of `docs/usage.md`, and `skills/gik-cli/SKILL.md` when agents use it |
| A `GIK_*` variable users set | the Environment table of `docs/usage.md` |
| Known repos, query matching, client choice, WSL focus | `docs/usage.md` |
| An install method, verification or uninstall step | `docs/installation.md` |
| An exit code or the JSON shape | the README tables and `skills/gik-cli/SKILL.md` |
| The pitch, the example output or the list of pages | the README |
| Anything a user will notice | `CHANGELOG.md`, under Unreleased |

- Paste real output of the binary, run in a sandbox with neutral paths such as `~/projects/webapp`.
- Add a row or a bullet; do not extend a sentence to fit a feature in.
- `cmd/gik/docs_test.go` fails on a broken relative link, an undocumented flag or variable, or a README over its word budget.
  A failing budget means the text belongs in `docs/`: move it, do not raise the limit.

# gik

Open a git repository in a git client from the shell, as `code .` does for VS Code.
`giki` lets you pick one of your repositories with fzf first, as `zi` does for `z`.

```bash
gik                  # open the repo of the current directory (from any subdirectory)
gik ../other         # open the repo that holds a path
gik webapp            # open the best match from your known repos
giki                 # pick a known repo with fzf, with a preview
gik -c lazygit .     # open in lazygit instead of the default client
gik -n webapp         # print the repo root, open nothing
gik -l -j            # list the known repos as JSON
gik -C               # check the installed clients and helper tools
```

gik works with three clients:

| Client | License | Kind | macOS | Linux and WSL2 |
| --- | --- | --- | --- | --- |
| [GitKraken Desktop](https://www.gitkraken.com/) | proprietary | GUI | `gitkraken://` URL | `gitkraken -p <root>` |
| [SourceGit](https://github.com/sourcegit-scm/sourcegit) | MIT | GUI | `SourceGit <root>` | `sourcegit <root>` |
| [lazygit](https://github.com/jesseduffield/lazygit) | MIT | terminal | `lazygit -p <root>` | `lazygit -p <root>` |

## Install

```bash
brew install igorlino/tap/gik      # gik, giki, completions, fzf, zoxide
brew install lazygit               # or a GUI client: GitKraken or SourceGit
gik -C                             # shows what is installed and what is missing
```

Homebrew works on macOS and on Linux, including Ubuntu and WSL2.
The formula installs prebuilt binaries for arm64 and amd64.
Each release archive carries a build provenance attestation: `gh attestation verify <archive> --repo igorlino/gik`.

With Go: `go install github.com/igorlino/gik/cmd/gik@latest`, then link `giki` to `gik` and copy the files in [completions](completions) yourself.
gik runs with `git` alone: `giki` needs `fzf`, and `zoxide` gives the best repo list.

### Uninstall

```bash
brew uninstall gik                 # gik, giki and the completions
brew autoremove                    # fzf and zoxide, if nothing else needs them
brew untap igorlino/tap            # if no other formula from the tap is installed
npx skills remove gik-cli -g -y    # the agent skill, if you installed it
```

gik writes no files of its own: no config, cache or state.
It only reads zoxide's list, GitKraken's repo map and SourceGit's preferences.
If zsh still offers `gik` completions, remove `~/.zcompdump*` and open a new shell.
With Go, remove `$(go env GOPATH)/bin/gik`, the `giki` link and the completion files you copied.

## Why

GitKraken's own `gk graph --gitkraken` passes the current directory as it is.
From a subdirectory, GitKraken reports that it found no repository.
In a directory that is not a repository, GitKraken offers to initialize one and make a first commit.
The command exits 0 in both cases.

gik resolves the repository root with `git rev-parse --show-toplevel` and checks it before it starts a client.
It refuses a directory that is not in a repository, refuses a bare repository, and warns about a repository without commits.

## Known repos

`gik <query>`, `giki` and `gik -l` use the known repos, in this order:

1. zoxide, in frecency order (`zoxide query --list`).
1. The child repositories of each directory in `GIK_ROOTS`, separated by `:` (for example `GIK_ROOTS=~/projects:~/work`).
1. The repositories GitKraken Desktop remembers (its open tabs and its repository mapping).

Only directories that hold a `.git` entry count, and each path appears once.
After gik opens a repository, it runs `zoxide add` on it.

A query matches like zoxide keywords: case-insensitive, in order, and the last word must match within the last path component.
A word is a path, not a query, when it is `.`, `..`, starts with `/`, `./`, `../` or `~`, or exists.
`gik -- docs` reads `docs` as a query even when `./docs` exists.

## Choosing the client

1. `-c <client>`.
1. `GIK_CLIENT`.
1. The first installed of `gitkraken`, `sourcegit`, `lazygit`.

A client named by `-c` or `GIK_CLIENT` that is not installed is an error: gik does not fall back to another client.
On Linux, a GUI client needs `DISPLAY` or `WAYLAND_DISPLAY` (WSLg sets both).
On WSL2, gik asks Windows through `powershell.exe` to bring the GitKraken or SourceGit window to the front, because WSLg does not let them take the focus (GitKraken even waits for it before it opens the tab).
A helper keeps trying for up to 20 seconds while the client starts, and stops as soon as another window comes to the front, so it never pulls you away from what you switched to.
`GIK_NO_FOCUS=1` turns it off.
lazygit needs a terminal; gik replaces itself with it.

## For scripts and agents

- `gik -n` prints the resolved root on stdout and opens nothing.
- `gik -l -j` prints `[{"path","name","source"}]`, and `gik -C -j` prints `{"clients":[...],"tools":[...]}`.
- Results go to stdout; messages and `try:` hints go to stderr.
- gik never prompts.
  `giki`, `gik -i` and the lazygit client exit 2 without a terminal.

The [gik-cli skill](skills/gik-cli/SKILL.md) teaches coding agents these rules.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | done (`gik -C` always exits 0) |
| 1 | not a repository, bare repository, no match, no repo sources, no display, or the launch failed |
| 2 | bad flag, unknown client, or no terminal for `-i` or lazygit |
| 4 | a needed program is missing; the message names the install command |
| 130 | the fzf picker was cancelled |

## Environment

| Variable | Effect |
| --- | --- |
| `GIK_CLIENT` | client to use when `-c` is not given |
| `GIK_ROOTS` | directories whose child repositories are known, separated by `:` |
| `GIK_APP_GITKRAKEN`, `GIK_APP_SOURCEGIT` | macOS app bundle to use instead of the one in `/Applications` |
| `GIK_BIN_GITKRAKEN`, `GIK_BIN_SOURCEGIT`, `GIK_BIN_LAZYGIT` | program to use instead of the one on `PATH` |
| `GIK_NO_FOCUS` | `1`: on WSL2, do not bring the client's window to the front |

## Development

```bash
just check    # gofmt, go vet (Linux and macOS), go test -race, ShellCheck, rumdl
just build    # bin/gik and the bin/giki link
```

gik uses the Go standard library only: `go.mod` has no `require`, and a test fails if one appears.
The tests build the binary and run it against temporary repositories, with stub clients that record their arguments.
No test starts a real client.

## License

[MIT](LICENSE)

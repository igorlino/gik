# Usage

How `gik` reads its arguments, where its known repos come from, how it chooses a client, and every flag and setting.
`gik -h` prints the same flags.

## Paths and queries

```text
gik [flags] [path | query...]
gik [flags] -- query...
```

A word is a path when it is `.`, `..`, starts with `/`, `./`, `../` or `~`, or exists.
`gik` opens the repository that holds the path, from any subdirectory of it.

Any other words are a query.
A query matches the known repos like zoxide keywords:

- case-insensitive;
- the words match in order;
- the last word must match within the last path component.

The first match wins.
`gik -- docs` reads `docs` as a query even when `./docs` exists.

## Known repos

`gik <query>`, `giki` and `gik -l` use the known repos, in this order:

1. zoxide, in frecency order (`zoxide query --list`).
1. The child repositories of each directory in `GIK_ROOTS`, separated by `:` (for example `GIK_ROOTS=~/projects:~/work`).
1. The repositories GitKraken Desktop remembers: its open tabs and its repository mapping.

Only directories that hold a `.git` entry count, and each repository appears once.
After `gik` opens a repository, it runs `zoxide add` on it.

`gik -l -v` adds the source of each repo: `z`, `dir` or `gk`.

## Choosing the client

1. `-c <client>`.
1. `GIK_CLIENT`.
1. The first installed of `gitkraken`, `sourcegit`, `lazygit`.

A client named by `-c` or `GIK_CLIENT` that is not installed is an error: `gik` does not fall back to another client.

| Client | Needs |
| --- | --- |
| GitKraken, SourceGit on Linux | `DISPLAY` or `WAYLAND_DISPLAY` (WSLg sets both) |
| lazygit | a terminal: `gik` replaces itself with lazygit |

## WSL2 window focus

WSLg does not let GitKraken or SourceGit take the focus.
GitKraken even waits for the focus before it opens the tab.

On WSL2, `gik` asks Windows through `powershell.exe` to bring the client's window to the front.
A helper keeps trying for up to 20 seconds while the client starts.
It stops as soon as another window comes to the front, so it never pulls you away from what you switched to.

`GIK_NO_FOCUS=1` turns it off.
GitKraken then opens the tab when you click its window.

## Flags

| Flag | Effect |
| --- | --- |
| `-n`, `--dry-run` | print the resolved repo root on stdout, open nothing |
| `-i`, `--interactive` | pick a known repo with fzf (`giki` is the same) |
| `-c`, `--client NAME` | open in `gitkraken`, `sourcegit` or `lazygit` |
| `-l`, `--list` | list the known repos, filtered by a query, if given |
| `-v`, `--verbose` | with `-l`: add the source column |
| `-j`, `--json` | with `-l` or `-C`: print JSON |
| `-C`, `--check` | show the installed clients and helper tools |
| `-h`, `--help` | show the help |
| `--version` | print the version |

## Environment

| Variable | Effect |
| --- | --- |
| `GIK_CLIENT` | client to use when `-c` is not given |
| `GIK_ROOTS` | directories whose child repositories are known, separated by `:` |
| `GIK_APP_GITKRAKEN`, `GIK_APP_SOURCEGIT` | macOS app bundle to use instead of the one in `/Applications` |
| `GIK_BIN_GITKRAKEN`, `GIK_BIN_SOURCEGIT`, `GIK_BIN_LAZYGIT` | program to use instead of the one on `PATH` |
| `GIK_NO_FOCUS` | `1`: on WSL2, do not bring the client's window to the front |

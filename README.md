# gik

<!-- rumdl-disable-next-line MD033 -->
<a href="https://igorlino.github.io/gik/"><picture><source media="(max-width: 700px)" srcset="docs/assets/banner-narrow.svg"><img src="docs/assets/banner.svg" alt="gik banner. In a terminal, gik run in ~/projects/webapp/src/api opens ~/projects/webapp in SourceGit. Run in ~/notes, it reports that the directory is not inside a git repository and suggests giki. Links to the gik website."></picture></a>

**Open a git repository in your git client from the shell: GitKraken, SourceGit or lazygit.**
It works as `code .` does for VS Code: `gik` finds the repository root from any subdirectory, from a path, or from a part of the repository's name.
`giki` lets you pick one of your repositories with fzf first, as `zi` does for `z`.

```text
~/projects/webapp/src/api $ gik
gik: opening ~/projects/webapp in SourceGit (repo root of src/api/)

~/notes $ gik
gik: ~/notes is not inside a git repository
try: giki
```

## Why

GitKraken's own `gk graph --gitkraken` passes the current directory as it is.
From a subdirectory, GitKraken reports that it found no repository.
In a directory that is not a repository, GitKraken offers to initialize one and make a first commit.
The command exits 0 in both cases.

`gik` resolves the repository root with `git rev-parse --show-toplevel` and checks it before it starts a client.
It refuses a directory that is not in a repository, refuses a bare repository, and warns about a repository without commits.

## Install

```bash
brew install igorlino/tap/gik      # gik, giki, completions, fzf, zoxide
brew install lazygit               # or a GUI client: GitKraken or SourceGit
gik -C                             # shows what is installed and what is missing
```

Homebrew works on macOS and on Linux, including Ubuntu and WSL2.
Install with Go, verify a release, or uninstall: [Installation](docs/installation.md).

## Use

```bash
gik                  # open the repo of the current directory (from any subdirectory)
gik ../other         # open the repo that holds a path
gik webapp           # open the best match from your known repos
giki                 # pick a known repo with fzf, with a preview
gik -c lazygit .     # open in lazygit instead of the default client
gik -n webapp        # print the repo root, open nothing
gik -l -j            # list the known repos as JSON
gik -C               # check the installed clients and helper tools
```

Your known repos come from zoxide, from the directories in `GIK_ROOTS`, and from GitKraken Desktop.
How a query matches, how the client is chosen, and every setting: [Usage](docs/usage.md).

## Clients

| Client | License | Kind | macOS | Linux and WSL2 |
| --- | --- | --- | --- | --- |
| [GitKraken Desktop](https://www.gitkraken.com/) | proprietary | GUI | `gitkraken://` URL | `gitkraken -p <root>` |
| [SourceGit](https://github.com/sourcegit-scm/sourcegit) | MIT | GUI | `SourceGit <root>` | `sourcegit <root>` |
| [lazygit](https://github.com/jesseduffield/lazygit) | MIT | terminal | `lazygit -p <root>` | `lazygit -p <root>` |

On WSL2, `gik` brings the GitKraken or SourceGit window to the front.

## For scripts and agents

- `gik -n` prints the resolved root on stdout and opens nothing.
- `gik -l -j` prints `[{"path","name","source"}]`, and `gik -C -j` prints `{"clients":[...],"tools":[...]}`.
- Results go to stdout; messages and `try:` hints go to stderr.
- `gik` never prompts.
  `giki`, `gik -i` and the lazygit client exit 2 without a terminal.

The [gik-cli skill](skills/gik-cli/SKILL.md) teaches coding agents these rules: `npx skills add igorlino/gik -g`.
Machine-readable index: [`llms.txt`](llms.txt).

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | done (`gik -C` always exits 0) |
| 1 | not a repository, bare repository, no match, no repo sources, no display, or the launch failed |
| 2 | bad flag, unknown client, or no terminal for `-i` or lazygit |
| 4 | a needed program is missing; the message names the install command |
| 130 | the fzf picker was cancelled |

## What you can rely on

- **No dependencies at run time but `git`.**
  `giki` needs `fzf`, and `zoxide` gives the best repo list.
- **No files of its own.**
  `gik` writes no config, cache or state.
  It only reads zoxide's list, GitKraken's repo map and SourceGit's preferences.
- **No shell.**
  `gik` starts every program with an argument list, never through a shell, and passes only absolute paths to it.
- **Verified releases.**
  Checksums and build provenance attestations: [Installation](docs/installation.md#verify-a-release).

## Documentation

| Read this | When you want to |
| --- | --- |
| [Usage](docs/usage.md) | know how a query matches, where known repos come from, how the client is chosen, and every flag and setting |
| [Installation](docs/installation.md) | install with Homebrew or Go, verify a release, or uninstall |
| [gik-cli skill](skills/gik-cli/SKILL.md) | let a coding agent use `gik` |
| [CHANGELOG.md](CHANGELOG.md) | see what changed in each release |
| [Website](https://igorlino.github.io/gik/) | see `gik` run, and share a link to it |

## Status

`gik` is an independent open source project, maintained by one person in their own time.
Bugs, ideas and pull requests: [CONTRIBUTING.md](CONTRIBUTING.md).
Security reports: [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)

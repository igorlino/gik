---
name: gik-cli
description: Use when an agent needs to find the root of a git repository, list the repositories the user works in, or open a repository in a git client (GitKraken, SourceGit or lazygit) with the `gik` CLI. Covers resolving a path or a name to a repo root (`gik -n`), listing known repos as JSON (`gik -l -j`), checking which clients and tools are installed (`gik -C -j`), and the exit codes. Do not use for git operations themselves (commit, branch, log), or to run `giki`, which needs a person at a terminal.
---

# gik CLI for agents

`gik` resolves a directory, a path or a name to the root of its git repository, and opens that root in a git client.
`giki` (`gik -i`) lets a person pick a repository with fzf.

## Rules

- Resolve with `-n`.
  It prints the repo root on stdout and opens nothing.
- Open a client only when the user asks for it.
  Opening a GUI client changes the user's screen.
- Never run `giki`, `gik -i` or `gik -c lazygit` from an agent.
  They need a terminal and exit `2` without one.
- Read stdout for results.
  Messages and hints go to stderr.

## Examples

```bash
gik -n                  # root of the repo that holds the cwd
gik -n ./src/lib        # root of the repo that holds a path
gik -n webapp            # first known repo whose name matches "webapp"
gik -n -- docs          # treat "docs" as a name, even if ./docs exists
gik -l -j               # known repos: [{"path","name","source"}]
gik -l -j api           # known repos that match "api"
gik -C -j               # {"clients":[...],"tools":[...]}: what is installed
gik .                   # open the cwd's repo in the default client
gik -c sourcegit webapp  # open a known repo in SourceGit
```

A word is a path when it is `.`, `..`, starts with `/`, `./`, `../` or `~`, or exists.
Any other words are a query: they match known repos like zoxide keywords, and the first match wins.
Known repos come from zoxide, the child repos of each directory in `GIK_ROOTS` (separated by `:`), and the repos GitKraken Desktop remembers.

On WSL2, opening a repo in GitKraken or SourceGit also brings that window to the front, over the user's terminal: GitKraken opens the new tab only once its window has focus.
Set `GIK_NO_FOCUS=1` when the user should stay where they are; GitKraken then opens the tab when they click its window.

## Exit codes

| Code | Meaning | What to do |
| --- | --- | --- |
| 0 | done | |
| 1 | not a repo, bare repo, no match, no repo sources, launch failed | read the `gik:` and `try:` lines on stderr |
| 2 | bad flag, unknown client, or no terminal for `-i` or lazygit | fix the call; use `-n` instead of `-i` |
| 4 | a needed program is missing | the message names the install command; run `gik -C` |
| 130 | the picker was cancelled | nothing |

`gik -C` always exits `0`: it is a report.
A client with `"installed": false` carries a `"hint"` with its install command.

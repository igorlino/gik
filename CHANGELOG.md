# Changelog

## 0.1.3 (2026-12-19)

- `brew info gik` describes gik as it opens: in your git client, then the clients it supports.
- The `gik-cli` skill installs in Claude Code as a plugin: `/plugin install gik@igorlino`, from the igorlino marketplace.
  See [Installation](docs/installation.md).

## 0.1.2 (2026-12-18)

- A website at <https://igorlino.github.io/gik/> with real output of `gik`, a banner at the top of the README, and `llms.txt` for agents.
- The README is a front page, and the reference moves to [Usage](docs/usage.md) and [Installation](docs/installation.md), which ship in the release archives.
- The `gik-cli` skill no longer loads for the root of the current repository, gives lazygit commands to the user, and asks when a name matches several repos.

## 0.1.1 (2026-12-18)

- On WSL2, GitKraken and SourceGit now come to the front when gik opens a repository.
  A GitKraken that was already running opened the tab only after a click on its window.
  `GIK_NO_FOCUS=1` turns this off.
- Known repositories: a `.git` directory without `HEAD`, written by other tools, is no longer listed.
  A repository reached through a symlink is listed once.
  GitKraken's repositories are read in a fixed order, so a query always opens the same one.
- The Homebrew formula passes `brew audit --strict`.
- The README explains how to uninstall gik.

## 0.1.0 (2026-12-17)

- `gik` opens the repository of the current directory, a path or a query in GitKraken, SourceGit or lazygit.
- `giki` (`gik -i`) picks a known repository with fzf.
- `gik -n`, `gik -l -j` and `gik -C -j` for scripts and agents.
- zsh and bash completions, and the `gik-cli` agent skill.

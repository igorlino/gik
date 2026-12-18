# Installation

Install `gik` with Homebrew or Go, verify a release, and uninstall it.

## Homebrew

```bash
brew install igorlino/tap/gik      # gik, giki, completions, fzf, zoxide
brew install lazygit               # or a GUI client: GitKraken or SourceGit
gik -C                             # shows what is installed and what is missing
```

Homebrew works on macOS and on Linux, including Ubuntu and WSL2.
The formula installs prebuilt binaries for arm64 and amd64.

## Go

```bash
go install github.com/igorlino/gik/cmd/gik@latest
ln -s gik "$(go env GOPATH)/bin/giki"
```

Copy the files in [completions](../completions) yourself: `_gik` into a directory on your zsh `fpath`, and `gik.bash` where bash loads completions.

`gik` runs with `git` alone.
`giki` needs `fzf`, and `zoxide` gives the best repo list.

## Verify a release

Each release archive carries a build provenance attestation:

```bash
gh attestation verify <archive> --repo igorlino/gik
```

The release also lists the SHA256 checksum of each archive in `gik-<version>-checksums.txt`.

## Uninstall

```bash
brew uninstall gik                 # gik, giki and the completions
brew autoremove                    # fzf and zoxide, if nothing else needs them
brew untap igorlino/tap            # if no other formula from the tap is installed
npx skills remove gik-cli -g -y    # the agent skill, if you installed it
```

With Go, remove `$(go env GOPATH)/bin/gik`, the `giki` link and the completion files you copied.

`gik` writes no files of its own, so there is nothing else to remove.
If zsh still offers `gik` completions, remove `~/.zcompdump*` and open a new shell.

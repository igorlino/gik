set shell := ["bash", "-euo", "pipefail", "-c"]

version := `git describe --tags --always --dirty 2>/dev/null || echo dev`

# A bare `just` lists the recipes.
_default:
    @just --list --unsorted

[doc('Run every check: format, vet, tests, shell and Markdown lint')]
[group('check')]
check: fmt-check vet test lint-shell lint-md site-demo-check

[doc('Fail on unformatted Go files')]
[group('check')]
fmt-check:
    #!/usr/bin/env bash
    set -euo pipefail
    out="$(gofmt -l .)"
    if [[ -n "$out" ]]; then
        echo "gofmt needed:" >&2
        echo "$out" >&2
        exit 1
    fi

[doc('Format all Go files')]
[group('check')]
fmt:
    gofmt -w .

[doc('Vet for Linux and macOS')]
[group('check')]
vet:
    go vet ./...
    GOOS=darwin GOARCH=arm64 go vet ./...

[doc('Run the tests with the race detector')]
[group('check')]
test:
    go test -race ./...

[doc('Lint the bash completion with ShellCheck')]
[group('check')]
lint-shell:
    @if [[ -f completions/gik.bash ]]; then shellcheck -s bash completions/gik.bash; fi

[doc('Lint the Markdown files with rumdl')]
[group('check')]
lint-md:
    @command -v rumdl >/dev/null || { echo "rumdl not found: brew install rumdl" >&2; exit 1; }
    rumdl check .

[doc('Build gik into ./bin (and the giki link)')]
[group('build')]
build:
    go build -trimpath -ldflags "-X main.version={{ version }}" -o bin/gik ./cmd/gik
    ln -sf gik bin/giki

[doc('Regenerate site/demo.js and docs/assets/banner.txt from the binary')]
[group('site')]
site-demo: build
    go run scripts/sitedemo.go

[doc('Fail when site/demo.js or docs/assets/banner.txt is stale')]
[group('check')]
site-demo-check: site-demo
    git diff --exit-code site/demo.js docs/assets/banner.txt

[doc('Redraw docs/assets/banner.svg and site/og.png from banner.txt')]
[group('site')]
banner:
    uv run --with fonttools --with cairosvg python scripts/banner.py

[doc('Serve the website on http://localhost:8000')]
[group('site')]
site-serve:
    python3 -m http.server 8000 --directory site

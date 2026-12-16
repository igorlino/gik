#!/bin/sh
# Render the Homebrew formula for a release.
#
#   scripts/render-formula.sh <version> <checksums-file>
#
# <version> is the plain version (no leading v), and <checksums-file> is the
# gik-<version>-checksums.txt asset of the release. The formula goes to stdout.
set -eu

[ $# -eq 2 ] || { echo "usage: $0 <version> <checksums-file>" >&2; exit 2; }
version="$1"
checksums="$2"
repo="igorlino/gik"

sum() {
    archive="gik-${version}-$1-$2.tar.gz"
    s="$(grep " ${archive}\$" "$checksums" | cut -d ' ' -f 1)"
    [ -n "$s" ] || { echo "render-formula: $archive is not in $checksums" >&2; exit 1; }
    printf '%s' "$s"
}
url() { printf 'https://github.com/%s/releases/download/v%s/gik-%s-%s-%s.tar.gz' "$repo" "$version" "$version" "$1" "$2"; }

darwin_arm64="$(sum darwin arm64)"
darwin_amd64="$(sum darwin amd64)"
linux_arm64="$(sum linux arm64)"
linux_amd64="$(sum linux amd64)"

cat <<EOF
class Gik < Formula
  desc "Open a git repository in GitKraken, SourceGit or lazygit"
  homepage "https://github.com/${repo}"
  version "${version}"
  license "MIT"

  on_macos do
    on_arm do
      url "$(url darwin arm64)"
      sha256 "${darwin_arm64}"
    end
    on_intel do
      url "$(url darwin amd64)"
      sha256 "${darwin_amd64}"
    end
  end

  on_linux do
    on_arm do
      url "$(url linux arm64)"
      sha256 "${linux_arm64}"
    end
    on_intel do
      url "$(url linux amd64)"
      sha256 "${linux_amd64}"
    end
  end

  depends_on "fzf"
  depends_on "zoxide"

  def install
    bin.install "gik"
    # gik acts as gik -i when started as giki
    bin.install_symlink "gik" => "giki"
    zsh_completion.install "completions/_gik"
    bash_completion.install "completions/gik.bash" => "gik"
  end

  def caveats
    <<~TEXT
      gik needs a git client. Install one, then run gik -C to check:
        brew install lazygit
        brew install --cask gitkraken   (macOS)
        brew install --cask sourcegit   (macOS)
    TEXT
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/gik --version")
    system "git", "init", "-q", testpath/"repo"
    assert_equal (testpath/"repo").realpath.to_s, shell_output("#{bin}/gik -n #{testpath}/repo").strip
  end
end
EOF

"""Writes docs/assets/banner.svg, the banner at the top of the README, its
narrow form docs/assets/banner-narrow.svg for phones, and site/og.png, the
picture a link to the website shows when it is shared.

Every letter is a vector path taken from DejaVu Sans Mono, so the banner looks
the same in every browser, whatever fonts the reader has. The terminal shows
docs/assets/banner.txt, real output of gik that scripts/sitedemo.go writes;
`just site-demo-check` fails when it is stale, and a test fails when
banner.svg was not regenerated after banner.txt changed.

The finished frame is the default. Motion runs only when the reader allows it
(prefers-reduced-motion: no-preference), and all of it stops within MOTION_END
seconds, so nothing moves on the page for long.

Run it after changing the art or banner.txt, and commit both files:

    uv run --with fonttools --with cairosvg python scripts/banner.py

It needs DejaVu Sans Mono, and cairo for the PNG; set DEJAVU to the folder of
the .ttf files when it is not in /usr/share/fonts/truetype/dejavu.
"""
import hashlib
import os
import sys

from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TXT = os.path.join(ROOT, "docs", "assets", "banner.txt")
SVG = os.path.join(ROOT, "docs", "assets", "banner.svg")
NARROW = os.path.join(ROOT, "docs", "assets", "banner-narrow.svg")
PNG = os.path.join(ROOT, "site", "og.png")

FONTS = os.environ.get("DEJAVU", "/usr/share/fonts/truetype/dejavu")

# The website's palette (site/style.css, dark theme).
BG, PANEL, LINE = "#07090d", "#0d1117", "#1b2330"
FG, DIM, ACC, ACC2, GRAD3, WARN = "#e6edf3", "#7d8896", "#ff8a3d", "#ffc861", "#ff5c8a", "#ffcf5a"

# WCAG 2.2.2: motion that starts on its own stops within 5 seconds.
MOTION_END = 4.95

ALT = ("gik banner. In a terminal, gik run in ~/projects/webapp/src/api opens ~/projects/webapp in SourceGit. "
       "Run in ~/notes, it reports that the directory is not inside a git repository and suggests giki.")


class Font:
    def __init__(self, path):
        self.f = TTFont(path)
        self.gs = self.f.getGlyphSet()
        self.cmap = self.f.getBestCmap()
        self.upm = self.f["head"].unitsPerEm
        self.adv = self.f["hmtx"]["M"][0]  # monospace: one advance for all

    def path(self, text, x, y, size):
        """The outline of text with its baseline at (x, y), size in px."""
        missing = sorted({c for c in text if c != " " and ord(c) not in self.cmap})
        if missing:
            sys.exit(f"banner: no glyph for {''.join(missing)!r} in {text!r}")
        s = size / self.upm
        pen = SVGPathPen(self.gs, ntos=lambda v: f"{v:.1f}".rstrip("0").rstrip("."))
        cx = x
        for ch in text:
            if ch != " ":
                self.gs[self.cmap[ord(ch)]].draw(TransformPen(pen, (s, 0, 0, -s, cx, y)))
            cx += self.adv * s
        return pen.getCommands()

    def width(self, text, size):
        return len(text) * self.adv * size / self.upm


reg = Font(os.path.join(FONTS, "DejaVuSansMono.ttf"))
bold = Font(os.path.join(FONTS, "DejaVuSansMono-Bold.ttf"))

TXT_BYTES = open(TXT, "rb").read()
# A blank line in banner.txt is a short gap.
LINES = [l if l.strip() else None for l in TXT_BYTES.decode("utf-8").rstrip("\n").split("\n")]


def spans(line):
    """A line of banner.txt as (text, colour, typed) pieces."""
    if " $ " in line and not line.startswith("gik:"):
        cwd, cmd = line.split(" $ ", 1)
        return [(cwd + " ", ACC2, False), ("$ ", ACC, False), (cmd, FG, True)]
    if line.startswith("try:"):
        return [("try:", ACC, False), (line[4:], FG, False)]
    if line.startswith("gik:"):
        rest = line[4:]
        bad = " is not " in rest or " has no " in rest or rest.startswith(" no ")
        return [("gik:", DIM, False), (rest, WARN if bad else FG, False)]
    return [(line, FG, False)]


def build(W, H, animate, layout, alt=ALT):
    out = []
    add = out.append
    if animate:
        # A test compares this hash with banner.txt, so CI fails when the
        # transcript changed and the SVG was not regenerated.
        add(f"<!-- banner.txt sha256:{hashlib.sha256(TXT_BYTES).hexdigest()} -->")
    add(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}" role="img" aria-label="{alt}">')
    style_at = len(out)
    add(f"""<defs>
<linearGradient id="word" x1="0" x2="1" y1="0" y2="0">
  <stop offset="0" stop-color="{ACC}"/><stop offset=".5" stop-color="{ACC2}"/><stop offset="1" stop-color="{GRAD3}"/>
</linearGradient>
<radialGradient id="g1" cx=".12" cy=".1" r=".6"><stop offset="0" stop-color="{ACC}" stop-opacity=".22"/><stop offset="1" stop-color="{ACC}" stop-opacity="0"/></radialGradient>
<radialGradient id="g2" cx=".95" cy="1" r=".7"><stop offset="0" stop-color="{GRAD3}" stop-opacity=".2"/><stop offset="1" stop-color="{GRAD3}" stop-opacity="0"/></radialGradient>
<pattern id="grid" width="32" height="32" patternUnits="userSpaceOnUse"><path d="M32 0H0V32" fill="none" stroke="{LINE}" stroke-width="1" opacity=".55"/></pattern>
<clipPath id="card"><rect width="{W}" height="{H}" rx="22"/></clipPath>
</defs>""")
    add('<g clip-path="url(#card)">')
    add(f'<rect width="{W}" height="{H}" fill="{BG}"/>')
    add(f'<rect width="{W}" height="{H}" fill="url(#grid)"/>')
    add(f'<rect class="glow" width="{W}" height="{H}" fill="url(#g1)"/>')
    add(f'<rect class="glow" width="{W}" height="{H}" fill="url(#g2)" style="animation-delay:.8s"/>')

    # A small commit graph: the branch and merge motif of a git client.
    gx, gy = layout["graph"]
    main = [(gx, gy + i * 30) for i in range(4)]
    side = (gx + 30, gy + 45)
    add(f'<path d="M{gx} {gy}V{gy + 90}" stroke="{ACC}" stroke-opacity=".35" stroke-width="2" fill="none"/>')
    add(f'<path d="M{gx} {gy + 15}C{gx} {gy + 30} {side[0]} {gy + 25} {side[0]} {side[1]}S{gx} {gy + 70} {gx} {gy + 80}" stroke="{ACC2}" stroke-opacity=".35" stroke-width="2" fill="none"/>')
    for i, (x, y) in enumerate(main):
        add(f'<circle class="node" cx="{x}" cy="{y}" r="4" fill="{ACC}" style="animation-delay:{i * 0.2:.1f}s"/>')
    add(f'<circle class="node" cx="{side[0]}" cy="{side[1]}" r="4" fill="{ACC2}" style="animation-delay:.3s"/>')

    # Wordmark, tagline and a quiet underline.
    wx, wy, ws = layout["word"]
    add(f'<path d="{bold.path("$", wx, wy, ws)}" fill="{ACC}"/>')
    add(f'<path d="{bold.path("gik", wx + bold.width("$ ", ws), wy, ws)}" fill="url(#word)"/>')
    ts = layout.get("tagsize", 22)
    for i, tag in enumerate(layout["tagline"]):
        add(f'<path d="{reg.path(tag, wx + 4, wy + ts * 2.4 + i * ts * 1.45, ts)}" fill="{DIM}"/>')
    uy = wy + ts * 2.4 + (len(layout["tagline"]) - 1) * ts * 1.45 + ts * 1.1
    add(f'<rect x="{wx + 4}" y="{uy}" width="64" height="3" rx="1.5" fill="url(#word)"/>')

    # Terminal window, unless the layout has none.
    t = 0.0
    if layout.get("term"):
        tx, ty, tw, th = layout["term"]
        add(f'<rect x="{tx}" y="{ty}" width="{tw}" height="{th}" rx="12" fill="{PANEL}" stroke="{LINE}"/>')
        add(f'<path d="M{tx} {ty + 32}h{tw}" stroke="{LINE}"/>')
        for i, c in enumerate(["#ff5f57", "#febc2e", "#28c840"]):
            add(f'<circle cx="{tx + 18 + i * 18}" cy="{ty + 16}" r="5.5" fill="{c}"/>')
        add(f'<path d="{reg.path("gik", tx + tw / 2 - reg.width("gik", 12) / 2, ty + 20, 12)}" fill="{DIM}"/>')

        size, lh = layout["font"], layout["font"] * 1.6
        x0, y = tx + 20, ty + 60
        t = 0.4  # seconds: when the next thing appears
        for line in LINES:
            if line is None:
                y += lh * 0.6
                continue
            if reg.width(line, size) > tw - 40:
                sys.exit(f"banner: {line!r} is wider than the terminal")
            cx = x0
            for text, colour, typed in spans(line):
                for piece in (text if typed else [text]):
                    add(f'<path class="t" d="{reg.path(piece, cx, y, size)}" fill="{colour}" style="animation-delay:{t:.2f}s"/>')
                    cx += reg.width(piece, size)
                    if typed:
                        t += 0.06
                if typed:
                    t += 0.3
            t += 0.15
            y += lh
        if y > ty + th:
            sys.exit("banner: banner.txt is taller than the terminal")

        # The prompt and a blinking cursor after the last line.
        last = next(l for l in reversed(LINES) if l and " $ " in l and not l.startswith("gik:"))
        cwd = last.split(" $ ")[0]
        add(f'<path class="t" d="{reg.path(cwd + " ", x0, y, size)}" fill="{ACC2}" style="animation-delay:{t:.2f}s"/>')
        px = x0 + reg.width(cwd + " ", size)
        add(f'<path class="t" d="{reg.path("$ ", px, y, size)}" fill="{ACC}" style="animation-delay:{t:.2f}s"/>')
        blinks = int(MOTION_END - t)  # whole 1 s blinks that end visible in time
        assert t < MOTION_END - 1, f"the terminal ends at {t:.1f}s: shorten banner.txt or the timing"
        add(f'<g class="t" style="animation-delay:{t:.2f}s"><rect class="cur" style="animation-delay:{t:.2f}s" x="{px + reg.width("$ ", size):.1f}" y="{y - size + 2:.1f}" width="8" height="{size + 2}" fill="{ACC}"/></g>')
    add("</g>")
    add(f'<rect x=".5" y=".5" width="{W - 1}" height="{H - 1}" rx="22" fill="none" stroke="{LINE}"/>')
    add("</svg>")

    if animate:
        # The finished frame is what shows without motion; the keyframes only
        # lead up to it. Every animation runs a fixed number of times.
        out.insert(style_at, f"""<style>
.glow{{opacity:.55}}
.node{{opacity:.6}}
@media (prefers-reduced-motion:no-preference){{
.t{{animation:wait .01s linear backwards}}
.cur{{animation:blink 1s steps(1) {blinks}}}
.glow{{animation:pulse 3.6s ease-in-out}}
.node{{animation:twinkle 3s ease-in-out}}
}}
@keyframes wait{{from,to{{opacity:0}}}}
@keyframes blink{{50%{{opacity:0}}}}
@keyframes pulse{{50%{{opacity:.9}}}}
@keyframes twinkle{{50%{{opacity:1}}}}
</style>""")
        ends = max(t + blinks, 0.8 + 3.6, 0.6 + 3)
        assert ends <= MOTION_END, f"motion ends at {ends:.2f}s, after {MOTION_END}s"
    return "\n".join(out) + "\n", t


banner, t = build(1280, 400, True, {
    "graph": (1222, 155), "word": (64, 200, 110),
    "tagline": ["open a repo in your git client"],
    "term": (560, 80, 620, 240), "font": 14,
})
open(SVG, "w").write(banner)
print(f"{os.path.relpath(SVG, ROOT)}: {len(banner) // 1024} KiB, terminal done at {t:.1f}s")

# Phones show the README banner at about 320 px wide, too small for the
# terminal: the README swaps in this one below 700 px.
narrow, _ = build(640, 240, False, {
    "graph": (585, 75), "word": (40, 115, 96),
    "tagline": ["open a repo in your git client"], "tagsize": 26,
}, alt="gik: open a repo in your git client")
open(NARROW, "w").write(narrow)
print(f"{os.path.relpath(NARROW, ROOT)}: {len(narrow) // 1024} KiB")

og, _ = build(1200, 630, False, {
    "graph": (1120, 70), "word": (72, 150, 120),
    "tagline": ["open a repo in GitKraken, SourceGit or lazygit,", "from any subdirectory, a path or a name"],
    "term": (72, 300, 1056, 260), "font": 20,
})
import cairosvg  # noqa: E402  only needed for the PNG

cairosvg.svg2png(bytestring=og.encode(), write_to=PNG, output_width=1200, output_height=630)
print(f"{os.path.relpath(PNG, ROOT)}: {os.path.getsize(PNG) // 1024} KiB")

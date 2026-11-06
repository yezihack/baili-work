"""BL-Work LOGO generator (scheme A: minimal wordmark).

Reproducible, dependency-light: Pillow only. Run from anywhere:

    python build/logo/generate.py

Outputs the editable SVG sources, a full PNG size ladder, a multi-size
Windows ICO, a macOS ICNS, and distributes them to every place the app
needs an icon:

    build/appicon.png                       Wails master icon (1024)
    build/windows/icon.ico                  Windows exe + NSIS installer
    frontend/public/favicon.{svg,ico}       browser / WebView favicon
    frontend/src/assets/images/bl-work-mark.svg   in-app header mark

Small sizes (< 64 px) use a simplified mark (thin rule and WORK caption
dropped, letterforms enlarged 6%) so the 16/32 px taskbar icons stay
legible. Everything is drawn on a 4x/2x supersampled canvas and downscaled
with LANCZOS for clean antialiasing.
"""

from __future__ import annotations

import io
import math
import struct
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "build" / "logo"
PNG_DIR = OUT / "png"

WHITE = (255, 255, 255, 255)
INK = (35, 35, 35, 255)
RULE = (207, 207, 207, 255)
CAPTION = (83, 83, 83, 255)
BASE = 160.0
RADIUS = 34.0
DETAILED_FROM = 64
SMALL_SCALE = 1.06

B_OUTER = [
    ("M", 30, 40), ("L", 62, 40),
    ("C", 80, 40, 88, 49, 88, 62),
    ("C", 88, 72, 83, 78, 73, 80),
    ("C", 85, 82, 92, 89, 92, 100),
    ("C", 92, 113, 81, 120, 62, 120),
    ("L", 30, 120), ("Z",),
]
B_HOLE_1 = [
    ("M", 46, 54), ("L", 46, 72), ("L", 61, 72),
    ("C", 69, 72, 72, 69, 72, 63),
    ("C", 72, 57, 69, 54, 61, 54), ("Z",),
]
B_HOLE_2 = [
    ("M", 46, 88), ("L", 46, 106), ("L", 62, 106),
    ("C", 71, 106, 74, 103, 74, 97),
    ("C", 74, 91, 71, 88, 62, 88), ("Z",),
]
L_SHAPE = [(102, 40), (118, 40), (118, 104), (142, 104), (142, 120), (102, 120)]

SVG_MARK_BODY = """  <rect x="0" y="0" width="160" height="160" rx="34" fill="#FFFFFF"/>
  <path d="M30 40 H62 C80 40 88 49 88 62 C88 72 83 78 73 80 C85 82 92 89 92 100 C92 113 81 120 62 120 H30 Z M46 54 V72 H61 C69 72 72 69 72 63 C72 57 69 54 61 54 Z M46 88 V106 H62 C71 106 74 103 74 97 C74 91 71 88 62 88 Z" fill="#232323" fill-rule="evenodd"/>
  <path d="M102 40 H118 V104 H142 V120 H102 Z" fill="#232323"/>"""

SVG_FULL = f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 160" width="160" height="160" role="img">
<title>BL-Work</title>
<desc>White rounded square with a solid black BL monogram and a small WORK caption.</desc>
{SVG_MARK_BODY}
  <rect x="30" y="130" width="112" height="1.5" fill="#232323" opacity="0.22"/>
  <text x="30" y="147" font-family="Arial, Helvetica, sans-serif" font-size="11" letter-spacing="4" fill="#232323" opacity="0.78">WORK</text>
</svg>
"""

SVG_MARK = f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 160" width="160" height="160" role="img">
<title>BL-Work mark</title>
<desc>Simplified BL monogram for small sizes and in-app branding.</desc>
  <g transform="translate(-4.8,-4.8) scale(1.06)">
{SVG_MARK_BODY}
  </g>
</svg>
"""

SVG_WORDMARK = f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 440 160" width="440" height="160" role="img">
<title>BL-Work wordmark</title>
<desc>Horizontal lockup: icon plus BL-Work wordmark.</desc>
  <g>
{SVG_MARK_BODY}
  </g>
  <text x="186" y="92" font-family="Arial, Helvetica, sans-serif" font-size="52" font-weight="700" letter-spacing="-1" fill="#232323">BL-Work</text>
  <rect x="188" y="104" width="216" height="1.5" fill="#CFCFCF"/>
  <text x="188" y="124" font-family="Arial, Helvetica, sans-serif" font-size="12" letter-spacing="3.2" fill="#535353">DEVELOPER WORKBENCH</text>
</svg>
"""


def _flatten(commands) -> list[tuple[float, float]]:
    """Turn SVG-style M/L/C/Z commands into a dense polygon point list."""
    pts: list[tuple[float, float]] = []
    cx = cy = 0.0
    start: tuple[float, float] | None = None
    for cmd in commands:
        op = cmd[0]
        if op == "M":
            cx, cy = float(cmd[1]), float(cmd[2])
            start = (cx, cy)
            pts.append((cx, cy))
        elif op == "L":
            cx, cy = float(cmd[1]), float(cmd[2])
            pts.append((cx, cy))
        elif op == "C":
            x1, y1, x2, y2, x3, y3 = map(float, cmd[1:])
            p0 = (cx, cy)
            steps = 24
            for i in range(1, steps + 1):
                t = i / steps
                u = 1 - t
                x = u**3 * p0[0] + 3 * u * u * t * x1 + 3 * u * t * t * x2 + t**3 * x3
                y = u**3 * p0[1] + 3 * u * u * t * y1 + 3 * u * t * t * y2 + t**3 * y3
                pts.append((x, y))
            cx, cy = x3, y3
        elif op == "Z":
            if start is not None:
                pts.append(start)
    return pts


def _font(px: int):
    for name in ("arial.ttf", "segoeui.ttf"):
        path = Path("C:/Windows/Fonts") / name
        if path.exists():
            return ImageFont.truetype(str(path), px)
    return ImageFont.load_default(size=px)


def render(size: int, detailed: bool) -> Image.Image:
    oversample = 4 if size <= 256 else 2
    s = size * oversample
    k = s / BASE
    boost = 1.0 if detailed else SMALL_SCALE

    def pt(x, y):
        return ((80 + (x - 80) * boost) * k, (80 + (y - 80) * boost) * k)

    def poly(points):
        return [pt(x, y) for x, y in points]

    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    draw = ImageDraw.Draw(img)
    draw.rounded_rectangle([0, 0, s - 1, s - 1], radius=RADIUS * k, fill=WHITE)

    mask = Image.new("L", (s, s), 0)
    md = ImageDraw.Draw(mask)
    md.polygon(poly(_flatten(B_OUTER)), fill=255)
    md.polygon(poly(_flatten(B_HOLE_1)), fill=0)
    md.polygon(poly(_flatten(B_HOLE_2)), fill=0)
    md.polygon(poly(L_SHAPE), fill=255)
    img.paste(INK, (0, 0, s, s), mask)

    if detailed:
        x0, y0 = pt(30, 130)
        x1, y1 = pt(142, 131.5)
        draw.rectangle([x0, y0, x1, y1], fill=RULE)
        font = _font(max(1, round(11 * k)))
        spacing = 4 * k
        cursor, baseline = 30 * k, 147 * k
        for ch in "WORK":
            draw.text((cursor, baseline), ch, font=font, fill=CAPTION, anchor="ls")
            cursor += font.getlength(ch) + spacing

    return img.resize((size, size), Image.LANCZOS)


def to_png(img: Image.Image) -> bytes:
    buf = io.BytesIO()
    img.save(buf, format="PNG", optimize=True)
    return buf.getvalue()


def write_ico(path: Path, images: list[Image.Image]) -> None:
    blobs = [to_png(im) for im in images]
    header = struct.pack("<HHH", 0, 1, len(images))
    offset = 6 + 16 * len(images)
    entries, data = b"", b""
    for im, blob in zip(images, blobs):
        w, h = im.size
        entries += struct.pack(
            "<BBBBHHII",
            w if w < 256 else 0,
            h if h < 256 else 0,
            0, 0, 1, 32, len(blob), offset,
        )
        data += blob
        offset += len(blob)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(header + entries + data)


def write_icns(path: Path, images: dict[str, Image.Image]) -> None:
    body = b""
    for kind, im in images.items():
        blob = to_png(im)
        body += kind.encode("ascii") + struct.pack(">I", len(blob) + 8) + blob
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(b"icns" + struct.pack(">I", len(body) + 8) + body)


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    PNG_DIR.mkdir(parents=True, exist_ok=True)

    (OUT / "bl-work.svg").write_text(SVG_FULL, encoding="utf-8")
    (OUT / "bl-work-mark.svg").write_text(SVG_MARK, encoding="utf-8")
    (OUT / "bl-work-wordmark.svg").write_text(SVG_WORDMARK, encoding="utf-8")

    sizes = [16, 24, 32, 48, 64, 128, 256, 512, 1024]
    rendered: dict[int, Image.Image] = {}
    for size in sizes:
        im = render(size, size >= DETAILED_FROM)
        rendered[size] = im
        im.save(PNG_DIR / f"bl-work-{size}.png", format="PNG", optimize=True)

    ico_sizes = [16, 24, 32, 48, 64, 128, 256]
    ico_path = OUT / "bl-work.ico"
    write_ico(ico_path, [rendered[n] for n in ico_sizes])
    write_icns(OUT / "bl-work.icns", {
        "icp4": rendered[16], "icp5": rendered[32], "icp6": rendered[64],
        "ic07": rendered[128], "ic08": rendered[256],
        "ic09": rendered[512], "ic10": rendered[1024],
    })

    targets = {
        ROOT / "build" / "appicon.png": PNG_DIR / "bl-work-1024.png",
        ROOT / "build" / "windows" / "icon.ico": ico_path,
        ROOT / "frontend" / "public" / "favicon.svg": OUT / "bl-work-mark.svg",
        ROOT / "frontend" / "src" / "assets" / "images" / "bl-work-mark.svg": OUT / "bl-work-mark.svg",
        ROOT / "frontend" / "src" / "assets" / "images" / "bl-work.png": PNG_DIR / "bl-work-128.png",
    }
    for dst, src in targets.items():
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_bytes(src.read_bytes())
        print(f"  -> {dst.relative_to(ROOT)}")

    write_ico(
        ROOT / "frontend" / "public" / "favicon.ico",
        [rendered[16], rendered[32], rendered[48]],
    )
    print(f"  -> frontend/public/favicon.ico")

    print(f"\nGenerated {len(sizes)} PNG sizes, icon.ico ({len(ico_sizes)} frames), icns, 3 SVG sources.")
    print("Small sizes (<64px) use the simplified mark; 64px+ use the full lockup.")


if __name__ == "__main__":
    main()

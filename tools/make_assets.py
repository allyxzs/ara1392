#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Deep-blue digital time capsule: integrity ring hero + record shelves,
mirroring the web UI.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#38bdf8"
ACCENT2 = "#2563eb"


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


SHELVES = [
    ("FUT-2040-02", "risk 100 · critical", (244, 63, 94)),
    ("FUT-2028-06", "risk 65 · high", (251, 146, 60)),
    ("FUT-2030-03", "risk 15 · low", (56, 189, 248)),
    ("FUT-2035-01", "risk 0 · low", (56, 189, 248)),
]


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (3, 10, 30))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(3 + int(8 * y / H), 10 + int(16 * y / H), 30 + int(34 * y / H)))
    d.ellipse([-200, -240, 460, 340], fill=hx(ACCENT2) + (70,))
    d.ellipse([840, 430, 1380, 920], fill=hx(ACCENT) + (40,))
    # top bar pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(147, 197, 253, 26), outline=(147, 197, 253, 70))
    d.text((72, 50), "ARA 1392 · Archive of Possible Futures", font=font(25, True), fill=(232, 240, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT2) if i == 0 else (147, 197, 253, 30))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(239, 246, 255) if i == 0 else (191, 219, 254))
    d.text((52, 118), "Integrity capsule · record shelves", font=font(30, True), fill=(240, 246, 255))
    # hero capsule panel
    d.rounded_rectangle([48, 180, 560, 690], 32, fill=(96, 165, 250, 22), outline=(147, 197, 253, 70), width=2)
    cx, cy, r = 304, 430, 190
    d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=(147, 197, 253, 60), width=34)
    frac = 0.70 * (0.82 + 0.18 * t)
    d.arc([cx - r, cy - r, cx + r, cy + r], start=-90, end=-90 + 360 * frac, fill=hx(ACCENT), width=34)
    for i in range(24):  # dashed inner ring ticks
        a = i * math.pi / 12 + t * 0.6
        x1, y1 = cx + 150 * math.cos(a), cy + 150 * math.sin(a)
        x2, y2 = cx + 162 * math.cos(a), cy + 162 * math.sin(a)
        d.line([(x1, y1), (x2, y2)], fill=(191, 219, 254, 150), width=3)
    d.ellipse([cx - 132, cy - 132, cx + 132, cy + 132], fill=(7, 26, 66, 235), outline=(147, 197, 253, 110), width=2)
    d.text((cx - 78, cy - 52), "70%", font=font(72, True), fill=(255, 255, 255))
    d.text((cx - 62, cy + 36), "INTEGRITY", font=font(22, True), fill=hx(ACCENT))
    # KPI cards
    cards = [("RECORDS", "6"), ("AT RISK", "2"), ("DUPLICATES", "2")]
    for i, (lab, val) in enumerate(cards):
        x = 592 + i * 188
        d.rounded_rectangle([x, 180, x + 172, 292], 26, fill=(96, 165, 250, 26), outline=(147, 197, 253, 65))
        d.text((x + 22, 198), lab, font=font(18, True), fill=hx(ACCENT))
        d.text((x + 22, 228), val, font=font(42, True), fill=(255, 255, 255))
    # shelves
    for i, (rid, meta, col) in enumerate(SHELVES):
        y = 318 + i * 92
        d.rounded_rectangle([592, y, 1152, y + 76], 18, fill=(96, 165, 250, 24), outline=(147, 197, 253, 55))
        d.rounded_rectangle([592, y, 606, y + 76], 7, fill=col)
        d.text((628, y + 12), rid, font=font(24, True), fill=(255, 255, 255))
        d.text((628, y + 44), meta, font=font(19), fill=(168, 196, 234))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.5).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()

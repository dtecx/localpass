"""Draws the marbled paper used by the interface and the program icon.

    pip install numpy pillow
    python tools/marbling.py

Old account books had marbled edges, so that a missing or replaced page showed
as a break in the pattern. The list of entries uses the same idea.

The method follows Lu, Jaffer et al., "Mathematical Marbling" (IEEE CG&A, 2012).
Each drop of ink and each stroke of a tool moves the ink floating on the water
by an exact formula. Every formula can be reversed, so the program takes each
pixel of the picture, goes back through all the operations, and ends in the drop
that the pixel came from.
"""

import multiprocessing
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "frontend" / "src" / "assets"

WATER = "#0C4A4E"  # petrol, also the colour of the program window
INKS = [WATER, "#E4573D", "#F4BE5E", "#BFE0D6", "#F7F5EE"]
SHARES = [3.4, 2, 1.7, 2, 1.4]  # how often each ink is dropped

WIDTH, HEIGHT = 6.4, 4.0  # size of the sheet, in the units of the operations below
SUPERSAMPLING = 2


def drop(x, y, radius, ink):
    """A drop pushes everything around it outwards."""
    return "drop", x, y, radius, ink


def rake(angle, spacing, offset, pull, stiffness):
    """Parallel teeth; every second one pulls in the opposite direction."""
    return "rake", np.cos(angle), np.sin(angle), spacing, offset, pull, stiffness


def wave(angle, amplitude, length, phase):
    return "wave", np.cos(angle), np.sin(angle), amplitude, length, phase


def curl(x, y, radius, turn, stiffness):
    """A stick stirred around a point."""
    return "curl", x, y, radius, turn, stiffness


def sheet(seed):
    """The operations that make one sheet of marbled paper."""
    rng = np.random.default_rng(seed)
    operations = []
    for _ in range(330):
        operations.append(drop(
            rng.uniform(-0.35 * WIDTH, 1.35 * WIDTH), rng.uniform(-0.45 * HEIGHT, 1.45 * HEIGHT),
            rng.uniform(0.12, 0.44), int(rng.choice(len(INKS), p=np.array(SHARES) / sum(SHARES)))))
    operations.append(rake(0.18, 1.35, rng.uniform(0, 1.3), 1.9, 2.2))
    operations.append(wave(1.2, 0.3, 2.6, rng.uniform(0, 6)))
    operations.append(rake(1.7, 1.5, rng.uniform(0, 1.5), 1.4, 2.0))
    operations.append(wave(0.2, 0.2, 1.9, rng.uniform(0, 6)))

    centres = []  # curls of different sizes that keep their distance
    while len(centres) < 15:
        x, y = rng.uniform(-0.8, WIDTH + 0.8), rng.uniform(-0.8, HEIGHT + 0.8)
        if all((x - a) ** 2 + (y - b) ** 2 > 1.25 ** 2 for a, b in centres):
            centres.append((x, y))
    for i, (x, y) in enumerate(centres):
        size = rng.uniform(0.75, 1.35)
        turn = 1.25 * size if i % 3 else -1.25 * size
        operations.append(curl(x, y, 0.17 * size, turn, 2.35 / size))
    return operations


def undo(operation, x, y):
    """Returns where the points were before the operation. Drops are handled in render."""
    kind, *args = operation
    if kind == "rake":
        mx, my, spacing, offset, pull, stiffness = args
        distance = mx * y - my * x - offset
        tooth = np.floor(distance / spacing + 0.5)
        away = np.abs(distance - tooth * spacing)
        shift = pull * (np.exp(-away * stiffness) - np.exp(-spacing / 2 * stiffness))
        shift = np.where(tooth % 2 == 0, shift, -shift)
        return x - shift * mx, y - shift * my
    if kind == "wave":
        mx, my, amplitude, length, phase = args
        shift = amplitude * np.sin(2 * np.pi * (mx * y - my * x) / length + phase)
        return x - shift * mx, y - shift * my
    cx, cy, radius, turn, stiffness = args
    dx, dy = x - cx, y - cy
    distance = np.sqrt(dx * dx + dy * dy) + 1e-6
    angle = -turn * np.exp(-np.abs(distance - radius) * stiffness) / distance
    c, s = np.cos(angle), np.sin(angle)
    return cx + dx * c - dy * s, cy + dx * s + dy * c


def render(seed, left, top, width, height, scale):
    """Draws a part of the sheet; left and top are in pixels, scale in pixels per unit."""
    n = SUPERSAMPLING
    x, y = np.meshgrid((np.arange(width * n, dtype=np.float32) + 0.5) / n + left,
                       (np.arange(height * n, dtype=np.float32) + 0.5) / n + top)
    x, y = x.ravel() / scale, y.ravel() / scale
    ink = np.zeros(x.size, np.int8)  # whatever no drop covers is water, the first ink
    pixel = np.arange(x.size)
    for operation in reversed(sheet(seed)):
        if operation[0] != "drop":
            x, y = undo(operation, x, y)
            continue
        _, cx, cy, radius, colour = operation
        dx, dy = x - cx, y - cy
        distance2 = dx * dx + dy * dy
        outside = distance2 >= radius * radius
        ink[pixel[~outside]] = colour
        pixel, dx, dy, distance2 = pixel[outside], dx[outside], dy[outside], distance2[outside]
        before = np.sqrt(1 - radius * radius / distance2)
        x, y = cx + dx * before, cy + dy * before
    palette = np.array([[int(c[i:i + 2], 16) for i in (1, 3, 5)] for c in INKS], np.float32)
    linear = (palette / 255) ** 2.2  # averaging gamma-encoded colours would darken thin lines
    picture = linear[ink].reshape(height, n, width, n, 3).mean((1, 3)) ** (1 / 2.2)
    return np.uint8(picture * 255 + 0.5)


def render_parallel(pool, seed, left, top, width, height, scale):
    rows = np.linspace(0, height, 17).astype(int)
    bands = [(seed, left, top + a, width, b - a, scale) for a, b in zip(rows, rows[1:])]
    return Image.fromarray(np.concatenate(pool.starmap(render, bands)))


def icon(pool):
    """A marbled notebook cover with a paper label and a keyhole."""
    size = 1024
    cover = render_parallel(pool, 23, 330, 60, size, size, 460)
    mask = Image.new("L", (size, size))
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, size - 1, size - 1), 224, fill=255)
    draw = ImageDraw.Draw(cover)
    draw.rounded_rectangle((262, 222, 762, 802), 72, fill=INKS[4])
    draw.ellipse((422, 352, 602, 532), fill=WATER)
    draw.polygon([(482, 480), (542, 480), (592, 690), (432, 690)], fill=WATER)
    cover.putalpha(mask)
    return cover


def main():
    with multiprocessing.Pool(8) as pool:
        render_parallel(pool, 23, 0, 0, 2560, 1600, 400).save(ASSETS / "cover.webp", quality=82, method=6)

        # The edge repeats down the whole list. Followed by its own mirror image it has no seam.
        edge = render_parallel(pool, 23, 60, 0, 84, 1400, 350)
        tile = Image.new("RGB", (84, 2800))
        tile.paste(edge, (0, 0))
        tile.paste(edge.transpose(Image.Transpose.FLIP_TOP_BOTTOM), (0, 1400))
        tile.save(ASSETS / "edge.webp", quality=88, method=6)

        picture = icon(pool)
        picture.resize((256, 256), Image.Resampling.LANCZOS).save(
            ROOT / "packaging" / "icon.ico", sizes=[(s, s) for s in (16, 20, 24, 32, 40, 48, 64, 256)])
        picture.resize((512, 512), Image.Resampling.LANCZOS).save(ROOT / "packaging" / "icon.png")


if __name__ == "__main__":
    main()

"""Generate and verify the three Deskitty installer QR codes."""

import argparse
from io import BytesIO
from pathlib import Path
import re

import qrcode
import zxingcpp
from PIL import Image, ImageChops, ImageDraw, ImageFilter, ImageFont, ImageOps


ROOT = Path(__file__).resolve().parents[1]
PLATFORMS = {"Windows": "windows-amd64.exe", "Linux": "linux-amd64.deb", "macOS": "macos-arm64.dmg"}


def prepare_logo():
    with Image.open(ROOT / "assets/brand/02.png") as source:
        white = Image.new("RGBA", source.size, "white")
        white.alpha_composite(source.convert("RGBA"))
    bounds = white.getchannel("B").point(lambda b: 255 if b < 195 else 0).getbbox()
    if not bounds:
        raise ValueError("Orange cat not found in logo")
    cat = white.convert("RGB").crop(bounds)
    # 只移除连通到外缘的背景，保留猫身上的浅色细节。
    padded = ImageOps.expand(cat, border=1, fill="white")
    marker = (0, 255, 0)
    ImageDraw.floodfill(padded, (0, 0), marker, thresh=85)
    difference = ImageChops.difference(padded, Image.new("RGB", padded.size, marker))
    mask = difference.convert("L").point(lambda value: 255 if value else 0)
    mask = mask.crop((1, 1, padded.width - 1, padded.height - 1))
    cat.thumbnail((250, 250), Image.Resampling.LANCZOS)
    mask = mask.resize(cat.size, Image.Resampling.LANCZOS)
    outline = ImageOps.expand(mask, border=4).filter(ImageFilter.MaxFilter(9))
    return cat, mask, outline


def generate(url, platform, cat, mask, outline):
    qr = qrcode.QRCode(error_correction=qrcode.constants.ERROR_CORRECT_H, box_size=16, border=4)
    qr.add_data(url)
    image = qr.make_image().convert("RGB")
    x = (image.width - cat.width) // 2
    y = (image.height - cat.height) // 2
    image.paste("white", (x - 4, y - 4, x - 4 + outline.width, y - 4 + outline.height), outline)
    image.paste(cat, (x, y), mask)
    card = ImageOps.expand(image, border=(0, 0, 0, 104), fill="white")
    ImageDraw.Draw(card).text((card.width // 2, image.height + 38), platform,
                              font=ImageFont.load_default(size=64), anchor="mm", fill="black")
    return card


def verify(image, url):
    for size in (image.width, 320, 240):
        height = round(image.height * size / image.width)
        sample = image.resize((size, height), Image.Resampling.LANCZOS)
        with BytesIO() as stream:
            sample.save(stream, "JPEG", quality=65)
            with Image.open(stream) as compressed:
                for variant in (sample, compressed):
                    result = zxingcpp.read_barcode(variant)
                    if not result or result.text != url:
                        raise ValueError(f"QR verification failed at {size}px for {url}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag", nargs="?", default="latest",
                        help="latest (default), or a historical tag with versioned filenames")
    args = parser.parse_args()
    if args.tag != "latest" and not re.fullmatch(r"v(?:0|[1-9][0-9]*)(?:\.(?:0|[1-9][0-9]*)){2}", args.tag):
        parser.error("Expected latest or a release tag of the form vMAJOR.MINOR.PATCH")

    logo = prepare_logo()
    images = {}
    for platform, suffix in PLATFORMS.items():
        prefix = "Deskitty" if args.tag == "latest" else f"Deskitty-{args.tag[1:]}"
        filename = f"{prefix}-{suffix}"
        url = f"https://gitee.com/lizhuang/Deskitty/releases/download/{args.tag}/{filename}"
        image = generate(url, platform, *logo)
        verify(image, url)
        images[platform.lower()] = image

    directory = ROOT / "docs/download-qr" / args.tag
    directory.mkdir(parents=True, exist_ok=True)
    for platform, image in images.items():
        path = directory / f"{platform}.png"
        image.save(path)
        print(path)


if __name__ == "__main__":
    main()

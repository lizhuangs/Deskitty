#!/usr/bin/env python3
"""Download five images and five videos from DeskGo (Python 3.9+)."""
import argparse
import ctypes
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time
import urllib.error
import urllib.request
import unicodedata
import uuid

API = "https://jprx.m.qq.com/api/v1/"


def pictures_directory():
    home = Path.home()
    if sys.platform == "win32":
        # 使用系统图片目录，兼容中文名称和 OneDrive 重定向。
        buffer = ctypes.create_unicode_buffer(32768)
        if ctypes.windll.shell32.SHGetFolderPathW(None, 0x27, None, 0, buffer) == 0:
            if buffer.value:
                return Path(buffer.value)
    elif sys.platform.startswith("linux"):
        try:
            result = subprocess.run(["xdg-user-dir", "PICTURES"], capture_output=True,
                                    text=True, timeout=5, check=True)
            path = Path(result.stdout.strip())
            if path.is_absolute() and path != home:
                return path
        except (OSError, subprocess.SubprocessError):
            pass
        config = Path(os.environ.get("XDG_CONFIG_HOME", home / ".config"))
        try:
            for line in (config / "user-dirs.dirs").read_text().splitlines():
                match = re.fullmatch(r'\s*XDG_PICTURES_DIR="(.*)"\s*', line)
                if match:
                    value = match[1].replace("${HOME}", str(home)).replace("$HOME", str(home))
                    path = Path(value)
                    if path.is_absolute() and path != home:
                        return path
        except OSError:
            pass
    for name in ("Pictures", "图片"):
        if (home / name).is_dir():
            return home / name
    return home / "Pictures"


def request_json(endpoint, payload, guid):
    for attempt in range(3):
        try:
            request = urllib.request.Request(
                API + endpoint, data=json.dumps(payload).encode(),
                headers={"Content-Type": "application/json", "X-Guid": guid})
            with urllib.request.urlopen(request, timeout=30) as response:
                data = json.load(response)
            if data.get("code") != 0:
                raise RuntimeError(f"API error: {data.get('msg', data)}")
            return data["data"]
        except (OSError, ValueError):
            if attempt == 2:
                raise
            time.sleep(attempt + 1)


def safe_name(title, content_id):
    title = "".join("_" if c in '<>:"/\\|?*' or unicodedata.category(c) == "Cc" else c
                    for c in title.strip())
    title = title.encode("utf-8")[:160].decode("utf-8", errors="ignore").strip(" .")
    base = title.partition(".")[0].upper().rstrip(" ")
    if re.fullmatch(r"CON|PRN|AUX|NUL|CONIN\$|CONOUT\$|(?:COM|LPT)[0-9¹²³]", base):
        title = "_" + title
    return f"{title or 'wallpaper'}_{content_id}"


def media_suffix(header, video):
    if video and header[4:8] == b"ftyp":
        return ".mp4"
    if not video:
        if header.startswith(b"\x89PNG\r\n\x1a\n"):
            return ".png"
        if header.startswith(b"\xff\xd8\xff"):
            return ".jpg"
        if header.startswith(b"RIFF") and header[8:12] == b"WEBP":
            return ".webp"
    raise ValueError("Response is not a supported image or MP4")


def download_file(url, folder, name, video):
    # 临时文件通过校验后才发布，下载中断不留下伪装成完整素材的文件。
    temporary = folder / f".download-{uuid.uuid4().hex}.part"
    try:
        with urllib.request.urlopen(url, timeout=60) as response, temporary.open("xb") as output:
            expected = int(response.headers.get("Content-Length", "0"))
            header = response.read(32)
            suffix = media_suffix(header, video)
            output.write(header)
            while True:
                chunk = response.read(1024 * 1024)
                if not chunk:
                    break
                output.write(chunk)
        if expected and temporary.stat().st_size != expected:
            raise ValueError("Incomplete download")
        target = folder / (name + suffix)
        # 排他创建避免覆盖用户已有文件，也兼容 Windows。
        with target.open("xb") as output:
            try:
                with temporary.open("rb") as source:
                    while True:
                        chunk = source.read(1024 * 1024)
                        if not chunk:
                            break
                        output.write(chunk)
            except BaseException:
                output.close()
                target.unlink(missing_ok=True)
                raise
        return target
    finally:
        temporary.unlink(missing_ok=True)


def download_category(root, video, count, guid):
    folder = root / ("dynamic" if video else "static")
    folder.mkdir(parents=True, exist_ok=True)
    existing = set()
    for path in folder.iterdir():
        if path.is_file() and path.suffix.lower() in {".mp4", ".png", ".jpg", ".jpeg", ".webp"}:
            match = re.search(r"(?:^|_)(\d+)$", path.stem)
            if match:
                existing.add(match[1])
    cursor, cursors, attempted, saved = "", set(), set(), []
    for _ in range(100):
        data = request_json("4665", {
            "type": 1 if video else 2, "category_l1_id": 0, "category_l2_id": 0,
            "cursor": cursor, "page_size": 24,
        }, guid)
        for item in data.get("items", []):
            content_id = str(item["id"])
            if not content_id.isdecimal() or content_id in existing or content_id in attempted:
                continue
            attempted.add(content_id)
            try:
                detail = request_json("4668", {"content_id": content_id}, guid)["detail"]
                qualities = ("url_4k", "url_2k", "url_1080p") if video else ("url_4k", "url_2k")
                variants = (detail.get("resolutions") or {}, item.get("resolutions") or {})
                url = next((variant[quality] for quality in qualities for variant in variants
                            if (variant.get(quality) or "").strip()), detail.get("cos_url"))
                if not url:
                    raise ValueError("No download URL")
                title = (item.get("title") or "").strip() or detail.get("title") or ""
                name = safe_name(title, content_id)
                path = download_file(url, folder, name, video)
                saved.append(path)
                print(f"[{len(saved)}/{count}] {path}", flush=True)
            except (OSError, ValueError, RuntimeError) as error:
                print(f"Skipped {content_id}: {error}", file=sys.stderr)
            if len(saved) == count:
                return saved
        cursor = data.get("next_cursor")
        if not data.get("has_more") or not cursor or cursor in cursors:
            break
        cursors.add(cursor)
    return saved


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path,
                        help="Wallpaper root directory (contains static/ and dynamic/)")
    args = parser.parse_args()
    root = args.output.expanduser() if args.output else pictures_directory() / "Wallpapers"
    print(f"Destination: {root}", flush=True)
    guid = uuid.uuid4().hex
    successful = True
    for video in (False, True):
        kind = "videos" if video else "images"
        try:
            saved = download_category(root, video, 5, guid)
            print(f"Downloaded {len(saved)}/5 {kind}.", flush=True)
            successful = successful and len(saved) == 5
        except (OSError, ValueError, RuntimeError) as error:
            print(f"Failed to download {kind}: {error}", file=sys.stderr)
            successful = False
    return 0 if successful else 1


if __name__ == "__main__":
    try:
        sys.exit(main())
    except KeyboardInterrupt:
        print("Download cancelled.", file=sys.stderr)
        sys.exit(130)

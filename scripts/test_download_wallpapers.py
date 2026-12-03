import importlib.util
from pathlib import Path
import tempfile
import types
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location(
    "downloader", Path(__file__).with_name("download_wallpapers.py"))
downloader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(downloader)


class DownloaderTests(unittest.TestCase):
    def test_linux_system_pictures(self):
        pictures = Path(tempfile.gettempdir()) / "图片"
        result = types.SimpleNamespace(stdout=f"{pictures}\n")
        with patch.object(downloader.sys, "platform", "linux"), patch.object(
                downloader.subprocess, "run", return_value=result):
            self.assertEqual(downloader.pictures_directory(), pictures)

    def test_windows_redirected_pictures(self):
        def resolve(hwnd, folder, token, flags, buffer):
            buffer.value = "C:/Users/Example/OneDrive/Pictures"
            return 0
        shell = types.SimpleNamespace(SHGetFolderPathW=resolve)
        with patch.object(downloader.sys, "platform", "win32"), patch.object(
                downloader.ctypes, "windll", types.SimpleNamespace(shell32=shell), create=True):
            self.assertEqual(downloader.pictures_directory(),
                             Path("C:/Users/Example/OneDrive/Pictures"))

    def test_image_formats(self):
        self.assertEqual(downloader.media_suffix(b"\x89PNG\r\n\x1a\n", False), ".png")
        self.assertEqual(downloader.media_suffix(b"\xff\xd8\xff", False), ".jpg")
        self.assertEqual(downloader.media_suffix(b"RIFF1234WEBP", False), ".webp")
        self.assertEqual(downloader.media_suffix(b"1234ftyp", True), ".mp4")

    def test_skip_existing_and_continue_next_page(self):
        pages = []
        def api(endpoint, payload, guid):
            if endpoint == "4668":
                return {"detail": {"cos_url": "https://example.com/image"}}
            pages.append(payload["cursor"])
            ids = [1, 2, 3] if not payload["cursor"] else [4, 5, 6]
            return {"items": [{"id": str(i), "title": "Image"} for i in ids],
                    "has_more": not payload["cursor"], "next_cursor": "next"}
        def download(url, folder, name, video):
            target = folder / (name + ".png")
            target.write_bytes(b"sample")
            return target
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "static").mkdir()
            original = root / "static" / "Image_1.png"
            original.write_bytes(b"original")
            with patch.object(downloader, "request_json", side_effect=api), patch.object(
                    downloader, "download_file", side_effect=download):
                saved = downloader.download_category(root, False, 5, "guid")
            self.assertEqual(len(saved), 5)
            self.assertEqual(pages, ["", "next"])
            self.assertEqual(original.read_bytes(), b"original")

    def test_download_prefers_4k_for_both_categories(self):
        item = {"id": "1", "resolutions": {"url_4k": "https://example.com/4k"}}
        detail = {"cos_url": "https://example.com/original",
                  "resolutions": {"url_1080p": "https://example.com/1080p"}}
        for video in (False, True):
            with self.subTest(video=video), tempfile.TemporaryDirectory() as directory:
                with patch.object(downloader, "request_json", side_effect=[
                        {"items": [item]}, {"detail": detail}]), patch.object(
                            downloader, "download_file", return_value=Path("wallpaper")) as download:
                    downloader.download_category(Path(directory), video, 1, "guid")
                self.assertEqual(download.call_args.args[0], "https://example.com/4k")


if __name__ == "__main__":
    unittest.main()

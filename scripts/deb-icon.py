"""从应用默认 ICO 中读取 Debian 桌面入口使用的 256 像素 PNG。"""

from pathlib import Path
import struct
import sys

data = (Path(__file__).resolve().parents[1] / "internal/app/brandicons/02.ico").read_bytes()
count = struct.unpack_from("<H", data, 4)[0]
for i in range(count):
    width, height, size, offset = struct.unpack_from("<BB6xII", data, 6 + 16 * i)
    if width == height == 0:
        png = data[offset:offset + size]
        if len(png) == size and png.startswith(b"\x89PNG\r\n\x1a\n"):
            sys.stdout.buffer.write(png)
            break
else:
    sys.exit("Missing 256x256 PNG in default icon")

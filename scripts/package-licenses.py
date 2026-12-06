#!/usr/bin/env python3
"""收集实际构建依赖的许可证，并保留模块版本信息。"""
import json
import pathlib
import shutil
import sys

text = pathlib.Path(sys.argv[1]).read_text()
destination = pathlib.Path(sys.argv[2]) / "licenses"
destination.mkdir()
decoder = json.JSONDecoder()
modules = []
while text.strip():
    item, end = decoder.raw_decode(text.lstrip())
    text = text.lstrip()[end:]
    modules.append(item)
for item in modules:
    if item.get("Main"):
        continue
    module = item.get("Replace", item)
    source = pathlib.Path(module["Dir"])
    name = item["Path"].replace("/", "_")
    target = destination / name
    target.mkdir()
    found = False
    for pattern in ("LICENSE*", "COPYING*", "NOTICE*"):
        for path in source.glob(pattern):
            if path.is_file():
                shutil.copyfile(path, target / path.name)
                found = True
    if not found:
        raise SystemExit(f"Missing license: {item['Path']}")
    (target / "module.json").write_text(json.dumps({
        "path": item["Path"], "source": module["Path"],
        "version": module.get("Version", "local"),
    }, indent=2) + "\n")

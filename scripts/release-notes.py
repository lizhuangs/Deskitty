"""从正式标签之间的提交生成 GitHub Release 正文。"""

import re
import subprocess
import sys


def git(*args):
    return subprocess.check_output(["git", *args], encoding="utf-8")


def release_notes(tag):
    pattern = r"v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)"
    current = re.fullmatch(pattern, tag)
    if not current:
        raise ValueError("Expected a stable version tag")
    versions = {}
    for candidate in git("tag", "--merged", tag).splitlines():
        match = re.fullmatch(pattern, candidate)
        if match:
            versions[tuple(map(int, match.groups()))] = candidate
    older = [v for v in versions if v < tuple(map(int, current.groups()))]
    previous = versions[max(older)] if older else None
    history = f"{previous}..{tag}" if previous else tag
    groups = {"功能更新": [], "问题修复": [], "性能优化": [], "其他改进": []}
    categories = {"feat": "功能更新", "fix": "问题修复", "perf": "性能优化"}
    records = git("log", "--reverse", "--no-merges", "--format=%s%x00%b%x00", history)
    fields = records.split("\0")
    for title, body in zip(fields[::2], fields[1::2]):
        title = title.strip()
        match = re.match(r"^(\w+)(?:\([^)]*\))?!?[:：]\s*(.+)$", title)
        category, summary = match.groups() if match else ("", title)
        details = [line for line in body.strip().splitlines()
                   if not re.match(r"^[\w-]+-by:", line, re.IGNORECASE)]
        entry = "\n".join([f"- {summary}", *("  " + line for line in details)]).rstrip()
        groups[categories.get(category, "其他改进")].append(entry)
    sections = [f"## {name}\n\n" + "\n".join(items) for name, items in groups.items() if items]
    if not sections:
        sections.append("此版本没有新增的非合并提交。")
    if previous:
        sections.append(f"[完整代码变更](https://github.com/lizhuangs/Deskitty/compare/{previous}...{tag})")
    return "\n\n".join(sections)


if __name__ == "__main__":
    print(release_notes(sys.argv[1]))

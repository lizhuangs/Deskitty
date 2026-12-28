#!/usr/bin/env bash
# 为固定版本 Viva 应用 Linux 多窗口调度和托盘启动补丁。
set -euo pipefail
cd "$(dirname "$0")/.."
go_bin="${GO_BIN:-go}"
if ! command -v "$go_bin" >/dev/null && [[ -x /soft/dev/go/bin/go ]]; then
  go_bin=/soft/dev/go/bin/go
fi
export GOWORK=off
mkdir -p .build
module_dir="$("$go_bin" list -m -f '{{.Dir}}' github.com/vivaui/viva)"
if [[ -z "$module_dir" ]]; then
  "$go_bin" mod download github.com/vivaui/viva
  module_dir="$("$go_bin" list -m -f '{{.Dir}}' github.com/vivaui/viva)"
fi
python3 - "$module_dir" <<'PY'
import pathlib
import shutil
import sys

root = pathlib.Path.cwd()
source = pathlib.Path(sys.argv[1])
target = root / '.build/viva-linux'
# 每次从固定依赖重新生成，避免使用残留补丁。
if target.exists():
    target.chmod(0o755)
    for directory in target.rglob("*"):
        if directory.is_dir():
            directory.chmod(0o755)
    shutil.rmtree(target)
shutil.copytree(source, target)
path = target / 'internal/platform/linux/window_linux.go'
text = path.read_text()
old = '\t\t\tfor application.contains(state) {'
new = '''\t\t\t// Bound each window's dispatch time so continuous video frames cannot
\t\t\t// starve input on another window. Queued events wake the next pass.
\t\t\tdeadline := time.Now().Add(4 * time.Millisecond)
\t\t\tfor application.contains(state) && time.Now().Before(deadline) {'''
if text.count(old) != 1:
    raise SystemExit('Viva event loop changed; review the fairness patch')
path.chmod(0o644)
text = text.replace(old, new)
# Hide 在事件循环里异步执行，后台窗口从创建起就应保持未映射。
old = '\tapi.mapWindow(connection, win.id)'
new = '''\tif config.Class != "deskitty-tray-keeper" {
\t\tapi.mapWindow(connection, win.id)
\t}'''
if text.count(old) != 1:
    raise SystemExit('Viva X11 window mapping changed; review the tray keeper patch')
path.write_text(text.replace(old, new))
mod = (root / 'go.mod').read_text()
lines = mod.splitlines()
lines = [f'replace github.com/vivaui/viva => {target}'
         if line.startswith('replace github.com/vivaui/viva =>') else line
         for line in lines]
(root / '.build/linux.mod').write_text('\n'.join(lines) + '\n')
shutil.copyfile(root / 'go.sum', root / '.build/linux.sum')
PY
export GOFLAGS="${GOFLAGS:-} -modfile=$PWD/.build/linux.mod"
exec "$go_bin" "$@"

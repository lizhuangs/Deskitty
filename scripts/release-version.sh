#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# 按版本号选择最新正式标签；显式参数只能指定已有标签。
tag="${1:-}"
if [[ -z "$tag" ]]; then
  tag="$(git tag --sort=-version:refname | sed -nE '/^v[0-9]+\.[0-9]+\.[0-9]+$/ {p;q;}')"
else
  tag="v${tag#v}"
fi
if [[ ! "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] ||
   ! git show-ref --verify --quiet "refs/tags/$tag"; then
  echo 'No valid release tag found. Fetch release tags before packaging.' >&2
  exit 1
fi
printf '%s\n' "${tag#v}"

package app

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// 保留页面标题的可读部分，并使名称在 Windows、macOS 和 Linux 上均可保存。
func safeWallpaperTitle(title string) string {
	var name strings.Builder
	for _, r := range strings.TrimSpace(title) {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			r = '_'
		}
		// 为扩展名与去重后缀预留足够字节，避免截断 UTF-8 字符。
		if name.Len()+utf8.RuneLen(r) > 160 {
			break
		}
		name.WriteRune(r)
	}
	title = strings.Trim(name.String(), " .")
	if title == "" {
		return "wallpaper"
	}
	base, _, _ := strings.Cut(strings.ToUpper(title), ".")
	base = strings.TrimRight(base, " ")
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return "_" + title
	}
	for _, prefix := range []string{"COM", "LPT"} {
		if digit, ok := strings.CutPrefix(base, prefix); ok && utf8.RuneCountInString(digit) == 1 && strings.Contains("0123456789¹²³", digit) {
			return "_" + title
		}
	}
	return title
}

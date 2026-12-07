package app

import (
	"errors"
	"strings"
)

func desktopEntryIcon(data []byte, icon string) ([]byte, error) {
	lines := strings.Split(string(data), "\n")
	start, end := -1, len(lines)
	for i, line := range lines {
		if line == "[Desktop Entry]" {
			start = i
		} else if start >= 0 && strings.HasPrefix(line, "[") {
			end = i
			break
		}
	}
	if start < 0 {
		return nil, errors.New("desktop entry group missing")
	}
	escaped := strings.NewReplacer("\\", "\\\\", "\n", "\\n", "\r", "\\r", "\t", "\\t").Replace(icon)
	for i := start + 1; i < end; i++ {
		if strings.HasPrefix(lines[i], "Icon=") {
			lines[i] = "Icon=" + escaped
			return []byte(strings.Join(lines, "\n")), nil
		}
	}
	lines[start] += "\nIcon=" + escaped
	return []byte(strings.Join(lines, "\n")), nil
}

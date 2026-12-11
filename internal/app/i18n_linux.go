package app

import (
	"os"
	"strings"
)

func systemLanguages() []string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if locale := os.Getenv(key); locale != "" {
			if locale == "C" || locale == "POSIX" {
				return nil
			}
			return append(strings.Split(os.Getenv("LANGUAGE"), ":"), locale)
		}
	}
	return strings.Split(os.Getenv("LANGUAGE"), ":")
}

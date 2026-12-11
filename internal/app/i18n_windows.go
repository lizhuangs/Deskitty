package app

import "golang.org/x/sys/windows"

func systemLanguages() []string {
	names, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return names
}

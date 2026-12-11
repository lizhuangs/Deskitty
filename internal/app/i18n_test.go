package app

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestLanguageMatching(t *testing.T) {
	for input, want := range map[string]string{
		"en_GB.UTF-8": "en", "zh-Hant-CN": "zh-Hant", "zh-Hans-TW": "zh-Hans",
		"zh_HK.UTF-8": "zh-Hant", "zh-MO": "zh-Hant", "zh-SG": "zh-Hans",
		"ja_JP.UTF-8": "ja", "ko-KR": "ko", "C": "", "fr": "", "": "",
	} {
		if got := matchLanguage(input); got != want {
			t.Errorf("matchLanguage(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestInterfaceLanguages(t *testing.T) {
	old := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(old) })
	for tag, want := range map[string]string{
		"en": "System default", "zh-Hans": "跟随系统", "zh-Hant": "跟隨系統",
		"ja": "システム設定に従う", "ko": "시스템 설정 따르기", "de-DE": "System default",
	} {
		setLanguage(tag)
		if got := languageName(""); got != want {
			t.Errorf("%s system choice = %q, want %q", tag, got, want)
		}
	}
}

func TestSystemLanguageChoice(t *testing.T) {
	old := activeLanguage.Load()
	t.Cleanup(func() { activeLanguage.Store(old) })
	want := "en"
	for _, candidate := range systemLanguages() {
		if tag := matchLanguage(candidate); tag != "" {
			want = tag
			break
		}
	}
	setLanguage("")
	if got := languageChoices[1+activeLanguage.Load()]; got != want {
		t.Errorf("system language = %q, want %q", got, want)
	}
	for tag, name := range map[string]string{"zh-Hans": "简体中文", "en": "English", "zh-Hant": "繁體中文", "ja": "日本語", "ko": "한국어"} {
		if got := languageName(tag); got != name {
			t.Errorf("languageName(%q) = %q, want %q", tag, got, name)
		}
	}
}

func TestTranslationCatalog(t *testing.T) {
	format := regexp.MustCompile(`%[-+.0-9]*[a-zA-Z%]`)
	for key, values := range translations {
		want := format.FindAllString(key, -1)
		for _, value := range values {
			if strings.TrimSpace(value) == "" {
				t.Errorf("missing translation for %q", key)
			}
			if got := format.FindAllString(value, -1); !slices.Equal(got, want) {
				t.Errorf("format mismatch: %q translated to %q", key, value)
			}
		}
	}
}

func TestLanguagePreferencePersists(t *testing.T) {
	dir := t.TempDir()
	lib, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.UpdatePreferences(func(s *appSettings) { s.Language = "ko" }); err != nil {
		t.Fatal(err)
	}
	reopened, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Settings().Language; got != "ko" {
		t.Fatalf("language after reopening = %q", got)
	}
}

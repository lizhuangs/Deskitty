package app

import (
	"strings"
	"sync/atomic"
)

// 空值表示跟随系统。简体中文使用源文案，其后各项依次对应译文数组的列。
var languageChoices = []string{"", "zh-Hans", "en", "zh-Hant", "ja", "ko"}
var activeLanguage atomic.Int32
var translations = map[string][4]string{
	"跟随系统":     {"System default", "跟隨系統", "システム設定に従う", "시스템 설정 따르기"},
	"读取素材库失败：": {"Could not read library: ", "無法讀取素材庫：", "ライブラリを読み込めません：", "라이브러리를 읽을 수 없습니다: "},
	"读取收藏失败：":  {"Could not read favorites: ", "無法讀取收藏：", "お気に入りを読み込めません：", "즐겨찾기를 읽을 수 없습니다: "},
}

// 各功能模块在启动时注册译文，运行期间只读。
func registerTranslations(entries map[string][4]string) {
	for key, values := range entries {
		translations[key] = values
	}
}

func languageName(tag string) string {
	switch tag {
	case "zh-Hans":
		return "简体中文"
	case "en":
		return "English"
	case "zh-Hant":
		return "繁體中文"
	case "ja":
		return "日本語"
	case "ko":
		return "한국어"
	default:
		return tr("跟随系统")
	}
}

func matchLanguage(raw string) string {
	raw, _, _ = strings.Cut(strings.TrimSpace(raw), ".")
	raw, _, _ = strings.Cut(raw, "@")
	parts := strings.Split(strings.ToLower(strings.ReplaceAll(raw, "_", "-")), "-")
	switch parts[0] {
	case "en", "ja", "ko":
		return parts[0]
	case "zh":
		for _, part := range parts[1:] {
			switch part {
			case "hant":
				return "zh-Hant"
			case "hans":
				return "zh-Hans"
			case "tw", "hk", "mo":
				return "zh-Hant"
			}
		}
		return "zh-Hans"
	}
	return ""
}

func setLanguage(preference string) {
	tag := matchLanguage(preference)
	if preference == "" {
		for _, candidate := range systemLanguages() {
			if tag = matchLanguage(candidate); tag != "" {
				break
			}
		}
	}
	if tag == "" {
		tag = "en"
	}
	for i, choice := range languageChoices[1:] {
		if choice == tag {
			activeLanguage.Store(int32(i))
			return
		}
	}
}

func tr(source string) string {
	index := activeLanguage.Load()
	if index > 0 {
		if values, ok := translations[source]; ok {
			return values[index-1]
		}
	}
	return source
}

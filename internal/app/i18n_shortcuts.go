package app

func init() {
	registerTranslations(map[string][4]string{
		"快捷键":   {"Shortcuts", "快速鍵", "ショートカット", "단축키"},
		"详情页返回": {"Back from details", "從詳情頁返回", "詳細から戻る", "상세 화면에서 뒤로"},
		"快捷键已被占用，请换一个。":                                    {"Shortcut already in use. Try another.", "快速鍵已被使用，請換一個。", "使用中のショートカットです。別のキーを選んでください。", "이미 사용 중인 단축키입니다. 다른 키를 선택하세요."},
		"点击快捷键进行修改。":                                       {"Click a shortcut to change it.", "點擊快速鍵進行修改。", "変更するショートカットをクリックしてください。", "변경할 단축키를 클릭하세요."},
		"请按 Esc、F1–F12，或 Ctrl / Ctrl+Shift 加字母、数字或 Enter。": {"Press Esc, F1–F12, or Ctrl / Ctrl+Shift with a letter, number or Enter.", "請按 Esc、F1–F12，或 Ctrl / Ctrl+Shift 加字母、數字或 Enter。", "Esc、F1–F12、または Ctrl / Ctrl+Shift と英字・数字・Enter のいずれかを押してください。", "Esc, F1–F12 또는 Ctrl / Ctrl+Shift와 함께 영문자, 숫자 또는 Enter를 누르세요."},
		"恢复默认快捷键":                                          {"Reset shortcuts", "還原預設快速鍵", "初期設定に戻す", "기본 단축키 복원"},
	})
}

package app

func init() {
	registerTranslations(map[string][4]string{
		"快捷键":   {"Shortcuts", "快速鍵", "ショートカット", "단축키"},
		"详情页返回": {"Back from details", "從詳情頁返回", "詳細から戻る", "상세 화면에서 뒤로"},
		"快捷键已被占用，请换一个。": {"Shortcut already in use. Try another.", "快速鍵已被使用，請換一個。", "使用中のショートカットです。別のキーを選んでください。", "이미 사용 중인 단축키입니다. 다른 키를 선택하세요."},
		"未绑定": {"Unassigned", "未綁定", "未割り当て", "미지정"},
		"点击快捷键后，按新组合修改，按 Backspace 或 Del 清除。":              {"Click to edit. Press Backspace or Del to clear.", "點擊快速鍵後，按新組合修改，按 Backspace 或 Del 清除。", "クリックで変更、Backspace または Del で解除。", "클릭하여 변경하고 Backspace 또는 Del로 해제하세요."},
		"按 Backspace 或 Del 清除当前快捷键。":                       {"Press Backspace or Del to clear this shortcut.", "按 Backspace 或 Del 清除目前的快速鍵。", "Backspace または Del でこのショートカットを解除します。", "Backspace 또는 Del을 눌러 이 단축키를 해제하세요."},
		"请按 Esc、F1–F12，或 Ctrl / Ctrl+Shift 加字母、数字或 Enter。": {"Press Esc, F1–F12, or Ctrl / Ctrl+Shift with a letter, number or Enter.", "請按 Esc、F1–F12，或 Ctrl / Ctrl+Shift 加字母、數字或 Enter。", "Esc、F1–F12、または Ctrl / Ctrl+Shift と英字・数字・Enter のいずれかを押してください。", "Esc, F1–F12 또는 Ctrl / Ctrl+Shift와 함께 영문자, 숫자 또는 Enter를 누르세요."},
		"恢复默认快捷键": {"Reset shortcuts", "還原預設快速鍵", "初期設定に戻す", "기본 단축키 복원"},
	})
}

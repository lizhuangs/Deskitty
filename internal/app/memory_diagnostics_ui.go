package app

import "github.com/vivaui/viva/ui"

func memoryDiagnosticsSettings(c ui.C, enabled *bool, message *string) {
	ui.Column(c).FillWidth().Pad(12).Gap(8).Radius(8).Background(c.Theme().Card).Children(func() {
		ui.Text(c, "内存诊断")
		ui.Checkbox(c, enabled, "记录内存诊断日志")
		ui.Wrap(c, "默认开启，开关保存后立即生效，并在下次启动时保留。").Muted()
		path := memoryDiagnosticsLocation()
		if path == "" {
			path = "日志位置不可用"
		}
		ui.Wrap(c, "日志位置："+path).FillWidth()
		ui.Wrap(c, "同时保留一份 .previous 轮转日志，总大小约不超过 2 MB。").Muted()
		if ui.Button(c, "清除诊断日志").Clicked() {
			if err := clearMemoryDiagnostics(); err != nil {
				*message = "清除失败：" + err.Error()
			} else {
				*message = "诊断日志已清除；诊断开启时会继续生成。"
			}
		}
	})
}

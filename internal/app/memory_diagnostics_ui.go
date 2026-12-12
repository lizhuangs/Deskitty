package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/vivaui/viva/ui"
)

func memoryDiagnosticsSettings(c ui.C, enabled *bool, message *string, post func(func()) bool) {
	ui.Column(c).FillWidth().Pad(12).Gap(8).Radius(8).Background(c.Theme().Card).Children(func() {
		ui.Text(c, tr("内存诊断"))
		ui.Checkbox(c, enabled, tr("记录内存诊断日志"))
		path := memoryDiagnosticsLocation()
		if path == "" {
			ui.Wrap(c, tr("日志位置不可用")).Muted()
		} else {
			ui.Wrap(c, tr("日志位置：")+path).FillWidth()
		}
		ui.Wrap(c, tr("每15秒记录一次，单日志最大1M，最多保留30个日志文件。")).Muted()
		ui.Row(c).Gap(8).Children(func() {
			if ui.Button(c, tr("打开日志目录")).Disabled(path == "").Clicked() {
				if err := openDiagnosticsDirectory(filepath.Dir(path)); err != nil {
					*message = tr("打开日志目录失败：") + err.Error()
				} else {
					*message = ""
				}
			}
			if ui.Button(c, tr("清除诊断日志")).Clicked() {
				go func() {
					err := clearMemoryDiagnostics()
					post(func() {
						if err != nil {
							*message = tr("清除失败：") + err.Error()
						} else {
							*message = tr("诊断日志已清除；诊断开启时会继续生成。")
						}
					})
				}()
			}
		})
	})
}

func openDiagnosticsDirectory(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	opener := "xdg-open"
	switch runtime.GOOS {
	case "windows":
		opener = "explorer.exe"
	case "darwin":
		opener = "open"
	}
	cmd := exec.Command(opener, dir)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

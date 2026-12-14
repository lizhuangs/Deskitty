package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/version"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

const releaseAPI = "https://api.github.com/repos/lizhuangs/Deskitty/releases/latest"
const releasesURL = "https://github.com/lizhuangs/Deskitty/releases"
const installerName = "Deskitty-Setup-x64.exe"

var releaseNumber = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type releaseAsset struct {
	Name, Digest string
	Size         int64
	URL          string `json:"browser_download_url"`
}
type releaseUpdate struct {
	tag, notes   string
	message      string
	busy         bool
	asset        releaseAsset
	downloadPage string
	progress     downloadProgress
}

func installerMessage(tag string) string {
	if runtime.GOOS == "linux" {
		return fmt.Sprintf(tr("发现新版本 %s。授权安装成功后将自动重启 Deskitty。"), tag)
	}
	return fmt.Sprintf(tr("发现新版本 %s。确认安装后将关闭 Deskitty 并覆盖当前版本。"), tag)
}

func (t *desktopTray) installerStarted() {
	if runtime.GOOS == "linux" {
		// DEB 已安装到固定路径，旧进程可能来自其他目录或已被替换。
		t.restartPath = "/usr/bin/deskitty"
	}
	t.gallery.application.Quit()
}

func (t *desktopTray) about(c ui.C) {
	if t.showReleaseNotes && t.update.tag != "" {
		ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf(tr("%s 更新说明"), t.update.tag)).Bold().Grow(1)
			if ui.Button(c, tr("返回关于")).Ghost().Clicked() {
				t.showReleaseNotes = false
			}
		})
		ui.Scroll(c).Grow(1).FillWidth().AlwaysScrollbars().ScrollbarSize(workspaceScrollbarWidth).ScrollbarLabels(tr("更新说明滚动条"), "").Children(func() {
			ui.Column(c).FillWidth().Pad(8).Gap(8).Children(func() { t.releaseNotes(c) })
		})
		return
	}
	ui.Spacer(c).Grow(1)
	ui.Column(c).FillWidth().Items(ui.Center).Gap(4).Children(func() {
		size := float32(76)
		if c.Bounds().Height < 500 {
			size = 44
		}
		ui.Image(c, logoArt(t.logo).bitmap).Size(size, size)
		ui.Text(c, "Deskitty").FontSize(24).Bold()
		ui.Text(c, tr("把桌面最暖的一角留给你。")).Muted()
		ui.Text(c, tr("作者：很拽的土豆")).FontSize(13)
		ui.Text(c, tr("联系邮箱：le.z@foxmail.com")).FontSize(13).Muted()
		ui.Row(c).FillWidth().Center().Gap(8).Children(func() {
			const projectURL = "https://github.com/lizhuangs/Deskitty"
			t.aboutLink(c, tr("项目首页"), projectURL)
			t.aboutLink(c, tr("下载地址"), projectURL+"/releases")
		})
	})
	ui.Spacer(c).Grow(1)
	var install, check bool
	ui.Row(c).FillWidth().Items(ui.Center).Gap(8).Pad(12).Radius(12).Background(c.Theme().Card).Border(1, c.Theme().Border).Children(func() {
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, tr("版本 ")+t.version).Bold()
			if t.update.message != "" {
				ui.Wrap(c, t.update.message).Muted()
			}
			if t.update.downloadPage != "" && t.update.asset.URL == "" {
				check = ui.Button(c, tr("检查更新")).Ghost().Disabled(t.update.busy).Clicked()
			}
		})
		ui.Column(c).Items(ui.Center).Gap(4).Children(func() {
			if t.update.tag != "" {
				if t.update.notes == "" {
					t.aboutLink(c, tr("更新说明"), releasesURL+"/tag/"+t.update.tag)
				} else if ui.Button(c, tr("更新说明")).Ghost().Clicked() {
					t.showReleaseNotes = true
				}
			}
			switch {
			case t.update.asset.URL != "":
				install = ui.Button(c, tr("下载并安装更新")).Disabled(t.update.busy).Clicked()
				if !t.update.busy && t.update.progress.total > 0 {
					t.aboutLink(c, tr("点击下载"), t.update.asset.URL)
				}
			case t.update.downloadPage != "":
				t.aboutLink(c, tr("点击下载"), t.update.downloadPage)
			default:
				check = ui.Button(c, tr("检查更新")).Secondary().Disabled(t.update.busy).Clicked()
			}
		})
	})
	if check {
		t.checkRelease()
	}
	if p := t.update.progress; p.total > 0 {
		ui.Progress(c, float32(p.bytes)/float32(p.total)).FillWidth()
		ui.Text(c, fmt.Sprintf("%.1f%%　%.2f / %.2f MiB　%.1f KiB/s", 100*float64(p.bytes)/float64(p.total), float64(p.bytes)/(1<<20), float64(p.total)/(1<<20), p.speed/1024))
	}
	if install {
		asset := t.update.asset
		t.update.busy = true
		t.update.message = tr("正在连接下载服务器…")
		t.update.progress = downloadProgress{total: asset.Size}
		proxy := t.updateProxy()
		go func() {
			client, err := updateHTTPClient(proxy, 0)
			var path string
			if err == nil {
				defer client.CloseIdleConnections()
				path, err = downloadInstaller(client, asset, func(p downloadProgress) {
					t.gallery.application.Post(func() { t.update.progress = p; t.update.message = p.message; t.settingsWake.Invalidate() })
				})
			}
			if err == nil {
				if runtime.GOOS == "linux" {
					t.gallery.application.Post(func() {
						t.update.message = tr("请在系统提示中授权安装更新。")
						t.settingsWake.Invalidate()
					})
				}
				err = startInstaller(path)
				if err == nil {
					t.gallery.application.Post(t.installerStarted)
					return
				}
				if runtime.GOOS != "linux" {
					err = fmt.Errorf(tr("启动更新助手失败：%w"), err)
					os.RemoveAll(filepath.Dir(path))
				}
			}
			t.gallery.application.Post(func() {
				t.update.busy = false
				t.update.message = tr("更新失败：") + err.Error()
				t.update.progress.speed = 0
				t.settingsWake.Invalidate()
			})
		}()
	}
	ui.Spacer(c).Grow(0.6)
	t.logoPicker(c)
}

var releaseNotesLink = regexp.MustCompile(`^\[([^\]]+)\]\((https?://[^\s]+)\)$`)

func (t *desktopTray) releaseNotes(c ui.C) {
	lines := strings.Split(strings.ReplaceAll(t.update.notes, "\r\n", "\n"), "\n")
	start := 0
	flush := func(end int) {
		if start < end {
			ui.Wrap(c, strings.Join(lines[start:end], "\n")).FillWidth()
		}
	}
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		title := strings.TrimLeft(line, "#")
		switch {
		case line == "":
			flush(i)
		case len(line)-len(title) >= 1 && len(line)-len(title) <= 6 && strings.HasPrefix(title, " "):
			flush(i)
			ui.Wrap(c, strings.TrimSpace(title)).FillWidth()
		default:
			match := releaseNotesLink.FindStringSubmatch(line)
			if match == nil {
				continue
			}
			target, err := url.Parse(match[2])
			if err != nil || target.Hostname() == "" || target.User != nil {
				continue
			}
			flush(i)
			t.aboutLink(c, match[1], target.String())
		}
		start = i + 1
	}
	flush(len(lines))
}

func (t *desktopTray) aboutLink(c ui.C, label, target string) {
	if ui.Button(c, label).Ghost().PadY(0).Color(c.Theme().Primary).Clicked() {
		if err := app.OpenURL(target); err != nil {
			t.update.message = tr("无法打开链接：") + err.Error()
			t.settingsWake.Invalidate()
		}
	}
}

func (t *desktopTray) checkRelease() {
	if t.update.busy {
		return
	}
	t.update = releaseUpdate{busy: true, message: tr("正在检查最新版本…")}
	proxy := t.updateProxy()
	go func() {
		client, err := updateHTTPClient(proxy, 20*time.Second)
		var result releaseUpdate
		if err != nil {
			result.message = err.Error()
		} else {
			defer client.CloseIdleConnections()
			result = latestRelease(client, t.version)
		}
		t.gallery.application.Post(func() { t.update = result; t.settingsWake.Invalidate() })
	}()
}

func latestRelease(client *http.Client, current string) releaseUpdate {
	failed := releaseUpdate{message: tr("无法获取 GitHub 正式版本，请稍后重试。")}
	resp, err := client.Get(releaseAPI)
	if err != nil {
		var op *net.OpError
		if errors.As(err, &op) && op.Op == "proxyconnect" {
			return releaseUpdate{message: tr("无法连接代理，请检查代理是否已开启。")}
		}
		return releaseUpdate{message: tr("版本检查失败：") + networkCause(err).Error()}
	}
	defer resp.Body.Close()
	var info struct {
		Tag    string `json:"tag_name"`
		Assets []releaseAsset
		Body   string
	}
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		// 从公开发布页的重定向读取版本，无需 API 配额。
		web := *client
		web.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		page, err := web.Head(releasesURL + "/latest")
		if err == nil {
			defer page.Body.Close()
			location, err := page.Location()
			if err == nil && page.StatusCode >= 300 && page.StatusCode < 400 {
				if tag, ok := strings.CutPrefix(location.String(), releasesURL+"/tag/v"); ok && releaseNumber.MatchString(tag) {
					info.Tag = "v" + tag
				}
			}
		}
		if info.Tag == "" {
			return releaseUpdate{message: fmt.Sprintf(tr("版本检查失败：HTTP %d"), resp.StatusCode)}
		}
	} else if resp.StatusCode != 200 {
		return releaseUpdate{message: fmt.Sprintf(tr("版本检查失败：HTTP %d"), resp.StatusCode)}
	} else if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&info); err != nil {
		return releaseUpdate{message: tr("版本信息解析失败：") + err.Error()}
	}
	latest := strings.TrimPrefix(info.Tag, "v")
	if !releaseNumber.MatchString(latest) {
		return failed
	}
	result := releaseUpdate{tag: info.Tag, notes: strings.TrimSpace(info.Body)}
	if result.notes == "" && resp.StatusCode == http.StatusOK {
		result.notes = tr("此版本暂未提供更新说明。")
	}
	if !releaseNumber.MatchString(current) {
		result.message = fmt.Sprintf(tr("当前为开发版本，最新正式版本为 %s"), info.Tag)
		return result
	}
	if version.Compare("go"+current, "go"+latest) >= 0 {
		result.message = tr("当前已是最新版本。")
		return result
	}
	result.message = fmt.Sprintf(tr("发现新版本 %s，可前往 GitHub Releases 下载。"), info.Tag)
	result.downloadPage = releasesURL + "/tag/" + info.Tag
	for _, asset := range info.Assets {
		if asset.URL != releasesURL+"/download/"+info.Tag+"/"+asset.Name || !matchesInstaller(asset.Name, latest) {
			continue
		}
		if _, valid := asset.installerDigest(); !valid {
			continue
		}
		result.asset = asset
		result.message = installerMessage(info.Tag)
		break
	}
	return result
}

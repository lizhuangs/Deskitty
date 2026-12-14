package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxDownloadRetries = 10

func (t *desktopTray) updateProxy() string {
	if t.gallery != nil && t.gallery.library != nil {
		settings := t.gallery.library.Settings()
		if !settings.UpdateProxyDisabled {
			return settings.UpdateProxy
		}
	}
	return ""
}

func parseUpdateProxy(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5") {
		return nil, errors.New(tr("请输入 HTTP、HTTPS 或 SOCKS5 代理地址，不支持账号、密码或路径"))
	}
	return u, nil
}

func updateHTTPClient(proxy string, timeout time.Duration) (*http.Client, error) {
	u, err := parseUpdateProxy(proxy)
	if err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if u != nil {
		transport.Proxy = http.ProxyURL(u)
	}
	transport.ResponseHeaderTimeout = 30 * time.Second
	return &http.Client{Transport: transport, Timeout: timeout}, nil
}

// 重定向后的下载链接可能携带签名，只展示底层网络错误。
func networkCause(err error) error {
	var u *url.Error
	if errors.As(err, &u) {
		return u.Err
	}
	return err
}

type downloadProgress struct {
	bytes, total int64
	speed        float64
	message      string
}

func (asset releaseAsset) installerDigest() ([]byte, bool) {
	digest, decodeErr := hex.DecodeString(strings.TrimPrefix(asset.Digest, "sha256:"))
	return digest, decodeErr == nil && len(digest) == sha256.Size && asset.Size > 0 && asset.Size <= 512<<20
}

func downloadInstaller(client *http.Client, asset releaseAsset, report func(downloadProgress)) (path string, err error) {
	digest, valid := asset.installerDigest()
	if !valid {
		return "", errors.New(tr("安装包大小或 SHA-256 元数据无效"))
	}
	dir, err := os.MkdirTemp("", "deskitty-update-")
	if err != nil {
		return "", fmt.Errorf(tr("创建下载目录失败：%w"), err)
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	name := installerName
	if strings.HasSuffix(asset.Name, ".deb") {
		name = filepath.Base(asset.Name)
	}
	path = filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := f.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	p := downloadProgress{total: asset.Size}
	for attempt := 0; ; attempt++ {
		retry, err := transferInstaller(client, asset, f, &p, report)
		if err == nil {
			break
		}
		if !retry || attempt == maxDownloadRetries {
			return "", fmt.Errorf(tr("下载失败（第 %d 次尝试）：%w"), attempt+1, err)
		}
		delay := time.Duration(5+rand.IntN(6)) * time.Second
		p.speed = 0
		p.message = fmt.Sprintf(tr("%v。%d 秒后重试（%d/%d）"), err, int(delay.Seconds()), attempt+1, maxDownloadRetries)
		report(p)
		time.Sleep(delay)
	}
	p.message = tr("正在校验安装包…")
	p.speed = 0
	report(p)
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	hash := sha256.New()
	if _, err = io.Copy(hash, f); err != nil {
		return "", fmt.Errorf(tr("读取安装包失败：%w"), err)
	}
	if hex.EncodeToString(hash.Sum(nil)) != hex.EncodeToString(digest) {
		return "", errors.New(tr("安装包 SHA-256 校验失败，请重新下载"))
	}
	return path, nil
}

func transferInstaller(client *http.Client, asset releaseAsset, f *os.File, p *downloadProgress, report func(downloadProgress)) (bool, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return false, err
	}
	if p.bytes > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", p.bytes))
	}
	req.Header.Set("Accept-Encoding", "identity")
	timer := time.AfterFunc(45*time.Second, cancel)
	defer timer.Stop()
	resp, err := client.Do(req)
	if err != nil {
		return true, downloadNetworkError(ctx, err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		if p.bytes > 0 {
			if err := f.Truncate(0); err != nil {
				return false, err
			}
			if _, err := f.Seek(0, io.SeekStart); err != nil {
				return false, err
			}
			p.bytes = 0
		}
	case http.StatusPartialContent:
		want := fmt.Sprintf("bytes %d-%d/%d", p.bytes, p.total-1, p.total)
		if resp.Header.Get("Content-Range") != want {
			return false, errors.New(tr("服务器返回的续传范围无效"))
		}
	default:
		status := resp.StatusCode
		return status == 408 || status == 429 || status >= 500, fmt.Errorf(tr("下载服务器返回 HTTP %d"), status)
	}
	p.message = tr("正在下载安装包…")
	p.speed = 0
	report(*p)
	since, last := time.Now(), p.bytes
	buf := make([]byte, 64*1024)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			timer.Reset(45 * time.Second)
			if p.bytes+int64(n) > p.total {
				return false, errors.New(tr("安装包超过发布版本标注的大小"))
			}
			if _, err := f.Write(buf[:n]); err != nil {
				return false, fmt.Errorf(tr("写入安装包失败：%w"), err)
			}
			p.bytes += int64(n)
			if elapsed := time.Since(since); elapsed >= 300*time.Millisecond || p.bytes == p.total {
				p.speed = float64(p.bytes-last) / elapsed.Seconds()
				report(*p)
				since, last = time.Now(), p.bytes
			}
		}
		if readErr != nil {
			if readErr == io.EOF && p.bytes == p.total {
				return false, nil
			}
			if readErr == io.EOF || readErr == io.ErrUnexpectedEOF {
				return true, errors.New(tr("连接提前关闭，安装包尚未下载完整"))
			}
			return true, downloadNetworkError(ctx, readErr)
		}
	}
}

func downloadNetworkError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return errors.New(tr("下载连接连续 45 秒未收到数据"))
	}
	return networkCause(err)
}

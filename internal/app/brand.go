package app

import (
	"bytes"
	"embed"
	"encoding/binary"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"sync"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

//go:embed brandicons/*.ico
var brandFiles embed.FS

const defaultLogo = "02"

var logoIDs = []string{"01", "02", "02-A", "02-B", "02-C", "02-D", "03", "04", "05", "06", "07", "08", "09", "10"}
var logoNames = map[string]string{
	"01": "猫耳窗", "02": "橘猫午睡", "02-A": "午睡猫 · 薄荷绿", "02-B": "午睡猫 · 雾蓝",
	"02-C": "午睡猫 · 丁香紫", "02-D": "午睡猫 · 奶咖棕", "03": "折页 D", "04": "月牙猫",
	"05": "风景来信", "06": "一扇晴光", "07": "山间纸飞机", "08": "爪印相册", "09": "潮汐之窗", "10": "日光沙漏",
}

func knownLogo(id string) string {
	if _, ok := logoNames[id]; ok {
		return id
	}
	return defaultLogo
}

type brandArt struct {
	bitmap gfx.Bitmap
	tray   app.StatusIcon
	window app.WindowIcon
	png    []byte
}

var brandCache sync.Map

func logoArt(id string) brandArt {
	id = knownLogo(id)
	if art, ok := brandCache.Load(id); ok {
		return art.(brandArt)
	}
	data, err := brandFiles.ReadFile("brandicons/" + id + ".ico")
	if err != nil {
		panic(err)
	}
	// 内置 ICO 的每个尺寸都是独立 PNG，界面和托盘共用同一份图稿。
	var art brandArt
	for i := 0; i < int(binary.LittleEndian.Uint16(data[4:6])); i++ {
		entry := data[6+i*16 : 6+(i+1)*16]
		if entry[0] != 32 && entry[0] != 0 {
			continue
		}
		offset := binary.LittleEndian.Uint32(entry[12:])
		im, err := png.Decode(bytes.NewReader(data[offset:]))
		if err != nil {
			panic(err)
		}
		if entry[0] == 0 {
			art.png = data[offset : offset+binary.LittleEndian.Uint32(entry[8:])]
			art.bitmap = bitmapFromImage(im, 256)
			pixels := image.NewNRGBA(im.Bounds())
			draw.Draw(pixels, pixels.Bounds(), im, im.Bounds().Min, draw.Src)
			art.window = app.WindowIcon{Size: 256, RGBA: pixels.Pix}
		} else {
			rgba := image.NewNRGBA(im.Bounds())
			draw.Draw(rgba, rgba.Bounds(), im, im.Bounds().Min, draw.Src)
			art.tray = app.StatusIcon{Size: 32, RGBA: rgba.Pix}
		}
	}
	brandCache.Store(id, art)
	return art
}

func (t *desktopTray) logoPicker(c ui.C) {
	if t.logoMessage != "" {
		ui.Wrap(c, t.logoMessage)
	}
	t.logoChoice = knownLogo(t.logo)
	ui.Row(c).FillWidth().Items(ui.Center).Gap(12).Children(func() {
		ui.Text(c, tr("应用图标"))
		ui.Select(c, &t.logoChoice, logoIDs, func(id string) string { return tr(logoNames[id]) }).Grow(1).Label(tr("应用图标"))
	})
	if t.logoChoice != knownLogo(t.logo) {
		if err := t.selectLogo(t.logoChoice); err != nil {
			t.logoMessage = tr("图标切换失败：") + err.Error()
		} else {
			t.logoMessage = ""
		}
		t.settingsWake.Invalidate()
	}
}

func (t *desktopTray) selectLogo(id string) error {
	if t.gallery == nil || t.gallery.library == nil {
		return errors.New(tr("设置存储不可用"))
	}
	old := knownLogo(t.logo)
	if err := t.applyLogo(id); err != nil {
		return errors.Join(err, t.applyLogo(old))
	}
	if err := t.gallery.library.UpdatePreferences(func(s *appSettings) { s.Logo = id }); err != nil {
		return errors.Join(err, t.applyLogo(old))
	}
	t.logo = id
	return nil
}

func (t *desktopTray) applyLogo(id string) error {
	icon := runningWindowIcon(id)
	if icon.Size != 0 {
		for _, window := range []*app.Window{t.main, t.settings, t.gallery.preview} {
			if window != nil && !window.Closed() {
				if err := window.SetIcon(icon); err != nil {
					return err
				}
			}
		}
	}
	if t.item != nil {
		if err := t.item.SetIcon(logoArt(id).tray); err != nil {
			return err
		}
	}
	return syncDesktopLogo(id)
}

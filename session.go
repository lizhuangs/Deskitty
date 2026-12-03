package main

var version = "0.2.1-dev"

func (g *gallery) stopDynamicWallpaper() {
	g.dynamic.close()
	g.dynamic = nil
	g.active = ""
	g.status = "已停止动态壁纸。"
}

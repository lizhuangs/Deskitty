package app

func (g *gallery) stopDynamicWallpaper() {
	previous := g.dynamic
	g.dynamic = nil
	g.active = ""
	previous.close()
	g.status = tr("已停止动态壁纸。")
}

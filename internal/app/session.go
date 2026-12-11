package app

func (g *gallery) stopDynamicWallpaper() {
	g.dynamic.close()
	g.dynamic = nil
	g.active = ""
	g.status = tr("已停止动态壁纸。")
}

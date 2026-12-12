package app

var retiringDesktopVideos videoRetirement

func (g *gallery) openDesktopAsync(path string, ready func(*desktopVideo, error)) {
	ready(openDesktopVideo(g.application, path))
}

func (g *gallery) prepareDesktopVideoSwitch(open func()) {
	// 先释放旧解码器和窗口渲染资源，避免新旧设备、纹理同时驻留。
	if g.dynamic != nil {
		previous := g.dynamic
		g.dynamic = nil
		g.active = ""
		previous.close()
	}
	// 也等待刚切到静态壁纸、但 WM_CLOSE 尚未处理的旧窗口。
	retiringDesktopVideos.whenIdle(func() {
		// 退出原生销毁回调后再创建窗口，避免重入 DestroyWindow。
		g.application.Post(func() {
			if !g.stopped {
				open()
			}
		})
	})
}

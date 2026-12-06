//go:build !windows

package app

const desktopPreviewLabel = "预览"

func (g *gallery) previewOnDesktop(item OnlineItem) {
	g.requestOnlinePreview(item)
}

func (g *gallery) previewLocalOnDesktop(p picture) {
	if p.path == "" || g.stopped {
		return
	}
	open := g.previewImage
	if p.isVideo {
		open = g.previewVideo
	}
	if open != nil {
		open(p.path)
	}
}

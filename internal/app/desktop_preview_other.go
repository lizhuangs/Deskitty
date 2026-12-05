//go:build !windows

package app

const desktopPreviewLabel = "预览"

func (g *gallery) previewOnDesktop(item OnlineItem) {
	g.requestOnlinePreview(item)
}

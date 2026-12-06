//go:build !windows

package app

import "testing"

func TestLocalDesktopPreviewUsesPlatformMediaViewer(t *testing.T) {
	var images, videos []string
	g := gallery{previewImage: func(path string) { images = append(images, path) }, previewVideo: func(path string) { videos = append(videos, path) }}
	g.previewLocalOnDesktop(picture{path: "scene.png"})
	g.previewLocalOnDesktop(picture{path: "clip.mp4", isVideo: true})
	g.previewLocalOnDesktop(picture{})
	g.stopped = true
	g.previewLocalOnDesktop(picture{path: "after-stop.png"})
	if len(images) != 1 || images[0] != "scene.png" || len(videos) != 1 || videos[0] != "clip.mp4" || g.intent != 0 {
		t.Fatalf("unexpected media previews: images=%v videos=%v intent=%v", images, videos, g.intent)
	}
}

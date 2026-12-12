package app

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/vivaui/viva/ui/video"
)

func TestLinuxVideoPreviewLifecycle(t *testing.T) {
	path := testVideo(t)
	for _, cancel := range []bool{false, true} {
		queue := make(chan func(), 4)
		task := newPreviewTask(nil)
		task.uiPost = func(fn func()) { queue <- fn }
		opened := false
		task.loadPlayer(path, func(player *video.Player, cleanup func(), err error) {
			if err != nil {
				t.Fatal(err)
			}
			opened = player != nil
			if task.loaded(cleanup) {
				player.Play()
				task.close()
			}
		})
		if cancel {
			task.close()
		}
		timeout := time.After(12 * time.Second)
	wait:
		for {
			select {
			case fn := <-queue:
				fn()
			case <-task.done:
				break wait
			case <-timeout:
				t.Fatal("decoder did not retire")
			}
		}
		if opened == cancel {
			t.Fatal("unexpected player state")
		}
	}
}

func testVideo(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "测试 clip.mp4")
	cmd := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i",
		"color=c=red:s=160x90:r=30:d=2", "-c:v", "libx264", "-pix_fmt", "yuv420p", path)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create video: %v: %s", err, output)
	}
	return path
}

func TestLinuxVideoDecodeAndSeek(t *testing.T) {
	d, err := newFFmpegDecoder(testVideo(t), 320)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Rewind(); err != nil {
		t.Fatal(err)
	}
	frame, err := d.Next()
	if err != nil {
		t.Fatal(err)
	}
	if frame.Width != 160 || frame.Height != 90 || len(frame.Pix) != 160*90*4 {
		t.Fatalf("unexpected decoded dimensions: %dx%d", frame.Width, frame.Height)
	}
	if frame.Pix[2] < 200 || frame.Pix[0] > 30 {
		t.Fatal("expected red BGRA frame")
	}
	if d.Duration() < 1900*time.Millisecond {
		t.Fatalf("duration: %v", d.Duration())
	}
	landed, err := d.Seek(time.Second)
	if err != nil || landed != time.Second {
		t.Fatalf("seek: %v %v", landed, err)
	}
	if _, err := d.Next(); err != nil {
		t.Fatal(err)
	}
}

func TestLinuxVideoThumbnail(t *testing.T) {
	bitmap, err := videoThumbnail(testVideo(t), 80)
	if err != nil {
		t.Fatal(err)
	}
	if bitmap.Width > 80 || bitmap.Height > 80 || len(bitmap.Pix) == 0 {
		t.Fatalf("thumbnail: %dx%d", bitmap.Width, bitmap.Height)
	}
}

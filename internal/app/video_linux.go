package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/vivaui/viva/ui/video"
)

// ffmpegDecoder 将有界 BGRA 帧流交给 Viva，由 Viva 控制播放时钟。
type ffmpegDecoder struct {
	mu            sync.Mutex
	path          string
	width, height int
	duration      time.Duration
	cmd           *exec.Cmd
	pipe          *os.File
	closed        bool
	buffer        []byte
}

func (task *previewTask) loadPlayer(path string, ready playerReady) {
	go func() {
		d, err := newFFmpegDecoder(path, 1920)
		task.postPlayer(func() (*video.Player, func(), error) {
			if err != nil {
				return nil, nil, err
			}
			task.stopDecoder = d.Close
			p := video.NewDecoder(d)
			return p, func() { p.Close() }, nil
		}, ready)
	}()
}

func (d *ffmpegDecoder) Duration() time.Duration { return d.duration }
func (d *ffmpegDecoder) Rewind() error           { _, err := d.Seek(0); return err }

func (d *ffmpegDecoder) Next() (video.Frame, error) {
	d.mu.Lock()
	pipe := d.pipe
	closed := d.closed
	d.mu.Unlock()
	if closed || pipe == nil {
		return video.Frame{}, io.EOF
	}
	if d.buffer == nil {
		d.buffer = make([]byte, d.width*d.height*4)
	}
	pixels := d.buffer
	// 关闭播放器可以中断阻塞读取，损坏视频也不能无限卡住 UI 清理。
	if err := pipe.SetReadDeadline(time.Now().Add(8 * time.Second)); err != nil {
		return video.Frame{}, err
	}
	_, err := io.ReadFull(pipe, pixels)
	if err != nil {
		return video.Frame{}, d.finishRead(pipe, err)
	}
	return video.Frame{Pix: pixels, Width: d.width, Height: d.height,
		Stride: d.width * 4, Duration: time.Second / 30}, nil
}

func (d *ffmpegDecoder) finishRead(pipe *os.File, readErr error) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.pipe != pipe || d.cmd == nil {
		return readErr
	}
	cmd := d.cmd
	// EOF 也要回收进程并检查解码状态，不能把解码失败误报为正常结束。
	timer := time.AfterFunc(2*time.Second, func() { cmd.Process.Kill() })
	waitErr := cmd.Wait()
	timer.Stop()
	pipe.Close()
	d.cmd, d.pipe = nil, nil
	if waitErr != nil {
		return fmt.Errorf("decode video: %w", waitErr)
	}
	return readErr
}

func (d *ffmpegDecoder) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	d.stop()
}

func (d *ffmpegDecoder) stop() {
	if d.cmd != nil {
		d.cmd.Process.Kill()
		d.pipe.Close()
		d.cmd.Wait()
		d.cmd, d.pipe = nil, nil
	}
}

func (d *ffmpegDecoder) Seek(to time.Duration) (time.Duration, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return 0, errors.New("video decoder is closed")
	}
	d.stop()
	to = max(0, min(to, d.duration))
	cmd := exec.Command("ffmpeg", ffmpegFrameArgs(d.path, to, d.width, d.height)...)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return 0, err
	}
	if err := cmd.Start(); err != nil {
		pipe.Close()
		return 0, err
	}
	d.cmd, d.pipe = cmd, pipe.(*os.File)
	return to, nil
}

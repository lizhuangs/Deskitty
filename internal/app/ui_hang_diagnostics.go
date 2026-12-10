package app

import (
	"context"
	"runtime"
	"time"
)

func diagnosticsEnabled() bool {
	memoryDiagnostics.Lock()
	defer memoryDiagnostics.Unlock()
	return memoryDiagnostics.path != "" && !memoryDiagnostics.disabled
}

func watchUIResponsiveness(ctx context.Context, post func(func())) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if !diagnosticsEnabled() {
			continue
		}
		ack := make(chan struct{})
		start := time.Now()
		post(func() { close(ack) })
		timer := time.NewTimer(5 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-ack:
			timer.Stop()
			continue
		case <-timer.C:
		}
		// 若监测协程自身被延迟调度，优先采信已送达的响应。
		select {
		case <-ack:
			continue
		default:
		}
		if ctx.Err() == nil && diagnosticsEnabled() {
			recordUIHang(time.Since(start))
		}
		// 同一次卡顿只保留一份现场，避免堆积探测消息或覆盖日志。
		select {
		case <-ctx.Done():
			return
		case <-ack:
		}
	}
}

func recordUIHang(elapsed time.Duration) {
	const maxSize = 256 << 10
	for size := 16 << 10; ; size *= 2 {
		buf := make([]byte, size)
		n := runtime.Stack(buf, true)
		if n < size || size == maxSize {
			recordMemoryDiagnostic("ui_unresponsive", map[string]any{
				"unresponsive_ms":  elapsed.Milliseconds(),
				"go_stacks":        string(buf[:n]),
				"stacks_truncated": n == size,
			})
			return
		}
	}
}

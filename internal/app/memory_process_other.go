//go:build !windows && !linux

package app

// 其他平台记录通用 Go runtime 指标，不伪造原生进程内存值。
func appendProcessMemory(fields map[string]any) {}

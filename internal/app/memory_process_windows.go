package app

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var getProcessMemoryInfo = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

// PROCESS_MEMORY_COUNTERS_EX，SIZE_T 字段随目标平台使用 uintptr。
type processMemoryCounters struct {
	Size, PageFaults                                                uint32
	PeakWorkingSet, WorkingSet, PeakPagedPool, PagedPool            uintptr
	PeakNonPagedPool, NonPagedPool, Pagefile, PeakPagefile, Private uintptr
}

func appendProcessMemory(fields map[string]any) {
	fields["desktop_players"], fields["preview_players"] = activeDesktopVideoPlayers.Load(), activePreviewPlayers.Load()
	counters := processMemoryCounters{}
	counters.Size = uint32(unsafe.Sizeof(counters))
	ok, _, err := getProcessMemoryInfo.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&counters)), uintptr(counters.Size))
	if ok != 0 {
		fields["working_set"], fields["private_bytes"] = counters.WorkingSet, counters.Private
	} else {
		fields["process_memory_error"] = err.Error()
	}
}

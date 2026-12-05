package app

import (
	"os"
	"strconv"
	"strings"
)

func appendProcessMemory(fields map[string]any) {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		fields["process_memory_error"] = err.Error()
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.Fields(line)
		if len(parts) != 3 || parts[2] != "kB" {
			continue
		}
		var key string
		switch parts[0] {
		case "VmRSS:":
			key = "working_set"
		case "VmSize:":
			key = "virtual_bytes"
		default:
			continue
		}
		if value, err := strconv.ParseUint(parts[1], 10, 64); err == nil {
			fields[key] = value * 1024
		}
	}
}

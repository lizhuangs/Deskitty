package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const diagnosticLogLimit = 30

type diagnosticArchive struct {
	path   string
	number uint64
}

// 旧版的 .previous 排在所有编号归档之前。
func diagnosticArchives(path string) ([]diagnosticArchive, error) {
	dir := filepath.Dir(path)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	prefix := filepath.Base(path) + "."
	var archives []diagnosticArchive
	for _, entry := range entries {
		suffix, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		var number uint64
		if suffix != "previous" {
			number, err = strconv.ParseUint(suffix, 10, 64)
			if err != nil || number == 0 || strconv.FormatUint(number, 10) != suffix {
				continue
			}
		}
		archives = append(archives, diagnosticArchive{filepath.Join(dir, entry.Name()), number})
	}
	sort.Slice(archives, func(i, j int) bool { return archives[i].number < archives[j].number })
	return archives, nil
}

func rotateDiagnosticLog(path string) error {
	archives, err := diagnosticArchives(path)
	if err != nil {
		return err
	}
	var next uint64 = 1
	if len(archives) > 0 {
		next = archives[len(archives)-1].number + 1
		if next == 0 {
			return errors.New("diagnostic archive number overflow")
		}
	}
	// 为新归档和即将写入的当前日志各留一份。
	for _, archive := range archives[:max(0, len(archives)-(diagnosticLogLimit-2))] {
		if err := os.Remove(archive.path); err != nil {
			return err
		}
	}
	return os.Rename(path, fmt.Sprintf("%s.%d", path, next))
}

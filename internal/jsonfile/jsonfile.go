package jsonfile

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Read 读取 JSON，并处理旧备份和损坏文件。
func Read(path string, value any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if backup, backupErr := os.ReadFile(path + ".previous"); backupErr == nil {
			data, err = backup, nil
			_ = os.Rename(path+".previous", path)
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, value); err != nil {
		// 保留损坏文件，允许下次写入恢复默认配置。
		_ = os.Rename(path, path+".corrupt-"+time.Now().Format("20060102-150405.000000000"))
	}
	return err
}

// Write 将 JSON 写入临时文件，再原子替换目标文件。
func Write(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".deskitty-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return replaceFile(name, path)
}

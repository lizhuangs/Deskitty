package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"sync"
	"time"
)

type backgroundGuardState struct {
	Monitor               string
	Workspace             int
	Original, Transparent string
	Opacity               desktopOpacityState
}

type backgroundGuard struct {
	stop func(bool)
	done chan struct{}
	err  error // 只在 done 关闭后读取。
}

func init() {
	if len(os.Args) != 2 || os.Args[1] != "--background-guard" {
		return
	}
	err := runBackgroundGuard(os.Stdin, os.Stdout, restoreGuardBackground)
	if err != nil {
		log.Printf("Restore desktop background: %v", err)
		os.Exit(1)
	}
	os.Exit(0)
}

// 管道随父进程退出而关闭；即使主程序被终止，也恢复我们仍占用的背景。
func runBackgroundGuard(input io.Reader, ready io.Writer, restore func(backgroundGuardState) error) error {
	reader := bufio.NewReader(input)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return err
	}
	var state backgroundGuardState
	if err := json.Unmarshal(line, &state); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(ready, "ready"); err != nil {
		return err
	}
	n, err := io.Copy(io.Discard, reader)
	if err != nil {
		return err
	}
	if n != 0 {
		return nil
	}
	return restore(state)
}

func restoreGuardBackground(state backgroundGuardState) error {
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		var current string
		current, err = readWorkspaceBackground(state.Monitor, state.Workspace)
		if err == nil {
			if sameBackground(current, state.Transparent) {
				err = setWorkspaceBackground(state.Original, state.Monitor, state.Workspace)
			}
		}
		err = errors.Join(err, restoreDesktopOpacity(state.Opacity))
		if err == nil {
			return nil
		}
		time.Sleep(time.Second)
	}
	return err
}

func startBackgroundGuard(monitor string, workspace int, originalURI, transparentURI string, opacity desktopOpacityState) (*backgroundGuard, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(exe, "--background-guard")
	if applicationLock != nil {
		cmd.ExtraFiles = []*os.File{applicationLock}
	}
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		input.Close()
		return nil, err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		input.Close()
		output.Close()
		return nil, err
	}
	state := backgroundGuardState{Monitor: monitor, Workspace: workspace, Original: originalURI, Transparent: transparentURI, Opacity: opacity}
	err = json.NewEncoder(input).Encode(state)
	if err == nil {
		pipe := output.(*os.File)
		pipe.SetReadDeadline(time.Now().Add(5 * time.Second))
		var ack string
		_, err = fmt.Fscanln(pipe, &ack)
		if err == nil && ack != "ready" {
			err = fmt.Errorf("unexpected background guard reply: %s", ack)
		}
	}
	output.Close()
	if err != nil {
		input.Close()
		cmd.Process.Kill()
		cmd.Wait()
		return nil, err
	}
	guard := &backgroundGuard{done: make(chan struct{})}
	go func() { guard.err = cmd.Wait(); close(guard.done) }()
	var once sync.Once
	guard.stop = func(normal bool) {
		once.Do(func() {
			if normal {
				input.Write([]byte("stop"))
			}
			input.Close()
		})
	}
	return guard, nil
}

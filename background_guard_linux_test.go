package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestBackgroundGuardRestoresAfterParentExit(t *testing.T) {
	state := backgroundGuardState{Monitor: "HDMI-1", Workspace: 1, Original: "file:///original.png", Transparent: "file:///transparent.png"}
	data, _ := json.Marshal(state)
	var ready bytes.Buffer
	var restored backgroundGuardState
	err := runBackgroundGuard(strings.NewReader(string(data)+"\n"), &ready, func(s backgroundGuardState) error {
		restored = s
		return nil
	})
	if err != nil || restored != state || ready.String() != "ready\n" {
		t.Fatalf("guard: restored=%+v ready=%q err=%v", restored, ready.String(), err)
	}
}

func TestBackgroundGuardNormalStopKeepsRestoredDesktop(t *testing.T) {
	state := backgroundGuardState{Monitor: "HDMI-1", Workspace: 1, Original: "file:///original.png", Transparent: "file:///transparent.png"}
	data, _ := json.Marshal(state)
	var ready bytes.Buffer
	called := false
	err := runBackgroundGuard(strings.NewReader(string(data)+"\nstop"), &ready, func(backgroundGuardState) error {
		called = true
		return nil
	})
	if err != nil || called {
		t.Fatalf("normal stop: called=%v err=%v", called, err)
	}
}

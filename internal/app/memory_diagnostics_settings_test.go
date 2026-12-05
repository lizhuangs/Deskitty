package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemoryDiagnosticsSettingsPersistAndApply(t *testing.T) {
	previous := memoryDiagnostics.disabled
	t.Cleanup(func() { memoryDiagnostics.disabled = previous })
	dir := t.TempDir()
	library, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	tray := &desktopTray{gallery: &gallery{workspaceState: workspaceState{library: library}}}
	if library.Settings().Wallpaper.DiagnosticsDisabled {
		t.Fatal("diagnostics must default to enabled")
	}
	for _, disabled := range []bool{true, false} {
		if err := tray.save(wallpaperPreferences{DiagnosticsDisabled: disabled}, "", false); err != nil {
			t.Fatal(err)
		}
		reopened, err := openLocalLibrary(dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		if reopened.Settings().Wallpaper.DiagnosticsDisabled != disabled || memoryDiagnostics.disabled != disabled {
			t.Fatal("saved preference must apply immediately and survive reopening")
		}
	}
}

func TestProxySwitchRemembersAddress(t *testing.T) {
	dir := t.TempDir()
	library, err := openLocalLibrary(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	const address = "http://127.0.0.1:7890"
	if err := library.UpdatePreferences(func(s *appSettings) { s.UpdateProxy = address }); err != nil {
		t.Fatal(err)
	}
	tray := &desktopTray{gallery: &gallery{workspaceState: workspaceState{library: library}}}
	if tray.updateProxy() != address {
		t.Fatal("existing proxy must stay enabled")
	}
	for _, enabled := range []bool{false, true} {
		if err := tray.save(library.Settings().Wallpaper, address, enabled); err != nil {
			t.Fatal(err)
		}
		reopened, err := openLocalLibrary(dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		tray.gallery.library = reopened
		if reopened.Settings().UpdateProxy != address || (tray.updateProxy() == address) != enabled {
			t.Fatalf("incorrect saved proxy state: enabled=%v", enabled)
		}
	}
}

func TestClearMemoryDiagnosticsRemovesBothLogs(t *testing.T) {
	previous := memoryDiagnostics.path
	t.Cleanup(func() { memoryDiagnostics.path = previous })
	memoryDiagnostics.path = filepath.Join(t.TempDir(), "memory.jsonl")
	for _, path := range []string{memoryDiagnostics.path, memoryDiagnostics.path + ".previous"} {
		if err := os.WriteFile(path, []byte("sample\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := clearMemoryDiagnostics(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Dir(memoryDiagnostics.path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatal("current and rotated logs must both be removed")
	}
}

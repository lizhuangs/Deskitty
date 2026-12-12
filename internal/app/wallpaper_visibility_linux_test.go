package app

import "testing"

func TestBlockingWindowState(t *testing.T) {
	for _, tc := range []struct {
		flags []uint32
		want  bool
	}{
		{nil, false}, {[]uint32{1}, true}, {[]uint32{2}, false},
		{[]uint32{3}, false}, {[]uint32{3, 2}, true},
	} {
		if got := blockingWindowState(tc.flags, 1, 2, 3); got != tc.want {
			t.Errorf("flags %v: got %v", tc.flags, got)
		}
	}
}

func TestSessionLockExpiresWithVideo(t *testing.T) {
	g := gallery{dynamic: &desktopVideo{}}
	g.dynamic.locked.Store(true)
	if !g.desktopInactive() {
		t.Fatal("locked session treated as active")
	}
	g.dynamic = nil
	if g.desktopInactive() {
		t.Fatal("retired video blocked future rotation")
	}
}

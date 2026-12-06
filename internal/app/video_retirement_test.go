package app

import "testing"

func TestVideoRetirementWaitsForAllClosingPlayers(t *testing.T) {
	var gate videoRetirement
	finishFirst := gate.begin()
	finishSecond := gate.begin()
	opened := 0
	gate.whenIdle(func() { opened++ })
	if opened != 0 {
		t.Fatal("new decoder opened before old players finished closing")
	}
	finishFirst()
	if opened != 0 {
		t.Fatal("new decoder opened while a retiring player still held resources")
	}
	finishSecond()
	if opened != 1 {
		t.Fatal("new decoder must open after all old players release resources")
	}
	gate.whenIdle(func() { opened++ })
	if opened != 2 {
		t.Fatal("idle gate must not delay the next player")
	}
}

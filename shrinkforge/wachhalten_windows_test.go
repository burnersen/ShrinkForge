// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package main

import (
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// TestWachHaltenWindows: das Fenster, das beim Abmelden fragt, ist da, und
// die Energie-Anforderung steht in powercfg /requests; nach dem Loslassen
// ist beides weg. powercfg braucht Adminrechte (die hat der CI-Rechner).
func TestWachHaltenWindows(t *testing.T) {
	findeFenster := func() uintptr {
		k, _ := syscall.UTF16PtrFromString("ShrinkForgeWach")
		h, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(k)), 0)
		return h
	}
	anforderungDa := func() (bool, bool) {
		aus, err := exec.Command("powercfg", "/requests").CombinedOutput()
		if err != nil {
			return false, false
		}
		return strings.Contains(string(aus), "ShrinkForge"), true
	}

	loslassen := wachHalten(func() {})
	if findeFenster() == 0 {
		t.Error("kein Fenster, das beim Abmelden fragt")
	}
	if da, geht := anforderungDa(); geht && !da {
		t.Error("keine Energie-Anforderung in powercfg /requests")
	}
	loslassen()
	if findeFenster() != 0 {
		t.Error("Fenster nach dem Loslassen noch da")
	}
	if da, geht := anforderungDa(); geht && da {
		t.Error("Energie-Anforderung nach dem Loslassen noch da")
	}
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"testing"
	"time"
)

// TestWachHalten: Festhalten und Loslassen klappen auf jedem System, auch
// zweimal hintereinander und mit doppeltem Loslassen, und hängen nie.
func TestWachHalten(t *testing.T) {
	for i := 0; i < 2; i++ {
		fertig := make(chan struct{})
		go func() {
			loslassen := wachHalten(func() {})
			loslassen()
			loslassen()
			close(fertig)
		}()
		select {
		case <-fertig:
		case <-time.After(20 * time.Second):
			t.Fatal("wachHalten hängt")
		}
	}
}

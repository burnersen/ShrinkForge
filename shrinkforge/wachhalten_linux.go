// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package main

// Wach halten unter Linux (seit 1.4.0): systemd-inhibit hält Ruhezustand
// und Leerlauf-Abschaltung auf, solange umgewandelt wird. Sein Kind ist
// "cat" an unserer Röhre: Schliessen wir sie (oder endet ShrinkForge
// irgendwie), endet cat, und die Sperre ist weg. Nichts bleibt hängen.
// Ohne systemd (Container, alte Systeme) geht es ohne.

import (
	"os/exec"
	"sync"
	"time"
)

func wachHalten(abbrechen func()) (loslassen func()) {
	_ = abbrechen // Abmelden fragt unter Linux nicht nach; der Lauf endet dann wie bei Strg+C
	pfad, err := exec.LookPath("systemd-inhibit")
	if err != nil {
		return func() {}
	}
	b := exec.Command(pfad, "--what=sleep:idle", "--who=ShrinkForge",
		"--why=Videos werden umgewandelt", "--mode=block", "cat")
	roehre, err := b.StdinPipe()
	if err != nil {
		return func() {}
	}
	if err := b.Start(); err != nil {
		return func() {}
	}
	ende := make(chan struct{})
	go func() {
		_ = b.Wait() // ohne logind endet es sofort mit Fehler; dann eben ohne Sperre
		close(ende)
	}()
	var einmal sync.Once
	return func() {
		einmal.Do(func() {
			roehre.Close()
			select {
			case <-ende:
			case <-time.After(5 * time.Second):
				_ = b.Process.Kill() // ignorieren: es endet so oder so
			}
		})
	}
}

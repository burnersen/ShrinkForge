// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"os"
	"os/exec"
	"testing"
)

// Das Programm, das den Kern einbindet, sieht jeden Kindprozess vor dem
// Start und die langen Läufe gleich nach dem Start.
func TestKindBefehlRuftDieHaken(t *testing.T) {
	selbst, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { BefehlAnpassen, BefehlGestartet = nil, nil })
	var angepasst, gestartet int
	BefehlAnpassen = func(*exec.Cmd) { angepasst++ }
	BefehlGestartet = func(b *exec.Cmd) {
		if b.Process == nil {
			t.Error("gemeldet vor dem Start")
		}
		gestartet++
	}
	// Das Testprogramm selbst, ohne einen Test: endet sofort mit 0.
	if err := laufen(kindBefehl(context.Background(), selbst, "-test.run=^$")); err != nil {
		t.Fatal(err)
	}
	if angepasst != 1 || gestartet != 1 {
		t.Errorf("angepasst %d, gestartet %d, erwartet je 1", angepasst, gestartet)
	}
	// Eine kurze Abfrage: angepasst, aber nicht als langer Lauf gemeldet.
	if _, err := kindBefehl(context.Background(), selbst, "-test.run=^$").Output(); err != nil {
		t.Fatal(err)
	}
	if angepasst != 2 || gestartet != 1 {
		t.Errorf("angepasst %d, gestartet %d, erwartet 2 und 1", angepasst, gestartet)
	}
}

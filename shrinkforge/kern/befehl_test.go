// ShrinkForge (https://github.com/burnersen/ShrinkForge)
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
	var angepasst, lang, gestartet int
	BefehlAnpassen = func(_ *exec.Cmd, istLang bool) {
		angepasst++
		if istLang {
			lang++
		}
	}
	BefehlGestartet = func(b *exec.Cmd) {
		if b.Process == nil {
			t.Error("gemeldet vor dem Start")
		}
		gestartet++
	}
	// Das Testprogramm selbst, ohne einen Test: endet sofort mit 0. Als
	// langer Lauf, wie Umwandeln und Messen (schonenderBefehl).
	if err := laufen(schonenderBefehl(context.Background(), selbst, "-test.run=^$")); err != nil {
		t.Fatal(err)
	}
	if angepasst != 1 || lang != 1 || gestartet != 1 {
		t.Errorf("angepasst %d, lang %d, gestartet %d, erwartet je 1", angepasst, lang, gestartet)
	}
	// Eine kurze Abfrage: angepasst, aber nicht als langer Lauf.
	if _, err := kindBefehl(context.Background(), selbst, "-test.run=^$").Output(); err != nil {
		t.Fatal(err)
	}
	if angepasst != 2 || lang != 1 || gestartet != 1 {
		t.Errorf("angepasst %d, lang %d, gestartet %d, erwartet 2, 1 und 1", angepasst, lang, gestartet)
	}
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

func TestUhrText(t *testing.T) {
	faelle := map[time.Duration]string{
		45 * time.Second:                "45 Sek",
		38 * time.Minute:                "38 Min",
		59*time.Minute + 59*time.Second: "59 Min",
		76 * time.Minute:                "1 Std 16 Min",
		27*time.Hour + 5*time.Minute:    "27 Std 5 Min",
	}
	for dauer, erwartet := range faelle {
		if bekommen := uhrText(dauer); bekommen != erwartet {
			t.Errorf("%v: %q erwartet, %q bekommen", dauer, erwartet, bekommen)
		}
	}
}

func TestStandTextZeigtBalkenUndProzent(t *testing.T) {
	text := standText(kern.Stand{Anteil: 0.5, Tempo: 0.62, Rest: 38 * time.Minute})

	for _, teil := range []string{"[##########----------]", " 50 %", "noch 38 Min", "Tempo 0,62x"} {
		if !strings.Contains(text, teil) {
			t.Errorf("%q fehlt in %q", teil, text)
		}
	}
}

func TestStandTextBleibtImRahmen(t *testing.T) {
	// ffmpeg meldet am Ende gelegentlich ein paar Bilder mehr als die
	// Spieldauer hergibt. Der Balken darf dann nicht über 100 % laufen.
	for _, anteil := range []float64{-0.3, 1.7} {
		text := standText(kern.Stand{Anteil: anteil})
		if strings.Count(text, "#")+strings.Count(text, "-") != balkenBreite {
			t.Errorf("Anteil %v: Balken hat die falsche Laenge: %q", anteil, text)
		}
	}
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// TestBildSignatur: was das Bild ändert, ändert die Signatur; Ton, Ordner
// und Behälter nicht.
func TestBildSignatur(t *testing.T) {
	e := kern.Standard()
	basis := bildSignatur(e)
	if basis == "" {
		t.Fatal("keine Signatur")
	}
	gleich := e
	gleich.TonArt, gleich.Container, gleich.ArbeitsOrdner, gleich.ParallelDateien = "aac", "mkv", "/anders", 3
	if bildSignatur(gleich) != basis {
		t.Error("Ton, Behälter, Ordner oder Parallel ändern die Signatur")
	}
	for name, aendern := range map[string]func(*kern.Einstellungen){
		"Codec":        func(e *kern.Einstellungen) { e.Codec = "av1" },
		"Auflösung":    func(e *kern.Einstellungen) { e.MaxAufloesung = 720 },
		"Bittiefe":     func(e *kern.Einstellungen) { e.Bittiefe = 8 },
		"Ränder":       func(e *kern.Einstellungen) { e.RaenderAbschneiden = !e.RaenderAbschneiden },
		"Ziel-VMAF":    func(e *kern.Einstellungen) { e.ZielVMAF += 1 },
		"Karte":        func(e *kern.Einstellungen) { e.HEVCEncoderAktiv = "hevc_nvenc" },
		"NVENC-Preset": func(e *kern.Einstellungen) { e.NVENCPreset = "p7" },
	} {
		anders := e
		aendern(&anders)
		if bildSignatur(anders) == basis {
			t.Errorf("%s ändert die Signatur nicht", name)
		}
	}
}

// TestMesswertMerkenUndNehmen: ein gemessener Wert gilt nur für dieselbe
// Datei unter denselben Bildeinstellungen, und nie gegen einen festen Wert.
func TestMesswertMerkenUndNehmen(t *testing.T) {
	ordner := t.TempDir()
	e := kern.Standard()
	e.ArbeitsOrdner = filepath.Join(ordner, "arbeit")
	film := filepath.Join(ordner, "Film.mkv")
	os.WriteFile(film, make([]byte, 100), 0o644)

	if _, ok := GemessenerWert(e, film); ok {
		t.Fatal("Wert ohne Messung")
	}
	if err := MesswertMerken(e, film, 24, 95.3); err != nil {
		t.Fatal(err)
	}
	m, ok := GemessenerWert(e, film)
	if !ok || m.CRF != 24 || m.VMAF != 95.3 {
		t.Fatalf("%+v %v", m, ok)
	}
	if got := MesswertEinsetzen(e, m); got.FesterCRF != 24 || got.FesterCQ != 0 {
		t.Errorf("Prozessor: CRF %d CQ %d", got.FesterCRF, got.FesterCQ)
	}

	anders := e
	anders.Codec = "av1"
	if _, ok := GemessenerWert(anders, film); ok {
		t.Error("gilt trotz anderem Bildformat")
	}
	fest := e
	fest.FesterCRF = 30
	if _, ok := GemessenerWert(fest, film); ok {
		t.Error("gilt trotz festem Wert")
	}
	spaeter := time.Now().Add(time.Hour)
	os.Chtimes(film, spaeter, spaeter)
	if _, ok := GemessenerWert(e, film); ok {
		t.Error("gilt trotz geänderter Datei")
	}
}

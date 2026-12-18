// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// Klare Fälle kosten keine Probe; scheitert die Probe im Grenzbereich, gilt
// die erste Vorhersage — die Datei bleibt nicht hängen.
func TestErsparnisVorhersagenOhneProbeUndBeiFehler(t *testing.T) {
	ctx := context.Background()
	e := standardWerte()
	e.MindestErsparnisProzent = 20
	e.FFmpegPfad, e.FFprobePfad = "/gibt/es/nicht/ffmpeg", "/gibt/es/nicht/ffprobe"
	// 1 GB, ganz Bild (8000 kbit/s x 1000 s): Anteil 0,4 heisst 60 % kleiner.
	info := kern.VideoInfo{GroesseBytes: 1e9, VideoBitrateKbps: 8000, DauerSek: 1000}

	// Ob die Probe begonnen hat, verrät das Protokoll ("Groesse pruefen").
	vorhersagen := func(anteil float64) (prozent float64, ok, probeLief bool, err error) {
		ordner := t.TempDir()
		protokoll, perr := ProtokollOeffnen(ordner)
		if perr != nil {
			t.Fatal(perr)
		}
		anz := NeueAnzeige()
		anz.ProtokollSetzen(protokoll)
		prozent, ok, err = kern.ErsparnisVorhersagen(ctx, anz, 1, 1, "film.mp4", info,
			kern.AutoCQErgebnis{CRF: 30, AnteilQuelle: anteil}, t.TempDir(), e)
		protokoll.Schliessen()

		dateien, _ := filepath.Glob(filepath.Join(ordner, "*.txt"))
		for _, datei := range dateien {
			inhalt, _ := os.ReadFile(datei)
			probeLief = probeLief || strings.Contains(string(inhalt), "Groesse pruefen")
		}
		return prozent, ok, probeLief, err
	}

	klar, ok, probeLief, err := vorhersagen(0.4)
	if err != nil || !ok || math.Abs(klar-60) > 0.01 || probeLief {
		t.Errorf("klarer Fall: 60 %% ohne Probe erwartet, bekommen %.2f (ok %v, %v, Probe %v)", klar, ok, err, probeLief)
	}

	knapp, ok, probeLief, err := vorhersagen(0.82)
	if err != nil || !ok || math.Abs(knapp-18) > 0.01 || !probeLief {
		t.Errorf("knapper Fall mit gescheiterter Probe: erste Vorhersage 18 %% erwartet, bekommen %.2f (ok %v, %v, Probe %v)",
			knapp, ok, err, probeLief)
	}
}

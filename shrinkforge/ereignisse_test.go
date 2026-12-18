// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// ereignisseLesen holt die Ereignisse aus einer Ausgabe; andere Zeilen
// zählen nicht.
func ereignisseLesen(t *testing.T, ausgabe string) []map[string]any {
	t.Helper()
	var liste []map[string]any
	for _, zeile := range strings.Split(ausgabe, "\n") {
		roh, ok := strings.CutPrefix(zeile, EreignisVorsilbe)
		if !ok {
			continue
		}
		var e map[string]any
		if err := json.Unmarshal([]byte(roh), &e); err != nil {
			t.Fatalf("keine JSON-Zeile: %q (%v)", zeile, err)
		}
		liste = append(liste, e)
	}
	return liste
}

func TestAnzeigeMeldetEreignisse(t *testing.T) {
	var puffer bytes.Buffer
	anz := &Anzeige{anzeigeKern: &anzeigeKern{}, platz: &platz{}}
	anz.plaetze = []*platz{anz.platz}
	anz.EreignisseSetzen(&puffer)

	anz.Datei(1, 2, "film.mkv")
	anz.Schritt(2, 5, "Qualitaet messen")
	anz.Messung(26, -1, -1)
	anz.Messung(26, 95.4, 96.1)
	anz.Stand(kern.Stand{Anteil: 0.1})
	anz.Stand(kern.Stand{Anteil: 0.2}) // zu kurz danach: fällt weg
	anz.Stand(kern.Stand{Anteil: 1})   // der letzte kommt immer
	anz.SchrittFertig("CRF 26")
	anz.Zeile("  Hinweis: %s", "etwas")

	arten := []string{}
	for _, e := range ereignisseLesen(t, puffer.String()) {
		arten = append(arten, e["art"].(string))
		if e["platz"] != float64(0) {
			t.Errorf("Platz %v", e["platz"])
		}
	}
	want := "datei schritt messung messung stand stand fertig zeile"
	if got := strings.Join(arten, " "); got != want {
		t.Errorf("Ereignisse %q, erwartet %q", got, want)
	}
	if !strings.Contains(puffer.String(), `"name":"film.mkv"`) || !strings.Contains(puffer.String(), `"vmaf":95.4`) {
		t.Errorf("Inhalt fehlt: %s", puffer.String())
	}
}

// Ohne Ereignisziel bleibt alles wie im Terminal: nichts mit SF:.
func TestAnzeigeOhneEreignisse(t *testing.T) {
	anz := &Anzeige{anzeigeKern: &anzeigeKern{}, platz: &platz{}}
	anz.plaetze = []*platz{anz.platz}
	anz.Datei(1, 1, "x.mkv") // schreibt auf die Standardausgabe, darf nicht scheitern
	if anz.ereignisse != nil {
		t.Fatal("Ereignisziel ohne -json")
	}
}

// Mehrere Plätze: jede Datei meldet ihren eigenen.
func TestEreignisseNennenDenPlatz(t *testing.T) {
	var puffer bytes.Buffer
	anz := &Anzeige{anzeigeKern: &anzeigeKern{}, platz: &platz{}}
	anz.plaetze = []*platz{anz.platz}
	anz.EreignisseSetzen(&puffer)
	plaetze := anz.Plaetze(2)
	plaetze[1].Zeile("zweiter")
	e := ereignisseLesen(t, puffer.String())
	if len(e) != 1 || e[0]["platz"] != float64(2) {
		t.Errorf("Ereignisse %v", e)
	}
}

func TestStopUeberDieEingabe(t *testing.T) {
	for _, eingabe := range []string{"stop\n", "", "etwas\nstop\nmehr\n"} {
		ctx, abbrechen := context.WithCancel(context.Background())
		go aufStopWarten(strings.NewReader(eingabe), abbrechen)
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
			t.Errorf("Eingabe %q hat nicht angehalten", eingabe)
		}
	}
}

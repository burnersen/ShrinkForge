// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// Seit 1.2.0: eine wartende Datei lässt sich aus der Schlange nehmen, eine
// angefangene nicht.
func TestSchlangeAuslassen(t *testing.T) {
	s := neueDateiSchlange([]string{"/a", "/b", "/c"}, []int64{3, 2, 1})
	if _, pfad, _ := s.naechste(); pfad != "/a" {
		t.Fatalf("erste %q", pfad)
	}
	if s.auslassen("/a") {
		t.Error("angefangene Datei herausgenommen")
	}
	if !s.auslassen("/b") {
		t.Error("wartende Datei blieb")
	}
	if s.auslassen("/b") || s.auslassen("/x") {
		t.Error("zweimal oder unbekannt herausgenommen")
	}
	if s.anzahl() != 2 {
		t.Errorf("anzahl %d", s.anzahl())
	}
	nummer, pfad, ok := s.naechste()
	if !ok || pfad != "/c" || nummer != 2 {
		t.Errorf("danach %d %q %v", nummer, pfad, ok)
	}
	if got := s.nichtAngefangen(); len(got) != 0 {
		t.Errorf("noch offen %v", got)
	}
}

// "ohne PFAD" auf der Eingabe erreicht die angemeldete Schlange, "stop" bricht ab.
func TestEingabeOhneUndStop(t *testing.T) {
	var gewuenscht []string
	auslassenSetzen(func(p string) { gewuenscht = append(gewuenscht, p) })
	defer auslassenSetzen(nil)
	ctx, abbrechen := context.WithCancel(context.Background())
	aufStopWarten(strings.NewReader("ohne /film eins.mkv\nquatsch\nstop\nohne /nie\n"), abbrechen)
	if ctx.Err() == nil {
		t.Error("stop brach nicht ab")
	}
	if len(gewuenscht) != 1 || gewuenscht[0] != "/film eins.mkv" {
		t.Errorf("ausgelassen %v", gewuenscht)
	}
}

// Liste, Datei und Abschluss tragen den Pfad, der Abschluss die Zahlen.
func TestEreignisseMitPfadUndErgebnis(t *testing.T) {
	var puffer bytes.Buffer
	anz := &Anzeige{anzeigeKern: &anzeigeKern{}, platz: &platz{}}
	anz.plaetze = []*platz{anz.platz}
	anz.EreignisseSetzen(&puffer)

	anz.Liste([]string{"/v/a.mkv", "/v/b.mkv"}, []int64{2000, 1000})
	anz.Datei(1, 2, "/v/a.mkv")
	anz.DateiAbgeschlossen(StatusErledigt, "kurz", ergebnisWerte(Eintrag{
		Status: StatusErledigt, QuelleBytes: 2000, ErgebnisBytes: 700, CRF: 24, VMAF: 93.2}))
	anz.Ausgelassen("/v/b.mkv")

	e := ereignisseLesen(t, puffer.String())
	if len(e) != 4 || e[0]["art"] != "liste" || e[3]["art"] != "ausgelassen" {
		t.Fatalf("Ereignisse %v", e)
	}
	if d := e[0]["dateien"].([]any); len(d) != 2 || d[1].(map[string]any)["bytes"] != float64(1000) {
		t.Errorf("liste %v", e[0])
	}
	if e[1]["pfad"] != "/v/a.mkv" || e[1]["name"] != "a.mkv" {
		t.Errorf("datei %v", e[1])
	}
	a := e[2]
	if a["pfad"] != "/v/a.mkv" || a["vorher"] != float64(2000) || a["nachher"] != float64(700) || a["crf"] != float64(24) {
		t.Errorf("abgeschlossen %v", a)
	}
	if w := ergebnisWerte(Eintrag{Status: StatusFehler, QuelleBytes: 5, Meldung: "kaputt"}); w["grund"] != "kaputt" || w["crf"] != nil {
		t.Errorf("Fehler-Werte %v", w)
	}
}

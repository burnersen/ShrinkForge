// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Die Vorschau liegt im output-Ordner, wird nie als neues Video gefunden,
// und sie verschwindet, sobald die Datei fertig ist.
func TestVorschau(t *testing.T) {
	e := standardWerte()
	ordner := t.TempDir()
	quelle := filepath.Join(ordner, "Film.2024.mkv")
	if err := os.WriteFile(quelle, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	vorschau := vorschauPfadFuer(quelle, ".mkv", e)
	if filepath.Dir(vorschau) != filepath.Join(ordner, "output") || !istVorschau(vorschau) {
		t.Fatalf("Vorschau %s", vorschau)
	}
	// Auch eine Vorschau neben dem Original (von Hand verschoben) zählt nicht.
	daneben := filepath.Join(ordner, "Film.2024.preview.mkv")
	for _, p := range []string{vorschau, daneben} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gefunden, err := VideoDateienSuchen([]string{ordner}, e)
	if err != nil {
		t.Fatal(err)
	}
	if len(gefunden) != 1 || gefunden[0] != quelle {
		t.Errorf("gefunden %v", gefunden)
	}
	if VorhandenesErgebnis(quelle, e) != "" {
		t.Error("eine Vorschau ist kein fertiges Ergebnis")
	}
	vorschauWegraeumen(NeueAnzeige(), quelle, e)
	if _, err := os.Stat(vorschau); !os.IsNotExist(err) {
		t.Error("Vorschau nicht weggeräumt")
	}
	if istVorschau("Preview.Film.2024.mkv") || istVorschau("film.mkv") {
		t.Error("nur .preview. vor der Endung ist eine Vorschau")
	}
}

// Nachschieben (seit 1.2.0): die Videos eines Ordners hängen sich an,
// anderes und Vorschauen nicht; nach dem Ende kommt nichts mehr dazu.
func TestDazuNehmen(t *testing.T) {
	e := standardWerte()
	ordner := t.TempDir()
	for _, n := range []string{"b.mkv", "c.mp4", "notiz.txt", "a.preview.mkv"} {
		if err := os.WriteFile(filepath.Join(ordner, n), []byte("xx"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := neueDateiSchlange([]string{"/erste.mkv"}, []int64{1})
	s.aktiv = 1
	dazuNehmen(NeueAnzeige(), s, ordner, e, false)
	pfade, _ := s.liste()
	if len(pfade) != 3 || pfade[0] != "/erste.mkv" {
		t.Fatalf("Schlange %v", pfade)
	}
	dazuNehmen(NeueAnzeige(), s, ordner, e, false) // dieselben nochmal: nichts Neues
	if pfade, _ = s.liste(); len(pfade) != 3 {
		t.Errorf("doppelt: %v", pfade)
	}
	s.schliessen()
	if s.dazu([]string{filepath.Join(ordner, "neu.mkv")}, []int64{1}) != -1 {
		t.Error("nach dem Ende dazu")
	}
}

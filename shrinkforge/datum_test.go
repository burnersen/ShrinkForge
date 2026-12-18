// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Das Ergebnis trägt das Datum des Originals.
func TestDatumUebernehmen(t *testing.T) {
	ordner := t.TempDir()
	quelle, ziel := filepath.Join(ordner, "film.mkv"), filepath.Join(ordner, "film.h265.mp4")
	for _, p := range []string{quelle, ziel} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	damals := time.Date(2019, 5, 4, 20, 15, 0, 0, time.Local)
	if err := os.Chtimes(quelle, damals, damals); err != nil {
		t.Fatal(err)
	}
	if err := datumUebernehmen(quelle, ziel); err != nil {
		t.Fatal(err)
	}
	z, err := os.Stat(ziel)
	if err != nil {
		t.Fatal(err)
	}
	if !z.ModTime().Equal(damals) {
		t.Errorf("Datum %v, erwartet %v", z.ModTime(), damals)
	}
	if datumUebernehmen(filepath.Join(ordner, "fehlt.mkv"), ziel) == nil {
		t.Error("fehlende Quelle ohne Fehler")
	}
}

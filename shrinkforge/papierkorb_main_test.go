// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Seit 1.2.0: "loeschen" legt das Original in den Papierkorb, wo es einen gibt.
func TestOriginalLoeschenInDenPapierkorb(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("der Papierkorb im Test nur unter Linux (eigener Ordner)")
	}
	daten := filepath.Join(t.TempDir(), "daten")
	t.Setenv("XDG_DATA_HOME", daten)
	quelle := filepath.Join(t.TempDir(), "film.mkv")
	if err := os.WriteFile(quelle, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := standardWerte()
	e.OriginalBehandlung = OriginalLoeschen
	was, ort, err := OriginalWegraeumen(quelle, e)
	if err != nil || ort != "" || !strings.Contains(was, "Papierkorb") {
		t.Fatalf("%q %q %v", was, ort, err)
	}
	if _, err := os.Stat(filepath.Join(daten, "Trash", "files", "film.mkv")); err != nil {
		t.Errorf("nicht im Papierkorb: %v", err)
	}
}

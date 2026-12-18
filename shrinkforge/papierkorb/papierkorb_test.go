// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package papierkorb

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Auf jedem System gilt: Entweder liegt die Datei danach im Papierkorb (und
// nicht mehr an ihrem Platz), oder ErrKeiner kommt, und sie liegt unberührt da.
func TestWegwerfenOderUnberuehrt(t *testing.T) {
	if os.Getenv("XDG_DATA_HOME") == "" {
		t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "daten")) // nie den echten Papierkorb füllen
	}
	pfad := filepath.Join(t.TempDir(), "film.mkv")
	if err := os.WriteFile(pfad, []byte("bild"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Wegwerfen(pfad)
	_, statFehler := os.Stat(pfad)
	switch {
	case err == nil && statFehler == nil:
		t.Error("ohne Fehler, aber die Datei liegt noch da")
	case errors.Is(err, ErrKeiner) && statFehler != nil:
		t.Error("ErrKeiner, aber die Datei ist weg")
	case err != nil && !errors.Is(err, ErrKeiner):
		t.Errorf("unerwartet: %v", err)
	}
}

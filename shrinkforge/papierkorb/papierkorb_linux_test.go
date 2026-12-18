// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package papierkorb

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Der Papierkorb nach freedesktop.org: Datei in files, Herkunft in info,
// gleiche Namen bekommen eine Nummer, nichts wird überschrieben.
func TestLinuxPapierkorb(t *testing.T) {
	wurzel := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(wurzel, "daten"))
	jetzt = func() time.Time { return time.Date(2026, 12, 18, 13, 45, 0, 0, time.Local) }
	defer func() { jetzt = time.Now }()

	for i, ordner := range []string{"a b", "c"} {
		pfad := filepath.Join(wurzel, ordner, "Film #1.mkv")
		if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pfad, []byte{byte(i)}, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Wegwerfen(pfad); err != nil {
			t.Fatalf("%s: %v", pfad, err)
		}
		if _, err := os.Stat(pfad); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s liegt noch da", pfad)
		}
	}
	korb := filepath.Join(wurzel, "daten", "Trash")
	for i, name := range []string{"Film #1.mkv", "Film #1.2.mkv"} {
		inhalt, err := os.ReadFile(filepath.Join(korb, "files", name))
		if err != nil || len(inhalt) != 1 || inhalt[0] != byte(i) {
			t.Errorf("%s: %v %v", name, inhalt, err)
		}
	}
	info, err := os.ReadFile(filepath.Join(korb, "info", "Film #1.mkv.trashinfo"))
	if err != nil {
		t.Fatal(err)
	}
	want := "[Trash Info]\nPath=" + filepath.Join(wurzel, "a%20b", "Film%20%231.mkv") + "\nDeletionDate=2026-12-18T13:45:00\n"
	if string(info) != want {
		t.Errorf("Info\n%q\nerwartet\n%q", info, want)
	}
	if !strings.Contains(want, "%20") {
		t.Fatal("Test kodiert nichts")
	}
}

// Eine Datei, die es nicht gibt, ist kein Fall für den Papierkorb.
func TestLinuxOhneDatei(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := Wegwerfen(filepath.Join(t.TempDir(), "fehlt.mkv")); !errors.Is(err, ErrKeiner) {
		t.Errorf("%v", err)
	}
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Ein Kurzname (FILMNA~1.MKV) wird zum echten Namen; alles andere bleibt,
// wie es ist.
func TestLangerPfad(t *testing.T) {
	for _, p := range []string{"film.mkv", "/a/b c/film (1).mkv", `C:\Filme\Ein Film.mkv`, ""} {
		if langerPfad(p) != p && !strings.Contains(p, "~") {
			t.Errorf("%q wurde %q", p, langerPfad(p))
		}
	}
	if got := langeArgumente([]string{"a.mkv", "b"}); len(got) != 2 || got[0] != "a.mkv" || got[1] != "b" {
		t.Errorf("Argumente %v", got)
	}

	ordner := filepath.Join(t.TempDir(), "Ein sehr langer Ordnername")
	if err := os.Mkdir(ordner, 0o755); err != nil {
		t.Fatal(err)
	}
	datei := filepath.Join(ordner, "Ein sehr langer Filmname 2024.mkv")
	if err := os.WriteFile(datei, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	kurz := kurzerPfad(datei)
	if kurz == "" || !strings.Contains(kurz, "~") {
		t.Skip("keine Kurznamen auf diesem Laufwerk")
	}
	lang := langerPfad(kurz)
	if !strings.EqualFold(filepath.Base(lang), filepath.Base(datei)) || !strings.EqualFold(filepath.Base(filepath.Dir(lang)), filepath.Base(ordner)) {
		t.Fatalf("%q wurde %q, erwartet %q", kurz, lang, datei)
	}
}

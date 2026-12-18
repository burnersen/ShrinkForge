// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGruppieren(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	dateien := []string{
		filepath.Join(a, "Film.mkv"), filepath.Join(a, "Film.NoSound.mp4"), filepath.Join(a, "Film.ger.m4a"),
		filepath.Join(a, "Film.eng.forced.srt"), filepath.Join(a, "Film.2.NoSound.mp4"), filepath.Join(a, "Film.2.ger.m4a"),
		filepath.Join(a, "Filmmusik.ger.mp3"), filepath.Join(a, "notiz.txt"), filepath.Join(a, "Film.ger.idx"), filepath.Join(a, "Film.ger.sub"),
		filepath.Join(b, "Film.ger.m4a"), filepath.Join(b, "Allein.NoSound.mp4"),
	}
	for _, d := range dateien {
		if err := os.WriteFile(d, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gruppen, uebrig := Gruppieren([]string{a, filepath.Join(b, "Film.ger.m4a"), filepath.Join(b, "Allein.NoSound.mp4")})
	nach := map[string]Gruppe{}
	for _, g := range gruppen {
		nach[g.Bild] = g
	}
	g := nach[filepath.Join(a, "Film.NoSound.mp4")]
	if len(g.Ton) != 1 || len(g.Untertitel) != 2 || !g.Bereit {
		t.Errorf("Film: %+v", g)
	}
	if _, ok := nach[filepath.Join(a, "Film.mkv")]; ok {
		t.Error("das Original wurde Grundlage statt des stummen Bildes")
	}
	if g := nach[filepath.Join(a, "Film.2.NoSound.mp4")]; len(g.Ton) != 1 || g.Ton[0] != filepath.Join(a, "Film.2.ger.m4a") {
		t.Errorf("Film.2: %+v", g)
	}
	if g := nach[filepath.Join(b, "Allein.NoSound.mp4")]; g.Bereit || g.Hinweis == "" {
		t.Errorf("Allein: %+v", g)
	}
	want := map[string]bool{filepath.Join(a, "Filmmusik.ger.mp3"): true, filepath.Join(a, "notiz.txt"): true, filepath.Join(b, "Film.ger.m4a"): true}
	if len(uebrig) != len(want) {
		t.Errorf("übrig %v", uebrig)
	}
	for _, u := range uebrig {
		if !want[u] {
			t.Errorf("übrig unerwartet %s", u)
		}
	}
}

// Ein einzeln gewähltes Bild nimmt seine Teile aus dem Ordner mit; fremde
// Teile daneben sind nicht "übrig".
func TestGruppierenNimmtNachbarnMit(t *testing.T) {
	a := t.TempDir()
	for _, n := range []string{"Film.NoSound.mkv", "Film.ger.ac3", "Film.eng.ass", "Anderer.ger.m4a", "Anderer.NoSound.mp4"} {
		if err := os.WriteFile(filepath.Join(a, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gruppen, uebrig := Gruppieren([]string{filepath.Join(a, "Film.NoSound.mkv")})
	if len(gruppen) != 1 || len(gruppen[0].Ton) != 1 || len(gruppen[0].Untertitel) != 1 || !gruppen[0].Bereit {
		t.Errorf("gruppen %+v", gruppen)
	}
	if len(uebrig) != 0 {
		t.Errorf("übrig %v", uebrig)
	}
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// Mit codec=hevc rechnet Auto-CQ mit den HEVC-Ankern, die INI behält aber
// die AV1-Werte (AV1Anker).
func TestCodecWerteLassenDieAV1WerteInDerINI(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "shrinkforge.ini")
	if err := os.WriteFile(pfad, []byte("codec=hevc\nankerNiedrig=20\nankerHoch=30\nhevcAnkerNiedrig=17\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e, _, err := EinstellungenLaden(pfad)
	if err != nil {
		t.Fatal(err)
	}
	if e.AnkerNiedrig != 17 || e.AnkerHoch != 26 || e.CRFMax != 34 {
		t.Errorf("HEVC-Anker erwartet: %d/%d, crfMax %d", e.AnkerNiedrig, e.AnkerHoch, e.CRFMax)
	}
	text := iniText(e)
	if !strings.Contains(text, "\nankerNiedrig=20\n") || !strings.Contains(text, "\nankerHoch=30\n") ||
		!strings.Contains(text, "\ncrfMax=44\n") || !strings.Contains(text, "\nhevcAnkerNiedrig=17\n") {
		t.Errorf("die INI muss die AV1-Werte behalten:\n%s", text)
	}
	kern.CodecWerteAnwenden(&e) // ein zweites Mal ändert nichts
	if e.AV1Anker()[0] != 20 {
		t.Errorf("AV1-Wert nach zweitem Anwenden %d", e.AV1Anker()[0])
	}
}

// av1nachhevc: "film.av1.mp4" wird "film.h265.mp4" im selben Ordner, und die
// Quelle selbst gilt nicht als fertiges Ergebnis.
func TestAV1NachHEVCNamen(t *testing.T) {
	ordner := t.TempDir()
	e := av1NachHEVCEinstellungen(standardWerte())
	if e.KostenDeckelProzent != 140 || e.ZielVMAF != 96 || e.ZielVMAFPerzentil != 93 || e.Codec != kern.CodecHEVC || e.Container != kern.ContainerMP4 {
		t.Errorf("av1nachhevc: Deckel %v, %s/%s", e.KostenDeckelProzent, e.Codec, e.Container)
	}
	quelle := filepath.Join(ordner, "film.av1.mp4")
	if err := os.WriteFile(quelle, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ZielPfadFuer(quelle, kern.EndungMP4, e); got != filepath.Join(ordner, "film.h265.mp4") {
		t.Errorf("Zielpfad %q", got)
	}
	if got := VorhandenesErgebnis(quelle, e); got != "" {
		t.Errorf("die Quelle selbst ist kein Ergebnis: %q", got)
	}
	// Ob AV1 drin ist, entscheidet der Inhalt (KandidatPruefen), nicht der Name.
	gefunden, err := VideoDateienSuchen([]string{quelle}, e)
	if err != nil || len(gefunden) != 1 {
		t.Errorf("AV1-Ergebnis muss gefunden werden: %v %v", gefunden, err)
	}
}

// Der Name zeigt nur, was drin ist — nie den Verlauf (Nutzerwunsch
// 05.12.2026), bei Umwandeln, Umpacken und av1nachhevc gleich.
func TestErgebnisNamenOhneVerlauf(t *testing.T) {
	e := standardWerte()
	for quelle, erwartet := range map[string]string{
		"film.av1.mp4":          "film.h265.mp4",
		"film.av1.h265.av1.mp4": "film.h265.mp4",
		"Film.AV1.H265.mkv":     "Film.h265.mp4",
		"Mein Film (2020).mkv":  "Mein.Film.2020.h265.mp4",
		"Mein Film AV1.mkv":     "Mein.Film.h265.mp4",
		"film.remux.h264.mp4":   "film.h265.mp4",
	} {
		if got := filepath.Base(ZielPfadFuer(filepath.Join("x", quelle), kern.EndungMP4, e)); got != erwartet {
			t.Errorf("%s: %s, erwartet %s", quelle, got, erwartet)
		}
	}
	if got := filepath.Base(UmpackPfadFuer("film.av1.h265.mkv", "h264", kern.EndungMP4, e)); got != "film.h264.mp4" {
		t.Errorf("umgepackt: %s", got)
	}
}

func TestCodecZiel(t *testing.T) {
	for _, f := range []struct{ aktuell, wunsch, erwartet string }{
		{kern.CodecHEVC, "umschalten", kern.CodecAV1}, {kern.CodecAV1, "umschalten", kern.CodecHEVC},
		{kern.CodecAV1, "H265", kern.CodecHEVC}, {kern.CodecHEVC, " av1 ", kern.CodecAV1},
	} {
		if neu, err := codecZiel(f.aktuell, f.wunsch); err != nil || neu != f.erwartet {
			t.Errorf("%s + %q: %q (%v), erwartet %q", f.aktuell, f.wunsch, neu, err, f.erwartet)
		}
	}
	if _, err := codecZiel(kern.CodecHEVC, "vp9"); err == nil {
		t.Error("vp9 muss abgelehnt werden")
	}
}

func TestAusgabeFestlegenSchreibtBeides(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "shrinkforge.ini")
	e, _, err := EinstellungenLaden(pfad)
	if err != nil {
		t.Fatal(err)
	}
	if err := AusgabeFestlegen(pfad, e, strings.NewReader("2\n2\n")); err != nil {
		t.Fatal(err)
	}
	if e, _, err = EinstellungenLaden(pfad); err != nil || e.Codec != kern.CodecAV1 || e.Container != kern.ContainerMKV {
		t.Errorf("nach 2/2: %s/%s (%v), erwartet av1/mkv", e.Codec, e.Container, err)
	}
	if err := AusgabeFestlegen(pfad, e, strings.NewReader("1\n\n")); err != nil {
		t.Fatal(err)
	}
	if e, _, err = EinstellungenLaden(pfad); err != nil || e.Codec != kern.CodecHEVC || e.Container != kern.ContainerMKV {
		t.Errorf("nach 1/leer: %s/%s (%v), erwartet hevc/mkv", e.Codec, e.Container, err)
	}
}

// Wird ein Ergebnis grösser (av1nachhevc), steht dort "+3 %", nicht "–-3 %".
func TestAenderungText(t *testing.T) {
	faelle := []struct {
		quelle, ergebnis int64
		kurz             bool
		erwartet         string
	}{
		{100, 88, true, "–12 %"},
		{100, 103, true, "+3 %"},
		{100, 88, false, "12 % kleiner"},
		{100, 103, false, "3 % groesser"},
	}
	for _, f := range faelle {
		if text := aenderungText(f.quelle, f.ergebnis, f.kurz); text != f.erwartet {
			t.Errorf("aenderungText(%d, %d, %v) = %q, erwartet %q", f.quelle, f.ergebnis, f.kurz, text, f.erwartet)
		}
	}
}

func TestGespartText(t *testing.T) {
	if text := gespartText(-4 << 20); !strings.HasSuffix(text, "mehr belegt") || strings.Contains(text, "-") {
		t.Errorf("negativ: %q", text)
	}
	if text := gespartText(4 << 20); !strings.HasSuffix(text, "gespart") {
		t.Errorf("positiv: %q", text)
	}
}

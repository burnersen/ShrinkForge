// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
	"github.com/burnersen/ShrinkForge/shrinkforge/oberflaeche"
	"github.com/burnersen/ShrinkForge/shrinkforge/repair"
)

// Ab Werk an, in der INI abschaltbar, und die gemerkten Messwerte gelten
// weiter: Die Einstellung ändert an ihnen nichts.
func TestReparierenEinstellung(t *testing.T) {
	e := standardWerte()
	if !e.Reparieren {
		t.Error("ab Werk muss repariert werden")
	}
	vorher := bildSignatur(e)
	if err := wertUebernehmen(&e, "reparieren", "nein"); err != nil || e.Reparieren {
		t.Errorf("reparieren=nein: %v, %v", e.Reparieren, err)
	}
	if bildSignatur(e) != vorher {
		t.Error("die gemerkten Messwerte gälten nicht mehr")
	}
}

func TestFreierPfadUndSchonRepariert(t *testing.T) {
	ordner := t.TempDir()
	film := filepath.Join(ordner, "Mein Film.mp4")
	dateiAnlegen(t, film)
	if schonRepariert(film, "repariert") {
		t.Error("noch liegt nichts daneben")
	}
	neu := filepath.Join(ordner, "Mein Film (repariert).mp4")
	if got := freierPfad(neu); got != neu {
		t.Errorf("frei: %s", got)
	}
	dateiAnlegen(t, neu)
	if !schonRepariert(film, "repariert") || schonRepariert(film, "repaired") {
		t.Error("die reparierte Datei daneben zählt nicht richtig")
	}
	if got, soll := freierPfad(neu), filepath.Join(ordner, "Mein Film (repariert) 2.mp4"); got != soll {
		t.Errorf("belegt: %s, erwartet %s", got, soll)
	}
}

// Weggeräumt wird nur, was alt ist und so heisst: Daneben kann ein zweiter
// Lauf gerade reparieren.
func TestReparaturReste(t *testing.T) {
	ordner := t.TempDir()
	alt, neu, fremd := filepath.Join(ordner, reparaturVorsilbe+"1"), filepath.Join(ordner, reparaturVorsilbe+"2"), filepath.Join(ordner, "Urlaub")
	for _, o := range []string{alt, neu, fremd} {
		if err := os.Mkdir(o, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	lange := time.Now().Add(-72 * time.Hour)
	for _, o := range []string{alt, fremd} {
		if err := os.Chtimes(o, lange, lange); err != nil {
			t.Fatal(err)
		}
	}
	reparaturResteEntfernen(ordner, time.Now())
	if _, err := os.Stat(alt); !errors.Is(err, os.ErrNotExist) {
		t.Error("der alte Rest liegt noch da")
	}
	for _, o := range []string{neu, fremd} {
		if _, err := os.Stat(o); err != nil {
			t.Errorf("%s ist weg", o)
		}
	}
	ArbeitsresteEntfernen(ordner)
	if _, err := os.Stat(neu); err != nil {
		t.Error("ein Umwandeln nebenan räumt der Reparatur die Dateien weg")
	}
}

func TestFehlerText(t *testing.T) {
	for _, f := range []repair.Fault{repair.Order, repair.Speed, repair.Uneven, repair.Tag, repair.Sounds, repair.Length, repair.Index, repair.Doubled, repair.Missing} {
		if text := fehlerText(repair.Finding{Fault: f, Sure: true, Cycle: 5}); text == string(f) || text == "" {
			t.Errorf("%s hat keinen Text", f)
		}
	}
	if text := fehlerText(repair.Finding{Fault: repair.Speed}); !strings.HasPrefix(text, "vermutlich ") {
		t.Errorf("unsicher: %q", text)
	}
}

// reparaturUmgebung: ein echtes ffmpeg, Einstellungen in einem eigenen
// Ordner und das Erzeugen von Testfilmen.
func reparaturUmgebung(t *testing.T) (e kern.Einstellungen, pfad func(string) string, ffmpeg func(...string) string) {
	t.Helper()
	programm, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if programm == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	e = standardWerte()
	e.FFmpegPfad, e.FFprobePfad = programm, ffprobe
	e.ArbeitsOrdner = filepath.Join(ordner, "arbeit")
	e.PlatzReserveGB = 0
	if err := os.MkdirAll(e.ArbeitsOrdner, 0o755); err != nil {
		t.Fatal(err)
	}
	return e, func(name string) string { return filepath.Join(ordner, name) }, func(args ...string) string {
		t.Helper()
		aus, err := exec.Command(programm, append([]string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("ffmpeg %v: %v (%s)", args, err, aus)
		}
		return string(aus)
	}
}

// bildSummen: jedes Bild mit seiner Prüfsumme, in der Reihenfolge, in der
// es gezeigt wird.
func bildSummen(ffmpeg func(...string) string, datei string) (summen []string) {
	for _, l := range strings.Split(ffmpeg("-i", datei, "-map", "0:v:0", "-fps_mode", "passthrough", "-f", "framemd5", "-"), "\n") {
		if c := strings.Split(l, ","); len(c) == 6 && !strings.HasPrefix(l, "#") {
			summen = append(summen, strings.TrimSpace(c[5]))
		}
	}
	return summen
}

// arbeitLeer: nichts bleibt im Arbeitsordner liegen.
func arbeitLeer(t *testing.T, e kern.Einstellungen) {
	t.Helper()
	eintraege, err := os.ReadDir(e.ArbeitsOrdner)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range eintraege {
		if x.IsDir() && x.Name() != "protokolle" {
			t.Errorf("Arbeitsordner: %s liegt noch da", x.Name())
		}
	}
}

// Fehler der Quelle kommen nicht ins Ergebnis: der ganze Weg einer Datei,
// mit Messung, Umwandeln und Prüfkette.
func TestUmwandelnRepariertMitEchtemFFmpeg(t *testing.T) {
	e, pfad, ffmpeg := reparaturUmgebung(t)
	ctx := context.Background()
	quelle := func(rate string) []string {
		return []string{"-f", "lavfi", "-i", "testsrc2=s=1280x720:r=" + rate + ",noise=alls=8:allf=t", "-f", "lavfi", "-i", "sine", "-t", "36"}
	}
	x264 := []string{"-c:v", "libx264", "-preset", "ultrafast", "-bf", "3", "-crf", "8", "-pix_fmt", "yuv420p", "-c:a", "aac", "-movflags", "+faststart"}
	ffmpeg(slices.Concat(quelle("25"), x264, []string{pfad("heil.mp4")})...)
	ffmpeg(slices.Concat(quelle("24"), []string{"-vf", "fps=30"}, x264, []string{pfad("doppelt.mp4")})...)
	ffmpeg("-i", pfad("heil.mp4"), "-c", "copy", "-bsf:v", "setts=pts=DTS", "-movflags", "+faststart", pfad("ruckelt.mp4"))
	// H.265, das schon richtig liegt, bis auf die Reihenfolge und MKV: wird
	// nur umgepackt, und die Reparatur muss trotzdem ankommen.
	ffmpeg(slices.Concat(quelle("25"), []string{"-t", "12", "-c:v", "libx265", "-preset", "ultrafast", "-x265-params", "log-level=error:bframes=3", "-c:a", "aac", pfad("h265.mkv")})...)
	ffmpeg("-i", pfad("h265.mkv"), "-c", "copy", "-bsf:v", "setts=pts=DTS", pfad("serie.mkv"))

	a := &Ablauf{Einstellungen: e, Anzeige: NeueAnzeige()}
	heil := func(datei string, dauer, fps float64, bilder int) {
		t.Helper()
		bericht, err := fehlerSuchen(ctx, e, datei, true)
		if err != nil || bericht.Unreadable || len(bericht.Findings) != 0 {
			t.Errorf("%s: %+v, %v", filepath.Base(datei), bericht.Findings, err)
		}
		info, err := kern.KopfdatenLesen(e.FFprobePfad, datei)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(info.DauerSek-dauer) > 0.3 || math.Abs(info.FPS-fps) > 0.02 {
			t.Errorf("%s: %.2f s mit %.3f Bildern/s, erwartet %.0f s mit %.0f", filepath.Base(datei), info.DauerSek, info.FPS, dauer, fps)
		}
		if n := len(bildSummen(ffmpeg, datei)); n < bilder-1 || n > bilder+1 {
			t.Errorf("%s: %d Bilder, erwartet %d", filepath.Base(datei), n, bilder)
		}
	}
	for _, f := range []struct {
		datei, status string
		repariert     []string
		dauer, fps    float64
		bilder        int
	}{
		{"heil.mp4", StatusErledigt, nil, 36, 25, 900},
		{"doppelt.mp4", StatusErledigt, []string{"doubled"}, 36, 24, 864},
		{"ruckelt.mp4", StatusErledigt, []string{"order"}, 36, 25, 900},
		{"serie.mkv", StatusUmgepackt, []string{"order"}, 12, 25, 300},
	} {
		ergebnis := a.EineDatei(ctx, pfad(f.datei))
		if ergebnis.Eintrag.Status != f.status || !slices.Equal(ergebnis.Eintrag.Repariert, f.repariert) {
			t.Errorf("%s: %q (%s), repariert %v; erwartet %q und %v", f.datei, ergebnis.Eintrag.Status, ergebnis.Eintrag.Meldung,
				ergebnis.Eintrag.Repariert, f.status, f.repariert)
			continue
		}
		if f.status == StatusErledigt && ergebnis.Eintrag.VMAF < 85 {
			t.Errorf("%s: VMAF %.1f - Probe und Vergleich passen nicht zusammen", f.datei, ergebnis.Eintrag.VMAF)
		}
		heil(ergebnis.ErgebnisPfad, f.dauer, f.fps, f.bilder)
		t.Logf("%s: CRF %d, VMAF %.1f, %s", f.datei, ergebnis.Eintrag.CRF, ergebnis.Eintrag.VMAF, filepath.Base(ergebnis.ErgebnisPfad))
	}
	arbeitLeer(t, e)

	// Abgeschaltet bleibt alles, wie es war.
	ffmpeg("-i", pfad("h265.mkv"), "-c", "copy", "-bsf:v", "setts=pts=DTS", pfad("zweite.mkv"))
	a.Einstellungen.Reparieren = false
	ergebnis := a.EineDatei(ctx, pfad("zweite.mkv"))
	if len(ergebnis.Eintrag.Repariert) != 0 {
		t.Errorf("reparieren=nein repariert %v", ergebnis.Eintrag.Repariert)
	}
	if bericht, err := fehlerSuchen(ctx, e, ergebnis.ErgebnisPfad, true); err != nil || !bericht.Has(repair.Order) {
		t.Errorf("reparieren=nein: %+v, %v", bericht.Findings, err)
	}
}

// "shrinkforge -reparieren" mit und ohne Auswahl.
func TestReparierenLaufMitEchtemFFmpeg(t *testing.T) {
	e, pfad, ffmpeg := reparaturUmgebung(t)
	ctx := context.Background()
	x264 := []string{"-c:v", "libx264", "-preset", "veryfast", "-bf", "3", "-pix_fmt", "yuv420p", "-c:a", "aac", "-movflags", "+faststart"}
	quelle := func(rate string) []string {
		return []string{"-f", "lavfi", "-i", "testsrc2=s=640x360:r=" + rate, "-f", "lavfi", "-i", "sine", "-t", "20"}
	}
	if err := os.Mkdir(pfad("Filme"), 0o755); err != nil {
		t.Fatal(err)
	}
	film := func(name string) string { return filepath.Join(pfad("Filme"), name) }
	ffmpeg(slices.Concat(quelle("25"), x264, []string{film("heil.mp4")})...)
	ffmpeg("-i", film("heil.mp4"), "-c", "copy", "-bsf:v", "setts=pts=DTS", "-movflags", "+faststart", film("Ruckelt.MP4"))
	ffmpeg("-i", film("heil.mp4"), "-c", "copy", film("index.mp4"))
	ffmpeg(slices.Concat(quelle("24000/1001"), []string{"-vf", "fps=30000/1001"}, x264, []string{film("doppelt.h264.mp4")})...)
	dateiAnlegen(t, film("kaputt.mp4"))
	alt := time.Date(2020, 5, 6, 7, 8, 9, 0, time.UTC)
	if err := os.Chtimes(film("Ruckelt.MP4"), alt, alt); err != nil {
		t.Fatal(err)
	}
	soll := bildSummen(ffmpeg, film("heil.mp4"))
	liste := func() (namen []string) {
		eintraege, err := os.ReadDir(pfad("Filme"))
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range eintraege {
			namen = append(namen, x.Name())
		}
		return namen
	}
	anfang := liste()

	// Nur ansehen: nichts ändert sich.
	if err := reparierenStarten(ctx, []string{pfad("Filme")}, "", false, true, e); err != nil {
		t.Fatal(err)
	}
	if got := liste(); !slices.Equal(got, anfang) {
		t.Errorf("-bericht hat etwas geschrieben: %v", got)
	}
	// Ein Ordner: das Bewiesene wird repariert, beim zweiten Mal nicht noch einmal.
	for range 2 {
		if err := reparierenStarten(ctx, []string{pfad("Filme")}, "", false, false, e); err != nil {
			t.Fatal(err)
		}
	}
	want := append(slices.Clone(anfang), "Ruckelt (repariert).MP4") // das Inhaltsverzeichnis stört kaum
	got := liste()
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("im Ordner liegen %v, erwartet %v", got, want)
	}
	fertig := film("Ruckelt (repariert).MP4")
	if !slices.Equal(bildSummen(ffmpeg, fertig), soll) {
		t.Error("die reparierten Bilder sind nicht die des heilen Films")
	}
	if info, err := os.Stat(fertig); err != nil || !info.ModTime().Equal(alt) {
		t.Errorf("das Datum des Originals fehlt: %v", err)
	}

	// Mit der Auswahl der Seite: ersetzen, und doppelte Bilder neu umgewandelt.
	os.Remove(fertig)
	wahl := func(w oberflaeche.ReparaturWahl) string {
		inhalt, err := json.Marshal(w)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pfad("wahl.json"), inhalt, 0o600); err != nil {
			t.Fatal(err)
		}
		return pfad("wahl.json")
	}
	if err := reparierenStarten(ctx, nil, wahl(oberflaeche.ReparaturWahl{Ersetzen: true, Wort: "repaired", Dateien: []oberflaeche.ReparaturDatei{
		{Pfad: film("Ruckelt.MP4"), Fehler: []repair.Fault{repair.Order}},
		{Pfad: film("heil.mp4"), Fehler: []repair.Fault{repair.Order}}, // hat den Fehler gar nicht
	}}), false, false, e); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(bildSummen(ffmpeg, film("Ruckelt.MP4")), soll) {
		t.Error("ersetzen: die reparierte Datei hat nicht den Platz des Originals")
	}
	if kern.DateiGroesse(filepath.Join(pfad("Filme"), e.OriginalOrdnerName, "Ruckelt.MP4")) == 0 {
		t.Error("ersetzen: das Original ist nicht im originals-Ordner")
	}
	if slices.Contains(liste(), "Ruckelt (repaired).MP4") || slices.Contains(liste(), "heil (repaired).mp4") {
		t.Errorf("ersetzen: %v", liste())
	}
	if err := reparierenStarten(ctx, nil, wahl(oberflaeche.ReparaturWahl{Wort: "repaired", Dateien: []oberflaeche.ReparaturDatei{
		{Pfad: film("doppelt.h264.mp4"), Fehler: []repair.Fault{repair.Doubled}},
	}}), false, false, e); err != nil {
		t.Fatal(err)
	}
	neu := film("doppelt.h265 (repaired).mp4")
	bericht, err := fehlerSuchen(ctx, e, neu, true)
	if err != nil || len(bericht.Findings) != 0 {
		t.Errorf("doppelte Bilder: %+v, %v (%v)", bericht.Findings, err, liste())
	}
	if info, err := kern.KopfdatenLesen(e.FFprobePfad, neu); err != nil || math.Abs(info.FPS-23.976) > 0.01 || math.Abs(info.DauerSek-20) > 0.3 || info.VideoCodec != "hevc" {
		t.Errorf("doppelte Bilder: %.3f Bilder/s, %.2f s, %s, %v", info.FPS, info.DauerSek, info.VideoCodec, err)
	}
	if kern.DateiGroesse(film("doppelt.h264.mp4")) == 0 {
		t.Error("das Original ist weg")
	}
	if _, err := os.Stat(pfad("wahl.json")); err == nil {
		t.Error("die Auswahl liegt noch da")
	}
	arbeitLeer(t, e)
}

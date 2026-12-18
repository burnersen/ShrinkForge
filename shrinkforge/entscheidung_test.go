// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

func TestKennungSetzen(t *testing.T) {
	ordner := t.TempDir()
	pfad := func(name string) string { return filepath.Join(ordner, name) }
	for _, f := range []struct {
		von      string
		geprueft bool
		nach     string
	}{
		// Nach der Messung: das Prüfzeichen vor Auflösung und Codec.
		{"film.mp4", true, "film.cf.h264.mp4"},
		{"serie.cf.H264.mp4", true, "serie.cf.H264.mp4"}, // trägt es schon
		{"alt.AV1.mkv", true, "alt.cf.h264.mkv"},         // falsche Kennung weicht dem Inhalt
		{"Big.Film.2024.1080p.h264.mp4", true, "Big.Film.2024.cf.1080p.h264.mp4"},
		{"Neu.1080p.x264.mkv", true, "Neu.cf.1080p.x264.mkv"},
		// Ohne Messung: nur der Codec, wie bis 0.27.x; ein Zeichen bleibt.
		{"klein.mp4", false, "klein.h264.mp4"},
		{"klein2.AV1.mp4", false, "klein2.h264.mp4"},
		{"geprueft.cf.1080p.h264.mp4", false, "geprueft.cf.1080p.h264.mp4"},
		{"falsch.cf.h265.mp4", false, "falsch.cf.h264.mp4"},
	} {
		dateiAnlegen(t, pfad(f.von))
		if neu, err := kennungSetzen(pfad(f.von), "h264", f.geprueft); err != nil || neu != pfad(f.nach) {
			t.Errorf("%s: %s (%v), erwartet %s", f.von, filepath.Base(neu), err, f.nach)
		}
		if kern.DateiGroesse(pfad(f.nach)) == 0 {
			t.Errorf("%s fehlt", f.nach)
		}
	}
	// Ist der Name schon vergeben, bleibt alles, wie es ist.
	dateiAnlegen(t, pfad("doppelt.mp4"))
	dateiAnlegen(t, pfad("doppelt.cf.h264.mp4"))
	if neu, err := kennungSetzen(pfad("doppelt.mp4"), "h264", true); err == nil || neu != pfad("doppelt.mp4") {
		t.Errorf("belegter Name: %s (%v)", neu, err)
	}
	if kern.DateiGroesse(pfad("doppelt.mp4")) == 0 || kern.DateiGroesse(pfad("doppelt.cf.h264.mp4")) == 0 {
		t.Error("eine Datei ist verschwunden")
	}
	// Ergebnisse: das Zeichen kommt nur in umgepackte, nie in umgewandelte.
	if got := mitPruefzeichen(filepath.Join("output", "film.h264.mkv"), true); got != filepath.Join("output", "film.cf.h264.mkv") {
		t.Errorf("mitPruefzeichen: %s", got)
	}
	if got := mitPruefzeichen(filepath.Join("output", "film.h264.mkv"), false); got != filepath.Join("output", "film.h264.mkv") {
		t.Errorf("mitPruefzeichen ohne Messung: %s", got)
	}
	e := standardWerte()
	if got := filepath.Base(ZielPfadFuer(pfad("Big.Film.2024.cf.1080p.h264.mp4"), ".mp4", e)); got != "Big.Film.2024.1080p.h265.mp4" {
		t.Errorf("Ergebnis trägt ein Zeichen: %s", got)
	}
	// Ein umgepacktes Ergebnis mit Zeichen zählt als vorhanden.
	quelle := pfad("Quelle.mp4")
	dateiAnlegen(t, quelle)
	if err := os.MkdirAll(pfad("output"), 0o755); err != nil {
		t.Fatal(err)
	}
	dateiAnlegen(t, pfad("output/Quelle.cf.h264.mkv"))
	if got := VorhandenesErgebnis(quelle, e); got != pfad("output/Quelle.cf.h264.mkv") {
		t.Errorf("VorhandenesErgebnis: %q", got)
	}
}

// Jeder Fall der Tabelle mit echten Dateien, durch den ganzen Ablauf einer
// Datei. Gemessen wird dabei nie: Was hier liegt, ist entweder fertig, wird
// nur umgepackt oder ist zu kurz. Dauert Sekunden.
func TestEntscheidungMitEchtemFFmpeg(t *testing.T) {
	ffmpeg := os.Getenv("SHRINKFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ctx := context.Background()
	ordner := t.TempDir()
	e := standardWerte()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	e.ArbeitsOrdner = filepath.Join(ordner, "arbeit")
	e.PlatzReserveGB = 0
	if err := os.MkdirAll(e.ArbeitsOrdner, 0o755); err != nil {
		t.Fatal(err)
	}
	pfad := func(name string) string { return filepath.Join(ordner, name) }
	erzeugen := func(name, groesse string, sek string, argumente ...string) string {
		befehl := exec.Command(ffmpeg, append([]string{"-nostdin", "-loglevel", "error", "-y",
			"-f", "lavfi", "-i", "testsrc2=size=" + groesse + ":rate=25:duration=" + sek,
			"-f", "lavfi", "-i", "sine=duration=" + sek}, append(argumente, "-shortest", pfad(name))...)...)
		if aus, err := befehl.CombinedOutput(); err != nil {
			t.Fatalf("%s nicht erzeugbar: %v (%s)", name, err, aus)
		}
		return pfad(name)
	}
	x265 := []string{"-c:v", "libx265", "-preset", "ultrafast", "-x265-params", "log-level=error"}
	mit := func(a []string, b ...string) []string { return append(append([]string{}, a...), b...) }

	fertigMP4 := erzeugen("fertig.mp4", "1280x720", "3", mit(x265, "-tag:v", "hvc1", "-c:a", "aac")...)
	hevcMKV := erzeugen("serie.mkv", "1280x720", "3", mit(x265, "-c:a", "aac")...)
	hev1 := erzeugen("hev1.mp4", "1280x720", "3", mit(x265, "-tag:v", "hev1", "-c:a", "aac")...)
	kleinH264 := erzeugen("klein.av1.mp4", "720x540", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac")
	geprueft := erzeugen("geprueft.h264.mkv", "1280x720", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac")
	nurOpus := erzeugen("opus.mkv", "1280x720", "3", mit(x265, "-c:a", "libopus")...)
	aacUndOpus := erzeugen("zweiton.mkv", "1280x720", "3", mit(x265, "-map", "0", "-map", "1", "-map", "1",
		"-c:a:0", "aac", "-c:a:1", "libopus")...)
	mpeg2Lang := erzeugen("dvd.mpg", "1280x720", "31", "-c:v", "mpeg2video", "-q:v", "20", "-c:a", "mp2")

	a := &Ablauf{Einstellungen: e, Anzeige: NeueAnzeige()}
	faelle := []struct {
		name, quelle string
		status       string
		danach       string // wo das Ergebnis liegt ("" = keins)
		original     string // wo das Original danach liegt
	}{
		{"H.265 in MP4: fertig", fertigMP4, StatusUebersprungen, "", fertigMP4},
		{"H.265 in MKV: umpacken", hevcMKV, StatusUmgepackt, pfad("output/serie.h265.mp4"), pfad("originals/serie.mkv")},
		{"H.265 als hev1: Kennung richten", hev1, StatusUmgepackt, pfad("output/hev1.h265.mp4"), pfad("originals/hev1.mp4")},
		{"H.264 unter 720p in MP4: bleibt, Name zeigt H.264", kleinH264, StatusUebersprungen, "", pfad("klein.h264.mp4")},
		{"H.264 schon geprueft, MKV: umpacken", geprueft, StatusUmgepackt, pfad("output/geprueft.h264.mp4"), pfad("originals/geprueft.h264.mkv")},
		{"Opus allein: MP4, Opus wird AAC", nurOpus, StatusUmgepackt, pfad("output/opus.h265.mp4"), pfad("originals/opus.mkv")},
		{"AAC vorn, Opus dahinter: MP4, Opus wird AAC", aacUndOpus, StatusUmgepackt, pfad("output/zweiton.h265.mp4"), pfad("originals/zweiton.mkv")},
	}
	for _, f := range faelle {
		ergebnis := a.EineDatei(ctx, f.quelle)
		if ergebnis.Eintrag.Status != f.status {
			t.Errorf("%s: Status %q (%s), erwartet %q", f.name, ergebnis.Eintrag.Status, ergebnis.Eintrag.Meldung, f.status)
			continue
		}
		if f.danach != "" && kern.DateiGroesse(f.danach) == 0 {
			t.Errorf("%s: Ergebnis %s fehlt (%s)", f.name, f.danach, ergebnis.Eintrag.Meldung)
		}
		if kern.DateiGroesse(f.original) == 0 {
			t.Errorf("%s: Original nicht unter %s (%s)", f.name, f.original, ergebnis.Eintrag.Meldung)
		}
	}

	pruefen := func(datei, erwartet string) {
		t.Helper()
		info, err := kern.KopfdatenLesen(ffprobe, datei)
		if err != nil {
			t.Errorf("%s: %v", datei, err)
			return
		}
		var ton []string
		for _, spur := range info.Tonspuren {
			ton = append(ton, spur.Codec)
		}
		if bekommen := info.VideoCodec + "/" + info.VideoKennung + "/" + strings.Join(ton, ","); bekommen != erwartet {
			t.Errorf("%s: %s, erwartet %s", filepath.Base(datei), bekommen, erwartet)
		}
	}
	pruefen(pfad("output/serie.h265.mp4"), "hevc/hvc1/aac")
	pruefen(pfad("output/hev1.h265.mp4"), "hevc/hvc1/aac")
	pruefen(pfad("output/opus.h265.mp4"), "hevc/hvc1/aac") // Opus wird AAC, seit 0.27.0 wird alles MP4
	pruefen(pfad("output/zweiton.h265.mp4"), "hevc/hvc1/aac,aac")

	// H.264 in MP4, das sich nach der Messung nicht lohnt: bleibt liegen und
	// trägt danach das Prüfzeichen (seit 0.28.0) — beim nächsten Mal wird
	// nicht mehr gemessen.
	lohntNicht := erzeugen("lohnt-nicht.mp4", "1280x720", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac")
	lohntInfo, err := kern.KopfdatenLesen(ffprobe, lohntNicht)
	if err != nil {
		t.Fatal(err)
	}
	behalten := a.abschliessen(ctx, kern.Ergebnis{Ausgang: kern.LiegtRichtig, Grund: "lohnt nicht umzuwandeln: Test", Bleibt: kern.BleibtLohntNicht},
		geholteDatei{quellPfad: lohntNicht, info: lohntInfo, beginn: time.Now()}, e)
	if behalten.Eintrag.Status != StatusUebersprungen || kern.DateiGroesse(pfad("lohnt-nicht.cf.h264.mp4")) == 0 {
		t.Errorf("lohnt nicht: %q (%s), erwartet liegen lassen als lohnt-nicht.cf.h264.mp4",
			behalten.Eintrag.Status, behalten.Eintrag.Meldung)
	}
	if k := KandidatPruefen(pfad("lohnt-nicht.cf.h264.mp4"), e); k.Grund != kern.SchonGeprueft || !k.LiegtRichtig {
		t.Errorf("zweites Mal: SchonGeprueft erwartet, bekommen %q", k.Grund)
	}
	// Liegt eine Datei aus einem anderen Grund richtig (ohne Messung), zeigt
	// ihr Name nur den Codec; ".h264" allein heißt seit 0.28.0 nicht mehr
	// "geprüft".
	ohneMessung := erzeugen("ohne-messung.mp4", "1280x720", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac")
	ohneInfo, err := kern.KopfdatenLesen(ffprobe, ohneMessung)
	if err != nil {
		t.Fatal(err)
	}
	a.abschliessen(ctx, kern.Ergebnis{Ausgang: kern.LiegtRichtig, Grund: "schon im Ziel", Bleibt: kern.BleibtSchon},
		geholteDatei{quellPfad: ohneMessung, info: ohneInfo, beginn: time.Now()}, e)
	if kern.DateiGroesse(pfad("ohne-messung.h264.mp4")) == 0 {
		t.Error("ohne Messung: erwartet ohne-messung.h264.mp4, ohne Prüfzeichen")
	}
	if k := KandidatPruefen(pfad("ohne-messung.h264.mp4"), e); k.Grund == kern.SchonGeprueft {
		t.Error(".h264 ohne Prüfzeichen gilt als geprüft")
	}

	// Weder H.265 noch H.264: wird immer umgewandelt, ohne Mindestersparnis.
	if k := KandidatPruefen(mpeg2Lang, e); !k.Lohnt() || !k.ImmerUmwandeln {
		t.Errorf("MPEG-2: immer umwandeln erwartet, bekommen %q", k.Grund)
	}
	// Ein zweites Mal hineingezogen, ist alles in Sekunden erledigt.
	for _, datei := range []string{pfad("output/serie.h265.mp4"), pfad("klein.h264.mp4"), fertigMP4} {
		if k := KandidatPruefen(datei, e); !k.NurUmpacken() || !k.LiegtRichtig {
			t.Errorf("%s: muss fertig sein, bekommen %q", filepath.Base(datei), k.Grund)
		}
	}
}

// Wechsel mit echtem ffmpeg (seit 0.26.0): Ein kurzer AV1-Clip im
// hineingezogenen output-Ordner wird H.265 im selben Ordner, ohne Messung
// mit festem CRF. Umgekehrt wird mit codec=av1 ein kurzes H.265 zu AV1.
func TestWechselMitEchtemFFmpeg(t *testing.T) {
	ffmpeg := os.Getenv("SHRINKFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ctx := context.Background()
	ordner := t.TempDir()
	e := standardWerte()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	e.ArbeitsOrdner = filepath.Join(ordner, "arbeit")
	e.PlatzReserveGB = 0
	kern.CodecWerteAnwenden(&e)
	if err := os.MkdirAll(filepath.Join(ordner, "output"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(e.ArbeitsOrdner, 0o755); err != nil {
		t.Fatal(err)
	}
	erzeugen := func(pfad string, video ...string) string {
		befehl := exec.Command(ffmpeg, append(append([]string{"-nostdin", "-loglevel", "error", "-y",
			"-f", "lavfi", "-i", "testsrc2=size=1280x720:rate=25:duration=4",
			"-f", "lavfi", "-i", "sine=duration=4"}, video...), "-c:a", "aac", "-shortest", pfad)...)
		if aus, err := befehl.CombinedOutput(); err != nil {
			t.Fatalf("%s nicht erzeugbar: %v (%s)", pfad, err, aus)
		}
		return pfad
	}
	av1 := erzeugen(filepath.Join(ordner, "output", "clip.av1.mp4"), "-c:v", "libsvtav1", "-preset", "12")

	gefunden, err := VideoDateienSuchen([]string{filepath.Join(ordner, "output")}, e)
	if err != nil || len(gefunden) != 1 {
		t.Fatalf("Suche im output-Ordner: %v, %v", gefunden, err)
	}
	k := KandidatPruefen(av1, e)
	if !k.ImmerUmwandeln || !k.OhneMessung {
		t.Fatalf("kurzes AV1: immer umwandeln ohne Messung erwartet, bekommen %q", k.Grund)
	}
	a := &Ablauf{Einstellungen: e, Anzeige: NeueAnzeige()}
	ergebnis := a.EineDatei(ctx, av1)
	if ergebnis.Eintrag.Status != StatusErledigt || ergebnis.Eintrag.CRF != 18 {
		t.Fatalf("AV1 -> H.265: %q CRF %d (%s)", ergebnis.Eintrag.Status, ergebnis.Eintrag.CRF, ergebnis.Eintrag.Meldung)
	}
	ziel := filepath.Join(ordner, "output", "clip.h265.mp4")
	if info, err := kern.KopfdatenLesen(ffprobe, ziel); err != nil || info.VideoCodec != "hevc" {
		t.Errorf("Ergebnis %s: %+v, %v", ziel, info, err)
	}
	if kern.DateiGroesse(filepath.Join(ordner, "output", "originals", "clip.av1.mp4")) == 0 {
		t.Error("das AV1 liegt nicht in output/originals")
	}

	// Umgekehrt: codec=av1 macht aus H.265 immer AV1.
	e.Codec = kern.CodecAV1
	kern.CodecWerteAnwenden(&e)
	hevc := erzeugen(filepath.Join(ordner, "serie.mp4"), "-c:v", "libx265", "-preset", "ultrafast",
		"-x265-params", "log-level=error", "-tag:v", "hvc1")
	a = &Ablauf{Einstellungen: e, Anzeige: NeueAnzeige()}
	ergebnis = a.EineDatei(ctx, hevc)
	if ergebnis.Eintrag.Status != StatusErledigt {
		t.Fatalf("H.265 -> AV1: %q (%s)", ergebnis.Eintrag.Status, ergebnis.Eintrag.Meldung)
	}
	if info, err := kern.KopfdatenLesen(ffprobe, ergebnis.ErgebnisPfad); err != nil || info.VideoCodec != "av1" {
		t.Errorf("Ergebnis %s: %+v, %v", ergebnis.ErgebnisPfad, info, err)
	}
}

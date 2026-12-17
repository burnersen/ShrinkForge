// CloudForge (https://github.com/burnersen/cloudForge)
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

	"github.com/burnersen/cloudForge/cloudforge/kern"
)

func TestH264KennungSetzen(t *testing.T) {
	ordner := t.TempDir()
	pfad := func(name string) string { return filepath.Join(ordner, name) }
	for _, name := range []string{"film.mp4", "serie.H264.mp4", "alt.AV1.mkv"} {
		dateiAnlegen(t, pfad(name))
	}
	if neu, err := h264KennungSetzen(pfad("film.mp4")); err != nil || neu != pfad("film.h264.mp4") {
		t.Errorf("film.mp4: %s (%v)", neu, err)
	}
	if neu, err := h264KennungSetzen(pfad("serie.H264.mp4")); err != nil || neu != pfad("serie.H264.mp4") {
		t.Errorf("schon gekennzeichnet: %s (%v)", neu, err)
	}
	if neu, err := h264KennungSetzen(pfad("alt.AV1.mkv")); err != nil || neu != pfad("alt.h264.mkv") {
		t.Errorf("falsche Kennung muss dem Inhalt weichen: %s (%v)", neu, err)
	}
	// Ist der Name schon vergeben, bleibt alles, wie es ist.
	dateiAnlegen(t, pfad("film.av1.mp4"))
	if neu, err := h264KennungSetzen(pfad("film.av1.mp4")); err == nil || neu != pfad("film.av1.mp4") {
		t.Errorf("belegter Name: %s (%v)", neu, err)
	}
	if kern.DateiGroesse(pfad("film.h264.mp4")) == 0 || kern.DateiGroesse(pfad("film.av1.mp4")) == 0 {
		t.Error("eine Datei ist verschwunden")
	}
}

// Jeder Fall der Tabelle mit echten Dateien, durch den ganzen Ablauf einer
// Datei. Gemessen wird dabei nie: Was hier liegt, ist entweder fertig, wird
// nur umgepackt oder ist zu kurz. Dauert Sekunden.
func TestEntscheidungMitEchtemFFmpeg(t *testing.T) {
	ffmpeg := os.Getenv("CLOUDFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("CLOUDFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("CLOUDFORGE_TEST_FFMPEG und CLOUDFORGE_TEST_FFPROBE nicht gesetzt")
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
	// heisst danach .h264.mp4 — beim nächsten Mal wird nicht mehr gemessen.
	lohntNicht := erzeugen("lohnt-nicht.mp4", "1280x720", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac")
	lohntInfo, err := kern.KopfdatenLesen(ffprobe, lohntNicht)
	if err != nil {
		t.Fatal(err)
	}
	behalten := a.abschliessen(ctx, kern.Ergebnis{Ausgang: kern.LiegtRichtig, Grund: "lohnt nicht umzuwandeln: Test"},
		geholteDatei{quellPfad: lohntNicht, info: lohntInfo, beginn: time.Now()}, e)
	if behalten.Eintrag.Status != StatusUebersprungen || kern.DateiGroesse(pfad("lohnt-nicht.h264.mp4")) == 0 {
		t.Errorf("lohnt nicht: %q (%s), erwartet liegen lassen als lohnt-nicht.h264.mp4",
			behalten.Eintrag.Status, behalten.Eintrag.Meldung)
	}
	if k := KandidatPruefen(pfad("lohnt-nicht.h264.mp4"), e); k.Grund != kern.SchonGeprueft || !k.LiegtRichtig {
		t.Errorf("zweites Mal: SchonGeprueft erwartet, bekommen %q", k.Grund)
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
	ffmpeg := os.Getenv("CLOUDFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("CLOUDFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("CLOUDFORGE_TEST_FFMPEG und CLOUDFORGE_TEST_FFPROBE nicht gesetzt")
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

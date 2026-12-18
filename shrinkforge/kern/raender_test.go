// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCropdetectLesen(t *testing.T) {
	ausgabe := "[Parsed_cropdetect_0 @ 0x1] x1:0 x2:1919 y1:138 y2:941 w:1920 h:800 x:0 y:140 pts:1 t:0.04 crop=1920:800:0:140\n" +
		"[Parsed_cropdetect_0 @ 0x1] ... crop=1920:804:0:138\n"
	z, ok := cropdetectLesen(ausgabe)
	if !ok || z != (Zuschnitt{1920, 804, 0, 138}) {
		t.Errorf("gelesen %+v %v, erwartet der letzte Vorschlag", z, ok)
	}
	for _, schlecht := range []string{"", "nichts", "crop=-16:-16:8:8"} {
		if _, ok := cropdetectLesen(schlecht); ok {
			t.Errorf("%q darf keinen Schnitt liefern", schlecht)
		}
	}
}

func TestRaenderStellen(t *testing.T) {
	stellen := raenderStellen(1000, 9)
	if len(stellen) != 9 || stellen[0] != 100 || stellen[8] != 900-raenderProbeSek {
		t.Errorf("Stellen %v: zwischen 10 und 90 %% der Laufzeit", stellen)
	}
	if s := raenderStellen(3, 9); len(s) != 1 || s[0] != 0 {
		t.Errorf("kurzer Clip: %v", s)
	}
}

func TestRaenderAusProben(t *testing.T) {
	balken := Zuschnitt{1920, 800, 0, 140}
	t.Run("Breitbild", func(t *testing.T) {
		proben := []Zuschnitt{balken, balken, {1920, 802, 0, 139}, balken, {1920, 1080, 0, 0}}
		z, warum := raenderAusProben(proben, 1920, 1080)
		if warum != "" || z != balken {
			t.Errorf("%+v %q, erwartet %+v", z, warum, balken)
		}
	})
	t.Run("ungleich oben und unten: die kleinere Seite für beide", func(t *testing.T) {
		schief := Zuschnitt{1920, 800, 0, 150} // oben 150, unten 130
		z, _ := raenderAusProben([]Zuschnitt{schief, schief, schief}, 1920, 1080)
		if z != (Zuschnitt{1920, 820, 0, 130}) {
			t.Errorf("%+v: das Bild soll in der Mitte bleiben", z)
		}
	})
	t.Run("Formatwechsel (IMAX)", func(t *testing.T) {
		hoch := Zuschnitt{1920, 1080, 0, 0}
		z, warum := raenderAusProben([]Zuschnitt{balken, hoch, balken, hoch, balken, hoch}, 1920, 1080)
		if z.Gesetzt() || !strings.Contains(warum, "wechselt") {
			t.Errorf("%+v %q: bei wechselndem Format bleibt das Bild ganz", z, warum)
		}
	})
	t.Run("keine Ränder", func(t *testing.T) {
		voll := Zuschnitt{1920, 1080, 0, 0}
		if z, warum := raenderAusProben([]Zuschnitt{voll, voll}, 1920, 1080); z.Gesetzt() || warum != "keine Ränder" {
			t.Errorf("%+v %q", z, warum)
		}
	})
	if z, warum := raenderAusProben(nil, 1920, 1080); z.Gesetzt() || warum == "" {
		t.Errorf("ohne Proben: %+v %q", z, warum)
	}
}

// laufProbe spielt cropdetect: ohne Ausschnitt liefert sie je Stelle den
// Vorschlag aus vorschlaege (der Reihe nach), mit Ausschnitt textImBalken.
func laufProbe(vorschlaege []Zuschnitt, textImBalken Zuschnitt) (cropdetectLauf, *int) {
	n, balkenLaeufe := 0, 0
	return func(_ context.Context, _ float64, vorher string) (Zuschnitt, bool) {
		if vorher != "" {
			balkenLaeufe++
			return textImBalken, textImBalken.Gesetzt()
		}
		z := vorschlaege[n%len(vorschlaege)]
		n++
		return z, true
	}, &balkenLaeufe
}

func TestRaenderSuchen(t *testing.T) {
	ctx := context.Background()
	info := VideoInfo{Pfad: "film.mkv", Breite: 1920, Hoehe: 1080, DauerSek: 6000}
	balken := Zuschnitt{1920, 800, 0, 140}

	lauf, _ := laufProbe([]Zuschnitt{balken}, Zuschnitt{})
	if z, warum := raenderSuchen(ctx, info, lauf); z != balken {
		t.Errorf("Breitbild: %+v %q", z, warum)
	}

	mitPGS := info
	mitPGS.UntertitelCodecs = []string{"subrip", "hdmv_pgs_subtitle"}
	lauf, _ = laufProbe([]Zuschnitt{balken}, Zuschnitt{})
	if z, warum := raenderSuchen(ctx, mitPGS, lauf); z.Gesetzt() || !strings.Contains(warum, "PGS") {
		t.Errorf("Bild-Untertitel: %+v %q", z, warum)
	}

	duenn := Zuschnitt{1920, 1072, 0, 4}
	lauf, _ = laufProbe([]Zuschnitt{duenn}, Zuschnitt{})
	if z, warum := raenderSuchen(ctx, info, lauf); z.Gesetzt() || !strings.Contains(warum, "schmal") {
		t.Errorf("schmale Ränder: %+v %q", z, warum)
	}

	fast := Zuschnitt{1920, 400, 0, 340}
	lauf, _ = laufProbe([]Zuschnitt{fast}, Zuschnitt{})
	if z, warum := raenderSuchen(ctx, info, lauf); z.Gesetzt() || !strings.Contains(warum, "verdächtig") {
		t.Errorf("über die Hälfte weg: %+v %q", z, warum)
	}

	// Eingebrannte Untertitel: an zwei von neun Stellen reicht der Vorschlag
	// in den unteren Balken (zu wenige, um die Mehrheit zu kippen), und dort
	// steht mittig eine breite Zeile.
	mitText := Zuschnitt{1920, 880, 0, 140}
	neun := []Zuschnitt{balken, balken, mitText, balken, balken, balken, mitText, balken, balken}
	lauf, balkenLaeufe := laufProbe(neun, Zuschnitt{900, 40, 510, 50})
	if z, warum := raenderSuchen(ctx, info, lauf); z.Gesetzt() || !strings.Contains(warum, "eingebrannte Untertitel") {
		t.Errorf("Text im Balken: %+v %q", z, warum)
	}
	if *balkenLaeufe < untertitelTreffer {
		t.Errorf("nur %d Blicke in den Balken", *balkenLaeufe)
	}
	// Ein Logo am Rand ist keine Textzeile.
	lauf, _ = laufProbe(neun, Zuschnitt{120, 40, 1700, 50})
	if z, warum := raenderSuchen(ctx, info, lauf); z != balken {
		t.Errorf("Logo im Balken: %+v %q", z, warum)
	}
}

func TestFilterMitZuschnitt(t *testing.T) {
	e := Standard()
	info := VideoInfo{Breite: 3840, Hoehe: 2160, Zuschnitt: Zuschnitt{3840, 1600, 0, 280}}
	e.MaxAufloesung = 1080
	if b, h, v := ergebnisMasseFuer(info, e); b != 1920 || h != 800 || !v {
		t.Errorf("Ergebnis %dx%d %v, erwartet 1920x800 aus dem Ausschnitt", b, h, v)
	}
	if f := verkleinernFilter(info, e); f != "crop=3840:1600:0:280,scale=1920:800" {
		t.Errorf("Filter %q: erst schneiden, dann verkleinern", f)
	}
	info.Halbbilder = true
	if f := verkleinernFilter(info, e); !strings.HasPrefix(f, EntflechtenFilter+",crop=") {
		t.Errorf("Filter %q: bwdif zuerst", f)
	}
	info.Halbbilder = false
	e.MaxAufloesung = 0
	if f := verkleinernFilter(info, e); f != "crop=3840:1600:0:280" {
		t.Errorf("ohne Verkleinern: %q", f)
	}
	e.HEVCEncoderAktiv, e.MaxAufloesung = encoderNVENC, 1080
	if f, _ := karteVerkleinernFilter(info, e); f != "" {
		t.Errorf("scale_cuda schneidet nicht: %q", f)
	}
}

func TestFesterWert(t *testing.T) {
	e := Standard()
	if _, ok := FesterWert(e); ok {
		t.Fatal("ab Werk misst Auto-CQ")
	}
	e.FesterCRF, e.FesterCQ = 22, 28
	a, ok := FesterWert(e)
	if !ok || a.CRF != 22 || !a.Fest || !a.OhneMessung {
		t.Errorf("Prozessor: %+v %v", a, ok)
	}
	if !strings.Contains(AutoCQText(a), "fester Wert 22") {
		t.Errorf("Text %q", AutoCQText(a))
	}
	e.HEVCEncoderAktiv = encoderNVENC
	if a, ok := FesterWert(e); !ok || a.CRF != 28 {
		t.Errorf("Karte: %+v %v", a, ok)
	}
	e.FesterCQ = 0
	if _, ok := FesterWert(e); ok {
		t.Error("auf der Karte ohne festerCQ misst Auto-CQ, auch wenn festerCRF gesetzt ist")
	}
	// Kurze Clips: mit festem Wert wird nicht gemessen, also umgewandelt.
	e = Standard()
	e.FesterCRF = 22
	kurz := VideoInfo{VideoCodec: "h264", Breite: 1280, Hoehe: 720, DauerSek: 10, FPS: 25, VideoBitrateKbps: 20000, GroesseBytes: 25 << 20}
	if k := InhaltPruefen(kurz, e); !k.Lohnt() {
		t.Errorf("kurzer Clip mit festem Wert: %q", k.Grund)
	}
	if k := InhaltPruefen(kurz, Standard()); k.Grund != ZuKurz {
		t.Errorf("kurzer Clip mit Auto-CQ: %q", k.Grund)
	}
	for wert, gut := range map[int]bool{-1: false, 0: true, 28: true, 63: true, 64: false} {
		if FesterWertGueltig(wert) != gut {
			t.Errorf("FesterWertGueltig(%d) != %v", wert, gut)
		}
	}
}

// Mit echtem ffmpeg: ein Breitbildfilm mit schwarzen Balken in 10 bit (die
// Falle, in der NVENCForge an HDR-Filmen nie einen Balken fand), ganz
// verarbeitet: abgeschnitten, umgewandelt mit festem Wert.
func TestRaenderMitEchtemFFmpeg(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	quelle := filepath.Join(ordner, "breitbild.mkv")
	if aus, err := exec.Command(ffmpeg, "-nostdin", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=1280x544:rate=25:duration=40,pad=1280:720:0:88:black",
		"-c:v", "libx264", "-preset", "ultrafast", "-crf", "10", "-pix_fmt", "yuv420p10le", quelle).CombinedOutput(); err != nil {
		t.Fatalf("Quelle nicht erzeugbar: %v (%s)", err, aus)
	}
	info, err := KopfdatenLesen(ffprobe, quelle)
	if err != nil {
		t.Fatal(err)
	}
	z, warum := RaenderFinden(context.Background(), ffmpeg, info)
	if z != (Zuschnitt{1280, 544, 0, 88}) {
		t.Fatalf("gefunden %+v (%s), erwartet 1280x544 ab Zeile 88", z, warum)
	}

	e := Standard()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	e.Container = ContainerMP4
	e.RaenderAbschneiden, e.FesterCRF = true, 30
	CodecWerteAnwenden(&e)
	k := InhaltPruefen(info, e)
	if !k.Lohnt() {
		t.Fatalf("lohnt nicht: %q", k.Grund)
	}
	m := &wertemelderProbe{}
	e = Vorbereiten(k, e, quelle, m)
	ergebnis, err := Verarbeiten(context.Background(), Auftrag{Quelle: quelle, Arbeitsplatz: t.TempDir(), Kandidat: k,
		Einstellungen: e, Melder: m, OhneUmpacken: true})
	if err != nil {
		t.Fatal(err)
	}
	if ergebnis.Ausgang != Umgewandelt || !ergebnis.AutoCQ.Fest || ergebnis.AutoCQ.CRF != 30 || m.messungen != 0 {
		t.Fatalf("Ergebnis %+v, %d Messungen: mit festem Wert wird nicht gemessen", ergebnis, m.messungen)
	}
	neu, err := KopfdatenLesen(ffprobe, ergebnis.Datei)
	if err != nil || neu.Breite != 1280 || neu.Hoehe != 544 {
		t.Errorf("Ergebnis %dx%d (%v), erwartet 1280x544", neu.Breite, neu.Hoehe, err)
	}
	if !strings.Contains(strings.Join(m.zeilen, "\n"), "Ränder: schwarze Balken gefunden") {
		t.Errorf("Protokoll ohne die Ränder: %v", m.zeilen)
	}
}

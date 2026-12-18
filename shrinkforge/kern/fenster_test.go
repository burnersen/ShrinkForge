// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Pakete zählen ab dem Beginn der Datei, ohne pts gilt dts, und der
// angebrochene letzte Abschnitt fällt weg.
func TestAbschnitteAusPaketen(t *testing.T) {
	ausgabe := "packet,10.5,10.4,1000\n" +
		"packet,N/A,12.0,2000\n" + // ohne pts: die Dekodierzeit
		"packet,19.0,18.9,4000\n" +
		"packet,29.5,29.4,9999\n" + // im angebrochenen Rest (27 bis 30 s)
		"packet,x,y,5\n" +
		"packet,11,11,0\n" +
		"format,10.000000\n"
	abschnitte := abschnitteAusPaketen(ausgabe, 20, 9)
	if len(abschnitte) != 2 {
		t.Fatalf("2 volle Abschnitte erwartet, bekommen %+v", abschnitte)
	}
	// Beginn 10 s: 10,5 und 12 liegen bei 0,5 und 2 s, 19 bei 9 s.
	if want := float64(3000) * 8 / 1000 / 9; abschnitte[0].Kbps != want {
		t.Errorf("erster Abschnitt %.3f kbit/s, erwartet %.3f", abschnitte[0].Kbps, want)
	}
	if want := float64(4000) * 8 / 1000 / 9; abschnitte[1].Kbps != want || abschnitte[1].StartSek != 9 {
		t.Errorf("zweiter Abschnitt %+v, erwartet Start 9 mit %.3f kbit/s", abschnitte[1], want)
	}
	if abschnitteAusPaketen("", 100, 9) != nil {
		t.Error("ohne Pakete gibt es kein Profil")
	}
	if abschnitteAusPaketen(ausgabe, 5, 9) != nil {
		t.Error("eine Datei kürzer als ein Fenster hat kein Profil")
	}
}

func profilMit(anzahl int, laenge float64, kbps func(i int) float64) []Abschnitt {
	p := make([]Abschnitt, anzahl)
	for i := range p {
		p[i] = Abschnitt{StartSek: float64(i) * laenge, Kbps: kbps(i)}
	}
	return p
}

// Die schwerste Stelle ist immer dabei, die leichtesten nie, und Vorspann
// und Abspann (die äusseren 5 %) zählen nicht — auch nicht, wenn sie die
// schwersten sind.
func TestFensterGezieltNimmtDieSchwersteStelle(t *testing.T) {
	const laenge = 9.0
	// 100 Abschnitte, 900 s. Grundlast 4000, Abschnitt 61 ist die schwerste
	// Szene, 0 und 99 (Vorspann, Abspann) wären noch schwerer, 20 bis 29
	// sind schwarz.
	profil := profilMit(100, laenge, func(i int) float64 {
		switch {
		case i == 0 || i == 99:
			return 50000
		case i == 61:
			return 20000
		case i >= 20 && i < 30:
			return 100
		}
		return 4000 + float64(i%7)*300
	})
	fenster := FensterGezielt(profil, 900, 4, laenge)
	if len(fenster) != 4 {
		t.Fatalf("4 Fenster erwartet, bekommen %+v", fenster)
	}
	schwerste := false
	for i, f := range fenster {
		if f.LaengeSek != laenge {
			t.Errorf("Fenster %d: Länge %.1f, erwartet %.1f", i, f.LaengeSek, laenge)
		}
		if i > 0 && f.StartSek <= fenster[i-1].StartSek {
			t.Errorf("Fenster nicht nach der Zeit geordnet: %+v", fenster)
		}
		if f.StartSek < 900*profilRand || f.StartSek+f.LaengeSek > 900*(1-profilRand) {
			t.Errorf("Fenster %+v liegt in Vorspann oder Abspann", f)
		}
		if f.StartSek >= 180 && f.StartSek < 270 {
			t.Errorf("Fenster %+v liegt auf den schwarzen Bildern", f)
		}
		if f.StartSek == 61*laenge {
			schwerste = true
		}
	}
	if !schwerste {
		t.Errorf("die schwerste Szene (Start 549 s) fehlt: %+v", fenster)
	}
}

func TestFensterGezieltBleibtBeiFlachemProfil(t *testing.T) {
	flach := profilMit(100, 9, func(i int) float64 { return 4000 + float64(i%3)*100 })
	if f := FensterGezielt(flach, 900, 4, 9); f != nil {
		t.Errorf("flaches Profil: gleichmässig verteilen (nil), bekommen %+v", f)
	}
	kurz := profilMit(8, 9, func(i int) float64 { return float64(1000 * (i + 1)) })
	if f := FensterGezielt(kurz, 72, 4, 9); f != nil {
		t.Errorf("zu wenige Abschnitte zwischen den Rändern: nil erwartet, bekommen %+v", f)
	}
	if f := FensterGezielt(nil, 900, 4, 9); f != nil {
		t.Errorf("ohne Profil nil erwartet, bekommen %+v", f)
	}
}

// Ausgeschaltet oder ohne lesbares Profil gelten die gleichmässigen Fenster
// — ein Fehler beim Lesen bricht nichts ab.
func TestMessfensterFallenZurueck(t *testing.T) {
	info := VideoInfo{DauerSek: 1200}
	e := Standard()
	gleich := FensterWaehlen(info.DauerSek, e.MessfensterAnzahl, e.MessfensterSek)

	e.MessfensterGezielt = false
	f, gezielt, err := messfensterFuer(context.Background(), "egal.mkv", info, e)
	if err != nil || gezielt || len(f) != len(gleich) || f[0] != gleich[0] {
		t.Errorf("ausgeschaltet: gleichmässige Fenster erwartet, bekommen %+v %v %v", f, gezielt, err)
	}

	e.MessfensterGezielt = true
	e.FFprobePfad = filepath.Join(t.TempDir(), "gibt-es-nicht")
	f, gezielt, err = messfensterFuer(context.Background(), "egal.mkv", info, e)
	if err != nil || gezielt || len(f) != len(gleich) {
		t.Errorf("ohne ffprobe: gleichmässige Fenster ohne Fehler erwartet, bekommen %+v %v %v", f, gezielt, err)
	}

	ctx, abbrechen := context.WithCancel(context.Background())
	abbrechen()
	if _, _, err := messfensterFuer(ctx, "egal.mkv", info, e); err != ErrAbgebrochen {
		t.Errorf("abgebrochen: ErrAbgebrochen erwartet, bekommen %v", err)
	}
}

func TestStandardMisstGezielt(t *testing.T) {
	if !Standard().MessfensterGezielt {
		t.Error("gezielte Messfenster sind Standard (Nutzerwunsch 18.12.2026)")
	}
}

// Mit echtem ffmpeg: ein Film mit einer verrauschten (schweren) Szene bei
// 63 bis 72 s. Die gezielten Fenster müssen genau sie treffen.
func TestGezielteFensterMitEchtemFFmpeg(t *testing.T) {
	ffmpeg := os.Getenv("SHRINKFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	quelle := filepath.Join(t.TempDir(), "szene.mkv")
	erzeugen := exec.Command(ffmpeg, "-nostdin", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=size=320x240:rate=25:duration=120,"+
			"noise=alls=100:allf=t:enable='between(t,63,71.99)'",
		"-c:v", "libx264", "-preset", "ultrafast", "-g", "25", quelle)
	if ausgabe, err := erzeugen.CombinedOutput(); err != nil {
		t.Fatalf("Testvideo nicht erzeugbar: %v (%s)", err, ausgabe)
	}
	info, err := KopfdatenLesen(ffprobe, quelle)
	if err != nil {
		t.Fatal(err)
	}
	e := Standard()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	fenster, gezielt, err := messfensterFuer(context.Background(), quelle, info, e)
	if err != nil || !gezielt {
		t.Fatalf("gezielte Fenster erwartet, bekommen %+v %v %v", fenster, gezielt, err)
	}
	for _, f := range fenster {
		if f.StartSek == 63 {
			return
		}
	}
	t.Errorf("die verrauschte Szene (63 s) fehlt: %+v", fenster)
}

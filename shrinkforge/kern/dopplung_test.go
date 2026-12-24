// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"errors"
	"math"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDopplung(t *testing.T) {
	faelle := []struct {
		d       Dopplung
		filter  string
		nachher float64
		bilder  int // von 3000
	}{
		{Dopplung{5, 30}, "fps=30,decimate=cycle=5", 24, 2400},
		{Dopplung{5, 29.97}, "fps=30000/1001,decimate=cycle=5", 23.976, 2400},
		{Dopplung{6, 59.94006}, "fps=60000/1001,decimate=cycle=6", 49.95, 2500},
		{Dopplung{25, 25}, "fps=25,decimate=cycle=25", 24, 2880},
	}
	for _, f := range faelle {
		info := VideoInfo{FPS: f.d.FPS, Dopplung: f.d}
		if got := f.d.Filter(); got != f.filter {
			t.Errorf("%+v: Filter %q, erwartet %q", f.d, got, f.filter)
		}
		if got := info.ErgebnisFPS(); math.Abs(got-f.nachher) > 0.01 {
			t.Errorf("%+v: %.3f Bilder/s, erwartet %.3f", f.d, got, f.nachher)
		}
		if got := info.ergebnisBilder(3000); got != f.bilder {
			t.Errorf("%+v: %d Bilder, erwartet %d", f.d, got, f.bilder)
		}
	}
	heil := VideoInfo{FPS: 25}
	if heil.Dopplung.Gesetzt() || heil.ErgebnisFPS() != 25 || heil.ergebnisBilder(100) != 100 {
		t.Error("ohne Dopplung darf sich nichts ändern")
	}
}

// Doppelte Bilder fallen vor allem anderen weg, auf dem Prozessor: Die Karte
// kann das nicht. Ohne sie bleibt jeder Filter, wie er war.
func TestDopplungImFilter(t *testing.T) {
	e := Standard()
	e.MaxAufloesung = 1080
	info := VideoInfo{Breite: 3840, Hoehe: 2160, FPS: 30, VideoCodec: "h264"}
	ohne := verkleinernFilter(info, e)
	info.Dopplung = Dopplung{5, 30}
	if got := verkleinernFilter(info, e); got != "fps=30,decimate=cycle=5,"+ohne {
		t.Errorf("Filter %q", got)
	}
	if f, ok := karteVerkleinernFilter(info, e); ok || f != "" {
		t.Errorf("die Karte verkleinert trotzdem: %q", f)
	}
	args := EncodeArgumente(EncodeAuftrag{Quelle: "a.mp4", Ziel: "b.mp4", CRF: 22}, e)
	fest := EncodeArgumente(EncodeAuftrag{Quelle: "a.mp4", Ziel: "b.mp4", CRF: 22, FesteBildrate: true}, e)
	if !slices.Contains(args, "-enc_time_base:v") || slices.Contains(fest, "-enc_time_base:v") {
		t.Errorf("Zeitbasis: %v / %v", args, fest)
	}
}

func TestKandidatErzwingen(t *testing.T) {
	k := KandidatErzwingen(VideoInfo{VideoCodec: "hevc", DauerSek: 600})
	if !k.Lohnt() || !k.ImmerUmwandeln || k.OhneMessung || k.NurUmpacken() {
		t.Errorf("H.265 mit doppelten Bildern: %+v", k)
	}
	if k = KandidatErzwingen(VideoInfo{DauerSek: 10}); !k.Lohnt() || !k.OhneMessung {
		t.Errorf("kurz: %+v", k)
	}
	if k = KandidatErzwingen(VideoInfo{DolbyVision: true, DolbyVisionProfil: 5, DauerSek: 600}); k.Lohnt() {
		t.Error("Dolby Vision Profil 5 lässt sich nicht umwandeln")
	}
}

func TestBefehlLesen(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("keine sh")
	}
	var aus, fehler []string
	sammeln := func(fehlerausgabe bool, text string) {
		if fehlerausgabe {
			fehler = append(fehler, text)
		} else {
			aus = append(aus, text)
		}
	}
	err = BefehlLesen(context.Background(), sh, []string{"-c", "echo eins; echo zwei; echo drei >&2; exit 3"}, sammeln)
	var ende *exec.ExitError
	if !errors.As(err, &ende) || ende.ExitCode() != 3 {
		t.Errorf("Ende: %v", err)
	}
	if strings.Join(aus, ",") != "eins,zwei" || strings.Join(fehler, ",") != "drei" {
		t.Errorf("Zeilen %q / %q", aus, fehler)
	}
	// Ein Abbruch endet gleich, auch wenn ein Kind des Programms weiterläuft
	// und die Leitungen offen hält (unter Windows tut das schon "exec").
	for _, skript := range []string{"exec sleep 60", "sleep 30; true"} {
		ctx, abbrechen := context.WithTimeout(context.Background(), 200*time.Millisecond)
		beginn := time.Now()
		if err := BefehlLesen(ctx, sh, []string{"-c", skript}, sammeln); err == nil || time.Since(beginn) > 15*time.Second {
			t.Errorf("Abbruch von %q: %v nach %v", skript, err, time.Since(beginn))
		}
		abbrechen()
	}
}

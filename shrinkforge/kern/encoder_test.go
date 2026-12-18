// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"slices"
	"strings"
	"testing"
)

// Echte Ausgabe von ffmpeg n8.1 mit -progress pipe:1, ein Block.
const echterFortschrittsBlock = `frame=1502
fps=24.61
stream_0_0_q=32.0
bitrate=1834.5kbits/s
total_size=6881280
out_time_us=30040000
out_time_ms=30040000
out_time=00:00:30.040000
dup_frames=0
drop_frames=0
speed=0.492x
progress=continue`

func TestFfmpegFortschrittLiestEchtenBlock(t *testing.T) {
	var f ffmpegFortschritt
	gemeldet := 0
	for _, zeile := range strings.Split(echterFortschrittsBlock, "\n") {
		if f.zeileLesen(zeile) {
			gemeldet++
		}
	}

	if gemeldet != 1 {
		t.Errorf("ein Block soll genau einmal gemeldet werden, waren %d", gemeldet)
	}
	if f.zeitSek != 30.04 {
		t.Errorf("Zeit 30,04 s erwartet, bekommen %v", f.zeitSek)
	}
	if f.tempo != 0.492 {
		t.Errorf("Tempo 0,492 erwartet, bekommen %v", f.tempo)
	}
	// Seit 0.7.0 für die Übersicht wie bei NVENCForge:
	if f.bild != 1502 || f.bilderProSek != 24.61 || f.bitrateKbps != 1834.5 || f.bytes != 6881280 {
		t.Errorf("Bild/fps/Bitrate/Groesse falsch gelesen: %d / %v / %v / %d",
			f.bild, f.bilderProSek, f.bitrateKbps, f.bytes)
	}
}

func TestFfmpegFortschrittUebersteht(t *testing.T) {
	// Ganz am Anfang schreibt ffmpeg "N/A" — das darf nichts kaputt machen
	// und die letzten guten Werte nicht überschreiben.
	f := ffmpegFortschritt{zeitSek: 12, tempo: 0.5, bild: 300, bilderProSek: 60, bitrateKbps: 5000, bytes: 4096}
	for _, zeile := range []string{
		"out_time_us=N/A", "speed=N/A", "speed=  0x", "Unsinn", "", "=leer",
		"frame=0", "fps=0.00", "bitrate=N/A", "total_size=N/A",
	} {
		f.zeileLesen(zeile)
	}
	if f.zeitSek != 12 || f.tempo != 0.5 {
		t.Errorf("gute Werte wurden ueberschrieben: Zeit %v, Tempo %v", f.zeitSek, f.tempo)
	}
	if f.bild != 300 || f.bilderProSek != 60 || f.bitrateKbps != 5000 || f.bytes != 4096 {
		t.Errorf("gute Werte wurden ueberschrieben: %d / %v / %v / %d", f.bild, f.bilderProSek, f.bitrateKbps, f.bytes)
	}
	if !f.zeileLesen("progress=end") {
		t.Error("das Ende eines Blocks wurde nicht erkannt")
	}
}

func TestVideoArgumenteNehmenDieBittiefe(t *testing.T) {
	faelle := []struct {
		bittiefe int
		format   string
	}{
		{8, "yuv420p"},
		{10, "yuv420p10le"},
	}

	for _, fall := range faelle {
		e := Standard()
		e.Bittiefe = fall.bittiefe
		args := videoArgumente(30, e, false)

		stelle := slices.Index(args, "-pix_fmt")
		if stelle < 0 || stelle+1 >= len(args) {
			t.Fatalf("bittiefe=%d: kein -pix_fmt in %v", fall.bittiefe, args)
		}
		if args[stelle+1] != fall.format {
			t.Errorf("bittiefe=%d: %s erwartet, bekommen %s", fall.bittiefe, fall.format, args[stelle+1])
		}
	}
}

// Sind beide Schalter aus, muss SVT-AV1 genau dasselbe bekommen wie bis 0.9.0
// — sonst änderten sich die Ergebnisse, ohne dass der Nutzer etwas schaltet.
// Stärke und Oktil (seit 0.18.0) gehen nur mit dem Variance Boost mit.
func TestSvtParameterNennenNurEingeschalteteSchalter(t *testing.T) {
	faelle := []struct {
		varianceBoost, tune0 bool
		staerke, oktil       int
		erwartet             string
	}{
		{false, false, 2, 5, "lp=6"},
		{false, true, 3, 7, "lp=6:tune=0"}, // Feinregler ohne Variance Boost wirken nicht
		{true, false, 2, 5, "lp=6:enable-variance-boost=1:variance-boost-strength=2:variance-octile=5"},
		{true, true, 3, 7, "lp=6:tune=0:enable-variance-boost=1:variance-boost-strength=3:variance-octile=7"},
	}
	for _, fall := range faelle {
		e := Standard()
		e.Codec = CodecAV1
		e.VarianceBoost, e.Tune0 = fall.varianceBoost, fall.tune0
		e.VarianceBoostStaerke, e.VarianceOktil = fall.staerke, fall.oktil

		args := videoArgumente(30, e, false)
		stelle := slices.Index(args, "-svtav1-params")
		if stelle < 0 || stelle+1 >= len(args) {
			t.Fatalf("kein -svtav1-params in %v", args)
		}
		if args[stelle+1] != fall.erwartet {
			t.Errorf("Variance Boost %v (%d/%d), tune 0 %v: %q erwartet, bekommen %q",
				fall.varianceBoost, fall.staerke, fall.oktil, fall.tune0, fall.erwartet, args[stelle+1])
		}
	}
}

func TestUmpackenKopiertDasBild(t *testing.T) {
	e := Standard()
	e.VarianceBoost, e.Tune0 = true, true // dürfen beim Umpacken keine Rolle spielen
	auftrag := EncodeAuftrag{Quelle: "q.mp4", Ziel: "z.mkv", Umpacken: true,
		UntertitelCodecs: []string{"subrip"}}
	args := EncodeArgumente(auftrag, e)

	stelle := slices.Index(args, "-c:v")
	if stelle < 0 || args[stelle+1] != "copy" {
		t.Errorf("-c:v copy erwartet: %v", args)
	}
	for _, darfNicht := range []string{"-crf", "-svtav1-params", "-preset", videoCodec} {
		if slices.Contains(args, darfNicht) {
			t.Errorf("%s gehört nicht zum Umpacken: %v", darfNicht, args)
		}
	}
	for _, muss := range []string{"0:a?", "0:s:0", "0:t?", "-map_chapters", "-c:s:0"} {
		if !slices.Contains(args, muss) {
			t.Errorf("%s fehlt — Ton, Untertitel und Kapitel müssen mit: %v", muss, args)
		}
	}
}

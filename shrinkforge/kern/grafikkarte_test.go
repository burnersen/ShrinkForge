// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// simulierteKarte nimmt Probebilder an oder lehnt sie ab, wie eine echte
// Karte es täte — ohne Karte und ohne ffmpeg (wie NVENCForges
// gpuprobe_test.go).
type simulierteKarte struct {
	hevc, av1      bool
	maxLookahead   int // grösster Lookahead, den sie annimmt
	maxBFrames     int
	bRef, multiAQ  bool
	versuche       int
	gesehenAV1Args []string
}

func (k *simulierteKarte) versuch(args []string) error {
	k.versuche++
	switch wertNach(args, "-c:v") {
	case EncoderAV1NVENC:
		k.gesehenAV1Args = args
		if !k.av1 {
			return errors.New("av1_nvenc: no capable devices found")
		}
		return nil
	case encoderNVENC:
	default:
		return errors.New("unerwarteter Encoder")
	}
	if !k.hevc {
		return errors.New("hevc_nvenc: no capable devices found")
	}
	if la := wertNach(args, "-rc-lookahead"); la != "" && atoi(la) > k.maxLookahead {
		return errors.New("lookahead zu gross")
	}
	if bf := wertNach(args, "-bf"); bf != "" && atoi(bf) > k.maxBFrames {
		return errors.New("zu viele B-Frames")
	}
	if slices.Contains(args, "-b_ref_mode") && !k.bRef {
		return errors.New("b_ref_mode nicht unterstuetzt")
	}
	if slices.Contains(args, "-multipass") && !k.multiAQ {
		return errors.New("multipass nicht unterstuetzt")
	}
	return nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func alleKennen(string) bool { return true }

func TestKarteWaehlen(t *testing.T) {
	faelle := []struct {
		name  string
		karte simulierteKarte
		kennt func(string) bool
		will  Karte
	}{
		{"keine Karte, ffmpeg listet NVENC trotzdem (BtbN)", simulierteKarte{}, alleKennen, Karte{}},
		{"ffmpeg ohne NVENC", simulierteKarte{hevc: true, av1: true, maxLookahead: 32, maxBFrames: 5, bRef: true, multiAQ: true},
			func(string) bool { return false }, Karte{}},
		{"RTX 40: alles", simulierteKarte{hevc: true, av1: true, maxLookahead: 32, maxBFrames: 5, bRef: true, multiAQ: true},
			alleKennen, Karte{HEVC: true, AV1: true, Lookahead: 32, BFrames: 5, BRefMode: true, MultipassAQ: true}},
		{"RTX 20: kein AV1", simulierteKarte{hevc: true, maxLookahead: 32, maxBFrames: 5, bRef: true, multiAQ: true},
			alleKennen, Karte{HEVC: true, Lookahead: 32, BFrames: 5, BRefMode: true, MultipassAQ: true}},
		{"GTX 1650: keine B-Frames (NVENCForge #8)", simulierteKarte{hevc: true, maxLookahead: 32, multiAQ: true},
			alleKennen, Karte{HEVC: true, Lookahead: 32, MultipassAQ: true}},
		{"Pascal: kein Multipass, 3 B-Frames, keine Referenz", simulierteKarte{hevc: true, maxLookahead: 32, maxBFrames: 3},
			alleKennen, Karte{HEVC: true, Lookahead: 32, BFrames: 3}},
		{"kleiner Speicher: Lookahead 8", simulierteKarte{hevc: true, maxLookahead: 8, maxBFrames: 5, bRef: true, multiAQ: true},
			alleKennen, Karte{HEVC: true, Lookahead: 8, BFrames: 5, BRefMode: true, MultipassAQ: true}},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			e := Standard()
			k := f.karte
			if got := waehleKarte(e, f.kennt, k.versuch); got != f.will {
				t.Errorf("Karte %+v, erwartet %+v", got, f.will)
			}
		})
	}
}

// Eine Karte, die alles kann, kostet genau eine Probe für H.265 und eine
// für AV1 — der Normalfall darf nicht jedes Merkmal einzeln abfragen.
func TestKarteNormalfallEineProbe(t *testing.T) {
	k := simulierteKarte{hevc: true, av1: true, maxLookahead: 32, maxBFrames: 5, bRef: true, multiAQ: true}
	waehleKarte(Standard(), alleKennen, k.versuch)
	if k.versuche != 2 {
		t.Errorf("%d Proben, erwartet 2", k.versuche)
	}
}

func TestKarteNurProzessor(t *testing.T) {
	e := Standard()
	e.HEVCEncoder = HEVCEncoderX265
	k := simulierteKarte{hevc: true, av1: true}
	if got := waehleKarte(e, alleKennen, k.versuch); got != (Karte{}) || k.versuche != 0 {
		t.Errorf("nur Prozessor: Karte %+v nach %d Proben", got, k.versuche)
	}
}

func TestKarteErzwungen(t *testing.T) {
	e := Standard()
	e.HEVCEncoder = HEVCEncoderNVENC
	k := simulierteKarte{} // die Probe scheitert
	got := waehleKarte(e, func(string) bool { return false }, k.versuch)
	if !got.HEVC || got.BFrames != nvencBFrames || got.AV1 {
		t.Errorf("erzwungen: %+v", got)
	}
}

// Die Probe nimmt Preset und Bittiefe des echten Encodes.
func TestKartenProbeWieDerEchteEncode(t *testing.T) {
	e := Standard()
	e.NVENCPreset, e.Bittiefe = "p7", 8
	k := simulierteKarte{hevc: true, av1: true, maxLookahead: 32, maxBFrames: 5, bRef: true, multiAQ: true}
	waehleKarte(e, alleKennen, k.versuch)
	if wertNach(k.gesehenAV1Args, "-preset") != "p7" || wertNach(k.gesehenAV1Args, "-pix_fmt") != "yuv420p" {
		t.Errorf("AV1-Probe: %v", k.gesehenAV1Args)
	}
}

// Auf der Karte gilt ihre eigene Skala; die Werte der INI bleiben, wo die
// INI sie liest.
func TestKarteEinstellenSkala(t *testing.T) {
	hevc := Standard()
	CodecWerteAnwenden(&hevc)
	av1Vorher := hevc.AV1Anker()
	karteEinstellen(&hevc, volleKarte())
	if hevc.HEVCEncoderAktiv != encoderNVENC || hevc.AV1EncoderAktiv != EncoderSVTAV1 {
		t.Fatalf("Encoder: %q %q", hevc.HEVCEncoderAktiv, hevc.AV1EncoderAktiv)
	}
	if got := [4]int{hevc.AnkerNiedrig, hevc.AnkerHoch, hevc.CRFMin, hevc.CRFMax}; got != skalaHEVCNVENC {
		t.Errorf("H.265 auf der Karte: %v", got)
	}
	if hevc.HEVCAnkerNiedrig != 18 || hevc.HEVCAnkerHoch != 26 || hevc.AV1Anker() != av1Vorher {
		t.Errorf("INI-Werte veraendert: %d/%d %v", hevc.HEVCAnkerNiedrig, hevc.HEVCAnkerHoch, hevc.AV1Anker())
	}
	if FesterCRF(hevc).CRF != 26 {
		t.Errorf("fester CQ fuer kurze Clips: %d", FesterCRF(hevc).CRF)
	}

	av1 := Standard()
	av1.Codec = CodecAV1
	CodecWerteAnwenden(&av1)
	vorher := av1.AV1Anker()
	k := volleKarte()
	k.AV1 = true
	karteEinstellen(&av1, k)
	if got := [4]int{av1.AnkerNiedrig, av1.AnkerHoch, av1.CRFMin, av1.CRFMax}; got != skalaAV1NVENC {
		t.Errorf("AV1 auf der Karte: %v", got)
	}
	if av1.AV1Anker() != vorher {
		t.Errorf("AV1-Werte der INI verloren: %v statt %v", av1.AV1Anker(), vorher)
	}

	// AV1 ohne AV1 auf der Karte (RTX 20): SVT-AV1 mit seiner Skala.
	ohne := Standard()
	ohne.Codec = CodecAV1
	CodecWerteAnwenden(&ohne)
	karteEinstellen(&ohne, volleKarte())
	if AufKarte(ohne) || ohne.AnkerNiedrig != Standard().AnkerNiedrig || ohne.HEVCEncoderAktiv != encoderNVENC {
		t.Errorf("AV1 ohne Karte: %+v", ohne)
	}
	if EncoderName(ohne) != "SVT-AV1 (CPU)" || EncoderPreset(ohne) != "9" {
		t.Errorf("Anzeige: %q %q", EncoderName(ohne), EncoderPreset(ohne))
	}
}

func TestNVENCArgumente(t *testing.T) {
	e := Standard()
	CodecWerteAnwenden(&e)
	karteEinstellen(&e, volleKarte())
	e.bildRate = 25
	args := videoArgumente(28, e, true)
	for angabe, wert := range map[string]string{"-c:v": encoderNVENC, "-cq": "28", "-preset": "p5", "-tune": "hq",
		"-rc-lookahead": "32", "-bf": "5", "-b_ref_mode": "2", "-multipass": "qres", "-temporal-aq": "1",
		"-aq-strength": "2", "-pix_fmt": "p010le", "-profile:v": "main10", "-g": "50", "-b:v": "0"} {
		if got := wertNach(args, angabe); got != wert {
			t.Errorf("%s = %q, erwartet %q (%v)", angabe, got, wert, args)
		}
	}
	for _, nie := range []string{"-maxrate", "-dolbyvision", "-x265-params", "-crf"} {
		if slices.Contains(args, nie) {
			t.Errorf("%s gehoert nicht zu NVENC: %v", nie, args)
		}
	}

	// Was die Karte nicht kann, fehlt.
	e.Karte = Karte{HEVC: true, Lookahead: 16}
	args = videoArgumente(28, e, false)
	for _, nie := range []string{"-bf", "-b_ref_mode", "-multipass", "-temporal-aq"} {
		if slices.Contains(args, nie) {
			t.Errorf("%s trotz Karte ohne: %v", nie, args)
		}
	}
	if wertNach(args, "-rc-lookahead") != "16" {
		t.Errorf("Lookahead: %v", args)
	}

	a := Standard()
	a.Codec, a.AV1EncoderAktiv, a.Bittiefe, a.NVENCPreset, a.bildRate = CodecAV1, EncoderAV1NVENC, 8, "p6", 30
	args = videoArgumente(30, a, true)
	for angabe, wert := range map[string]string{"-c:v": EncoderAV1NVENC, "-cq": "30", "-preset": "p6",
		"-pix_fmt": "yuv420p", "-g": "60", "-multipass": "qres"} {
		if got := wertNach(args, angabe); got != wert {
			t.Errorf("AV1 %s = %q, erwartet %q (%v)", angabe, got, wert, args)
		}
	}
	for _, nie := range []string{"-bf", "-svtav1-params", "-dolbyvision", "-profile:v"} {
		if slices.Contains(args, nie) {
			t.Errorf("AV1 auf der Karte mit %s: %v", nie, args)
		}
	}
	if EncoderName(a) != "NVENC AV1 (Grafikkarte)" || EncoderPreset(a) != "p6" {
		t.Errorf("Anzeige: %q %q", EncoderName(a), EncoderPreset(a))
	}
}

func TestKarteEntpackenNurSicher(t *testing.T) {
	karte := Standard()
	karte.HEVCEncoderAktiv = encoderNVENC
	faelle := []struct {
		e     Einstellungen
		codec string
		kbps  int
		will  bool
	}{
		{karte, "h264", 8000, true},
		{karte, "HEVC", 50000, true},
		{karte, "hevc", 50001, false}, // Sicherheitsventil (NVENCForge: Treiber riss bei 400 Mbit/s)
		{karte, "h264", 0, false},     // unbekannte Bitrate
		{karte, "mpeg2video", 8000, false},
		{karte, "vc1", 8000, false},
		{Standard(), "h264", 8000, false}, // Prozessor kodiert
	}
	for _, f := range faelle {
		if got := KarteEntpacken(f.e, VideoInfo{VideoCodec: f.codec, VideoBitrateKbps: f.kbps}); got != f.will {
			t.Errorf("%s %d kbit/s (%q): %v", f.codec, f.kbps, f.e.HEVCEncoderAktiv, got)
		}
	}
}

func TestEncodeArgumenteEntpacken(t *testing.T) {
	e := Standard()
	e.HEVCEncoderAktiv = encoderNVENC
	args := EncodeArgumente(EncodeAuftrag{Quelle: "q.mkv", Ziel: "z.mp4", CRF: 26, KarteEntpacken: true}, e)
	i, j := slices.Index(args, "-hwaccel"), slices.Index(args, "-i")
	if i < 0 || args[i+1] != "cuda" || i > j {
		t.Errorf("-hwaccel cuda muss vor -i stehen: %v", args)
	}
	if slices.Contains(args, "-hwaccel_output_format") {
		t.Errorf("die Bilder sollen in den Arbeitsspeicher zurueck: %v", args)
	}
	for _, a := range []EncodeAuftrag{
		{Quelle: "q.mkv", Ziel: "z.mp4", KarteEntpacken: false},
		{Quelle: "q.mkv", Ziel: "z.mp4", KarteEntpacken: true, Umpacken: true},
		{Quelle: "q.mkv", Ziel: "z.mkv", KarteEntpacken: true, NurVideo: true},
	} {
		if args := EncodeArgumente(a, e); slices.Contains(args, "-hwaccel") {
			t.Errorf("%+v: %v", a, args)
		}
	}
}

// Scheitert das Entpacken auf der Karte, läuft derselbe Encode mit dem
// Prozessor noch einmal — mit einem ffmpeg, das -hwaccel ablehnt.
func TestKodierenFaelltAufProzessorZurueck(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Shell-Skript als ffmpeg")
	}
	ordner := t.TempDir()
	protokoll := filepath.Join(ordner, "aufrufe")
	ffmpeg := filepath.Join(ordner, "ffmpeg")
	skript := "#!/bin/sh\necho \"$*\" >> '" + protokoll + "'\nfor a in \"$@\"; do\n  [ \"$a\" = -hwaccel ] && { echo 'No device available for decoder' >&2; exit 1; }\n  letztes=\"$a\"\ndone\n: > \"$letztes\"\n"
	if err := os.WriteFile(ffmpeg, []byte(skript), 0o755); err != nil {
		t.Fatal(err)
	}
	e := Standard()
	e.FFmpegPfad, e.HEVCEncoderAktiv = ffmpeg, encoderNVENC
	ziel := filepath.Join(ordner, "z.mp4")
	if err := Kodieren(context.Background(), EncodeAuftrag{Quelle: "q.mkv", Ziel: ziel, CRF: 26, KarteEntpacken: true}, e, 0, nil); err != nil {
		t.Fatalf("Rueckfall auf den Prozessor: %v", err)
	}
	inhalt, _ := os.ReadFile(protokoll)
	zeilen := strings.Split(strings.TrimSpace(string(inhalt)), "\n")
	if len(zeilen) != 2 || !strings.Contains(zeilen[0], "-hwaccel cuda") || strings.Contains(zeilen[1], "-hwaccel") {
		t.Errorf("Aufrufe: %q", zeilen)
	}
	if _, err := os.Stat(ziel); err != nil {
		t.Errorf("kein Ergebnis: %v", err)
	}

	// Ein Fehler ohne Karte bleibt ein Fehler, ohne zweiten Versuch.
	os.Remove(protokoll)
	e.FFmpegPfad = filepath.Join(ordner, "gibtsnicht")
	if err := Kodieren(context.Background(), EncodeAuftrag{Quelle: "q.mkv", Ziel: ziel, CRF: 26}, e, 0, nil); err == nil {
		t.Error("Fehler verschluckt")
	}
}

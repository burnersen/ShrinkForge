// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Die drei Teile aus NVENCForge (seit 0.31.0): Hänge-Wächter,
// Rückfall-Kaskade und Halbbilder mit bwdif.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// scheinFFmpeg legt ein Shell-Skript als ffmpeg an, das jeden Aufruf in eine
// Datei schreibt. koerper läuft danach mit den Argumenten in "$*".
func scheinFFmpeg(t *testing.T, koerper string) (ffmpeg, protokoll string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Shell-Skript als ffmpeg")
	}
	ordner := t.TempDir()
	protokoll = filepath.Join(ordner, "aufrufe")
	ffmpeg = filepath.Join(ordner, "ffmpeg")
	skript := "#!/bin/sh\necho \"$*\" >> '" + protokoll + "'\nfor a in \"$@\"; do letztes=\"$a\"; done\n" + koerper
	if err := os.WriteFile(ffmpeg, []byte(skript), 0o755); err != nil {
		t.Fatal(err)
	}
	return ffmpeg, protokoll
}

func aufrufe(t *testing.T, protokoll string) []string {
	t.Helper()
	inhalt, _ := os.ReadFile(protokoll)
	return strings.Split(strings.TrimSpace(string(inhalt)), "\n")
}

func TestHaengeWaechter(t *testing.T) {
	ffmpeg, _ := scheinFFmpeg(t, "printf 'frame=10\\nout_time_us=400000\\nprogress=continue\\n'\nexec sleep 30\n")
	alt := haengeGrenze
	haengeGrenze = 300 * time.Millisecond
	defer func() { haengeGrenze = alt }()

	e := Standard()
	e.FFmpegPfad = ffmpeg
	beginn := time.Now()
	var staende int
	err := Kodieren(context.Background(), EncodeAuftrag{Quelle: "q.mkv", Ziel: filepath.Join(t.TempDir(), "z.mkv"), CRF: 26},
		e, 60, func(Stand) { staende++ })
	if !errors.Is(err, ErrHaengt) {
		t.Fatalf("Fehler %v, erwartet ErrHaengt", err)
	}
	if d := time.Since(beginn); d > 10*time.Second {
		t.Errorf("erst nach %v beendet", d)
	}
	if staende != 1 {
		t.Errorf("%d Stände gemeldet", staende)
	}
}

// Ein ffmpeg, das gleichmässig weiterrechnet, hängt nicht, auch wenn der
// ganze Lauf länger dauert als die Grenze.
func TestHaengeWaechterLaesstArbeitendeLaufen(t *testing.T) {
	ffmpeg, _ := scheinFFmpeg(t, "for i in 1 2 3 4 5 6; do printf \"frame=$i\\nprogress=continue\\n\"; sleep 0.1; done\n: > \"$letztes\"\n")
	alt := haengeGrenze
	haengeGrenze = 300 * time.Millisecond
	defer func() { haengeGrenze = alt }()

	e := Standard()
	e.FFmpegPfad = ffmpeg
	if err := Kodieren(context.Background(), EncodeAuftrag{Quelle: "q.mkv", Ziel: filepath.Join(t.TempDir(), "z.mkv"), CRF: 26},
		e, 60, func(Stand) {}); err != nil {
		t.Fatal(err)
	}
}

func TestKaskadeOhneUntertitel(t *testing.T) {
	ffmpeg, protokoll := scheinFFmpeg(t, "case \"$*\" in *0:s:0*) echo 'Subtitle encoding currently only possible from text to text' >&2; exit 1;; esac\n: > \"$letztes\"\n")
	e := Standard()
	e.FFmpegPfad = ffmpeg
	var hinweise []string
	a := EncodeAuftrag{Quelle: "q.mkv", Ziel: filepath.Join(t.TempDir(), "z.mkv"), CRF: 26,
		UntertitelCodecs: []string{"hdmv_pgs_subtitle"}, Tonspuren: []Tonspur{{Codec: "aac", Kanaele: 2}},
		Hinweis: func(s string) { hinweise = append(hinweise, s) }}
	if err := Kodieren(context.Background(), a, e, 0, nil); err != nil {
		t.Fatal(err)
	}
	zeilen := aufrufe(t, protokoll)
	if len(zeilen) != 2 || strings.Contains(zeilen[1], "0:s:") || strings.Contains(zeilen[1], "0:t?") {
		t.Errorf("Aufrufe %q", zeilen)
	}
	if len(hinweise) != 2 || !strings.Contains(hinweise[0], "ohne Untertitel") || !strings.HasPrefix(hinweise[1], "Das hat geklappt") {
		t.Errorf("Hinweise %q", hinweise)
	}
}

// Scheitert ein kopierter Originalton, hilft erst die AAC-Stufe.
func TestKaskadeNurAACTon(t *testing.T) {
	ffmpeg, protokoll := scheinFFmpeg(t, "case \"$*\" in *'-c:a:2 copy'*) echo 'dca: invalid audio frame' >&2; exit 1;; esac\n: > \"$letztes\"\n")
	e := Standard()
	e.FFmpegPfad = ffmpeg
	// MKV: DTS 5.1 wird AAC Stereo, AAC 5.1 und bleibt als Original (Kopie).
	a := EncodeAuftrag{Quelle: "q.mkv", Ziel: filepath.Join(t.TempDir(), "z.mkv"), CRF: 26,
		UntertitelCodecs: []string{"subrip"}, Tonspuren: []Tonspur{{Codec: "dts", Kanaele: 6}}}
	if err := Kodieren(context.Background(), a, e, 0, nil); err != nil {
		t.Fatal(err)
	}
	zeilen := aufrufe(t, protokoll)
	if len(zeilen) != 3 || strings.Contains(zeilen[2], "-c:a:2") || !strings.Contains(zeilen[2], "-c:a:1 aac") {
		t.Errorf("Aufrufe %q", zeilen)
	}
}

// Ein Fehler des Bild-Encoders wird nicht wiederholt, und ohne Ton geht es nie.
func TestKaskadeNichtBeiBildFehlern(t *testing.T) {
	ffmpeg, protokoll := scheinFFmpeg(t, "echo '[libx265 @ 0x1] Cannot open libx265 encoder' >&2\nexit 1\n")
	e := Standard()
	e.FFmpegPfad = ffmpeg
	a := EncodeAuftrag{Quelle: "q.mkv", Ziel: filepath.Join(t.TempDir(), "z.mkv"), CRF: 26,
		UntertitelCodecs: []string{"subrip"}, Tonspuren: []Tonspur{{Codec: "dts", Kanaele: 6}}}
	if err := Kodieren(context.Background(), a, e, 0, nil); err == nil {
		t.Fatal("Fehler verschluckt")
	}
	if zeilen := aufrufe(t, protokoll); len(zeilen) != 1 {
		t.Errorf("Aufrufe %q", zeilen)
	}

	os.Remove(protokoll)
	ffmpeg2, protokoll2 := scheinFFmpeg(t, "echo 'Error while decoding stream #0:1' >&2\nexit 1\n")
	e.FFmpegPfad = ffmpeg2
	if err := Kodieren(context.Background(), a, e, 0, nil); err == nil {
		t.Fatal("Fehler verschluckt")
	}
	for _, z := range aufrufe(t, protokoll2) {
		if !strings.Contains(z, "0:a:") {
			t.Errorf("ein Versuch ohne Ton: %q", z)
		}
	}
	if zeilen := aufrufe(t, protokoll2); len(zeilen) != 3 {
		t.Errorf("%d Aufrufe, erwartet 3", len(zeilen))
	}
}

func TestKaskadeStufen(t *testing.T) {
	mkv := "z.mkv"
	if s := kaskade(EncodeAuftrag{Ziel: mkv}); len(s) != 0 {
		t.Errorf("ohne Untertitel und Ton: %+v", s)
	}
	if s := kaskade(EncodeAuftrag{Ziel: mkv, Tonspuren: []Tonspur{{Codec: "aac", Kanaele: 2}}}); len(s) != 0 {
		t.Errorf("nur AAC Stereo: %+v", s)
	}
	if s := kaskade(EncodeAuftrag{Ziel: "z.mp4", UntertitelCodecs: []string{"subrip"}, Tonspuren: []Tonspur{{Codec: "ac3", Kanaele: 6}}}); len(s) != 2 {
		t.Errorf("MP4 mit AC-3 (bleibt als Kopie): %+v", s)
	}
	if s := kaskade(EncodeAuftrag{Ziel: mkv, NurVideo: true, UntertitelCodecs: []string{"subrip"}}); len(s) != 0 {
		t.Errorf("nur Video: %+v", s)
	}
}

func TestHalbbilderWerdenUmgewandelt(t *testing.T) {
	e := Standard()
	info := VideoInfo{VideoCodec: "h264", Breite: 1920, Hoehe: 1080, FPS: 25, DauerSek: 3600,
		VideoBitrateKbps: 20000, GroesseBytes: 9e9, Halbbilder: true}
	k := InhaltPruefen(info, e)
	if !k.Lohnt() || k.Grund == Halbbilder {
		t.Fatalf("Halbbilder: %+v", k)
	}
	if f := verkleinernFilter(info, e); f != EntflechtenFilter {
		t.Errorf("Filter %q", f)
	}
	e.MaxAufloesung = 720
	if f := verkleinernFilter(info, e); !strings.HasPrefix(f, EntflechtenFilter+",scale=") {
		t.Errorf("Filter beim Verkleinern %q", f)
	}
	if f, _ := karteVerkleinernFilter(info, e); f != "" {
		t.Errorf("bei Halbbildern verkleinert der Prozessor, nicht die Karte: %q", f)
	}
	info.Halbbilder = false
	if f := verkleinernFilter(info, Standard()); f != "" {
		t.Errorf("Vollbilder ohne Verkleinern: %q", f)
	}
}

// Mit echtem ffmpeg: eine Aufnahme mit Halbbildern wird gemessen,
// umgewandelt, geprüft und ist danach aus Vollbildern.
func TestHalbbilderMitEchtemFFmpeg(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	quelle := filepath.Join(ordner, "tv.mkv")
	if aus, err := exec.Command(ffmpeg, "-nostdin", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=1280x720:rate=25:duration=32", "-f", "lavfi", "-i", "sine=duration=32",
		"-vf", "interlace", "-c:v", "libx264", "-preset", "ultrafast", "-crf", "8", "-flags", "+ilme+ildct", "-field_order", "tt",
		"-c:a", "aac", "-shortest", quelle).CombinedOutput(); err != nil {
		t.Fatalf("Quelle nicht erzeugbar: %v (%s)", err, aus)
	}
	e := Standard()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	e.Container = ContainerMP4
	CodecWerteAnwenden(&e)
	info, err := KopfdatenLesen(ffprobe, quelle)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Halbbilder {
		t.Fatalf("die Quelle muss Halbbilder haben: %+v", info)
	}
	k := InhaltPruefen(info, e)
	if !k.Lohnt() {
		t.Fatalf("Quelle lohnt nicht: %q", k.Grund)
	}
	m := &wertemelderProbe{}
	e = Vorbereiten(k, e, quelle, m)
	ergebnis, err := Verarbeiten(context.Background(), Auftrag{Quelle: quelle, Arbeitsplatz: t.TempDir(), Kandidat: k,
		Einstellungen: e, Melder: m, OhneUmpacken: true})
	if err != nil {
		t.Fatal(err)
	}
	if ergebnis.Ausgang != Umgewandelt {
		t.Fatalf("Ergebnis %+v", ergebnis)
	}
	neu, err := KopfdatenLesen(ffprobe, ergebnis.Datei)
	if err != nil || neu.Halbbilder || neu.VideoCodec != CodecHEVC {
		t.Errorf("Ergebnis: %+v (%v)", neu, err)
	}
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

var vierKQuelle = VideoInfo{Breite: 3840, Hoehe: 2160}

func karteMit1080(nachschaerfen float64, bittiefe int) Einstellungen {
	e := Standard()
	e.Codec = CodecHEVC
	e.HEVCEncoderAktiv = encoderNVENC
	e.MaxAufloesung = 1080
	e.Nachschaerfen = nachschaerfen
	e.Bittiefe = bittiefe
	return e
}

// Nachschärfen ist Standard aus (Nutzer 18.12.2026: kostet schon auf der
// Karte Zeit) und gilt nur beim Verkleinern, wie in NVENCForge.
func TestNachschaerfenNurBeimVerkleinern(t *testing.T) {
	if Standard().Nachschaerfen != 0 {
		t.Error("Nachschärfen muss Standard aus sein")
	}
	e := Standard()
	e.MaxAufloesung = 1080
	if f := verkleinernFilter(vierKQuelle, e); f != "scale=1920:1080" {
		t.Errorf("ohne Schärfen und ohne Karte bleibt der Filter wie bis 0.29.0: %q", f)
	}
	e.Nachschaerfen = NachschaerfenNVENCForge
	if f := verkleinernFilter(vierKQuelle, e); f != "scale=1920:1080,cas=strength=0.4" {
		t.Errorf("mit Schärfen: %q", f)
	}
	if f := verkleinernFilter(VideoInfo{Breite: 1920, Hoehe: 1080}, e); f != "" {
		t.Errorf("ohne Verkleinern wird nie geschärft: %q", f)
	}
	for wert, gut := range map[float64]bool{0: true, 0.4: true, 1: true, -0.1: false, 1.5: false} {
		if NachschaerfenGueltig(wert) != gut {
			t.Errorf("NachschaerfenGueltig(%v) = %v", wert, !gut)
		}
	}
}

// Rechnet die Karte, schneidet auch der Prozessor die Messproben mit Lanczos
// zu — wie scale_cuda, damit die Messung das Bild des Encodes sieht.
func TestVerkleinernAufDerKarte(t *testing.T) {
	e := karteMit1080(0, 10)
	if f := verkleinernFilter(vierKQuelle, e); f != "scale=1920:1080:flags=lanczos" {
		t.Errorf("Prozessor-Filter neben der Karte: %q", f)
	}
	f, oben := karteVerkleinernFilter(vierKQuelle, e)
	if f != "scale_cuda=1920:1080:interp_algo=lanczos:format=p010le" || !oben {
		t.Errorf("10 Bit ohne Schärfen: %q, bleibt oben %v", f, oben)
	}
	e = karteMit1080(0.4, 8)
	f, oben = karteVerkleinernFilter(vierKQuelle, e)
	if f != "scale_cuda=1920:1080:interp_algo=lanczos:format=nv12,hwdownload,format=nv12,cas=strength=0.4,format=yuv420p" || oben {
		t.Errorf("8 Bit mit Schärfen: %q, bleibt oben %v", f, oben)
	}
	if f, _ := karteVerkleinernFilter(VideoInfo{Breite: 1920, Hoehe: 1080}, e); f != "" {
		t.Errorf("nichts zu verkleinern: %q", f)
	}
}

func TestEncodeArgumenteVerkleinernAufDerKarte(t *testing.T) {
	e := karteMit1080(0, 10)
	kartenFilter, oben := karteVerkleinernFilter(vierKQuelle, e)
	auftrag := EncodeAuftrag{Quelle: "q.mkv", Ziel: "z.mp4", CRF: 26, KarteEntpacken: true,
		Verkleinern: verkleinernFilter(vierKQuelle, e), KarteVerkleinern: kartenFilter, BildAufKarte: oben}
	args := EncodeArgumente(auftrag, e)
	text := strings.Join(args, " ")
	if !strings.Contains(text, "-hwaccel cuda -hwaccel_output_format cuda -i q.mkv") {
		t.Errorf("die Bilder müssen im Grafikspeicher bleiben: %s", text)
	}
	if i := slices.Index(args, "-vf"); i < 0 || args[i+1] != kartenFilter {
		t.Errorf("der Filter der Karte fehlt: %s", text)
	}
	if slices.Contains(args, "-pix_fmt") {
		t.Errorf("Bilder im Grafikspeicher vertragen kein -pix_fmt: %s", text)
	}

	// Mit Schärfen kommt das Bild zurück, -pix_fmt bleibt.
	e = karteMit1080(0.4, 10)
	auftrag.KarteVerkleinern, auftrag.BildAufKarte = karteVerkleinernFilter(vierKQuelle, e)
	if args := EncodeArgumente(auftrag, e); !slices.Contains(args, "-pix_fmt") {
		t.Errorf("mit Schärfen gehört -pix_fmt dazu: %v", args)
	}

	// Der Rückfall auf den Prozessor nimmt den Filter des Prozessors.
	auftrag.KarteEntpacken = false
	args = EncodeArgumente(auftrag, e)
	if slices.Contains(args, "-hwaccel") || slices.Contains(args, "-hwaccel_output_format") {
		t.Errorf("ohne Karte kein -hwaccel: %v", args)
	}
	if i := slices.Index(args, "-vf"); i < 0 || args[i+1] != auftrag.Verkleinern {
		t.Errorf("der Prozessor verkleinert: %v", args)
	}
}

// Scheitert die Karte beim Verkleinern, verkleinert der Prozessor.
func TestKodierenVerkleinertNachRueckfallMitDemProzessor(t *testing.T) {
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
	e := karteMit1080(0, 10)
	e.FFmpegPfad = ffmpeg
	kartenFilter, oben := karteVerkleinernFilter(vierKQuelle, e)
	auftrag := EncodeAuftrag{Quelle: "q.mkv", Ziel: filepath.Join(ordner, "z.mp4"), CRF: 26, KarteEntpacken: true,
		Verkleinern: verkleinernFilter(vierKQuelle, e), KarteVerkleinern: kartenFilter, BildAufKarte: oben}
	if err := Kodieren(context.Background(), auftrag, e, 0, nil); err != nil {
		t.Fatalf("Rückfall: %v", err)
	}
	inhalt, _ := os.ReadFile(protokoll)
	zeilen := strings.Split(strings.TrimSpace(string(inhalt)), "\n")
	if len(zeilen) != 2 || !strings.Contains(zeilen[0], "scale_cuda") ||
		strings.Contains(zeilen[1], "scale_cuda") || !strings.Contains(zeilen[1], "-vf scale=1920:1080:flags=lanczos") ||
		!strings.Contains(zeilen[1], "-pix_fmt p010le") {
		t.Errorf("Aufrufe: %q", zeilen)
	}
}

func TestOhnePixelFormat(t *testing.T) {
	got := ohnePixelFormat([]string{"-c:v", "x", "-pix_fmt", "p010le", "-cq", "26"})
	if strings.Join(got, " ") != "-c:v x -cq 26" {
		t.Errorf("%v", got)
	}
}

// Mit echtem ffmpeg: Verkleinern mit Nachschärfen läuft durch (cas gibt es in
// jeder Fassung, die CloudForge lädt) und liefert die kleinere Grösse.
func TestNachschaerfenMitEchtemFFmpeg(t *testing.T) {
	ffmpeg := os.Getenv("SHRINKFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	quelle := filepath.Join(ordner, "q.mkv")
	erzeugen := exec.Command(ffmpeg, "-nostdin", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=size=1920x1080:rate=25:duration=1",
		"-c:v", "libx264", "-preset", "ultrafast", quelle)
	if ausgabe, err := erzeugen.CombinedOutput(); err != nil {
		t.Fatalf("Testvideo nicht erzeugbar: %v (%s)", err, ausgabe)
	}
	info, err := KopfdatenLesen(ffprobe, quelle)
	if err != nil {
		t.Fatal(err)
	}
	e := Standard()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	e.MaxAufloesung, e.Nachschaerfen = 720, NachschaerfenNVENCForge
	ziel := filepath.Join(ordner, "z.mkv")
	auftrag := EncodeAuftrag{Quelle: quelle, Ziel: ziel, CRF: 45, Verkleinern: verkleinernFilter(info, e)}
	if !strings.Contains(auftrag.Verkleinern, "cas=") {
		t.Fatalf("kein Nachschärfen im Filter: %q", auftrag.Verkleinern)
	}
	if err := Kodieren(context.Background(), auftrag, e, 0, nil); err != nil {
		t.Fatalf("Umwandeln: %v", err)
	}
	ergebnis, err := KopfdatenLesen(ffprobe, ziel)
	if err != nil {
		t.Fatal(err)
	}
	if ergebnis.Breite != 1280 || ergebnis.Hoehe != 720 {
		t.Errorf("Ergebnis %dx%d, erwartet 1280x720", ergebnis.Breite, ergebnis.Hoehe)
	}
}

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

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// Ohne eigene Liste gelten die Standardphrasen; eine eigene Datei gewinnt.
func TestReinigerListe(t *testing.T) {
	ini := filepath.Join(t.TempDir(), "shrinkforge.ini")
	if p := reinigerPhrasen(ini); len(p) == 0 {
		t.Fatal("keine Standardphrasen")
	}
	if err := os.WriteFile(reinigerPfad(ini), []byte("# Kopf\nwerbung\n=2017\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p := reinigerPhrasen(ini); strings.Join(p, "|") != "werbung|=2017" {
		t.Errorf("Phrasen %q", p)
	}
}

func TestDavinciUnbekannteArt(t *testing.T) {
	err := davinciStarten(context.Background(), "quatsch", []string{"x.mkv"}, "", filepath.Join(t.TempDir(), "a.ini"), kern.Einstellungen{})
	if err == nil || !strings.Contains(err.Error(), "split") {
		t.Errorf("Fehler %v", err)
	}
}

// Der ganze Weg von "-davinci split" und "-davinci join" mit echtem FFmpeg:
// 1:1 auseinander, 1:1 wieder zusammen, nichts gereinigt.
func TestSplitJoinLaufEcht(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	srt := filepath.Join(ordner, "q.srt")
	os.WriteFile(srt, []byte("1\n00:00:00,500 --> 00:00:01,500\n<i>Werbung: XY</i>\n"), 0o644)
	film := filepath.Join(ordner, "Film.2024.mkv")
	if aus, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc=size=320x240:rate=25:duration=2",
		"-f", "lavfi", "-i", "sine=duration=2", "-i", srt, "-map", "0", "-map", "1", "-map", "2",
		"-c:v", "libx264", "-preset", "ultrafast", "-c:a", "ac3", "-c:s", "srt",
		"-metadata:s:a:0", "language=deu", "-metadata:s:s:0", "language=ger", film).CombinedOutput(); err != nil {
		t.Fatalf("Testfilm: %v %s", err, aus)
	}
	os.Remove(srt)
	e := kern.Einstellungen{FFmpegPfad: ffmpeg, FFprobePfad: ffprobe, TonSprache: "deu"}
	ini := filepath.Join(t.TempDir(), "shrinkforge.ini")
	ctx := context.Background()
	if err := davinciStarten(ctx, "split", []string{film}, "", ini, e); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"Film.2024.NoSound.mkv", "Film.2024.ger.ac3", "Film.2024.ger.srt"} {
		if _, err := os.Stat(filepath.Join(ordner, n)); err != nil {
			t.Errorf("fehlt: %s", n)
		}
	}
	if err := davinciStarten(ctx, "join", []string{ordner}, "", ini, e); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(ordner, "Film.2024.joined.mkv")); err != nil {
		t.Errorf("kein Ergebnis: %v", err)
	}
	text, _ := os.ReadFile(filepath.Join(ordner, "Film.2024.ger.srt"))
	if !strings.Contains(string(text), "Werbung: XY") {
		t.Errorf("Split/Join hat gereinigt: %q", text)
	}
}

// Die Seite speichert eine eigene Liste; leer gespeichert gilt wieder die Standardliste.
func TestReinigerSetzen(t *testing.T) {
	p := &programmAnbindung{iniPfad: filepath.Join(t.TempDir(), "shrinkforge.ini")}
	if err := p.ReinigerSetzen("eigen\r\n=genau"); err != nil {
		t.Fatal(err)
	}
	if got := reinigerPhrasen(p.iniPfad); strings.Join(got, "|") != "eigen|=genau" {
		t.Errorf("eigene Liste %q", got)
	}
	if err := p.ReinigerSetzen("  \n"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.Reiniger(), "# Untertitel-Reiniger") {
		t.Errorf("nicht zurück auf Standard: %q", p.Reiniger())
	}
	if err := p.ReinigerSetzen(strings.Repeat("x", 70<<10)); err == nil {
		t.Error("zu lange Liste angenommen")
	}
}

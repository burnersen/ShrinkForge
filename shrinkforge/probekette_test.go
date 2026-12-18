// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// Die Vorauswahl mit echtem ffprobe: ein Video unter 720p wird ohne Messung nur
// umgepackt (seit 0.12.0), ein 720p-Video nicht — auch wenn es kürzer ist als
// die Mindestdauer fürs Messen, gilt für das kleine die Umpack-Regel.
func TestKandidatPruefenKleinesVideoNurUmpacken(t *testing.T) {
	ffmpeg := os.Getenv("SHRINKFORGE_TEST_FFMPEG")
	ffprobe := os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	e := standardWerte()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe

	erzeugen := func(name, groesse string) string {
		pfad := filepath.Join(ordner, name)
		befehl := exec.Command(ffmpeg, "-nostdin", "-loglevel", "error",
			"-f", "lavfi", "-i", "testsrc2=size="+groesse+":rate=25:duration=5",
			"-c:v", "libx264", "-preset", "ultrafast", pfad)
		if ausgabe, err := befehl.CombinedOutput(); err != nil {
			t.Fatalf("Testvideo %s nicht erzeugbar: %v (%s)", groesse, err, ausgabe)
		}
		return pfad
	}

	klein := KandidatPruefen(erzeugen("klein.mp4", "720x540"), e)
	if klein.Grund != kern.KleineAufloesung || !klein.NurUmpacken() {
		t.Errorf("720x540: Umpacken wegen kleiner Aufloesung erwartet, bekommen %q (Fehler %v)",
			klein.Grund, klein.Fehler)
	}
	hd := KandidatPruefen(erzeugen("hd.mp4", "1280x720"), e)
	if hd.Grund == kern.KleineAufloesung {
		t.Errorf("1280x720 darf nicht als klein gelten")
	}
}

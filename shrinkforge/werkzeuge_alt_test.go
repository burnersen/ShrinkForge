// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

func TestAlteLinuxFassung(t *testing.T) {
	for text, alt := range map[string]bool{
		"ffmpeg version n8.1.2-21-g1a2b3c4d5e-20261015 Copyright":    true,
		"ffprobe version n8.1-7-g1a2b3c4d5e-20260901 Copyright":      true,
		"ffmpeg version n9.0.2-39-g1a2b3c4d5e-20261031 Copyright":    true,
		"ffmpeg version n9.1-7-gb19b76de55-20261130 Copyright":       false, // geprüft
		"ffmpeg version n7.1.5-3-g1a2b3c4d5e-20261031 Copyright":     false, // nie von uns
		"ffmpeg version 8.1.2-static https://johnvansickle.com/":     false,
		"ffmpeg version 9.0.2-full_build-www.gyan.dev Copyright":     false,
		"ffmpeg version N-121000-g1a2b3c4d5e-20261031 Copyright (c)": false,
	} {
		if alteLinuxFassung.MatchString(text) != alt {
			t.Errorf("%q: erwartet %v", text, alt)
		}
	}
}

func TestBekannteDatei(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "ffmpeg.exe")
	if err := os.WriteFile(pfad, []byte("ALT"), 0o755); err != nil {
		t.Fatal(err)
	}
	summe := sha256.Sum256([]byte("ALT"))
	bekannt := map[int64]string{3: hex.EncodeToString(summe[:])}
	if !bekannteDatei(pfad, bekannt) {
		t.Error("die alte Datei nicht erkannt")
	}
	// Gleich gross, aber selbst hineingelegt.
	if err := os.WriteFile(pfad, []byte("NEU"), 0o755); err != nil {
		t.Fatal(err)
	}
	if bekannteDatei(pfad, bekannt) {
		t.Error("eine fremde Datei gilt als alt")
	}
}

// TestWerkzeugeVeraltet: nur im eigenen Ordner und nur einmal.
func TestWerkzeugeVeraltet(t *testing.T) {
	if runtime.GOOS != "linux" || !werkzeugeLadbar {
		t.Skip("braucht Shell-Skripte als ffmpeg")
	}
	ordner := t.TempDir()
	e := kern.Einstellungen{FFmpegPfad: filepath.Join(ordner, "ffmpeg"), FFprobePfad: filepath.Join(ordner, "ffprobe")}
	schreiben := func(pfad, fassung string) {
		t.Helper()
		if err := os.WriteFile(pfad, []byte("#!/bin/sh\necho '"+filepath.Base(pfad)+" version "+fassung+" Copyright'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	schreiben(e.FFmpegPfad, "n9.1-7-gb19b76de55-20261130")
	schreiben(e.FFprobePfad, "n9.1-7-gb19b76de55-20261130")
	if werkzeugeVeraltet(ordner, e) {
		t.Error("9.1 gilt als alt")
	}
	schreiben(e.FFprobePfad, "n8.1.2-21-g1a2b3c4d5e-20261015")
	if !werkzeugeVeraltet(ordner, e) {
		t.Error("ein altes ffprobe allein nicht erkannt")
	}
	if werkzeugeVeraltet(t.TempDir(), e) {
		t.Error("ffmpeg ausserhalb des eigenen Ordners gehoert dem Nutzer")
	}
	if err := abgeloestMerken(ordner); err != nil {
		t.Fatal(err)
	}
	if werkzeugeVeraltet(ordner, e) {
		t.Error("nach dem Abloesen wird nichts mehr von selbst getauscht")
	}
}

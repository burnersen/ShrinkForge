// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRuhendeDateien(t *testing.T) {
	ordner := t.TempDir()
	jetzt := time.Now()
	alt := filepath.Join(ordner, "alt.mkv")
	neu := filepath.Join(ordner, "laedt.mkv")
	for _, p := range []string{alt, neu} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chtimes(alt, jetzt.Add(-time.Minute), jetzt.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	ruhig, wachsend := ruhendeDateien([]string{alt, neu, filepath.Join(ordner, "weg.mkv")}, jetzt, ruhezeit)
	if len(ruhig) != 1 || ruhig[0] != alt || wachsend != 1 {
		t.Errorf("ruhig %v, wachsend %d", ruhig, wachsend)
	}
}

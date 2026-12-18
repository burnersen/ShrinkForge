// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSRTReinigen(t *testing.T) {
	roh := "\uFEFF1\n00:00:01,000 --> 00:00:02,000\n<i>Hallo</i> {\\an8}Welt &amp; du\n\n" +
		"2\n00:00:02,000 --> 00:00:03,500\nUntertitel von XY\n\n" +
		"00:00:03,500 --> 00:00:04,000\nohne Nummer\n\nzweiter Absatz\n\n" +
		"4\n00:00:05,000 --> 00:00:06,000\n\u00ADweich\u200B\n\n" +
		"5\n00:00:07,000 --> 00:00:08,000\n2017\n\n" +
		"6\n00:00:09,000 --> 00:00:10,000\nIm Jahr 2017\n"
	text, weg, ok := SRTReinigen([]byte(roh), PhrasenLesen("# Kommentar\nUntertitel\n=2017\n"))
	if !ok || weg != 2 {
		t.Fatalf("ok %v, weg %d", ok, weg)
	}
	want := "1\r\n00:00:01,000 --> 00:00:02,000\r\nHallo Welt & du\r\n\r\n" +
		"2\r\n00:00:03,500 --> 00:00:04,000\r\nohne Nummer\r\nzweiter Absatz\r\n\r\n" +
		"3\r\n00:00:05,000 --> 00:00:06,000\r\nweich\r\n\r\n" +
		"4\r\n00:00:09,000 --> 00:00:10,000\r\nIm Jahr 2017\r\n"
	if text != want {
		t.Errorf("\n%q\nerwartet\n%q", text, want)
	}
}

// Ein Block, der genau dort anfängt, wo der vorige endet, rückt 1 ms nach hinten.
func TestSRTMikroAbstand(t *testing.T) {
	text, _, _ := SRTReinigen([]byte("1\n00:00:01,000 --> 00:00:02,000\na\n\n2\n00:00:02,000 --> 00:00:03,000\nb\n"), nil)
	if !strings.Contains(text, "00:00:02,001 --> 00:00:03,000") {
		t.Errorf("%q", text)
	}
}

// Windows-1252 wird erkannt und als UTF-8 geschrieben.
func TestSRTWindows1252(t *testing.T) {
	text, _, ok := SRTReinigen([]byte("1\n00:00:01,000 --> 00:00:02,000\n\x84Gr\xfc\xdfe\x93 \x80\n"), nil)
	if !ok || !strings.Contains(text, "„Grüße“ €") {
		t.Errorf("%q", text)
	}
}

// Bliebe nichts übrig, bleibt die Datei, wie sie ist.
func TestSRTDateiBleibtWennAllesWegFiele(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "a.srt")
	inhalt := "1\n00:00:01,000 --> 00:00:02,000\nwhisper\n"
	if err := os.WriteFile(pfad, []byte(inhalt), 0o644); err != nil {
		t.Fatal(err)
	}
	if weg, err := SRTDateiReinigen(pfad, StandardPhrasen); err != nil || weg != 0 {
		t.Fatalf("%d %v", weg, err)
	}
	if neu, _ := os.ReadFile(pfad); string(neu) != inhalt {
		t.Errorf("verändert: %q", neu)
	}
	if err := os.WriteFile(pfad, []byte("1\n00:00:01,000 --> 00:00:02,000\n<b>gut</b>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SRTDateiReinigen(pfad, StandardPhrasen); err != nil {
		t.Fatal(err)
	}
	if neu, _ := os.ReadFile(pfad); string(neu) != "1\r\n00:00:01,000 --> 00:00:02,000\r\ngut\r\n" {
		t.Errorf("%q", neu)
	}
}

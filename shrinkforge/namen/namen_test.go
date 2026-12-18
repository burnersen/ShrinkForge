// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package namen

import "testing"

// Das Paket ist die eine Stelle der Namensregeln; CloudForge (namen_test.go
// im Hauptpaket) und CryptBridge-v2 verlassen sich auf genau diese Namen.
func TestBereinigen(t *testing.T) {
	for _, fall := range []struct{ roh, erwartet string }{
		{"Anna.Beispiel.--.@Studio.--.Ein.Titel,.Teil.2,.XY1234.--.2023-08-20.720p",
			"Anna.Beispiel.Studio.Ein.Titel.Teil.2.XY1234.2023.08.20.720p"},
		{"Mein Film (2020) [1080p]", "Mein.Film.2020.1080p"},
		{"video.(1)", "video.1"},
		{"Film.2019.1080p.WEB-DL.x264", "Film.2019.1080p.x264"},
		{"mp4", ""},
	} {
		if got := Bereinigen(fall.roh); got != fall.erwartet {
			t.Errorf("%q: bekommen %q, erwartet %q", fall.roh, got, fall.erwartet)
		}
	}
}

// Kennungen fallen vom Ende, auch mehrere und in jeder Schreibweise: der Name
// soll zeigen, was jetzt drin ist, nicht den Verlauf.
func TestKennungenEntfernen(t *testing.T) {
	for roh, erwartet := range map[string]string{
		"Film.AV1.h265":      "Film",
		"video.h265.mp4.av1": "video.h265.mp4",
		"Film.remux":         "Film",
		"Film.h264.Teil":     "Film.h264.Teil",
		".h265":              ".h265", // nichts davor: bleibt
		"Kein.Kennzeichen":   "Kein.Kennzeichen",
	} {
		if got := KennungenEntfernen(roh); got != erwartet {
			t.Errorf("%q: bekommen %q, erwartet %q", roh, got, erwartet)
		}
	}
}

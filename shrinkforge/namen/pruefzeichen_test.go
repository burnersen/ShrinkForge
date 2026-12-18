// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package namen

import "testing"

func TestPruefzeichenAnSeinemPlatz(t *testing.T) {
	for name, traegt := range map[string]bool{
		"Big.Film.2024.cf.1080p.h264":       true,
		"Big.Film.2024.CF.1080p.hdr.h264":   true,
		"film.cf.h264":                      true,
		"Film.1080p.h264":                   false,
		"CF.Montreal.Highlights.1080p.h264": false, // "CF" im Titel ist kein Zeichen
		"Film.cf":                           false, // ohne Angaben dahinter zählt es nicht
		"Film.cf.Teil.2.1080p.h264":         false,
		"cf.1080p.h264":                     true,
	} {
		if got := TraegtPruefzeichen(name); got != traegt {
			t.Errorf("TraegtPruefzeichen(%q) = %v", name, got)
		}
	}
}

func TestMitUndOhnePruefzeichen(t *testing.T) {
	for _, f := range []struct{ name, mit, ohne string }{
		{"Big.Film.2024.1080p.h264", "Big.Film.2024.cf.1080p.h264", "Big.Film.2024.1080p.h264"},
		{"Big.Film.2024.1080p.hdr.10bit.h264", "Big.Film.2024.cf.1080p.hdr.10bit.h264", "Big.Film.2024.1080p.hdr.10bit.h264"},
		{"Big.Film.2024.cf.1080p.h264", "Big.Film.2024.cf.1080p.h264", "Big.Film.2024.1080p.h264"}, // nie zweimal
		{"film.h264", "film.cf.h264", "film.h264"},
		{"1080p.h264", "cf.1080p.h264", "1080p.h264"},
		{"Film.CF.x264", "Film.cf.x264", "Film.x264"},
		{"CF.Montreal.1080p.h264", "CF.Montreal.cf.1080p.h264", "CF.Montreal.1080p.h264"},
	} {
		if got := MitPruefzeichen(f.name); got != f.mit {
			t.Errorf("MitPruefzeichen(%q) = %q, erwartet %q", f.name, got, f.mit)
		}
		if got := OhnePruefzeichen(f.mit); got != f.ohne {
			t.Errorf("OhnePruefzeichen(%q) = %q, erwartet %q", f.mit, got, f.ohne)
		}
	}
}

func TestSchonGeprueft(t *testing.T) {
	for _, f := range []struct {
		name, drin string
		geprueft   bool
	}{
		{"Film.cf.1080p.h264", "h264", true},
		{"Film.cf.1080p.x264", "h264", true},
		{"Film.cf.2160p.h265", "hevc", true}, // beim Verkleinern gemessen
		{"Film.1080p.h264", "h264", false},   // .h264 allein heißt nur "ist H.264"
		{"film.h264", "h264", false},
		{"Film.cf.1080p.h264", "hevc", false},       // der Name verspricht etwas anderes
		{"Film.cf.1080p.h264", "mpeg2video", false}, // auch hier
		{"Film.cf.1080p", "h264", false},            // kein Codec im Namen
		{"Film.cf.1080p.h264", "", false},
	} {
		if got := SchonGeprueft(f.name, f.drin); got != f.geprueft {
			t.Errorf("SchonGeprueft(%q, %q) = %v", f.name, f.drin, got)
		}
	}
	for name, soll := range map[string]string{"Film.x265.mkv.h264": "h264", "Film.HEVC": "h265", "Film.avc": "h264", "Film": "", "Film.mpeg2": "mpeg2"} {
		if got := CodecImNamen(name); got != soll {
			t.Errorf("CodecImNamen(%q) = %q, erwartet %q", name, got, soll)
		}
	}
}

func TestVideonameBehaeltDasPruefzeichen(t *testing.T) {
	in := Inhalt{Codec: "h264", Breite: 1920, Hoehe: 1080, HDRBekannt: true, Behaelter: "mp4"}
	for name, soll := range map[string]string{
		"Big.Film.2024.cf.1080p.h264.mp4": "Big.Film.2024.cf.1080p.h264.mp4",
		"Big Film 2024 cf h264.mp4":       "Big.Film.2024.cf.1080p.h264.mp4",
		"Film.cf.x264.mp4":                "Film.cf.1080p.h264.mp4",
		"CF.Montreal.mp4":                 "CF.Montreal.1080p.h264.mp4",
	} {
		got := Videoname(name, in)
		if got != soll {
			t.Errorf("Videoname(%q) = %q, erwartet %q", name, got, soll)
		}
		if again := Videoname(got, in); again != got {
			t.Errorf("%q: beim zweiten Mal %q", name, again)
		}
	}
}

// Gemessen setzt den echten Codec und das Prüfzeichen, danach gilt der Name
// als schon geprüft.
func TestGemessen(t *testing.T) {
	for _, c := range []struct{ name, codec, want string }{
		{"Film.2020.1080p.x264", "h264", "Film.2020.cf.1080p.x264"},
		{"Film", "h264", "Film.cf.h264"},
		{"Film.h265", "h264", "Film.cf.h264"},
		{"Film.2020.cf.1080p.h264", "h264", "Film.2020.cf.1080p.h264"},
		{"Serie.S01E01.1080p.hdr.h265", "hevc", "Serie.S01E01.cf.1080p.hdr.h265"},
		{"Film.cf.h264", "hevc", "Film.cf.h265"},
		{"Film", "", "Film"},
		{"Film.x264.GRP", "h264", "Film.x264.GRP.cf.h264"},
		{"Big Film 2024 1080p h264", "h264", "Big Film 2024 1080p h264.cf.h264"},
	} {
		got := Gemessen(c.name, c.codec)
		if got != c.want {
			t.Errorf("Gemessen(%q, %q) = %q, will %q", c.name, c.codec, got, c.want)
		}
		if c.codec != "" && !SchonGeprueft(got, c.codec) {
			t.Errorf("%q gilt nicht als geprüft", got)
		}
	}
}

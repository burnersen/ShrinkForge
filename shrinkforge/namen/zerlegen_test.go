// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package namen

import (
	"reflect"
	"testing"
)

// Schlanke Namen (seit 0.28.0, Nutzerwunsch 18.12.2026): nur Titel,
// Prüfzeichen, Auflösung, HDR, Codec. Und kein Wort des Titels geht
// verloren (bis 0.27.x fielen Web, Internal, Avi ... mitten heraus).
func TestSchlankeNamen(t *testing.T) {
	h264 := Inhalt{Codec: "h264", Breite: 1920, Hoehe: 1080, HDRBekannt: true, Behaelter: "mkv"}
	hevc4k := Inhalt{Codec: "hevc", Breite: 3840, Hoehe: 2160, HDRBekannt: true, Behaelter: "mkv"}
	hevc4kHDR := Inhalt{Codec: "hevc", Breite: 3840, Hoehe: 2160, HDRBekannt: true, HDR: true, Behaelter: "mkv"}
	for _, f := range []struct {
		name string
		in   Inhalt
		soll string
	}{
		// Die Beispiele aus dem Gespräch.
		{"Charlottes Web (2006) German DL 1080p BluRay x264-GRP.mkv", h264, "Charlottes.Web.2006.1080p.h264.mkv"},
		{"name.1080.1080p.h264.mkv", h264, "name.1080p.h264.mkv"},
		{"Film.mp4.Teil.2.mkv", hevc4k, "Film.Teil.2.2160p.h265.mkv"},
		{"Big.Film.2024.cf.1080p.h264.mkv", h264, "Big.Film.2024.cf.1080p.h264.mkv"},
		// Titelwörter, die auch Angaben sein könnten, bleiben.
		{"Charlottes.Web.1080p.x264.mkv", h264, "Charlottes.Web.1080p.h264.mkv"},
		{"Internal.Affairs.mkv", h264, "Internal.Affairs.1080p.h264.mkv"},
		{"Internal.Affairs.1080p.h264.mkv", h264, "Internal.Affairs.1080p.h264.mkv"},
		{"The.Web.Proper.Way.1080p.h264.mkv", h264, "The.Web.Proper.Way.1080p.h264.mkv"},
		{"Avi.und.Ben.mkv", h264, "Avi.und.Ben.1080p.h264.mkv"},
		{"Serie.S01E01.Web.of.Lies.1080p.WEB.x264.mkv", h264, "Serie.S01E01.Web.of.Lies.1080p.h264.mkv"},
		{"Blade.Runner.2049.Final.Cut.mkv", hevc4k, "Blade.Runner.2049.Final.Cut.2160p.h265.mkv"},
		{"2001.A.Space.Odyssey.1968.2160p.UHD.BluRay.mkv", hevc4kHDR, "2001.A.Space.Odyssey.1968.2160p.hdr.h265.mkv"},
		{"CF.Montreal.Highlights.mkv", h264, "CF.Montreal.Highlights.1080p.h264.mkv"},
		{"Room.1080.Teil.2.mkv", h264, "Room.1080.Teil.2.1080p.h264.mkv"}, // eine Zahl mitten im Titel bleibt
		{"Room.1080.mkv", h264, "Room.1080p.h264.mkv"},                    // am Ende gilt sie als Auflösung
		// Freigabe-Angaben fallen hinter dem Titel weg.
		{"Film.2019.German.DL.DD51.1080p.BluRay.x264-GRP.mkv", h264, "Film.2019.1080p.h264.mkv"},
		{"Film.2019.GERMAN.DDP5.1.Atmos.DV.HDR.2160p.WEB.H.265-GRP.mkv", hevc4kHDR, "Film.2019.2160p.hdr.h265.mkv"},
		{"Film.2019.DTS-HD.MA.5.1.1080p.REMUX.AVC.mkv", h264, "Film.2019.1080p.h264.mkv"},
		{"Film.2019.German.mkv", h264, "Film.2019.1080p.h264.mkv"},
		{"Serie.S02E05.Pilot.720p.HDTV.x264.mkv", Inhalt{Codec: "h264", Breite: 1280, Hoehe: 720, Behaelter: "mkv"}, "Serie.S02E05.Pilot.720p.h264.mkv"},
		// Doppelte Angaben stehen nur einmal da.
		{"Film.1080p.Directors.Cut.1080p.x264.mkv", h264, "Film.Directors.Cut.1080p.h264.mkv"},
		{"Film.x264.Teil.2.mkv", h264, "Film.Teil.2.1080p.h264.mkv"},
		{"video.h265.mp4.av1.mp4", Inhalt{Codec: "hevc", Breite: 1920, Hoehe: 1080, HDRBekannt: true, Behaelter: "mp4"}, "video.1080p.h265.mp4"},
		{"Film.cf.cf.1080p.h264.mkv", h264, "Film.cf.1080p.h264.mkv"},
		{"Film.HDR.HDR10.2160p.mkv", Inhalt{Codec: "hevc", Breite: 3840, Hoehe: 2160, Behaelter: "mkv"}, "Film.2160p.hdr.hdr10.h265.mkv"},
	} {
		got := Videoname(f.name, f.in)
		if got != f.soll {
			t.Errorf("%q: bekommen %q, erwartet %q", f.name, got, f.soll)
			continue
		}
		if again := Videoname(got, f.in); again != got {
			t.Errorf("%q: beim zweiten Mal %q statt %q", f.name, again, got)
		}
	}
}

// Eine eigene Filterliste: was fehlt, bleibt; was dazukommt, fällt weg.
func TestEigeneFilterliste(t *testing.T) {
	in := Inhalt{Codec: "h264", Breite: 1920, Hoehe: 1080, HDRBekannt: true, Behaelter: "mkv"}
	ohneGerman := Regeln{Filter: FilterLesen("bluray, dl")}
	if got := ohneGerman.Videoname("Film.2019.German.DL.1080p.BluRay.x264.mkv", in); got != "Film.2019.German.1080p.h264.mkv" {
		t.Errorf("ohne german: %q", got)
	}
	mitGruppe := Regeln{Filter: append(FilterLesen("SPARKS"), StandardFilter...)}
	if got := mitGruppe.Videoname("Film.2019.1080p.BluRay.SPARKS.mkv", in); got != "Film.2019.1080p.h264.mkv" {
		t.Errorf("mit Gruppe: %q", got)
	}
	leer := Regeln{}
	if got := leer.Videoname("Film.2019.German.1080p.x264.mkv", in); got != "Film.2019.German.1080p.h264.mkv" {
		t.Errorf("leere Liste: %q", got)
	}
	if got := FilterLesen(" BluRay,WEB-DL;\\nwebdl  german "); !reflect.DeepEqual(got, []string{"bluray", "webdl", "nwebdl", "german"}) && !reflect.DeepEqual(got, []string{"bluray", "webdl", "german"}) {
		t.Errorf("FilterLesen: %q", got)
	}
	if got := FilterLesen("BluRay, WEB-DL\nwebdl german"); !reflect.DeepEqual(got, []string{"bluray", "webdl", "german"}) {
		t.Errorf("FilterLesen: %q", got)
	}
	if FilterText([]string{"a", "b"}) != "a, b" {
		t.Error("FilterText")
	}
}

// Bereinigen (Namen ohne Inhalt, CloudForges Ergebnisse): dieselben Regeln.
func TestBereinigenSchlank(t *testing.T) {
	for roh, soll := range map[string]string{
		"Film.2019.1080p.WEB-DL.x264":   "Film.2019.1080p.x264",
		"Internal.Affairs.1080p.x264":   "Internal.Affairs.1080p.x264",
		"Web.Serie.1080p":               "Web.Serie.1080p",
		"Film.2019.German.DL.720p.HEVC": "Film.2019.720p.hevc",
		"Note (1)":                      "Note.1",
		"mp4":                           "",
	} {
		if got := Bereinigen(roh); got != soll {
			t.Errorf("Bereinigen(%q) = %q, erwartet %q", roh, got, soll)
		}
	}
}

// Der Name eines Ergebnisses vor dem neuen Codec: ohne alten Codec und
// ohne Prüfzeichen (CloudForge hängt ".h265" oder ".av1" an).
func TestErgebnisname(t *testing.T) {
	for roh, soll := range map[string]string{
		"Film.2019.1080p.WEB-DL.x264": "Film.2019.1080p",
		"Big.Film.2024.cf.1080p.h264": "Big.Film.2024.1080p",
		"Film.2160p.HDR.DV.x265":      "Film.2160p.hdr",
		"Mein Film (2020)":            "Mein.Film.2020",
		"Charlottes.Web.x264":         "Charlottes.Web",
	} {
		if got := Standard.Ergebnisname(roh); got != soll {
			t.Errorf("Ergebnisname(%q) = %q, erwartet %q", roh, got, soll)
		}
	}
}

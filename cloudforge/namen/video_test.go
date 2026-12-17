// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package namen

import "testing"

func TestAufloesung(t *testing.T) {
	for _, f := range []struct {
		b, h int
		soll string
	}{
		{3840, 2160, "2160p"}, {4096, 1716, "2160p"}, {3840, 1600, "2160p"},
		{2560, 1440, "1440p"},
		{1920, 1080, "1080p"}, {1920, 800, "1080p"}, {1440, 1080, "1080p"}, {1080, 1920, "1080p"},
		{1280, 720, "720p"}, {1280, 536, "720p"}, {960, 720, "720p"},
		{720, 576, "576p"}, {720, 480, "480p"}, {854, 480, "480p"}, {640, 360, "360p"}, {720, 404, "404p"},
		{0, 0, ""},
	} {
		if got := Aufloesung(f.b, f.h); got != f.soll {
			t.Errorf("%dx%d: bekommen %q, erwartet %q", f.b, f.h, got, f.soll)
		}
	}
}

func TestVideoname(t *testing.T) {
	hd265mp4 := Inhalt{Codec: "hevc", Breite: 1920, Hoehe: 1080, HDRBekannt: true, Behaelter: "mp4"}
	for _, f := range []struct {
		name string
		in   Inhalt
		soll string
	}{
		// Der Fall des Nutzers: Verlauf im Namen, drin ist H.265 in MP4.
		{"video.h265.mp4.av1.mp4", hd265mp4, "video.1080p.h265.mp4"},
		// Falsche Angaben werden richtig.
		{"Film 1080p x264.mkv", Inhalt{Codec: "hevc", Breite: 1280, Hoehe: 720, HDRBekannt: true, Behaelter: "mp4"}, "Film.720p.h265.mp4"},
		{"Film.2160p.HDR.HEVC.mkv", Inhalt{Codec: "hevc", Breite: 3840, Hoehe: 2160, HDRBekannt: true, Behaelter: "mkv"}, "Film.2160p.h265.mkv"},
		{"Film.mkv", Inhalt{Codec: "hevc", Breite: 3840, Hoehe: 2160, HDRBekannt: true, HDR: true, Behaelter: "mkv"}, "Film.2160p.hdr.h265.mkv"},
		// Was fehlte, kommt dazu (alles einheitlich).
		{"Urlaub.mp4", Inhalt{Codec: "h264", Breite: 1920, Hoehe: 1080, Behaelter: "mp4"}, "Urlaub.1080p.h264.mp4"},
		{"Urlaub mit Oma (2019).MP4", Inhalt{Codec: "h264", Breite: 1080, Hoehe: 1920, Behaelter: "mp4"}, "Urlaub.mit.Oma.2019.1080p.h264.mp4"},
		// Unter 720p nach der echten Höhe; ein altes "480p" wird nicht doppelt.
		{"Serie.S01E01.480p.x264.avi", Inhalt{Codec: "mpeg4", Breite: 720, Hoehe: 576, Behaelter: "avi"}, "Serie.S01E01.576p.mpeg4.avi"},
		// Der Behälter entscheidet die Endung, passende bleiben.
		{"Aufnahme.ts", Inhalt{Codec: "h264", Breite: 1920, Hoehe: 1080, Behaelter: "ts"}, "Aufnahme.1080p.h264.ts"},
		{"Aufnahme.m2ts", Inhalt{Codec: "h264", Breite: 1920, Hoehe: 1080, Behaelter: "ts"}, "Aufnahme.1080p.h264.m2ts"},
		{"Download.ts", Inhalt{Codec: "hevc", Breite: 1920, Hoehe: 1080, Behaelter: "mp4"}, "Download.1080p.h265.mp4"},
		{"Clip.mov", Inhalt{Codec: "h264", Breite: 1920, Hoehe: 1080, Behaelter: "mp4"}, "Clip.1080p.h264.mov"},
		{"Clip.mkv", Inhalt{Codec: "vp9", Breite: 1920, Hoehe: 1080, Behaelter: "webm"}, "Clip.1080p.vp9.webm"},
		// Andere Markierungen bleiben in ihrer Reihenfolge, vor dem Codec.
		{"Film.2019.1080p.10bit.DTS.WEB-DL.x265.mkv", Inhalt{Codec: "hevc", Breite: 1920, Hoehe: 1080, Behaelter: "mkv"}, "Film.2019.1080p.10bit.dts.h265.mkv"},
		// Unbekanntes bleibt, wie es im Namen stand.
		{"Film.720p.HDR.x265.mkv", Inhalt{}, "Film.720p.hdr.x265.mkv"},
		{"Film.720p.HDR.x265.mkv", Inhalt{Codec: "hevc"}, "Film.720p.hdr.h265.mkv"},
		{"Film (1).mkv", Inhalt{}, "Film.1.mkv"},
		// Nur Markierungen: keine Wiederholung.
		{"1080p.mkv", Inhalt{Codec: "h264", Breite: 1920, Hoehe: 1080, Behaelter: "mkv"}, "1080p.h264.mkv"},
		// Ein Codec ohne eigene Markierung wird nicht doppelt.
		{"Alt.mpeg2.mpg", Inhalt{Codec: "mpeg2video", Breite: 720, Hoehe: 576, Behaelter: "mpg"}, "Alt.576p.mpeg2.mpg"},
		{"Neu.weirdcodec.mkv", Inhalt{Codec: "weird_codec", Breite: 1920, Hoehe: 1080, Behaelter: "mkv"}, "Neu.1080p.weirdcodec.mkv"},
		{"Studio.Clip.prores.mov", Inhalt{Codec: "prores", Breite: 3840, Hoehe: 2160, Behaelter: "mp4"}, "Studio.Clip.2160p.prores.mov"},
	} {
		got := Videoname(f.name, f.in)
		if got != f.soll {
			t.Errorf("%q: bekommen %q, erwartet %q", f.name, got, f.soll)
			continue
		}
		// Zweimal angewandt ändert sich nichts mehr.
		if again := Videoname(got, f.in); again != got {
			t.Errorf("%q: beim zweiten Mal %q statt %q", f.name, again, got)
		}
	}
}

func TestCodec(t *testing.T) {
	for in, soll := range map[string]string{"hevc": "h265", "H264": "h264", "av1": "av1", "mpeg2video": "mpeg2", "": "", "weird_codec": "weirdcodec"} {
		if got := Codec(in); got != soll {
			t.Errorf("%q: bekommen %q, erwartet %q", in, got, soll)
		}
	}
}

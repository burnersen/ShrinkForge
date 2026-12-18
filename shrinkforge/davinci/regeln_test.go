// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

import "testing"

func TestWasResolveLiest(t *testing.T) {
	faelle := []struct {
		s    Spur
		ziel string
	}{
		{Spur{Codec: "aac", Kanaele: 2, Layout: "stereo", Hz: 48000}, "kopiert"},
		{Spur{Codec: "aac", Kanaele: 6, Layout: "5.1", Hz: 48000}, "kopiert"},
		{Spur{Codec: "aac", Kanaele: 2, Layout: "stereo", Hz: 96000}, "AAC Stereo"},
		{Spur{Codec: "aac", Kanaele: 8, Layout: "7.1", Hz: 48000}, "AAC 5.1"},
		{Spur{Codec: "ac3", Kanaele: 6, Layout: "5.1(side)", Hz: 48000}, "AAC 5.1"},
		{Spur{Codec: "dts", Kanaele: 2, Layout: "stereo", Hz: 48000}, "AAC Stereo"},
		{Spur{Codec: "flac", Kanaele: 1, Layout: "mono", Hz: 44100}, "AAC Mono"},
		{Spur{Codec: "pcm_s16le", Kanaele: 2, Layout: "", Hz: 48000}, "kopiert"},
		{Spur{Codec: "mp3", Kanaele: 3, Layout: "", Hz: 48000}, "AAC 5.1"},
	}
	for _, f := range faelle {
		if got := tonZiel(f.s); got != f.ziel {
			t.Errorf("%+v: %q, erwartet %q", f.s, got, f.ziel)
		}
	}
	for kanaele, want := range map[int]int{0: 192, 1: 128, 2: 192, 6: 576, 8: 576} {
		if _, kbps := aacWerte(kanaele); kbps != want {
			t.Errorf("%d Kanäle: %d kbit/s, erwartet %d", kanaele, kbps, want)
		}
	}
	if tonEndung("pcm_s24le") != "wav" || tonEndung("mp3") != "mp3" || tonEndung("aac") != "m4a" {
		t.Error("Endungen")
	}
	if untertitelEndung("subrip") != "srt" || untertitelEndung("hdmv_pgs_subtitle") != "sup" ||
		untertitelEndung("dvd_subtitle") != "idx" || untertitelEndung("dvb_teletext") != "" {
		t.Error("Untertitel-Endungen")
	}
}

func TestSprachenUndNamen(t *testing.T) {
	for ein, want := range map[string]string{"de": "ger", "DEU": "ger", "eng": "eng", "fra": "fre", "xx": "und", "": "und"} {
		if got := Sprache(ein); got != want {
			t.Errorf("Sprache(%q) = %q", ein, got)
		}
	}
	for ein, want := range map[string]string{
		"/f/Film.ger.m4a": "ger", "Film.eng.forced.srt": "eng", "Film.de.sdh.2.srt": "ger",
		"Film.ger.stereo.m4a": "ger", "Film.m4a": "und", "Film.2024.mkv": "und",
	} {
		if got := SpracheAusName(ein); got != want {
			t.Errorf("SpracheAusName(%q) = %q, erwartet %q", ein, got, want)
		}
	}
	for ein, want := range map[string]string{
		"Film.NoSound.mp4": "Film", "Film.sub.mkv": "Film", "Film.sub3.mkv": "Film",
		"Film.Preview.Night.mkv": "Film.Preview.Night", "Film.2024.h265.mkv": "Film.2024", "Sub.mkv": "Sub",
	} {
		if got := stamm(ein); got != want {
			t.Errorf("stamm(%q) = %q, erwartet %q", ein, got, want)
		}
	}
	if e, s := untertitelMarken("Film.eng.forced.srt"); !e || s {
		t.Error("forced")
	}
	n := spurNamen{}
	if n.naechster("ger") != "ger" || n.naechster("ger") != "ger.2" || n.naechster("eng") != "eng" {
		t.Error("Nummern")
	}
}

func TestAusProbe(t *testing.T) {
	json := `{"streams":[
	 {"codec_type":"video","codec_name":"mjpeg","disposition":{"attached_pic":1}},
	 {"codec_type":"video","codec_name":"hevc","disposition":{"attached_pic":0}},
	 {"codec_type":"audio","codec_name":"truehd","channels":8,"channel_layout":"7.1","sample_rate":"48000","tags":{"language":"de"},"disposition":{"default":1}},
	 {"codec_type":"audio","codec_name":"aac","channels":2,"channel_layout":"stereo","sample_rate":"48000","tags":{"language":"eng"}},
	 {"codec_type":"subtitle","codec_name":"subrip","tags":{"language":"ger"},"disposition":{"forced":1}},
	 {"codec_type":"subtitle","codec_name":"dvb_teletext"}],
	 "format":{"duration":"5400.5"}}`
	d, err := ausProbe("/f/Film.mkv", []byte(json))
	if err != nil {
		t.Fatal(err)
	}
	if d.Bild != "hevc" || d.Dauer != 5400.5 || len(d.Spuren) != 4 {
		t.Fatalf("%+v", d)
	}
	ton := d.Spuren[0]
	if ton.Art != "ton" || ton.Nummer != 0 || ton.Sprache != "ger" || ton.Resolve != "AAC 5.1" || !ton.Standard {
		t.Errorf("Ton 1 %+v", ton)
	}
	if d.Spuren[1].Nummer != 1 || d.Spuren[1].Resolve != "kopiert" {
		t.Errorf("Ton 2 %+v", d.Spuren[1])
	}
	if u := d.Spuren[2]; u.Art != "untertitel" || !u.Erzwungen || u.Resolve != "srt" {
		t.Errorf("Untertitel %+v", u)
	}
	if u := d.Spuren[3]; !u.Unbrauchbar || u.Nummer != 1 {
		t.Errorf("Teletext %+v", u)
	}
}

func TestVerlustfreiEndungen(t *testing.T) {
	for quelle, want := range map[string]string{"a.mp4": ".mp4", "a.MOV": ".mp4", "a.m2ts": ".mp4", "a.mkv": ".mkv", "a.avi": ".mkv", "a.webm": ".mkv"} {
		if got := verlustfreiBildBehaelter(quelle); got != want {
			t.Errorf("%s: %s, will %s", quelle, got, want)
		}
	}
	for codec, want := range map[string]string{"aac": "m4a", "ac3": "ac3", "eac3": "eac3", "dts": "dts", "truehd": "thd", "flac": "flac", "opus": "opus", "vorbis": "ogg", "mp3": "mp3", "pcm_s24le": "wav", "alac": "mka"} {
		if got := verlustfreiTonEndung(codec); got != want {
			t.Errorf("%s: %s, will %s", codec, got, want)
		}
	}
	for codec, want := range map[string]string{"subrip": "srt/copy", "mov_text": "srt/srt", "ass": "ass/copy", "webvtt": "vtt/copy", "hdmv_pgs_subtitle": "sup/copy", "dvd_subtitle": "idx/copy", "dvb_subtitle": "/"} {
		e, c := verlustfreiUntertitel(codec)
		if got := e + "/" + c; got != want {
			t.Errorf("%s: %s, will %s", codec, got, want)
		}
	}
}

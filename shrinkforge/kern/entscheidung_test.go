// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"testing"
)

// Wechsel AV1 <-> H.265 (seit 0.26.0): in beide Richtungen, mit den
// strengeren Zielen und dem eigenen Deckel.
func TestWechsel(t *testing.T) {
	e := Standard()
	faelle := []struct {
		ziel, quelle string
		wechsel      bool
	}{
		{CodecHEVC, "av1", true}, {CodecHEVC, "AV1", true}, {CodecAV1, "hevc", true},
		{CodecHEVC, "hevc", false}, {CodecAV1, "av1", false}, {CodecHEVC, "h264", false},
		{CodecAV1, "h264", false}, {CodecHEVC, "mpeg2video", false},
	}
	for _, f := range faelle {
		e.Codec = f.ziel
		if bekommen := IstWechsel(VideoInfo{VideoCodec: f.quelle}, e); bekommen != f.wechsel {
			t.Errorf("Ziel %s, Quelle %s: Wechsel %v erwartet", f.ziel, f.quelle, f.wechsel)
		}
	}
	w := WechselWerte(Standard())
	if w.ZielVMAF != 96 || w.ZielVMAFPerzentil != 93 || w.KostenDeckelProzent != 140 {
		t.Errorf("Wechsel-Werte %v / %v / %v", w.ZielVMAF, w.ZielVMAFPerzentil, w.KostenDeckelProzent)
	}
	hevc := Standard()
	CodecWerteAnwenden(&hevc)
	fest := FesterCRF(hevc) // hevc ab Werk: besserer Anker 18
	if fest.CRF != 18 || !fest.OhneMessung || AutoCQText(fest) != "entfaellt (zu kurz zum Messen), fester CRF 18" {
		t.Errorf("fester CRF: %+v, %q", fest, AutoCQText(fest))
	}
	if VMAFText(0, 0) != "ohne VMAF-Messung" {
		t.Errorf("VMAFText ohne Messung: %q", VMAFText(0, 0))
	}
}

// Die Tabelle aus entscheidung.go, mit H.265 und mit AV1 als Ziel.
func TestBildWeg(t *testing.T) {
	faelle := []struct {
		ziel, quelle string
		dolbyVision  bool
		erwartet     bildEntscheidung
	}{
		{CodecHEVC, "hevc", false, bildBleibt},
		{CodecHEVC, "hevc", true, bildPruefen}, // Dolby Vision wird HDR10
		{CodecHEVC, "h264", false, bildPruefen},
		{CodecHEVC, "av1", false, bildImmerUmwandeln},
		{CodecHEVC, "mpeg2video", false, bildImmerUmwandeln},
		{CodecHEVC, "vc1", false, bildImmerUmwandeln},
		{CodecAV1, "av1", false, bildBleibt},
		{CodecAV1, "hevc", false, bildImmerUmwandeln}, // Wechsel, seit 0.26.0
		{CodecAV1, "h264", false, bildPruefen},
		{CodecAV1, "mpeg4", false, bildImmerUmwandeln},
	}
	for _, f := range faelle {
		e := Standard()
		e.Codec = f.ziel
		info := VideoInfo{VideoCodec: f.quelle, Breite: 1920, Hoehe: 1080, DolbyVision: f.dolbyVision}
		if bekommen := bildWeg(info, e); bekommen != f.erwartet {
			t.Errorf("Ziel %s, Quelle %s (DV %v): %d erwartet, bekommen %d", f.ziel, f.quelle, f.dolbyVision, f.erwartet, bekommen)
		}
	}
	// Soll verkleinert werden, muss auch ein H.265 neu gerechnet werden.
	e := Standard()
	e.MaxAufloesung = 1080
	if bekommen := bildWeg(VideoInfo{VideoCodec: "hevc", Breite: 3840, Hoehe: 2160}, e); bekommen != bildPruefen {
		t.Errorf("4K-H.265 mit maxAufloesung=1080: bildPruefen erwartet, bekommen %d", bekommen)
	}
}

func TestBehaelterPasst(t *testing.T) {
	aac := []Tonspur{{Codec: "aac", Kanaele: 2}}
	faelle := []struct {
		name      string
		container string
		info      VideoInfo
		erwartet  bool
	}{
		{"H.265 MP4 hvc1 AAC", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1", Tonspuren: aac}, true},
		{"H.265 MP4 hev1", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hev1", Tonspuren: aac}, false},
		{"H.265 MP4 nur AC-3", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1", Tonspuren: []Tonspur{{Codec: "ac3", Kanaele: 6}}}, false},
		{"H.265 MP4 ohne Ton", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1"}, true},
		{"H.265 MKV", ContainerMP4, VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc", Tonspuren: aac}, false},
		{"H.265 MKV mit DTS dahinter", ContainerMP4, VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc", Tonspuren: append(aac, Tonspur{Codec: "dts"})}, false},
		{"H.265 MP4 AAC 5.1 vorn", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1", Tonspuren: []Tonspur{{Codec: "aac", Kanaele: 6}}}, false},
		{"H.265 MP4 Englisch vorn, Deutsch dahinter", ContainerMP4, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1",
			Tonspuren: []Tonspur{{Codec: "aac", Kanaele: 2, Sprache: "eng"}, {Codec: "ac3", Kanaele: 6, Sprache: "ger"}}}, false},
		{"H.265 MKV nur DTS", ContainerMP4, VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc", Tonspuren: []Tonspur{{Codec: "dts", Kanaele: 6}}}, false},
		{"H.264 MP4 AAC", ContainerMP4, VideoInfo{Pfad: "a.MP4", VideoCodec: "h264", Tonspuren: aac}, true},
		{"H.264 AVI", ContainerMP4, VideoInfo{Pfad: "a.avi", VideoCodec: "h264", Tonspuren: aac}, false},
		{"MKV eingestellt, MKV da", ContainerMKV, VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc", Tonspuren: aac}, true},
		{"MKV eingestellt, MP4 da", ContainerMKV, VideoInfo{Pfad: "a.mp4", VideoCodec: "hevc", VideoKennung: "hvc1", Tonspuren: aac}, false},
	}
	for _, f := range faelle {
		e := Standard()
		e.Container = f.container
		if bekommen := behaelterPasst(f.info, e); bekommen != f.erwartet {
			t.Errorf("%s: %v erwartet", f.name, f.erwartet)
		}
	}
}

// Das Prüfzeichen (seit 0.28.0): nur wer schon gemessen wurde, wird
// übersprungen; ".h264" allein sagt nur, was drin ist (Nutzerwunsch
// 18.12.2026, nach "Namen bereinigen" in CryptBridge-v2).
func TestPruefzeichenImKern(t *testing.T) {
	info := func(name string) VideoInfo {
		return VideoInfo{Pfad: "/filme/" + name, VideoCodec: "h264", Breite: 1920, Hoehe: 1080,
			FPS: 25, DauerSek: 600, GroesseBytes: 2 << 30, VideoBitrateKbps: 20000}
	}
	hevc := Standard()
	CodecWerteAnwenden(&hevc)
	av1 := Standard()
	av1.Codec = CodecAV1
	CodecWerteAnwenden(&av1)
	trotzdem := hevc
	trotzdem.PruefzeichenUebergehen = true
	for _, f := range []struct {
		name  string
		e     Einstellungen
		grund Uebersprungen
	}{
		{"Film.2024.cf.1080p.h264.mp4", hevc, SchonGeprueft},
		{"Film.2024.cf.1080p.h264.mp4", av1, SchonGeprueft}, // gilt für jedes Ziel
		{"Film.2024.1080p.h264.mp4", hevc, NichtUebersprungen},
		{"film.h264.mp4", hevc, NichtUebersprungen},
		{"Film.2024.cf.1080p.h264.mp4", trotzdem, NichtUebersprungen},
	} {
		if k := InhaltPruefen(info(f.name), f.e); k.Grund != f.grund {
			t.Errorf("%s (Ziel %s, übergehen %v): %q, erwartet %q", f.name, f.e.Codec, f.e.PruefzeichenUebergehen, k.Grund, f.grund)
		}
	}
	// Der Name verspricht H.264, drin ist MPEG-2: das Zeichen zählt nicht.
	falsch := info("Film.cf.1080p.h264.mp4")
	falsch.VideoCodec = "mpeg2video"
	if k := InhaltPruefen(falsch, hevc); k.Grund == SchonGeprueft {
		t.Error("falscher Codec im Namen: das Zeichen darf nicht zählen")
	}
}

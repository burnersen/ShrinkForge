// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Seit 0.27.0: AAC Stereo vorn (Standard), AAC 5.1 bei Surround, danach die
// Originale; aus der Spur in tonSprache, sonst aus der ersten. Was MP4 nicht
// aufnimmt, wird AAC, die Quellspur aber nicht doppelt.
func TestTonPlan(t *testing.T) {
	kurz := func(plan []tonSpurPlan) string {
		var teile []string
		for _, p := range plan {
			was := "copy"
			if p.aac {
				was = fmt.Sprintf("aac%dk", p.kanaele)
			}
			teile = append(teile, was+string(rune('0'+p.quelle)))
		}
		return strings.Join(teile, " ")
	}
	faelle := []struct {
		name    string
		spuren  []Tonspur
		mp4     bool
		sprache string
		plan    string
	}{
		{"ohne Ton", nil, true, "ger", ""},
		{"AAC Stereo vorn bleibt", []Tonspur{{Codec: "aac", Kanaele: 2}, {Codec: "ac3", Kanaele: 6}}, true, "", "copy0 copy1"},
		{"AC-3 5.1 bekommt Stereo und 5.1 davor", []Tonspur{{Codec: "ac3", Kanaele: 6}}, true, "", "aac2k0 aac6k0 copy0"},
		{"AAC 5.1 vorn: Stereo davor, 5.1 kopiert", []Tonspur{{Codec: "aac", Kanaele: 6}, {Codec: "ac3", Kanaele: 2}}, true, "", "aac2k0 copy0 copy1"},
		{"Mono bleibt Mono", []Tonspur{{Codec: "mp3", Kanaele: 1}}, true, "", "aac1k0 copy0"},
		{"DTS vorn in MP4", []Tonspur{{Codec: "dts", Kanaele: 6}, {Codec: "eac3", Kanaele: 6}}, true, "", "aac2k0 aac6k0 copy1"},
		{"DTS dahinter in MP4", []Tonspur{{Codec: "aac", Kanaele: 2}, {Codec: "dts", Kanaele: 6}}, true, "", "copy0 aac6k1"},
		{"FLAC Stereo vorn in MP4", []Tonspur{{Codec: "flac", Kanaele: 2}}, true, "", "aac2k0"},
		{"DTS in MKV bleibt", []Tonspur{{Codec: "dts", Kanaele: 6}}, false, "", "aac2k0 aac6k0 copy0"},
		{"AAC 7.1", []Tonspur{{Codec: "aac", Kanaele: 8}}, true, "", "aac2k0 aac6k0 copy0"},
		{"Deutsch an zweiter Stelle", []Tonspur{{Codec: "ac3", Kanaele: 6, Sprache: "eng"}, {Codec: "ac3", Kanaele: 6, Sprache: "deu"}}, true, "ger", "aac2k1 aac6k1 copy0 copy1"},
		{"AAC 5.1(side) wird vorn neu gemacht", []Tonspur{{Codec: "aac", Kanaele: 6, Layout: "5.1(side)"}}, true, "", "aac2k0 aac6k0 copy0"},
		{"AAC 5.1 passt", []Tonspur{{Codec: "aac", Kanaele: 6, Layout: "5.1"}}, true, "", "aac2k0 copy0"},
		{"AAC Stereo mit 96 kHz", []Tonspur{{Codec: "aac", Kanaele: 2, Layout: "stereo", Hz: 96000}}, true, "", "aac2k0 copy0"},
		{"keine deutsche Spur", []Tonspur{{Codec: "aac", Kanaele: 2, Sprache: "eng"}}, true, "ger", "copy0"},
	}
	for _, f := range faelle {
		if got := kurz(tonPlan(f.spuren, f.mp4, f.sprache)); got != f.plan {
			t.Errorf("%s: %q, erwartet %q", f.name, got, f.plan)
		}
	}

	args := tonArgumente(tonPlan([]Tonspur{{Codec: "dts", Kanaele: 8, Sprache: "de"}, {Codec: "ac3", Kanaele: 2}}, true, ""))
	for angabe, wert := range map[string]string{
		"-c:a:0": "aac", "-b:a:0": "192k", "-filter:a:0": aacStereoMix, "-disposition:a:0": "default",
		"-c:a:1": "aac", "-b:a:1": "448k", "-filter:a:1": aacFilter, "-disposition:a:1": "0",
		"-c:a:2": "copy", "-disposition:a:2": "0",
	} {
		if got := wertNach(args, angabe); got != wert {
			t.Errorf("%s = %q, erwartet %q (%v)", angabe, got, wert, args)
		}
	}
	if !slices.Contains(args, "language=ger") || !slices.Contains(args, "title=AAC 5.1 (aus DTS)") {
		t.Errorf("Sprache oder Titel fehlen: %v", args)
	}
}

func TestSprachCode(t *testing.T) {
	for roh, erwartet := range map[string]string{
		"de": "ger", "DE-de": "ger", "eng": "eng", "deu": "deu", "und": "", "": "", "xx": "", "deutsch": "",
	} {
		if got := sprachCode(roh); got != erwartet {
			t.Errorf("%q: %q, erwartet %q", roh, got, erwartet)
		}
	}
}

// H.265: Main10, Schlüsselbild alle keyframeSek, geschlossene Bildgruppen,
// HDR10 mit den Angaben der Quelle; NVENC mit p010le.
func TestHEVCArgumente(t *testing.T) {
	e := einstellungenFuerDatei(Standard(), VideoInfo{FPS: 25, FarbKurve: "smpte2084"},
		hdrAngaben{hdr10: true, masterDisplay: "G(1,2)B(3,4)R(5,6)WP(7,8)L(9,10)", maxCLL: "1000,400"})
	e.Bittiefe = 10
	args := videoArgumente(22, e, false)
	for angabe, wert := range map[string]string{
		"-c:v": EncoderX265, "-preset": "superfast", "-crf": "22", "-pix_fmt": "yuv420p10le",
		"-profile:v": "main10", "-g": "50", "-dolbyvision": "0",
	} {
		if got := wertNach(args, angabe); got != wert {
			t.Errorf("%s = %q, erwartet %q (%v)", angabe, got, wert, args)
		}
	}
	params := wertNach(args, "-x265-params")
	for _, teil := range []string{"no-open-gop=1", "hdr10=1", "repeat-headers=1",
		"master-display=G(1,2)B(3,4)R(5,6)WP(7,8)L(9,10)", "max-cll=1000,400"} {
		if !strings.Contains(params, teil) {
			t.Errorf("%s fehlt in %s", teil, params)
		}
	}

	// HDR erzwingt 10 Bit, auch bei bittiefe=8.
	acht := Standard()
	acht.Bittiefe = 8
	if got := einstellungenFuerDatei(acht, VideoInfo{FarbKurve: "arib-std-b67"}, hdrAngaben{}).Bittiefe; got != 10 {
		t.Errorf("HLG mit bittiefe=8: %d Bit, erwartet 10", got)
	}

	e.HEVCEncoderAktiv = encoderNVENC
	nvenc := videoArgumente(22, e, false)
	if wertNach(nvenc, "-c:v") != encoderNVENC || wertNach(nvenc, "-pix_fmt") != "p010le" || wertNach(nvenc, "-cq") != "22" {
		t.Errorf("NVENC: %v", nvenc)
	}
}

func TestHDRAusBildDaten(t *testing.T) {
	roh := `{"frames":[{"side_data_list":[
		{"side_data_type":"Mastering display metadata","red_x":"35400/50000","red_y":"14600/50000",
		 "green_x":"8500/50000","green_y":"39850/50000","blue_x":"6550/50000","blue_y":"2300/50000",
		 "white_point_x":"15635/50000","white_point_y":"16450/50000",
		 "min_luminance":"50/10000","max_luminance":"10000000/10000"},
		{"side_data_type":"Content light level metadata","max_content":1000,"max_average":400}]}]}`
	md, cll := hdrAusBildDaten([]byte(roh))
	if md != "G(8500,39850)B(6550,2300)R(35400,14600)WP(15635,16450)L(10000000,50)" {
		t.Errorf("master-display %q", md)
	}
	if cll != "1000,400" {
		t.Errorf("max-cll %q", cll)
	}
	if md, cll := hdrAusBildDaten([]byte(`{"frames":[{}]}`)); md != "" || cll != "" {
		t.Errorf("ohne Angaben: %q %q", md, cll)
	}
}

// Die drei Arten Ton (seit 1.2.0).
func TestTonArten(t *testing.T) {
	kurz := func(plan []tonSpurPlan) string {
		var teile []string
		for _, p := range plan {
			was := "copy"
			if p.aac {
				was = fmt.Sprintf("aac%dk", p.kanaele)
			}
			teile = append(teile, was+string(rune('0'+p.quelle)))
		}
		return strings.Join(teile, " ")
	}
	spuren := []Tonspur{
		{Codec: "ac3", Kanaele: 6, Sprache: "eng", Layout: "5.1(side)"},
		{Codec: "dts", Kanaele: 6, Sprache: "ger", Layout: "5.1(side)"},
		{Codec: "aac", Kanaele: 2, Sprache: "fre", Layout: "stereo"},
	}
	faelle := []struct {
		art  string
		mp4  bool
		plan string
	}{
		{TonBeides, true, "aac2k1 aac6k1 copy0 copy2"},
		{"", true, "aac2k1 aac6k1 copy0 copy2"},
		{TonKopieren, false, "copy1 copy0 copy2"},
		{TonKopieren, true, "aac6k1 copy0 copy2"}, // DTS passt nicht in MP4
		{TonAAC, true, "aac2k1 aac6k1 aac6k0 copy2"},
		{TonAAC, false, "aac2k1 aac6k1 aac6k0 copy2"},
	}
	for _, f := range faelle {
		e := Standard()
		e.TonArt = f.art
		if got := kurz(tonPlanFuer(spuren, f.mp4, e)); got != f.plan {
			t.Errorf("%q mp4=%v: %q, erwartet %q", f.art, f.mp4, got, f.plan)
		}
	}
	// Schon passendes AAC Stereo vorn bleibt auch bei "aac" eine Kopie.
	e := Standard()
	e.TonArt = TonAAC
	if got := kurz(tonPlanFuer([]Tonspur{{Codec: "aac", Kanaele: 2, Sprache: "ger"}, {Codec: "eac3", Kanaele: 6}}, true, e)); got != "copy0 aac6k1" {
		t.Errorf("aac mit AAC vorn: %q", got)
	}
	for wert, erwartet := range map[string]string{"": TonBeides, "Beides": TonBeides, "kopieren": TonKopieren, " AAC ": TonAAC} {
		var e Einstellungen
		if err := TonArtLesen(&e, wert); err != nil || e.TonArt != erwartet {
			t.Errorf("%q: %q %v", wert, e.TonArt, err)
		}
	}
	if err := TonArtLesen(&Einstellungen{}, "dts"); err == nil {
		t.Error("unbekannte TonArt angenommen")
	}
}

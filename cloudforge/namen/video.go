// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package namen

// Videos nach ihrem Inhalt benennen (seit 0.28.0, für "Namen bereinigen" in
// CryptBridge-v2, Nutzerwunsch 17.12.2026: "somit sind alle dateien dann
// einheitlich"). Der Name soll sagen, was WIRKLICH drin ist, nicht was einmal
// drin war: aus
//
//	video.h265.mp4.av1.mp4   (H.265, 1920x1080, in MP4)
//
// wird
//
//	video.1080p.h265.mp4
//
// Aufbau: bereinigter Name, Auflösung, "hdr" (nur bei HDR), die übrigen
// behaltenen Markierungen (10bit, dts ...) in ihrer Reihenfolge, Codec,
// Endung. Was der Inhalt nicht verrät (Inhalt leer gelassen), bleibt, wie es
// im Namen stand. Zweimal angewandt ändert sich nichts mehr.

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Inhalt ist, was in einem Video wirklich steckt. Leere Felder heißen
// "unbekannt": dann gilt, was der Name sagt.
type Inhalt struct {
	Codec      string // wie ffprobe es nennt: hevc, h264, av1, vp9, mpeg2video ...
	Breite     int    // Bildpunkte, ohne Rücksicht auf Hoch- oder Querformat
	Hoehe      int
	HDRBekannt bool // HDR ist geprüft ...
	HDR        bool // ... und das Bild ist HDR (HDR10, HLG, Dolby Vision)
	Behaelter  string
	// Behaelter: mp4, mkv, webm, ts, avi, wmv, mpg, flv; "" unbekannt (die
	// Endung bleibt). Eine passende Endung derselben Familie bleibt stehen
	// (.mov und .m4v sind MP4, .m2ts ist TS), sonst gilt die übliche.
}

// codecKennung macht aus dem Namen bei ffprobe die Markierung im Namen.
var codecKennung = map[string]string{
	"hevc": "h265", "h265": "h265", "h264": "h264", "avc": "h264",
	"av1": "av1", "vp9": "vp9", "vp8": "vp8",
	"mpeg2video": "mpeg2", "mpeg1video": "mpeg1", "mpeg4": "mpeg4",
	"vc1": "vc1", "wmv3": "wmv3", "wmv2": "wmv2", "prores": "prores",
}

// codecMarken sind Markierungen am Namensende, die einen Codec nennen. Sie
// werden durch den echten ersetzt.
var codecMarken = map[string]bool{
	"h264": true, "h265": true, "x264": true, "x265": true, "hevc": true, "avc": true,
	"av1": true, "vp9": true, "vp8": true, "mpeg2": true, "mpeg1": true, "mpeg4": true,
	"vc1": true, "wmv3": true, "wmv2": true, "prores": true,
}

var hdrMarken = map[string]bool{"hdr": true, "hdr10": true, "sdr": true}

// aufloesungMarke: 720p, 1080p, 2160p, 576p ... und 4k, 8k.
var aufloesungMarke = regexp.MustCompile(`^([0-9]{3,4}p|[48]k)$`)

// familien: welche Endungen zu einem Behälter passen, die erste ist die übliche.
var familien = map[string][]string{
	"mp4":  {".mp4", ".m4v", ".mov"},
	"mkv":  {".mkv"},
	"webm": {".webm"},
	"ts":   {".ts", ".m2ts", ".mts"},
	"avi":  {".avi"},
	"wmv":  {".wmv", ".asf"},
	"mpg":  {".mpg", ".mpeg", ".vob"},
	"flv":  {".flv"},
}

// Aufloesung nennt die Auflösung eines Bildes, wie man sie kennt: ab 720p nach
// der Klasse (ein Kinofilm in 1920x800 ist 1080p, HDV in 1440x1080 auch),
// darunter nach der echten Bildhöhe (576p, 480p, 360p). Hochkant gilt wie
// quer. "" für ein unbekanntes Bild.
func Aufloesung(breite, hoehe int) string {
	lang, kurz := breite, hoehe
	if kurz > lang {
		lang, kurz = kurz, lang
	}
	switch {
	case kurz <= 0:
		return ""
	case lang >= 3200 || kurz >= 2000:
		return "2160p"
	case lang >= 2200 || kurz >= 1300:
		return "1440p"
	case lang >= 1600 || kurz >= 1000:
		return "1080p"
	case lang >= 1100 || kurz >= 700:
		return "720p"
	}
	return strconv.Itoa(kurz) + "p"
}

// Codec nennt die Markierung eines Codecs ("hevc" -> "h265"), "" für keinen.
func Codec(ffprobeName string) string {
	n := strings.ToLower(strings.TrimSpace(ffprobeName))
	if k, ok := codecKennung[n]; ok {
		return k
	}
	return strings.ReplaceAll(zeichenBereinigen(n), ".", "") // ein Wort, sonst wäre es beim nächsten Mal nicht wiederzuerkennen
}

// Videoname gibt den Namen (mit Endung) eines Videos nach seinem Inhalt.
func Videoname(dateiname string, in Inhalt) string {
	endung := strings.ToLower(path.Ext(dateiname))
	roh := strings.TrimSuffix(dateiname, path.Ext(dateiname))
	// Das Prüfzeichen bleibt (eines), an seinem Platz vor Auflösung und Codec.
	geprueft := TraegtPruefzeichen(zeichenBereinigen(roh))
	roh = OhnePruefzeichen(zeichenBereinigen(roh))
	name := Bereinigen(KennungenEntfernen(roh))
	if name == "" {
		name = zeichenBereinigen(roh)
	}
	codec, aufl := Codec(in.Codec), Aufloesung(in.Breite, in.Hoehe)

	// Vom Ende her: Auflösung, Codec, HDR und die behaltenen Markierungen
	// einsammeln, bis das erste Wort des eigentlichen Namens kommt.
	teile := strings.Split(name, ".")
	var alteAufl, alterCodec string
	var hdrAlt, andere []string
sammeln:
	for len(teile) > 0 {
		t := strings.ToLower(teile[len(teile)-1])
		switch {
		case aufloesungMarke.MatchString(t):
			if alteAufl == "" {
				alteAufl = t
			}
		case codecMarken[t] || (codec != "" && t == codec):
			if alterCodec == "" {
				alterCodec = t
			}
		case hdrMarken[t]:
			hdrAlt = append([]string{t}, hdrAlt...)
		case markierungenBehalten[t]:
			andere = append([]string{t}, andere...)
		case markierungenWeg[t]:
		default:
			break sammeln
		}
		teile = teile[:len(teile)-1]
	}
	if aufl == "" {
		aufl = alteAufl
	}
	if codec == "" {
		codec = alterCodec
	}
	hdr := hdrAlt
	if in.HDRBekannt {
		hdr = nil
		if in.HDR {
			hdr = []string{"hdr"}
		}
	}
	var neu []string
	for _, t := range append(append(append(append(teile, aufl), hdr...), andere...), codec) {
		if t != "" {
			neu = append(neu, t)
		}
	}
	ergebnis := strings.Join(neu, ".")
	if geprueft {
		ergebnis = MitPruefzeichen(ergebnis)
	}
	return ergebnis + passendeEndung(endung, in.Behaelter)
}

// passendeEndung: die Endung bleibt, wenn sie zum Behälter passt.
func passendeEndung(endung, behaelter string) string {
	f, ok := familien[strings.ToLower(behaelter)]
	if !ok {
		return endung
	}
	for _, e := range f {
		if e == endung {
			return endung
		}
	}
	return f[0]
}

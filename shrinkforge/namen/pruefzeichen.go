// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package namen

// Das Prüfzeichen (seit 0.28.0, Nutzerwunsch 18.12.2026): "cf" direkt vor
// Auflösung und Codec,
//
//	Big.Film.2024.cf.1080p.h264.mp4
//
// heißt "gemessen, Umwandeln lohnt nicht". Bis 0.27.x hieß das ".h264" am
// Namensende — seit "Namen bereinigen" in CryptBridge-v2 jedem H.264 den
// Codec in den Namen schreibt, sagt ".h264" nur noch, was drin ist.
//
// Es gilt für jedes Ziel (Nutzerentscheidung: einfach halten). Wer eine
// solche Datei trotzdem umwandeln will, nimmt das "cf" aus dem Namen; in
// CryptBridge-v2 genügt ein Haken. Das Zeichen zählt nur an seinem Platz,
// direkt vor den Angaben am Ende, damit ein "CF" im Titel nie eines ist.

import "strings"

// Pruefzeichen ist das Zeichen im Namen.
const Pruefzeichen = "cf"

// endAngabenAb gibt, wo die Angaben am Ende eines Namens (Auflösung, HDR,
// Codec ...) beginnen; len(teile), wenn es keine gibt.
func endAngabenAb(teile []string) int {
	i := len(teile)
	for i > 0 && istEndAngabe(teile[i-1]) {
		i--
	}
	return i
}

// istEndAngabe: Auflösung, Codec, HDR und die übrigen Angaben, die am Ende
// eines Videonamens stehen.
func istEndAngabe(teil string) bool {
	t := strings.ToLower(teil)
	return aufloesungMarke.MatchString(t) || codecMarken[t] || hdrMarken[t] || markierungenBehalten[t]
}

// zeichenStelle gibt die Stelle des Prüfzeichens in teile, -1 für keines:
// direkt vor den Angaben am Ende, und es muss welche geben.
func zeichenStelle(teile []string) int {
	ab := endAngabenAb(teile)
	if ab == len(teile) || ab == 0 || !strings.EqualFold(teile[ab-1], Pruefzeichen) {
		return -1
	}
	return ab - 1
}

// TraegtPruefzeichen sagt, ob ein Name (ohne Endung) das Prüfzeichen an
// seinem Platz trägt.
func TraegtPruefzeichen(ohneEndung string) bool {
	return zeichenStelle(strings.Split(ohneEndung, ".")) >= 0
}

// OhnePruefzeichen nimmt das Prüfzeichen aus einem Namen (ohne Endung).
func OhnePruefzeichen(ohneEndung string) string {
	teile := strings.Split(ohneEndung, ".")
	i := zeichenStelle(teile)
	if i < 0 {
		return ohneEndung
	}
	return strings.Join(append(teile[:i:i], teile[i+1:]...), ".")
}

// MitPruefzeichen setzt das Prüfzeichen in einen Namen (ohne Endung):
// direkt vor die Angaben am Ende. Es steht danach genau einmal darin.
func MitPruefzeichen(ohneEndung string) string {
	teile := strings.Split(OhnePruefzeichen(ohneEndung), ".")
	ab := endAngabenAb(teile)
	var neu []string
	for _, t := range append(append(append([]string{}, teile[:ab]...), Pruefzeichen), teile[ab:]...) {
		if t != "" {
			neu = append(neu, t)
		}
	}
	return strings.Join(neu, ".")
}

// codecImNamen vereinheitlicht die Codec-Angaben der Namen.
var codecImNamen = map[string]string{"x264": "h264", "avc": "h264", "x265": "h265", "hevc": "h265"}

// CodecImNamen gibt den Codec, den ein Name (ohne Endung) nennt, so wie
// Codec ihn schreibt ("x265" -> "h265"); "" für keinen. Es gilt die letzte
// Angabe.
func CodecImNamen(ohneEndung string) string {
	teile := strings.Split(ohneEndung, ".")
	for i := len(teile) - 1; i >= 0; i-- {
		t := strings.ToLower(teile[i])
		if !codecMarken[t] {
			continue
		}
		if c, ok := codecImNamen[t]; ok {
			return c
		}
		return t
	}
	return ""
}

// SchonGeprueft sagt, ob ein Video mit diesem Namen (ohne Endung) und diesem
// Codec (wie ffprobe ihn nennt) schon gemessen wurde: es trägt das
// Prüfzeichen, und der Codec im Namen ist der, der wirklich drin ist. Ein
// Name, der etwas anderes verspricht, als drin ist, zählt nicht.
func SchonGeprueft(ohneEndung, inhaltCodec string) bool {
	drin := Codec(inhaltCodec)
	return drin != "" && CodecImNamen(ohneEndung) == drin && TraegtPruefzeichen(ohneEndung)
}

// Gemessen ist der Name (ohne Endung) eines Videos, das gemessen wurde und
// so bleibt, wie es ist (die Umwandlung lohnte nicht): der Codec, der
// wirklich drin ist, steht als letzte Angabe darin (sonst kommt er ans Ende,
// eine alte Kennung wie ".h265" fällt dafür weg), und direkt vor den Angaben
// das Prüfzeichen ("Film.2020.1080p.x264" -> "Film.2020.cf.1080p.x264",
// "Film" mit H.264 -> "Film.cf.h264"). Ohne bekannten Codec bleibt der Name,
// wie er ist: ein Zeichen ohne Codec zählte nicht (SchonGeprueft).
func Gemessen(ohneEndung, inhaltCodec string) string {
	codec := Codec(inhaltCodec)
	if codec == "" {
		return ohneEndung
	}
	rest := KennungenEntfernen(OhnePruefzeichen(ohneEndung))
	teile := strings.Split(rest, ".")
	// Der Codec muss unter den Angaben am Ende stehen: nur dort zählt das
	// Zeichen davor ("Film.x264.GRP" bekäme sonst "Film.x264.GRP.cf").
	if CodecImNamen(strings.Join(teile[endAngabenAb(teile):], ".")) != codec {
		rest += "." + codec
	}
	return MitPruefzeichen(rest)
}

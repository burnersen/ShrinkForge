// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package namen

// Package namen bereinigt die Namen von Videos (seit 0.14.0, Nutzerwunsch:
// wie NVENCForge; seit 0.28.0 ein eigenes Paket, damit CryptBridge-v2 genau
// dieselben Regeln nutzt und sie nur hier gepflegt werden). Aus
//
//	Anna.Beispiel.--.@Studio.--.Ein.Titel,.Teil.2,.XY1234.--.2023-08-20.720p.mp4
//
// wird das Ergebnis
//
//	Anna.Beispiel.Studio.Ein.Titel.Teil.2.XY1234.2023.08.20.720p.av1.mkv
//
// Die Regeln stammten bis 0.27.x unverändert aus NVENCForge (normalizeName,
// extractTrailingMarkers, cleanFileBaseName). Seit 0.28.0 zerlegt
// zerlegen.go den Namen in Titel und Angaben, mit einer Filterliste, die
// sich ändern lässt (Nutzerwunsch 18.12.2026). CloudForge bereinigt nur den
// Namen des Ergebnisses — Originale werden nie umbenannt.

import (
	"regexp"
	"strings"
	"unicode"
)

// markierungenBehalten sind Angaben, die am Ende eines Videonamens stehen
// können (istEndAngabe: wo das Prüfzeichen hingehört).
var markierungenBehalten = map[string]bool{
	"h264": true, "h265": true,
	"x264": true, "x265": true,
	"hevc": true, "av1": true, "vp9": true,
	"720p": true, "1080p": true, "1440p": true, "2160p": true, "4k": true,
	"hdr": true, "hdr10": true, "sdr": true,
	"10bit": true, "8bit": true,
	"aac": true, "ac3": true, "eac3": true, "dts": true, "opus": true,
}

var (
	rauteMitZiffer = regexp.MustCompile(`#(\d)`)
	mehrerePunkte  = regexp.MustCompile(`\.{2,}`)
)

// Bereinigen liefert den bereinigten Namen (ohne Dateiendung) — oder "",
// wenn nichts Brauchbares übrig bleibt. Dann gilt der alte Name. Es gelten
// die Regeln ab Werk (Standard).
func Bereinigen(ohneEndung string) string { return Standard.Bereinigen(ohneEndung) }

// Bereinigen: der Titel, dahinter genau einmal Prüfzeichen, Auflösung, HDR
// und Codec, so wie sie im Namen standen (zerlegen.go).
func (r Regeln) Bereinigen(ohneEndung string) string {
	z := r.zerlegen(ohneEndung, "")
	return zusammensetzen(z.titel, z.geprueft, z.aufl, z.hdr, z.codec)
}

// Ergebnisname ist der Name eines Ergebnisses ohne Endung, bevor der neue
// Codec dazukommt: der Titel, Auflösung und HDR, ohne Prüfzeichen und ohne
// den alten Codec ("Film.2019.1080p.WEB-DL.x264" -> "Film.2019.1080p").
func (r Regeln) Ergebnisname(ohneEndung string) string {
	z := r.zerlegen(ohneEndung, "")
	return zusammensetzen(z.titel, false, z.aufl, z.hdr, "")
}

// zeichenBereinigen lässt Buchstaben und Ziffern jeder Schrift stehen (auch
// Umlaute), macht aus allem anderen — Leerzeichen, Satz- und Sonderzeichen —
// einen Punkt und fasst mehrere Punkte zu einem zusammen. Aus "#1" wird "Nr1".
func zeichenBereinigen(name string) string {
	name = rauteMitZiffer.ReplaceAllString(name, "Nr$1")
	name = strings.ReplaceAll(name, "#", "")
	name = strings.Map(func(zeichen rune) rune {
		if unicode.IsLetter(zeichen) || unicode.IsDigit(zeichen) {
			return zeichen
		}
		return '.'
	}, name)
	name = mehrerePunkte.ReplaceAllString(name, ".")
	return strings.Trim(name, ".")
}

// Kennungen kennzeichnen alles, was CloudForge selbst erzeugt (seit 0.11.0,
// wie NVENCForge). Bis 0.24.0 wurde eine Datei mit einer dieser Kennungen nie
// wieder angefasst; seit 0.25.0 entscheidet der Inhalt — die Kennungen dienen
// nur noch dem Namen des Ergebnisses und ".h264" als Zeichen "schon geprüft".
var Kennungen = []string{".av1", ".h264", ".h265", ".remux"}

// KennungenEntfernen nimmt alle Kennungen vom Ende eines Namens, gross oder
// klein geschrieben ("Film.AV1.h265" -> "Film").
func KennungenEntfernen(name string) string {
	for {
		gekuerzt := false
		for _, suffix := range Kennungen {
			if len(name) > len(suffix) && strings.HasSuffix(strings.ToLower(name), suffix) {
				name = name[:len(name)-len(suffix)]
				gekuerzt = true
			}
		}
		if !gekuerzt {
			return name
		}
	}
}

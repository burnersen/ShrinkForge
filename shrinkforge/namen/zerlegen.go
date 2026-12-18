// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package namen

// Schlanke Namen (seit 0.28.0, Nutzerwunsch 18.12.2026: "nur noch den
// nackten Dateinamen, Auflösung, Codec und die Prüfkennung"). Ein Name wird
// in seine Teile zerlegt:
//
//	Charlottes Web (2006) German DL 1080p BluRay x264-GRP
//	-> Titel "Charlottes.Web.2006", Auflösung 1080p, Codec x264
//
// Technische Angaben (Auflösung, Codec, HDR, eindeutige Behälter wie mp4)
// fallen überall heraus und stehen danach genau einmal hinten. Wörter der
// Filterliste (Herkunft, Ton, Sprache: bluray, web, dl, german ...) fallen
// nur hinter dem Titel heraus, also nach Jahr, Folge (S01E01) oder der
// ersten technischen Angabe, und nur, wenn sie neben einer anderen Angabe
// oder ganz am Ende stehen. So bleibt "Charlottes.Web" ganz, und auch
// "Serie.S01E01.Web.of.Lies". Bis 0.27.x fielen Wörter wie Web, Internal,
// Proper mitten aus dem Titel, sobald hinten eine Angabe stand.

import (
	"regexp"
	"strings"
)

// StandardFilter sind die Wörter, die ab Werk aus Namen fallen. In
// CloudForge stehen sie in der INI (namensfilter), in CryptBridge-v2 in den
// Einstellungen; beide lassen sich ändern.
var StandardFilter = []string{
	// Herkunft und Freigabe
	"web", "webrip", "webdl", "dl", "bluray", "bdrip", "brrip", "bdremux", "remux",
	"hdtv", "hdrip", "dvdrip", "dvd", "dvdr", "uhd", "hd", "p2p",
	"proper", "repack", "rerip", "internal", "limited",
	// Bild und Ton
	"10bit", "8bit", "dv", "dovi", "dts", "dtshd", "ma", "truehd", "atmos",
	"aac", "ac3", "eac3", "dd", "ddp", "flac", "opus", "lpcm", "xvid", "divx",
	// Sprache
	"german", "ger", "dubbed", "multi", "dual",
	// Behälter, die auch ein Wort sein können
	"avi", "mov", "ts", "mpg", "mpeg",
}

// Regeln sind die Namensregeln mit einer Filterliste.
type Regeln struct {
	Filter []string
}

// Standard sind die Regeln ab Werk.
var Standard = Regeln{Filter: StandardFilter}

// filterMenge macht aus der Liste eine Menge, kleingeschrieben und so
// bereinigt, wie die Teile eines Namens es sind ("WEB-DL" -> "webdl").
func (r Regeln) filterMenge() map[string]bool {
	m := make(map[string]bool, len(r.Filter))
	for _, w := range r.Filter {
		w = strings.ToLower(strings.ReplaceAll(zeichenBereinigen(w), ".", ""))
		if w != "" {
			m[w] = true
		}
	}
	return m
}

// FilterLesen macht aus einem Text (durch Komma, Leerzeichen oder Zeilen
// getrennt) eine Filterliste.
func FilterLesen(text string) []string {
	var liste []string
	gesehen := map[string]bool{}
	for _, w := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\n' || r == '\r' || r == '\t' }) {
		w = strings.ToLower(strings.ReplaceAll(zeichenBereinigen(w), ".", ""))
		if w != "" && !gesehen[w] {
			gesehen[w] = true
			liste = append(liste, w)
		}
	}
	return liste
}

// FilterText ist die Liste als Text für INI und Einstellungen.
func FilterText(liste []string) string { return strings.Join(liste, ", ") }

var (
	// "H.264", "h 265" -> "h264", "h265"
	hPunktCodec = regexp.MustCompile(`(?i)(^|[\s._\-\[\(])h[\s._]?(26[45])($|[\s._\-\]\)])`)
	// Tonkanäle hinter einem Tonformat: "DDP5.1", "AAC2.0", "DD51", "DTS-HD.MA.5.1"
	tonKanaele = regexp.MustCompile(`(?i)(^|[\s._\-\[\(])((?:ddp|dd\+?|e-?ac-?3|ac-?3|aac|dts(?:-?hd)?(?:[\s._\-]?ma)?|truehd|flac|opus|lpcm|pcm|atmos))[\s._\-]?[1-9][\s._]?[0-9]($|[\s._\-\]\)])`)
	// Die Gruppe am Ende: "x264-GRP", "BluRay-GRP"
	gruppeAmEnde = regexp.MustCompile(`(?i)((?:^|[\s._\-\[\(])(?:x26[45]|h26[45]|hevc|avc|av1|vp9|xvid|divx|[0-9]{3,4}p|bluray|webrip|webdl|web-dl|hdtv|dvdrip|bdrip|brrip|remux|hdrip))-[A-Za-z0-9]+$`)

	jahrMuster  = regexp.MustCompile(`^(19|20)[0-9]{2}$`)
	folgeMuster = regexp.MustCompile(`^(?i:s[0-9]{1,2}e[0-9]{1,3}|s[0-9]{1,2}|[0-9]{1,2}x[0-9]{2})$`)
	nackteAufl  = map[string]bool{"480": true, "576": true, "720": true, "1080": true, "1440": true, "2160": true, "4320": true}
	// eindeutigeBehaelter fallen überall heraus.
	eindeutigeBehaelter = map[string]bool{"mp4": true, "mkv": true, "m4v": true, "webm": true, "wmv": true, "flv": true, "m2ts": true}
)

// zerlegt ist ein Name in seinen Teilen.
type zerlegt struct {
	titel    []string // was vom Namen bleibt, in seiner Reihenfolge (Jahr und Folge gehören dazu)
	geprueft bool     // das Prüfzeichen stand darin
	aufl     string   // die letzte Auflösung im Namen, kleingeschrieben
	hdr      []string // HDR-Angaben, jede einmal
	codec    string   // die letzte Codec-Angabe, kleingeschrieben
}

// art eines Teils.
type art int

const (
	artTitel   art = iota
	artTechnik     // Auflösung, Codec, HDR, eindeutiger Behälter: fällt immer heraus
	artAnker       // Jahr oder Folge: bleibt, aber dahinter beginnt der Angaben-Teil
	artNeben       // Prüfzeichen oder nackte Auflösung: fällt heraus, wenn es neben einer Angabe oder am Ende steht
	artFilter      // Wort der Filterliste
)

// zerlegen nimmt einen Namen ohne Endung auseinander. codec ist der Codec,
// den das Video wirklich hat (wie Codec ihn schreibt), oder "": ein Teil, der
// genau so heißt, ist auch eine Codec-Angabe ("weirdcodec").
func (r Regeln) zerlegen(ohneEndung, codec string) zerlegt {
	name := hPunktCodec.ReplaceAllString(ohneEndung, "${1}h${2}${3}")
	name = tonKanaele.ReplaceAllString(name, "${1}${2}${3}")
	name = gruppeAmEnde.ReplaceAllString(name, "${1}")
	teile := strings.Split(zeichenBereinigen(name), ".")
	if len(teile) == 1 && teile[0] == "" {
		return zerlegt{}
	}
	filter := r.filterMenge()

	arten := make([]art, len(teile))
	anker := len(teile)
	for i, t := range teile {
		k := strings.ToLower(t)
		switch {
		case aufloesungMarke.MatchString(k) || codecMarken[k] || (codec != "" && k == codec) || hdrMarken[k] || eindeutigeBehaelter[k]:
			arten[i] = artTechnik
		case i > 0 && (jahrMuster.MatchString(k) || folgeMuster.MatchString(k)):
			arten[i] = artAnker
		case i > 0 && (k == Pruefzeichen || nackteAufl[k]):
			arten[i] = artNeben
		case filter[k]:
			arten[i] = artFilter
		}
		if i > 0 && anker == len(teile) && (arten[i] == artTechnik || arten[i] == artAnker) {
			anker = i
		}
	}

	// Was herausfällt: Technik immer; Prüfzeichen und nackte Auflösungen
	// ("1080"), wenn sie neben etwas stehen, das herausfällt, oder am Ende
	// (sonst würde "Room.1080" beim zweiten Mal anders); Filterwörter hinter dem
	// Anker, wenn sie neben etwas stehen, das herausfällt, oder alles
	// dahinter herausfällt. Bis nichts mehr dazukommt.
	weg := make([]bool, len(teile))
	for i := range teile {
		weg[i] = arten[i] == artTechnik
	}
	neben := func(i int) bool {
		return (i > 0 && weg[i-1]) || (i+1 < len(teile) && weg[i+1])
	}
	amEnde := func(i int) bool {
		for j := i + 1; j < len(teile); j++ {
			if !weg[j] {
				return false
			}
		}
		return true
	}
	for geaendert := true; geaendert; {
		geaendert = false
		for i := range teile {
			if weg[i] {
				continue
			}
			switch {
			case arten[i] == artNeben && (neben(i) || amEnde(i)),
				arten[i] == artFilter && i > anker && (neben(i) || amEnde(i)):
				weg[i] = true
				geaendert = true
			}
		}
	}

	var z zerlegt
	for i, t := range teile {
		k := strings.ToLower(t)
		if !weg[i] {
			if t != "" {
				z.titel = append(z.titel, t)
			}
			continue
		}
		switch {
		case k == Pruefzeichen:
			z.geprueft = true
		case aufloesungMarke.MatchString(k):
			z.aufl = k
		case hdrMarken[k]:
			if !enthaelt(z.hdr, k) {
				z.hdr = append(z.hdr, k)
			}
		case codecMarken[k] || (codec != "" && k == codec):
			z.codec = k
		}
	}
	return z
}

func enthaelt(liste []string, s string) bool {
	for _, x := range liste {
		if x == s {
			return true
		}
	}
	return false
}

// zusammensetzen: Titel, Prüfzeichen, Auflösung, HDR, Codec.
func zusammensetzen(titel []string, geprueft bool, aufl string, hdr []string, codec string) string {
	teile := append([]string{}, titel...)
	if geprueft {
		teile = append(teile, Pruefzeichen)
	}
	teile = append(teile, aufl)
	teile = append(teile, hdr...)
	teile = append(teile, codec)
	var neu []string
	for _, t := range teile {
		if t != "" {
			neu = append(neu, t)
		}
	}
	return strings.Join(neu, ".")
}

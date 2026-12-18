// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Schwarze Ränder abschneiden (seit 1.4.0, NVENCForges AutoCrop.go,
// Nutzerwunsch 18.12.2026; Standard AUS, INI raenderAbschneiden).
//
// Was es bringt, hat NVENCForge gemessen (23.08.2026): Mit festem CQ spart
// der Schnitt rund ein Viertel des Balkenanteils (2.35:1, 24 % Balken: 6 %
// kleiner). Mit Auto-CQ wird das Ergebnis eher GRÖSSER, und das ist der
// eigentliche Gewinn: Mitkodierte schwarze Balken schönen die VMAF-Messung,
// Auto-CQ wählt dann einen zu sparsamen Wert, und Breitbildfilme bekommen
// heimlich weniger Qualität als eingestellt. Ohne Balken misst VMAF nur das
// echte Bild.
//
// Gesucht wird mit cropdetect an neun Stellen zwischen 10 und 90 % der
// Laufzeit (je 4 s, zusammen rund 2 s je Datei). Geschnitten wird nur, wenn
// sich zwei Drittel der Stellen an jeder Kante einig sind (sonst wechselt das
// Bildformat, etwa IMAX-Szenen), wenn mindestens 2 % und höchstens 50 % der
// Fläche wegfallen, nie bei Bild-Untertiteln (PGS, VobSub, DVB: sie sitzen an
// festen Stellen und lägen danach ausserhalb des Bildes) und nie, wenn in
// einem Balken eingebrannte Untertitel stehen. Oben und unten, links und
// rechts wird gleich viel geschnitten (die kleinere Seite zählt), damit das
// Bild in der Mitte bleibt.

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Zuschnitt ist der Bildausschnitt in Pixeln der Quelle, in der Reihenfolge
// des ffmpeg-Filters crop: Breite, Höhe, Abstand links, Abstand oben. Der
// Nullwert heisst: nichts abschneiden.
type Zuschnitt struct {
	Breite, Hoehe, X, Y int
}

// Gesetzt sagt, ob etwas abgeschnitten wird.
func (z Zuschnitt) Gesetzt() bool { return z.Breite > 0 && z.Hoehe > 0 }

// Filter ist der ffmpeg-Filter für diesen Ausschnitt.
func (z Zuschnitt) Filter() string {
	return fmt.Sprintf("crop=%d:%d:%d:%d", z.Breite, z.Hoehe, z.X, z.Y)
}

// WegProzent: so viel der Bildfläche fällt weg.
func (z Zuschnitt) WegProzent(breite, hoehe int) float64 {
	gesamt := breite * hoehe
	if gesamt <= 0 || !z.Gesetzt() {
		return 0
	}
	return float64(gesamt-z.Breite*z.Hoehe) * 100 / float64(gesamt)
}

// Beschreibung für das Protokoll: "oben 140 / unten 140 px".
func (z Zuschnitt) Beschreibung(breite, hoehe int) string {
	var teile []string
	if oben, unten := z.Y, hoehe-z.Hoehe-z.Y; oben > 0 || unten > 0 {
		teile = append(teile, fmt.Sprintf("oben %d / unten %d", oben, unten))
	}
	if links, rechts := z.X, breite-z.Breite-z.X; links > 0 || rechts > 0 {
		teile = append(teile, fmt.Sprintf("links %d / rechts %d", links, rechts))
	}
	if len(teile) == 0 {
		return "nichts"
	}
	return strings.Join(teile, ", ") + " px"
}

func (z Zuschnitt) passtIn(breite, hoehe int) bool {
	return z.Gesetzt() && z.X >= 0 && z.Y >= 0 && z.X+z.Breite <= breite && z.Y+z.Hoehe <= hoehe
}

// quellMasse: die Grösse des Bildes, mit dem gerechnet wird — nach dem
// Abschneiden, falls etwas abgeschnitten wird.
func quellMasse(info VideoInfo) (breite, hoehe int) {
	if info.Zuschnitt.Gesetzt() {
		return info.Zuschnitt.Breite, info.Zuschnitt.Hoehe
	}
	return info.Breite, info.Hoehe
}

const (
	raenderProben         = 9            // Stellen über die Laufzeit
	raenderProbeSek       = 4.0          // Länge einer Stelle
	raenderToleranzPx     = 4            // so nah gilt als gleich (Rundung)
	raenderMehrheitProz   = 67           // so viele Stellen müssen sich einig sein
	raenderGrenze         = 24.0 / 255.0 // Schwarz-Schwelle als Anteil (10 bit!)
	raenderMinWegProz     = 2            // darunter lohnt kein Schnitt
	raenderMinBildProz    = 50           // so viel Bild muss bleiben
	raenderVonAnteil      = 0.10         // Vorspann bleibt aussen vor
	raenderBisAnteil      = 0.90         // Abspann auch
	untertitelBalkenMinPx = 24           // ein Balken, in dem Text stehen kann
	untertitelMinBreite   = 12           // Prozent der Bildbreite für eine Textzeile
	untertitelMitteToler  = 10           // Prozent: so mittig sitzt eine Textzeile
	untertitelTreffer     = 2            // so oft muss Text gesehen werden
)

// raenderErkennenFilter: Die Schwelle steht als Anteil, nicht als Zahl:
// Nur so rechnet ffmpeg sie auf die Bittiefe um. Eine feste 24 lag bei
// 10-bit-Material unter Schwarz (64), und NVENCForge fand an HDR-Filmen nie
// einen Balken (gemessen 23.08.2026).
func raenderErkennenFilter() string {
	return fmt.Sprintf("cropdetect=limit=%.5f:round=2:reset=0", raenderGrenze)
}

var cropdetectZeile = regexp.MustCompile(`crop=(-?\d+):(-?\d+):(-?\d+):(-?\d+)`)

// cropdetectLesen nimmt den letzten Vorschlag von cropdetect (reset=0: er
// fasst die ganze Stelle zusammen).
func cropdetectLesen(ausgabe string) (Zuschnitt, bool) {
	alle := cropdetectZeile.FindAllStringSubmatch(ausgabe, -1)
	if len(alle) == 0 {
		return Zuschnitt{}, false
	}
	m := alle[len(alle)-1]
	var n [4]int
	for i := range n {
		wert, err := strconv.Atoi(m[i+1])
		if err != nil {
			return Zuschnitt{}, false
		}
		n[i] = wert
	}
	z := Zuschnitt{Breite: n[0], Hoehe: n[1], X: n[2], Y: n[3]}
	if !z.Gesetzt() || z.X < 0 || z.Y < 0 {
		return Zuschnitt{}, false
	}
	return z, true
}

// raenderStellen verteilt die Stellen zwischen 10 und 90 % der Laufzeit.
func raenderStellen(dauerSek float64, anzahl int) []float64 {
	if dauerSek <= raenderProbeSek || anzahl <= 1 {
		return []float64{0}
	}
	erste := dauerSek * raenderVonAnteil
	letzte := dauerSek*raenderBisAnteil - raenderProbeSek
	if letzte <= erste {
		return []float64{max(0, dauerSek/2-raenderProbeSek/2)}
	}
	schritt := (letzte - erste) / float64(anzahl-1)
	stellen := make([]float64, 0, anzahl)
	for i := 0; i < anzahl; i++ {
		stellen = append(stellen, erste+schritt*float64(i))
	}
	return stellen
}

func kantenMedian(werte []int) int {
	sortiert := append([]int(nil), werte...)
	sort.Ints(sortiert)
	return sortiert[(len(sortiert)-1)/2]
}

func einige(werte []int, bezug int) int {
	n := 0
	for _, w := range werte {
		if abs := w - bezug; abs <= raenderToleranzPx && abs >= -raenderToleranzPx {
			n++
		}
	}
	return n
}

// raenderAusProben fasst die Vorschläge der Stellen zu einem Schnitt
// zusammen: je Kante der Median, und nur wenn sich zwei Drittel einig sind.
// Oben/unten und links/rechts gleich viel (die kleinere Seite), gerade Zahlen.
func raenderAusProben(proben []Zuschnitt, breite, hoehe int) (Zuschnitt, string) {
	if len(proben) == 0 {
		return Zuschnitt{}, "die Suche fand nichts Brauchbares"
	}
	var oben, unten, links, rechts []int
	for _, p := range proben {
		oben = append(oben, p.Y)
		unten = append(unten, hoehe-p.Hoehe-p.Y)
		links = append(links, p.X)
		rechts = append(rechts, breite-p.Breite-p.X)
	}
	noetig := (len(proben)*raenderMehrheitProz + 99) / 100
	for _, kante := range [][]int{oben, unten, links, rechts} {
		if einige(kante, kantenMedian(kante)) < noetig {
			return Zuschnitt{}, "das Bildformat wechselt im Film, das Bild bleibt ganz"
		}
	}
	senkrecht := max(0, min(kantenMedian(oben), kantenMedian(unten)))
	waagrecht := max(0, min(kantenMedian(links), kantenMedian(rechts)))
	senkrecht -= senkrecht % 2
	waagrecht -= waagrecht % 2
	if senkrecht == 0 && waagrecht == 0 {
		return Zuschnitt{}, "keine Ränder"
	}
	return Zuschnitt{Breite: breite - 2*waagrecht, Hoehe: hoehe - 2*senkrecht, X: waagrecht, Y: senkrecht}, ""
}

// untertitelAlsBilder nennt die Art, wenn die Datei Untertitel als Bilder hat.
func untertitelAlsBilder(codecs []string) (string, bool) {
	arten := []struct{ kennung, name string }{
		{"hdmv_pgs", "Blu-ray (PGS)"}, {"pgssub", "Blu-ray (PGS)"},
		{"dvd_sub", "DVD (VobSub)"}, {"vobsub", "DVD (VobSub)"},
		{"dvb_sub", "DVB"}, {"xsub", "XSUB"},
	}
	for _, c := range codecs {
		c = strings.ToLower(strings.TrimSpace(c))
		for _, a := range arten {
			if strings.Contains(c, a.kennung) {
				return a.name, true
			}
		}
	}
	return "", false
}

// cropdetectLauf ist ein Lauf von cropdetect an einer Stelle; vorher kann
// ein Ausschnitt stehen (für die Suche nach Text in einem Balken).
type cropdetectLauf func(ctx context.Context, ab float64, vorher string) (Zuschnitt, bool)

func cropdetectMitFFmpeg(ffmpegPfad, quelle string) cropdetectLauf {
	return func(ctx context.Context, ab float64, vorher string) (Zuschnitt, bool) {
		filter := raenderErkennenFilter()
		if vorher != "" {
			filter = vorher + "," + filter
		}
		// Ohne -loglevel error: cropdetect meldet sich auf der Stufe info.
		befehl := schonenderBefehl(ctx, ffmpegPfad, "-hide_banner", "-nostats", "-nostdin",
			"-ss", strconv.FormatFloat(ab, 'f', 3, 64), "-t", strconv.FormatFloat(raenderProbeSek, 'f', 3, 64),
			"-i", quelle, "-map", ersteFilmspur, "-vf", filter, "-an", "-sn", "-f", "null", "-")
		ausgabe, err := befehl.CombinedOutput()
		if err != nil && len(ausgabe) == 0 {
			return Zuschnitt{}, false
		}
		return cropdetectLesen(string(ausgabe))
	}
}

// RaenderFinden sucht schwarze Ränder. Ohne Schnitt kommt der Nullwert und
// in warum der Grund zurück ("keine Ränder", "Bild-Untertitel" ...).
func RaenderFinden(ctx context.Context, ffmpegPfad string, info VideoInfo) (Zuschnitt, string) {
	return raenderSuchen(ctx, info, cropdetectMitFFmpeg(ffmpegPfad, info.Pfad))
}

func raenderSuchen(ctx context.Context, info VideoInfo, lauf cropdetectLauf) (Zuschnitt, string) {
	breite, hoehe := info.Breite, info.Hoehe
	if breite <= 0 || hoehe <= 0 {
		return Zuschnitt{}, "Bildgrösse unbekannt"
	}
	if art, ja := untertitelAlsBilder(info.UntertitelCodecs); ja {
		return Zuschnitt{}, art + "-Untertitel sitzen an festen Stellen und lägen danach ausserhalb des Bildes"
	}
	type probe struct {
		ab float64
		z  Zuschnitt
	}
	var proben []probe
	for _, ab := range raenderStellen(info.DauerSek, raenderProben) {
		if ctx.Err() != nil {
			return Zuschnitt{}, "abgebrochen"
		}
		if z, ok := lauf(ctx, ab, ""); ok && z.passtIn(breite, hoehe) {
			proben = append(proben, probe{ab, z})
		}
	}
	nur := make([]Zuschnitt, 0, len(proben))
	for _, p := range proben {
		nur = append(nur, p.z)
	}
	z, warum := raenderAusProben(nur, breite, hoehe)
	if warum != "" {
		return Zuschnitt{}, warum
	}
	if !z.passtIn(breite, hoehe) {
		return Zuschnitt{}, "der Ausschnitt läge ausserhalb des Bildes"
	}
	weg := z.WegProzent(breite, hoehe)
	if weg < raenderMinWegProz {
		return Zuschnitt{}, fmt.Sprintf("die Ränder sind zu schmal, um sich zu lohnen (%.1f %%)", weg)
	}
	if 100-weg < raenderMinBildProz {
		return Zuschnitt{}, fmt.Sprintf("verdächtig: es fielen %.0f %% weg, das Bild bleibt ganz", weg)
	}

	// Eingebrannte Untertitel in einem Balken (oben oder unten): an den
	// Stellen, wo die Suche dort etwas sah, gezielt im Balken nachsehen.
	// Eine Textzeile ist breit genug und sitzt in der Mitte.
	balken := []struct {
		name string
		z    Zuschnitt
	}{}
	if unten := hoehe - z.Y - z.Hoehe; unten >= untertitelBalkenMinPx {
		balken = append(balken, struct {
			name string
			z    Zuschnitt
		}{"unteren", Zuschnitt{Breite: breite, Hoehe: unten, X: 0, Y: z.Y + z.Hoehe}})
	}
	if z.Y >= untertitelBalkenMinPx {
		balken = append(balken, struct {
			name string
			z    Zuschnitt
		}{"oberen", Zuschnitt{Breite: breite, Hoehe: z.Y, X: 0, Y: 0}})
	}
	for _, b := range balken {
		treffer := 0
		for _, p := range proben {
			if p.z.Y >= b.z.Y+b.z.Hoehe-raenderToleranzPx || p.z.Y+p.z.Hoehe <= b.z.Y+raenderToleranzPx {
				continue // an dieser Stelle reichte nichts in den Balken
			}
			if ctx.Err() != nil {
				return Zuschnitt{}, "abgebrochen"
			}
			if t, ok := lauf(ctx, p.ab, b.z.Filter()); ok && textzeile(t, breite) {
				if treffer++; treffer >= untertitelTreffer {
					return Zuschnitt{}, "im " + b.name + " Balken stehen eingebrannte Untertitel"
				}
			}
		}
	}
	return z, ""
}

// textzeile: breit genug und mittig, wie eine Zeile Untertitel.
func textzeile(z Zuschnitt, breite int) bool {
	if !z.Gesetzt() || breite <= 0 || z.Breite*100 < breite*untertitelMinBreite {
		return false
	}
	abstand := (z.X + z.Breite/2) - breite/2
	if abstand < 0 {
		abstand = -abstand
	}
	return abstand*100 <= breite*untertitelMitteToler
}

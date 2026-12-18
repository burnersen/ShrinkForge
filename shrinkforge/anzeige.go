// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Die Anzeige für die eigentliche Arbeit: welcher Schritt gerade läuft, wie
// weit er ist und wie lange es noch dauert.
//
// Warum so viel Aufwand um eine Anzeige: Ein Film braucht weit über eine
// Stunde. Ein Fenster, das so lange nur einen Dateinamen zeigt, sieht aus wie
// abgestürzt — genau so ist es beim ersten echten Lauf am 22.09.2026
// passiert. Die Umwandlung lief sauber durch, wirkte aber kaputt.
//
// Drei Arten der Ausgabe:
//   - Übersicht (bildschirm.go): im Terminal während des Umwandelns, eine
//     feste Fläche wie bei NVENCForge, die sich nur aktualisiert.
//   - Terminal ohne Übersicht (etwa bei -analyse): eine Balkenzeile, die sich
//     selbst überschreibt.
//   - Datei oder Pipe: ruhige ganze Zeilen, der Balken nur alle 10 %.

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

const (
	balkenBreite    = 20
	schrittSpalte   = 21                     // "5/5 Ergebnis ablegen" passt hinein
	neuZeichnenAlle = 250 * time.Millisecond // öfter bringt nichts, es flackert nur
	logStufeProzent = 10                     // in eine Datei nur alle 10 %
)

// Anzeige gibt den Verlauf aus — auf einem Terminal mit einem Balken, der sich
// selbst überschreibt, in einer Logdatei mit ruhigen ganzen Zeilen.
//
// Seit 0.19.0 können mehrere Dateien gleichzeitig laufen (parallelDateien).
// Jede bekommt dann ihren eigenen Platz (NeuerPlatz): eine Anzeige mit eigenem
// Schritt, Fortschritt und eigenen Zeilen, die sich Terminal, Übersicht und
// Protokoll mit den anderen teilt. Mit nur einem Platz sieht alles genau so
// aus wie vorher.
//
// Alle Methoden sind gegen gleichzeitigen Aufruf gesichert: Die Übersicht wird
// zusätzlich im Sekundentakt und bei jeder Größenänderung des Fensters aus
// einer eigenen Goroutine neu gezeichnet, und jeder Platz meldet aus seiner
// eigenen Goroutine.
type Anzeige struct {
	*anzeigeKern
	*platz
}

// anzeigeKern ist, was sich alle Plätze teilen. Sein Mutex schützt auch die
// Plätze.
type anzeigeKern struct {
	mu         sync.Mutex
	amTerminal bool
	zeileOffen bool

	uebersicht *uebersicht // nil, solange keine Übersicht offen ist

	// Seit 0.9.0 schreibt jede Anzeige zusätzlich ins Protokoll (nil = nicht).
	protokoll *Protokoll

	plaetze  []*platz // in der Reihenfolge, in der sie angelegt wurden
	parallel int      // so viele Dateien laufen höchstens gleichzeitig (Plaetze), 0 = eine

	// Seit 1.0.0: Ereignisse für die Oberfläche (ereignisse.go), nil = keine.
	ereignisse io.Writer

	// mass (seit 1.5.0) nennt den Qualitätswert, wie ihn die Oberfläche
	// zeigt: "CQ" auf der Grafikkarte, "CRF" beim Prozessor, leer = unbekannt.
	mass string
}

// platz ist alles, was zu genau einer laufenden Datei gehört.
type platz struct {
	datei          string // "Datei 2/5", steht im Fenstertitel
	schritt        string // "3/5 Umwandeln"
	schrittName    string // "Umwandeln"
	schrittLaeuft  bool
	beginn         time.Time
	letztesMal     time.Time
	letzteStufe    int
	protokollStufe int
	messungen      []string

	// vorsilbe steht vor jeder Protokollzeile, sobald mehrere Plätze
	// arbeiten — sonst wüsste man nicht, zu welcher Datei sie gehört.
	vorsilbe string

	// Für die Übersicht (bildschirm.go).
	dateiNummer     int
	dateiName       string // leer = dieser Platz hat gerade keine Datei
	dateiPfad       string // wie Datei sie nannte, für die Ereignisse
	dateiBeginn     time.Time
	dateiZeilen     []string // Info-Zeile und fertige Schritte der laufenden Datei
	stand           kern.Stand
	standDa         bool
	umwandelnVorbei bool    // die Datei ist schon hinter dem Umwandeln
	laufendeMessung int     // CRF der gerade laufenden Messung, 0 = keine
	prognoseBytes   float64 // geglättete Hochrechnung der Ergebnisgrösse
	quelleBytes     int64
	dateiSchaetzung time.Duration // für die ganze laufende Datei
	letzterStand    time.Time     // zuletzt an die Oberfläche gemeldet
}

// ProtokollSetzen lässt alles, was die Anzeige ausgibt, auch ins Protokoll
// schreiben.
func (a *Anzeige) ProtokollSetzen(p *Protokoll) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.protokoll = p
}

// protokolliere schreibt ins Protokoll, falls eines gesetzt ist. Der
// Aufrufer hält a.mu.
func (a *Anzeige) protokolliere(text string) {
	a.protokoll.Zeile(a.mitVorsilbe(text))
}

// mitVorsilbe stellt die Dateinummer vor eine Zeile, wenn mehrere Dateien
// gleichzeitig laufen. Leerzeilen gliedern nur und bleiben leer.
func (a *Anzeige) mitVorsilbe(text string) string {
	if a.vorsilbe == "" {
		return text
	}
	zeilen := strings.Split(text, "\n")
	for i, zeile := range zeilen {
		if strings.TrimSpace(zeile) != "" {
			zeilen[i] = a.vorsilbe + zeile
		}
	}
	return strings.Join(zeilen, "\n")
}

// mehrerePlaetze sagt, ob mehrere Dateien gleichzeitig laufen können.
func (a *Anzeige) mehrerePlaetze() bool {
	return a.parallel > 1
}

// NeueAnzeige prüft einmal, wohin geschrieben wird, und richtet sich danach.
func NeueAnzeige() *Anzeige {
	kern := &anzeigeKern{amTerminal: schreibtAufTerminal()}
	if jsonModus {
		kern.amTerminal, kern.ereignisse = false, os.Stdout
	}
	p := &platz{}
	kern.plaetze = []*platz{p}
	return &Anzeige{anzeigeKern: kern, platz: p}
}

// Plaetze liefert die Anzeigen für anzahl gleichzeitig laufende Dateien. Bei
// einer ist das diese Anzeige selbst — dann ändert sich nichts. Bei mehreren
// bekommt jede einen eigenen Platz; der dieser Anzeige bleibt für Meldungen,
// die zu keiner Datei gehören.
func (a *Anzeige) Plaetze(anzahl int) []*Anzeige {
	if anzahl <= 1 {
		return []*Anzeige{a}
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	a.parallel = anzahl
	anzeigen := make([]*Anzeige, anzahl)
	for i := range anzeigen {
		p := &platz{}
		a.plaetze = append(a.plaetze, p)
		anzeigen[i] = &Anzeige{anzeigeKern: a.anzeigeKern, platz: p}
	}
	return anzeigen
}

// PlatzFrei meldet, dass dieser Platz keine Datei mehr bearbeitet. Die
// Übersicht zeigt ihn dann nicht mehr.
func (a *Anzeige) PlatzFrei() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.dateiName, a.schrittLaeuft, a.dateiZeilen = "", false, nil
	if a.uebersicht != nil {
		a.uebersichtZeichnen()
	}
}

// Datei kündigt die nächste Datei an. pfad darf ein ganzer Pfad sein (die
// Oberfläche ordnet ihr Ergebnis damit zu) oder nur der Name.
func (a *Anzeige) Datei(nummer, gesamt int, pfad string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	name := filepath.Base(pfad)
	a.dateiPfad = pfad

	kopf := fmt.Sprintf("[%d/%d] %s", nummer, gesamt, name)
	a.datei = fmt.Sprintf("Datei %d/%d", nummer, gesamt)
	if a.mehrerePlaetze() {
		a.vorsilbe = fmt.Sprintf("[%d/%d] ", nummer, gesamt)
	}
	a.schrittLaeuft = false
	a.titel(a.datei)
	a.protokoll.Zeile(kopf) // nennt die Nummer schon selbst
	a.platz.neueDatei(nummer, name)
	a.melden("datei", map[string]any{"nummer": nummer, "gesamt": gesamt, "name": name, "pfad": pfad})

	if u := a.uebersicht; u != nil {
		u.dateiGesamt = gesamt
		u.protokoll = append(u.protokoll, "", kopf)
		a.uebersichtZeichnen()
		return
	}
	a.zeileSchliessen()
	fmt.Printf("\n%s\n", kopf)
}

// Schritt beginnt einen neuen Arbeitsschritt.
func (a *Anzeige) Schritt(nummer, gesamt int, name string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.zeileSchliessen()
	a.schrittName = name
	a.schritt = fmt.Sprintf("%d/%d %s", nummer, gesamt, name)
	a.schrittLaeuft = true
	a.beginn = time.Now()
	a.letztesMal = time.Time{}
	a.letzteStufe = -1
	a.protokollStufe = 0 // 0 % steht schon in der Zeile "... läuft"
	a.messungen = nil
	a.titel(fmt.Sprintf("%s - %s", a.schrittName, a.datei))
	a.protokolliere(fmt.Sprintf("  %s ...", a.schritt))

	a.platz.neuerSchritt()
	a.melden("schritt", map[string]any{"nummer": nummer, "gesamt": gesamt, "name": name})
	switch {
	case a.uebersicht != nil:
		a.uebersichtZeichnen()
	case a.amTerminal:
		a.zeichnen("...")
	default:
		fmt.Println(a.mitVorsilbe(fmt.Sprintf("  %s ...", a.schritt)))
	}
}

// Stand meldet, wie weit der laufende Schritt ist. Passt als Rueckmeldung.
func (a *Anzeige) Stand(s kern.Stand) {
	a.mu.Lock()
	defer a.mu.Unlock()

	prozent := int(math.Round(begrenzt(s.Anteil) * 100))
	a.standMelden(s.Anteil, map[string]any{"anteil": begrenzt(s.Anteil), "tempo": s.Tempo,
		"rest": int(s.Rest.Seconds()), "text": s.Text, "fps": s.BilderProSek,
		"kbps": s.BitrateKbps, "bytes": s.Bytes, "zeile": standText(s)})

	// Ins Protokoll nur alle 10 % — sonst stünden dort Tausende Zeilen je Film.
	if stufe := prozent / logStufeProzent; stufe > a.protokollStufe {
		a.protokollStufe = stufe
		a.protokolliere("      " + standText(s))
	}

	if a.amTerminal {
		fertig := s.Anteil >= 1
		if a.uebersicht != nil {
			a.platz.standMerken(s) // auch ungezeichnet merken, sonst zappelt die Prognose
		}
		if !fertig && time.Since(a.letztesMal) < neuZeichnenAlle {
			return
		}
		a.letztesMal = time.Now()
		a.titel(fmt.Sprintf("%d %% %s - %s", prozent, a.schrittName, a.datei))
		if a.uebersicht != nil {
			a.uebersichtZeichnen()
			return
		}
		a.zeichnen(standText(s))
		return
	}

	if stufe := prozent / logStufeProzent; stufe > a.letzteStufe {
		a.letzteStufe = stufe
		fmt.Println(a.mitVorsilbe("      " + standText(s)))
	}
}

// Messung meldet eine Qualitätsmessung von Auto-CQ. Ein negativer VMAF-Wert
// heisst: die Messung beginnt gerade. mittel ist der Mittelwert; weicht er
// vom gemessenen Wert ab (Messen am Perzentil, seit 0.19.0), nennt ihn das
// Protokoll dazu — die Übersicht bleibt beim entscheidenden Wert, sonst
// passen die Messungen nicht mehr in eine Zeile.
func (a *Anzeige) Messung(crf int, vmaf, mittel float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.melden("messung", map[string]any{"crf": crf, "vmaf": vmaf, "mittel": mittel, "mass": a.mass})
	if vmaf < 0 {
		switch {
		case a.uebersicht != nil:
			a.laufendeMessung = crf
			a.uebersichtZeichnen()
		case a.amTerminal:
			laufend := fmt.Sprintf("misst CRF %d ...", crf)
			a.zeichnen(strings.Join(append(a.messungen, laufend), "   "))
		}
		return
	}

	a.messungen = append(a.messungen, fmt.Sprintf("CRF %d = %s", crf, kern.Komma(vmaf, 1)))
	zeile := fmt.Sprintf("      CRF %d ergibt VMAF %s", crf, kern.Komma(vmaf, 2))
	if mittel != vmaf {
		zeile += fmt.Sprintf(" (Mittel %s)", kern.Komma(mittel, 2))
	}
	a.protokolliere(zeile)
	switch {
	case a.uebersicht != nil:
		a.laufendeMessung = 0
		a.uebersichtZeichnen()
	case a.amTerminal:
		a.zeichnen(strings.Join(a.messungen, "   "))
	default:
		fmt.Println(a.mitVorsilbe(zeile))
	}
}

// SchrittFertig schliesst den laufenden Schritt mit seinem Ergebnis ab.
func (a *Anzeige) SchrittFertig(ergebnis string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	text := fmt.Sprintf("%s (%s)", ergebnis, uhrText(time.Since(a.beginn)))
	a.schrittLaeuft = false
	a.melden("fertig", map[string]any{"schritt": a.schritt, "text": text})
	a.protokolliere(fmt.Sprintf("  %-*s %s", schrittSpalte, a.schritt, text))

	switch {
	case a.uebersicht != nil:
		a.dateiZeile(fmt.Sprintf("  %-*s %s", schrittSpalte, a.schritt, text))
		a.uebersichtZeichnen()
	case a.amTerminal:
		a.zeichnen(text)
		a.zeileSchliessen()
	default:
		fmt.Println(a.mitVorsilbe("      " + text))
	}
}

// Zeile gibt eine gewöhnliche Zeile aus. Eine offene Balkenzeile wird vorher
// abgeschlossen, damit nichts übereinander steht.
func (a *Anzeige) Zeile(format string, werte ...any) {
	a.mu.Lock()
	defer a.mu.Unlock()

	text := fmt.Sprintf(format, werte...)
	a.protokolliere(text)
	a.melden("zeile", map[string]any{"text": text})
	if a.uebersicht != nil {
		for _, zeile := range strings.Split(text, "\n") {
			a.dateiZeile(zeile)
		}
		a.uebersichtZeichnen()
		return
	}
	a.zeileSchliessen()
	fmt.Println(a.mitVorsilbe(text))
}

// Titel setzt den Fenstertitel. Er steht auch in der Taskleiste — so sieht
// man den Stand, ohne das Fenster aufzumachen.
func (a *Anzeige) Titel(text string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.titel(text)
}

// titel setzt den Fenstertitel. Laufen mehrere Dateien gleichzeitig, bleibt
// er stehen: Jede würde ihn sonst im Viertelsekundentakt an sich reissen.
func (a *Anzeige) titel(text string) {
	if a.amTerminal && !a.mehrerePlaetze() {
		fmt.Printf("\033]0;ShrinkForge - %s\007", text)
	}
}

// zeichnen überschreibt die aktuelle Zeile. \033[K löscht den Rest der
// Zeile, falls der neue Text kürzer ist als der alte.
//
// Die Zeile wird auf die Fensterbreite gekürzt: Ist sie länger, bricht das
// Terminal sie um, und das \r springt nur noch an den Anfang der zweiten
// Hälfte — jede neue Meldung stünde dann hinter der alten statt darüber.
func (a *Anzeige) zeichnen(inhalt string) {
	breite, _ := fensterMasse()
	zeile := fmt.Sprintf("  %-*s %s", schrittSpalte, a.schritt, inhalt)
	fmt.Printf("\r%s\033[K", sichtbarKuerzen(zeile, breite-1))
	a.zeileOffen = true
}

func (a *Anzeige) zeileSchliessen() {
	if a.zeileOffen {
		fmt.Println()
		a.zeileOffen = false
	}
}

// standText baut die Fortschrittszeile: Balken, Prozent, Restzeit, Tempo.
func standText(s kern.Stand) string {
	anteil := begrenzt(s.Anteil)
	voll := int(math.Round(anteil * balkenBreite))

	teile := []string{
		"[" + strings.Repeat("#", voll) + strings.Repeat("-", balkenBreite-voll) + "]",
		fmt.Sprintf("%3d %%", int(math.Round(anteil*100))),
	}
	if s.Rest > 0 {
		teile = append(teile, "noch "+uhrText(s.Rest))
	}
	if s.Tempo > 0 {
		teile = append(teile, "Tempo "+kern.Komma(s.Tempo, 2)+"x")
	}
	if s.Text != "" {
		teile = append(teile, s.Text)
	}
	return strings.Join(teile, "  ")
}

// uhrText gibt eine Dauer so aus, wie man sie sagen würde.
func uhrText(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%d Sek", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d Min", int(d.Minutes()))
	default:
		stunden := int(d.Hours())
		minuten := int(d.Minutes()) - stunden*60
		return fmt.Sprintf("%d Std %d Min", stunden, minuten)
	}
}

func begrenzt(anteil float64) float64 {
	return math.Max(0, math.Min(anteil, 1))
}

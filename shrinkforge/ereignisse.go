// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Ereignisse für die Oberfläche (seit 1.0.0): Mit -json schreibt der Lauf
// zusätzlich zu seinen gewohnten Zeilen jedes Ereignis der Anzeige als eine
// Zeile "SF:{...}" auf die Standardausgabe. Die Oberfläche (Paket
// oberflaeche) startet den Lauf als eigenes Programm und liest diese Zeilen;
// alle anderen Zeilen zeigt sie, wie sie sind. Angehalten wird über die
// Standardeingabe: eine Zeile "stop" oder ihr Ende beendet den Lauf geordnet,
// wie Strg+C im Terminal (auch unter Windows, wo es kein SIGINT gibt).

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

// EreignisVorsilbe beginnt jede Ereigniszeile.
const EreignisVorsilbe = "SF:"

// standTakt: Stände gehen höchstens so oft an die Oberfläche.
const standTakt = time.Second

// jsonModus ist an, wenn das Programm mit -json läuft.
var jsonModus bool

// EreignisseSetzen lässt die Anzeige ihre Ereignisse nach w schreiben.
func (a *Anzeige) EreignisseSetzen(w io.Writer) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ereignisse = w
}

// melden schreibt ein Ereignis. Der Aufrufer hält a.mu.
func (a *Anzeige) melden(art string, felder map[string]any) {
	if a.ereignisse == nil {
		return
	}
	if felder == nil {
		felder = map[string]any{}
	}
	felder["art"] = art
	felder["platz"] = a.platzNummer()
	zeile, err := json.Marshal(felder)
	if err != nil {
		return
	}
	_, _ = io.WriteString(a.ereignisse, EreignisVorsilbe+string(zeile)+"\n") // eine verlorene Zeile kostet nur Anzeige
}

// platzNummer: 0 ist der Platz für Meldungen ohne Datei, 1 bis n die Plätze
// gleichzeitig laufender Dateien.
func (a *Anzeige) platzNummer() int {
	for i, p := range a.plaetze {
		if p == a.platz {
			return i
		}
	}
	return 0
}

// standMelden gibt einen Stand höchstens im standTakt weiter, den letzten
// (100 %) immer. Der Aufrufer hält a.mu.
func (a *Anzeige) standMelden(anteil float64, felder map[string]any) {
	if a.ereignisse == nil {
		return
	}
	if anteil < 1 && time.Since(a.letzterStand) < standTakt {
		return
	}
	a.letzterStand = time.Now()
	a.melden("stand", felder)
}

// laufKontext endet mit Strg+C, dem Schliessen des Fensters, beim
// Herunterfahren und, mit -json, mit "stop" oder dem Ende der Eingabe.
func laufKontext() (context.Context, context.CancelFunc) {
	ctx, aufhoeren := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	if !jsonModus {
		return ctx, aufhoeren
	}
	ctx, abbrechen := context.WithCancel(ctx)
	go aufStopWarten(os.Stdin, abbrechen)
	return ctx, func() { abbrechen(); aufhoeren() }
}

// aufStopWarten bricht ab, sobald die Eingabe "stop" sagt oder endet. Eine
// Zeile "ohne PFAD" (seit 1.2.0) nimmt eine wartende Datei aus der
// Warteschlange oder bricht eine laufende allein ab; "dazu PFAD" hängt eine
// Datei oder einen Ordner hinten an.
func aufStopWarten(eingabe io.Reader, abbrechen context.CancelFunc) {
	leser := bufio.NewScanner(eingabe)
	leser.Buffer(make([]byte, 4096), 64*1024)
	for leser.Scan() {
		zeile := strings.TrimSpace(leser.Text())
		if zeile == "stop" {
			break
		}
		if pfad, ok := strings.CutPrefix(zeile, "ohne "); ok {
			auslassenWuenschen(pfad)
		}
		if pfad, ok := strings.CutPrefix(zeile, "dazu "); ok {
			dazuWuenschen(pfad)
		}
	}
	abbrechen()
}

// Wer gerade eine Warteschlange abarbeitet, nimmt "ohne PFAD" und
// "dazu PFAD" entgegen.
var (
	auslassenMu sync.Mutex
	auslassenFn func(pfad string)
	dazuFn      func(pfad string)
)

// auslassenSetzen meldet die Warteschlange an (nil: keine mehr).
func auslassenSetzen(f func(pfad string)) {
	auslassenMu.Lock()
	defer auslassenMu.Unlock()
	auslassenFn = f
}

// dazuSetzen meldet an, wer "dazu PFAD" annimmt (nil: keiner mehr).
func dazuSetzen(f func(pfad string)) {
	auslassenMu.Lock()
	defer auslassenMu.Unlock()
	dazuFn = f
}

func auslassenWuenschen(pfad string) {
	auslassenMu.Lock()
	defer auslassenMu.Unlock()
	if auslassenFn != nil {
		auslassenFn(pfad)
	}
}

// dazuWuenschen: ohne Warteschlange (ein anderer Lauf, schon zu Ende) sagt
// die Oberfläche "zu spät", damit sie einen neuen Lauf anbieten kann.
func dazuWuenschen(pfad string) {
	auslassenMu.Lock()
	f := dazuFn
	auslassenMu.Unlock()
	if f != nil {
		f(pfad) // ausserhalb der Sperre: sucht im Ordner, das dauert
		return
	}
	NeueAnzeige().Dazu(pfad, -1)
}

// MassSetzen legt fest, wie der Qualitätswert heißt (seit 1.5.0): CQ, wenn
// auf der Grafikkarte kodiert wird, sonst CRF.
func (a *Anzeige) MassSetzen(karte bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.mass = "CRF"
	if karte {
		a.mass = "CQ"
	}
}

// Liste nennt der Oberfläche alle Dateien des Laufs mit ihren Grössen.
func (a *Anzeige) Liste(pfade []string, groessen []int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	dateien := make([]map[string]any, len(pfade))
	for i, pfad := range pfade {
		dateien[i] = map[string]any{"pfad": pfad, "bytes": groessen[i]}
	}
	a.melden("liste", map[string]any{"dateien": dateien})
}

// Ausgelassen sagt der Oberfläche, dass eine Datei aus der Schlange ist.
func (a *Anzeige) Ausgelassen(pfad string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.melden("ausgelassen", map[string]any{"pfad": pfad})
}

// Dazu meldet, wie viele Dateien unter pfad hinten angehängt wurden; -1:
// zu spät, der Lauf geht schon zu Ende.
func (a *Anzeige) Dazu(pfad string, neu int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.melden("dazu", map[string]any{"pfad": pfad, "neu": neu})
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Mehrere Dateien gleichzeitig (seit 0.19.0, parallelDateien): Jeder Platz
// holt sich die nächste Datei aus einer gemeinsamen Warteschlange — die
// dicksten zuerst, wie bisher. Was eine Datei ergab, verbucht immer nur der
// aufrufende Ablauf (Bilanz, Gedächtnis, Vorfahrt), eine Datei nach der
// anderen; der Platz wartet darauf und fängt erst danach die nächste an. Mit
// nur einem Platz ist das genau der Ablauf von früher.

import (
	"context"
	"path/filepath"
	"sync"
)

// dateiSchlange verteilt die offenen Dateien auf die Plätze.
type dateiSchlange struct {
	mu       sync.Mutex
	pfade    []string
	groessen []int64 // passend zu pfade, für die Restzeit
	weiter   int     // Index der nächsten noch nicht angefangenen Datei
	gestoppt bool    // nichts Neues mehr anfangen (Abbruch, Vorfahrt)

	// Seit 1.2.0 (die Warteschlange der Oberfläche): eine laufende Datei
	// lässt sich allein abbrechen, und solange ein Platz arbeitet, lassen
	// sich Dateien hinten anhängen.
	laufend     map[string]context.CancelFunc
	einzeln     map[string]bool // allein abgebrochen
	geschlossen bool            // alle Plätze sind fertig, nichts kommt mehr dazu
	aktiv       int             // Plätze, die noch Dateien holen
}

func neueDateiSchlange(pfade []string, groessen []int64) *dateiSchlange {
	return &dateiSchlange{pfade: pfade, groessen: groessen}
}

// naechste gibt die nächste Datei heraus, nummer zählt ab 1. ok ist false,
// wenn alle angefangen sind oder die Schlange gestoppt wurde.
func (s *dateiSchlange) naechste() (nummer int, pfad string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.gestoppt || s.weiter >= len(s.pfade) {
		// Holt der letzte Platz nichts mehr, ist die Schlange zu: unter
		// derselben Sperre, damit nichts dazukommt, das keiner mehr nimmt.
		if s.aktiv--; s.aktiv <= 0 {
			s.geschlossen = true
		}
		return 0, "", false
	}
	s.weiter++
	return s.weiter, s.pfade[s.weiter-1], true
}

// vorschau nennt die Datei, die als nächste drankommt — leer, wenn keine mehr.
func (s *dateiSchlange) vorschau() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.weiter >= len(s.pfade) {
		return ""
	}
	return s.pfade[s.weiter]
}

// nichtAngefangen liefert die Grössen der Dateien, die noch warten.
func (s *dateiSchlange) nichtAngefangen() []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]int64(nil), s.groessen[s.weiter:]...)
}

func (s *dateiSchlange) anzahl() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.pfade)
}

// auslassen nimmt eine Datei heraus, die noch nicht angefangen ist (seit
// 1.2.0: das ✕ in der Warteschlange der Oberfläche). Eine angefangene oder
// unbekannte Datei bleibt, wie sie ist; dann ist das Ergebnis false.
func (s *dateiSchlange) auslassen(pfad string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := s.weiter; i < len(s.pfade); i++ {
		if s.pfade[i] == pfad {
			s.pfade = append(s.pfade[:i:i], s.pfade[i+1:]...)
			s.groessen = append(s.groessen[:i:i], s.groessen[i+1:]...)
			return true
		}
	}
	return false
}

// anfangen gibt der Datei pfad einen eigenen Kontext, den einzelnStoppen
// abbrechen kann. fertig muss danach gerufen werden.
func (s *dateiSchlange) anfangen(ctx context.Context, pfad string) context.Context {
	dateiCtx, abbrechen := context.WithCancel(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.laufend == nil {
		s.laufend, s.einzeln = map[string]context.CancelFunc{}, map[string]bool{}
	}
	s.laufend[pfad] = abbrechen
	return dateiCtx
}

// fertig meldet das Ende der Datei; einzeln sagt, ob sie allein abgebrochen
// wurde.
func (s *dateiSchlange) fertig(pfad string) (einzeln bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if abbrechen := s.laufend[pfad]; abbrechen != nil {
		abbrechen()
	}
	delete(s.laufend, pfad)
	einzeln = s.einzeln[pfad]
	delete(s.einzeln, pfad)
	return einzeln
}

// einzelnStoppen bricht nur die laufende Datei pfad ab (das ✕ an ihrer
// Zeile); der Lauf geht mit der nächsten weiter. false: läuft gerade nicht.
func (s *dateiSchlange) einzelnStoppen(pfad string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	abbrechen := s.laufend[pfad]
	if abbrechen == nil {
		return false
	}
	s.einzeln[pfad] = true
	abbrechen()
	return true
}

// dazu hängt Dateien hinten an, die noch nicht in der Schlange stehen.
// Gibt die Zahl der neuen zurück; -1, wenn der Lauf schon zu Ende geht.
func (s *dateiSchlange) dazu(pfade []string, groessen []int64) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.geschlossen || s.gestoppt {
		return -1
	}
	da := make(map[string]bool, len(s.pfade))
	for _, p := range s.pfade {
		da[p] = true
	}
	neu := 0
	for i, p := range pfade {
		if da[p] {
			continue
		}
		da[p] = true
		s.pfade = append(s.pfade, p)
		s.groessen = append(s.groessen, groessen[i])
		neu++
	}
	return neu
}

// schliessen: alle Plätze sind fertig, ab jetzt kommt nichts mehr dazu
// (auch die, die wegen eines Abbruchs ohne naechste aufhörten).
func (s *dateiSchlange) schliessen() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.geschlossen = true
}

// liste ist eine Kopie aller Dateien mit ihren Grössen.
func (s *dateiSchlange) liste() ([]string, []int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.pfade...), append([]int64(nil), s.groessen...)
}

// stoppen lässt keine neue Datei mehr anfangen; was läuft, läuft zu Ende.
func (s *dateiSchlange) stoppen() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gestoppt = true
}

// dateiMeldung bringt das Ergebnis einer Datei zum Verbuchen. Über antwort
// sagt der Hauptablauf, ob der Platz weitermachen soll.
type dateiMeldung struct {
	anz      *Anzeige
	pfad     string
	ergebnis DateiErgebnis
	antwort  chan bool
}

// Verbucher nimmt das Ergebnis einer Datei entgegen und sagt, ob es
// weitergehen soll. Er läuft nie gleichzeitig mit sich selbst.
type Verbucher func(anz *Anzeige, pfad string, ergebnis DateiErgebnis) (weiter bool)

// dateienAbarbeiten lässt jeden Ablauf (einen je Platz) Dateien aus der
// Schlange holen und bearbeiten, bis sie leer ist oder verbuchen anhält.
// Kehrt erst zurück, wenn alle Plätze fertig sind.
func dateienAbarbeiten(ctx context.Context, schlange *dateiSchlange, ablaeufe []*Ablauf, verbuchen Verbucher) {
	meldungen := make(chan dateiMeldung)
	var laufend sync.WaitGroup
	allein := len(ablaeufe) == 1
	for _, ablauf := range ablaeufe {
		laufend.Add(1)
		go func(ablauf *Ablauf) {
			defer laufend.Done()
			platzArbeiten(ctx, schlange, ablauf, allein, meldungen)
		}(ablauf)
	}
	schlange.mu.Lock()
	schlange.aktiv = len(ablaeufe)
	schlange.mu.Unlock()
	go func() {
		laufend.Wait()
		schlange.schliessen()
		close(meldungen)
	}()

	for m := range meldungen {
		weiter := verbuchen(m.anz, m.pfad, m.ergebnis)
		if !weiter {
			schlange.stoppen() // auch die anderen Plätze fangen nichts Neues an
		}
		m.antwort <- weiter
	}
}

// platzArbeiten ist die Schleife eines Platzes. allein: Es gibt nur diesen
// einen — dann holt er die nächste Datei schon während des Umwandelns
// (vorab.go), wie bis 0.18.0. Mit mehreren Plätzen nicht: Die anderen halten
// die Kerne beschäftigt, während einer herunterlädt, und welcher Platz die
// nächste Datei bekommt, steht vorher nicht fest.
func platzArbeiten(ctx context.Context, schlange *dateiSchlange, ablauf *Ablauf, allein bool, meldungen chan<- dateiMeldung) {
	anz := ablauf.Anzeige
	if !allein {
		defer anz.PlatzFrei()
	}
	for {
		nummer, pfad, ok := schlange.naechste()
		if !ok {
			return
		}
		anz.Datei(nummer, schlange.anzahl(), pfad)
		anz.Warteschlange(restDauer(schlange.nichtAngefangen(), ablauf.erfahrung()))
		ablauf.Naechste = ""
		if allein {
			ablauf.Naechste = schlange.vorschau()
		}

		ergebnis := ablauf.EineDatei(schlange.anfangen(ctx, pfad), pfad)
		if schlange.fertig(pfad) && ergebnis.Abgebrochen() && ctx.Err() == nil {
			// Nur diese Datei wurde abgebrochen (✕): nichts zu verbuchen,
			// das Original bleibt, es geht mit der nächsten weiter.
			anz.Ausgelassen(pfad)
			anz.Zeile("Abgebrochen: %s - das Original bleibt, weiter mit der naechsten.", filepath.Base(pfad))
			continue
		}
		antwort := make(chan bool)
		meldungen <- dateiMeldung{anz: anz, pfad: pfad, ergebnis: ergebnis, antwort: antwort}
		if !<-antwort {
			return
		}
	}
}

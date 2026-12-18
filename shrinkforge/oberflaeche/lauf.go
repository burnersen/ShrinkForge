// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Ein Lauf ist ein eigenes Programm ("shrinkforge -json ..."): Stürzt es ab
// oder hängt es, bleibt die Seite da. Es schreibt seine gewohnten Zeilen und
// dazwischen Ereignisse "SF:{...}" (main/ereignisse.go). Angehalten wird es
// mit "stop" auf seiner Eingabe, wie Strg+C im Terminal; antwortet es nicht,
// nach stopFrist hart.

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// ereignisVorsilbe beginnt die Ereigniszeilen des Laufs (main.EreignisVorsilbe).
const ereignisVorsilbe = "SF:"

// hoechstensEreignisse: so viele hebt die Seite auf, ältere fallen weg.
const hoechstensEreignisse = 5000

// stopFrist: so lange darf ein Lauf nach "stop" aufräumen. Seit 1.2.0 fünf
// Minuten: ffmpeg schliesst die Vorschau ab, und sie wird abgelegt.
var stopFrist = 5 * time.Minute

// Ereignis ist eine Zeile des Laufs. Art "text" ist eine gewöhnliche Zeile,
// "ende" das Ende des Laufs; alles andere kommt so vom Lauf.
type Ereignis struct {
	Nummer int            `json:"nummer"`
	Art    string         `json:"art"`
	Daten  map[string]any `json:"daten,omitempty"`
	Text   string         `json:"text,omitempty"`
}

// Laeufe verwaltet den einen Lauf, der gleichzeitig laufen darf.
type Laeufe struct {
	mu         sync.Mutex
	befehl     *exec.Cmd
	eingabe    io.WriteCloser
	laeuft     bool
	art        string // "dateien" oder "automatik"
	beginn     time.Time
	ereignisse []Ereignis
	naechste   int // Nummer des nächsten Ereignisses
	neu        chan struct{}
	angehalten bool // "stop" ist geschickt, die Eingabe zu

	// Ende (darf nil sein) erfährt das Ende jedes Laufs mit seinem Code und
	// ob er angehalten wurde, ausserhalb der Sperre (abschalten.go).
	Ende func(code int, angehalten bool)
}

// NeueLaeufe legt die Verwaltung an.
func NeueLaeufe() *Laeufe {
	return &Laeufe{neu: make(chan struct{})}
}

// ErrLaeuftSchon: es läuft schon etwas.
var ErrLaeuftSchon = errors.New("es läuft schon ein Lauf")

// Starten startet befehl als neuen Lauf.
func (l *Laeufe) Starten(befehl *exec.Cmd, art string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.laeuft {
		return ErrLaeuftSchon
	}
	ausgabe, err := befehl.StdoutPipe()
	if err != nil {
		return err
	}
	befehl.Stderr = befehl.Stdout
	eingabe, err := befehl.StdinPipe()
	if err != nil {
		return err
	}
	if err := befehl.Start(); err != nil {
		return fmt.Errorf("Lauf lässt sich nicht starten: %w", err)
	}
	l.befehl, l.eingabe, l.laeuft, l.art, l.beginn = befehl, eingabe, true, art, time.Now()
	l.angehalten = false
	l.ereignisse = nil
	l.dazu(Ereignis{Art: "beginn", Daten: map[string]any{"art": art}})
	go l.lesen(ausgabe)
	return nil
}

// lesen nimmt die Ausgabe des Laufs Zeile für Zeile auf, bis er endet.
func (l *Laeufe) lesen(ausgabe io.Reader) {
	leser := bufio.NewScanner(ausgabe)
	leser.Buffer(make([]byte, 64*1024), 1024*1024)
	for leser.Scan() {
		zeile := leser.Text()
		e := Ereignis{Art: "text", Text: strings.TrimRight(zeile, "\r")}
		if roh, ok := strings.CutPrefix(zeile, ereignisVorsilbe); ok {
			var daten map[string]any
			if json.Unmarshal([]byte(roh), &daten) == nil {
				art, _ := daten["art"].(string)
				delete(daten, "art")
				e = Ereignis{Art: art, Daten: daten}
			}
		}
		if e.Art == "text" && strings.TrimSpace(e.Text) == "" {
			continue
		}
		l.mu.Lock()
		l.dazu(e)
		l.mu.Unlock()
	}
	_, _ = io.Copy(io.Discard, ausgabe) // eine zu lange Zeile: den Rest nicht stauen lassen

	l.mu.Lock()
	befehl := l.befehl
	l.mu.Unlock()
	err := befehl.Wait()
	code := 0
	var exitFehler *exec.ExitError
	switch {
	case errors.As(err, &exitFehler):
		code = exitFehler.ExitCode()
	case err != nil:
		code = -1
	}
	l.mu.Lock()
	l.laeuft = false
	l.dazu(Ereignis{Art: "ende", Daten: map[string]any{"code": code, "sekunden": int(time.Since(l.beginn).Seconds())}})
	ende, angehalten := l.Ende, l.angehalten
	l.mu.Unlock()
	if ende != nil {
		ende(code, angehalten)
	}
}

// dazu hängt ein Ereignis an und weckt alle, die warten. Der Aufrufer hält l.mu.
func (l *Laeufe) dazu(e Ereignis) {
	e.Nummer = l.naechste
	l.naechste++
	l.ereignisse = append(l.ereignisse, e)
	if len(l.ereignisse) > hoechstensEreignisse {
		l.ereignisse = l.ereignisse[len(l.ereignisse)-hoechstensEreignisse:]
	}
	close(l.neu)
	l.neu = make(chan struct{})
}

// Anhalten bittet den Lauf aufzuhören; nach stopFrist wird er beendet.
func (l *Laeufe) Anhalten() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.laeuft {
		return
	}
	_, _ = io.WriteString(l.eingabe, "stop\n") // endet er gerade selbst, ist das recht
	_ = l.eingabe.Close()
	l.angehalten = true
	befehl := l.befehl
	l.dazu(Ereignis{Art: "anhalten"})
	go func() {
		time.Sleep(stopFrist)
		l.mu.Lock()
		noch := l.laeuft && l.befehl == befehl
		l.mu.Unlock()
		if noch && befehl.Process != nil {
			_ = befehl.Process.Kill() // antwortet nicht mehr
		}
	}()
}

// Stand ist, was die Seite über den Lauf wissen muss.
type Stand struct {
	Laeuft     bool       `json:"laeuft"`
	Art        string     `json:"art"`
	Seit       int64      `json:"seit"` // Unix-Zeit des Beginns, 0 = nie gelaufen
	Ereignisse []Ereignis `json:"ereignisse"`
	Naechste   int        `json:"naechste"`
}

// Seit liefert alle Ereignisse ab Nummer ab. Gibt es keine neuen, wartet es
// bis zu warten auf welche (für das lange Abfragen der Seite).
func (l *Laeufe) Seit(ab int, warten time.Duration, fertig <-chan struct{}) Stand {
	l.mu.Lock()
	if ab >= l.naechste && warten > 0 {
		neu := l.neu
		l.mu.Unlock()
		select {
		case <-neu:
		case <-time.After(warten):
		case <-fertig:
		}
		l.mu.Lock()
	}
	defer l.mu.Unlock()
	s := Stand{Laeuft: l.laeuft, Art: l.art, Naechste: l.naechste, Ereignisse: []Ereignis{}}
	if !l.beginn.IsZero() {
		s.Seit = l.beginn.Unix()
	}
	for _, e := range l.ereignisse {
		if e.Nummer >= ab {
			s.Ereignisse = append(s.Ereignisse, e)
		}
	}
	return s
}

// Laeuft sagt, ob gerade ein Lauf arbeitet.
func (l *Laeufe) Laeuft() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.laeuft
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Wie weit ein langer Vorgang ist, und wer es wissen will: Der Kern meldet,
// das Programm zeigt an (CloudForge: anzeige.go).

import (
	"strconv"
	"strings"
	"time"
)

// Stand beschreibt, wie weit ein langer Vorgang gerade ist.
type Stand struct {
	Anteil float64       // 0 bis 1
	Tempo  float64       // Vielfaches der Echtzeit, 0 = unbekannt
	Rest   time.Duration // geschätzte Restzeit, 0 = unbekannt
	Text   string        // Zusatz, etwa "1,2 von 3,6 GB"

	// Nur beim Umwandeln bekannt, sonst 0.
	Position     float64 // erreichte Stelle im Film in Sekunden
	Bild         int64   // Nummer des zuletzt fertigen Bildes
	BilderProSek float64
	BitrateKbps  float64
	Bytes        int64 // bisher geschriebene Bytes des Ergebnisses
}

// Rueckmeldung nimmt den Stand eines Vorgangs entgegen. nil ist erlaubt und
// heisst: niemand will es wissen.
type Rueckmeldung func(Stand)

// RestzeitSchaetzen rechnet aus dem bisherigen Tempo hoch. Ganz am Anfang
// wäre die Zahl reiner Zufall, deshalb erst ab 1 %.
func RestzeitSchaetzen(verstrichen time.Duration, anteil float64) time.Duration {
	if anteil < 0.01 || anteil >= 1 {
		return 0
	}
	return time.Duration(float64(verstrichen) * (1 - anteil) / anteil)
}

// Komma schreibt eine Zahl mit deutschem Dezimalkomma.
func Komma(wert float64, stellen int) string {
	return strings.Replace(strconv.FormatFloat(wert, 'f', stellen, 64), ".", ",", 1)
}

// Melder nimmt entgegen, was der Kern unterwegs zu sagen hat: Schritte,
// ihren Ausgang, Hinweise, den Stand und jede Messung von Auto-CQ.
// CloudForge zeigt es im Fenster und schreibt es ins Protokoll (Anzeige in
// anzeige.go), CryptBridge-v2 zeigt es auf seiner Seite.
type Melder interface {
	Schritt(nummer, gesamt int, name string)
	SchrittFertig(ergebnis string)
	Zeile(format string, werte ...any)
	Stand(s Stand)
	Messung(crf int, vmaf, mittel float64)
}

// Wertemelder ist ein Melder, der die Wahl von Auto-CQ und die vorhergesagte
// Ersparnis auch als Werte bekommt, nicht nur als Text (CryptBridge-v2 zeigt
// sie in seinen eigenen Worten). Der Kern fragt nach, ob der Melder es ist.
type Wertemelder interface {
	Melder
	// Gewaehlt: der CRF, mit dem umgewandelt wird, und was Auto-CQ dafür
	// erwartet (VMAF, Anteil der Quelle).
	Gewaehlt(a AutoCQErgebnis)
	// Vorhergesagt: wie viel Prozent kleiner die Datei voraussichtlich
	// wird, bevor sie umgewandelt wird (negativ: grösser).
	Vorhergesagt(ersparnisProzent float64)
}

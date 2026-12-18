// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Texte über Messwerte, die Kern und Programm gleich schreiben.

import (
	"fmt"
	"strings"
)

// VMAFText nennt einen VMAF-Wert. Wurde am Perzentil gemessen, steht der
// Mittelwert dahinter — so bleibt er mit den Läufen bis 0.18.0 vergleichbar.
func VMAFText(wert, mittel float64) string {
	if wert <= 0 {
		return "ohne VMAF-Messung" // zu kurzer Clip, fester CRF (seit 0.26.0)
	}
	text := "VMAF " + Komma(wert, 1)
	if mittel > 0 && Komma(mittel, 1) != Komma(wert, 1) {
		text += " (Mittel " + Komma(mittel, 1) + ")"
	}
	return text
}

// VMAFZielText nennt das Ziel zusammen mit dem Wert, an dem gemessen wird
// (seit 0.19.0) — "92,0" allein liesse sich nicht mit den Läufen davor
// vergleichen, die am Mittelwert gemessen haben. Beim Perzentil steht das
// Sicherheitsnetz für den Mittelwert dabei (seit 0.19.1, siehe massgeblich).
func VMAFZielText(e Einstellungen) string {
	if e.VMAFPerzentil > 0 {
		return fmt.Sprintf("%s (%d-%%-Perzentil, Mittel mindestens %s)",
			Komma(e.ZielVMAFPerzentil, 1), e.VMAFPerzentil, Komma(e.ZielVMAF, 1))
	}
	return Komma(e.ZielVMAF, 1) + " (Mittelwert)"
}

// AutoCQText fasst die Wahl von Auto-CQ für die Anzeige zusammen.
func AutoCQText(a AutoCQErgebnis) string {
	if a.Fest {
		return fmt.Sprintf("entfaellt, fester Wert %d (eingestellt statt Auto-CQ)", a.CRF)
	}
	if a.OhneMessung {
		return fmt.Sprintf("entfaellt (zu kurz zum Messen), fester CRF %d", a.CRF)
	}
	text := fmt.Sprintf("gewaehlt CRF %d, erwartet %s", a.CRF, VMAFText(a.ErwarteterWert(), a.ErwarteterMittelwert()))
	if a.AnteilQuelle > 0 {
		text += fmt.Sprintf(", ~%.0f %% der Quelle", a.AnteilQuelle*100)
	}
	if a.Gedeckelt {
		text += ", gedeckelt"
	}
	return text
}

// LohntNichtText erklärt, warum eine Datei nach der Qualitätsmessung nicht
// umgewandelt, sondern nur umgepackt wird.
func LohntNichtText(erwartetProzent, verlangtProzent float64) string {
	if erwartetProzent < 0 {
		return fmt.Sprintf("wuerde voraussichtlich %.0f%% GROESSER (Quelle schon stark komprimiert)",
			-erwartetProzent)
	}
	// Eine Nachkommastelle: Gerundet stand am 29.09.2026 "nur 15% kleiner,
	// verlangt sind 15%" da, obwohl es knapp darunter war.
	return fmt.Sprintf("voraussichtlich nur %s%% kleiner, verlangt sind %.0f%% (Quelle schon stark komprimiert)",
		Komma(erwartetProzent, 1), verlangtProzent)
}

// GrossAnfang schreibt den ersten Buchstaben gross ("lohnt nicht" -> "Lohnt nicht").
func GrossAnfang(text string) string {
	if text == "" {
		return text
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

// GroesseText gibt eine Dateigrösse in MB oder GB aus.
func GroesseText(bytes int64) string {
	const gb = 1024 * 1024 * 1024
	if bytes >= gb {
		return Komma(float64(bytes)/gb, 2) + " GB"
	}
	return fmt.Sprintf("%d MB", bytes/1024/1024)
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Die Automatik lässt Dateien in Ruhe, die noch wachsen (seit 1.2.0, wie der
// Überwachte Ordner von NVENCForgeGUI): Wer gerade etwas herunterlädt oder
// hineinkopiert, dessen Datei hat sich eben erst geändert. Sie kommt beim
// nächsten Mal dran, wenn sie ruhezeit lang still lag.

import (
	"os"
	"time"
)

// ruhezeit: so lange muss eine Datei unverändert liegen.
const ruhezeit = 30 * time.Second

// ruhendeDateien lässt weg, was sich in den letzten ruhe geändert hat.
// wachsend zählt, was wegfiel. Eine Datei, die es nicht mehr gibt, fällt auch weg.
func ruhendeDateien(dateien []string, jetzt time.Time, ruhe time.Duration) (ruhig []string, wachsend int) {
	for _, pfad := range dateien {
		info, err := os.Stat(pfad)
		if err != nil {
			continue
		}
		if jetzt.Sub(info.ModTime()) < ruhe {
			wachsend++
			continue
		}
		ruhig = append(ruhig, pfad)
	}
	return ruhig, wachsend
}

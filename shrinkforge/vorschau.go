// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Vorschau beim Abbruch (seit 1.2.0, Nutzerwunsch 18.12.2026, wie NVENCForges
// .preview.mkv): Wird eine Datei mitten im Umwandeln abgebrochen (Anhalten,
// das ✕ an ihrer Zeile, Fenster zu), beendet der Kern ffmpeg sanft, und das
// bis dahin Umgewandelte kommt als "NAME.preview.mkv" (oder .mp4) in den
// output-Ordner. Das Original bleibt unangetastet. Wird die Datei später
// fertig, verschwindet die Vorschau wieder.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// vorschauKennung steht im Namen jeder Vorschau.
const vorschauKennung = ".preview"

// vorschauPfadFuer: wohin die Vorschau einer Quelle kommt.
func vorschauPfadFuer(quellPfad, endung string, e kern.Einstellungen) string {
	return filepath.Join(ausgabeOrdnerFuer(quellPfad, e), ergebnisName(quellPfad, e)+vorschauKennung+endung)
}

// istVorschau erkennt eine Vorschau am Namen, damit kein Lauf sie als neues
// Video aufnimmt.
func istVorschau(pfad string) bool {
	name := strings.ToLower(filepath.Base(pfad))
	return strings.Contains(name, vorschauKennung+".")
}

// vorschauFrist: so lange darf das Ablegen der Vorschau dauern. Es läuft
// absichtlich nicht mit dem abgebrochenen Kontext, sonst käme nie etwas an.
var vorschauFrist = 10 * time.Minute

// vorschauAblegen legt die Vorschau eines abgebrochenen Umwandelns ab, wenn
// der Kern eine hinterlassen hat. Klappt das nicht, ist nichts verloren.
func vorschauAblegen(anz *Anzeige, arbeitsplatz, quellPfad string, e kern.Einstellungen) {
	lokal := kern.VorschauDatei(arbeitsplatz)
	if lokal == "" {
		return
	}
	ziel := vorschauPfadFuer(quellPfad, filepath.Ext(lokal), e)
	if err := os.MkdirAll(filepath.Dir(ziel), 0o755); err != nil {
		anz.Zeile("Vorschau nicht abgelegt: %v", err)
		return
	}
	ctx, fertig := context.WithTimeout(context.Background(), vorschauFrist)
	defer fertig()
	if err := Kopieren(ctx, lokal, ziel, nil); err != nil {
		anz.Zeile("Vorschau nicht abgelegt: %v", err)
		return
	}
	anz.Zeile("Vorschau behalten: %s (bis zum Abbruch umgewandelt, das Original ist unangetastet)", filepath.Base(ziel))
}

// vorschauWegraeumen löscht die Vorschau einer Quelle, sobald sie fertig ist.
func vorschauWegraeumen(anz *Anzeige, quellPfad string, e kern.Einstellungen) {
	for _, endung := range kern.ErgebnisEndungen {
		pfad := vorschauPfadFuer(quellPfad, endung, e)
		if err := os.Remove(pfad); err == nil {
			anz.Zeile("Vorschau eines frueheren Abbruchs entfernt: %s", filepath.Base(pfad))
		}
	}
}

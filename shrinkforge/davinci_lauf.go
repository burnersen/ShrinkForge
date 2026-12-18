// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// DaVinci Resolve (seit 1.2.0, Paket davinci): "shrinkforge -davinci
// zerlegen DATEIEN" nimmt Videos auseinander, "-davinci zusammen DATEIEN
// ODER ORDNER" fügt die Teile je Film wieder zusammen. Die Oberfläche gibt
// mit -wahl eine JSON-Datei mit, welche Spuren je Video herauskommen; ohne
// sie kommen alle Ton- und Untertitelspuren heraus. Läuft wie ein
// Umwandeln-Lauf mit -json, nur eben ohne Sperre: es kopiert, die Platte
// ist die Grenze, nicht der Prozessor.
//
// "-davinci split" und "-davinci join" sind dasselbe verlustfrei (wie
// NVENCForge -split/-join): alles 1:1 in seinem eigenen Format, nichts
// gereinigt, nichts neu gemacht, das Ergebnis heisst NAME.joined.mkv.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/burnersen/ShrinkForge/shrinkforge/davinci"
	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// reinigerPfad: die Phrasen des Untertitel-Reinigers, neben der INI.
func reinigerPfad(iniPfad string) string {
	return filepath.Join(filepath.Dir(iniPfad), "untertitel-reiniger.txt")
}

// reinigerKopf steht über der Liste, wenn sie angelegt wird.
const reinigerKopf = `# Untertitel-Reiniger von ShrinkForge (DaVinci: Zerlegen und Zusammenfuegen)
# Eine Phrase je Zeile, Gross/klein egal.
# Ohne Vorsilbe: jeder Untertitel-Block, der sie irgendwo enthaelt, faellt weg.
#   "2017" loescht also auch "Im Jahr 2017".
# Mit "=": nur ein Block, der GENAU so lautet. Beispiel: =2017
`

// reinigerText ist die Liste, wie sie in der Datei steht (ab Werk die
// Standardphrasen).
func reinigerText(iniPfad string) string {
	if inhalt, err := os.ReadFile(reinigerPfad(iniPfad)); err == nil {
		return string(inhalt)
	}
	return reinigerKopf + strings.Join(davinci.StandardPhrasen, "\n") + "\n"
}

func reinigerPhrasen(iniPfad string) []string {
	return davinci.PhrasenLesen(reinigerText(iniPfad))
}

func davinciWerkzeuge(e kern.Einstellungen) davinci.Werkzeuge {
	return davinci.Werkzeuge{FFmpeg: e.FFmpegPfad, FFprobe: e.FFprobePfad, Anpassen: func(b *exec.Cmd) { ohneFenster(b) }}
}

// davinciStarten führt "-davinci zerlegen|zusammen" aus.
func davinciStarten(ctx context.Context, art string, pfade []string, wahlPfad, iniPfad string, e kern.Einstellungen) error {
	if len(pfade) == 0 {
		return Hinweis("-davinci braucht Dateien (zerlegen, split) oder Dateien und Ordner (zusammen, join)")
	}
	w := davinciWerkzeuge(e)
	phrasen := reinigerPhrasen(iniPfad)
	anz := NeueAnzeige()
	verlustfrei := art == "split" || art == "join"
	if verlustfrei {
		phrasen = nil // 1:1 heisst: auch kein Reiniger
	}
	switch art {
	case "zerlegen", "split":
		wahl := map[string]davinci.Wahl{}
		if wahlPfad != "" {
			inhalt, err := os.ReadFile(wahlPfad)
			_ = os.Remove(wahlPfad) // eine Nachricht der Oberfläche, nur einmal gebraucht
			if err != nil {
				return fmt.Errorf("Spurwahl nicht lesbar: %w", err)
			}
			if err := json.Unmarshal(inhalt, &wahl); err != nil {
				return fmt.Errorf("Spurwahl kaputt: %w", err)
			}
		}
		return davinciZerlegen(ctx, anz, w, pfade, wahl, phrasen, verlustfrei)
	case "zusammen", "join":
		return davinciZusammen(ctx, anz, w, pfade, e.TonSprache, phrasen, verlustfrei)
	}
	return Hinweis(fmt.Sprintf("-davinci kennt nur zerlegen, zusammen, split oder join, nicht %q", art))
}

// davinciMelder leitet den Fortschritt in die Anzeige.
func davinciMelder(anz *Anzeige) davinci.Melder {
	return davinci.Melder{
		Zeile:  func(text string) { anz.Zeile("  %s", text) },
		Anteil: func(a float64) { anz.Stand(kern.Stand{Anteil: a}) },
	}
}

func davinciZerlegen(ctx context.Context, anz *Anzeige, w davinci.Werkzeuge, pfade []string, wahl map[string]davinci.Wahl, phrasen []string, verlustfrei bool) error {
	schritt := "Zerlegen"
	if verlustfrei {
		schritt = "Split (1:1)"
	}
	anz.Liste(pfade, groessenVon(pfade))
	fehlerZahl := 0
	for i, pfad := range pfade {
		if ctx.Err() != nil {
			anz.Zeile("\nABGEBROCHEN. Das Original ist unberuehrt.")
			return nil
		}
		anz.Datei(i+1, len(pfade), pfad)
		anz.Schritt(1, 1, schritt)
		d, err := davinci.Lesen(ctx, w, pfad)
		var dateien []string
		var fehler []error
		if err == nil {
			// Ohne Wahl für diese Datei: alle Ton- und Untertitelspuren (nil).
			dieWahl := wahl[pfad]
			dieWahl.Verlustfrei = verlustfrei
			dateien, fehler = davinci.Zerlegen(ctx, w, d, dieWahl, phrasen, davinciMelder(anz))
		} else {
			fehler = []error{err}
		}
		if errors.Is(errors.Join(fehler...), davinci.ErrAbgebrochen) {
			anz.Zeile("\nABGEBROCHEN. Das Original ist unberuehrt, Halbfertiges entfernt.")
			return nil
		}
		status, kurz := StatusErledigt, fmt.Sprintf("%d Datei(en) daneben", len(dateien))
		werte := map[string]any{"dateien": len(dateien)}
		if len(fehler) > 0 {
			fehlerZahl++
			if len(dateien) == 0 {
				status = StatusFehler
			}
			kurz = errors.Join(fehler...).Error()
			werte["grund"] = kurz
			anz.Zeile("  FEHLER: %s", strings.ReplaceAll(kurz, "\n", "; "))
		}
		anz.DateiAbgeschlossen(status, kurz, werte)
	}
	if fehlerZahl > 0 {
		return fmt.Errorf("%d von %d Datei(en) nicht ganz zerlegt", fehlerZahl, len(pfade))
	}
	anz.Zeile("\nFertig: alles liegt neben den Originalen.")
	return nil
}

func davinciZusammen(ctx context.Context, anz *Anzeige, w davinci.Werkzeuge, pfade []string, hauptsprache string, phrasen []string, verlustfrei bool) error {
	schritt := "Zusammenfuegen"
	if verlustfrei {
		schritt = "Join (1:1)"
	}
	gruppen, uebrig := davinci.Gruppieren(pfade)
	var bereit []davinci.Gruppe
	for _, g := range gruppen {
		if g.Bereit {
			bereit = append(bereit, g)
		} else {
			anz.Zeile("Bleibt liegen: %s (%s)", filepath.Base(g.Bild), g.Hinweis)
		}
	}
	for _, u := range uebrig {
		anz.Zeile("Passt zu keinem Bild: %s", filepath.Base(u))
	}
	if len(bereit) == 0 {
		return Hinweis("nichts zusammenzufuegen: zu keinem Bild gibt es Ton oder Untertitel")
	}
	bilder := make([]string, len(bereit))
	for i, g := range bereit {
		bilder[i] = g.Bild
	}
	anz.Liste(bilder, groessenVon(bilder))
	fehlerZahl := 0
	for i, g := range bereit {
		if ctx.Err() != nil {
			break
		}
		anz.Datei(i+1, len(bereit), g.Bild)
		anz.Schritt(1, 1, schritt)
		ziel, err := davinci.Zusammenfuegen(ctx, w, g.Bild, g.Ton, g.Untertitel, hauptsprache, phrasen, verlustfrei, davinciMelder(anz))
		if errors.Is(err, davinci.ErrAbgebrochen) {
			anz.Zeile("\nABGEBROCHEN. Halbfertiges entfernt.")
			return nil
		}
		if err != nil {
			fehlerZahl++
			anz.Zeile("  FEHLER: %v", err)
			anz.DateiAbgeschlossen(StatusFehler, err.Error(), map[string]any{"grund": err.Error()})
			continue
		}
		anz.Zeile("  Fertig: %s", ziel)
		anz.DateiAbgeschlossen(StatusErledigt, filepath.Base(ziel), map[string]any{"nachher": kern.DateiGroesse(ziel), "ergebnis": ziel})
	}
	if fehlerZahl > 0 {
		return fmt.Errorf("%d von %d Film(en) nicht zusammengefuegt", fehlerZahl, len(bereit))
	}
	return nil
}

func groessenVon(pfade []string) []int64 {
	g := make([]int64, len(pfade))
	for i, p := range pfade {
		g[i] = kern.DateiGroesse(p)
	}
	return g
}

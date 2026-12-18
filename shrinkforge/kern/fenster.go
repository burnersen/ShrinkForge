// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Gezielte Messfenster (seit 0.30.0, wie NVENCForges autoCQGuidedWindows,
// Nutzerwunsch 18.12.2026: "das bewährte System mit den schwersten Stellen").
//
// Gleichmässig verteilte Fenster (FensterWaehlen) treffen die schwerste Szene
// eines Films nur zufällig. Wo die Quelle aber viele Bits brauchte, ist das
// Bild schwer zu kodieren — genau dort zeigt ein zu hoher CRF zuerst Fehler.
// Darum liest ffprobe einmal die Paketgrössen der Filmspur (nur Entpacken der
// Datei-Struktur, kein Dekodieren, Sekunden auch bei grossen Dateien) und
// legt die Fenster auf dieses Bitraten-Profil:
//   - die schwerste Stelle ist immer dabei,
//   - die übrigen verteilen sich in der nach Bitrate sortierten Liste bis
//     80 % hinunter — das ganz leichte Ende (Schwarzbilder, Standbilder,
//     Abspann) bleibt aussen vor, es misst sich schmeichelhaft nahe 100,
//   - die ersten und letzten 5 % der Spieldauer (Vorspann, Abspann) zählen nie.
//
// Ist das Profil flach (die schwerste Stelle kaum schwerer als der Median)
// oder zu kurz, oder lässt es sich nicht lesen, bleibt es bei FensterWaehlen:
// das Profil ist eine Verbesserung, nie ein Grund zu scheitern.

import (
	"context"
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// profilRand: so viel der Spieldauer bleibt vorn und hinten aussen vor
	// (NVENCForge autoCQEdgeMarginPct).
	profilRand = 0.05
	// profilFlach: unter diesem Verhältnis von schwerster Stelle zum Median
	// ist das Profil flach, die Fenster bleiben gleichmässig verteilt
	// (NVENCForge autoCQFlatProfileRatio).
	profilFlach = 1.25
	// profilTiefe: bis zu diesem Anteil der nach Bitrate sortierten Liste
	// reichen die Fenster hinunter.
	profilTiefe = 0.80
	// profilZeit: länger darf das Lesen der Paketgrössen nicht dauern
	// (NVENCForge autoCQProfileTimeout).
	profilZeit = 2 * time.Minute
)

// Abschnitt ist ein fenstergrosses Stück der Quelle mit seiner mittleren
// Bitrate (kbit/s) — das Mass dafür, wie schwer das Bild dort ist.
type Abschnitt struct {
	StartSek float64
	Kbps     float64
}

// BitratenProfil liest die Paketgrössen der ersten Filmspur und fasst sie zu
// Abschnitten von laengeSek zusammen. Die Zeiten zählen ab dem Beginn der
// Datei, wie "-ss" in ffmpeg (siehe leseBereiche).
func BitratenProfil(ctx context.Context, ffprobePfad, pfad string, dauerSek, laengeSek float64) ([]Abschnitt, error) {
	lauf, abbrechen := context.WithTimeout(ctx, profilZeit)
	defer abbrechen()
	befehl := kindBefehl(lauf, ffprobePfad,
		"-v", "error",
		"-select_streams", ersteFilmspurAuswahl,
		"-show_entries", "format=start_time:packet=pts_time,dts_time,size",
		"-of", "csv=p=1",
		pfad)
	ausgabe, err := befehl.Output()
	if ctx.Err() != nil {
		return nil, ErrAbgebrochen
	}
	if err != nil {
		return nil, fehlerText(err)
	}
	return abschnitteAusPaketen(string(ausgabe), dauerSek, laengeSek), nil
}

// abschnitteAusPaketen macht aus der Ausgabe von ffprobe (Zeilen wie in
// fensterBytesAusPaketen) volle Abschnitte. Der angebrochene letzte Abschnitt
// fällt weg, sein kleiner Mittelwert würde die Auswahl verzerren.
func abschnitteAusPaketen(ausgabe string, dauerSek, laengeSek float64) []Abschnitt {
	if laengeSek <= 0 || dauerSek < laengeSek {
		return nil
	}
	type paket struct {
		zeit  float64
		bytes int64
	}
	var pakete []paket
	beginn := 0.0
	for _, zeile := range strings.Split(ausgabe, "\n") {
		felder := strings.Split(strings.TrimSpace(zeile), ",")
		switch {
		case len(felder) == 2 && felder[0] == "format":
			if wert, err := strconv.ParseFloat(felder[1], 64); err == nil {
				beginn = wert
			}
		case len(felder) == 4 && felder[0] == "packet":
			zeit, err := strconv.ParseFloat(felder[1], 64)
			if err != nil {
				if zeit, err = strconv.ParseFloat(felder[2], 64); err != nil {
					continue
				}
			}
			bytes, err := strconv.ParseInt(felder[3], 10, 64)
			if err != nil || bytes <= 0 {
				continue
			}
			pakete = append(pakete, paket{zeit, bytes})
		}
	}

	anzahl := int(dauerSek / laengeSek)
	summen := make([]int64, anzahl)
	for _, p := range pakete {
		zeit := p.zeit - beginn
		if zeit < 0 {
			continue
		}
		if i := int(zeit / laengeSek); i < anzahl {
			summen[i] += p.bytes
		}
	}
	if len(pakete) == 0 {
		return nil
	}
	abschnitte := make([]Abschnitt, anzahl)
	for i, summe := range summen {
		abschnitte[i] = Abschnitt{StartSek: float64(i) * laengeSek, Kbps: float64(summe) * 8 / 1000 / laengeSek}
	}
	return abschnitte
}

// FensterGezielt wählt anzahl Fenster aus dem Profil — nil, wenn es flach
// ist oder zu wenige volle Abschnitte zwischen die Ränder passen. Dann gilt
// FensterWaehlen.
func FensterGezielt(profil []Abschnitt, dauerSek float64, anzahl int, laengeSek float64) []Fenster {
	if anzahl < 1 || laengeSek <= 0 {
		return nil
	}
	von, bis := dauerSek*profilRand, dauerSek*(1-profilRand)
	var nutzbar []Abschnitt
	for _, a := range profil {
		if a.Kbps > 0 && a.StartSek >= von && a.StartSek+laengeSek <= bis {
			nutzbar = append(nutzbar, a)
		}
	}
	if len(nutzbar) < anzahl*2 {
		return nil
	}
	sortiert := append([]Abschnitt(nil), nutzbar...)
	sort.SliceStable(sortiert, func(i, j int) bool { return sortiert[i].Kbps > sortiert[j].Kbps })
	median := sortiert[len(sortiert)/2].Kbps
	if median <= 0 || sortiert[0].Kbps/median < profilFlach {
		return nil
	}

	belegt := make(map[int]bool, anzahl)
	frei := func(rang int) int {
		for i := rang; i < len(sortiert); i++ {
			if !belegt[i] {
				return i
			}
		}
		for i := rang - 1; i >= 0; i-- {
			if !belegt[i] {
				return i
			}
		}
		return -1
	}
	gewaehlt := make([]Abschnitt, 0, anzahl)
	for i := 0; i < anzahl; i++ {
		anteil := 0.0
		if anzahl > 1 {
			anteil = profilTiefe * float64(i) / float64(anzahl-1)
		}
		rang := frei(int(math.Round(anteil * float64(len(sortiert)-1))))
		if rang < 0 {
			return nil
		}
		belegt[rang] = true
		gewaehlt = append(gewaehlt, sortiert[rang])
	}
	sort.Slice(gewaehlt, func(i, j int) bool { return gewaehlt[i].StartSek < gewaehlt[j].StartSek })
	fenster := make([]Fenster, len(gewaehlt))
	for i, a := range gewaehlt {
		fenster[i] = Fenster{StartSek: a.StartSek, LaengeSek: laengeSek}
	}
	return fenster
}

// messfensterFuer wählt die Fenster einer Datei: gezielt, wenn eingeschaltet
// und das Profil es hergibt, sonst gleichmässig verteilt. gezielt sagt, was
// gilt; ErrAbgebrochen kommt durch, jeder andere Fehler nicht.
func messfensterFuer(ctx context.Context, quelle string, info VideoInfo, e Einstellungen) (fenster []Fenster, gezielt bool, err error) {
	gleich := FensterWaehlen(info.DauerSek, e.MessfensterAnzahl, e.MessfensterSek)
	if !e.MessfensterGezielt || len(gleich) == 0 {
		return gleich, false, nil
	}
	laenge := gleich[0].LaengeSek
	profil, err := BitratenProfil(ctx, e.FFprobePfad, quelle, info.DauerSek, laenge)
	if errors.Is(err, ErrAbgebrochen) {
		return nil, false, err
	}
	if err != nil {
		return gleich, false, nil
	}
	if f := FensterGezielt(profil, info.DauerSek, len(gleich), laenge); f != nil {
		return f, true, nil
	}
	return gleich, false, nil
}

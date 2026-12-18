// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

// Zusammenfügen als Warteschlange (wie NVENCForgeGUI, joinfiles.go): Aus
// einem Stapel Teile entsteht je Film ein Auftrag, nach dem Namen, den
// Zerlegen vergab. Teile aus verschiedenen Ordnern mischen sich nie.

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	bildEndungen       = map[string]bool{".mkv": true, ".mp4": true, ".m4v": true, ".mov": true}
	tonEndungen        = map[string]bool{".m4a": true, ".aac": true, ".mp3": true, ".wav": true, ".ac3": true, ".eac3": true, ".ec3": true, ".dts": true, ".flac": true, ".opus": true, ".ogg": true, ".mka": true, ".thd": true}
	untertitelEndungen = map[string]bool{".srt": true, ".sup": true, ".idx": true, ".ass": true, ".ssa": true, ".vtt": true}
)

// Gruppe ist ein Auftrag zum Zusammenfügen.
type Gruppe struct {
	Ordner     string   `json:"ordner"`
	Stamm      string   `json:"stamm"`
	Bild       string   `json:"bild"`
	Ton        []string `json:"ton"`
	Untertitel []string `json:"untertitel"`
	Bereit     bool     `json:"bereit"`
	Hinweis    string   `json:"hinweis,omitempty"`
}

// Gruppieren ordnet Dateien (und den Inhalt übergebener Ordner, eine Ebene)
// zu Aufträgen. uebrig sind Dateien, die zu keinem Bild passen.
//
// Zu einem einzeln gewählten Bild kommen die passenden Teile aus seinem
// Ordner von selbst dazu (die Seite zeigt nur Videos, und "-davinci join
// film.NoSound.mkv" soll genügen); was dort nicht passt, ist nicht übrig.
func Gruppieren(pfade []string) (gruppen []Gruppe, uebrig []string) {
	var dateien, nachbarn []string
	nachbarOrdner := map[string]bool{}
	for _, p := range pfade {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			dateien = append(dateien, p)
			if bildEndungen[strings.ToLower(filepath.Ext(p))] && !nachbarOrdner[filepath.Dir(p)] {
				nachbarOrdner[filepath.Dir(p)] = true
				eintraege, _ := os.ReadDir(filepath.Dir(p))
				for _, e := range eintraege {
					endung := strings.ToLower(filepath.Ext(e.Name()))
					if !e.IsDir() && (tonEndungen[endung] || untertitelEndungen[endung]) {
						nachbarn = append(nachbarn, filepath.Join(filepath.Dir(p), e.Name()))
					}
				}
			}
			continue
		}
		eintraege, _ := os.ReadDir(p)
		for _, e := range eintraege {
			if !e.IsDir() {
				dateien = append(dateien, filepath.Join(p, e.Name()))
			}
		}
	}
	sort.Strings(dateien)
	dateien = ohneDoppelte(dateien)
	gewaehlt := map[string]bool{}
	for _, d := range dateien {
		gewaehlt[d] = true
	}
	var teile []string
	for _, n := range nachbarn {
		if !gewaehlt[n] {
			teile = append(teile, n)
		}
	}
	sort.Strings(teile)
	teile = ohneDoppelte(teile)

	// Erst die Bilder: je Ordner und Stamm eins. Das stumme Bild aus dem
	// Zerlegen geht vor (wie in NVENCForgeGUI): genau darauf soll der Ton
	// zurück, und das Original desselben Namens liegt oft daneben.
	index := map[string]int{}
	for _, d := range dateien {
		if !bildEndungen[strings.ToLower(filepath.Ext(d))] || istErgebnis(d) {
			continue
		}
		ordner, s := filepath.Dir(d), stamm(filepath.Base(d))
		schluessel := ordner + "\x00" + strings.ToLower(s)
		if i, ok := index[schluessel]; ok {
			if istStumm(d) && !istStumm(gruppen[i].Bild) {
				gruppen[i].Bild = d
			}
			continue
		}
		index[schluessel] = len(gruppen)
		gruppen = append(gruppen, Gruppe{Ordner: ordner, Stamm: s, Bild: d})
	}
	for _, d := range append(dateien, teile...) {
		endung := strings.ToLower(filepath.Ext(d))
		ton, unter := tonEndungen[endung], untertitelEndungen[endung]
		if !ton && !unter {
			if !bildEndungen[endung] && endung != ".sub" {
				uebrig = append(uebrig, d)
			}
			continue
		}
		i := passendeGruppe(gruppen, d)
		if i < 0 {
			if gewaehlt[d] {
				uebrig = append(uebrig, d)
			}
			continue
		}
		if ton {
			gruppen[i].Ton = append(gruppen[i].Ton, d)
		} else {
			gruppen[i].Untertitel = append(gruppen[i].Untertitel, d)
		}
	}
	for i := range gruppen {
		g := &gruppen[i]
		g.Bereit = len(g.Ton)+len(g.Untertitel) > 0
		if !g.Bereit {
			g.Hinweis = "kein Ton und kein Untertitel dazu"
		}
	}
	return gruppen, uebrig
}

// istErgebnis: schon Zusammengefügtes (.sub.mkv, .joined.mkv) ist nie wieder Bild.
func istErgebnis(pfad string) bool {
	n := strings.ToLower(pfad)
	return strings.HasSuffix(n, ".sub.mkv") || strings.HasSuffix(n, ".joined.mkv")
}

func istStumm(pfad string) bool {
	return strings.Contains(strings.ToLower(filepath.Base(pfad)), ".nosound.")
}

// passendeGruppe: im selben Ordner, Name beginnt mit "STAMM."; der längste Stamm gewinnt.
func passendeGruppe(gruppen []Gruppe, datei string) int {
	ordner, name := filepath.Dir(datei), strings.ToLower(filepath.Base(datei))
	beste, laenge := -1, -1
	for i, g := range gruppen {
		if g.Ordner == ordner && strings.HasPrefix(name, strings.ToLower(g.Stamm)+".") && len(g.Stamm) > laenge {
			beste, laenge = i, len(g.Stamm)
		}
	}
	return beste
}

func ohneDoppelte(sortiert []string) []string {
	var aus []string
	for i, d := range sortiert {
		if i == 0 || d != sortiert[i-1] {
			aus = append(aus, d)
		}
	}
	return aus
}

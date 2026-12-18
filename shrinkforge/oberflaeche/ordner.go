// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Der Ordnerbrowser: Die Seite kann im Browser keine Pfade des Rechners
// sehen (das darf ein Browser nicht), also liest das Programm die Ordner und
// zeigt Unterordner und Videos. Nur lesen, nie etwas ändern.

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Eintrag ist ein Ordner oder ein Video in der Liste.
type Eintrag struct {
	Name   string `json:"name"`
	Pfad   string `json:"pfad"`
	Ordner bool   `json:"ordner"`
	Bytes  int64  `json:"bytes,omitempty"`
	Zeit   int64  `json:"zeit,omitempty"` // letzte Änderung, Unix-Sekunden (seit 1.1.0, zum Sortieren)
}

// Liste ist der Inhalt eines Ordners.
type Liste struct {
	Pfad      string    `json:"pfad"` // "" = die Startpunkte
	Oben      string    `json:"oben"` // der Ordner darüber, "" = Startpunkte
	Eintraege []Eintrag `json:"eintraege"`
}

// startpunkte sind die Orte, an denen der Browser beginnt.
func startpunkte() []Eintrag {
	var liste []Eintrag
	if runtime.GOOS == "windows" {
		for buchstabe := 'C'; buchstabe <= 'Z'; buchstabe++ {
			pfad := string(buchstabe) + `:\`
			if _, err := os.Stat(pfad); err == nil {
				liste = append(liste, Eintrag{Name: pfad, Pfad: pfad, Ordner: true})
			}
		}
	}
	if heim, err := os.UserHomeDir(); err == nil {
		liste = append(liste, Eintrag{Name: heim, Pfad: heim, Ordner: true})
		for _, name := range []string{"pCloudDrive", "Videos", "Filme"} {
			pfad := filepath.Join(heim, name)
			if st, err := os.Stat(pfad); err == nil && st.IsDir() {
				liste = append(liste, Eintrag{Name: pfad, Pfad: pfad, Ordner: true})
			}
		}
	}
	if runtime.GOOS != "windows" {
		for _, pfad := range []string{"/media", "/mnt", "/"} {
			if st, err := os.Stat(pfad); err == nil && st.IsDir() {
				liste = append(liste, Eintrag{Name: pfad, Pfad: pfad, Ordner: true})
			}
		}
	}
	return liste
}

// ordnerLesen listet Unterordner und Videos von pfad, Ordner zuerst, beides
// nach Namen. Versteckte Einträge bleiben weg.
func ordnerLesen(pfad string, istVideo func(string) bool) (Liste, error) {
	if pfad == "" {
		return Liste{Eintraege: startpunkte()}, nil
	}
	pfad = filepath.Clean(pfad)
	inhalt, err := os.ReadDir(pfad)
	if err != nil {
		return Liste{}, err
	}
	liste := Liste{Pfad: pfad, Eintraege: []Eintrag{}}
	if oben := filepath.Dir(pfad); oben != pfad {
		liste.Oben = oben
	}
	for _, e := range inhalt {
		name := e.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "$") {
			continue
		}
		voll := filepath.Join(pfad, name)
		ordner := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 {
			if st, err := os.Stat(voll); err == nil {
				ordner = st.IsDir()
			}
		}
		if !ordner && !istVideo(name) {
			continue
		}
		eintrag := Eintrag{Name: name, Pfad: voll, Ordner: ordner}
		if info, err := e.Info(); err == nil {
			eintrag.Zeit = info.ModTime().Unix()
			if !ordner {
				eintrag.Bytes = info.Size()
			}
		}
		liste.Eintraege = append(liste.Eintraege, eintrag)
	}
	sort.SliceStable(liste.Eintraege, func(a, b int) bool {
		ea, eb := liste.Eintraege[a], liste.Eintraege[b]
		if ea.Ordner != eb.Ordner {
			return ea.Ordner
		}
		return strings.ToLower(ea.Name) < strings.ToLower(eb.Name)
	})
	return liste, nil
}

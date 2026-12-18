// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Die Reiter DaVinci und Split/Join (seit 1.2.0): Spuren ansehen und wählen,
// Teile zu Aufträgen ordnen, Zerlegen und Zusammenfügen (für Resolve) oder
// Split und Join (verlustfrei 1:1) als Lauf starten. Die Arbeit
// selbst macht das Paket davinci in einem eigenen Lauf, wie beim Umwandeln.

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"

	"github.com/burnersen/ShrinkForge/shrinkforge/davinci"
)

// davinciArten: zerlegen/zusammen für Resolve, split/join verlustfrei 1:1.
var davinciArten = map[string]bool{"zerlegen": true, "zusammen": true, "split": true, "join": true}

// hoechstensSpuren: so viele Videos liest die Seite auf einmal.
const hoechstensSpuren = 50

func (s *Server) davinciRouten(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/davinci/spuren", func(w http.ResponseWriter, r *http.Request) {
		var wunsch struct{ Pfade []string }
		if !anfrageLesen(w, r, &wunsch) {
			return
		}
		videos := s.videosIn(wunsch.Pfade)
		if len(videos) > hoechstensSpuren {
			videos = videos[:hoechstensSpuren]
		}
		antwort := struct {
			Dateien []davinci.Datei `json:"dateien"`
			Fehler  []string        `json:"fehler"`
		}{Dateien: []davinci.Datei{}, Fehler: []string{}}
		for _, v := range videos {
			d, err := s.Anbindung.Spuren(r.Context(), v)
			if err != nil {
				antwort.Fehler = append(antwort.Fehler, filepath.Base(v)+": "+err.Error())
				continue
			}
			if d.Spuren == nil {
				d.Spuren = []davinci.Spur{}
			}
			antwort.Dateien = append(antwort.Dateien, d)
		}
		jsonAntwort(w, antwort)
	})
	mux.HandleFunc("POST /api/davinci/gruppen", func(w http.ResponseWriter, r *http.Request) {
		var wunsch struct{ Pfade []string }
		if !anfrageLesen(w, r, &wunsch) {
			return
		}
		gruppen, uebrig := davinci.Gruppieren(wunsch.Pfade)
		if gruppen == nil {
			gruppen = []davinci.Gruppe{}
		}
		if uebrig == nil {
			uebrig = []string{}
		}
		jsonAntwort(w, map[string]any{"gruppen": gruppen, "uebrig": uebrig})
	})
	mux.HandleFunc("POST /api/davinci/start", func(w http.ResponseWriter, r *http.Request) {
		var wunsch struct {
			Art   string
			Pfade []string
			Wahl  map[string]davinci.Wahl
		}
		if !anfrageLesen(w, r, &wunsch) {
			return
		}
		if !davinciArten[wunsch.Art] || len(wunsch.Pfade) == 0 {
			fehlerAntwort(w, http.StatusBadRequest, errors.New("nichts ausgewählt"))
			return
		}
		pfade := wunsch.Pfade
		if wunsch.Art == "zerlegen" || wunsch.Art == "split" {
			pfade = s.videosIn(pfade)
		}
		befehl, err := s.Anbindung.DavinciBefehl(wunsch.Art, pfade, wunsch.Wahl)
		if err != nil {
			fehlerAntwort(w, http.StatusBadRequest, err)
			return
		}
		if err := s.laeufe.Starten(befehl, "davinci-"+wunsch.Art); err != nil {
			code := http.StatusInternalServerError
			if errors.Is(err, ErrLaeuftSchon) {
				code = http.StatusConflict
			}
			fehlerAntwort(w, code, err)
			return
		}
		jsonAntwort(w, map[string]bool{"ok": true})
	})
}

// videosIn: die Videos unter pfade; ein Ordner zählt mit seinem Inhalt
// (eine Ebene, keine Unterordner), sortiert, ohne Doppelte.
func (s *Server) videosIn(pfade []string) []string {
	gesehen := map[string]bool{}
	var videos []string
	dazu := func(p string) {
		if !gesehen[p] && s.Anbindung.IstVideo(filepath.Base(p)) {
			gesehen[p] = true
			videos = append(videos, p)
		}
	}
	for _, p := range pfade {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			dazu(p)
			continue
		}
		eintraege, _ := os.ReadDir(p)
		for _, e := range eintraege {
			if !e.IsDir() {
				dazu(filepath.Join(p, e.Name()))
			}
		}
	}
	sort.Strings(videos)
	return videos
}

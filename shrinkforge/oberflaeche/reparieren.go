// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Der Reiter Reparieren (seit 1.6.0): Videos auf Fehler prüfen und verlustfrei
// reparieren, ohne sie umzuwandeln. Geprüft wird hier, eine Datei je Anfrage
// (bricht die Seite ab, hört auch ffmpeg auf); repariert wird in einem Lauf
// wie beim Umwandeln. Was ein Fehler ist, weiss das Paket repair.

import (
	"errors"
	"net/http"
	"path/filepath"
	"slices"

	"github.com/burnersen/ShrinkForge/shrinkforge/repair"
)

// Befund ist, was die Prüfung einer Datei ergab.
type Befund struct {
	Funde []repair.Finding `json:"funde"`
	// Unlesbar: ffmpeg kommt mit der Datei nicht zurecht.
	Unlesbar bool `json:"unlesbar,omitempty"`
	// Unbekannt: diese Art Datei kann die Prüfung nicht.
	Unbekannt bool `json:"unbekannt,omitempty"`
	// Schon: eine reparierte Fassung liegt daneben.
	Schon bool `json:"schon,omitempty"`
}

// ReparaturWahl ist, was die Seite reparieren lässt.
type ReparaturWahl struct {
	Dateien []ReparaturDatei `json:"dateien"`
	// Ersetzen: das Original in den originals-Ordner, die reparierte Datei
	// an seinen Platz.
	Ersetzen bool `json:"ersetzen"`
	// Wort steht im Namen der reparierten Datei, in der Sprache der Seite.
	Wort string `json:"wort"`
}

// ReparaturDatei: eine Datei und die Fehler, die weg sollen.
type ReparaturDatei struct {
	Pfad   string         `json:"pfad"`
	Fehler []repair.Fault `json:"fehler"`
}

// reparaturWorte: nur diese kommen in einen Dateinamen.
var reparaturWorte = []string{"repariert", "repaired"}

func (s *Server) reparierenRouten(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/reparieren/pruefen", func(w http.ResponseWriter, r *http.Request) {
		var wunsch struct{ Pfad string }
		if !anfrageLesen(w, r, &wunsch) {
			return
		}
		if !filepath.IsAbs(wunsch.Pfad) || !s.Anbindung.IstVideo(filepath.Base(wunsch.Pfad)) {
			fehlerAntwort(w, http.StatusBadRequest, errors.New("kein Video"))
			return
		}
		befund, err := s.Anbindung.FehlerSuchen(r.Context(), wunsch.Pfad)
		if err != nil {
			fehlerAntwort(w, http.StatusInternalServerError, err)
			return
		}
		if befund.Funde == nil {
			befund.Funde = []repair.Finding{}
		}
		jsonAntwort(w, befund)
	})
	mux.HandleFunc("POST /api/reparieren/start", func(w http.ResponseWriter, r *http.Request) {
		var wahl ReparaturWahl
		if !anfrageLesen(w, r, &wahl) {
			return
		}
		wahl.Dateien = slices.DeleteFunc(wahl.Dateien, func(d ReparaturDatei) bool {
			return len(d.Fehler) == 0 || !filepath.IsAbs(d.Pfad) || !s.Anbindung.IstVideo(filepath.Base(d.Pfad))
		})
		if len(wahl.Dateien) == 0 {
			fehlerAntwort(w, http.StatusBadRequest, errors.New("nichts ausgewählt"))
			return
		}
		if !slices.Contains(reparaturWorte, wahl.Wort) {
			wahl.Wort = reparaturWorte[0]
		}
		befehl, err := s.Anbindung.ReparierenBefehl(wahl)
		if err != nil {
			fehlerAntwort(w, http.StatusBadRequest, err)
			return
		}
		if err := s.laeufe.Starten(befehl, "reparieren"); err != nil {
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

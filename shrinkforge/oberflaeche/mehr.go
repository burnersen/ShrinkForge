// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Seit 1.2.0: Gerät, Gesamtbilanz, Profile, Untertitel-Reiniger und eine
// Datei aus der laufenden Warteschlange nehmen.

import (
	"errors"
	"net/http"
	"strings"
)

func (s *Server) mehrRouten(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/system", func(w http.ResponseWriter, r *http.Request) {
		jsonAntwort(w, s.Anbindung.System())
	})
	mux.HandleFunc("GET /api/bilanz", func(w http.ResponseWriter, r *http.Request) {
		b, err := s.Anbindung.Bilanz()
		if err != nil {
			fehlerAntwort(w, http.StatusInternalServerError, err)
			return
		}
		jsonAntwort(w, b)
	})
	mux.HandleFunc("POST /api/bilanz/zuruecksetzen", func(w http.ResponseWriter, r *http.Request) {
		// Ein Lauf schreibt seine Summen am Ende dazu; mittendrin zurückgesetzt
		// stünden sie gleich wieder da.
		if s.laeufe.Laeuft() {
			fehlerAntwort(w, http.StatusConflict, errLaeuft)
			return
		}
		if err := s.Anbindung.BilanzZuruecksetzen(); err != nil {
			fehlerAntwort(w, http.StatusInternalServerError, err)
			return
		}
		jsonAntwort(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/profile", s.apiProfile)
	mux.HandleFunc("POST /api/profile", func(w http.ResponseWriter, r *http.Request) {
		var wunsch struct{ Aktion, Name string }
		if !anfrageLesen(w, r, &wunsch) {
			return
		}
		if s.laeufe.Laeuft() && wunsch.Aktion == "anwenden" {
			fehlerAntwort(w, http.StatusConflict, errors.New("während eines Laufs bleiben die Einstellungen, wie sie sind"))
			return
		}
		if err := s.Anbindung.ProfilAendern(wunsch.Aktion, wunsch.Name); err != nil {
			fehlerAntwort(w, http.StatusBadRequest, err)
			return
		}
		s.apiProfile(w, r)
	})
	mux.HandleFunc("GET /api/reiniger", func(w http.ResponseWriter, r *http.Request) {
		jsonAntwort(w, map[string]string{"text": s.Anbindung.Reiniger()})
	})
	mux.HandleFunc("POST /api/reiniger", func(w http.ResponseWriter, r *http.Request) {
		var wunsch struct{ Text string }
		if !anfrageLesen(w, r, &wunsch) {
			return
		}
		if err := s.Anbindung.ReinigerSetzen(wunsch.Text); err != nil {
			fehlerAntwort(w, http.StatusBadRequest, err)
			return
		}
		jsonAntwort(w, map[string]string{"text": s.Anbindung.Reiniger()})
	})
	mux.HandleFunc("POST /api/lauf/dazu", s.apiDazu)
	mux.HandleFunc("POST /api/lauf/ohne", func(w http.ResponseWriter, r *http.Request) {
		var wunsch struct{ Pfad string }
		if !anfrageLesen(w, r, &wunsch) {
			return
		}
		if err := s.laeufe.Auslassen(wunsch.Pfad); err != nil {
			fehlerAntwort(w, http.StatusConflict, err)
			return
		}
		jsonAntwort(w, map[string]bool{"ok": true})
	})
}

// apiDazu hängt Videos oder Ordner an den laufenden Lauf (seit 1.2.0).
func (s *Server) apiDazu(w http.ResponseWriter, r *http.Request) {
	var wunsch struct{ Pfade []string }
	if !anfrageLesen(w, r, &wunsch) {
		return
	}
	if len(wunsch.Pfade) == 0 {
		fehlerAntwort(w, http.StatusBadRequest, errors.New("nichts ausgewählt"))
		return
	}
	for _, pfad := range wunsch.Pfade {
		if err := s.laeufe.Dazu(pfad); err != nil {
			fehlerAntwort(w, http.StatusConflict, err)
			return
		}
	}
	jsonAntwort(w, map[string]bool{"ok": true})
}

// anfrageLesen liest den JSON-Körper; geht das nicht, ist die Antwort schon 400.
func anfrageLesen(w http.ResponseWriter, r *http.Request, ziel any) bool {
	if err := jsonLesen(r, ziel); err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func (s *Server) apiProfile(w http.ResponseWriter, r *http.Request) {
	p, err := s.Anbindung.Profile()
	if err != nil {
		fehlerAntwort(w, http.StatusInternalServerError, err)
		return
	}
	if p.Namen == nil {
		p.Namen = []string{}
	}
	jsonAntwort(w, p)
}

// ErrKeinLauf: es läuft gerade nichts.
var ErrKeinLauf = errors.New("es läuft gerade nichts")

// Auslassen nimmt eine wartende Datei aus dem laufenden Lauf oder bricht
// eine laufende allein ab ("ohne PFAD" auf seiner Eingabe). Ob es klappte,
// meldet der Lauf mit "ausgelassen".
func (l *Laeufe) Auslassen(pfad string) error { return l.zeileSenden("ohne", pfad) }

// Dazu hängt eine Datei oder einen Ordner an den laufenden Lauf ("dazu
// PFAD"); die Antwort kommt als Ereignis "dazu".
func (l *Laeufe) Dazu(pfad string) error { return l.zeileSenden("dazu", pfad) }

func (l *Laeufe) zeileSenden(wort, pfad string) error {
	if pfad == "" || strings.ContainsAny(pfad, "\r\n") {
		return errors.New("kein gültiger Pfad")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.laeuft || l.eingabe == nil || l.angehalten {
		return ErrKeinLauf
	}
	_, err := l.eingabe.Write([]byte(wort + " " + pfad + "\n"))
	return err
}

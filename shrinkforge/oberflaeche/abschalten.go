// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Den Rechner herunterfahren, wenn der Lauf fertig ist (seit 1.2.0, wie
// NVENCForgeGUI). Das Häkchen geht vor dem Lauf oder mittendrin. Endet ein
// Lauf (nicht angehalten), zählt die Seite eine Minute herunter, mit
// Abbrechen-Knopf; läuft danach nichts Neues, fährt der Rechner herunter.

import (
	"net/http"
	"sync"
	"time"
)

// abschaltFrist: so lange bleibt Zeit zum Abbrechen.
var abschaltFrist = 60 * time.Second

type abschaltStand struct {
	mu         sync.Mutex
	gewuenscht bool
	frist      time.Time // Null: es zählt nichts herunter
	runde      int       // jede Änderung macht eine laufende Frist ungültig
	fehler     string
}

func (s *Server) abschaltenRouten(mux *http.ServeMux) {
	s.laeufe.mu.Lock() // Handler kann mehrmals gerufen werden, ein Lauf liest Ende
	s.laeufe.Ende = s.laufEnde
	s.laeufe.mu.Unlock()
	mux.HandleFunc("POST /api/herunterfahren", func(w http.ResponseWriter, r *http.Request) {
		var wunsch struct{ An bool }
		if !anfrageLesen(w, r, &wunsch) {
			return
		}
		a := &s.abschalten
		a.mu.Lock()
		a.gewuenscht, a.frist, a.fehler = wunsch.An, time.Time{}, ""
		a.runde++
		a.mu.Unlock()
		jsonAntwort(w, s.abschaltenZeigen())
	})
}

// abschaltenZeigen ist der Teil von /api/stand.
func (s *Server) abschaltenZeigen() map[string]any {
	a := &s.abschalten
	a.mu.Lock()
	defer a.mu.Unlock()
	rest := 0
	if !a.frist.IsZero() {
		rest = max(int(time.Until(a.frist).Round(time.Second).Seconds()), 0)
	}
	return map[string]any{"gewuenscht": a.gewuenscht, "rest": rest, "zaehlt": !a.frist.IsZero(), "fehler": a.fehler}
}

// laufEnde startet die Frist, wenn es gewünscht ist.
func (s *Server) laufEnde(_ int, angehalten bool) {
	a := &s.abschalten
	a.mu.Lock()
	if !a.gewuenscht || angehalten {
		a.mu.Unlock()
		return
	}
	a.runde++
	runde := a.runde
	frist := abschaltFrist
	a.frist = time.Now().Add(frist)
	a.mu.Unlock()

	go func() {
		time.Sleep(frist)
		a.mu.Lock()
		gilt := a.runde == runde && a.gewuenscht && !s.laeufe.Laeuft()
		if gilt {
			a.gewuenscht, a.frist = false, time.Time{}
		}
		a.mu.Unlock()
		if !gilt {
			return
		}
		if err := s.Anbindung.Herunterfahren(); err != nil {
			a.mu.Lock()
			a.fehler = err.Error()
			a.mu.Unlock()
		}
	}()
}

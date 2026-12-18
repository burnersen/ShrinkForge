// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Das Update auf Klick (seit 1.1.0): Die Seite fragt beim Öffnen, ob es eine
// neuere Fassung gibt (höchstens alle 30 Minuten wirklich bei GitHub). Ein
// Klick holt sie, prüft sie und tauscht die Datei; dann startet die neue
// Fassung als Oberfläche und diese beendet sich. Nie während eines Laufs.

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"
)

const updateMerken = 30 * time.Minute

type updateStand struct {
	mu       sync.Mutex
	gefragt  time.Time
	letzte   Neuigkeit
	fehler   string
	laedt    bool
	anteil   float64
	ladeFehl string
}

var errLaeuft = errors.New("erst den laufenden Lauf abwarten oder anhalten")

// ErrSchonNeueste meldet Aktualisieren, wenn es nichts Neueres gibt. Das ist
// kein Fehler (seit 1.3.0: ein zweiter Klick oder eine alte Seite in einem
// anderen Tab zeigte sonst "Update gescheitert" in der frischen Fassung).
var ErrSchonNeueste = errors.New("das ist schon die neueste Fassung")

func (s *Server) apiUpdate(w http.ResponseWriter, r *http.Request) {
	u := &s.update
	u.mu.Lock()
	frisch := !u.gefragt.IsZero() && time.Since(u.gefragt) < updateMerken && r.URL.Query().Get("neu") == ""
	u.mu.Unlock()
	if !frisch {
		n, err := s.Anbindung.Neuigkeit(r.Context())
		u.mu.Lock()
		u.gefragt, u.letzte, u.fehler = time.Now(), n, ""
		if err != nil {
			u.fehler = err.Error()
		}
		u.mu.Unlock()
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	jsonAntwort(w, map[string]any{"neuigkeit": u.letzte, "fehler": u.fehler,
		"laedt": u.laedt, "anteil": u.anteil, "ladeFehler": u.ladeFehl})
}

func (s *Server) apiUpdateStart(w http.ResponseWriter, r *http.Request) {
	if s.laeufe.Laeuft() {
		fehlerAntwort(w, http.StatusConflict, errLaeuft)
		return
	}
	u := &s.update
	u.mu.Lock()
	if u.laedt {
		u.mu.Unlock()
		jsonAntwort(w, map[string]bool{"ok": true})
		return
	}
	u.laedt, u.anteil, u.ladeFehl = true, 0, ""
	u.mu.Unlock()
	go func() {
		ctx, fertig := context.WithTimeout(context.Background(), 30*time.Minute)
		defer fertig()
		err := s.Anbindung.Aktualisieren(ctx, func(anteil float64) {
			u.mu.Lock()
			u.anteil = anteil
			u.mu.Unlock()
		})
		switch {
		case errors.Is(err, ErrSchonNeueste):
			err = nil // nichts zu tun, nichts neu zu starten
		case err == nil:
			err = s.neuStarten()
		}
		u.mu.Lock()
		u.laedt = false
		if err != nil {
			u.ladeFehl = err.Error()
		}
		u.mu.Unlock()
	}()
	jsonAntwort(w, map[string]bool{"ok": true})
}

func (s *Server) apiUpdateZurueck(w http.ResponseWriter, r *http.Request) {
	if s.laeufe.Laeuft() {
		fehlerAntwort(w, http.StatusConflict, errLaeuft)
		return
	}
	if err := s.Anbindung.Zurueckholen(); err != nil {
		fehlerAntwort(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.neuStarten(); err != nil {
		fehlerAntwort(w, http.StatusInternalServerError, err)
		return
	}
	jsonAntwort(w, map[string]bool{"ok": true})
}

// neuStarten startet die getauschte Datei und beendet diese Oberfläche. Die
// neue wartet, bis diese weg ist, und übernimmt denselben Port.
func (s *Server) neuStarten() error {
	if err := s.Anbindung.Neustart(); err != nil {
		return err
	}
	if s.Beenden != nil {
		go func() {
			time.Sleep(300 * time.Millisecond)
			s.Beenden()
		}()
	}
	return nil
}

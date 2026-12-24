// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Die Seite und ihre Schnittstelle. Nur 127.0.0.1, und nur mit dem
// Schlüssel: Wer die Adresse mit ?t=SCHLÜSSEL öffnet, bekommt ihn als Cookie
// und wird auf die Seite ohne Schlüssel in der Adresszeile umgeleitet. Ohne
// Cookie gibt es nur einen Hinweis, wie man die Adresse findet. Der Host
// muss 127.0.0.1 oder localhost sein (gegen DNS-Rebinding), Änderungen
// kommen nur von der Seite selbst (Origin).

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webDateien embed.FS

const cookieName = "shrinkforge"

// Server ist die Oberfläche.
type Server struct {
	Anbindung  Anbindung
	AdressPfad string // oberflaeche.json
	// Beenden wird gerufen, wenn die Seite das Programm beendet.
	Beenden func()

	mu      sync.Mutex
	adresse Adresse
	laeufe  *Laeufe
	neu     chan Adresse // eine geänderte Adresse: neu lauschen

	werkzeugMu     sync.Mutex
	werkzeugLaedt  bool
	werkzeugAnteil float64
	werkzeugFehler string

	update updateStand

	abschalten abschaltStand
}

// NeuerServer legt die Oberfläche an.
func NeuerServer(a Anbindung, adresse Adresse, adressPfad string, beenden func()) *Server {
	return &Server{Anbindung: a, AdressPfad: adressPfad, Beenden: beenden, adresse: adresse,
		laeufe: NeueLaeufe(), neu: make(chan Adresse, 1)}
}

// Adresse ist die aktuelle Adresse.
func (s *Server) Adresse() Adresse {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.adresse
}

// Laufen lauscht, bis ctx endet. Ändert die Seite den Port, lauscht es
// danach auf dem neuen. bereit (darf nil sein) erfährt jede Adresse, sobald
// darauf gelauscht wird.
func (s *Server) Laufen(ctx context.Context, bereit func(Adresse)) error {
	for {
		a := s.Adresse()
		lauscher, err := net.Listen("tcp", a.Host())
		if err != nil {
			return err
		}
		srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
		fehler := make(chan error, 1)
		go func() { fehler <- srv.Serve(lauscher) }()
		if bereit != nil {
			bereit(a)
		}
		select {
		case <-ctx.Done():
			s.laeufe.Anhalten()
			beenden, fertig := context.WithTimeout(context.Background(), 5*time.Second)
			_ = srv.Shutdown(beenden) // beim Beenden zählt nur, dass es aufhört
			fertig()
			return nil
		case err := <-fehler:
			return err
		case neu := <-s.neu:
			// Erst antworten lassen, dann umziehen.
			time.Sleep(300 * time.Millisecond)
			beenden, fertig := context.WithTimeout(context.Background(), 2*time.Second)
			_ = srv.Shutdown(beenden) // die alte Adresse gibt es nicht mehr
			fertig()
			s.mu.Lock()
			s.adresse = neu
			s.mu.Unlock()
		}
	}
}

// Handler ist die ganze Seite mit Schnittstelle.
func (s *Server) Handler() http.Handler {
	web, _ := fs.Sub(webDateien, "web") // eingebettet, kann nicht fehlen
	dateien := http.FileServer(http.FS(web))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/stand", s.apiStand)
	mux.HandleFunc("GET /api/lauf", s.apiLauf)
	mux.HandleFunc("POST /api/lauf/start", s.apiStart)
	mux.HandleFunc("POST /api/lauf/stop", s.apiStop)
	mux.HandleFunc("GET /api/ordner", s.apiOrdner)
	mux.HandleFunc("POST /api/pruefen", s.apiPruefen)
	mux.HandleFunc("GET /api/einstellungen", s.apiEinstellungen)
	mux.HandleFunc("POST /api/einstellungen", s.apiEinstellungenSetzen)
	mux.HandleFunc("GET /api/protokoll", s.apiProtokoll)
	mux.HandleFunc("POST /api/zeitplan", s.apiZeitplan)
	mux.HandleFunc("POST /api/werkzeuge/laden", s.apiWerkzeugeLaden)
	mux.HandleFunc("POST /api/adresse", s.apiAdresse)
	mux.HandleFunc("POST /api/fenster", s.apiFenster)
	mux.HandleFunc("POST /api/beenden", s.apiBeenden)
	mux.HandleFunc("GET /api/update", s.apiUpdate)
	mux.HandleFunc("POST /api/update/start", s.apiUpdateStart)
	mux.HandleFunc("POST /api/update/zurueck", s.apiUpdateZurueck)
	s.mehrRouten(mux)
	s.gezogenRouten(mux)
	s.abschaltenRouten(mux)
	s.davinciRouten(mux)
	s.reparierenRouten(mux)
	mux.Handle("/", dateien)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hostErlaubt(r.Host) {
			http.Error(w, "falscher Host", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		if t := r.URL.Query().Get("t"); t != "" {
			if s.schluesselPasst(t) {
				http.SetCookie(w, &http.Cookie{Name: cookieName, Value: t, Path: "/", HttpOnly: true,
					SameSite: http.SameSiteStrictMode, MaxAge: 10 * 365 * 24 * 3600})
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			http.Error(w, "Schlüssel passt nicht", http.StatusForbidden)
			return
		}
		if c, err := r.Cookie(cookieName); err != nil || !s.schluesselPasst(c.Value) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.Error(w, "kein Schlüssel", http.StatusUnauthorized)
				return
			}
			ohneSchluessel(w)
			return
		}
		if r.Method == http.MethodPost && !s.vonDerSeite(r) {
			http.Error(w, "nur von der Seite selbst", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) schluesselPasst(t string) bool {
	return subtle.ConstantTimeCompare([]byte(t), []byte(s.Adresse().Schluessel)) == 1
}

// hostErlaubt: nur die eigene Adresse, über 127.0.0.1 oder localhost.
func (s *Server) hostErlaubt(host string) bool {
	h, port, err := net.SplitHostPort(host)
	if err != nil || port != strconv.Itoa(s.Adresse().Port) {
		return false
	}
	return h == "127.0.0.1" || h == "localhost"
}

// vonDerSeite: eine Änderung muss von der Seite selbst kommen.
func (s *Server) vonDerSeite(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return r.Header.Get("X-ShrinkForge") == "1"
	}
	port := strconv.Itoa(s.Adresse().Port)
	return origin == "http://127.0.0.1:"+port || origin == "http://localhost:"+port
}

func ohneSchluessel(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`<!doctype html><meta charset="utf-8"><title>ShrinkForge</title>
<body style="font-family:system-ui;max-width:40em;margin:3em auto;line-height:1.5">
<h1>ShrinkForge</h1>
<p>Diese Seite braucht ihre Adresse mit Schlüssel. Starte ShrinkForge noch einmal (Doppelklick oder Symbol), dann öffnet sie sich richtig. Oder im Terminal: <code>shrinkforge -adresse</code></p>
<p lang="en">This page needs its address with the key. Start ShrinkForge again (double click or icon) and it opens correctly. Or in a terminal: <code>shrinkforge -adresse</code></p>`))
}

func jsonAntwort(w http.ResponseWriter, wert any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(wert) // die Seite fragt bei einem Fehler einfach wieder
}

func fehlerAntwort(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"fehler": err.Error()}) // s.o.
}

func jsonLesen(r *http.Request, ziel any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(ziel)
}

func (s *Server) apiStand(w http.ResponseWriter, r *http.Request) {
	zeitplan, zeitplanFehler := s.Anbindung.Zeitplan()
	s.werkzeugMu.Lock()
	laden := map[string]any{"laedt": s.werkzeugLaedt, "anteil": s.werkzeugAnteil, "fehler": s.werkzeugFehler}
	s.werkzeugMu.Unlock()
	a := s.Adresse()
	stand := map[string]any{
		"version":    s.Anbindung.Version(),
		"laeuft":     s.laeufe.Laeuft(),
		"zeitplan":   zeitplan,
		"werkzeuge":  s.Anbindung.Werkzeuge(),
		"laden":      laden,
		"adresse":    a.URL(),
		"port":       a.Port,
		"adressPfad": s.AdressPfad,
		"fenster":    a.Fenster,
		"abschalten": s.abschaltenZeigen(),
	}
	if zeitplanFehler != nil {
		stand["zeitplanFehler"] = zeitplanFehler.Error()
	}
	if pfade := Abholen(VormerkPfad(s.AdressPfad)); len(pfade) > 0 {
		stand["vorgemerkt"] = pfade
	}
	jsonAntwort(w, stand)
}

func (s *Server) apiLauf(w http.ResponseWriter, r *http.Request) {
	ab, _ := strconv.Atoi(r.URL.Query().Get("ab")) // fehlt es, ab 0
	warten := 25 * time.Second
	if r.URL.Query().Get("warten") == "0" {
		warten = 0
	}
	jsonAntwort(w, s.laeufe.Seit(ab, warten, r.Context().Done()))
}

func (s *Server) apiStart(w http.ResponseWriter, r *http.Request) {
	var wunsch struct {
		Pfade     []string `json:"pfade"`
		Automatik bool     `json:"automatik"`
		// Messen (seit 1.5.0): nur die Qualität messen (-analyse), nichts
		// umwandeln; ein Lauf danach nimmt die gemessenen Werte.
		Messen bool `json:"messen"`
	}
	if err := jsonLesen(r, &wunsch); err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	if wunsch.Messen && wunsch.Automatik {
		fehlerAntwort(w, http.StatusBadRequest, errors.New("messen geht nur mit ausgewählten Videos"))
		return
	}
	if !wunsch.Automatik && len(wunsch.Pfade) == 0 {
		fehlerAntwort(w, http.StatusBadRequest, errors.New("nichts ausgewählt"))
		return
	}
	befehl, err := s.Anbindung.LaufBefehl(wunsch.Pfade, wunsch.Automatik)
	if err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	art := "dateien"
	if wunsch.Automatik {
		art = "automatik"
	}
	if wunsch.Messen {
		art = "messen"
		befehl.Args = append([]string{befehl.Args[0], "-analyse"}, befehl.Args[1:]...)
	}
	if err := s.laeufe.Starten(befehl, art); err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, ErrLaeuftSchon) {
			code = http.StatusConflict
		}
		fehlerAntwort(w, code, err)
		return
	}
	jsonAntwort(w, map[string]bool{"ok": true})
}

func (s *Server) apiStop(w http.ResponseWriter, r *http.Request) {
	s.laeufe.Anhalten()
	jsonAntwort(w, map[string]bool{"ok": true})
}

func (s *Server) apiOrdner(w http.ResponseWriter, r *http.Request) {
	liste, err := ordnerLesen(r.URL.Query().Get("pfad"), s.Anbindung.IstVideo)
	if err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	jsonAntwort(w, liste)
}

func (s *Server) apiPruefen(w http.ResponseWriter, r *http.Request) {
	var wunsch struct {
		Pfade []string `json:"pfade"`
	}
	if err := jsonLesen(r, &wunsch); err != nil || len(wunsch.Pfade) == 0 {
		fehlerAntwort(w, http.StatusBadRequest, errors.New("nichts ausgewählt"))
		return
	}
	liste, err := s.Anbindung.Pruefen(r.Context(), wunsch.Pfade)
	if err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	jsonAntwort(w, map[string]any{"videos": liste})
}

func (s *Server) apiEinstellungen(w http.ResponseWriter, r *http.Request) {
	felder, err := s.Anbindung.Felder()
	if err != nil {
		fehlerAntwort(w, http.StatusInternalServerError, err)
		return
	}
	jsonAntwort(w, map[string]any{"felder": felder})
}

func (s *Server) apiEinstellungenSetzen(w http.ResponseWriter, r *http.Request) {
	var werte map[string]string
	if err := jsonLesen(r, &werte); err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	if err := s.Anbindung.FelderSetzen(werte); err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	s.apiEinstellungen(w, r)
}

func (s *Server) apiProtokoll(w http.ResponseWriter, r *http.Request) {
	text, err := s.Anbindung.Protokoll(400)
	if err != nil {
		fehlerAntwort(w, http.StatusInternalServerError, err)
		return
	}
	jsonAntwort(w, map[string]string{"text": text})
}

func (s *Server) apiZeitplan(w http.ResponseWriter, r *http.Request) {
	var wunsch struct {
		An bool `json:"an"`
	}
	if err := jsonLesen(r, &wunsch); err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	if err := s.Anbindung.ZeitplanSchalten(wunsch.An); err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	jsonAntwort(w, map[string]bool{"ok": true})
}

func (s *Server) apiWerkzeugeLaden(w http.ResponseWriter, r *http.Request) {
	// Nicht unter einem laufenden Lauf tauschen: unter Windows liesse sich
	// ein laufendes ffmpeg.exe ohnehin nicht ersetzen.
	if s.laeufe.Laeuft() {
		fehlerAntwort(w, http.StatusConflict, errLaeuft)
		return
	}
	s.werkzeugMu.Lock()
	if s.werkzeugLaedt {
		s.werkzeugMu.Unlock()
		jsonAntwort(w, map[string]bool{"ok": true})
		return
	}
	s.werkzeugLaedt, s.werkzeugAnteil, s.werkzeugFehler = true, 0, ""
	s.werkzeugMu.Unlock()
	go func() {
		err := s.Anbindung.WerkzeugeLaden(context.Background(), func(anteil float64) {
			s.werkzeugMu.Lock()
			s.werkzeugAnteil = anteil
			s.werkzeugMu.Unlock()
		})
		s.werkzeugMu.Lock()
		s.werkzeugLaedt = false
		if err != nil {
			s.werkzeugFehler = err.Error()
		}
		s.werkzeugMu.Unlock()
	}()
	jsonAntwort(w, map[string]bool{"ok": true})
}

// apiAdresse ändert Port oder Schlüssel. Die Antwort nennt die neue
// Adresse; die Seite zieht dorthin um.
func (s *Server) apiAdresse(w http.ResponseWriter, r *http.Request) {
	var wunsch struct {
		Port            int  `json:"port"`
		NeuerSchluessel bool `json:"neuerSchluessel"`
	}
	if err := jsonLesen(r, &wunsch); err != nil {
		fehlerAntwort(w, http.StatusBadRequest, err)
		return
	}
	alt := s.Adresse()
	neu := alt
	if wunsch.Port != 0 && wunsch.Port != alt.Port {
		if !PortGueltig(wunsch.Port) {
			fehlerAntwort(w, http.StatusBadRequest, errors.New("der Port muss zwischen 1024 und 65535 liegen"))
			return
		}
		if !PortFrei(wunsch.Port) {
			fehlerAntwort(w, http.StatusConflict, errors.New("auf diesem Port lauscht schon ein anderes Programm"))
			return
		}
		neu.Port = wunsch.Port
	}
	if wunsch.NeuerSchluessel {
		neu.Schluessel = NeuerSchluessel()
	}
	if neu == alt {
		jsonAntwort(w, map[string]string{"adresse": alt.URL()})
		return
	}
	if err := AdresseSpeichern(s.AdressPfad, neu); err != nil {
		fehlerAntwort(w, http.StatusInternalServerError, err)
		return
	}
	if neu.Port == alt.Port {
		// Nur der Schlüssel: gleich gültig, kein Umzug nötig.
		s.mu.Lock()
		s.adresse = neu
		s.mu.Unlock()
	} else {
		s.neu <- neu
	}
	jsonAntwort(w, map[string]string{"adresse": neu.URL()})
}

// apiFenster speichert, wie die Seite beim nächsten Start aufgeht: eigenes
// App-Fenster ("") oder Tab im Browser ("tab").
func (s *Server) apiFenster(w http.ResponseWriter, r *http.Request) {
	var wunsch struct {
		Fenster string `json:"fenster"`
	}
	if err := jsonLesen(r, &wunsch); err != nil || (wunsch.Fenster != "" && wunsch.Fenster != FensterTab) {
		fehlerAntwort(w, http.StatusBadRequest, errors.New("unbekannte Art des Fensters"))
		return
	}
	s.mu.Lock()
	neu := s.adresse
	neu.Fenster = wunsch.Fenster
	err := AdresseSpeichern(s.AdressPfad, neu)
	if err == nil {
		s.adresse = neu
	}
	s.mu.Unlock()
	if err != nil {
		fehlerAntwort(w, http.StatusInternalServerError, err)
		return
	}
	jsonAntwort(w, map[string]string{"fenster": neu.Fenster})
}

// errNochAmUmwandeln: Beenden ohne "abbrechen", während ein Lauf arbeitet
// (seit 1.4.0). Die Seite fragt dann nach.
var errNochAmUmwandeln = errors.New("es wird noch umgewandelt")

func (s *Server) apiBeenden(w http.ResponseWriter, r *http.Request) {
	var wunsch struct {
		Abbrechen bool `json:"abbrechen"`
	}
	_ = jsonLesen(r, &wunsch) // ein leerer Rumpf heisst: nicht abbrechen
	if s.laeufe.Laeuft() && !wunsch.Abbrechen {
		fehlerAntwort(w, http.StatusConflict, errNochAmUmwandeln)
		return
	}
	jsonAntwort(w, map[string]bool{"ok": true})
	if s.Beenden != nil {
		go func() {
			time.Sleep(300 * time.Millisecond)
			s.Beenden()
		}()
	}
}

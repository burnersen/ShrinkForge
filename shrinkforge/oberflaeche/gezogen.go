// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Seit 1.5.0: Dateien und Ordner aus dem Explorer ins Fenster ziehen, und
// Ordner sofort in ihre Videos auflösen.
//
// Ein Browser verrät beim Hineinziehen keinen Pfad, nur Name, Größe und ob
// es ein Ordner ist. Wer aus dem Explorer zieht, hat die Dateien dort aber
// gerade markiert: ShrinkForge fragt Windows nach den markierten Dateien und
// den Ordnern der offenen Explorer-Fenster (explorer_windows.go) und sucht
// dort nach genau diesem Namen mit genau dieser Größe. Dazu kommen der
// Desktop, Downloads, Videos, Dokumente und der Ordner, den die Seite zuletzt
// zeigte. Was sich so nicht eindeutig finden lässt, meldet die Seite, statt
// still nichts zu tun.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// GezogenerEintrag ist, was die Seite über eine hineingezogene Datei weiß.
type GezogenerEintrag struct {
	Name   string `json:"name"`
	Ordner bool   `json:"ordner"`
	Bytes  int64  `json:"bytes"`
}

// Fundorte sind die Stellen, an denen eine gezogene Datei liegen kann.
type Fundorte struct {
	Auswahl []string // im Explorer markiert (ganze Pfade)
	Ordner  []string // Ordner, in denen gesucht wird
}

// fundorteFragen fragt das System; unter Windows den Explorer.
var fundorteFragen = systemFundorte

// gezogenFinden ordnet jedem Eintrag einen Pfad zu. Zuerst zählt die
// Auswahl im Explorer, dann die Ordner der Reihe nach. Eine Datei passt nur
// mit derselben Größe, ein Ordner nur als Ordner.
func gezogenFinden(eintraege []GezogenerEintrag, orte Fundorte, istVideo func(string) bool) (pfade, fehlend, keinVideo []string) {
	gleich := func(a, b string) bool {
		if runtime.GOOS == "windows" {
			return strings.EqualFold(a, b)
		}
		return a == b
	}
	passt := func(pfad string, e GezogenerEintrag) bool {
		info, err := os.Stat(pfad)
		if err != nil || info.IsDir() != e.Ordner {
			return false
		}
		return e.Ordner || e.Bytes <= 0 || info.Size() == e.Bytes
	}
	gesehen := map[string]bool{}
	for _, e := range eintraege {
		name := filepath.Base(e.Name)
		if name == "" || name == "." || name != e.Name {
			fehlend = append(fehlend, e.Name)
			continue
		}
		if !e.Ordner && !istVideo(name) {
			keinVideo = append(keinVideo, name)
			continue
		}
		gefunden := ""
		for _, p := range orte.Auswahl {
			if gleich(filepath.Base(p), name) && passt(p, e) {
				gefunden = p
				break
			}
		}
		for _, o := range orte.Ordner {
			if gefunden != "" {
				break
			}
			if o == "" {
				continue
			}
			if p := filepath.Join(o, name); passt(p, e) {
				gefunden = p
			}
		}
		switch {
		case gefunden == "":
			fehlend = append(fehlend, name)
		case !gesehen[gefunden]:
			gesehen[gefunden] = true
			pfade = append(pfade, gefunden)
		}
	}
	return pfade, fehlend, keinVideo
}

// heimOrdner sind die üblichen Ordner im Benutzerverzeichnis.
func heimOrdner() []string {
	heim, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var raus []string
	for _, n := range []string{"Desktop", "Schreibtisch", "Downloads", "Videos", "Documents", "Dokumente"} {
		raus = append(raus, filepath.Join(heim, n))
	}
	return raus
}

// dateiAusURI macht aus "file:///home/x/Film.mkv" einen Pfad (Linux liefert
// beim Ziehen manchmal eine solche Liste mit).
func dateiAusURI(zeile string) string {
	u, err := url.Parse(strings.TrimSpace(zeile))
	if err != nil || u.Scheme != "file" || (u.Host != "" && u.Host != "localhost") {
		return ""
	}
	p := filepath.FromSlash(u.Path)
	if runtime.GOOS == "windows" {
		p = strings.TrimPrefix(p, `\`)
	}
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

func (s *Server) gezogenRouten(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/gezogen", s.apiGezogen)
	mux.HandleFunc("POST /api/aufloesen", s.apiAufloesen)
}

func (s *Server) apiGezogen(w http.ResponseWriter, r *http.Request) {
	var wunsch struct {
		Eintraege []GezogenerEintrag `json:"eintraege"`
		URIs      string             `json:"uris"`
		Hier      string             `json:"hier"`
	}
	if err := jsonLesen(r, &wunsch); err != nil || (len(wunsch.Eintraege) == 0 && wunsch.URIs == "") {
		fehlerAntwort(w, http.StatusBadRequest, errors.New("nichts hineingezogen"))
		return
	}
	var pfade []string
	for _, zeile := range strings.Split(wunsch.URIs, "\n") {
		if p := dateiAusURI(zeile); p != "" {
			pfade = append(pfade, p)
		}
	}
	var fehlend, keinVideo []string
	if len(pfade) == 0 {
		ctx, fertig := context.WithTimeout(r.Context(), 15*time.Second)
		defer fertig()
		orte := fundorteFragen(ctx)
		if wunsch.Hier != "" && filepath.IsAbs(wunsch.Hier) {
			orte.Ordner = append([]string{wunsch.Hier}, orte.Ordner...)
		}
		orte.Ordner = append(orte.Ordner, heimOrdner()...)
		pfade, fehlend, keinVideo = gezogenFinden(wunsch.Eintraege, orte, s.Anbindung.IstVideo)
	}
	jsonAntwort(w, map[string]any{"pfade": nichtNil(pfade), "fehlend": nichtNil(fehlend), "keinVideo": nichtNil(keinVideo)})
}

// AufgeloestesVideo ist ein Video aus einem aufgelösten Ordner.
type AufgeloestesVideo struct {
	Pfad  string `json:"pfad"`
	Bytes int64  `json:"bytes"`
}

// hoechstensAufloesen begrenzt, was ein Ordner in die Warteschlange bringt.
const hoechstensAufloesen = 5000

func (s *Server) apiAufloesen(w http.ResponseWriter, r *http.Request) {
	var wunsch struct {
		Pfade []string `json:"pfade"`
	}
	if err := jsonLesen(r, &wunsch); err != nil || len(wunsch.Pfade) == 0 {
		fehlerAntwort(w, http.StatusBadRequest, errors.New("nichts ausgewählt"))
		return
	}
	videos := []AufgeloestesVideo{}
	var fehlend []string
	gesehen := map[string]bool{}
	zuViele := false
	for _, pfad := range wunsch.Pfade {
		gefunden, err := s.Anbindung.VideosIn(r.Context(), pfad)
		if err != nil {
			fehlend = append(fehlend, pfad)
			continue
		}
		for _, v := range gefunden {
			if gesehen[v] {
				continue
			}
			if len(videos) >= hoechstensAufloesen {
				zuViele = true
				break
			}
			gesehen[v] = true
			var bytes int64
			if info, err := os.Stat(v); err == nil {
				bytes = info.Size()
			}
			videos = append(videos, AufgeloestesVideo{Pfad: v, Bytes: bytes})
		}
	}
	jsonAntwort(w, map[string]any{"videos": videos, "fehlend": nichtNil(fehlend), "zuViele": zuViele})
}

func nichtNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// fundorteLesen liest die Antwort des Explorer-Skripts. PowerShell schreibt
// eine Liste mit einem Eintrag manchmal als bloßen Text, darum beides.
func fundorteLesen(aus []byte) Fundorte {
	var roh struct {
		Auswahl json.RawMessage `json:"auswahl"`
		Ordner  json.RawMessage `json:"ordner"`
	}
	if json.Unmarshal(bytes.TrimPrefix(bytes.TrimSpace(aus), []byte("\xef\xbb\xbf")), &roh) != nil {
		return Fundorte{}
	}
	liste := func(r json.RawMessage) []string {
		var l []string
		if json.Unmarshal(r, &l) == nil {
			return l
		}
		var eins string
		if json.Unmarshal(r, &eins) == nil && eins != "" {
			return []string{eins}
		}
		return nil
	}
	return Fundorte{Auswahl: liste(roh.Auswahl), Ordner: liste(roh.Ordner)}
}

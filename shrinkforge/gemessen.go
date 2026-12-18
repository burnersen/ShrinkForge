// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Seit 1.5.0, wie "Check" in NVENCForgeGUI: "Qualität messen" (-analyse aus
// der Oberfläche) merkt sich je Video den gemessenen Wert. Ein Lauf danach
// nimmt ihn, statt noch einmal zu messen, aber nur, wenn
//   - die Datei dieselbe ist (Größe und Änderungszeit) und
//   - alles, was das Bild verändert, noch genauso eingestellt ist
//     (bildSignatur: Format, Karte oder Prozessor, Auflösung, Bittiefe,
//     Ränder, VMAF-Ziele, Presets ...).
// Sonst wird gemessen wie immer. Ein fest eingestellter Wert (festerCRF,
// festerCQ) geht immer vor.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// Messwert ist eine Messung von "Qualität messen".
type Messwert struct {
	CRF       int     `json:"crf"`
	VMAF      float64 `json:"vmaf"`
	Bytes     int64   `json:"bytes"`
	Geaendert int64   `json:"geaendert"` // Änderungszeit der Datei (Unix-Nanosekunden)
	Signatur  string  `json:"signatur"`
	Wann      int64   `json:"wann"`
}

// hoechstensMesswerte: ältere fallen heraus.
const hoechstensMesswerte = 2000

var messwerteMu sync.Mutex

func messwertePfad(e kern.Einstellungen) string {
	return filepath.Join(filepath.Dir(StandardZustandPfad(e)), "gemessen.json")
}

// bildSignatur fasst zusammen, was das Bild verändert. Alles andere wird vor
// dem Vergleich geleert; ein neues Feld zählt also von selbst mit.
func bildSignatur(e kern.Einstellungen) string {
	e.FFmpegPfad, e.FFprobePfad = "", ""
	e.QuellOrdner = nil
	e.ArbeitsOrdner, e.AusgabeOrdnerName, e.OriginalOrdnerName, e.OriginalBehandlung = "", "", "", ""
	e.Container, e.TonSprache, e.TonArt = "", "", ""
	e.VorschauBeimAbbruch, e.PruefzeichenUebergehen, e.Vollpruefung = false, false, false
	e.NamensFilter = nil
	e.Kerne, e.ParallelDateien, e.PlatzReserveGB, e.MaxStundenProDatei = 0, 0, 0, 0
	e.MindestErsparnisProzent = 0
	text, err := json.Marshal(e)
	if err != nil {
		return ""
	}
	summe := sha256.Sum256(text)
	return hex.EncodeToString(summe[:12])
}

func messwerteLaden(pfad string) map[string]Messwert {
	werte := map[string]Messwert{}
	if text, err := os.ReadFile(pfad); err == nil {
		_ = json.Unmarshal(text, &werte) // kaputt: neu anfangen, es ist nur ein Merkzettel
	}
	return werte
}

// MesswertMerken hält eine Messung fest.
func MesswertMerken(e kern.Einstellungen, pfad string, crf int, vmaf float64) error {
	info, err := os.Stat(pfad)
	if err != nil || crf <= 0 {
		return err
	}
	messwerteMu.Lock()
	defer messwerteMu.Unlock()
	datei := messwertePfad(e)
	werte := messwerteLaden(datei)
	werte[pfad] = Messwert{CRF: crf, VMAF: vmaf, Bytes: info.Size(), Geaendert: info.ModTime().UnixNano(),
		Signatur: bildSignatur(e), Wann: time.Now().Unix()}
	if len(werte) > hoechstensMesswerte {
		pfade := make([]string, 0, len(werte))
		for p := range werte {
			pfade = append(pfade, p)
		}
		sort.Slice(pfade, func(a, b int) bool { return werte[pfade[a]].Wann < werte[pfade[b]].Wann })
		for _, p := range pfade[:len(werte)-hoechstensMesswerte] {
			delete(werte, p)
		}
	}
	text, err := json.Marshal(werte)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(datei), 0o755); err != nil {
		return err
	}
	neu := datei + ".neu"
	if err := os.WriteFile(neu, text, 0o600); err != nil {
		return err
	}
	return os.Rename(neu, datei)
}

// GemessenerWert sucht eine passende Messung für pfad unter e (vor
// kern.Vorbereiten, wie beim Messen).
func GemessenerWert(e kern.Einstellungen, pfad string) (Messwert, bool) {
	if e.FesterCRF > 0 || e.FesterCQ > 0 {
		return Messwert{}, false
	}
	info, err := os.Stat(pfad)
	if err != nil {
		return Messwert{}, false
	}
	messwerteMu.Lock()
	m, ok := messwerteLaden(messwertePfad(e))[pfad]
	messwerteMu.Unlock()
	if !ok || m.Signatur == "" || m.Bytes != info.Size() || m.Geaendert != info.ModTime().UnixNano() || m.Signatur != bildSignatur(e) {
		return Messwert{}, false
	}
	return m, true
}

// MesswertEinsetzen stellt den gemessenen Wert als festen ein, für die Karte
// als CQ, für den Prozessor als CRF.
func MesswertEinsetzen(e kern.Einstellungen, m Messwert) kern.Einstellungen {
	if kern.AufKarte(e) {
		e.FesterCQ = m.CRF
	} else {
		e.FesterCRF = m.CRF
	}
	return e
}

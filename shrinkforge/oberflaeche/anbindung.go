// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

// Package oberflaeche ist die Weboberfläche von ShrinkForge (seit 1.0.0):
// eine Seite, die das Programm selbst ausliefert, nur auf diesem Rechner
// erreichbar (127.0.0.1), mit einer festen Adresse samt Schlüssel.
//
// Aufbau, jedes Teil für sich lesbar:
//   - anbindung.go: was die Oberfläche vom Programm braucht (Anbindung).
//     Das Programm (Paket main) erfüllt sie; dieses Paket kennt weder die INI
//     noch den Kern.
//   - adresse.go: Port und Schlüssel, fest gespeichert, änderbar.
//   - lauf.go: ein Lauf als eigenes Programm ("shrinkforge -json ..."),
//     seine Ereignisse, Anhalten.
//   - ordner.go: Ordner und Videos des Rechners zum Auswählen.
//   - server.go: die Seite und ihre Schnittstelle (/api/...).
//   - web/: die Seite selbst (HTML, CSS, JS, Deutsch und Englisch).
package oberflaeche

import (
	"context"
	"os/exec"
)

// Anbindung ist alles, was die Oberfläche vom Programm braucht.
type Anbindung interface {
	// Version ist die Fassung des Programms.
	Version() string
	// IstVideo sagt, ob ein Dateiname ein Video ist, das das Programm kennt.
	IstVideo(name string) bool
	// Felder sind alle Einstellungen der INI, in ihrer Reihenfolge.
	Felder() ([]Feld, error)
	// FelderSetzen prüft und schreibt geänderte Einstellungen.
	FelderSetzen(werte map[string]string) error
	// Pruefen sagt für alle Videos unter pfade, was mit ihnen geschähe.
	Pruefen(ctx context.Context, pfade []string) ([]Pruefung, error)
	// LaufBefehl ist der Befehl für einen Lauf mit -json: über pfade oder,
	// mit automatik, über die Automatik-Ordner der INI.
	LaufBefehl(pfade []string, automatik bool) (*exec.Cmd, error)
	// Protokoll ist das Ende des heutigen Protokolls.
	Protokoll(zeilen int) (string, error)
	// Zeitplan sagt, ob die Automatik alle 30 Minuten von selbst läuft.
	Zeitplan() (bool, error)
	ZeitplanSchalten(an bool) error
	// Werkzeuge: ffmpeg und ffprobe. WerkzeugeLaden holt sie, wo das
	// Programm das kann (Windows), und meldet den Anteil.
	Werkzeuge() Werkzeugstand
	WerkzeugeLaden(ctx context.Context, melde func(anteil float64)) error
	// Update auf Klick (seit 1.1.0): Neuigkeit fragt nach der neuesten
	// Fassung, Aktualisieren holt, prüft und tauscht die Datei, Zurueckholen
	// tauscht mit der vorigen, Neustart startet die Datei als neue Oberfläche
	// (danach beendet sich diese).
	Neuigkeit(ctx context.Context) (Neuigkeit, error)
	Aktualisieren(ctx context.Context, melde func(anteil float64)) error
	Zurueckholen() error
	Neustart() error
}

// Neuigkeit beschreibt, ob es eine neuere Fassung gibt.
type Neuigkeit struct {
	Aktuell string `json:"aktuell"`
	Neueste string `json:"neueste"`
	Neu     bool   `json:"neu"`     // lässt sich jetzt aktualisieren
	Zurueck bool   `json:"zurueck"` // die vorige Fassung liegt noch da
	Hinweis string `json:"hinweis,omitempty"`
}

// Feld ist eine Einstellung.
type Feld struct {
	Schluessel string `json:"schluessel"`
	Wert       string `json:"wert"`
	Standard   string `json:"standard"`
	Erklaerung string `json:"erklaerung"`
}

// Pruefung sagt für ein Video, was mit ihm geschähe.
type Pruefung struct {
	Pfad      string  `json:"pfad"`
	Name      string  `json:"name"`
	Bytes     int64   `json:"bytes"`
	Codec     string  `json:"codec"`
	Hoehe     int     `json:"hoehe"`
	Umwandeln bool    `json:"umwandeln"`
	Umpacken  bool    `json:"umpacken"`
	Grund     string  `json:"grund"`
	SparMB    float64 `json:"sparMB"`
}

// Werkzeugstand beschreibt ffmpeg und ffprobe.
type Werkzeugstand struct {
	Bereit  bool   `json:"bereit"`
	Ordner  string `json:"ordner"`
	Ladbar  bool   `json:"ladbar"` // das Programm kann sie selbst holen
	Fassung string `json:"fassung"`
	Hinweis string `json:"hinweis"`
}

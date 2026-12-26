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
//   - mehr.go (seit 1.2.0): Gerät, Bilanz, Profile, Untertitel-Reiniger.
//   - abschalten.go: den Rechner nach dem Lauf herunterfahren.
//   - davinci.go: Zerlegen und Zusammenfügen für DaVinci Resolve.
//   - reparieren.go (seit 1.6.0): Videos prüfen und reparieren.
//   - web/: die Seite selbst (HTML, CSS, JS, Deutsch und Englisch).
package oberflaeche

import (
	"context"
	"os/exec"

	"github.com/burnersen/ShrinkForge/shrinkforge/davinci"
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

	// Seit 1.2.0: was oben steht (Karte, Prozessor), die Gesamtbilanz,
	// Profile, das Herunterfahren und DaVinci.
	System() Systemstand
	Bilanz() (Bilanz, error)
	// BilanzZuruecksetzen (seit 1.4.0) setzt die Summen auf null; das
	// gemessene Tempo für die Zeitschätzung bleibt.
	BilanzZuruecksetzen() error
	Profile() (Profile, error)
	// ProfilAendern: aktion "speichern", "anwenden", "loeschen" oder
	// "automatik" (name leer: kein Profil für die Automatik).
	ProfilAendern(aktion, name string) error
	Herunterfahren() error
	Spuren(ctx context.Context, pfad string) (davinci.Datei, error)
	// DavinciBefehl: "zerlegen" mit der Wahl je Datei oder "zusammen".
	DavinciBefehl(art string, pfade []string, wahl map[string]davinci.Wahl) (*exec.Cmd, error)
	Reiniger() string
	ReinigerSetzen(text string) error

	// VideosIn (seit 1.5.0): die Videos in einem Ordner samt Unterordnern,
	// nach denselben Regeln wie der Lauf (ohne output, originals, Vorschauen);
	// für eine Datei sie selbst, wenn sie ein Video ist. Fehler, wenn es den
	// Pfad nicht gibt.
	VideosIn(ctx context.Context, pfad string) ([]string, error)

	// FehlerSuchen (seit 1.6.0) prüft ein Video auf Fehler, ReparierenBefehl
	// ist der Lauf, der die gewählten behebt (reparieren.go).
	FehlerSuchen(ctx context.Context, pfad string) (Befund, error)
	ReparierenBefehl(wahl ReparaturWahl) (*exec.Cmd, error)
}

// Systemstand: was die Seite oben zeigt.
type Systemstand struct {
	Karte  string `json:"karte"` // "NVIDIA GeForce RTX 4070 · Treiber 581.57 · 12 GB", leer ohne Karte
	Kerne  int    `json:"kerne"`
	System string `json:"system"` // "windows/amd64"
}

// Bilanz ist, was ShrinkForge über alle Läufe gespart hat.
type Bilanz struct {
	GespartBytes int64   `json:"gespartBytes"`
	Sekunden     float64 `json:"sekunden"`
	Dateien      int     `json:"dateien"`
}

// Profile: die gespeicherten Namen und das der Automatik.
type Profile struct {
	Namen     []string `json:"namen"`
	Automatik string   `json:"automatik"`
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
	// Raender (seit 1.4.0, nur mit raenderAbschneiden): was abgeschnitten
	// wird ("1920x800, oben 140 / unten 140 px"), leer wenn nichts.
	Raender string `json:"raender,omitempty"`
}

// Werkzeugstand beschreibt ffmpeg und ffprobe.
type Werkzeugstand struct {
	Bereit  bool   `json:"bereit"`
	Ordner  string `json:"ordner"`
	Ladbar  bool   `json:"ladbar"` // das Programm kann sie selbst holen
	Fassung string `json:"fassung"`
	Hinweis string `json:"hinweis"`
	// Geprueft ist die gepinnte Fassung, Abweichend sagt, dass im Ordner
	// eine andere liegt (seit 1.4.0: sie hat Vorrang, der Knopf "Auf die
	// geprüfte Fassung zurücksetzen" holt die gepinnte wieder).
	Geprueft   string `json:"geprueft"`
	Abweichend bool   `json:"abweichend"`
	// Veraltet (seit 1.6.1): ein von ShrinkForge selbst geladenes ffmpeg mit
	// Sicherheitslücke; die Seite holt dann einmal von selbst die geprüfte.
	Veraltet bool `json:"veraltet"`
}

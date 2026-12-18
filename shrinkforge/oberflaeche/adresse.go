// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Die Adresse der Oberfläche ist fest (Nutzerwunsch 18.12.2026): derselbe
// Port und derselbe Schlüssel bei jedem Start, damit ein Lesezeichen immer
// passt. Beides steht in oberflaeche.json neben der INI, ist mit
// "shrinkforge -adresse" jederzeit abrufbar und auf der Seite änderbar.
//
// Der Port wird beim allerersten Start gewählt: ab StandardPort der erste
// freie. CryptBridge-v2 nutzt 47823 und 47824, Caddy 80 und 443; 47850 liegt
// abseits von beidem und von den üblichen Entwicklungsports.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// StandardPort ist der erste Port, der beim ersten Start versucht wird.
const StandardPort = 47850

// portVersuche: so viele Ports ab StandardPort werden probiert.
const portVersuche = 50

// Adresse ist Port und Schlüssel der Oberfläche.
type Adresse struct {
	Port       int    `json:"port"`
	Schluessel string `json:"schluessel"`
	// Fenster (seit 1.4.0): leer = eigenes App-Fenster (Edge oder Chrome im
	// App-Modus, mit dem Symbol von ShrinkForge in der Taskleiste), FensterTab
	// = ein Tab im Standardbrowser wie bis 1.3.
	Fenster string `json:"fenster,omitempty"`
}

// FensterTab: die Seite im Standardbrowser statt im eigenen Fenster.
const FensterTab = "tab"

// AlsApp sagt, ob die Seite im eigenen App-Fenster aufgehen soll.
func (a Adresse) AlsApp() bool { return a.Fenster != FensterTab }

// URL ist die Adresse zum Öffnen, mit dem Schlüssel.
func (a Adresse) URL() string {
	return fmt.Sprintf("http://127.0.0.1:%d/?t=%s", a.Port, a.Schluessel)
}

// Host ist host:port ohne Schlüssel.
func (a Adresse) Host() string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(a.Port))
}

// PortGueltig sagt, ob ein Port für die Oberfläche taugt.
func PortGueltig(port int) bool { return port >= 1024 && port <= 65535 }

// NeuerSchluessel ist ein zufälliger Schlüssel aus 32 Hexziffern.
func NeuerSchluessel() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("kein Zufall vom System: " + err.Error()) // ohne Zufall gibt es keinen sicheren Schlüssel
	}
	return hex.EncodeToString(b)
}

// AdresseLaden liest die Adresse aus pfad. Gibt es die Datei noch nicht,
// wird sie mit einem freien Port und neuem Schlüssel angelegt.
func AdresseLaden(pfad string) (Adresse, error) {
	inhalt, err := os.ReadFile(pfad)
	if err == nil {
		var a Adresse
		if err := json.Unmarshal(inhalt, &a); err != nil || !PortGueltig(a.Port) || len(a.Schluessel) < 16 {
			return Adresse{}, fmt.Errorf("%s ist beschädigt - löschen, dann wird sie neu angelegt", pfad)
		}
		return a, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Adresse{}, err
	}
	port, err := FreierPort(StandardPort)
	if err != nil {
		return Adresse{}, err
	}
	a := Adresse{Port: port, Schluessel: NeuerSchluessel()}
	return a, AdresseSpeichern(pfad, a)
}

// AdresseSpeichern schreibt die Adresse, lesbar nur für den Benutzer.
func AdresseSpeichern(pfad string, a Adresse) error {
	inhalt, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
		return err
	}
	neu := pfad + ".neu"
	if err := os.WriteFile(neu, append(inhalt, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(neu, pfad)
}

// FreierPort sucht ab start den ersten Port, auf dem niemand lauscht.
func FreierPort(start int) (int, error) {
	for port := start; port < start+portVersuche; port++ {
		if PortFrei(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("kein freier Port zwischen %d und %d", start, start+portVersuche-1)
}

// PortFrei sagt, ob auf 127.0.0.1:port noch niemand lauscht.
func PortFrei(port int) bool {
	l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return false
	}
	_ = l.Close() // nur geprüft
	return true
}

// LaeuftDort sagt, ob auf der Adresse schon eine Oberfläche von ShrinkForge
// lauscht: sie antwortet ohne Schlüssel mit ihrem Hinweis (401).
func LaeuftDort(a Adresse) bool {
	client := http.Client{Timeout: 2 * time.Second}
	antwort, err := client.Get("http://" + a.Host() + "/")
	if err != nil {
		return false
	}
	defer antwort.Body.Close()
	text, _ := io.ReadAll(io.LimitReader(antwort.Body, 4096)) // ein Rest fehlt, dann eben nicht
	return antwort.StatusCode == http.StatusUnauthorized && strings.Contains(string(text), "ShrinkForge")
}

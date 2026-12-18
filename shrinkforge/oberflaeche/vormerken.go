// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

// Vorgemerkt (seit 1.1.0): Wer Dateien oder Ordner auf shrinkforge.exe oder
// das Symbol "ShrinkForge: Oberfläche" zieht, startet das Programm mit
// diesen Pfaden. Es schreibt sie in eine kleine Datei neben der Adresse
// (eine Zeile je Pfad, nur angehängt), und die Seite holt sie beim nächsten
// Blick auf /api/stand ab und nimmt sie in "Ausgewählt" auf. So klappt es
// auch, wenn die Oberfläche schon läuft: der zweite Start schreibt nur und
// öffnet die Seite.

import (
	"os"
	"strings"
)

// VormerkPfad ist die Datei der Vormerkungen neben oberflaeche.json.
func VormerkPfad(adressPfad string) string {
	return strings.TrimSuffix(adressPfad, ".json") + "-auswahl.txt"
}

// Vormerken hängt pfade an die Datei an.
func Vormerken(datei string, pfade []string) error {
	var text strings.Builder
	for _, p := range pfade {
		if p = strings.TrimSpace(p); p != "" && !strings.ContainsAny(p, "\r\n") {
			text.WriteString(p + "\n")
		}
	}
	if text.Len() == 0 {
		return nil
	}
	f, err := os.OpenFile(datei, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text.String())
	if schliessen := f.Close(); err == nil {
		err = schliessen
	}
	return err
}

// Abholen liest die Vormerkungen und entfernt die Datei. Erst umbenennen,
// dann lesen: was ein zweiter Start gleichzeitig anhängt, landet in einer
// neuen Datei und kommt beim nächsten Mal.
func Abholen(datei string) []string {
	geholt := datei + ".holen"
	if err := os.Rename(datei, geholt); err != nil {
		return nil // keine Vormerkungen
	}
	inhalt, err := os.ReadFile(geholt)
	os.Remove(geholt)
	if err != nil {
		return nil
	}
	var pfade []string
	for _, zeile := range strings.Split(string(inhalt), "\n") {
		if zeile = strings.TrimSpace(zeile); zeile != "" {
			pfade = append(pfade, zeile)
		}
	}
	return pfade
}

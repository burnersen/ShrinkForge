// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Der Zeitplan unter Windows (seit 1.0.0): eine Aufgabe der
// Aufgabenplanung, alle 30 Minuten, nur solange der Benutzer angemeldet ist
// (wie der Benutzerdienst unter Linux). Das Programm hat kein
// Konsolenfenster, der Lauf ist also unsichtbar; zusehen geht in der
// Oberfläche unter "Protokoll".

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

const aufgabeName = "ShrinkForge-Zeitplan"

// aufgabeArgumente baut den Aufruf von schtasks zum Anlegen.
func aufgabeArgumente(programm, iniPfad string) []string {
	aufruf := fmt.Sprintf(`"%s" -automatik -hintergrund -ini "%s"`, programm, iniPfad)
	return []string{"/Create", "/F", "/TN", aufgabeName, "/SC", "MINUTE", "/MO", "30", "/TR", aufruf}
}

func schtasks(argumente ...string) error {
	b := exec.Command("schtasks", argumente...)
	ohneFenster(b)
	if ausgabe, err := b.CombinedOutput(); err != nil {
		return fmt.Errorf("schtasks %s: %v (%s)", argumente[0], err, strings.TrimSpace(string(ausgabe)))
	}
	return nil
}

func aufgabeDa() bool {
	return schtasks("/Query", "/TN", aufgabeName) == nil
}

func aufgabeSchalten(an bool, iniPfad string, e kern.Einstellungen) error {
	if !an {
		if !aufgabeDa() {
			return nil
		}
		return schtasks("/Delete", "/F", "/TN", aufgabeName)
	}
	if len(e.QuellOrdner) == 0 {
		return Hinweis("fuer den Zeitplan fehlt der Ordner (Automatik-Ordner eintragen)")
	}
	programm, err := os.Executable()
	if err != nil {
		return fmt.Errorf("eigener Programmpfad nicht ermittelbar: %w", err)
	}
	iniAbsolut, err := filepath.Abs(iniPfad)
	if err != nil {
		return err
	}
	return schtasks(aufgabeArgumente(programm, iniAbsolut)...)
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package papierkorb

// Der Papierkorb nach freedesktop.org (Trash specification 1.0), wie ihn
// Thunar, Nautilus, Dolphin und der Desktop zeigen: die Datei nach
// Trash/files, daneben Trash/info/NAME.trashinfo mit Herkunft und Zeit.
// Nur auf derselben Platte wie der Papierkorb des Benutzers: sonst müsste
// ein ganzer Film kopiert werden (ein Cloud-Laufwerk hat ohnehin seinen
// eigenen Papierkorb).

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// jetzt ist für die Tests austauschbar.
var jetzt = time.Now

func wegwerfen(pfad string) error {
	abs, err := filepath.Abs(pfad)
	if err != nil {
		return err
	}
	korb, err := benutzerKorb()
	if err != nil {
		return ErrKeiner
	}
	if !selbesGeraet(abs, filepath.Dir(korb)) {
		return ErrKeiner
	}
	dateien, infos := filepath.Join(korb, "files"), filepath.Join(korb, "info")
	for _, ordner := range []string{dateien, infos} {
		if err := os.MkdirAll(ordner, 0o700); err != nil {
			return ErrKeiner
		}
	}
	if !selbesGeraet(abs, dateien) {
		return ErrKeiner
	}

	inhalt := "[Trash Info]\nPath=" + pfadKodieren(abs) +
		"\nDeletionDate=" + jetzt().Format("2006-01-02T15:04:05") + "\n"
	name := filepath.Base(abs)
	for n := 1; n <= 1000; n++ {
		ziel := name
		if n > 1 {
			erw := filepath.Ext(name)
			ziel = strings.TrimSuffix(name, erw) + "." + strconv.Itoa(n) + erw
		}
		infoPfad := filepath.Join(infos, ziel+".trashinfo")
		// Die Info zuerst und exklusiv: so ist der Name belegt, bevor die
		// Datei kommt (die Spezifikation verlangt diese Reihenfolge).
		f, err := os.OpenFile(infoPfad, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return ErrKeiner
		}
		_, schreibFehler := f.WriteString(inhalt)
		if err := errors.Join(schreibFehler, f.Close()); err != nil {
			_ = os.Remove(infoPfad)
			return ErrKeiner
		}
		zielPfad := filepath.Join(dateien, ziel)
		if _, err := os.Lstat(zielPfad); err == nil {
			_ = os.Remove(infoPfad) // ein verwaister Eintrag: nächster Name
			continue
		}
		if err := os.Rename(abs, zielPfad); err != nil {
			_ = os.Remove(infoPfad)
			return fmt.Errorf("in den Papierkorb legen: %w", err)
		}
		return nil
	}
	return ErrKeiner
}

// benutzerKorb ist $XDG_DATA_HOME/Trash, sonst ~/.local/share/Trash.
func benutzerKorb() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return filepath.Join(d, "Trash"), nil
	}
	heim, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(heim, ".local", "share", "Trash"), nil
}

// selbesGeraet: liegen Datei und Ordner auf derselben Platte? Fehlt der
// Ordner noch, zählt der nächste, den es gibt.
func selbesGeraet(datei, ordner string) bool {
	var a, b syscall.Stat_t
	if syscall.Stat(datei, &a) != nil {
		return false
	}
	for {
		if syscall.Stat(ordner, &b) == nil {
			return a.Dev == b.Dev
		}
		oben := filepath.Dir(ordner)
		if oben == ordner {
			return false
		}
		ordner = oben
	}
}

// pfadKodieren schreibt den Pfad, wie die Spezifikation es will: jedes
// Stück URL-kodiert, die Schrägstriche bleiben.
func pfadKodieren(abs string) string {
	teile := strings.Split(abs, "/")
	for i, t := range teile {
		teile[i] = url.PathEscape(t)
	}
	return strings.Join(teile, "/")
}

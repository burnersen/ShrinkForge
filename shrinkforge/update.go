// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Das Update auf Klick (seit 1.1.0) für die Oberfläche: fragen, holen,
// tauschen, neu starten, zurückholen. Die Arbeit macht das Paket
// aktualisierung; hier stehen nur die Wege dieses Programms.

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/aktualisierung"
	"github.com/burnersen/ShrinkForge/shrinkforge/oberflaeche"
)

// releasesAdresse: ein Test setzt hier seinen eigenen Server ein.
var releasesAdresse = aktualisierung.Releases

func updateClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Minute}
}

// eigeneDatei ist der Pfad dieses Programms, einmal ermittelt (ein Test
// setzt eine eigene ein). Einmal, weil unter Linux os.Executable nach dem
// Tausch die Sicherung .bak nennt: es folgt der laufenden Datei.
var eigeneDatei = sync.OnceValues(func() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if echt, err := filepath.EvalSymlinks(exe); err == nil {
		exe = echt
	}
	return filepath.Abs(exe)
})

func (p *programmAnbindung) Neuigkeit(ctx context.Context) (oberflaeche.Neuigkeit, error) {
	n := oberflaeche.Neuigkeit{Aktuell: appVersion}
	exe, err := eigeneDatei()
	if err != nil {
		return n, err
	}
	n.Zurueck = aktualisierung.HasBackup(exe)
	ctx, fertig := context.WithTimeout(ctx, 30*time.Second)
	defer fertig()
	rel, err := aktualisierung.Newest(ctx, updateClient(), releasesAdresse)
	if err != nil {
		return n, err
	}
	n.Neueste = rel.Version()
	n.Neu = aktualisierung.Decide(appVersion, rel.Tag) == aktualisierung.Available
	if aktualisierung.AssetName(runtime.GOOS, runtime.GOARCH) == "" {
		n.Neu, n.Hinweis = false, "für diesen Rechner gibt es keine Fassung zum Laden"
	} else if !aktualisierung.Writable(exe) {
		n.Neu, n.Hinweis = false, "das Programm darf seine eigene Datei nicht ersetzen ("+filepath.Dir(exe)+")"
	}
	return n, nil
}

func (p *programmAnbindung) Aktualisieren(ctx context.Context, melde func(float64)) error {
	exe, err := eigeneDatei()
	if err != nil {
		return err
	}
	asset := aktualisierung.AssetName(runtime.GOOS, runtime.GOARCH)
	if asset == "" {
		return errors.New("für diesen Rechner gibt es keine Fassung zum Laden")
	}
	rel, err := aktualisierung.Newest(ctx, updateClient(), releasesAdresse)
	if err != nil {
		return err
	}
	if aktualisierung.Decide(appVersion, rel.Tag) != aktualisierung.Available {
		return errors.New("das ist schon die neueste Fassung")
	}
	neu, err := aktualisierung.Fetch(ctx, updateClient(), rel, asset, exe, func(geholt, gesamt int64) {
		if gesamt > 0 {
			melde(float64(geholt) / float64(gesamt))
		}
	})
	if err != nil {
		return err
	}
	if err := aktualisierung.Swap(exe, neu); err != nil {
		return err
	}
	symboleAuffrischen(exe)
	return nil
}

func (p *programmAnbindung) Zurueckholen() error {
	exe, err := eigeneDatei()
	if err != nil {
		return err
	}
	if err := aktualisierung.Restore(exe); err != nil {
		return err
	}
	symboleAuffrischen(exe)
	return nil
}

// Neustart startet die (neue) Datei als eigene Oberfläche. Sie wartet, bis
// dieser Prozess weg ist, und öffnet keinen Browser: die offene Seite lädt
// sich selbst neu.
func (p *programmAnbindung) Neustart() error {
	exe, err := eigeneDatei()
	if err != nil {
		return err
	}
	b := exec.Command(exe, "-oberflaeche", "-nach", strconv.Itoa(os.Getpid()), "-ini", p.iniPfad)
	abkoppeln(b)
	if err := b.Start(); err != nil {
		return err
	}
	return b.Process.Release()
}

// symboleAuffrischen: unter Linux schreibt die neue Fassung ihre Symbole
// selbst, wenn es sie schon gibt (sie können sich geändert haben).
func symboleAuffrischen(exe string) {
	if runtime.GOOS != "linux" {
		return
	}
	heim, err := os.UserHomeDir()
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join(heim, ".local", "share", "applications", "shrinkforge-ziehen.desktop")); err != nil {
		return
	}
	b := exec.Command(exe, "-starter")
	_ = b.Run() // ohne Symbole geht alles weiter, nur das Neue fehlt
}

// nachAltemWarten: der Neustart nach einem Update wartet auf den alten
// Prozess, bevor er den Port nimmt.
func nachAltemWarten(pid int) error {
	if pid <= 0 {
		return nil
	}
	return aktualisierung.WaitForExit(pid, 30*time.Second)
}

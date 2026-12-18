// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

import (
	"os/exec"
	"runtime"
	"syscall"
)

// konsoleVorbereiten: unter Linux gibt es nichts vorzubereiten.
func konsoleVorbereiten() (keineKonsole bool) { return false }

func fehlerFenster(titel, text string) {}

func ohneFenster(b *exec.Cmd) {}

// seiteOeffnen öffnet die Adresse: als App (seit 1.4.0) im eigenen Fenster
// eines Chromium-Browsers, wenn einer da ist; sonst mit xdg-open im
// Standardbrowser. Ohne Schreibtisch (Server über SSH) geht beides nicht;
// dann steht die Adresse auf dem Bildschirm.
func seiteOeffnen(adresse string, alsApp bool) error {
	if alsApp && runtime.GOOS != "darwin" {
		for _, name := range []string{"microsoft-edge", "google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
			pfad, err := exec.LookPath(name)
			if err != nil {
				continue
			}
			b := exec.Command(pfad, "--app="+adresse)
			b.Env = sitzungsUmgebung()
			if err := b.Start(); err == nil {
				go b.Wait() // der Browser lebt für sich
				return nil
			}
		}
	}
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	b := exec.Command(name, adresse)
	b.Env = sitzungsUmgebung()
	if err := b.Start(); err != nil {
		return err
	}
	go b.Wait() // der Browser lebt für sich
	return nil
}

// abkoppeln: der Neustart lebt in einer eigenen Sitzung weiter, wenn dieser
// Prozess endet.
func abkoppeln(b *exec.Cmd) {
	b.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

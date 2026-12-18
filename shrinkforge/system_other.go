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

// seiteOeffnen öffnet die Adresse mit xdg-open. Ohne Schreibtisch (Server
// über SSH) geht das nicht; dann steht die Adresse auf dem Bildschirm.
func seiteOeffnen(adresse string) error {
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

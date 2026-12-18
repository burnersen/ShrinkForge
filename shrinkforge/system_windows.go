// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package main

// Windows (seit 1.0.0): Das Programm ist ein Windows-Programm ohne eigenes
// Konsolenfenster (-H windowsgui). Doppelklick öffnet die Oberfläche;
// aus einer Konsole aufgerufen schreibt es in diese Konsole; ohne Konsole
// zeigt ein Fehler ein Meldungsfenster. Gleicher Weg wie CryptBridge-v2.

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	user32               = syscall.NewLazyDLL("user32.dll")
	procAttachConsole    = kernel32.NewProc("AttachConsole")
	procGetConsoleWindow = kernel32.NewProc("GetConsoleWindow")
	procMessageBox       = user32.NewProc("MessageBoxW")
	procDiskFree         = kernel32.NewProc("GetDiskFreeSpaceExW")
)

const createNoWindow = 0x08000000

// konsoleVorbereiten sucht, wohin die Ausgabe geht. keineKonsole: niemand
// liest sie (Doppelklick, Zeitplan).
func konsoleVorbereiten() (keineKonsole bool) {
	if w, _, _ := procGetConsoleWindow.Call(); w != 0 {
		return false // ein Build ohne -H windowsgui
	}
	// Von der Oberfläche gestartet (-json): die Ausgabe ist eine Röhre.
	if st, err := os.Stdout.Stat(); err == nil && st.Mode()&os.ModeNamedPipe != 0 {
		return false
	}
	const attachParentProcess = ^uintptr(0) // (DWORD)-1
	if r, _, _ := procAttachConsole.Call(attachParentProcess); r != 0 {
		if con, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout, os.Stderr = con, con
			return false
		}
	}
	return true
}

// fehlerFenster zeigt text in einem Meldungsfenster.
func fehlerFenster(titel, text string) {
	t, err1 := syscall.UTF16PtrFromString(text)
	c, err2 := syscall.UTF16PtrFromString(titel)
	if err1 != nil || err2 != nil {
		return
	}
	const mbIconError = 0x10
	procMessageBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), mbIconError)
}

// ohneFenster: ein Kind (ffmpeg -filters) bekäme sonst ein Konsolenfenster.
func ohneFenster(b *exec.Cmd) {
	b.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

// seiteOeffnen öffnet die Adresse: als App (seit 1.4.0) im eigenen Fenster
// von Edge oder Chrome, ohne Adressleiste und mit dem Symbol von
// ShrinkForge in der Taskleiste; sonst, oder wenn keiner von beiden da ist,
// im Standardbrowser.
func seiteOeffnen(adresse string, alsApp bool) error {
	if alsApp {
		if browser := appBrowser(); browser != "" {
			b := exec.Command(browser, "--app="+adresse)
			if err := b.Start(); err == nil {
				go b.Wait() // der Browser lebt für sich
				return nil
			}
		}
	}
	b := exec.Command("rundll32", "url.dll,FileProtocolHandler", adresse)
	ohneFenster(b)
	if err := b.Start(); err != nil {
		return err
	}
	go b.Wait() // der Browser lebt für sich
	return nil
}

// appBrowser sucht Edge (gehört zu Windows) und sonst Chrome.
func appBrowser() string {
	orte := []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")}
	for _, programm := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
		for _, ort := range orte {
			if ort == "" {
				continue
			}
			pfad := filepath.Join(ort, programm)
			if info, err := os.Stat(pfad); err == nil && !info.IsDir() {
				return pfad
			}
		}
	}
	return ""
}

// FreierPlatzBytes fragt Windows nach dem freien Platz für diesen Benutzer.
func FreierPlatzBytes(pfad string) (int64, error) {
	p, err := syscall.UTF16PtrFromString(pfad)
	if err != nil {
		return 0, err
	}
	var frei, gesamt, ganzFrei uint64
	r, _, err := procDiskFree.Call(uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&frei)), uintptr(unsafe.Pointer(&gesamt)), uintptr(unsafe.Pointer(&ganzFrei)))
	if r == 0 {
		return 0, err
	}
	return int64(frei), nil
}

// abkoppeln: der Neustart lebt ohne Konsole und eigene Prozessgruppe weiter.
func abkoppeln(b *exec.Cmd) {
	const detachedProcess, newProcessGroup = 0x00000008, 0x00000200
	b.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: detachedProcess | newProcessGroup}
}

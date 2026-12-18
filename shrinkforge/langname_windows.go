// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package main

// Kurznamen (seit 1.2.0, aus NVENCForge getLongPathName): Windows reicht
// beim Ziehen auf die exe manchmal alte 8.3-Namen weiter (FILMNA~1.MKV).
// Daraus würde der Name des Ergebnisses gebaut; darum wird jeder solche Pfad
// erst in seinen echten, langen Namen verwandelt. Über 260 Zeichen und
// UNC-Pfade gehen mit \\?\ (wie in NVENCForge).

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	procGetLongPathName  = kernel32.NewProc("GetLongPathNameW")
	procGetShortPathName = kernel32.NewProc("GetShortPathNameW")
)

// langerPfad gibt den Pfad mit langen Namen zurück; geht das nicht, den
// Pfad unverändert.
func langerPfad(pfad string) string {
	if !strings.Contains(pfad, "~") {
		return pfad // ohne Tilde kein Kurzname
	}
	abs, err := filepath.Abs(pfad)
	if err != nil {
		return pfad
	}
	const vor, unc = `\\?\`, `\\?\UNC\`
	frage := abs
	switch {
	case strings.HasPrefix(abs, vor):
	case strings.HasPrefix(abs, `\\`):
		frage = unc + strings.TrimPrefix(abs, `\\`)
	default:
		frage = vor + abs
	}
	aus := pfadAbfrage(procGetLongPathName, frage)
	if aus == "" {
		return pfad
	}
	switch {
	case strings.HasPrefix(abs, vor):
	case strings.HasPrefix(aus, unc):
		aus = `\\` + strings.TrimPrefix(aus, unc)
	default:
		aus = strings.TrimPrefix(aus, vor)
	}
	return aus
}

// pfadAbfrage ruft GetLongPathNameW oder GetShortPathNameW; "" bei Fehler.
func pfadAbfrage(proc *syscall.LazyProc, pfad string) string {
	p, err := syscall.UTF16PtrFromString(pfad)
	if err != nil {
		return ""
	}
	n, _, _ := proc.Call(uintptr(unsafe.Pointer(p)), 0, 0)
	if n == 0 {
		return ""
	}
	puffer := make([]uint16, n)
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&puffer[0])), n)
	if r == 0 || r >= n {
		return ""
	}
	return syscall.UTF16ToString(puffer[:r])
}

// kurzerPfad (nur für den Test): der 8.3-Name, "" wenn das Laufwerk keine
// Kurznamen führt.
func kurzerPfad(pfad string) string { return pfadAbfrage(procGetShortPathName, pfad) }

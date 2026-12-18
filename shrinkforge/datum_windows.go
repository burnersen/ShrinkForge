// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package main

import (
	"os"
	"syscall"
)

// erstelldatumUebernehmen setzt das Erstelldatum von ziel auf das der Quelle
// (os.Chtimes kennt nur Zugriff und Änderung).
func erstelldatumUebernehmen(quelle os.FileInfo, ziel string) error {
	daten, ok := quelle.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return nil
	}
	p, err := syscall.UTF16PtrFromString(langerZugriff(ziel))
	if err != nil {
		return err
	}
	const fileWriteAttributes = 0x00000100
	h, err := syscall.CreateFile(p, fileWriteAttributes,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(h)
	return syscall.SetFileTime(h, &daten.CreationTime, nil, nil)
}

// langerZugriff: ein Pfad über 240 Zeichen bekommt \\?\ (CreateFile kennt
// sonst nur 260 Zeichen; Go macht das für os.* selbst).
func langerZugriff(pfad string) string {
	if len(pfad) <= 240 || len(pfad) >= 4 && pfad[:4] == `\\?\` {
		return pfad
	}
	if len(pfad) >= 2 && pfad[:2] == `\\` {
		return `\\?\UNC\` + pfad[2:]
	}
	return `\\?\` + pfad
}

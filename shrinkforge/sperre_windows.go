// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package main

// Die Sperre unter Windows (seit 1.0.0): eine Datei, die ohne Teilen
// geöffnet ist (Freigabemodus 0). Solange der Griff offen ist, bekommt kein
// anderer Prozess sie auf; endet der Prozess, auch durch einen Absturz,
// schliesst Windows den Griff und die Sperre ist frei. Gleiche Regeln wie
// sperre_linux.go: der Zeitplan wartet nie, ein Fenster schon, und meldet
// sich mit der Vorfahrt-Datei an.

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"time"
)

const errorSharingViolation syscall.Errno = 32

const sperreNachfragenAlle = 2 * time.Second

// exklusivOeffnen öffnet pfad ohne Teilen; belegt sagt, dass ein anderer
// Prozess ihn offen hat.
func exklusivOeffnen(pfad string) (griff syscall.Handle, belegt bool, err error) {
	name, err := syscall.UTF16PtrFromString(pfad)
	if err != nil {
		return 0, false, err
	}
	griff, err = syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err == nil {
		return griff, false, nil
	}
	if errors.Is(err, errorSharingViolation) {
		return 0, true, nil
	}
	return 0, false, fmt.Errorf("Sperrdatei %s nicht nutzbar: %w", pfad, err)
}

func SperreVersuchen(pfad string) (freigeben func(), frei bool, err error) {
	griff, belegt, err := exklusivOeffnen(pfad)
	if err != nil || belegt {
		return nil, false, err
	}
	return func() { syscall.CloseHandle(griff) }, true, nil
}

func SperreHolen(ctx context.Context, pfad string, beimWarten func()) (func(), error) {
	gewartet := false
	for {
		freigeben, frei, err := SperreVersuchen(pfad)
		if err != nil {
			return nil, err
		}
		if frei {
			return freigeben, nil
		}
		if !gewartet {
			gewartet = true
			beimWarten()
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(sperreNachfragenAlle):
		}
	}
}

// VorfahrtAnmelden hält die Vorfahrt-Datei offen, solange das Fenster wartet.
func VorfahrtAnmelden(pfad string) (abmelden func()) {
	griff, belegt, err := exklusivOeffnen(pfad)
	if err != nil || belegt {
		return func() {} // ein anderes Fenster hat sie schon angemeldet
	}
	return func() {
		syscall.CloseHandle(griff)
		name, err := syscall.UTF16PtrFromString(pfad)
		if err == nil {
			syscall.DeleteFile(name)
		}
	}
}

// VorfahrtGewuenscht: die Datei ist von einem lebenden Prozess belegt.
func VorfahrtGewuenscht(pfad string) bool {
	name, err := syscall.UTF16PtrFromString(pfad)
	if err != nil {
		return false
	}
	griff, err := syscall.CreateFile(name, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err == nil {
		syscall.CloseHandle(griff) // liegengeblieben, niemand wartet
		return false
	}
	return errors.Is(err, errorSharingViolation)
}

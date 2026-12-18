// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !linux && !windows

package main

// Das Programm läuft im Betrieb unter Linux und Windows. Diese Fassung
// gibt es nur, damit sich der Quelltext auf dem Entwicklungsrechner
// übersetzen und prüfen lässt.
//
// Sie meldet bewusst einen sehr grossen Wert statt eines Fehlers: der
// Platzwächter soll beim Prüfen nicht im Weg stehen. Auf dem Zielsystem
// greift immer die Linux-Fassung.
func FreierPlatzBytes(pfad string) (int64, error) {
	const reichlich = 1 << 50 // 1 PB
	return reichlich, nil
}

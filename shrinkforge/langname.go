// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// langeArgumente: die Pfade der Befehlszeile mit langen Namen (siehe
// langerPfad).
func langeArgumente(args []string) []string {
	aus := make([]string, len(args))
	for i, a := range args {
		aus[i] = langerPfad(a)
	}
	return aus
}

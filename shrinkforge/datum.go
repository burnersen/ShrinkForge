// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"time"
)

// datumUebernehmen (seit 1.2.0, aus NVENCForge copyTimestamps): das Ergebnis
// bekommt das Änderungsdatum des Originals (unter Windows auch das
// Erstelldatum), damit eine Sammlung nach Datum sortiert bleibt, wie sie war.
// Klappt das nicht, bleibt das Ergebnis trotzdem: es ist nur ein Datum.
func datumUebernehmen(quelle, ziel string) error {
	z, err := os.Stat(quelle)
	if err != nil {
		return err
	}
	if err := os.Chtimes(ziel, time.Now(), z.ModTime()); err != nil {
		return err
	}
	return erstelldatumUebernehmen(z, ziel)
}

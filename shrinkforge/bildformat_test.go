// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"testing"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

func TestMaxAufloesungLesen(t *testing.T) {
	for _, wert := range []string{"0", "720", "1080", "1440", "2160"} {
		var e kern.Einstellungen
		if err := maxAufloesungLesen(&e, wert); err != nil || e.MaxAufloesung == 0 && wert != "0" {
			t.Errorf("%s muss gehen: %v (%d)", wert, err, e.MaxAufloesung)
		}
	}
	for _, wert := range []string{"1800", "-1", "1080p", ""} {
		var e kern.Einstellungen
		if err := maxAufloesungLesen(&e, wert); err == nil {
			t.Errorf("%q muss abgelehnt werden", wert)
		}
	}
	if standardWerte().MaxAufloesung != 0 {
		t.Error("ab Werk muss maxAufloesung aus sein")
	}
}

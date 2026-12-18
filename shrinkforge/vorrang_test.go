// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"strings"
	"testing"
)

func TestZeitplanDienstGibtVorrang(t *testing.T) {
	dienst := zeitplanDienst("/home/x/shrinkforge/shrinkforge", "/home/x/shrinkforge/shrinkforge.ini")
	for _, zeile := range []string{"Nice=19\n", "CPUSchedulingPolicy=idle\n", "IOSchedulingClass=idle\n"} {
		if !strings.Contains(dienst, zeile) {
			t.Errorf("Dienst ohne %q:\n%s", zeile, dienst)
		}
	}
}

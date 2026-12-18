// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"strings"
	"testing"
)

func TestZeitplanDienstGibtVorrang(t *testing.T) {
	dienst := zeitplanDienst("/home/x/cloudforge/cloudforge", "/home/x/cloudforge/cloudforge.ini")
	for _, zeile := range []string{"Nice=19\n", "CPUSchedulingPolicy=idle\n", "IOSchedulingClass=idle\n"} {
		if !strings.Contains(dienst, zeile) {
			t.Errorf("Dienst ohne %q:\n%s", zeile, dienst)
		}
	}
}

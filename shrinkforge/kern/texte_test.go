// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import "testing"

func TestGroesseText(t *testing.T) {
	if g := GroesseText(1946892133); g != "1,81 GB" {
		t.Errorf("1,81 GB erwartet, bekommen %q", g)
	}
	if g := GroesseText(54 * 1024 * 1024); g != "54 MB" {
		t.Errorf("54 MB erwartet, bekommen %q", g)
	}
}

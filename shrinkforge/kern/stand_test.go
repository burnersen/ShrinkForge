// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"testing"
	"time"
)

func TestRestzeitSchaetzen(t *testing.T) {
	// Nach 10 Minuten bei 25 % bleiben noch 30 Minuten.
	if rest := RestzeitSchaetzen(10*time.Minute, 0.25); rest != 30*time.Minute {
		t.Errorf("30 Minuten erwartet, bekommen %v", rest)
	}
	// Ganz am Anfang wäre jede Zahl geraten — dann lieber keine.
	if rest := RestzeitSchaetzen(time.Minute, 0.005); rest != 0 {
		t.Errorf("unter 1 %% soll keine Restzeit geschaetzt werden, bekommen %v", rest)
	}
	if rest := RestzeitSchaetzen(time.Hour, 1); rest != 0 {
		t.Errorf("bei 100 %% ist nichts mehr uebrig, bekommen %v", rest)
	}
}

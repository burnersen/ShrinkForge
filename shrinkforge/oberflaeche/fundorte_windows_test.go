// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

import (
	"context"
	"testing"
	"time"
)

// TestSystemFundorteWindows: das PowerShell-Skript läuft und nennt
// wenigstens den Desktop (ohne offenes Explorer-Fenster keine Auswahl).
func TestSystemFundorteWindows(t *testing.T) {
	ctx, fertig := context.WithTimeout(context.Background(), 60*time.Second)
	defer fertig()
	f := systemFundorte(ctx)
	if len(f.Ordner) == 0 {
		t.Fatalf("keine Ordner: %+v", f)
	}
	t.Logf("Fundorte: %+v", f)
}

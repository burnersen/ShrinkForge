// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/burnersen/ShrinkForge/shrinkforge/aktualisierung"
)

// TestAktualisierenUndZurueck: neueste Fassung erkennen, holen, prüfen,
// tauschen, und wieder zurück, an einem Schein-Release.
func TestAktualisierenUndZurueck(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	asset := aktualisierung.AssetName(runtime.GOOS, runtime.GOARCH)
	if asset == "" {
		t.Skip("keine Fassung für diesen Rechner")
	}
	neu := "#!/bin/sh\necho ShrinkForge 99.0.0\n"
	summe := sha256.Sum256([]byte(neu))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest/download/SHA256SUMS.txt":
			http.Redirect(w, r, "/download/v99.0.0/SHA256SUMS.txt", http.StatusFound)
		case "/download/v99.0.0/SHA256SUMS.txt":
			w.Write([]byte(hex.EncodeToString(summe[:]) + "  " + asset + "\n"))
		case "/download/v99.0.0/" + asset:
			w.Write([]byte(neu))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	exe := filepath.Join(t.TempDir(), "shrinkforge")
	os.WriteFile(exe, []byte("alt"), 0o755)
	alteAdresse, alteDatei := releasesAdresse, eigeneDatei
	releasesAdresse, eigeneDatei = server.URL, func() (string, error) { return exe, nil }
	defer func() { releasesAdresse, eigeneDatei = alteAdresse, alteDatei }()

	p := testAnbindung(t)
	n, err := p.Neuigkeit(context.Background())
	if err != nil || !n.Neu || n.Neueste != "99.0.0" || n.Zurueck {
		t.Fatalf("Neuigkeit %+v %v", n, err)
	}
	var anteil float64
	if err := p.Aktualisieren(context.Background(), func(a float64) { anteil = a }); err != nil {
		t.Fatal(err)
	}
	if inhalt, _ := os.ReadFile(exe); string(inhalt) != neu || anteil != 1 {
		t.Fatalf("nicht getauscht: %q, Anteil %v", inhalt, anteil)
	}
	if n, _ := p.Neuigkeit(context.Background()); !n.Zurueck {
		t.Error("vorige Fassung nicht gemeldet")
	}
	if err := p.Zurueckholen(); err != nil {
		t.Fatal(err)
	}
	if inhalt, _ := os.ReadFile(exe); string(inhalt) != "alt" {
		t.Errorf("nicht zurück: %q", inhalt)
	}
	if inhalt, _ := os.ReadFile(exe + ".bak"); !strings.Contains(string(inhalt), "99.0.0") {
		t.Errorf("die neue Fassung liegt nicht als .bak bereit: %q", inhalt)
	}
}

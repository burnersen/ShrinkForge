// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

func TestContainerZiel(t *testing.T) {
	faelle := []struct{ aktuell, wunsch, erwartet string }{
		{kern.ContainerMKV, "umschalten", kern.ContainerMP4},
		{kern.ContainerMP4, "umschalten", kern.ContainerMKV},
		{kern.ContainerMKV, "MP4", kern.ContainerMP4},
		{kern.ContainerMP4, " mkv ", kern.ContainerMKV},
		{kern.ContainerMP4, "mp4", kern.ContainerMP4},
	}
	for _, f := range faelle {
		if neu, err := containerZiel(f.aktuell, f.wunsch); err != nil || neu != f.erwartet {
			t.Errorf("%s + %q: bekommen %q (%v), erwartet %q", f.aktuell, f.wunsch, neu, err, f.erwartet)
		}
	}
	if _, err := containerZiel(kern.ContainerMKV, "avi"); err == nil {
		t.Error("ein unbekannter Wunsch muss abgelehnt werden")
	}
}

// Das Symbol schaltet hin und her, und die INI behält es über den nächsten Start.
func TestContainerSchaltenSchreibtDieINI(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "shrinkforge.ini")
	e, _, err := EinstellungenLaden(pfad) // legt die Werksform an
	if err != nil {
		t.Fatal(err)
	}
	if e.Container != kern.ContainerMP4 {
		t.Fatalf("ab Werk %q, erwartet mp4", e.Container)
	}
	for _, erwartet := range []string{kern.ContainerMKV, kern.ContainerMP4, kern.ContainerMKV} {
		if err := ContainerSchalten(pfad, e, containerUmschalten); err != nil {
			t.Fatal(err)
		}
		if e, _, err = EinstellungenLaden(pfad); err != nil {
			t.Fatal(err)
		}
		if e.Container != erwartet {
			t.Errorf("nach dem Umschalten %q, erwartet %q", e.Container, erwartet)
		}
	}
}

func TestContainerLesen(t *testing.T) {
	e := standardWerte()
	if _, err := iniWerteLesen("container=MP4\n", &e); err != nil || e.Container != kern.ContainerMP4 {
		t.Errorf("MP4: %q (%v)", e.Container, err)
	}
	if _, err := iniWerteLesen("container=avi\n", &e); err == nil {
		t.Error("ein Tippfehler muss auffallen, statt still MKV zu bedeuten")
	}
}

func TestVorhandenesErgebnisFindetMP4(t *testing.T) {
	wurzel := t.TempDir()
	e := standardWerte()
	ausgabe := filepath.Join(wurzel, e.AusgabeOrdnerName)
	if err := os.MkdirAll(ausgabe, 0o755); err != nil {
		t.Fatal(err)
	}
	ergebnis := filepath.Join(ausgabe, "film.h265.mp4")
	if err := os.WriteFile(ergebnis, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Auch mit container=mkv: ein MP4-Ergebnis von früher zählt.
	if got := VorhandenesErgebnis(filepath.Join(wurzel, "film.mkv"), e); got != ergebnis {
		t.Errorf("bekommen %q, erwartet %q", got, ergebnis)
	}
	if got := ZielPfadFuer(filepath.Join(wurzel, "film.mkv"), kern.EndungMP4, e); got != ergebnis {
		t.Errorf("Zielpfad %q, erwartet %q", got, ergebnis)
	}
}

func TestStarterListeHatUmschalter(t *testing.T) {
	liste := starterListe("/home/x/shrinkforge/shrinkforge-fenster.sh")
	if len(liste) != 5 {
		t.Fatalf("%d Starter, erwartet 5", len(liste))
	}
	umschalter := liste[3]
	if umschalter.name != "shrinkforge-container.desktop" ||
		!strings.Contains(umschalter.inhalt, "shrinkforge-fenster.sh -ausgabe\n") ||
		!strings.Contains(umschalter.inhalt, "Terminal=true") {
		t.Errorf("Umschalt-Symbol falsch: %s\n%s", umschalter.name, umschalter.inhalt)
	}
}

func TestEinstellungenTextNenntContainer(t *testing.T) {
	e := standardWerte()
	e.Container = kern.ContainerMKV
	if text := einstellungenText(e); !strings.HasSuffix(text, "Ergebnis als MKV") {
		t.Errorf("MKV fehlt: %s", text)
	}
	e.Container = kern.ContainerMP4
	if text := einstellungenText(e); !strings.HasSuffix(text, "Ergebnis als MP4") {
		t.Errorf("MP4 fehlt: %s", text)
	}
}

// TestOberflaecheHatEigenesSymbol (seit 1.4.0): der Starter der Oberfläche
// zeigt das Symbol neben dem Programm, und das eingebettete ist ein PNG.
func TestOberflaecheHatEigenesSymbol(t *testing.T) {
	gefunden := false
	for _, s := range starterListe("/home/x/shrinkforge/shrinkforge-fenster.sh") {
		if s.name == "shrinkforge-oberflaeche.desktop" {
			gefunden = true
			// Unter Windows baut filepath die Pfade mit Rückstrich (Starter gibt es nur unter Linux).
			if !strings.Contains(s.inhalt, "\nIcon="+filepath.Join("/home/x/shrinkforge", "shrinkforge.png")+"\n") {
				t.Errorf("Symbol fehlt:\n%s", s.inhalt)
			}
		}
	}
	if !gefunden {
		t.Fatal("kein Starter der Oberfläche")
	}
	if len(programmSymbol) < 1000 || string(programmSymbol[1:4]) != "PNG" {
		t.Errorf("eingebettetes Symbol ist kein PNG (%d Bytes)", len(programmSymbol))
	}
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build linux

package kern

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestAutogroupNice(t *testing.T) {
	faelle := map[string]struct {
		wert int
		ok   bool
	}{
		"/autogroup-7 nice 0\n":  {0, true},
		"/autogroup-12 nice 19":  {19, true},
		"/autogroup-3 nice -5\n": {-5, true},
		"":                       {0, false},
		"/autogroup-7 nett 0":    {0, false},
	}
	for inhalt, f := range faelle {
		if wert, ok := autogroupNice(inhalt); wert != f.wert || ok != f.ok {
			t.Errorf("%q: %d/%v erwartet, bekommen %d/%v", inhalt, f.wert, f.ok, wert, ok)
		}
	}
}

// Zurückstellen und Zurückholen am echten Kernel, wenn er Autogroups hat.
func TestSitzungZurueckstellen(t *testing.T) {
	inhalt, err := os.ReadFile(autogroupDatei)
	if err != nil {
		t.Skip("keine Autogroups")
	}
	vorher, ok := autogroupNice(string(inhalt))
	if !ok || vorher >= niedrigsterVorrang {
		t.Skip("Sitzung steht schon ganz hinten")
	}
	zurueck := SitzungZurueckstellen()
	inhalt, _ = os.ReadFile(autogroupDatei)
	if wert, _ := autogroupNice(string(inhalt)); wert != niedrigsterVorrang {
		t.Errorf("nach dem Zurueckstellen nice %d, erwartet %d", wert, niedrigsterVorrang)
	}
	zurueck()
	inhalt, _ = os.ReadFile(autogroupDatei)
	if wert, _ := autogroupNice(string(inhalt)); wert == vorher {
		return
	}
	t.Errorf("vorheriger Wert %d nicht wiederhergestellt: %s", vorher, inhalt)
}

// EigeneSitzung: das Programm läuft in einer neuen Sitzung mit
// zurückgestellter Autogroup, Argumente und Exit-Code bleiben unverändert.
func TestEigeneSitzung(t *testing.T) {
	if _, err := os.Stat(autogroupDatei); err != nil {
		t.Skip("keine Autogroups")
	}
	b := exec.Command("cat", autogroupDatei, "/proc/self/stat")
	EigeneSitzung(b)
	if b.SysProcAttr == nil || !b.SysProcAttr.Setsid {
		t.Fatal("keine eigene Sitzung")
	}
	ausgabe, err := b.Output()
	if err != nil {
		t.Fatal(err)
	}
	zeilen := strings.SplitN(string(ausgabe), "\n", 2)
	if wert, ok := autogroupNice(zeilen[0]); !ok || wert != niedrigsterVorrang {
		t.Errorf("Autogroup %q, erwartet nice %d", zeilen[0], niedrigsterVorrang)
	}
	eigene, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		t.Fatal(err)
	}
	if sitzung(t, zeilen[1]) == sitzung(t, string(eigene)) {
		t.Error("das Kind läuft in derselben Sitzung")
	}

	b = exec.Command("printf", "%s|", "a b", `c"$d`)
	EigeneSitzung(b)
	if ausgabe, err := b.Output(); err != nil || string(ausgabe) != `a b|c"$d|` {
		t.Errorf("Argumente verändert: %q (%v)", ausgabe, err)
	}
	b = exec.Command("sh", "-c", "exit 3")
	EigeneSitzung(b)
	var ende *exec.ExitError
	if err := b.Run(); !errors.As(err, &ende) || ende.ExitCode() != 3 {
		t.Errorf("Exit-Code 3 erwartet, bekommen %v", err)
	}
}

// sitzung liest die Sitzungsnummer aus /proc/PID/stat (sechstes Feld).
func sitzung(t *testing.T, stat string) string {
	t.Helper()
	nachName := stat[strings.LastIndex(stat, ")")+1:]
	felder := strings.Fields(nachName)
	if len(felder) < 4 {
		t.Fatalf("stat unlesbar: %q", stat)
	}
	return felder[3]
}

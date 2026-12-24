// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var mitSeite = map[string]string{"Cookie": cookieName + "=" + testSchluessel, "X-ShrinkForge": "1"}

func TestSystemBilanzProfile(t *testing.T) {
	a := &scheinAnbindung{}
	s, _ := testServer(t, a)
	if w := anfrage(t, s, "GET", "/api/system", "", mitSeite); !strings.Contains(w.Body.String(), `"kerne":8`) {
		t.Errorf("system %s", w.Body.String())
	}
	if w := anfrage(t, s, "GET", "/api/bilanz", "", mitSeite); !strings.Contains(w.Body.String(), `"dateien":3`) {
		t.Errorf("bilanz %s", w.Body.String())
	}
	w := anfrage(t, s, "POST", "/api/profile", `{"aktion":"speichern","name":"Filme"}`, mitSeite)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Serien") {
		t.Errorf("profil %d %s", w.Code, w.Body.String())
	}
	if w := anfrage(t, s, "POST", "/api/profile", `{"aktion":"anwenden","name":"falsch"}`, mitSeite); w.Code != 400 {
		t.Errorf("falsches Profil %d", w.Code)
	}
	if strings.Join(a.profil, ",") != "speichern:Filme" {
		t.Errorf("Aktionen %v", a.profil)
	}
}

// Herunterfahren: erst nach dem Ende eines Laufs, nach der Frist, und nur,
// wenn es noch gewünscht ist.
func TestHerunterfahrenNachDemLauf(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	alt := abschaltFrist
	abschaltFrist = 200 * time.Millisecond
	defer func() { abschaltFrist = alt }()

	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "true") }, aus: make(chan struct{})}
	s, _ := testServer(t, a)
	if w := anfrage(t, s, "POST", "/api/herunterfahren", `{"an":true}`, mitSeite); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"]}`, mitSeite); w.Code != 200 {
		t.Fatal(w.Code)
	}
	warteAufEnde(t, s.laeufe)
	if z := s.abschaltenZeigen(); z["zaehlt"] != true {
		t.Errorf("zählt nicht: %v", z)
	}
	select {
	case <-a.aus:
	case <-time.After(5 * time.Second):
		t.Fatal("nicht heruntergefahren")
	}

	// Abgebrochen: nach der Frist geschieht nichts.
	a.aus = make(chan struct{})
	anfrage(t, s, "POST", "/api/herunterfahren", `{"an":true}`, mitSeite)
	anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"]}`, mitSeite)
	warteAufEnde(t, s.laeufe)
	anfrage(t, s, "POST", "/api/herunterfahren", `{"an":false}`, mitSeite)
	select {
	case <-a.aus:
		t.Fatal("trotz Abbrechen heruntergefahren")
	case <-time.After(500 * time.Millisecond):
	}
}

// Eine wartende Datei geht als "ohne PFAD" an den Lauf.
func TestOhneGehtAnDenLauf(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "read x; echo \"$x\"") }}
	s, _ := testServer(t, a)
	if w := anfrage(t, s, "POST", "/api/lauf/ohne", `{"pfad":"/a.mkv"}`, mitSeite); w.Code != 409 {
		t.Errorf("ohne Lauf: %d", w.Code)
	}
	anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"]}`, mitSeite)
	if w := anfrage(t, s, "POST", "/api/lauf/ohne", `{"pfad":"/a b.mkv"}`, mitSeite); w.Code != 200 {
		t.Fatalf("ohne: %d %s", w.Code, w.Body.String())
	}
	warteAufEnde(t, s.laeufe)
	stand := s.laeufe.Seit(0, 0, nil)
	gefunden := false
	for _, e := range stand.Ereignisse {
		gefunden = gefunden || e.Text == "ohne /a b.mkv"
	}
	if !gefunden {
		t.Errorf("Zeile fehlt: %+v", stand.Ereignisse)
	}
}

// Nachschieben geht als "dazu PFAD" an den Lauf (seit 1.2.0).
func TestDazuGehtAnDenLauf(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "read x; echo \"$x\"") }}
	s, _ := testServer(t, a)
	if w := anfrage(t, s, "POST", "/api/lauf/dazu", `{"pfade":["/a.mkv"]}`, mitSeite); w.Code != 409 {
		t.Errorf("ohne Lauf: %d", w.Code)
	}
	anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"]}`, mitSeite)
	if w := anfrage(t, s, "POST", "/api/lauf/dazu", `{"pfade":[]}`, mitSeite); w.Code != 400 {
		t.Errorf("leer: %d", w.Code)
	}
	if w := anfrage(t, s, "POST", "/api/lauf/dazu", `{"pfade":["/Neue Filme"]}`, mitSeite); w.Code != 200 {
		t.Fatalf("dazu: %d %s", w.Code, w.Body.String())
	}
	warteAufEnde(t, s.laeufe)
	gefunden := false
	for _, e := range s.laeufe.Seit(0, 0, nil).Ereignisse {
		gefunden = gefunden || e.Text == "dazu /Neue Filme"
	}
	if !gefunden {
		t.Error("Zeile fehlt")
	}
}

func TestDavinciSchnittstelle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	ordner := t.TempDir()
	for _, n := range []string{"a.mkv", "b.mkv", "a.NoSound.mkv", "a.ger.m4a", "notiz.txt"} {
		os.WriteFile(filepath.Join(ordner, n), nil, 0o644)
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "true") }}
	s, _ := testServer(t, a)
	w := anfrage(t, s, "POST", "/api/davinci/spuren", `{"pfade":["`+ordner+`"]}`, mitSeite)
	var spuren struct {
		Dateien []struct{ Pfad string }
	}
	json.Unmarshal(w.Body.Bytes(), &spuren)
	if len(spuren.Dateien) != 3 {
		t.Errorf("spuren %s", w.Body.String())
	}
	w = anfrage(t, s, "POST", "/api/davinci/gruppen", `{"pfade":["`+ordner+`"]}`, mitSeite)
	if !strings.Contains(w.Body.String(), `"bereit":true`) || !strings.Contains(w.Body.String(), "notiz.txt") {
		t.Errorf("gruppen %s", w.Body.String())
	}
	if w := anfrage(t, s, "POST", "/api/davinci/start", `{"art":"zerlegen","pfade":["`+ordner+`"]}`, mitSeite); w.Code != 200 {
		t.Fatalf("start %d %s", w.Code, w.Body.String())
	}
	warteAufEnde(t, s.laeufe)
	if len(a.davinciArgs) != 4 || a.davinciArgs[0] != "zerlegen" {
		t.Errorf("Befehl %v", a.davinciArgs)
	}
	if w := anfrage(t, s, "POST", "/api/davinci/start", `{"art":"quatsch","pfade":["/x"]}`, mitSeite); w.Code != 400 {
		t.Errorf("falsche Art %d", w.Code)
	}
}

// Split und Join gehen wie Zerlegen und Zusammenfügen an das Programm.
func TestSplitJoinSchnittstelle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "true") }}
	s, _ := testServer(t, a)
	ordner := t.TempDir()
	video := filepath.Join(ordner, "film.mkv")
	if err := os.WriteFile(video, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	pfade, _ := json.Marshal([]string{ordner}) // Windows-Pfade haben Backslashes
	for _, art := range []string{"split", "join"} {
		if w := anfrage(t, s, "POST", "/api/davinci/start", `{"art":"`+art+`","pfade":`+string(pfade)+`}`, mitSeite); w.Code != 200 {
			t.Fatalf("%s: %d %s", art, w.Code, w.Body)
		}
		if a.davinciArgs[0] != art {
			t.Errorf("Befehl %v", a.davinciArgs)
		}
		warteAufEnde(t, s.laeufe)
	}
	if w := anfrage(t, s, "POST", "/api/davinci/start", `{"art":"loeschen","pfade":`+string(pfade)+`}`, mitSeite); w.Code != 400 {
		t.Errorf("unbekannte Art: %d", w.Code)
	}
}

// TestFensterArt (seit 1.4.0): ab Werk eigenes App-Fenster; "tab" bleibt
// gespeichert, auch über einen neuen Start; Unsinn wird abgelehnt.
func TestFensterArt(t *testing.T) {
	a := &scheinAnbindung{}
	s, pfad := testServer(t, a)
	if !s.Adresse().AlsApp() {
		t.Fatal("ab Werk kein App-Fenster")
	}
	if w := anfrage(t, s, "POST", "/api/fenster", `{"fenster":"tab"}`, mitSeite); w.Code != 200 {
		t.Fatalf("tab: %d %s", w.Code, w.Body.String())
	}
	if s.Adresse().AlsApp() {
		t.Error("tab nicht übernommen")
	}
	gespeichert, err := AdresseLaden(pfad)
	if err != nil || gespeichert.AlsApp() || gespeichert.Schluessel != testSchluessel {
		t.Errorf("gespeichert %+v %v", gespeichert, err)
	}
	if w := anfrage(t, s, "POST", "/api/fenster", `{"fenster":"vollbild"}`, mitSeite); w.Code != 400 {
		t.Errorf("Unsinn: %d", w.Code)
	}
	if w := anfrage(t, s, "POST", "/api/fenster", `{"fenster":""}`, mitSeite); w.Code != 200 || !s.Adresse().AlsApp() {
		t.Errorf("zurück aufs App-Fenster: %d", w.Code)
	}
	if w := anfrage(t, s, "GET", "/api/stand", "", mitSeite); !strings.Contains(w.Body.String(), `"fenster":""`) {
		t.Errorf("stand %s", w.Body.String())
	}
}

// TestBilanzZuruecksetzen (seit 1.4.0): geht ohne Lauf, nie während eines.
func TestBilanzZuruecksetzen(t *testing.T) {
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "read x") }}
	s, _ := testServer(t, a)
	if w := anfrage(t, s, "POST", "/api/bilanz/zuruecksetzen", "{}", mitSeite); w.Code != 200 || !a.bilanzWeg {
		t.Fatalf("ohne Lauf: %d %v", w.Code, a.bilanzWeg)
	}
	if runtime.GOOS == "windows" {
		return // der Lauf unten braucht sh
	}
	a.bilanzWeg = false
	if w := anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"]}`, mitSeite); w.Code != 200 {
		t.Fatalf("Start: %d", w.Code)
	}
	defer func() { s.laeufe.Anhalten(); warteAufEnde(t, s.laeufe) }()
	if w := anfrage(t, s, "POST", "/api/bilanz/zuruecksetzen", "{}", mitSeite); w.Code != 409 || a.bilanzWeg {
		t.Errorf("während eines Laufs: %d %v", w.Code, a.bilanzWeg)
	}
}

// TestMessenStartetAnalyse (seit 1.5.0): "Qualität messen" startet das
// Programm mit -analyse, nie zusammen mit der Automatik.
func TestMessenStartetAnalyse(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	ordner := t.TempDir()
	skript, aus := filepath.Join(ordner, "sf"), filepath.Join(ordner, "args")
	if err := os.WriteFile(skript, []byte("#!/bin/sh\necho \"$@\" > "+aus+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command(skript, "-json", "--", "/x.mkv") }}
	s, _ := testServer(t, a)
	if w := anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"],"messen":true,"automatik":true}`, mitSeite); w.Code != 400 {
		t.Errorf("messen mit Automatik: %d", w.Code)
	}
	if w := anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"],"messen":true}`, mitSeite); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	for i := 0; i < 100; i++ {
		if text, err := os.ReadFile(aus); err == nil && len(text) > 0 {
			if got := strings.TrimSpace(string(text)); got != "-analyse -json -- /x.mkv" {
				t.Errorf("Aufruf %q", got)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("nicht gestartet")
}

// Der Reiter Reparieren (seit 1.6.0): eine Datei je Prüfung, der Lauf bekommt
// nur, was angehakt und ein Video ist, und kein fremdes Wort in den Namen.
func TestReparierenSchnittstelle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "read x") }}
	s, _ := testServer(t, a)
	for pfad, soll := range map[string]string{"/a/film.mkv": `{"funde":[]}`, "/a/kaputt.mkv": `{"funde":[],"unlesbar":true}`} {
		w := anfrage(t, s, "POST", "/api/reparieren/pruefen", `{"pfad":"`+pfad+`"}`, mitSeite)
		if w.Code != 200 || strings.TrimSpace(w.Body.String()) != soll {
			t.Errorf("%s: %d %s", pfad, w.Code, w.Body)
		}
	}
	for _, pfad := range []string{"/a/notiz.txt", "film.mkv", ""} {
		if w := anfrage(t, s, "POST", "/api/reparieren/pruefen", `{"pfad":"`+pfad+`"}`, mitSeite); w.Code != 400 {
			t.Errorf("%q geprüft: %d", pfad, w.Code)
		}
	}
	if w := anfrage(t, s, "POST", "/api/reparieren/start", `{"dateien":[{"pfad":"/a/film.mkv","fehler":[]},{"pfad":"/a/x.txt","fehler":["order"]}]}`, mitSeite); w.Code != 400 {
		t.Errorf("nichts angehakt: %d", w.Code)
	}
	start := `{"dateien":[{"pfad":"/a/film.mkv","fehler":["order"]},{"pfad":"/a/x.txt","fehler":["order"]}],"ersetzen":true,"wort":"../weg"}`
	if w := anfrage(t, s, "POST", "/api/reparieren/start", start, mitSeite); w.Code != 200 {
		t.Fatalf("Start: %d %s", w.Code, w.Body)
	}
	if r := a.reparatur; len(r.Dateien) != 1 || r.Dateien[0].Pfad != "/a/film.mkv" || !r.Ersetzen || r.Wort != "repariert" {
		t.Errorf("Auswahl %+v", r)
	}
	if w := anfrage(t, s, "POST", "/api/reparieren/start", start, mitSeite); w.Code != 409 {
		t.Errorf("zweiter Lauf: %d", w.Code)
	}
	s.laeufe.Anhalten()
	warteAufEnde(t, s.laeufe)
}

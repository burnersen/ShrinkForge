// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func istMKV(n string) bool { return strings.HasSuffix(n, ".mkv") }

// TestGezogenFinden: die Explorer-Auswahl zählt zuerst, dann die Ordner der
// Reihe nach; eine Datei passt nur mit ihrer Größe, ein Ordner nur als Ordner.
func TestGezogenFinden(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	schreiben := func(p string, n int) {
		if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	schreiben(filepath.Join(a, "Film.mkv"), 10)
	schreiben(filepath.Join(b, "Film.mkv"), 20) // gleicher Name, andere Größe
	schreiben(filepath.Join(b, "Nur.hier.mkv"), 5)
	os.Mkdir(filepath.Join(b, "Serie"), 0o755)
	schreiben(filepath.Join(b, "Serie.mkv"), 7) // Datei mit dem Namen eines Ordners daneben

	orte := Fundorte{Auswahl: []string{filepath.Join(b, "Film.mkv")}, Ordner: []string{a, b}}
	pfade, fehlend, keinVideo := gezogenFinden([]GezogenerEintrag{
		{Name: "Film.mkv", Bytes: 10},    // Auswahl hat 20 Bytes: also der aus a
		{Name: "Film.mkv", Bytes: 20},    // die Auswahl
		{Name: "Nur.hier.mkv", Bytes: 5}, // nur in b
		{Name: "Serie", Ordner: true},    // der Ordner
		{Name: "Weg.mkv", Bytes: 3},      // gibt es nirgends
		{Name: "Ton.ac3", Bytes: 3},      // kein Video
		{Name: "../x.mkv"},               // kein bloßer Name
	}, orte, istMKV)
	want := []string{filepath.Join(a, "Film.mkv"), filepath.Join(b, "Film.mkv"), filepath.Join(b, "Nur.hier.mkv"), filepath.Join(b, "Serie")}
	if !reflect.DeepEqual(pfade, want) {
		t.Errorf("pfade %v\nwant %v", pfade, want)
	}
	if !reflect.DeepEqual(fehlend, []string{"Weg.mkv", "../x.mkv"}) {
		t.Errorf("fehlend %v", fehlend)
	}
	if !reflect.DeepEqual(keinVideo, []string{"Ton.ac3"}) {
		t.Errorf("keinVideo %v", keinVideo)
	}
}

// TestFundorteLesen: PowerShell schreibt eine Liste mit einem Eintrag auch
// als bloßen Text, und manchmal mit BOM.
func TestFundorteLesen(t *testing.T) {
	f := fundorteLesen([]byte("\xef\xbb\xbf{\"auswahl\":\"C:\\\\x\\\\Film.mkv\",\"ordner\":[\"C:\\\\x\",\"D:\\\\\"]}\r\n"))
	if !reflect.DeepEqual(f.Auswahl, []string{`C:\x\Film.mkv`}) || !reflect.DeepEqual(f.Ordner, []string{`C:\x`, `D:\`}) {
		t.Errorf("%+v", f)
	}
	if f := fundorteLesen([]byte(`{"auswahl":[],"ordner":null}`)); len(f.Auswahl)+len(f.Ordner) != 0 {
		t.Errorf("leer: %+v", f)
	}
	if f := fundorteLesen([]byte("kaputt")); len(f.Auswahl)+len(f.Ordner) != 0 {
		t.Errorf("kaputt: %+v", f)
	}
}

// TestGezogenUeberDieSeite: /api/gezogen sucht im Ordner der Seite und
// nimmt eine file://-Liste, wo der Browser sie mitgibt.
func TestGezogenUeberDieSeite(t *testing.T) {
	ordner := t.TempDir()
	film := filepath.Join(ordner, "Film ü.mkv")
	os.WriteFile(film, make([]byte, 9), 0o644)
	alt := fundorteFragen
	fundorteFragen = func(context.Context) Fundorte { return Fundorte{} }
	defer func() { fundorteFragen = alt }()

	s, _ := testServer(t, &scheinAnbindung{})
	var a struct {
		Pfade, Fehlend, KeinVideo []string
	}
	w := anfrage(t, s, http.MethodPost, "/api/gezogen", `{"eintraege":[{"name":"Film ü.mkv","bytes":9},{"name":"Liste.txt","bytes":1}],"hier":`+jsonText(ordner)+`}`, seitenKopf)
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
		t.Fatal(w.Body.String())
	}
	if !reflect.DeepEqual(a.Pfade, []string{film}) || !reflect.DeepEqual(a.KeinVideo, []string{"Liste.txt"}) || len(a.Fehlend) != 0 {
		t.Errorf("%+v", a)
	}

	uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(film)}).String()
	if !strings.HasPrefix(uri, "file:///") {
		uri = "file:///" + strings.TrimPrefix(uri, "file://")
	}
	w = anfrage(t, s, http.MethodPost, "/api/gezogen", `{"uris":`+jsonText(uri+"\r\n")+`}`, seitenKopf)
	json.Unmarshal(w.Body.Bytes(), &a)
	if !reflect.DeepEqual(a.Pfade, []string{film}) {
		t.Errorf("uri %q: %s", uri, w.Body.String())
	}
}

// TestAufloesen: ein Ordner wird sofort zu seinen Videos, auch aus
// Unterordnern; was es nicht gibt, steht unter fehlend.
func TestAufloesen(t *testing.T) {
	ordner := t.TempDir()
	tief := filepath.Join(ordner, "Staffel 1", "CD 2")
	os.MkdirAll(tief, 0o755)
	os.WriteFile(filepath.Join(ordner, "a.mkv"), make([]byte, 3), 0o644)
	os.WriteFile(filepath.Join(tief, "b.mkv"), make([]byte, 4), 0o644)
	os.WriteFile(filepath.Join(tief, "notiz.txt"), nil, 0o644)

	s, _ := testServer(t, &scheinAnbindung{})
	w := anfrage(t, s, http.MethodPost, "/api/aufloesen", `{"pfade":[`+jsonText(ordner)+`,`+jsonText(filepath.Join(ordner, "weg"))+`]}`, seitenKopf)
	var a struct {
		Videos  []AufgeloestesVideo
		Fehlend []string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
		t.Fatal(w.Body.String())
	}
	groesse := map[string]int64{}
	for _, v := range a.Videos {
		groesse[v.Pfad] = v.Bytes
	}
	if len(a.Videos) != 2 || groesse[filepath.Join(tief, "b.mkv")] != 4 || groesse[filepath.Join(ordner, "a.mkv")] != 3 {
		t.Errorf("videos %+v", a.Videos)
	}
	if len(a.Fehlend) != 1 {
		t.Errorf("fehlend %v", a.Fehlend)
	}
}

var seitenKopf = mitSeite

func jsonText(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

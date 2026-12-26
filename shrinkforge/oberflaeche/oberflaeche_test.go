// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/davinci"
)

// scheinAnbindung erfüllt die Anbindung ohne Programm dahinter.
type scheinAnbindung struct {
	befehl   func() *exec.Cmd
	gesetzt  map[string]string
	gefragt  int
	zurueck  bool
	neustart bool
	schonNeu bool // Aktualisieren meldet ErrSchonNeueste

	profil      []string // die Aktionen, wie sie kamen
	aus         chan struct{}
	davinciArgs []string
	bilanzWeg   bool
	reparatur   ReparaturWahl
}

func (a *scheinAnbindung) Version() string           { return "9.9.9" }
func (a *scheinAnbindung) IstVideo(name string) bool { return strings.HasSuffix(name, ".mkv") }
func (a *scheinAnbindung) Felder() ([]Feld, error) {
	return []Feld{{Schluessel: "codec", Wert: "hevc", Standard: "hevc"}}, nil
}
func (a *scheinAnbindung) FelderSetzen(w map[string]string) error {
	if w["codec"] == "falsch" {
		return errors.New("codec falsch")
	}
	a.gesetzt = w
	return nil
}
func (a *scheinAnbindung) Pruefen(ctx context.Context, pfade []string) ([]Pruefung, error) {
	return []Pruefung{{Pfad: pfade[0], Umwandeln: true}}, nil
}
func (a *scheinAnbindung) LaufBefehl(pfade []string, automatik bool) (*exec.Cmd, error) {
	return a.befehl(), nil
}
func (a *scheinAnbindung) Protokoll(int) (string, error)                       { return "zeile", nil }
func (a *scheinAnbindung) Zeitplan() (bool, error)                             { return false, nil }
func (a *scheinAnbindung) ZeitplanSchalten(bool) error                         { return nil }
func (a *scheinAnbindung) Werkzeuge() Werkzeugstand                            { return Werkzeugstand{Bereit: true} }
func (a *scheinAnbindung) WerkzeugeLaden(context.Context, func(float64)) error { return nil }
func (a *scheinAnbindung) Neuigkeit(context.Context) (Neuigkeit, error) {
	a.gefragt++
	return Neuigkeit{Aktuell: "9.9.9", Neueste: "9.9.10", Neu: true}, nil
}
func (a *scheinAnbindung) Aktualisieren(_ context.Context, melde func(float64)) error {
	if a.schonNeu {
		return ErrSchonNeueste
	}
	melde(1)
	return nil
}
func (a *scheinAnbindung) Zurueckholen() error { a.zurueck = true; return nil }
func (a *scheinAnbindung) Neustart() error     { a.neustart = true; return nil }
func (a *scheinAnbindung) System() Systemstand { return Systemstand{Kerne: 8, System: "linux/amd64"} }
func (a *scheinAnbindung) Bilanz() (Bilanz, error) {
	return Bilanz{GespartBytes: 5e9, Sekunden: 3600, Dateien: 3}, nil
}
func (a *scheinAnbindung) BilanzZuruecksetzen() error { a.bilanzWeg = true; return nil }
func (a *scheinAnbindung) Profile() (Profile, error)  { return Profile{Namen: []string{"Serien"}}, nil }
func (a *scheinAnbindung) ProfilAendern(aktion, name string) error {
	if name == "falsch" {
		return errors.New("gibt es nicht")
	}
	a.profil = append(a.profil, aktion+":"+name)
	return nil
}
func (a *scheinAnbindung) Herunterfahren() error {
	if a.aus != nil {
		close(a.aus)
	}
	return nil
}
func (a *scheinAnbindung) Spuren(_ context.Context, pfad string) (davinci.Datei, error) {
	return davinci.Datei{Pfad: pfad, Bild: "h264"}, nil
}
func (a *scheinAnbindung) DavinciBefehl(art string, pfade []string, wahl map[string]davinci.Wahl) (*exec.Cmd, error) {
	a.davinciArgs = append([]string{art}, pfade...)
	return a.befehl(), nil
}
func (a *scheinAnbindung) FehlerSuchen(_ context.Context, pfad string) (Befund, error) {
	if strings.Contains(pfad, "kaputt") {
		return Befund{Unlesbar: true}, nil
	}
	return Befund{}, nil
}
func (a *scheinAnbindung) ReparierenBefehl(wahl ReparaturWahl) (*exec.Cmd, error) {
	a.reparatur = wahl
	return a.befehl(), nil
}
func (a *scheinAnbindung) Reiniger() string            { return "werbung\n" }
func (a *scheinAnbindung) ReinigerSetzen(string) error { return nil }

// VideosIn: wie das Programm, nur ohne dessen Sonderordner.
func (a *scheinAnbindung) VideosIn(_ context.Context, pfad string) ([]string, error) {
	info, err := os.Stat(pfad)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		if a.IstVideo(pfad) {
			return []string{pfad}, nil
		}
		return nil, nil
	}
	var raus []string
	err = filepath.WalkDir(pfad, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && a.IstVideo(p) {
			raus = append(raus, p)
		}
		return nil
	})
	return raus, err
}

const testSchluessel = "0123456789abcdef0123456789abcdef"

func testServer(t *testing.T, a Anbindung) (*Server, string) {
	t.Helper()
	pfad := filepath.Join(t.TempDir(), "oberflaeche.json")
	s := NeuerServer(a, Adresse{Port: 47999, Schluessel: testSchluessel}, pfad, nil)
	return s, pfad
}

func anfrage(t *testing.T, s *Server, methode, ziel string, koerper string, kopf map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if koerper != "" {
		r = httptest.NewRequest(methode, ziel, strings.NewReader(koerper))
	} else {
		r = httptest.NewRequest(methode, ziel, nil)
	}
	r.Host = "127.0.0.1:47999"
	for k, v := range kopf {
		if k == "Host" {
			r.Host = v
			continue
		}
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

var mitSchluessel = map[string]string{"Cookie": cookieName + "=" + testSchluessel}

func TestOhneSchluesselNurDerHinweis(t *testing.T) {
	s, _ := testServer(t, &scheinAnbindung{})
	if w := anfrage(t, s, "GET", "/", "", nil); w.Code != 401 || !strings.Contains(w.Body.String(), "ShrinkForge") {
		t.Errorf("Seite ohne Schlüssel: %d %s", w.Code, w.Body.String())
	}
	if w := anfrage(t, s, "GET", "/api/stand", "", nil); w.Code != 401 {
		t.Errorf("Schnittstelle ohne Schlüssel: %d", w.Code)
	}
	if w := anfrage(t, s, "GET", "/api/stand", "", map[string]string{"Cookie": cookieName + "=falsch"}); w.Code != 401 {
		t.Errorf("falscher Schlüssel: %d", w.Code)
	}
	if w := anfrage(t, s, "GET", "/?t=falsch", "", nil); w.Code != 403 {
		t.Errorf("falscher Schlüssel in der Adresse: %d", w.Code)
	}
}

func TestSchluesselWirdZumCookie(t *testing.T) {
	s, _ := testServer(t, &scheinAnbindung{})
	w := anfrage(t, s, "GET", "/?t="+testSchluessel, "", nil)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("keine Umleitung: %d %v", w.Code, w.Header())
	}
	c := w.Result().Cookies()
	if len(c) != 1 || c[0].Value != testSchluessel || !c[0].HttpOnly || c[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("Cookie falsch: %+v", c)
	}
	if w := anfrage(t, s, "GET", "/", "", mitSchluessel); w.Code != 200 || !strings.Contains(w.Body.String(), "<html") {
		t.Errorf("Seite mit Schlüssel: %d", w.Code)
	}
	if w := anfrage(t, s, "GET", "/api/stand", "", mitSchluessel); w.Code != 200 || !strings.Contains(w.Body.String(), `"version":"9.9.9"`) {
		t.Errorf("Stand: %d %s", w.Code, w.Body.String())
	}
}

func TestNurEigenerHost(t *testing.T) {
	s, _ := testServer(t, &scheinAnbindung{})
	for _, host := range []string{"boese.example:47999", "127.0.0.1:1", "192.168.1.2:47999"} {
		kopf := map[string]string{"Host": host, "Cookie": cookieName + "=" + testSchluessel}
		if w := anfrage(t, s, "GET", "/api/stand", "", kopf); w.Code != 403 {
			t.Errorf("Host %s: %d", host, w.Code)
		}
	}
	kopf := map[string]string{"Host": "localhost:47999", "Cookie": cookieName + "=" + testSchluessel}
	if w := anfrage(t, s, "GET", "/api/stand", "", kopf); w.Code != 200 {
		t.Errorf("localhost: %d", w.Code)
	}
}

func TestAenderungenNurVonDerSeite(t *testing.T) {
	a := &scheinAnbindung{}
	s, _ := testServer(t, a)
	koerper := `{"codec":"av1"}`
	kopf := map[string]string{"Cookie": cookieName + "=" + testSchluessel}
	if w := anfrage(t, s, "POST", "/api/einstellungen", koerper, kopf); w.Code != 403 {
		t.Errorf("ohne Origin und Kennung: %d", w.Code)
	}
	kopf["Origin"] = "http://boese.example"
	if w := anfrage(t, s, "POST", "/api/einstellungen", koerper, kopf); w.Code != 403 {
		t.Errorf("fremde Origin: %d", w.Code)
	}
	kopf["Origin"] = "http://127.0.0.1:47999"
	if w := anfrage(t, s, "POST", "/api/einstellungen", koerper, kopf); w.Code != 200 || a.gesetzt["codec"] != "av1" {
		t.Errorf("eigene Origin: %d %v", w.Code, a.gesetzt)
	}
	delete(kopf, "Origin")
	kopf["X-ShrinkForge"] = "1"
	if w := anfrage(t, s, "POST", "/api/einstellungen", `{"codec":"falsch"}`, kopf); w.Code != 400 || !strings.Contains(w.Body.String(), "codec falsch") {
		t.Errorf("falscher Wert: %d %s", w.Code, w.Body.String())
	}
}

func TestSchutzKoepfe(t *testing.T) {
	s, _ := testServer(t, &scheinAnbindung{})
	w := anfrage(t, s, "GET", "/", "", mitSchluessel)
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'self'") ||
		w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("Schutzköpfe fehlen: %v", w.Header())
	}
}

func TestAdresseFestUndAenderbar(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "x", "oberflaeche.json")
	a, err := AdresseLaden(pfad)
	if err != nil {
		t.Fatal(err)
	}
	if !PortGueltig(a.Port) || len(a.Schluessel) != 32 {
		t.Fatalf("neue Adresse falsch: %+v", a)
	}
	b, err := AdresseLaden(pfad)
	if err != nil || b != a {
		t.Fatalf("zweites Laden anders: %+v %v", b, err)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(pfad); info.Mode().Perm() != 0o600 {
			t.Errorf("Rechte %v", info.Mode().Perm())
		}
	}
	if !strings.HasPrefix(a.URL(), "http://127.0.0.1:"+strconv.Itoa(a.Port)+"/?t=") {
		t.Errorf("URL %s", a.URL())
	}
	os.WriteFile(pfad, []byte("{kaputt"), 0o600)
	if _, err := AdresseLaden(pfad); err == nil {
		t.Error("beschädigte Datei nicht bemerkt")
	}
}

func TestAdresseAufDerSeiteAendern(t *testing.T) {
	s, pfad := testServer(t, &scheinAnbindung{})
	kopf := map[string]string{"Cookie": cookieName + "=" + testSchluessel, "X-ShrinkForge": "1"}
	w := anfrage(t, s, "POST", "/api/adresse", `{"neuerSchluessel":true}`, kopf)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	neu := s.Adresse()
	if neu.Schluessel == testSchluessel || neu.Port != 47999 {
		t.Fatalf("Schlüssel nicht neu: %+v", neu)
	}
	gespeichert, err := AdresseLaden(pfad)
	if err != nil || gespeichert != neu {
		t.Errorf("nicht gespeichert: %+v %v", gespeichert, err)
	}
	if w := anfrage(t, s, "GET", "/api/stand", "", kopf); w.Code != 401 {
		t.Errorf("alter Schlüssel gilt noch: %d", w.Code)
	}
	kopf["Cookie"] = cookieName + "=" + neu.Schluessel
	if w := anfrage(t, s, "POST", "/api/adresse", `{"port":80}`, kopf); w.Code != 400 {
		t.Errorf("Port 80 angenommen: %d", w.Code)
	}
}

func TestLaufMitEreignissenUndEnde(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	l := NeueLaeufe()
	befehl := exec.Command("sh", "-c", `echo 'SF:{"art":"datei","name":"a.mkv"}'; echo hallo; exit 3`)
	if err := l.Starten(befehl, "dateien"); err != nil {
		t.Fatal(err)
	}
	if err := l.Starten(exec.Command("true"), "dateien"); !errors.Is(err, ErrLaeuftSchon) && l.Laeuft() {
		t.Errorf("zweiter Lauf: %v", err)
	}
	ende := warteAufEnde(t, l)
	arten := map[string]Ereignis{}
	for _, e := range l.Seit(0, 0, nil).Ereignisse {
		arten[e.Art] = e
	}
	if arten["beginn"].Art == "" || arten["datei"].Daten["name"] != "a.mkv" || arten["text"].Text != "hallo" {
		t.Errorf("Ereignisse falsch: %+v", arten)
	}
	if code, _ := ende.Daten["code"].(float64); code != 3 {
		if c, _ := ende.Daten["code"].(int); c != 3 {
			t.Errorf("Ende ohne Code 3: %+v", ende)
		}
	}
}

func TestLaufAnhalten(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	l := NeueLaeufe()
	// Liest bis "stop" kommt, wie "shrinkforge -json".
	befehl := exec.Command("sh", "-c", `read zeile; echo "bekam $zeile"`)
	if err := l.Starten(befehl, "dateien"); err != nil {
		t.Fatal(err)
	}
	l.Anhalten()
	warteAufEnde(t, l)
	gefunden := false
	for _, e := range l.Seit(0, 0, nil).Ereignisse {
		gefunden = gefunden || e.Text == "bekam stop"
	}
	if !gefunden {
		t.Errorf("stop kam nicht an: %+v", l.Seit(0, 0, nil).Ereignisse)
	}
}

func warteAufEnde(t *testing.T, l *Laeufe) Ereignis {
	t.Helper()
	ab := 0
	frist := time.Now().Add(10 * time.Second)
	for time.Now().Before(frist) {
		s := l.Seit(ab, time.Second, nil)
		for _, e := range s.Ereignisse {
			if e.Art == "ende" {
				return e
			}
		}
		ab = s.Naechste
	}
	t.Fatal("Lauf endet nicht")
	return Ereignis{}
}

func TestLaufUeberDieSchnittstelle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "echo fertig") }}
	s, _ := testServer(t, a)
	kopf := map[string]string{"Cookie": cookieName + "=" + testSchluessel, "X-ShrinkForge": "1"}
	if w := anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"]}`, kopf); w.Code != 200 {
		t.Fatalf("Start: %d %s", w.Code, w.Body.String())
	}
	frist := time.Now().Add(10 * time.Second)
	for time.Now().Before(frist) {
		w := anfrage(t, s, "GET", "/api/lauf?ab=0", "", kopf)
		var stand Stand
		if err := json.Unmarshal(w.Body.Bytes(), &stand); err != nil {
			t.Fatal(err)
		}
		if !stand.Laeuft && len(stand.Ereignisse) > 0 {
			for _, e := range stand.Ereignisse {
				if e.Text == "fertig" {
					return
				}
			}
			t.Fatalf("Zeile fehlt: %+v", stand.Ereignisse)
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("Lauf endet nicht")
}

func TestOrdnerZeigtOrdnerUndVideos(t *testing.T) {
	wurzel := t.TempDir()
	os.Mkdir(filepath.Join(wurzel, "Filme"), 0o755)
	os.Mkdir(filepath.Join(wurzel, ".versteckt"), 0o755)
	os.WriteFile(filepath.Join(wurzel, "a.mkv"), []byte("123"), 0o644)
	os.WriteFile(filepath.Join(wurzel, "notiz.txt"), nil, 0o644)
	liste, err := ordnerLesen(wurzel, func(n string) bool { return strings.HasSuffix(n, ".mkv") })
	if err != nil {
		t.Fatal(err)
	}
	var namen []string
	for _, e := range liste.Eintraege {
		namen = append(namen, e.Name)
	}
	if strings.Join(namen, ",") != "Filme,a.mkv" {
		t.Errorf("Einträge %v", namen)
	}
	if liste.Eintraege[1].Bytes != 3 || liste.Oben != filepath.Dir(wurzel) {
		t.Errorf("Liste %+v", liste)
	}
}

func TestLaeuftDort(t *testing.T) {
	s, _ := testServer(t, &scheinAnbindung{})
	port, err := FreierPort(StandardPort + 100)
	if err != nil {
		t.Fatal(err)
	}
	s.adresse.Port = port
	if LaeuftDort(s.Adresse()) {
		t.Fatal("meldet Oberfläche, wo keine ist")
	}
	ctx, aufhoeren := context.WithCancel(context.Background())
	bereit := make(chan struct{})
	fertig := make(chan error)
	go func() { fertig <- s.Laufen(ctx, func(Adresse) { close(bereit) }) }()
	<-bereit
	if !LaeuftDort(s.Adresse()) {
		t.Error("eigene Oberfläche nicht erkannt")
	}
	if PortFrei(port) {
		t.Error("belegter Port gilt als frei")
	}
	aufhoeren()
	if err := <-fertig; err != nil {
		t.Error(err)
	}
}

func TestUpdateAufKlick(t *testing.T) {
	a := &scheinAnbindung{}
	s, _ := testServer(t, a)
	beendet := make(chan struct{})
	s.Beenden = func() { close(beendet) }
	kopf := map[string]string{"Cookie": cookieName + "=" + testSchluessel, "X-ShrinkForge": "1"}
	for range 2 {
		w := anfrage(t, s, "GET", "/api/update", "", kopf)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"neueste":"9.9.10"`) {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
	}
	if a.gefragt != 1 {
		t.Errorf("%d-mal bei GitHub gefragt, erwartet einmal (gemerkt)", a.gefragt)
	}
	anfrage(t, s, "GET", "/api/update?neu=1", "", kopf)
	if a.gefragt != 2 {
		t.Errorf("?neu=1 fragt nicht neu")
	}
	if w := anfrage(t, s, "POST", "/api/update/start", "", kopf); w.Code != 200 {
		t.Fatalf("Start: %d", w.Code)
	}
	select {
	case <-beendet:
	case <-time.After(5 * time.Second):
		t.Fatal("beendet sich nach dem Update nicht")
	}
	if !a.neustart {
		t.Error("kein Neustart")
	}
}

// Gibt es nichts Neueres (ein zweiter Klick, eine alte Seite), ist das kein
// "Update gescheitert" und kein Neustart (seit 1.3.0).
func TestUpdateSchonNeueste(t *testing.T) {
	a := &scheinAnbindung{schonNeu: true}
	s, _ := testServer(t, a)
	kopf := map[string]string{"Cookie": cookieName + "=" + testSchluessel, "X-ShrinkForge": "1"}
	if w := anfrage(t, s, "POST", "/api/update/start", "", kopf); w.Code != 200 {
		t.Fatalf("Start: %d", w.Code)
	}
	for i := 0; i < 100; i++ {
		s.update.mu.Lock()
		laedt := s.update.laedt
		s.update.mu.Unlock()
		if !laedt {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	w := anfrage(t, s, "GET", "/api/update", "", kopf)
	if strings.Contains(w.Body.String(), "neueste Fassung") || a.neustart {
		t.Errorf("%s, Neustart %v", w.Body.String(), a.neustart)
	}
}

func TestKeinUpdateWaehrendEinesLaufs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "read x") }}
	s, _ := testServer(t, a)
	kopf := map[string]string{"Cookie": cookieName + "=" + testSchluessel, "X-ShrinkForge": "1"}
	if w := anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"]}`, kopf); w.Code != 200 {
		t.Fatalf("Start: %d", w.Code)
	}
	defer func() { s.laeufe.Anhalten(); warteAufEnde(t, s.laeufe) }()
	for _, ziel := range []string{"/api/update/start", "/api/update/zurueck", "/api/werkzeuge/laden"} {
		if w := anfrage(t, s, "POST", ziel, "", kopf); w.Code != 409 {
			t.Errorf("%s während eines Laufs: %d", ziel, w.Code)
		}
	}
	if a.zurueck || a.neustart {
		t.Error("trotz Lauf getauscht")
	}
}

// TestBeendenFragtWaehrendEinesLaufs (seit 1.4.0): Beenden ohne
// "abbrechen" sagt während eines Laufs nein; mit "abbrechen" ist Schluss.
// Ohne Lauf geht es gleich.
func TestBeendenFragtWaehrendEinesLaufs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	a := &scheinAnbindung{befehl: func() *exec.Cmd { return exec.Command("sh", "-c", "read x") }}
	s, _ := testServer(t, a)
	beendet := make(chan struct{}, 3)
	s.Beenden = func() { beendet <- struct{}{} }
	kopf := map[string]string{"Cookie": cookieName + "=" + testSchluessel, "X-ShrinkForge": "1"}

	if w := anfrage(t, s, "POST", "/api/beenden", "{}", kopf); w.Code != 200 {
		t.Fatalf("ohne Lauf: %d", w.Code)
	}
	<-beendet

	if w := anfrage(t, s, "POST", "/api/lauf/start", `{"pfade":["/x.mkv"]}`, kopf); w.Code != 200 {
		t.Fatalf("Start: %d", w.Code)
	}
	defer func() { s.laeufe.Anhalten(); warteAufEnde(t, s.laeufe) }()
	for _, koerper := range []string{"", "{}", `{"abbrechen":false}`} {
		if w := anfrage(t, s, "POST", "/api/beenden", koerper, kopf); w.Code != 409 {
			t.Errorf("Beenden %q während eines Laufs: %d", koerper, w.Code)
		}
	}
	select {
	case <-beendet:
		t.Fatal("trotz Lauf beendet")
	case <-time.After(500 * time.Millisecond):
	}
	if w := anfrage(t, s, "POST", "/api/beenden", `{"abbrechen":true}`, kopf); w.Code != 200 {
		t.Fatalf("mit abbrechen: %d", w.Code)
	}
	select {
	case <-beendet:
	case <-time.After(5 * time.Second):
		t.Fatal("nicht beendet")
	}
}

func TestVormerkenUndAbholen(t *testing.T) {
	a := &scheinAnbindung{}
	s, adressPfad := testServer(t, a)
	datei := VormerkPfad(adressPfad)
	if err := Vormerken(datei, []string{"/a/film.mkv", "", "/b\nboese"}); err != nil {
		t.Fatal(err)
	}
	Vormerken(datei, []string{"/c"})
	kopf := map[string]string{"Cookie": cookieName + "=" + testSchluessel}
	w := anfrage(t, s, "GET", "/api/stand", "", kopf)
	var stand struct{ Vorgemerkt []string }
	json.Unmarshal(w.Body.Bytes(), &stand)
	if strings.Join(stand.Vorgemerkt, ",") != "/a/film.mkv,/c" {
		t.Errorf("vorgemerkt %q", stand.Vorgemerkt)
	}
	w = anfrage(t, s, "GET", "/api/stand", "", kopf)
	if strings.Contains(w.Body.String(), "vorgemerkt") {
		t.Errorf("zweimal abgeholt: %s", w.Body.String())
	}
}

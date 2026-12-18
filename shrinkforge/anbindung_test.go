// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

func testAnbindung(t *testing.T) *programmAnbindung {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	return &programmAnbindung{iniPfad: filepath.Join(t.TempDir(), "shrinkforge.ini")}
}

func TestFelderZeigenDieINI(t *testing.T) {
	p := testAnbindung(t)
	felder, err := p.Felder()
	if err != nil {
		t.Fatal(err)
	}
	if len(felder) != len(iniAufbau()) {
		t.Fatalf("%d Felder, INI hat %d", len(felder), len(iniAufbau()))
	}
	werte := map[string]oberflaecheFeld{}
	for _, f := range felder {
		werte[f.Schluessel] = oberflaecheFeld{f.Wert, f.Standard}
		if strings.Contains(f.Erklaerung, "\n# ") {
			t.Errorf("%s: Kommentarzeichen in der Erklärung", f.Schluessel)
		}
	}
	if werte["codec"].wert != "hevc" || werte["codec"].standard != "hevc" {
		t.Errorf("codec: %+v", werte["codec"])
	}
}

type oberflaecheFeld struct{ wert, standard string }

func TestFelderSetzenPrueftErst(t *testing.T) {
	p := testAnbindung(t)
	if err := p.FelderSetzen(map[string]string{"zielVMAF": "93", "codec": "quatsch"}); err == nil {
		t.Fatal("falscher Wert angenommen")
	}
	e, _, _ := EinstellungenLaden(p.iniPfad)
	if e.ZielVMAF == 93 {
		t.Error("trotz Fehler geschrieben")
	}
	for _, falsch := range []map[string]string{
		{"gibtsnicht": "1"},
		{"quellOrdner": "/a\nffmpegPfad=/boese"},
	} {
		if err := p.FelderSetzen(falsch); err == nil {
			t.Errorf("angenommen: %v", falsch)
		}
	}
	if err := p.FelderSetzen(map[string]string{"zielVMAF": "93", "quellOrdner": "/a|/b"}); err != nil {
		t.Fatal(err)
	}
	e, _, err := EinstellungenLaden(p.iniPfad)
	if err != nil || e.ZielVMAF != 93 || strings.Join(e.QuellOrdner, ",") != "/a,/b" {
		t.Errorf("nicht übernommen: %v %v %v", e.ZielVMAF, e.QuellOrdner, err)
	}
}

func TestLaufBefehl(t *testing.T) {
	p := testAnbindung(t)
	b, err := p.LaufBefehl([]string{"-komisch.mkv", "/b"}, false)
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Join(b.Args[1:], " ")
	if args != "-json -ini "+p.iniPfad+" -- -komisch.mkv /b" {
		t.Errorf("Argumente %q", args)
	}
	if _, err := p.LaufBefehl(nil, false); err == nil {
		t.Error("leerer Lauf angenommen")
	}
	if _, err := p.LaufBefehl(nil, true); err == nil {
		t.Error("Automatik ohne Ordner angenommen")
	}
	p.FelderSetzen(map[string]string{"quellOrdner": "/filme"})
	b, err = p.LaufBefehl(nil, true)
	if err != nil || b.Args[len(b.Args)-1] != "-automatik" {
		t.Errorf("Automatik: %v %v", b, err)
	}
}

func TestProtokollJuengsterTag(t *testing.T) {
	p := testAnbindung(t)
	e, _, _ := EinstellungenLaden(p.iniPfad)
	ordner := ProtokollOrdner(e)
	if text, err := p.Protokoll(10); err != nil || text != "" {
		t.Fatalf("ohne Protokoll: %q %v", text, err)
	}
	os.MkdirAll(ordner, 0o755)
	os.WriteFile(filepath.Join(ordner, "2026-12-17.txt"), []byte("alt\n"), 0o644)
	var viele strings.Builder
	for i := range 20 {
		viele.WriteString("zeile " + strconv.Itoa(i) + "\n")
	}
	os.WriteFile(filepath.Join(ordner, "2026-12-18.txt"), []byte(viele.String()), 0o644)
	text, err := p.Protokoll(3)
	if err != nil || text != "zeile 17\nzeile 18\nzeile 19" {
		t.Errorf("Protokoll %q %v", text, err)
	}
}

func TestPruefenOhneFFprobe(t *testing.T) {
	p := testAnbindung(t)
	p.FelderSetzen(map[string]string{"ffprobePfad": "/gibt/es/nicht"})
	if _, err := p.Pruefen(context.Background(), []string{t.TempDir()}); err == nil || !strings.Contains(err.Error(), "ffprobe") {
		t.Errorf("Fehler %v", err)
	}
}

// TestPruefenMitEchtemFFmpeg: dieselbe Prüfung wie der Lauf.
func TestPruefenMitEchtemFFmpeg(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	p := testAnbindung(t)
	p.FelderSetzen(map[string]string{"ffmpegPfad": ffmpeg, "ffprobePfad": ffprobe})
	ordner := t.TempDir()
	video := filepath.Join(ordner, "klein.mkv")
	erzeugen := exec.Command(ffmpeg, "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=320x240:rate=25",
		"-t", "5", "-c:v", "libx264", "-preset", "ultrafast", video)
	if ausgabe, err := erzeugen.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, ausgabe)
	}
	liste, err := p.Pruefen(context.Background(), []string{ordner})
	if err != nil || len(liste) != 1 {
		t.Fatalf("%v %v", liste, err)
	}
	if liste[0].Umwandeln || liste[0].Grund == "" || liste[0].Codec != "h264" {
		t.Errorf("Prüfung %+v", liste[0])
	}
	if stand := p.Werkzeuge(); !stand.Bereit {
		t.Errorf("Werkzeuge nicht bereit: %+v", stand)
	}
}

func TestAufgabeArgumente(t *testing.T) {
	args := aufgabeArgumente(`C:\Programme\ShrinkForge\shrinkforge.exe`, `C:\Users\x\shrinkforge\shrinkforge.ini`)
	text := strings.Join(args, " ")
	if !strings.Contains(text, `/SC MINUTE /MO 30`) ||
		!strings.HasSuffix(text, `/TR "C:\Programme\ShrinkForge\shrinkforge.exe" -automatik -hintergrund -ini "C:\Users\x\shrinkforge\shrinkforge.ini"`) {
		t.Errorf("schtasks %s", text)
	}
}

// testZip baut ein Paket wie gyan.dev: ffmpeg-x/bin/ffmpeg.exe usw.
func testZip(t *testing.T) []byte {
	t.Helper()
	var puffer bytes.Buffer
	z := zip.NewWriter(&puffer)
	for name, inhalt := range map[string]string{
		"ffmpeg-9.0.2-full_build/bin/ffmpeg.exe":  "FFMPEG",
		"ffmpeg-9.0.2-full_build/bin/ffprobe.exe": "FFPROBE",
		"ffmpeg-9.0.2-full_build/doc/readme.txt":  "doc",
	} {
		w, _ := z.Create(name)
		w.Write([]byte(inhalt))
	}
	z.Close()
	return puffer.Bytes()
}

func TestWerkzeugeHolen(t *testing.T) {
	paket := testZip(t)
	summe := sha256.Sum256(paket)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/kaputt.zip":
			w.Write(append([]byte{}, paket[:len(paket)-1]...))
			w.Write([]byte{'X'})
		case "/gut.zip":
			w.Write(paket)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	p := WerkzeugPaket{Groesse: int64(len(paket)), SHA256: hex.EncodeToString(summe[:]),
		Quellen: []string{server.URL + "/fehlt.zip", server.URL + "/kaputt.zip", server.URL + "/gut.zip"},
		FFmpeg:  "/bin/ffmpeg.exe", FFprobe: "/bin/ffprobe.exe"}
	ordner := t.TempDir()
	var letzter float64
	ffmpeg, ffprobe, err := WerkzeugeHolen(context.Background(), ordner, p, func(a float64) { letzter = a })
	if err != nil {
		t.Fatal(err)
	}
	if inhalt, _ := os.ReadFile(ffmpeg); string(inhalt) != "FFMPEG" {
		t.Errorf("ffmpeg %q", inhalt)
	}
	if inhalt, _ := os.ReadFile(ffprobe); string(inhalt) != "FFPROBE" {
		t.Errorf("ffprobe %q", inhalt)
	}
	if letzter != 1 {
		t.Errorf("Anteil am Ende %v", letzter)
	}
	eintraege, _ := os.ReadDir(ordner)
	if len(eintraege) != 2 {
		t.Errorf("Reste im Ordner: %v", eintraege)
	}

	p.Quellen = []string{server.URL + "/kaputt.zip"}
	if _, _, err := WerkzeugeHolen(context.Background(), t.TempDir(), p, nil); err == nil || !strings.Contains(err.Error(), "Prüfsumme") {
		t.Errorf("kaputtes Paket: %v", err)
	}
}

// TestJederGrundHatEnglisch: die Gründe des Kerns erscheinen auf der Seite
// übersetzt.
func TestJederGrundHatEnglisch(t *testing.T) {
	inhalt, err := os.ReadFile(filepath.Join("oberflaeche", "web", "i18n.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, grund := range []kern.Uebersprungen{kern.SchonZielBild, kern.SchonGeprueft, kern.SchonSchlank,
		kern.KleineAufloesung, kern.ErgebnisDa, kern.KeineVideospur, kern.ZuKurz, kern.NichtMehrDa,
		kern.ImOriginalOrdner, kern.DolbyVision} {
		zeile := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(strconv.Quote(string(grund))) + `\s*:`)
		if !zeile.Match(inhalt) {
			t.Errorf("kein Englisch für %q", grund)
		}
	}
}

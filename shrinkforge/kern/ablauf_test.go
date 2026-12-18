// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// melderProbe hält fest, was der Kern meldet.
type melderProbe struct {
	zeilen    []string
	schritte  []string
	fertig    []string
	staende   int
	messungen int
}

func (m *melderProbe) Schritt(nummer, gesamt int, name string) {
	m.schritte = append(m.schritte, fmt.Sprintf("%d/%d %s", nummer, gesamt, name))
}
func (m *melderProbe) SchrittFertig(ergebnis string) { m.fertig = append(m.fertig, ergebnis) }
func (m *melderProbe) Zeile(format string, werte ...any) {
	m.zeilen = append(m.zeilen, fmt.Sprintf(format, werte...))
}
func (m *melderProbe) Stand(Stand)                           { m.staende++ }
func (m *melderProbe) Messung(crf int, vmaf, mittel float64) { m.messungen++ }

func TestFehlschlagNenntTeilUndGrund(t *testing.T) {
	faelle := []struct {
		fehler   error
		erwartet string
	}{
		{fehlschlag("Umwandeln fehlgeschlagen", errors.New("exit status 1")), "Umwandeln fehlgeschlagen: exit status 1"},
		{fehlschlag("Pruefung nicht bestanden - Dauer", nil), "Pruefung nicht bestanden - Dauer"},
		{fehlschlag("", ErrAbgebrochen), ErrAbgebrochen.Error()},
	}
	for _, f := range faelle {
		if f.fehler.Error() != f.erwartet {
			t.Errorf("%q erwartet, bekommen %q", f.erwartet, f.fehler.Error())
		}
		var fs *Fehlschlag
		if !errors.As(f.fehler, &fs) {
			t.Errorf("%q ist kein *Fehlschlag", f.fehler)
		}
	}
	// Ein Abbruch muss als Abbruch erkennbar bleiben (Programm: kein Fehler).
	if !errors.Is(fehlschlag("", ErrAbgebrochen), ErrAbgebrochen) {
		t.Error("ErrAbgebrochen geht im Fehlschlag verloren")
	}
}

// Lohnt das Umwandeln nicht, entscheidet bildBehalten ohne ffmpeg: liegt die
// Datei schon richtig, bleibt sie; Dolby Vision und av1nachhevc lassen das
// Original stehen, statt nur umzupacken. Der Grund kommt als Text und für
// ein Programm (Bleibt, Ersparnis) heraus.
func TestBildBehaltenOhneFFmpeg(t *testing.T) {
	ctx := context.Background()
	aac := []Tonspur{{Codec: "aac", Kanaele: 2}}
	fertigeMP4 := VideoInfo{Pfad: "film.mp4", VideoCodec: "h264", Tonspuren: aac, GroesseBytes: 1 << 30}
	dolby := VideoInfo{Pfad: "film.mkv", VideoCodec: "hevc", DolbyVision: true, Tonspuren: aac}
	warum := warumBleibt{"lohnt nicht umzuwandeln: Test", BleibtLohntNicht, 3.5}

	gerufen := false
	vorDemWandeln := func() { gerufen = true }
	auftrag := func(info VideoInfo, e Einstellungen) Auftrag {
		return Auftrag{Quelle: "gibt-es-nicht", Arbeitsplatz: t.TempDir(),
			Kandidat: Kandidat{Info: info}, Einstellungen: e, Melder: &melderProbe{}}
	}

	e := Standard()
	ergebnis, err := bildBehalten(ctx, auftrag(fertigeMP4, e), warum, vorDemWandeln)
	if err != nil || ergebnis.Ausgang != LiegtRichtig || ergebnis.Grund != "lohnt nicht umzuwandeln: Test" || ergebnis.Datei != "" ||
		ergebnis.Bleibt != BleibtLohntNicht || ergebnis.Ersparnis != 3.5 {
		t.Errorf("fertige MP4: %+v (%v), erwartet LiegtRichtig", ergebnis, err)
	}

	ergebnis, err = bildBehalten(ctx, auftrag(dolby, e), warum, vorDemWandeln)
	if err != nil || ergebnis.Ausgang != NichtAngefasst || !strings.Contains(ergebnis.Grund, "Dolby Vision bliebe erhalten") ||
		ergebnis.Bleibt != BleibtLohntNicht {
		t.Errorf("Dolby Vision: %+v (%v), erwartet NichtAngefasst", ergebnis, err)
	}

	e.AV1NachHEVC = true
	ergebnis, err = bildBehalten(ctx, auftrag(fertigeMP4, e), warum, vorDemWandeln)
	if err != nil || ergebnis.Ausgang != NichtAngefasst || !strings.Contains(ergebnis.Grund, "das Bild bliebe AV1") {
		t.Errorf("av1nachhevc: %+v (%v), erwartet NichtAngefasst", ergebnis, err)
	}
	if gerufen {
		t.Error("VorDemWandeln gerufen, obwohl nichts gewandelt wird")
	}
}

// OhneUmpacken: wo CloudForge umpacken würde, bleibt das Original, ohne dass
// ffmpeg oder ffprobe laufen.
func TestOhneUmpackenBleibtDasOriginal(t *testing.T) {
	ctx := context.Background()
	e := Standard()
	e.FFmpegPfad, e.FFprobePfad = "gibt-es-nicht-ffmpeg", "gibt-es-nicht-ffprobe"
	serie := VideoInfo{Pfad: "serie.mkv", VideoCodec: "hevc", Tonspuren: []Tonspur{{Codec: "ac3", Kanaele: 6}}}
	m := &melderProbe{}
	gerufen := false
	a := Auftrag{Quelle: "gibt-es-nicht.mkv", Arbeitsplatz: t.TempDir(), Einstellungen: e, Melder: m,
		Kandidat: Kandidat{Info: serie, Grund: SchonZielBild}, OhneUmpacken: true, VorDemWandeln: func() { gerufen = true }}

	ergebnis, err := Verarbeiten(ctx, a)
	if err != nil || ergebnis.Ausgang != NichtAngefasst || ergebnis.Bleibt != BleibtSchon || ergebnis.Datei != "" ||
		!strings.HasSuffix(ergebnis.Grund, "Original bleibt") {
		t.Errorf("schon H.265: %+v (%v), erwartet NichtAngefasst mit BleibtSchon", ergebnis, err)
	}

	a.Kandidat = Kandidat{Info: serie}
	ergebnis, err = bildBehalten(ctx, a, warumBleibt{"lohnt nicht umzuwandeln: Test", BleibtLohntNicht, -4}, func() { gerufen = true })
	if err != nil || ergebnis.Ausgang != NichtAngefasst || ergebnis.Bleibt != BleibtLohntNicht || ergebnis.Ersparnis != -4 {
		t.Errorf("lohnt nicht: %+v (%v), erwartet NichtAngefasst mit BleibtLohntNicht", ergebnis, err)
	}
	if gerufen || m.staende != 0 {
		t.Errorf("es wurde gewandelt: VorDemWandeln %v, %d Stände", gerufen, m.staende)
	}
}

// Wird nur umgepackt, misst Verarbeiten nicht: Schritt 2 entfällt. Hier
// scheitert das Umpacken an der fehlenden Quelle — als Fehlschlag mit Teil.
func TestVerarbeitenOhneMessungBeimUmpacken(t *testing.T) {
	e := Standard()
	e.FFprobePfad = "gibt-es-nicht-ffprobe"
	m := &melderProbe{}
	info := VideoInfo{Pfad: "serie.mkv", VideoCodec: "hevc", Tonspuren: []Tonspur{{Codec: "aac", Kanaele: 2}}}
	_, err := Verarbeiten(context.Background(), Auftrag{Quelle: "gibt-es-nicht.mkv", Arbeitsplatz: t.TempDir(),
		Kandidat: Kandidat{Info: info, Grund: SchonZielBild}, Einstellungen: e, Melder: m})
	var fs *Fehlschlag
	if !errors.As(err, &fs) || fs.Teil != "Vor dem Umpacken" {
		t.Fatalf("Fehlschlag \"Vor dem Umpacken\" erwartet, bekommen %v", err)
	}
	if len(m.schritte) != 1 || m.schritte[0] != "2/5 Qualitaet messen" || len(m.fertig) != 1 || m.fertig[0] != "entfaellt" {
		t.Errorf("Schritte %v, fertig %v", m.schritte, m.fertig)
	}
	if m.messungen != 0 {
		t.Errorf("%d Messungen, obwohl nur umgepackt wird", m.messungen)
	}
}

// Vorbereiten stellt die Einstellungen auf die Datei ein: was immer
// umgewandelt wird, braucht keine Mindestersparnis; nur umpacken ändert nichts.
func TestVorbereitenStelltEin(t *testing.T) {
	e := Standard()
	m := &melderProbe{}
	mpeg2 := VideoInfo{Pfad: "dvd.mpg", VideoCodec: "mpeg2video", FPS: 25, Breite: 1280, Hoehe: 720}
	neu := Vorbereiten(Kandidat{Info: mpeg2, ImmerUmwandeln: true}, e, "dvd.mpg", m)
	if !neu.ImmerUmwandeln {
		t.Error("MPEG-2: ImmerUmwandeln erwartet")
	}
	if len(m.zeilen) != 1 || !strings.Contains(m.zeilen[0], "wird immer nach") {
		t.Errorf("Zeilen %q", m.zeilen)
	}
	m = &melderProbe{}
	gleich := Vorbereiten(Kandidat{Info: VideoInfo{Pfad: "a.mkv", VideoCodec: "hevc"}, Grund: SchonZielBild}, e, "a.mkv", m)
	if gleich.ImmerUmwandeln || len(m.zeilen) != 0 {
		t.Errorf("nur umpacken darf nichts einstellen: %v, %q", gleich.ImmerUmwandeln, m.zeilen)
	}
}

// wertemelderProbe hält zusätzlich die Werte fest.
type wertemelderProbe struct {
	melderProbe
	gewaehlt     []AutoCQErgebnis
	vorhergesagt []float64
}

func (m *wertemelderProbe) Gewaehlt(a AutoCQErgebnis) { m.gewaehlt = append(m.gewaehlt, a) }
func (m *wertemelderProbe) Vorhergesagt(prozent float64) {
	m.vorhergesagt = append(m.vorhergesagt, prozent)
}

// Der ganze Ablauf einer geholten Datei mit echtem ffmpeg: messen, die
// Grössenprobe, umwandeln, prüfen. Ein Wertemelder bekommt den gewählten CRF
// und die Vorhersage als Werte. Dauert etwa eine Minute.
func TestVerarbeitenMitEchtemFFmpeg(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ctx := context.Background()
	ordner := t.TempDir()
	quelle := filepath.Join(ordner, "film.mkv")
	// Fast ohne Verlust gespeichert: Umwandeln lohnt sich sicher.
	if aus, err := exec.Command(ffmpeg, "-nostdin", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=1280x720:rate=25:duration=32", "-f", "lavfi", "-i", "sine=duration=32",
		"-c:v", "libx264", "-preset", "ultrafast", "-crf", "8", "-c:a", "ac3", "-ac", "6", "-shortest", quelle).CombinedOutput(); err != nil {
		t.Fatalf("Quelle nicht erzeugbar: %v (%s)", err, aus)
	}
	e := Standard()
	e.FFmpegPfad, e.FFprobePfad = ffmpeg, ffprobe
	e.Container = ContainerMP4
	CodecWerteAnwenden(&e)
	info, err := KopfdatenLesen(ffprobe, quelle)
	if err != nil {
		t.Fatal(err)
	}
	k := InhaltPruefen(info, e)
	if !k.Lohnt() {
		t.Fatalf("Quelle lohnt nicht: %q", k.Grund)
	}
	m := &wertemelderProbe{}
	e = Vorbereiten(k, e, quelle, m)
	ergebnis, err := Verarbeiten(ctx, Auftrag{Quelle: quelle, Arbeitsplatz: t.TempDir(), Kandidat: k, Einstellungen: e,
		Melder: m, OhneUmpacken: true})
	if err != nil {
		t.Fatal(err)
	}
	if ergebnis.Ausgang != Umgewandelt || ergebnis.Endung != EndungMP4 || ergebnis.Bytes <= 0 || ergebnis.Bytes != DateiGroesse(ergebnis.Datei) {
		t.Fatalf("Ergebnis %+v", ergebnis)
	}
	if len(m.gewaehlt) != 1 || m.gewaehlt[0].CRF != ergebnis.AutoCQ.CRF || m.gewaehlt[0].CRF <= 0 {
		t.Errorf("gewählt %+v, umgewandelt mit CRF %d", m.gewaehlt, ergebnis.AutoCQ.CRF)
	}
	if len(m.vorhergesagt) > 1 || len(m.vorhergesagt) == 1 && m.vorhergesagt[0] < e.MindestErsparnisProzent {
		t.Errorf("vorhergesagt %v", m.vorhergesagt)
	}
	if m.messungen < 2 || m.staende == 0 {
		t.Errorf("%d Messungen, %d Stände", m.messungen, m.staende)
	}
	if want := []string{"2/5 Qualitaet messen", "3/5 Umwandeln", "4/5 Pruefen"}; !slices.Equal(m.schritte[len(m.schritte)-2:], want[1:]) || m.schritte[0] != want[0] {
		t.Errorf("Schritte %v", m.schritte)
	}
	neu, err := KopfdatenLesen(ffprobe, ergebnis.Datei)
	if err != nil || neu.VideoCodec != CodecHEVC || neu.VideoKennung != "hvc1" || len(neu.Tonspuren) < 2 {
		t.Errorf("Ergebnis: %+v (%v)", neu, err)
	}
}

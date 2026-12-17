// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"errors"
	"fmt"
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
// Original stehen, statt nur umzupacken.
func TestBildBehaltenOhneFFmpeg(t *testing.T) {
	ctx := context.Background()
	aac := []Tonspur{{Codec: "aac", Kanaele: 2}}
	fertigeMP4 := VideoInfo{Pfad: "film.mp4", VideoCodec: "h264", Tonspuren: aac, GroesseBytes: 1 << 30}
	dolby := VideoInfo{Pfad: "film.mkv", VideoCodec: "hevc", DolbyVision: true, Tonspuren: aac}

	gerufen := false
	vorDemWandeln := func() { gerufen = true }
	auftrag := func(info VideoInfo, e Einstellungen) Auftrag {
		return Auftrag{Quelle: "gibt-es-nicht", Arbeitsplatz: t.TempDir(),
			Kandidat: Kandidat{Info: info}, Einstellungen: e, Melder: &melderProbe{}}
	}

	e := Standard()
	ergebnis, err := bildBehalten(ctx, auftrag(fertigeMP4, e), "lohnt nicht umzuwandeln: Test", vorDemWandeln)
	if err != nil || ergebnis.Ausgang != LiegtRichtig || ergebnis.Grund != "lohnt nicht umzuwandeln: Test" || ergebnis.Datei != "" {
		t.Errorf("fertige MP4: %+v (%v), erwartet LiegtRichtig", ergebnis, err)
	}

	ergebnis, err = bildBehalten(ctx, auftrag(dolby, e), "lohnt nicht umzuwandeln: Test", vorDemWandeln)
	if err != nil || ergebnis.Ausgang != NichtAngefasst || !strings.Contains(ergebnis.Grund, "Dolby Vision bliebe erhalten") {
		t.Errorf("Dolby Vision: %+v (%v), erwartet NichtAngefasst", ergebnis, err)
	}

	e.AV1NachHEVC = true
	ergebnis, err = bildBehalten(ctx, auftrag(fertigeMP4, e), "lohnt nicht umzuwandeln: Test", vorDemWandeln)
	if err != nil || ergebnis.Ausgang != NichtAngefasst || !strings.Contains(ergebnis.Grund, "das Bild bliebe AV1") {
		t.Errorf("av1nachhevc: %+v (%v), erwartet NichtAngefasst", ergebnis, err)
	}
	if gerufen {
		t.Error("VorDemWandeln gerufen, obwohl nichts gewandelt wird")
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

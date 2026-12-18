// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Mit echtem FFmpeg (SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE):
// ein MKV mit AC3 5.1 (deutsch), AAC Stereo (englisch) und einem Untertitel
// wird zerlegt und wieder zusammengefügt.
func TestZerlegenUndZusammenfuegenEcht(t *testing.T) {
	w := Werkzeuge{FFmpeg: os.Getenv("SHRINKFORGE_TEST_FFMPEG"), FFprobe: os.Getenv("SHRINKFORGE_TEST_FFPROBE")}
	if w.FFmpeg == "" || w.FFprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG/FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	film := testfilm(t, w, ordner)
	ctx := context.Background()
	d, err := Lesen(ctx, w, film)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Spuren) != 3 || d.Spuren[0].Resolve != "AAC 5.1" || d.Spuren[1].Resolve != "kopiert" {
		t.Fatalf("Spuren %+v", d.Spuren)
	}
	var zeilen []string
	dateien, fehler := Zerlegen(ctx, w, d, Wahl{Stereo: []int{0}}, StandardPhrasen, Melder{Zeile: func(s string) { zeilen = append(zeilen, s) }})
	if len(fehler) > 0 {
		t.Fatalf("%v\n%s", fehler, strings.Join(zeilen, "\n"))
	}
	var namen []string
	for _, f := range dateien {
		namen = append(namen, filepath.Base(f))
	}
	sort.Strings(namen)
	want := "Mein Film.2024.NoSound.mp4 Mein Film.2024.eng.m4a Mein Film.2024.ger.m4a Mein Film.2024.ger.srt Mein Film.2024.ger.stereo.m4a"
	if strings.Join(namen, " ") != want {
		t.Fatalf("%v", namen)
	}
	stumm, _ := Lesen(ctx, w, filepath.Join(ordner, "Mein Film.2024.NoSound.mp4"))
	if stumm.Bild != "h264" || len(stumm.Spuren) != 0 {
		t.Errorf("stummes Bild %+v", stumm)
	}
	ger, _ := Lesen(ctx, w, filepath.Join(ordner, "Mein Film.2024.ger.m4a"))
	if len(ger.Spuren) != 1 || ger.Spuren[0].Codec != "aac" || ger.Spuren[0].Kanaele != 6 || ger.Spuren[0].Hz != 48000 {
		t.Errorf("deutscher Ton %+v", ger.Spuren)
	}
	text, _ := os.ReadFile(filepath.Join(ordner, "Mein Film.2024.ger.srt"))
	if !strings.Contains(string(text), "Hallo") || strings.Contains(string(text), "<i>") || strings.Contains(string(text), "XY") {
		t.Errorf("Untertitel nicht gereinigt: %q", text)
	}

	// Zusammenfügen als Auftrag aus dem ganzen Ordner.
	gruppen, _ := Gruppieren([]string{ordner})
	var g *Gruppe
	for i := range gruppen {
		if strings.HasSuffix(gruppen[i].Bild, ".NoSound.mp4") {
			g = &gruppen[i]
		}
	}
	if g == nil || !g.Bereit || len(g.Ton) != 3 || len(g.Untertitel) != 1 {
		t.Fatalf("Gruppe %+v (alle %+v)", g, gruppen)
	}
	ziel, err := Zusammenfuegen(ctx, w, g.Bild, g.Ton, g.Untertitel, "ger", StandardPhrasen, false, Melder{})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(ziel) != "Mein Film.2024.sub.mkv" {
		t.Errorf("Name %s", ziel)
	}
	fertig, err := Lesen(ctx, w, ziel)
	if err != nil {
		t.Fatal(err)
	}
	var standard []string
	for _, s := range fertig.Spuren {
		if s.Standard && s.Art == "ton" {
			standard = append(standard, s.Sprache)
		}
	}
	if fertig.Bild != "h264" || len(fertig.Spuren) != 4 || len(standard) != 1 || standard[0] != "ger" {
		t.Errorf("Ergebnis %+v", fertig)
	}
}

// testfilm: MKV mit AC3 5.1 (deutsch), AAC Stereo (englisch) und einem
// SRT-Untertitel mit Werbung und Kursivschrift.
func testfilm(t *testing.T, w Werkzeuge, ordner string) string {
	t.Helper()
	srt := filepath.Join(ordner, "quelle.srt")
	if err := os.WriteFile(srt, []byte("1\n00:00:00,500 --> 00:00:01,500\n<i>Hallo</i>\n\n2\n00:00:01,500 --> 00:00:02,000\nUntertitel: XY\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	film := filepath.Join(ordner, "Mein Film.2024.h264.mkv")
	aus, err := exec.Command(w.FFmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc=size=320x240:rate=25:duration=3",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=3", "-f", "lavfi", "-i", "sine=frequency=660:duration=3", "-i", srt,
		"-map", "0", "-map", "1", "-map", "2", "-map", "3",
		"-c:v", "libx264", "-preset", "ultrafast", "-c:a:0", "ac3", "-ac:a:0", "6", "-c:a:1", "aac", "-ac:a:1", "2", "-c:s", "srt",
		"-metadata:s:a:0", "language=deu", "-metadata:s:a:1", "language=eng", "-metadata:s:s:0", "language=ger", film).CombinedOutput()
	if err != nil {
		t.Fatalf("Testfilm: %v %s", err, aus)
	}
	if err := os.Remove(srt); err != nil {
		t.Fatal(err)
	}
	return film
}

// Split und Join wie NVENCForge -split/-join: alles 1:1, nichts gereinigt,
// keine Stereo-Mischung, das Ergebnis heisst .joined.mkv und trägt die
// Spuren unverändert.
func TestSplitUndJoinVerlustfreiEcht(t *testing.T) {
	w := Werkzeuge{FFmpeg: os.Getenv("SHRINKFORGE_TEST_FFMPEG"), FFprobe: os.Getenv("SHRINKFORGE_TEST_FFPROBE")}
	if w.FFmpeg == "" || w.FFprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG/FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	film := testfilm(t, w, ordner)
	ctx := context.Background()
	d, err := Lesen(ctx, w, film)
	if err != nil {
		t.Fatal(err)
	}
	dateien, fehler := Zerlegen(ctx, w, d, Wahl{Stereo: []int{0}, Verlustfrei: true}, StandardPhrasen, Melder{})
	if len(fehler) > 0 {
		t.Fatal(fehler)
	}
	var namen []string
	for _, f := range dateien {
		namen = append(namen, filepath.Base(f))
	}
	sort.Strings(namen)
	want := "Mein Film.2024.NoSound.mkv Mein Film.2024.eng.m4a Mein Film.2024.ger.ac3 Mein Film.2024.ger.srt"
	if strings.Join(namen, " ") != want {
		t.Fatalf("%v", namen)
	}
	text, _ := os.ReadFile(filepath.Join(ordner, "Mein Film.2024.ger.srt"))
	if !strings.Contains(string(text), "<i>Hallo</i>") || !strings.Contains(string(text), "XY") {
		t.Errorf("Untertitel verändert: %q", text)
	}
	ac3, _ := Lesen(ctx, w, filepath.Join(ordner, "Mein Film.2024.ger.ac3"))
	if len(ac3.Spuren) != 1 || ac3.Spuren[0].Codec != "ac3" || ac3.Spuren[0].Kanaele != 6 {
		t.Errorf("AC3 nicht 1:1: %+v", ac3.Spuren)
	}

	gruppen, _ := Gruppieren([]string{ordner})
	var g *Gruppe
	for i := range gruppen {
		if strings.HasSuffix(gruppen[i].Bild, ".NoSound.mkv") {
			g = &gruppen[i]
		}
	}
	if g == nil || len(g.Ton) != 2 || len(g.Untertitel) != 1 {
		t.Fatalf("Gruppe %+v (alle %+v)", g, gruppen)
	}
	ziel, err := Zusammenfuegen(ctx, w, g.Bild, g.Ton, g.Untertitel, "ger", StandardPhrasen, true, Melder{})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(ziel) != "Mein Film.2024.joined.mkv" {
		t.Errorf("Name %s", ziel)
	}
	fertig, err := Lesen(ctx, w, ziel)
	if err != nil {
		t.Fatal(err)
	}
	codecs := map[string]string{}
	for _, s := range fertig.Spuren {
		codecs[s.Art+"."+s.Sprache] = s.Codec
	}
	if fertig.Bild != "h264" || codecs["ton.ger"] != "ac3" || codecs["ton.eng"] != "aac" || codecs["untertitel.ger"] != "subrip" {
		t.Errorf("Ergebnis %+v", fertig)
	}
	text, _ = os.ReadFile(filepath.Join(ordner, "Mein Film.2024.ger.srt"))
	if !strings.Contains(string(text), "XY") {
		t.Errorf("Join hat den Untertitel gereinigt: %q", text)
	}
	// Ein zweiter Join macht nie das Ergebnis zum Bild.
	gruppen, _ = Gruppieren([]string{ordner})
	for _, g := range gruppen {
		if strings.HasSuffix(g.Bild, ".joined.mkv") {
			t.Errorf("Ergebnis als Bild: %+v", g)
		}
	}
}

// Die Kanäle landen für Resolve an der richtigen Stelle: 5.1(side) als AC3,
// Ton nur links hinten (SL), wird AAC 5.1 mit dem Ton auf Kanal 5 (BL), wie
// in NVENCForge (aformat mischt seitlich auf hinten um, nichts geht verloren).
func TestKanaeleAnDerRichtigenStelleEcht(t *testing.T) {
	w := Werkzeuge{FFmpeg: os.Getenv("SHRINKFORGE_TEST_FFMPEG"), FFprobe: os.Getenv("SHRINKFORGE_TEST_FFPROBE")}
	if w.FFmpeg == "" || w.FFprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG/FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	film := filepath.Join(ordner, "Kanal.mkv")
	still := "volume=0"
	if aus, err := exec.Command(w.FFmpeg, "-v", "error", "-f", "lavfi", "-i", "testsrc=size=160x120:rate=25:duration=2",
		"-f", "lavfi", "-i", "sine=f=440:d=2", "-filter_complex",
		"[1]asplit=6[a][b][c][d][e][f];[a]"+still+"[a0];[b]"+still+"[b0];[c]"+still+"[c0];[d]"+still+"[d0];[f]"+still+"[f0];"+
			"[a0][b0][c0][d0][e][f0]join=inputs=6:channel_layout=5.1(side)[o]",
		"-map", "0:v", "-map", "[o]", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "ac3", "-metadata:s:a:0", "language=ger", film).CombinedOutput(); err != nil {
		t.Fatalf("Testfilm: %v %s", err, aus)
	}
	ctx := context.Background()
	d, err := Lesen(ctx, w, film)
	if err != nil {
		t.Fatal(err)
	}
	if _, fehler := Zerlegen(ctx, w, d, Wahl{}, nil, Melder{}); len(fehler) > 0 {
		t.Fatal(fehler)
	}
	ton := filepath.Join(ordner, "Kanal.ger.m4a")
	aus, err := exec.Command(w.FFmpeg, "-hide_banner", "-i", ton, "-af", "astats=measure_perchannel=RMS_level:measure_overall=none", "-f", "null", "-").CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, aus)
	}
	var laut []string
	kanal := ""
	for _, z := range strings.Split(string(aus), "\n") {
		if _, nach, ok := strings.Cut(z, "Channel: "); ok {
			kanal = strings.TrimSpace(nach)
		}
		if _, nach, ok := strings.Cut(z, "RMS level dB: "); ok {
			if v := strings.TrimSpace(nach); v != "-inf" && !strings.HasPrefix(v, "-1") && !strings.HasPrefix(v, "-9") && !strings.HasPrefix(v, "-8") {
				laut = append(laut, kanal)
			}
		}
	}
	if strings.Join(laut, ",") != "5" {
		t.Errorf("Ton auf Kanal %v, erwartet nur 5 (hinten links)\n%s", laut, aus)
	}
	r, _ := Lesen(ctx, w, ton)
	if len(r.Spuren) != 1 || r.Spuren[0].Codec != "aac" || r.Spuren[0].Layout != "5.1" {
		t.Errorf("Ergebnis %+v", r.Spuren)
	}
}

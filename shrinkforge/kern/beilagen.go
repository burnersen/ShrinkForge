// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Beilagen (seit 0.27.0, Nutzerwunsch 11.12.2026): Bild-Untertitel von
// Blu-ray (PGS) und DVD (VobSub) passen nicht in eine MP4. Statt die Datei
// deswegen MKV zu lassen, kommen sie unverändert als eigene Datei neben das
// Ergebnis: "Film.ger.sup", erzwungene als "Film.ger.forced.sup". Infuse und
// VLC laden solche Dateien von selbst. PGS wird .sup, alles andere (VobSub,
// DVB) eine Matroska-Untertiteldatei .mks. Texterkennung (OCR) gibt es
// bewusst nicht (Nutzerentscheidung 11.12.2026): fehleranfällig, und die
// Datei daneben verliert nichts.

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// Beilage ist eine Bild-Untertitelspur, die als Datei neben ein MP4-Ergebnis
// kommt: das Programm kopiert Lokal neben das Ergebnis, mit Zusatz statt der
// Endung des Ergebnisses.
type Beilage struct {
	quelle int    // Nummer der Untertitelspur in der Quelle (0:s:N)
	Zusatz string // hinter den Namen des Ergebnisses: ".ger.forced.sup"
	Lokal  string // im Arbeitsplatz, gesetzt von beilagenSchreiben
}

// bildUntertitel: die Nummern der Untertitelspuren, die nicht in MP4 passen.
func bildUntertitel(info VideoInfo) []int {
	var nummern []int
	for nummer, codec := range info.UntertitelCodecs {
		if !mp4Untertitel[codec] {
			nummern = append(nummern, nummer)
		}
	}
	return nummern
}

// beilagenPlan: was neben ein MP4-Ergebnis kommt. Gleiche Namen werden
// durchgezählt (".ger.sup", ".ger.2.sup").
func beilagenPlan(info VideoInfo) []Beilage {
	var plan []Beilage
	vergeben := map[string]int{}
	for _, nummer := range bildUntertitel(info) {
		var teile []string
		if nummer < len(info.UntertitelSprachen) {
			if sprache := sprachCode(info.UntertitelSprachen[nummer]); sprache != "" {
				teile = append(teile, sprache)
			}
		}
		if nummer < len(info.UntertitelErzwungen) && info.UntertitelErzwungen[nummer] {
			teile = append(teile, "forced")
		}
		schluessel := strings.Join(teile, ".")
		vergeben[schluessel]++
		if n := vergeben[schluessel]; n > 1 {
			teile = append(teile, fmt.Sprint(n))
		}
		endung := ".mks"
		if info.UntertitelCodecs[nummer] == "hdmv_pgs_subtitle" {
			endung = ".sup"
		}
		zusatz := endung
		if len(teile) > 0 {
			zusatz = "." + strings.Join(teile, ".") + endung
		}
		plan = append(plan, Beilage{quelle: nummer, Zusatz: zusatz})
	}
	return plan
}

// BeilagenSchreiben zieht die Bild-Untertitel einer geholten Datei für ein
// MP4-Ergebnis in den Arbeitsplatz (beilagenPlan, beilagenSchreiben).
func BeilagenSchreiben(ctx context.Context, quelle, arbeitsplatz string, info VideoInfo, e Einstellungen) ([]Beilage, error) {
	return beilagenSchreiben(ctx, quelle, arbeitsplatz, beilagenPlan(info), e)
}

// beilagenSchreiben zieht die Spuren in einem einzigen ffmpeg-Lauf aus der
// lokalen Quelle, unverändert. Ohne Beilagen geschieht nichts.
func beilagenSchreiben(ctx context.Context, quelle, arbeitsplatz string, plan []Beilage, e Einstellungen) ([]Beilage, error) {
	if len(plan) == 0 {
		return nil, nil
	}
	args := []string{"-nostdin", "-y", "-i", quelle}
	for i := range plan {
		plan[i].Lokal = filepath.Join(arbeitsplatz, fmt.Sprintf("Beilage%d%s", i+1, filepath.Ext(plan[i].Zusatz)))
		args = append(args, "-map", fmt.Sprintf("0:s:%d", plan[i].quelle), "-c", "copy")
		if strings.HasSuffix(plan[i].Zusatz, ".mks") {
			args = append(args, "-f", "matroska")
		}
		args = append(args, plan[i].Lokal)
	}
	if _, err := ffmpegLaufen(ctx, e.FFmpegPfad, args, 0, nil); err != nil {
		return nil, fmt.Errorf("Bild-Untertitel nicht herauslösbar: %w", err)
	}
	for _, b := range plan {
		if DateiGroesse(b.Lokal) == 0 {
			return nil, fmt.Errorf("Bild-Untertitel %d ist leer herausgekommen", b.quelle+1)
		}
	}
	return plan, nil
}

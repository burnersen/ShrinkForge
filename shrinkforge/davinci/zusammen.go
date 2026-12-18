// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// Zusammenfuegen macht aus dem Bild (aus Resolve oder NAME.NoSound.mp4), den
// Tonspuren und Untertiteln eine MKV neben dem Bild: NAME.sub.mkv. Alles wird
// 1:1 kopiert. Ohne Tondateien behält das Bild seinen eigenen Ton. Sprachen
// kommen aus den Namen (NAME.ger.m4a, NAME.eng.forced.srt), der Standardton
// ist der in hauptsprache (sonst der erste). Scheitert es an den
// Untertiteln, wird es ohne sie noch einmal versucht.
//
// verlustfrei (Join wie NVENCForge -join): kein Reiniger, das Ergebnis heisst
// NAME.joined.mkv; sonst gleich.
func Zusammenfuegen(ctx context.Context, w Werkzeuge, bild string, ton, untertitel []string, hauptsprache string, phrasen []string, verlustfrei bool, m Melder) (string, error) {
	d, err := Lesen(ctx, w, bild)
	if err != nil {
		return "", err
	}
	if d.Bild == "" {
		return "", errors.New("in " + filepath.Base(bild) + " ist kein Bild")
	}
	for _, u := range untertitel {
		if !verlustfrei && strings.EqualFold(filepath.Ext(u), ".srt") {
			if weg, err := SRTDateiReinigen(u, phrasen); err == nil && weg > 0 {
				m.zeile("Reiniger: %d Zeile(n) aus %s entfernt", weg, filepath.Base(u))
			}
		}
	}
	endung := ".sub.mkv"
	if verlustfrei {
		endung = ".joined.mkv"
	}
	ziel, err := freierName(filepath.Join(filepath.Dir(bild), stamm(filepath.Base(bild))+endung))
	if err != nil {
		return "", err
	}
	m.zeile("Füge zusammen: %s + %d Ton + %d Untertitel -> %s", filepath.Base(bild), len(ton), len(untertitel), filepath.Base(ziel))
	err = w.ffmpeg(ctx, m, d.Dauer, ziel, zusammenArgs(bild, ton, untertitel, d, Sprache(hauptsprache), ziel)...)
	if err == nil || errors.Is(err, ErrAbgebrochen) || len(untertitel) == 0 {
		return ziel, err
	}
	m.zeile("Mit Untertiteln ging es nicht (%v), versuche es ohne.", err)
	if err := w.ffmpeg(ctx, m, d.Dauer, ziel, zusammenArgs(bild, ton, nil, d, Sprache(hauptsprache), ziel)...); err != nil {
		return "", err
	}
	m.zeile("ACHTUNG: %s ist ohne Untertitel zusammengefügt.", filepath.Base(ziel))
	return ziel, nil
}

// zusammenArgs baut den ffmpeg-Aufruf.
func zusammenArgs(bild string, ton, untertitel []string, d Datei, hauptsprache, ziel string) []string {
	args := []string{"-i", bild}
	for _, t := range ton {
		args = append(args, "-i", t)
	}
	for _, u := range untertitel {
		args = append(args, "-i", u)
	}
	args = append(args, "-map", "0:V:0")
	if len(ton) > 0 {
		for i := range ton {
			args = append(args, "-map", fmt.Sprintf("%d:a:0", i+1))
		}
	} else {
		args = append(args, "-map", "0:a?")
	}
	for i := range untertitel {
		args = append(args, "-map", fmt.Sprintf("%d:s:0", 1+len(ton)+i))
	}
	args = append(args, "-c", "copy", "-avoid_negative_ts", "make_zero", "-disposition:v:0", "default")

	standard := 0
	for i, t := range ton {
		if SpracheAusName(t) == hauptsprache {
			standard = i
			break
		}
	}
	for i, t := range ton {
		args = append(args, fmt.Sprintf("-metadata:s:a:%d", i), "language="+SpracheAusName(t))
		wert := "0"
		if i == standard {
			wert = "default"
		}
		args = append(args, fmt.Sprintf("-disposition:a:%d", i), wert)
	}
	for i, u := range untertitel {
		args = append(args, fmt.Sprintf("-metadata:s:s:%d", i), "language="+SpracheAusName(u))
		erzwungen, sdh := untertitelMarken(u)
		wert := "0"
		switch {
		case erzwungen:
			wert = "forced"
		case sdh:
			wert = "hearing_impaired"
		}
		args = append(args, fmt.Sprintf("-disposition:s:%d", i), wert)
	}
	return append(args, ziel)
}

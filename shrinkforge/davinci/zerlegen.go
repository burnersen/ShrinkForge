// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Wahl sagt, welche Spuren herauskommen. Die Zahlen sind Spur.Nummer.
// Ton == nil heisst: alle Tonspuren; Untertitel == nil: alle Untertitel.
// Stereo: diese Tonspuren zusätzlich als Stereo-Mischung (nur auf Wunsch).
type Wahl struct {
	Ton        []int `json:"ton"`
	Stereo     []int `json:"stereo,omitempty"`
	Untertitel []int `json:"untertitel"`
	// Verlustfrei (Split wie NVENCForge -split): alles 1:1 in seinen eigenen
	// Behälter, nichts neu gemacht, nichts gereinigt, keine Stereo-Mischung.
	Verlustfrei bool `json:"verlustfrei,omitempty"`
}

func enthaelt(liste []int, n int) bool {
	for _, x := range liste {
		if x == n {
			return true
		}
	}
	return false
}

// Zerlegen nimmt d auseinander, alles neben das Original. Die Ergebnisse
// kommen zurück; ein einzelner Fehler bei einer Spur bricht nicht alles ab,
// sondern steht in fehler. Das Original bleibt immer unberührt.
func Zerlegen(ctx context.Context, w Werkzeuge, d Datei, wahl Wahl, phrasen []string, m Melder) (dateien []string, fehler []error) {
	ordner := filepath.Dir(d.Pfad)
	name := stamm(filepath.Base(d.Pfad))
	if d.Bild == "" {
		return nil, []error{errors.New("kein Bild in der Datei")}
	}

	// Das Bild: unberührt, ohne Ton und Untertitel. Für Resolve immer MP4,
	// verlustfrei im Behälter der Quelle (MKV nimmt jeden Codec).
	behaelter := ".mp4"
	if wahl.Verlustfrei {
		behaelter = verlustfreiBildBehaelter(d.Pfad)
	}
	bild, err := freierName(filepath.Join(ordner, name+".NoSound"+behaelter))
	if err != nil {
		return nil, []error{err}
	}
	m.zeile("Bild (kopiert, unverändert): %s", filepath.Base(bild))
	args := []string{"-i", d.Pfad, "-map", "0:V:0", "-c:v", "copy", "-an", "-sn", "-dn",
		// Viele Quellen beginnen mit einem negativen Zeitstempel; 1:1 kopiert
		// liesse sich das stumme Bild sonst nicht wieder zusammenfügen
		// (NVENCForge, writeNoSoundVideoLossless). Das Bild bleibt unberührt.
		"-avoid_negative_ts", "make_zero"}
	if behaelter == ".mp4" {
		if d.Bild == "hevc" {
			args = append(args, "-tag:v", "hvc1") // so spielt es auch auf dem Mac
		}
		args = append(args, "-movflags", "+faststart")
	}
	args = append(args, bild)
	if err := w.ffmpeg(ctx, m, d.Dauer, bild, args...); err != nil {
		return nil, []error{fmt.Errorf("Bild: %w", err)}
	}
	dateien = append(dateien, bild)

	namen := spurNamen{}
	for _, s := range d.Spuren {
		if ctx.Err() != nil {
			return dateien, append(fehler, ErrAbgebrochen)
		}
		var neu []string
		var err error
		switch {
		case s.Art == "ton" && (wahl.Ton == nil || enthaelt(wahl.Ton, s.Nummer)):
			neu, err = w.tonHeraus(ctx, d, s, ordner, name, namen, wahl.Verlustfrei, m)
			if err == nil && !wahl.Verlustfrei && enthaelt(wahl.Stereo, s.Nummer) && s.Kanaele > 2 {
				var stereo string
				stereo, err = w.stereoHeraus(ctx, d, s, ordner, name, namen, m)
				if stereo != "" {
					neu = append(neu, stereo)
				}
			}
		case s.Art == "untertitel" && wahl.Verlustfrei && (wahl.Untertitel == nil || enthaelt(wahl.Untertitel, s.Nummer)):
			neu, err = w.untertitelVerlustfrei(ctx, d, s, ordner, name, namen, m)
		case s.Art == "untertitel" && !s.Unbrauchbar && (wahl.Untertitel == nil || enthaelt(wahl.Untertitel, s.Nummer)):
			neu, err = w.untertitelHeraus(ctx, d, s, ordner, name, namen, phrasen, m)
		default:
			continue
		}
		dateien = append(dateien, neu...)
		if err != nil {
			fehler = append(fehler, fmt.Errorf("%s %d (%s): %w", s.Art, s.Nummer+1, s.Sprache, err))
		}
	}
	return dateien, fehler
}

func (w Werkzeuge) tonHeraus(ctx context.Context, d Datei, s Spur, ordner, name string, namen spurNamen, verlustfrei bool, m Melder) ([]string, error) {
	teil := namen.naechster("ton." + s.Sprache)
	teil = strings.TrimPrefix(teil, "ton.")
	quelle := []string{"-i", d.Pfad, "-map", fmt.Sprintf("0:a:%d", s.Nummer), "-vn", "-sn", "-dn"}
	if verlustfrei || !tonNeuMachen(s) {
		endung := tonEndung(s.Codec)
		if verlustfrei {
			endung = verlustfreiTonEndung(s.Codec)
		}
		ziel, err := freierName(filepath.Join(ordner, fmt.Sprintf("%s.%s.%s", name, teil, endung)))
		if err != nil {
			return nil, err
		}
		m.zeile("Ton %d (%s, %s): kopiert -> %s", s.Nummer+1, s.Sprache, s.Codec, filepath.Base(ziel))
		args := append(quelle, "-c:a", "copy")
		if endung == "wav" {
			args = append(args, "-rf64", "auto")
		}
		return []string{ziel}, w.ffmpeg(ctx, m, d.Dauer, ziel, append(args, ziel)...)
	}
	ziel, err := freierName(filepath.Join(ordner, fmt.Sprintf("%s.%s.m4a", name, teil)))
	if err != nil {
		return nil, err
	}
	_, kbps := aacWerte(s.Kanaele)
	m.zeile("Ton %d (%s, %s %s): %s %d kbit/s -> %s", s.Nummer+1, s.Sprache, s.Codec, s.Layout, s.Resolve, kbps, filepath.Base(ziel))
	args := append(quelle, "-c:a", "aac", "-b:a", fmt.Sprintf("%dk", kbps), "-filter:a", resolveFilter, ziel)
	return []string{ziel}, w.ffmpeg(ctx, m, d.Dauer, ziel, args...)
}

func (w Werkzeuge) stereoHeraus(ctx context.Context, d Datei, s Spur, ordner, name string, namen spurNamen, m Melder) (string, error) {
	teil := strings.TrimPrefix(namen.naechster("stereo."+s.Sprache), "stereo.")
	ziel, err := freierName(filepath.Join(ordner, fmt.Sprintf("%s.%s.stereo.m4a", name, teil)))
	if err != nil {
		return "", err
	}
	_, kbps := aacWerte(2)
	m.zeile("Ton %d als Stereo-Mischung -> %s", s.Nummer+1, filepath.Base(ziel))
	return ziel, w.ffmpeg(ctx, m, d.Dauer, ziel, "-i", d.Pfad, "-map", fmt.Sprintf("0:a:%d", s.Nummer),
		"-vn", "-sn", "-dn", "-c:a", "aac", "-b:a", fmt.Sprintf("%dk", kbps),
		"-filter:a", "aformat=sample_rates=48000:channel_layouts=stereo", ziel)
}

func (w Werkzeuge) untertitelHeraus(ctx context.Context, d Datei, s Spur, ordner, name string, namen spurNamen, phrasen []string, m Melder) ([]string, error) {
	teil := s.Sprache
	if s.Erzwungen {
		teil += ".forced"
	}
	if s.Hoergesch {
		teil += ".sdh"
	}
	teil = strings.TrimPrefix(namen.naechster("ut."+teil), "ut.")
	ziel, err := freierName(filepath.Join(ordner, fmt.Sprintf("%s.%s.%s", name, teil, s.Resolve)))
	if err != nil {
		return nil, err
	}
	codec := "copy"
	if s.Resolve == "srt" {
		codec = "srt"
	}
	m.zeile("Untertitel %d (%s, %s) -> %s", s.Nummer+1, s.Sprache, s.Codec, filepath.Base(ziel))
	err = w.ffmpeg(ctx, m, d.Dauer, ziel, "-i", d.Pfad, "-map", fmt.Sprintf("0:s:%d", s.Nummer), "-c:s", codec, ziel)
	if err != nil {
		if s.Resolve == "idx" {
			_ = os.Remove(strings.TrimSuffix(ziel, ".idx") + ".sub")
		}
		return nil, err
	}
	neu := []string{ziel}
	if s.Resolve == "idx" {
		neu = append(neu, strings.TrimSuffix(ziel, ".idx")+".sub")
	}
	if s.Resolve == "srt" {
		if weg, err := SRTDateiReinigen(ziel, phrasen); err != nil {
			m.zeile("  Reiniger: %v (Untertitel bleibt ungereinigt)", err)
		} else if weg > 0 {
			m.zeile("  Reiniger: %d Zeile(n) entfernt", weg)
		}
	}
	return neu, nil
}

// untertitelVerlustfrei zieht einen Untertitel 1:1 heraus, ungereinigt, in
// seinem eigenen Format (NVENCForge, extractSubsLossless).
func (w Werkzeuge) untertitelVerlustfrei(ctx context.Context, d Datei, s Spur, ordner, name string, namen spurNamen, m Melder) ([]string, error) {
	endung, codec := verlustfreiUntertitel(s.Codec)
	if endung == "" {
		return nil, fmt.Errorf("Format %s lässt sich nicht einzeln speichern", s.Codec)
	}
	teil := s.Sprache
	if s.Erzwungen {
		teil += ".forced"
	}
	if s.Hoergesch {
		teil += ".sdh"
	}
	teil = strings.TrimPrefix(namen.naechster("ut."+teil), "ut.")
	ziel, err := freierName(filepath.Join(ordner, fmt.Sprintf("%s.%s.%s", name, teil, endung)))
	if err != nil {
		return nil, err
	}
	m.zeile("Untertitel %d (%s, %s): kopiert -> %s", s.Nummer+1, s.Sprache, s.Codec, filepath.Base(ziel))
	if err := w.ffmpeg(ctx, m, d.Dauer, ziel, "-i", d.Pfad, "-map", fmt.Sprintf("0:s:%d", s.Nummer), "-c:s", codec, ziel); err != nil {
		if endung == "idx" {
			_ = os.Remove(strings.TrimSuffix(ziel, ".idx") + ".sub")
		}
		return nil, err
	}
	if endung == "idx" {
		return []string{ziel, strings.TrimSuffix(ziel, ".idx") + ".sub"}, nil
	}
	return []string{ziel}, nil
}

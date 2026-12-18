// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// Melder erfährt, was gerade geschieht. Beide dürfen nil sein.
type Melder struct {
	Zeile  func(text string)
	Anteil func(anteil float64) // 0 bis 1 des laufenden Schritts
}

func (m Melder) zeile(format string, args ...any) {
	if m.Zeile != nil {
		m.Zeile(fmt.Sprintf(format, args...))
	}
}

func (m Melder) anteil(a float64) {
	if m.Anteil != nil {
		m.Anteil(min(max(a, 0), 1))
	}
}

// ErrAbgebrochen: der Lauf wurde angehalten.
var ErrAbgebrochen = errors.New("abgebrochen")

// ffmpeg führt einen Lauf aus und meldet den Fortschritt über die Dauer.
// Scheitert er, ist ziel (wenn nicht leer) wieder weg.
func (w Werkzeuge) ffmpeg(ctx context.Context, m Melder, dauer float64, ziel string, args ...string) error {
	alle := append([]string{"-hide_banner", "-nostdin", "-nostats", "-loglevel", "error", "-progress", "pipe:1", "-y"}, args...)
	b := w.befehl(ctx, w.FFmpeg, alle...)
	var fehler bytes.Buffer
	b.Stderr = &fehler
	aus, err := b.StdoutPipe()
	if err != nil {
		return err
	}
	if err := b.Start(); err != nil {
		return fmt.Errorf("ffmpeg startet nicht: %w", err)
	}
	fortschrittLesen(aus, dauer, m) // bis ffmpeg seine Ausgabe schliesst
	err = b.Wait()
	if err != nil {
		if ziel != "" {
			_ = os.Remove(ziel)
		}
		if ctx.Err() != nil {
			return ErrAbgebrochen
		}
		return fmt.Errorf("ffmpeg: %s", letzteZeile(fehler.String(), err))
	}
	m.anteil(1)
	return nil
}

// fortschrittLesen wertet "out_time_us=" von -progress aus.
func fortschrittLesen(r io.Reader, dauer float64, m Melder) {
	leser := bufio.NewScanner(r)
	for leser.Scan() {
		wert, ok := strings.CutPrefix(leser.Text(), "out_time_us=")
		if !ok || dauer <= 0 {
			continue
		}
		if us, err := strconv.ParseFloat(wert, 64); err == nil && us > 0 {
			m.anteil(us / 1e6 / dauer)
		}
	}
	_, _ = io.Copy(io.Discard, r) // den Rest nicht stauen lassen
}

func letzteZeile(text string, err error) string {
	zeilen := strings.Split(strings.TrimSpace(text), "\n")
	if l := strings.TrimSpace(zeilen[len(zeilen)-1]); l != "" {
		return l
	}
	return err.Error()
}

// freierName: ist pfad belegt, kommt NAME.2.EXT, NAME.3.EXT ... Nie überschreiben.
func freierName(pfad string) (string, error) {
	if _, err := os.Lstat(pfad); errors.Is(err, os.ErrNotExist) {
		return pfad, nil
	}
	punkt := strings.LastIndex(pfad, ".")
	if punkt < 0 {
		punkt = len(pfad)
	}
	for n := 2; n <= 99; n++ {
		kandidat := fmt.Sprintf("%s.%d%s", pfad[:punkt], n, pfad[punkt:])
		if _, err := os.Lstat(kandidat); errors.Is(err, os.ErrNotExist) {
			return kandidat, nil
		}
	}
	return "", fmt.Errorf("kein freier Name für %s", pfad)
}

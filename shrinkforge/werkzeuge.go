// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// ffmpeg und ffprobe für Windows (seit 1.0.0): ein Klick in der Oberfläche
// holt das gepinnte Paket von gyan.dev, genau das, das auch CryptBridge-v2
// nimmt (Grösse und SHA-256 fest, erst der eigene Spiegel, dann die Quelle),
// und packt nur ffmpeg.exe und ffprobe.exe aus. Unter Linux richtet der
// Installer ffmpeg ein (BtbN), dort gibt es hier nichts zu holen.

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// WerkzeugPaket ist ein gepinntes ffmpeg-Paket.
type WerkzeugPaket struct {
	Fassung string
	Groesse int64
	SHA256  string
	Quellen []string // der Reihe nach versucht
	FFmpeg  string   // Name im Paket, am Ende des Pfads
	FFprobe string
}

// ffmpegPaket: gyan.dev "full build" 9.0.2 (libvmaf, libx265, libsvtav1,
// NVENC). Werte wie runtime.json von CryptBridge-v2, dessen Release
// "ffmpeg-9.0.2" der Spiegel ist. Läuft auch auf Windows ARM64 (Emulation).
var ffmpegPaket = WerkzeugPaket{
	Fassung: "9.0.2 (gyan.dev)",
	Groesse: 257736868,
	SHA256:  "759d0a9831c436a0eb331ad36f236c06cb04aaa0005da46571f0e9d3d9206f6b",
	Quellen: []string{
		"https://github.com/burnersen/cryptbridge-v2/releases/download/ffmpeg-9.0.2/ffmpeg-9.0.2-full_build.zip",
		"https://github.com/GyanD/codexffmpeg/releases/download/9.0.2/ffmpeg-9.0.2-full_build.zip",
	},
	FFmpeg:  "/bin/ffmpeg.exe",
	FFprobe: "/bin/ffprobe.exe",
}

// werkzeugeLadbar: nur unter Windows holt das Programm ffmpeg selbst.
var werkzeugeLadbar = runtime.GOOS == "windows"

// ffmpegFassung nennt die Seite neben dem Knopf.
var ffmpegFassung = func() string {
	if werkzeugeLadbar {
		return ffmpegPaket.Fassung
	}
	return ""
}()

// WerkzeugeHolen lädt das Paket nach ordner, prüft es und packt ffmpeg und
// ffprobe aus. Zurück kommen ihre Pfade. Nichts Halbes bleibt liegen.
func WerkzeugeHolen(ctx context.Context, ordner string, paket WerkzeugPaket, melde func(float64)) (ffmpeg, ffprobe string, err error) {
	if err := os.MkdirAll(ordner, 0o755); err != nil {
		return "", "", err
	}
	zipPfad := filepath.Join(ordner, "ffmpeg-download.zip")
	defer os.Remove(zipPfad)

	var fehler []string
	geladen := false
	for _, quelle := range paket.Quellen {
		err := paketLaden(ctx, quelle, zipPfad, paket, melde)
		if err == nil {
			geladen = true
			break
		}
		if ctx.Err() != nil {
			return "", "", ctx.Err()
		}
		fehler = append(fehler, err.Error())
	}
	if !geladen {
		return "", "", fmt.Errorf("ffmpeg nicht ladbar: %s", strings.Join(fehler, "; "))
	}

	ffmpeg = filepath.Join(ordner, filepath.Base(paket.FFmpeg))
	ffprobe = filepath.Join(ordner, filepath.Base(paket.FFprobe))
	if err := auspacken(zipPfad, map[string]string{paket.FFmpeg: ffmpeg, paket.FFprobe: ffprobe}); err != nil {
		return "", "", err
	}
	return ffmpeg, ffprobe, nil
}

// paketLaden lädt eine Quelle nach ziel und prüft Grösse und SHA-256.
func paketLaden(ctx context.Context, quelle, ziel string, paket WerkzeugPaket, melde func(float64)) error {
	anfrage, err := http.NewRequestWithContext(ctx, http.MethodGet, quelle, nil)
	if err != nil {
		return err
	}
	antwort, err := http.DefaultClient.Do(anfrage)
	if err != nil {
		return err
	}
	defer antwort.Body.Close()
	if antwort.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", quelle, antwort.Status)
	}

	datei, err := os.Create(ziel)
	if err != nil {
		return err
	}
	summe := sha256.New()
	zaehler := &mitzaehler{gesamt: paket.Groesse, melde: melde}
	// Ein Byte mehr als erwartet reicht, um eine falsche Grösse zu erkennen.
	n, err := io.Copy(io.MultiWriter(datei, summe, zaehler), io.LimitReader(antwort.Body, paket.Groesse+1))
	if schliessen := datei.Close(); err == nil {
		err = schliessen
	}
	if err != nil {
		return err
	}
	if n != paket.Groesse {
		return fmt.Errorf("%s: %d Bytes statt %d", quelle, n, paket.Groesse)
	}
	if hex.EncodeToString(summe.Sum(nil)) != paket.SHA256 {
		return fmt.Errorf("%s: Prüfsumme stimmt nicht", quelle)
	}
	return nil
}

type mitzaehler struct {
	gesamt, bisher int64
	melde          func(float64)
}

func (m *mitzaehler) Write(b []byte) (int, error) {
	m.bisher += int64(len(b))
	if m.melde != nil && m.gesamt > 0 {
		m.melde(min(float64(m.bisher)/float64(m.gesamt), 1))
	}
	return len(b), nil
}

// auspacken holt aus dem ZIP die Einträge, deren Pfad auf einen Schlüssel von
// ziele endet, und legt sie erst neben dem Ziel an, dann an ihren Platz.
func auspacken(zipPfad string, ziele map[string]string) error {
	archiv, err := zip.OpenReader(zipPfad)
	if err != nil {
		return err
	}
	defer archiv.Close()
	gefunden := map[string]bool{}
	for _, eintrag := range archiv.File {
		for endung, ziel := range ziele {
			if gefunden[endung] || !strings.HasSuffix(eintrag.Name, endung) {
				continue
			}
			if err := eintragSchreiben(eintrag, ziel); err != nil {
				return err
			}
			gefunden[endung] = true
		}
	}
	for endung := range ziele {
		if !gefunden[endung] {
			return errors.New("im Paket fehlt " + endung)
		}
	}
	return nil
}

func eintragSchreiben(eintrag *zip.File, ziel string) error {
	quelle, err := eintrag.Open()
	if err != nil {
		return err
	}
	defer quelle.Close()
	neu := ziel + ".neu"
	datei, err := os.OpenFile(neu, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(datei, quelle)
	if schliessen := datei.Close(); err == nil {
		err = schliessen
	}
	if err != nil {
		os.Remove(neu)
		return err
	}
	return os.Rename(neu, ziel)
}

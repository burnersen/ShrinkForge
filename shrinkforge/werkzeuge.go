// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// ffmpeg und ffprobe (seit 1.0.0 Windows, seit 1.4.0 auch Linux): ein
// Klick in der Oberfläche holt das gepinnte Paket, genau das, das auch
// CryptBridge-v2 nimmt (Grösse und SHA-256 fest, erst der eigene Spiegel im
// Release "ffmpeg-9.1" von CryptBridge-v2, dann die Quelle), und packt nur
// ffmpeg und ffprobe aus.
//
// Vorrang hat immer, was im Ordner tools liegt (Nutzerwunsch 18.12.2026):
// Wer eine andere Fassung hineinlegt, ältere oder neuere, bekommt genau
// diese. Das Programm tauscht sie nie von selbst; nur der Knopf "Auf die
// geprüfte Fassung zurücksetzen" holt das gepinnte Paket wieder. Die eine
// Ausnahme, seit 1.6.1: früher selbst geladene Kopien (werkzeuge_alt.go).

import (
	"archive/tar"
	"archive/zip"
	"bufio"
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

	"github.com/ulikunitz/xz"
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

// geprueftFassung ist die gepinnte Fassung, so wie ffmpeg -version sie
// nennt (ffmpegFassungLesen). Weicht die Fassung im Ordner tools davon ab,
// sagt die Seite es und bietet den Knopf zum Zurücksetzen an.
const geprueftFassung = "9.1"

const ffmpegSpiegel = "https://github.com/burnersen/cryptbridge-v2/releases/download/ffmpeg-9.1/"

// ffmpegPakete: die Werte von runtime.json in CryptBridge-v2, dessen Release
// "ffmpeg-9.1" der Spiegel ist. Windows: gyan.dev "full build" 9.1 (libvmaf,
// libx265, libsvtav1, NVENC), läuft auch auf Windows ARM64 (Emulation).
// Linux: gyan.dev baut nicht für Linux, darum die statischen GPL-Pakete von
// BtbN vom Monatsende November 2026 (Zweig release/9.1); BtbN behält seine
// Monatsend-Pakete für immer.
var ffmpegPakete = map[string]WerkzeugPaket{
	"windows": {
		Fassung: "9.1 (gyan.dev)",
		Groesse: 264268459,
		SHA256:  "f9a83be8f97b8989a223a15e4af234accd0842bacf7c126af5a3aae759785e48",
		Quellen: []string{
			ffmpegSpiegel + "ffmpeg-9.1-full_build.zip",
			"https://github.com/GyanD/codexffmpeg/releases/download/9.1/ffmpeg-9.1-full_build.zip",
		},
		FFmpeg:  "/bin/ffmpeg.exe",
		FFprobe: "/bin/ffprobe.exe",
	},
	"linux/amd64": {
		Fassung: "9.1 (BtbN)",
		Groesse: 64532092,
		SHA256:  "1baa4ab43583a6c9882e7c7e61ed3bf16f8f09254c9a4265d616c30fe1fdf173",
		Quellen: []string{
			ffmpegSpiegel + "ffmpeg-n9.1-7-gb19b76de55-linux64-gpl-9.1.tar.xz",
			"https://github.com/BtbN/FFmpeg-Builds/releases/download/autobuild-2026-11-30-12-45/ffmpeg-n9.1-7-gb19b76de55-linux64-gpl-9.1.tar.xz",
		},
		FFmpeg:  "/bin/ffmpeg",
		FFprobe: "/bin/ffprobe",
	},
	"linux/arm64": {
		Fassung: "9.1 (BtbN)",
		Groesse: 54513760,
		SHA256:  "4d1269102e02fc809d6564c8c914b955e8210c7cda4a0ae6abaa8601a6388c0f",
		Quellen: []string{
			ffmpegSpiegel + "ffmpeg-n9.1-7-gb19b76de55-linuxarm64-gpl-9.1.tar.xz",
			"https://github.com/BtbN/FFmpeg-Builds/releases/download/autobuild-2026-11-30-12-45/ffmpeg-n9.1-7-gb19b76de55-linuxarm64-gpl-9.1.tar.xz",
		},
		FFmpeg:  "/bin/ffmpeg",
		FFprobe: "/bin/ffprobe",
	},
}

// ffmpegPaketFuer: das Paket für dieses System; Windows ARM64 nimmt das
// x64-Paket.
func ffmpegPaketFuer(goos, goarch string) (WerkzeugPaket, bool) {
	if goos == "windows" {
		return ffmpegPakete["windows"], true
	}
	p, ok := ffmpegPakete[goos+"/"+goarch]
	return p, ok
}

var ffmpegPaket, werkzeugeLadbar = ffmpegPaketFuer(runtime.GOOS, runtime.GOARCH)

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
	zipPfad := filepath.Join(ordner, "ffmpeg-download"+paketEndung(paket))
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
	ziele := map[string]string{paket.FFmpeg: ffmpeg, paket.FFprobe: ffprobe}
	auspacker := auspacken
	if paketEndung(paket) == ".tar.xz" {
		auspacker = tarXZAuspacken
	}
	if err := auspacker(zipPfad, ziele); err != nil {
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

// paketEndung: ".tar.xz" für die Linux-Pakete, sonst ".zip".
func paketEndung(paket WerkzeugPaket) string {
	if len(paket.Quellen) > 0 && strings.HasSuffix(paket.Quellen[0], ".tar.xz") {
		return ".tar.xz"
	}
	return ".zip"
}

// tarXZAuspacken: wie auspacken, für die .tar.xz-Pakete von BtbN.
func tarXZAuspacken(pfad string, ziele map[string]string) error {
	datei, err := os.Open(pfad)
	if err != nil {
		return err
	}
	defer datei.Close()
	entpackt, err := xz.NewReader(bufio.NewReader(datei))
	if err != nil {
		return err
	}
	archiv := tar.NewReader(entpackt)
	gefunden := map[string]bool{}
	for {
		kopf, err := archiv.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if kopf.Typeflag != tar.TypeReg {
			continue
		}
		for endung, ziel := range ziele {
			if gefunden[endung] || !strings.HasSuffix(kopf.Name, endung) {
				continue
			}
			if err := dateiSchreiben(archiv, ziel); err != nil {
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
	return dateiSchreiben(quelle, ziel)
}

// dateiSchreiben legt den Inhalt erst neben dem Ziel an und schiebt ihn dann
// an seinen Platz: ein abgebrochenes Auspacken lässt das alte ffmpeg stehen.
func dateiSchreiben(quelle io.Reader, ziel string) error {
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

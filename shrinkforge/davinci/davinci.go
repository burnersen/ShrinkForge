// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

// Package davinci ist der Weg für DaVinci Resolve (seit 1.2.0, aus
// NVENCForge -davinci und NVENCForgeGUI übernommen). Resolve liest die Töne
// nicht, die MKV-Dateien meist tragen (AC3, E-AC3, DTS, TrueHD, FLAC, Opus,
// Vorbis, mehr als 5.1, mehr als 48 kHz). Darum:
//
//   - Zerlegen: das Bild unberührt als stummes MP4 (NAME.NoSound.mp4), jede
//     gewählte Tonspur so, dass Resolve sie liest (was passt, kopiert, der
//     Rest AAC), auf Wunsch zusätzlich als Stereo, Untertitel als bereinigte
//     .srt (Bild-Untertitel als .sup oder .idx/.sub).
//   - Zusammenfügen: nach dem Schnitt das Bild aus Resolve mit Ton und
//     Untertiteln wieder zu einem MKV (NAME.sub.mkv), Sprachen aus den Namen.
//   - Gruppieren: aus einem Stapel Teile die Aufträge je Film.
//
// Aufbau: davinci.go (Spuren lesen), regeln.go (was Resolve liest, Namen,
// Sprachen), zerlegen.go, zusammen.go, gruppen.go, srt.go (Untertitel-
// Reiniger), ffmpeg.go (ein Lauf mit Fortschritt). Nichts hier kennt die INI
// oder die Oberfläche.
package davinci

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Werkzeuge sind ffmpeg und ffprobe. Anpassen (darf nil sein) wird vor jedem
// Start gerufen (kein Fenster, niedrige Priorität, wie beim Umwandeln).
type Werkzeuge struct {
	FFmpeg, FFprobe string
	Anpassen        func(*exec.Cmd)
}

func (w Werkzeuge) befehl(ctx context.Context, programm string, args ...string) *exec.Cmd {
	b := exec.CommandContext(ctx, programm, args...)
	if w.Anpassen != nil {
		w.Anpassen(b)
	}
	return b
}

// Spur ist eine Ton- oder Untertitelspur. Nummer zählt je Art ab 0, wie
// ffmpeg "0:a:N" und "0:s:N".
type Spur struct {
	Art         string `json:"art"` // "ton" oder "untertitel"
	Nummer      int    `json:"nummer"`
	Codec       string `json:"codec"`
	Sprache     string `json:"sprache"` // ISO 639-2 (ger, eng), "und" wenn unbekannt
	Titel       string `json:"titel,omitempty"`
	Kanaele     int    `json:"kanaele,omitempty"`
	Layout      string `json:"layout,omitempty"`
	Hz          int    `json:"hz,omitempty"`
	Erzwungen   bool   `json:"erzwungen,omitempty"`
	Hoergesch   bool   `json:"hoergeschaedigt,omitempty"`
	Standard    bool   `json:"standard,omitempty"`
	Resolve     string `json:"resolve"`               // was daraus wird: "kopiert", "AAC 5.1", "srt", "sup", "idx"
	Unbrauchbar bool   `json:"unbrauchbar,omitempty"` // ein Untertitel, den es nicht herausziehen kann
	// EinsZuEins: die Endung beim Split (1:1): "ac3", "m4a", "ass" ...;
	// leer bei einem Untertitel, den es nicht einzeln speichern kann.
	EinsZuEins string `json:"einszueins"`
}

// Datei ist, was in einem Video steckt.
type Datei struct {
	Pfad   string  `json:"pfad"`
	Dauer  float64 `json:"dauer"`
	Bild   string  `json:"bild"` // Codec des Bildes, leer = keins
	Spuren []Spur  `json:"spuren"`
}

type probeAusgabe struct {
	Streams []struct {
		CodecType     string            `json:"codec_type"`
		CodecName     string            `json:"codec_name"`
		Channels      int               `json:"channels"`
		ChannelLayout string            `json:"channel_layout"`
		SampleRate    string            `json:"sample_rate"`
		Tags          map[string]string `json:"tags"`
		Disposition   map[string]int    `json:"disposition"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// Lesen fragt ffprobe, was in pfad steckt.
func Lesen(ctx context.Context, w Werkzeuge, pfad string) (Datei, error) {
	b := w.befehl(ctx, w.FFprobe, "-v", "error", "-print_format", "json", "-show_streams", "-show_format", pfad)
	var fehler bytes.Buffer
	b.Stderr = &fehler
	aus, err := b.Output()
	if err != nil {
		return Datei{}, fmt.Errorf("ffprobe: %v %s", err, strings.TrimSpace(fehler.String()))
	}
	return ausProbe(pfad, aus)
}

func ausProbe(pfad string, aus []byte) (Datei, error) {
	var p probeAusgabe
	if err := json.Unmarshal(aus, &p); err != nil {
		return Datei{}, fmt.Errorf("ffprobe-Ausgabe unlesbar: %w", err)
	}
	d := Datei{Pfad: pfad}
	d.Dauer, _ = strconv.ParseFloat(p.Format.Duration, 64)
	ton, unter := 0, 0
	for _, s := range p.Streams {
		switch s.CodecType {
		case "video":
			if d.Bild == "" && s.Disposition["attached_pic"] == 0 {
				d.Bild = s.CodecName
			}
		case "audio":
			hz, _ := strconv.Atoi(s.SampleRate)
			sp := Spur{Art: "ton", Nummer: ton, Codec: s.CodecName, Sprache: Sprache(s.Tags["language"]),
				Titel: s.Tags["title"], Kanaele: s.Channels, Layout: s.ChannelLayout, Hz: hz,
				Standard: s.Disposition["default"] == 1}
			sp.Resolve = tonZiel(sp)
			sp.EinsZuEins = verlustfreiTonEndung(sp.Codec)
			d.Spuren = append(d.Spuren, sp)
			ton++
		case "subtitle":
			sp := Spur{Art: "untertitel", Nummer: unter, Codec: s.CodecName, Sprache: Sprache(s.Tags["language"]),
				Titel: s.Tags["title"], Erzwungen: s.Disposition["forced"] == 1,
				Hoergesch: s.Disposition["hearing_impaired"] == 1, Standard: s.Disposition["default"] == 1}
			sp.Resolve = untertitelEndung(s.CodecName)
			sp.Unbrauchbar = sp.Resolve == ""
			sp.EinsZuEins, _ = verlustfreiUntertitel(s.CodecName)
			d.Spuren = append(d.Spuren, sp)
			unter++
		}
	}
	return d, nil
}

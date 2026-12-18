// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Behälter (Container) des Ergebnisses: MKV wie bisher oder MP4 (seit 0.21.0,
// Nutzerwunsch 12.10.2026). iPhone und andere Apple-Geräte öffnen ohne
// Zusatz-App nur MP4.
//
// MP4 nimmt weniger auf als MKV. Seit 0.27.0 wird trotzdem alles MP4
// (Nutzerentscheidung 11.12.2026, vorher blieb solches MKV): Ton wie DTS oder
// TrueHD wird AAC (ton.go), Bild-Untertitel kommen als Datei daneben
// (beilagen.go), Schriften entfallen. Nur mkv2mp4, das die Originale löscht,
// bleibt streng verlustfrei (MP4Hindernis mit streng). MKV bleibt es nur,
// wenn beim reinen Umpacken das Bildformat nicht in MP4 spielt.

import (
	"fmt"
	"strings"
)

// Werte des INI-Schlüssels container.
const (
	ContainerMKV = "mkv"
	ContainerMP4 = "mp4"
)

const (
	EndungMKV = ".mkv"
	EndungMP4 = ".mp4"
)

// ErgebnisEndungen: Unter diesen Endungen legt CloudForge Ergebnisse ab.
// Erkannt werden immer beide, egal was gerade eingestellt ist — sonst würde
// nach dem Umschalten ein früheres Ergebnis ein zweites Mal umgewandelt.
var ErgebnisEndungen = []string{EndungMKV, EndungMP4}

// mp4Ton: Tonformate, die in MP4 auf iPhone und Mac ohne Zusatz-App spielen.
// Opus und FLAC kann ffmpeg zwar in MP4 schreiben, ob Apple sie dort
// abspielt, ist aber nicht geprüft — sie bleiben vorsichtshalber in MKV.
var mp4Ton = map[string]bool{
	"aac": true, "mp3": true, "ac3": true, "eac3": true, "alac": true,
}

// mp4Untertitel: Textuntertitel, die ffmpeg ins MP4-Textformat (mov_text)
// überträgt. Text und Zeiten bleiben, Gestaltung wie Schrift und Farbe fällt
// weg. Bild-Untertitel (Blu-ray, DVD) lassen sich nicht in Text verwandeln
// (getestet 12.10.2026: ffmpeg bricht ab).
var mp4Untertitel = map[string]bool{
	"mov_text": true, "subrip": true, "srt": true, "ass": true, "ssa": true,
	"webvtt": true, "text": true,
}

// mp4Bild: Bildformate, die beim Umpacken (Bild bleibt, wie es ist) in MP4
// auf dem iPhone spielen. Beim Umwandeln ist das Bild ohnehin H.265 oder AV1.
var mp4Bild = map[string]bool{"h264": true, "hevc": true, "av1": true}

// hevcAppleKennung: Ohne diese Kennung schreibt ffmpeg H.265 als "hev1" in
// die MP4, und das iPhone spielt es nicht ab (geprüft 12.10.2026: mit
// -tag:v hvc1 bleibt das Bild Bit für Bit gleich).
const hevcAppleKennung = "hvc1"

// ergebnisEndung entscheidet, in welchem Behälter DIESE Datei abgelegt wird.
// mkvGrund nennt, warum sie trotz container=mp4 MKV wird; sonst ist er leer.
func ergebnisEndung(info VideoInfo, e Einstellungen, umpacken bool) (endung, mkvGrund string) {
	if e.Container != ContainerMP4 {
		return EndungMKV, ""
	}
	if grund := MP4Hindernis(info, umpacken, false); grund != "" {
		return EndungMKV, grund
	}
	return EndungMP4, ""
}

// MP4Hindernis nennt, was nicht in eine MP4 passt, oder "". streng: auch
// alles, was nur mit Verlust hineinkäme (Ton, Bild-Untertitel, Schriften).
func MP4Hindernis(info VideoInfo, umpacken, streng bool) string {
	var gruende []string
	if umpacken && !mp4Bild[info.VideoCodec] {
		gruende = append(gruende, "Bildformat "+info.VideoCodec)
	}
	if !streng {
		return strings.Join(gruende, ", ")
	}
	gesehen := map[string]bool{}
	for _, t := range info.Tonspuren {
		codec := strings.ToLower(t.Codec)
		if !mp4Ton[codec] && !gesehen[codec] {
			gesehen[codec] = true
			gruende = append(gruende, "Ton "+strings.ToUpper(codec))
		}
	}
	for _, codec := range info.UntertitelCodecs {
		if !mp4Untertitel[codec] && !gesehen[codec] {
			gesehen[codec] = true
			gruende = append(gruende, "Bild-Untertitel ("+codec+")")
		}
	}
	if info.Anhaenge > 0 {
		gruende = append(gruende, fmt.Sprintf("%d Anhaenge (etwa Schriften)", info.Anhaenge))
	}
	return strings.Join(gruende, ", ")
}

// IstMP4 sagt, ob ein Pfad auf eine MP4 zeigt. Die Endung des Ziels ist die
// einzige Quelle dafür: ffmpeg wählt den Behälter ebenfalls nach ihr.
func IstMP4(pfad string) bool {
	return strings.HasSuffix(strings.ToLower(pfad), EndungMP4)
}

// containerName ist die Endung für Meldungen: ".mp4" -> "MP4".
func containerName(endung string) string {
	return strings.ToUpper(strings.TrimPrefix(endung, "."))
}

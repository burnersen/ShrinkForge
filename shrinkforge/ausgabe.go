// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Bildformat und Behälter der Ergebnisse festlegen: die Befehle -codec,
// -container und -ausgabe schreiben die Wahl in die INI (bis 0.27.0 in
// codec.go und container.go, seit 0.28.0 liegt dort der Kern).

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// containerUmschalten ist der Wunsch des Desktop-Symbols: "das andere".
const containerUmschalten = "umschalten"

// containerZiel ermittelt aus dem aktuellen Wert und dem Wunsch ("mkv",
// "mp4" oder "umschalten") den neuen Wert.
func containerZiel(aktuell, wunsch string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(wunsch)) {
	case kern.ContainerMKV:
		return kern.ContainerMKV, nil
	case kern.ContainerMP4:
		return kern.ContainerMP4, nil
	case containerUmschalten:
		if aktuell == kern.ContainerMP4 {
			return kern.ContainerMKV, nil
		}
		return kern.ContainerMP4, nil
	}
	return "", Hinweis(fmt.Sprintf("-container kennt nur %q, %q oder %q, nicht %q",
		kern.ContainerMKV, kern.ContainerMP4, containerUmschalten, wunsch))
}

// ContainerSchalten legt den Behälter in der INI fest und sagt im Fenster,
// was ab jetzt gilt (shrinkforge -container).
func ContainerSchalten(iniPfad string, e kern.Einstellungen, wunsch string) error {
	neu, err := containerZiel(e.Container, wunsch)
	if err != nil {
		return err
	}
	if err := IniWertSetzen(iniPfad, "container", neu); err != nil {
		return err
	}
	fmt.Println()
	fmt.Println(containerSchaltText(e.Container, neu))
	return nil
}

// containerSchaltText erklärt die neue Einstellung in Worten.
func containerSchaltText(alt, neu string) string {
	return ausgabeText("", neu)
}

// ausgabeText erklärt, wie Ergebnisse ab jetzt aussehen. codec leer = nur
// der Behälter wurde geändert.
func ausgabeText(codec, container string) string {
	var text strings.Builder
	if codec != "" {
		fmt.Fprintf(&text, "Bildformat ab jetzt: %s.\n", kern.CodecName(codec))
	}
	fmt.Fprintf(&text, "Behaelter ab jetzt: %s.\n", strings.ToUpper(container))
	text.WriteString("Ton: 1. AAC Stereo (Standard), 2. AAC 5.1 bei Surround, danach die Originalspuren.\n")
	if container == kern.ContainerMP4 {
		text.WriteString("In MP4 wird Ton, den MP4 nicht aufnimmt (etwa DTS), zu AAC; Bild-Untertitel\n" +
			"kommen als Datei daneben (.sup), Schriften entfallen - das steht dann im Protokoll.\n")
	}
	text.WriteString("Gilt ab dem naechsten Start. Ein Lauf, der gerade arbeitet, bleibt bei\n" +
		"seiner Einstellung. Schon fertige Ergebnisse bleiben, wie sie sind.")
	return text.String()
}

// AusgabeFestlegen fragt Bildformat und Behälter ab und schreibt beides in
// die INI (Desktop-Symbol "ShrinkForge: Ausgabe festlegen", seit 0.24.0).
// Eingabetaste allein behält den bisherigen Wert.
func AusgabeFestlegen(iniPfad string, e kern.Einstellungen, eingabe io.Reader) error {
	leser := bufio.NewReader(eingabe)
	codec := auswahlFragen(leser, "Bildformat der Ergebnisse", e.Codec, []auswahl{
		{kern.CodecHEVC, "H.265 (HEVC) - spielt auf Apple TV, iPhone, per AirPlay und im Browser"},
		{kern.CodecAV1, "AV1 - etwas kleiner und auf der CPU schneller, spielt nicht auf dem Apple TV"},
	})
	container := auswahlFragen(leser, "Behaelter der Ergebnisse", e.Container, []auswahl{
		{kern.ContainerMP4, "MP4 - spielt ueberall auf Apple-Geraeten und im Browser"},
		{kern.ContainerMKV, "MKV - nimmt alles unveraendert auf (DTS-Ton, Bild-Untertitel, Schriften)"},
	})
	if err := IniWertSetzen(iniPfad, "codec", codec); err != nil {
		return err
	}
	if err := IniWertSetzen(iniPfad, "container", container); err != nil {
		return err
	}
	fmt.Println()
	fmt.Println(ausgabeText(codec, container))
	return nil
}

type auswahl struct{ wert, text string }

// auswahlFragen zeigt die Möglichkeiten nummeriert und liest die Wahl. Leer
// oder Unsinn behält den aktuellen Wert.
func auswahlFragen(leser *bufio.Reader, frage, aktuell string, moeglich []auswahl) string {
	fmt.Printf("\n%s (jetzt: %s)\n", frage, strings.ToUpper(aktuell))
	for i, m := range moeglich {
		fmt.Printf("  %d = %s\n", i+1, m.text)
	}
	fmt.Print("Nummer eingeben, Eingabetaste allein laesst es, wie es ist: ")
	zeile, _ := leser.ReadString('\n')
	if n, err := strconv.Atoi(strings.TrimSpace(zeile)); err == nil && n >= 1 && n <= len(moeglich) {
		return moeglich[n-1].wert
	}
	return aktuell
}

// codecZiel ermittelt aus dem aktuellen Wert und dem Wunsch ("hevc", "av1"
// oder "umschalten") den neuen Wert.
func codecZiel(aktuell, wunsch string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(wunsch)) {
	case kern.CodecHEVC, "h265", "h.265":
		return kern.CodecHEVC, nil
	case kern.CodecAV1:
		return kern.CodecAV1, nil
	case containerUmschalten:
		if aktuell == kern.CodecHEVC {
			return kern.CodecAV1, nil
		}
		return kern.CodecHEVC, nil
	}
	return "", Hinweis(fmt.Sprintf("-codec kennt nur %q, %q oder %q, nicht %q",
		kern.CodecHEVC, kern.CodecAV1, containerUmschalten, wunsch))
}

// CodecSchalten legt das Bildformat in der INI fest.
func CodecSchalten(iniPfad string, e kern.Einstellungen, wunsch string) error {
	neu, err := codecZiel(e.Codec, wunsch)
	if err != nil {
		return err
	}
	if err := IniWertSetzen(iniPfad, "codec", neu); err != nil {
		return err
	}
	fmt.Println()
	fmt.Println(ausgabeText(neu, e.Container))
	return nil
}

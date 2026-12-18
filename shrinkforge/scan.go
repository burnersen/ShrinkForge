// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Dateisuche und Vorauswahl. Hier wird entschieden, welche Datei überhaupt
// angefasst wird — bevor irgendetwas heruntergeladen oder gerechnet wird.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
	"github.com/burnersen/ShrinkForge/shrinkforge/namen"
)

// videoEndungen sind die Formate, die das Programm annimmt. Der Nutzer zieht
// Ordner "aller Art" hinein, deshalb bewusst breit gefasst.
var videoEndungen = map[string]bool{
	".mp4": true, ".mkv": true, ".avi": true, ".mov": true, ".m4v": true,
	".ts": true, ".m2ts": true, ".mts": true, ".wmv": true, ".flv": true,
	".webm": true, ".mpg": true, ".mpeg": true, ".vob": true, ".divx": true,
	".ogv": true, ".rmvb": true, ".asf": true, ".3gp": true, ".mxf": true,
}

// zielSuffixFuer hängt vor der Endung, damit ein Ergebnis auf den ersten
// Blick erkennbar ist: "film.mkv" wird zu "film.h265.mp4" (seit 0.24.0) oder
// mit codec=av1 zu "film.av1.mp4" (Behälter siehe container.go).
func zielSuffixFuer(e kern.Einstellungen) string {
	if e.Codec == kern.CodecHEVC {
		return ".h265"
	}
	return ".av1"
}

// ergebnisSuffixe kennzeichnen alles, was ShrinkForge selbst erzeugt
// (namen.Kennungen).
var ergebnisSuffixe = namen.Kennungen

// ergebnisSuffixeMitZeichen: die Kennungen, und jede auch mit dem
// Prüfzeichen davor (".cf.h264": umgepackt, weil sich das Umwandeln nach der
// Messung nicht lohnte; seit 0.28.0).
func ergebnisSuffixeMitZeichen() []string {
	alle := append([]string{}, ergebnisSuffixe...)
	for _, suffix := range ergebnisSuffixe {
		alle = append(alle, "."+namen.Pruefzeichen+suffix)
	}
	return alle
}

// umpackSuffix benennt ein umgepacktes Ergebnis nach dem Codec, den es
// unverändert behält — genau wie NVENCForge (remuxSuffix).
func umpackSuffix(videoCodec string) string {
	switch strings.ToLower(strings.TrimSpace(videoCodec)) {
	case "hevc", "h265":
		return ".h265"
	case "h264", "avc":
		return ".h264"
	case "av1":
		return ".av1"
	default:
		return ".remux"
	}
}

// VideoDateienSuchen geht die übergebenen Pfade durch. Ein Pfad darf eine
// einzelne Datei oder ein Ordner sein; Ordner werden vollständig mit allen
// Unterordnern durchsucht — so wie der Nutzer sie hineinzieht.
//
// Ausgabe- und Original-Ordner werden dabei übersprungen, sonst würde das
// Programm seine eigenen Ergebnisse erneut verarbeiten. Dateinamen zählen
// seit 0.25.0 nicht mehr (Nutzerwunsch 05.12.2026): Auch "film.h265.mp4"
// wird angeschaut, was drin ist, entscheidet KandidatPruefen — bei einem
// fertigen Ergebnis dauert das Sekunden.
func VideoDateienSuchen(pfade []string, e kern.Einstellungen) ([]string, error) {
	gesehen := make(map[string]bool)
	var gefunden []string

	for _, pfad := range pfade {
		zustand, err := os.Stat(pfad)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pfad, err)
		}

		if !zustand.IsDir() {
			if istVideodatei(pfad) {
				if voll, err := filepath.Abs(pfad); err == nil && !gesehen[voll] {
					gesehen[voll] = true
					gefunden = append(gefunden, voll)
				}
			}
			continue
		}

		err = filepath.WalkDir(pfad, func(p string, eintrag fs.DirEntry, err error) error {
			if err != nil {
				// Ein unlesbarer Unterordner darf den ganzen Lauf nicht kippen.
				return nil
			}
			if eintrag.IsDir() {
				// Den hineingezogenen Ordner selbst nie überspringen: Wer
				// "output" gezielt hineinzieht, meint dessen Inhalt (seit
				// 0.26.0, ausgabeOrdnerFuer).
				if p != pfad && eigenerOrdner(eintrag.Name(), e) {
					return filepath.SkipDir
				}
				return nil
			}
			if !istVideodatei(p) || istVorschau(p) {
				return nil
			}
			voll, err := filepath.Abs(p)
			if err != nil || gesehen[voll] {
				return nil
			}
			gesehen[voll] = true
			gefunden = append(gefunden, voll)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pfad, err)
		}
	}

	sort.Strings(gefunden)
	return gefunden, nil
}

func istVideodatei(pfad string) bool {
	return videoEndungen[strings.ToLower(filepath.Ext(pfad))]
}

// eigenerOrdner erkennt die vom Programm selbst angelegten Ordner.
func eigenerOrdner(name string, e kern.Einstellungen) bool {
	return strings.EqualFold(name, e.AusgabeOrdnerName) ||
		strings.EqualFold(name, e.OriginalOrdnerName)
}

// ergebnisName ist der Name des Ergebnisses ohne Kennung und Endung: seit
// 0.14.0 der bereinigte Name der Quelle (namen.go), der alte nur dann, wenn
// vom bereinigten nichts übrig bliebe.
//
// Kennungen am Namensende (".av1", ".h265", ".h264", ".remux") fallen weg,
// auch mehrere hintereinander (seit 0.24.0, Nutzerwunsch 05.12.2026): Der
// Name soll zeigen, was JETZT drin ist, nicht den Verlauf. Aus
// "film.av1.mp4" wird so "film.h265.mp4", nie "film.av1.h265.mp4".
//
// Ein Prüfzeichen (".cf") fällt auch weg (seit 0.28.0): Ein Ergebnis ist
// gerechnet, nicht gemessen und liegen gelassen.
func ergebnisName(quellPfad string, e kern.Einstellungen) string {
	roh := kennungenEntfernen(namen.OhnePruefzeichen(kern.RohName(quellPfad)))
	if bereinigt := kennungenEntfernen(namensRegeln(e).Ergebnisname(roh)); bereinigt != "" {
		return bereinigt
	}
	if roh != "" {
		return roh
	}
	return kern.RohName(quellPfad)
}

// kennungenEntfernen: siehe namen.KennungenEntfernen.
func kennungenEntfernen(name string) string { return namen.KennungenEntfernen(name) }

// ZielPfadFuer liefert den Ort des Ergebnisses: ein Unterordner neben der
// Quelldatei, so wie beim Windows-Pendant. endung ist ".mkv" oder ".mp4"
// (ergebnisEndung).
func ZielPfadFuer(quellPfad, endung string, e kern.Einstellungen) string {
	return filepath.Join(ausgabeOrdnerFuer(quellPfad, e), ergebnisName(quellPfad, e)+zielSuffixFuer(e)+endung)
}

// ausgabeOrdnerFuer: wohin das Ergebnis einer Quelle kommt. Liegt die Quelle
// schon im output-Ordner (etwa ein AV1 von früher), bleibt das Ergebnis dort
// statt in "output/output" (seit 0.26.0); das Original wandert wie sonst in
// den originals-Ordner daneben.
func ausgabeOrdnerFuer(quellPfad string, e kern.Einstellungen) string {
	ordner := filepath.Dir(quellPfad)
	if strings.EqualFold(filepath.Base(ordner), e.AusgabeOrdnerName) {
		return ordner
	}
	return filepath.Join(ordner, e.AusgabeOrdnerName)
}

// UmpackPfadFuer liefert den Ort eines umgepackten Ergebnisses:
// "film.mp4" mit H.264 wird zu "output/film.h264.mkv" (oder ".mp4").
func UmpackPfadFuer(quellPfad, videoCodec, endung string, e kern.Einstellungen) string {
	return filepath.Join(ausgabeOrdnerFuer(quellPfad, e), ergebnisName(quellPfad, e)+umpackSuffix(videoCodec)+endung)
}

// VorhandenesErgebnis liefert den Pfad eines Ergebnisses, das für diese
// Quelle schon im output-Ordner liegt — umgewandelt oder umgepackt, egal mit
// welcher Kennung, als MKV oder MP4. Leer, wenn es keines gibt.
//
// Das ist seit 0.11.0 die EINZIGE Erinnerung daran, dass eine Datei erledigt
// ist (Nutzerwunsch 26.09.2026: kein "Logbuch", die Ordner entscheiden — wie
// in NVENCForge). Wer eine Datei nochmal umwandeln will, benennt ihr Ergebnis
// um oder löscht es.
//
// Gesucht wird unter dem bereinigten Namen und — für Ergebnisse von vor
// 0.14.0 — unter dem alten. Ergeben zwei Quellen denselben bereinigten
// Namen, gilt die zweite deshalb als erledigt und bleibt unangetastet liegen
// (Nutzerentscheidung 27.09.2026): lieber das, als ein Ergebnis überschreiben.
func VorhandenesErgebnis(quellPfad string, e kern.Einstellungen) string {
	namen := []string{ergebnisName(quellPfad, e)}
	if roh := kern.RohName(quellPfad); roh != namen[0] {
		namen = append(namen, roh)
	}
	ausgabe := ausgabeOrdnerFuer(quellPfad, e)
	for _, name := range namen {
		for _, suffix := range ergebnisSuffixeMitZeichen() {
			for _, endung := range kern.ErgebnisEndungen {
				kandidat := filepath.Join(ausgabe, name+suffix+endung)
				if gleicherPfad(kandidat, quellPfad) {
					continue // av1nachhevc: die Quelle selbst ist kein fertiges Ergebnis
				}
				if _, err := os.Stat(kandidat); err == nil {
					return kandidat
				}
			}
		}
	}
	return ""
}

func gleicherPfad(a, b string) bool {
	voll1, err1 := filepath.Abs(a)
	voll2, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && voll1 == voll2
}

// OriginalPfadFuer liefert den Ort, an den das Original wandert.
func OriginalPfadFuer(quellPfad string, e kern.Einstellungen) string {
	return filepath.Join(filepath.Dir(quellPfad), e.OriginalOrdnerName, filepath.Base(quellPfad))
}

// KandidatPruefen liest die Kopfdaten und fällt das Urteil, ob sich die Datei
// lohnt. Es wird nichts heruntergeladen und nichts verändert.
func KandidatPruefen(pfad string, e kern.Einstellungen) kern.Kandidat {
	k := kern.Kandidat{Info: kern.VideoInfo{Pfad: pfad}}

	// Zwischen Hineinziehen und Drankommen kann Zeit vergehen — etwa wenn ein
	// anderes Fenster vorher dran war und die Datei schon verschoben hat.
	if _, err := os.Stat(pfad); os.IsNotExist(err) {
		k.Grund = kern.NichtMehrDa
		return k
	}
	// Eine Datei aus dem originals-Ordner ist schon verarbeitet worden.
	// Direkt hineingezogen würde sie sonst ein zweites Mal umgewandelt.
	if strings.EqualFold(filepath.Base(filepath.Dir(pfad)), e.OriginalOrdnerName) {
		k.Grund = kern.ImOriginalOrdner
		return k
	}

	info, err := kern.KopfdatenLesen(e.FFprobePfad, pfad)
	if err != nil {
		k.Info = kern.VideoInfo{Pfad: pfad}
		k.Fehler = err
		k.Grund = kern.KeineVideospur
		return k
	}
	k.Info = info

	if VorhandenesErgebnis(pfad, e) != "" {
		k.Grund = kern.ErgebnisDa
		return k
	}
	return kern.InhaltPruefen(info, e)
}

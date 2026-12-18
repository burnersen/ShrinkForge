// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Was mit einer Datei geschieht, die liegen bleibt: Die Entscheidung selbst
// fällt im Kern (kern/entscheidung.go); hier bekommt eine Datei, deren
// Umwandeln sich nach der Messung nicht lohnt, das Prüfzeichen ".cf" in den
// Namen (seit 0.28.0, bis 0.27.x hiess das ".h264").

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
	"github.com/burnersen/ShrinkForge/shrinkforge/namen"
)

// kennungSetzen benennt eine Datei, die liegen bleibt, nach dem, was drin
// ist: am Ende der Codec ("film.mp4" mit H.264 -> "film.h264.mp4", wie bis
// 0.27.x), und hat sich das Umwandeln nach der Messung nicht gelohnt
// (geprueft), davor das Prüfzeichen ("film.cf.h264.mp4", seit 0.28.0). Ein
// Prüfzeichen, das schon im Namen steht, bleibt. Falsche Kennungen fallen
// weg: "film.av1.mp4" mit H.264 darin heisst danach "film.h264.mp4". Liegt
// dort schon eine Datei, bleibt der Name, wie er ist.
func kennungSetzen(pfad, videoCodec string, geprueft bool) (string, error) {
	roh := kern.RohName(pfad)
	geprueft = geprueft || namen.TraegtPruefzeichen(roh)
	if namen.TraegtPruefzeichen(roh) == geprueft && namen.CodecImNamen(roh) == namen.Codec(videoCodec) {
		return pfad, nil // trägt schon alles
	}
	var rest string
	if geprueft && namen.Codec(videoCodec) != "" {
		rest = namen.Gemessen(roh, videoCodec) // dieselbe Regel wie in CryptBridge-v2
	} else {
		rest = kennungenEntfernen(namen.OhnePruefzeichen(roh))
		if namen.CodecImNamen(rest) != namen.Codec(videoCodec) {
			rest += umpackSuffix(videoCodec)
		}
	}
	neu := filepath.Join(filepath.Dir(pfad), rest+filepath.Ext(pfad))
	if neu == pfad {
		return pfad, nil
	}
	if _, err := os.Lstat(neu); err == nil {
		return pfad, fmt.Errorf("%s gibt es schon", filepath.Base(neu))
	}
	if err := os.Rename(pfad, neu); err != nil {
		return pfad, err
	}
	return neu, nil
}

// mitPruefzeichen setzt das Prüfzeichen in den Namen eines umgepackten
// Ergebnisses, wenn geprueft ("output/film.h264.mkv" ->
// "output/film.cf.h264.mkv").
func mitPruefzeichen(pfad string, geprueft bool) string {
	if !geprueft {
		return pfad
	}
	return filepath.Join(filepath.Dir(pfad), namen.MitPruefzeichen(kern.RohName(pfad))+filepath.Ext(pfad))
}

// liegenLassen: Das Bild bleibt, und die Datei liegt schon richtig. Es gibt
// nichts zu tun — ausser bei H.264 die Kennung in den Namen zu setzen und
// nach einer Messung, die sich nicht lohnte (geprueft), das Prüfzeichen.
func liegenLassen(info kern.VideoInfo, grund string, geprueft bool) Eintrag {
	meldung := grund + " - liegt schon richtig, nichts zu tun"
	if geprueft || kern.IstH264(info.VideoCodec) {
		switch neu, err := kennungSetzen(info.Pfad, info.VideoCodec, geprueft); {
		case err != nil:
			meldung += " (Umbenennen ging nicht: " + err.Error() + ")"
		case neu != info.Pfad:
			meldung += ", umbenannt in " + filepath.Base(neu)
		}
	}
	return Eintrag{Status: StatusUebersprungen, QuelleBytes: info.GroesseBytes, Meldung: meldung}
}

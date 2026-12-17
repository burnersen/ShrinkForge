// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Was mit einer Datei geschieht, die liegen bleibt: Die Entscheidung selbst
// fällt im Kern (kern/entscheidung.go); hier bekommt eine H.264-Datei, die
// sich nicht umzuwandeln lohnt, ".h264" in den Namen.

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/burnersen/cloudForge/cloudforge/kern"
)

// h264KennungSetzen benennt eine H.264-Datei, die liegen bleibt, in
// "NAME.h264.ENDUNG" um. Andere Kennungen fallen dabei weg: Eine
// "film.av1.mp4" mit H.264 darin heisst danach "film.h264.mp4". Liegt dort
// schon eine Datei, bleibt der Name, wie er ist.
func h264KennungSetzen(pfad string) (string, error) {
	if kern.TraegtKennung(pfad, ".h264") {
		return pfad, nil
	}
	name := kennungenEntfernen(kern.RohName(pfad))
	neu := filepath.Join(filepath.Dir(pfad), name+".h264"+filepath.Ext(pfad))
	if _, err := os.Lstat(neu); err == nil {
		return pfad, fmt.Errorf("%s gibt es schon", filepath.Base(neu))
	}
	if err := os.Rename(pfad, neu); err != nil {
		return pfad, err
	}
	return neu, nil
}

// liegenLassen: Das Bild bleibt, und die Datei liegt schon richtig. Es gibt
// nichts zu tun — ausser bei H.264 die Kennung in den Namen zu setzen.
func liegenLassen(info kern.VideoInfo, grund string) Eintrag {
	meldung := grund + " - liegt schon richtig, nichts zu tun"
	if kern.IstH264(info.VideoCodec) {
		switch neu, err := h264KennungSetzen(info.Pfad); {
		case err != nil:
			meldung += " (Umbenennen ging nicht: " + err.Error() + ")"
		case neu != info.Pfad:
			meldung += ", umbenannt in " + filepath.Base(neu)
		}
	}
	return Eintrag{Status: StatusUebersprungen, QuelleBytes: info.GroesseBytes, Meldung: meldung}
}

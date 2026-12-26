// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import "strings"

// Das Urteil über eine Datei: umwandeln, nur umpacken oder liegen lassen —
// allein nach ihren Kopfdaten (seit 0.28.0 im Kern, vorher in scan.go).

// Grund, warum eine Datei nicht angefasst wird.
type Uebersprungen string

const (
	NichtUebersprungen Uebersprungen = ""
	SchonZielBild      Uebersprungen = "Bild ist schon im Zielformat"
	SchonGeprueft      Uebersprungen = "traegt das Pruefzeichen .cf: schon gemessen, Umwandeln lohnt nicht"
	SchonSchlank       Uebersprungen = "Bitrate schon zu niedrig, nichts zu holen"
	KleineAufloesung   Uebersprungen = "Aufloesung unter 720p"
	ErgebnisDa         Uebersprungen = "Ergebnis liegt bereits im Ausgabeordner"
	KeineVideospur     Uebersprungen = "keine brauchbare Videospur"
	ZuKurz             Uebersprungen = "zu kurz zum Messen (unter 30 Sekunden)"
	NichtMehrDa        Uebersprungen = "Datei ist nicht mehr da"
	ImOriginalOrdner   Uebersprungen = "liegt im Ordner fuer Originale, wurde schon umgewandelt"
	DolbyVision        Uebersprungen = "Dolby Vision ohne HDR10-Grundschicht (Profil 5) - wird nicht angefasst, Original bleibt"
	// Halbbilder: bis 0.30.x blieb das Bild solcher Dateien. Seit 0.31.0
	// werden sie mit bwdif umgewandelt; der Grund bleibt nur für Programme,
	// die ihn noch kennen (CryptBridge-v2).
	Halbbilder Uebersprungen = "Halbbilder (interlaced) - umgewandelt bliebe das Bild verkaemmt"
	KeinAV1    Uebersprungen = "ist kein AV1 (av1nachhevc nimmt nur AV1)"
)

// Kandidat ist eine gefundene Datei samt Urteil. Wohin das Ergebnis kommt,
// steht erst beim Verarbeiten fest: ob MKV oder MP4, hängt seit 0.21.0 auch
// davon ab, ob umgewandelt oder nur umgepackt wird (container.go).
type Kandidat struct {
	Info             VideoInfo
	Grund            Uebersprungen
	Fehler           error
	SparSchaetzungMB float64

	// ImmerUmwandeln: umwandeln ohne Mindestersparnis (entscheidung.go).
	ImmerUmwandeln bool
	// OhneMessung: nur mit ImmerUmwandeln — zu kurz zum Messen, umgewandelt
	// wird mit festem CRF (seit 0.26.0, FesterCRF).
	OhneMessung bool
	// LiegtRichtig: nur mit NurUmpacken — Behälter, Apple-Kennung und
	// AAC-Spur passen schon, es gibt nichts zu tun (behaelterPasst).
	LiegtRichtig bool
}

// Lohnt sagt, ob die Datei umgewandelt wird.
func (k Kandidat) Lohnt() bool { return k.Grund == NichtUebersprungen && k.Fehler == nil }

// NurUmpacken sagt, ob das Bild bleibt, wie es ist (seit 0.11.0, wie
// NVENCForge): Es ist schon im Zielformat, seine Bitrate liegt so tief, dass
// ein Umwandeln nichts mehr herausholt, es ist kleiner als 720p (seit
// 0.12.0), besteht aus Halbbildern (seit 0.23.0, siehe VideoInfo.Halbbilder),
// ist zu kurz zum Messen oder schon geprüft (seit 0.25.0). Dann wird nur
// umgepackt — oder gar nichts getan, wenn es schon richtig liegt
// (LiegtRichtig).
func (k Kandidat) NurUmpacken() bool {
	if k.Fehler != nil {
		return false
	}
	switch k.Grund {
	case SchonZielBild, SchonGeprueft, SchonSchlank, KleineAufloesung, Halbbilder, ZuKurz:
		return true
	}
	return false
}

// Unter 720p wird nie umgewandelt, nur verlustfrei umgepackt (seit 0.12.0,
// Nutzerwahl 27.09.2026): Solche Videos werden im Vollbild stark vergrössert,
// jeder Kodierfehler mit, und an Platz ist bei ihnen wenig zu holen. Verglichen
// werden die kurze und die lange Kante, damit Breitbild (1280x536) und
// Hochkant (720x1280) als 720p zählen.
const (
	kurzeKante720p = 720
	langeKante720p = 1280
)

// unter720p sagt, ob beide Kanten eines Videos unter denen von 720p liegen.
// Unbekannte Masse zählen nicht als klein — sonst würde bei einem Lesefehler
// womöglich alles nur umgepackt.
func unter720p(breite, hoehe int) bool {
	if breite <= 0 || hoehe <= 0 {
		return false
	}
	lang, kurz := breite, hoehe
	if kurz > lang {
		lang, kurz = kurz, lang
	}
	return kurz < kurzeKante720p && lang < langeKante720p
}

// mindestDauerSek: kürzere Dateien lassen sich nicht sinnvoll in Fenstern
// messen, für die lohnt der Aufwand ohnehin nicht.
const mindestDauerSek = 30

// InhaltPruefen fällt das Urteil über eine Datei allein nach ihren
// Kopfdaten (info, aus KopfdatenLesen): umwandeln, nur umpacken oder liegen
// lassen. Es wird nichts geholt und nichts verändert. Ob die Datei noch da
// ist oder schon ein Ergebnis hat, prüft vorher das Programm (CloudForge:
// KandidatPruefen in scan.go).
func InhaltPruefen(info VideoInfo, e Einstellungen) Kandidat {
	k := Kandidat{Info: info}
	// Dolby Vision vor allem anderen (Nutzerwunsch 04.12.2026): Profil 7 und
	// 8 werden seit 0.24.0 zu HDR10 umgewandelt (dolbyVisionUmwandelbar), alle
	// anderen bleiben, wie sie sind.
	if info.DolbyVision && !dolbyVisionUmwandelbar(info.DolbyVisionProfil) {
		k.Grund = DolbyVision
		return k
	}
	if e.AV1NachHEVC {
		// av1nachhevc: nur AV1, und auch kleine oder schlanke Dateien — sie
		// sollen ja auf dem Apple TV spielen, nicht kleiner werden.
		if !strings.EqualFold(info.VideoCodec, "av1") {
			k.Grund = KeinAV1
			return k
		}
		k.ImmerUmwandeln = true
		k.OhneMessung = info.DauerSek < mindestDauerSek
		return k
	}

	// Was mit dem Bild geschieht, entscheidet allein sein Inhalt
	// (entscheidung.go). Ein fertiges Ergebnis kostet so nur das ffprobe.
	switch bildWeg(info, e) {
	case bildBleibt:
		k.Grund = SchonZielBild
		k.LiegtRichtig = behaelterPasst(info, e)
		return k
	case bildImmerUmwandeln:
		// Halbbilder werden seit 0.31.0 mit bwdif umgewandelt
		// (verkleinernFilter). Zu kurze Clips ohne Messfenster werden
		// seit 0.26.0 mit festem CRF umgewandelt.
		k.ImmerUmwandeln = true
		k.OhneMessung = info.DauerSek < mindestDauerSek
		_, zielHoehe, _ := ergebnisMasseFuer(info, e)
		k.SparSchaetzungMB = sparSchaetzungMB(info, BitratenBodenKbps(zielHoehe, info.FPS))
		return k
	}

	// bildPruefen: H.264 (beim Verkleinern auch das Zielformat) wird nur
	// umgewandelt, wenn es sich lohnt. Trägt der Name das Prüfzeichen
	// ("film.cf.1080p.h264.mp4") und der Codec im Namen stimmt,
	// wurde schon gemessen: nicht noch einmal (Nutzerwunsch 05.12.2026; seit
	// 0.28.0 das Prüfzeichen statt ".h264", Nutzerwunsch 18.12.2026).
	if !e.PruefzeichenUebergehen && TraegtPruefzeichen(info) {
		k.Grund = SchonGeprueft
		k.LiegtRichtig = behaelterPasst(info, e)
		return k
	}
	k.Grund = lohntNichtVorab(info, e)
	if k.Grund != NichtUebersprungen {
		k.LiegtRichtig = behaelterPasst(info, e)
		return k
	}
	_, zielHoehe, _ := ergebnisMasseFuer(info, e)
	k.SparSchaetzungMB = sparSchaetzungMB(info, bitratenBoden(info, zielHoehe, e))
	return k
}

// KandidatErzwingen (seit 1.6.0) macht aus einer Datei einen Kandidaten, der
// auf jeden Fall umgewandelt wird, auch wenn sie dabei nicht kleiner wird:
// für doppelte Bilder, die nur so verschwinden (VideoInfo.Dopplung). Nur
// Dolby Vision ohne HDR10-Grundschicht bleibt, wie es ist.
func KandidatErzwingen(info VideoInfo) Kandidat {
	k := Kandidat{Info: info}
	if info.DolbyVision && !dolbyVisionUmwandelbar(info.DolbyVisionProfil) {
		k.Grund = DolbyVision
		return k
	}
	k.ImmerUmwandeln = true
	k.OhneMessung = info.DauerSek < mindestDauerSek
	return k
}

// lohntNichtVorab nennt den Grund, aus dem sich das Umwandeln schon nach den
// Kopfdaten nicht lohnt, oder NichtUebersprungen.
func lohntNichtVorab(info VideoInfo, e Einstellungen) Uebersprungen {
	// Vor der Mindestdauer: Umpacken braucht keine Messfenster, auch ein
	// kurzes kleines Video wird also umgepackt statt liegengelassen.
	if unter720p(info.Breite, info.Hoehe) {
		return KleineAufloesung
	}
	// Mit festem Wert (seit 1.4.0) wird nicht gemessen: kurz ist dann egal.
	if _, fest := FesterWert(e); info.DauerSek < mindestDauerSek && !fest {
		return ZuKurz
	}
	// Die Untergrenze richtet sich nach der Grösse des ERGEBNISSES (seit
	// 0.17.0, wie NVENCForge): Ein 4K-Film mit 4 Mbit/s ist für 4K schon
	// schlank, auf 1080p verkleinert aber gut zu verkleinern.
	_, zielHoehe, _ := ergebnisMasseFuer(info, e)
	if info.VideoBitrateKbps <= bitratenBoden(info, zielHoehe, e) {
		return SchonSchlank
	}
	return NichtUebersprungen
}

// bitratenBoden: H.265 braucht für dieselbe Qualität etwas mehr als AV1.
func bitratenBoden(info VideoInfo, zielHoehe int, e Einstellungen) int {
	boden := BitratenBodenKbps(zielHoehe, info.FPS)
	if e.Codec == CodecHEVC {
		boden = boden * hevcBodenFaktor / 100
	}
	return boden
}

// BitratenBodenKbps ist die Bitrate, unterhalb derer sich das Umwandeln nicht
// mehr lohnt: AV1 bräuchte für dieselbe Qualität selbst etwa so viel.
//
// Die Werte sind aus der Messreihe vom 21.09.2026 abgeleitet (1080p50 mit
// 12 Mbit/s landete bei VMAF 94 auf rund 2,4 Mbit/s) und für die anderen
// Auflösungen nach Bildfläche fortgeschrieben — also GESCHÄTZT, nicht je
// Auflösung gemessen. Lieber zu vorsichtig: eine übersprungene Datei kostet
// nur etwas Ersparnis, eine unnötig umgewandelte kostet Stunden Rechenzeit.
//
// ⚠️ Nur ein grober Vorfilter, geschätzt für Ziel 94. Bei Ziel 98 liess er am
// 25.09.2026 eine 2,6-Mbit/s-Quelle durch, die grösser geworden wäre. Die
// eigentliche Entscheidung fällt seit 0.8.0 nach der Qualitätsmessung aus den
// Messproben (Kosten-Deckel + mindestErsparnisProzent, deckel.go).
func BitratenBodenKbps(hoehe int, fps float64) int {
	var boden int
	switch {
	case hoehe <= 480:
		boden = 400
	case hoehe <= 576:
		boden = 550
	case hoehe <= 720:
		boden = 800
	case hoehe <= 1080:
		boden = 1500
	case hoehe <= 1440:
		boden = 2800
	default:
		boden = 5000
	}

	// Hohe Bildraten brauchen mehr Bits für dasselbe Bild.
	if fps > 40 {
		boden = boden * 3 / 2
	}
	return boden
}

// hevcBodenFaktor: H.265 braucht für dieselbe Qualität grob 20 bis 40 %
// mehr Bits als AV1 (gemessen 04.12.2026: superfast 7 %, an körnigem
// Filmmaterial erfahrungsgemäss mehr). Der Boden steigt deshalb um 30 %.
const hevcBodenFaktor = 130

// sparSchaetzungMB schätzt grob, wie viel Platz die Datei bringen könnte.
// Dient nur dazu, die Warteschlange nach Ertrag zu sortieren — es ist
// ausdrücklich keine Zusage.
func sparSchaetzungMB(info VideoInfo, bodenKbps int) float64 {
	zielKbps := float64(info.VideoBitrateKbps) * erwarteteRestgroesse(info.VideoBitrateKbps, bodenKbps)
	if zielKbps < float64(bodenKbps) {
		zielKbps = float64(bodenKbps)
	}

	gespartKbit := (float64(info.VideoBitrateKbps) - zielKbps) * info.DauerSek
	gespartMB := gespartKbit * 1000 / 8 / 1024 / 1024
	if gespartMB < 0 {
		return 0
	}
	return gespartMB
}

// erwarteteRestgroesse liefert, welcher Anteil der Quellbitrate nach der
// Umwandlung voraussichtlich übrig bleibt. Fette Quellen schrumpfen stärker
// als schlanke — belegt am 21.09.2026 für den fetten Fall (12 Mbit/s auf
// rund 20 %), der schlanke Fall ist eine vorsichtige Annahme.
func erwarteteRestgroesse(quelleKbps, bodenKbps int) float64 {
	verhaeltnis := float64(quelleKbps) / float64(bodenKbps)
	switch {
	case verhaeltnis >= 6: // sehr fett, z. B. 12 Mbit/s bei 1080p
		return 0.20
	case verhaeltnis >= 3:
		return 0.35
	case verhaeltnis >= 2:
		return 0.50
	default: // schon nah am Boden
		return 0.70
	}
}

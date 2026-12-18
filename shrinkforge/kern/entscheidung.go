// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Was mit einer Datei geschieht, entscheidet seit 0.25.0 ihr Inhalt, nicht
// ihr Name (Nutzerwunsch 05.12.2026: "Dateien reinziehen und keine Gedanken
// mehr machen"). Ein kurzes ffprobe genügt, bevor irgendetwas geholt oder
// gerechnet wird. Mit codec=hevc und container=mp4:
//
//	H.265 in MP4 (hvc1, AAC vorn)  nichts zu tun, bleibt liegen
//	H.265 sonst                    nur umpacken (Behälter, Kennung, AAC-Spur)
//	H.264                          messen, ob Umwandeln lohnt; sonst bleibt das
//	                               Bild, nur der Behälter wird gerichtet
//	alles andere (AV1, MPEG-2 …)   immer umwandeln, auch ohne Ersparnis
//
// Mit codec=av1 gilt dasselbe mit AV1 als Ziel. MP4 wird es nur, wenn dabei
// das Bild dort spielt (container.go, MP4Hindernis) — sonst MKV.
//
// Wechsel (seit 0.26.0, Nutzerwunsch 05.12.2026): Ist die Quelle das andere
// moderne Format (AV1 bei codec=hevc, H.265 bei codec=av1), wird sie IMMER
// umgewandelt — der Umschalter codec ist genau dafür da, etwa weil ein Gerät
// AV1 nicht abspielt. Ohne Lücke: auch kurze Clips (fester CRF statt
// Messung) und Halbbilder; fehlen danach Bilder, ist das ein Fehler, und das
// Original bleibt für den nächsten Lauf. Dafür gelten strengere Ziele
// (wechselZielVMAF, wechselZielVMAFPerzentil) und ein grosszügigerer Deckel
// (wechselMaxProzent), denn jedes erneute Umwandeln kostet Qualität.
//
// Eine Datei, deren Umwandeln sich nach der Messung nicht lohnt, bekommt das
// Prüfzeichen in den Namen ("film.cf.1080p.h264.mp4", seit
// 0.28.0, Nutzerwunsch 18.12.2026; bis 0.27.x ".h264", Nutzerentscheidung
// 05.12.2026). Das ist die Erinnerung, dass sie schon gemessen ist: beim
// nächsten Mal wird nicht wieder gemessen. Ob der Codec im Namen wirklich
// drin ist, wird trotzdem jedes Mal nachgesehen (namen.SchonGeprueft).

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/burnersen/ShrinkForge/shrinkforge/namen"
)

// bildEntscheidung: was mit dem Bild einer Datei geschieht.
type bildEntscheidung int

const (
	bildPruefen        bildEntscheidung = iota // umwandeln, wenn es sich lohnt
	bildBleibt                                 // schon im Zielformat
	bildImmerUmwandeln                         // weder Zielformat noch H.264
)

// bildWeg entscheidet nach dem Bildformat der Quelle.
func bildWeg(info VideoInfo, e Einstellungen) bildEntscheidung {
	quelle := strings.ToLower(strings.TrimSpace(info.VideoCodec))
	_, _, verkleinern := ergebnisMasseFuer(info, e)
	switch {
	case quelle == e.Codec && !verkleinern && !info.DolbyVision:
		return bildBleibt
	case quelle == e.Codec:
		// Soll verkleinert werden (maxAufloesung) oder Dolby Vision zu
		// HDR10 werden, muss neu gerechnet werden — wenn es sich lohnt.
		return bildPruefen
	case IstH264(quelle):
		return bildPruefen
	}
	return bildImmerUmwandeln
}

// IstWechsel sagt, ob die Quelle das andere moderne Format ist: AV1 bei
// codec=hevc oder H.265 bei codec=av1.
func IstWechsel(info VideoInfo, e Einstellungen) bool {
	quelle := strings.ToLower(strings.TrimSpace(info.VideoCodec))
	return (quelle == CodecAV1 && e.Codec == CodecHEVC) || (quelle == CodecHEVC && e.Codec == CodecAV1)
}

// WechselWerte stellt die Ziele und den Deckel für einen Wechsel ein.
func WechselWerte(e Einstellungen) Einstellungen {
	e.ZielVMAF = e.WechselZielVMAF
	e.ZielVMAFPerzentil = e.WechselZielVMAFPerzentil
	e.KostenDeckelProzent = e.WechselMaxProzent
	return e
}

// FesterCRF: Für Clips unter mindestDauerSek gibt es keine sinnvollen
// Messfenster. Wird so ein Clip trotzdem umgewandelt, dann mit dem besseren
// Anker — bei hevc CRF 18, etwa VMAF 97,5 (gemessen 04.12.2026). Bei
// Sekunden Film kostet das kaum Platz.
func FesterCRF(e Einstellungen) AutoCQErgebnis {
	return AutoCQErgebnis{
		CRF:            e.AnkerNiedrig,
		ZielErreichbar: true,
		OhneMessung:    true,
		Hinweis:        "zu kurz zum Messen, fester CRF " + fmt.Sprint(e.AnkerNiedrig),
	}
}

// FesterWert (seit 1.4.0, NVENCForges "Fixed CQ"): Ist für den Encoder, der
// rechnet, ein fester Wert eingestellt (festerCQ auf der Karte, festerCRF auf
// dem Prozessor), gilt er statt Auto-CQ. Die Mindestersparnis gilt weiter:
// Wird das Ergebnis nicht genug kleiner, bleibt das Original.
func FesterWert(e Einstellungen) (AutoCQErgebnis, bool) {
	wert := e.FesterCRF
	if AufKarte(e) {
		wert = e.FesterCQ
	}
	if wert <= 0 {
		return AutoCQErgebnis{}, false
	}
	return AutoCQErgebnis{
		CRF:            wert,
		ZielErreichbar: true,
		OhneMessung:    true,
		Fest:           true,
		Hinweis:        fmt.Sprintf("fester Wert %d statt Auto-CQ", wert),
	}, true
}

// FesterWertGueltig: 0 (Auto-CQ) oder ein Wert, den x265, SVT-AV1 und NVENC
// annehmen (1 bis 63; x265 und NVENC nehmen bis 51).
func FesterWertGueltig(wert int) bool { return wert >= 0 && wert <= 63 }

func IstH264(codec string) bool {
	return strings.EqualFold(strings.TrimSpace(codec), "h264")
}

// behaelterPasst sagt, ob eine Datei, deren Bild bleibt, schon richtig
// liegt: im Behälter, den CloudForge für sie wählen würde, H.265 in MP4 mit
// der Apple-Kennung hvc1, und vorn AAC Stereo aus der richtigen Sprache
// (oder gar kein Ton). Seit 0.27.0 gilt AAC 5.1 vorn nicht mehr.
// Sonst wird umgepackt — das dauert Minuten, nicht Stunden.
func behaelterPasst(info VideoInfo, e Einstellungen) bool {
	endung, _ := ergebnisEndung(info, e, true)
	if !strings.EqualFold(filepath.Ext(info.Pfad), endung) {
		return false
	}
	if endung == EndungMP4 && strings.EqualFold(info.VideoCodec, CodecHEVC) &&
		!strings.EqualFold(info.VideoKennung, hevcAppleKennung) {
		return false
	}
	return len(info.Tonspuren) == 0 ||
		(istStereoAAC(info.Tonspuren[0]) && tonQuelle(info.Tonspuren, e.TonSprache) == 0)
}

// TraegtPruefzeichen sagt, ob der Name des Videos das Prüfzeichen trägt
// (namen.SchonGeprueft): schon gemessen, und der Codec im Namen ist der, der
// drin ist.
func TraegtPruefzeichen(info VideoInfo) bool {
	return namen.SchonGeprueft(RohName(info.Pfad), info.VideoCodec)
}

// TraegtKennung sagt, ob der Name vor der Endung auf kennung (".h264")
// endet, gross oder klein geschrieben.
func TraegtKennung(pfad, kennung string) bool {
	return strings.HasSuffix(strings.ToLower(RohName(pfad)), kennung)
}

// UmpackGrund beschreibt für Fenster und Protokoll, warum das Bild bleibt.
func UmpackGrund(k Kandidat, e Einstellungen) string {
	if k.Grund == SchonZielBild {
		return "ist schon " + CodecName(e.Codec)
	}
	return "lohnt nicht umzuwandeln: " + string(k.Grund)
}

// ImmerUmwandelnText erklärt, warum eine Datei ohne Mindestersparnis
// umgewandelt wird.
func ImmerUmwandelnText(info VideoInfo, e Einstellungen) string {
	text := fmt.Sprintf("Bild ist %s, wird immer nach %s umgewandelt", strings.ToUpper(info.VideoCodec), CodecName(e.Codec))
	if IstWechsel(info, e) {
		ziel := "VMAF " + Komma(e.ZielVMAF, 1)
		if e.VMAFPerzentil > 0 {
			ziel = fmt.Sprintf("VMAF %s (Mittel %s)", Komma(e.ZielVMAFPerzentil, 1), Komma(e.ZielVMAF, 1))
		}
		text += ", strengeres Ziel " + ziel
	}
	if e.KostenDeckelProzent > 0 {
		text += fmt.Sprintf(", hoechstens %.0f %% des alten Bildes", e.KostenDeckelProzent)
	}
	return text
}

// RohName ist der Dateiname der Quelle ohne Endung, so wie er ist.
func RohName(quellPfad string) string {
	name := filepath.Base(quellPfad)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

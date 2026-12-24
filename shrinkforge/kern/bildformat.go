// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Wie das Bild des Ergebnisses aussieht: seine Grösse (maxAufloesung, seit
// 0.17.0) und seine Farbangaben — beides wie in NVENCForge.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ErlaubteMaxAufloesungen: kurze Kante des Ergebnisses, wie maxResolution in
// NVENCForge. 0 heisst: die Grösse der Quelle bleibt.
var ErlaubteMaxAufloesungen = map[int]bool{0: true, 720: true, 1080: true, 1440: true, 2160: true}

// ergebnisMasse sagt, wie gross das Ergebnis wird. Ist maxAufloesung gesetzt,
// muss es in ein 16:9-Feld passen — bei 1080 höchstens 1920 × 1080, hochkant
// 1080 × 1920 —, das Seitenverhältnis bleibt, vergrössert wird nie. Genau
// wie NVENCForge; die Schärfung danach nur auf Wunsch (Nutzerwunsch
// 29.09.2026: sie kostet viel Zeit, und die Auflösung allein genügt ihm;
// seit 0.30.0 wieder wählbar, Standard aus: schaerfenFilter).
//
// Beide Kanten werden auf gerade Zahlen abgerundet (das Farbformat 4:2:0
// braucht sie) und so nie grösser als das Feld.
func ergebnisMasse(breite, hoehe, maxAufloesung int) (zielBreite, zielHoehe int, verkleinert bool) {
	if maxAufloesung <= 0 || breite <= 0 || hoehe <= 0 {
		return breite, hoehe, false
	}
	feldKurz := float64(maxAufloesung)
	feldLang := float64(maxAufloesung * 16 / 9)
	feldBreite, feldHoehe := feldLang, feldKurz
	if hoehe > breite {
		feldBreite, feldHoehe = feldKurz, feldLang
	}

	faktor := math.Min(feldBreite/float64(breite), feldHoehe/float64(hoehe))
	if faktor >= 1 {
		return breite, hoehe, false
	}
	return geradeAbrunden(float64(breite) * faktor), geradeAbrunden(float64(hoehe) * faktor), true
}

// geradeAbrunden rundet auf die nächste gerade Zahl darunter. Der kleine
// Zuschlag fängt Rechenungenauigkeiten ab (1079,9999… soll 1080 bleiben).
func geradeAbrunden(wert float64) int {
	return int(math.Floor(wert/2+1e-9)) * 2
}

// ergebnisMasseFuer ist ergebnisMasse für eine Quelle mit den Einstellungen.
// Mit Zuschnitt (seit 1.4.0) zählt das Bild ohne die Ränder.
func ergebnisMasseFuer(info VideoInfo, e Einstellungen) (breite, hoehe int, verkleinert bool) {
	b, h := quellMasse(info)
	return ergebnisMasse(b, h, e.MaxAufloesung)
}

// AufloesungText nennt die Auflösung für die Anzeige, beim Verkleinern mit
// Ziel: "2160p → 1080p". Wer nur umpackt, gibt 0 mit — das Bild bleibt dann,
// wie es ist.
func AufloesungText(info VideoInfo, maxAufloesung int) string {
	text := fmt.Sprintf("%dp", info.Hoehe)
	if _, hoehe, verkleinert := ergebnisMasse(info.Breite, info.Hoehe, maxAufloesung); verkleinert {
		text += fmt.Sprintf(" → %dp", hoehe)
	}
	return text
}

// verkleinernFilter ist der ffmpeg-Filter, der das Bild auf die Grösse des
// Ergebnisses bringt — leer, wenn es bleibt, wie es ist. Skaliert wird mit
// dem Standardverfahren von ffmpeg (bicubic), wie in NVENCForge. Rechnet die
// Karte (seit 0.30.0), skaliert der Prozessor wie sie mit Lanczos
// (karteVerkleinernFilter): Die Messproben schneidet immer der Prozessor zu,
// und sie sollen dasselbe Bild sehen wie der Encode auf der Karte.
// Nachschärfen (seit 0.30.0) gilt wie in NVENCForge nur beim Verkleinern.
//
// Halbbilder (seit 0.31.0, wie NVENCForge): bwdif macht vor allem anderen aus
// jedem Bild ein Vollbild (mode=send_frame: so viele Bilder wie die Quelle,
// die Prüfkette zählt sie). Er steht auch in den Messproben, gemessen wird
// also, was der Encoder am entflochtenen Bild verliert.
func verkleinernFilter(info VideoInfo, e Einstellungen) string {
	var teile []string
	if info.Halbbilder {
		teile = append(teile, EntflechtenFilter)
	}
	// Doppelte Bilder (seit 1.6.0, dopplung.go) vor allem, was rechnet.
	if info.Dopplung.Gesetzt() {
		teile = append(teile, info.Dopplung.Filter())
	}
	// Ränder (seit 1.4.0) fallen vor dem Verkleinern weg; der Prozessor
	// schneidet, scale_cuda kann es nicht (karteVerkleinernFilter).
	if info.Zuschnitt.Gesetzt() {
		teile = append(teile, info.Zuschnitt.Filter())
	}
	if breite, hoehe, verkleinert := ergebnisMasseFuer(info, e); verkleinert {
		filter := fmt.Sprintf("scale=%d:%d", breite, hoehe)
		if AufKarte(e) {
			filter += ":flags=lanczos"
		}
		teile = append(teile, filter+schaerfenFilter(e))
	}
	return strings.Join(teile, ",")
}

// EntflechtenFilter macht aus Halbbildern Vollbilder (NVENCForges
// buildVideoFilter).
const EntflechtenFilter = "bwdif=mode=send_frame"

// Nachschärfen (seit 0.30.0, NVENCForges casStrength, Nutzerwunsch
// 18.12.2026): Der Filter cas (Contrast Adaptive Sharpening) holt nach dem
// Verkleinern etwas Schärfe zurück. Standard ist AUS — schon auf der Karte
// kostet er spürbar Zeit (NVENCForge, 29.07.2026: rund 8 s je 90 s Video
// 4K -> 1080p, der zweitteuerste Posten der Kette; für cas gibt es keinen
// Filter auf der Karte, das Bild muss dafür zurück in den Arbeitsspeicher),
// auf dem Prozessor erst recht. Darum hatte der Nutzer ihn am 29.09.2026 aus
// CloudForge genommen. Wer ihn will: nachschaerfen in der INI, 0,4 wie
// NVENCForge.
const NachschaerfenNVENCForge = 0.4

// schaerfenFilter hängt cas an eine Verkleinerung an, "" wenn aus.
func schaerfenFilter(e Einstellungen) string {
	if e.Nachschaerfen <= 0 {
		return ""
	}
	return ",cas=strength=" + strconv.FormatFloat(e.Nachschaerfen, 'f', -1, 64)
}

// NachschaerfenGueltig sagt, ob ein Wert für nachschaerfen taugt (0 bis 1).
func NachschaerfenGueltig(wert float64) bool {
	return wert >= 0 && wert <= 1
}

// Verkleinern auf der Karte (seit 0.30.0, NVENCForges buildGPUScaleChain):
// Entpackt die Karte, kann sie auch verkleinern — das Bild verlässt dann den
// Grafikspeicher nie. NVENCForge hat gemessen (06.08.2026, 4K -> 1080p,
// 90 s): Prozessor bicubic mit Schärfen 33,5 s, Karte Lanczos mit Schärfen
// 28,1 s, Karte ohne Schärfen 13,4 s. Bicubic auf der Karte war sichtbar
// schlechter, darum Lanczos.
//
// karteVerkleinernFilter ist dieser Filter, "" wenn nichts zu verkleinern
// ist. Mit Nachschärfen holt hwdownload das Bild für cas zurück, sonst geht
// es direkt aus dem Grafikspeicher in den Encoder (bleibtAufKarte).
func karteVerkleinernFilter(info VideoInfo, e Einstellungen) (filter string, bleibtAufKarte bool) {
	breite, hoehe, verkleinert := ergebnisMasseFuer(info, e)
	// bwdif rechnet auf dem Prozessor: bei Halbbildern verkleinert er auch
	// (NVENCForges gpuScaleUsable). Ebenso fps und decimate (seit 1.6.0).
	if !verkleinert || info.Halbbilder || info.Zuschnitt.Gesetzt() || info.Dopplung.Gesetzt() {
		return "", false
	}
	format := "nv12" // die Karte kennt nur verschränkte Formate
	if e.Bittiefe == 10 {
		format = "p010le"
	}
	filter = fmt.Sprintf("scale_cuda=%d:%d:interp_algo=lanczos:format=%s", breite, hoehe, format)
	if e.Nachschaerfen <= 0 {
		return filter, true
	}
	return filter + ",hwdownload,format=" + format + schaerfenFilter(e) + ",format=" + nvencPixel(e), false
}

// farbArgumente übernimmt die Farbangaben der Quelle — genau das, was drin
// steht, wie buildColorOpts in NVENCForge. So bleibt ein HDR-Film als HDR
// gekennzeichnet (PQ oder HLG, BT.2020), und nichts wird dazuerfunden: Fehlt
// eine Angabe, fehlt sie auch im Ergebnis.
//
// Ausgelassen werden nur Werte, die nichts bedeuten ("unknown", "reserved"),
// und die Übertragungskurven bt470m/bt470bg: Die stehen oft fälschlich in
// alten PAL-Dateien und bringen manche Player dazu, das Bild falsch
// darzustellen (ebenfalls wie NVENCForge).
func farbArgumente(info VideoInfo) []string {
	brauchbar := func(wert string) bool {
		wert = strings.ToLower(strings.TrimSpace(wert))
		return wert != "" && wert != "unknown" && wert != "reserved"
	}
	var args []string
	if brauchbar(info.FarbPrimaer) {
		args = append(args, "-color_primaries", info.FarbPrimaer)
	}
	if kurve := strings.ToLower(strings.TrimSpace(info.FarbKurve)); brauchbar(kurve) &&
		kurve != "bt470m" && kurve != "bt470bg" {
		args = append(args, "-color_trc", info.FarbKurve)
	}
	if brauchbar(info.FarbMatrix) {
		args = append(args, "-colorspace", info.FarbMatrix)
	}
	if brauchbar(info.FarbBereich) {
		args = append(args, "-color_range", info.FarbBereich)
	}
	return args
}

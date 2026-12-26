// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Einstellungen aus der INI-Datei. Aufbau bewusst wie beim NVENCForge:
// schluessel=wert, Zeilen mit # sind Kommentare. Beim Start bringt das
// Programm die Datei in Form (seit 0.14.0, wie NVENCForge 2.0): Reihenfolge
// und Erklärungen wie ab Werk, die Werte des Nutzers bleiben. So muss eine
// alte INI nach einem Update nie von Hand nachgepflegt werden.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
	"github.com/burnersen/ShrinkForge/shrinkforge/namen"
)

// Behandlung des Originals nach erfolgreicher Umwandlung.
const (
	OriginalVerschieben = "verschieben" // in den originals-Ordner
	OriginalLoeschen    = "loeschen"    // Papierkorb des Systems, sonst der der Cloud
	OriginalBehalten    = "behalten"    // nichts tun
)

// Grenzen, die nicht aus der INI kommen dürfen, weil sie Unsinn erlauben würden.
const (
	maxKerneHart      = 7  // SVT-AV1 4.2 nutzt ohnehin höchstens 6; 7 bleibt erlaubt, damit alte INIs laden
	minMessfensterSec = 8  // Projekt-Lektion: kürzere Fenster verschieben die CRF-Wahl
	maxCRFHart        = 63 // SVT-AV1-Skala
	maxCRFHEVC        = 51 // x265-Skala
	maxFilmKorn       = 50 // SVT-AV1 film-grain
	// Über die Hälfte hinaus wäre es kein "unteres" Perzentil mehr, sondern
	// läge über dem Median.
	maxVMAFPerzentil = 50
	// Jede Datei braucht ihren eigenen Platz auf der Platte und ihren Anteil
	// an den Kernen; mehr als 8 gleichzeitig teilt selbst ein grosser Rechner
	// zu fein auf.
	maxParallelDateien = 8
)

// standardWerte liefert die Voreinstellung: die Werte des Kerns
// (kern.Standard, dort mit ihrer Geschichte) und die Pfade von ShrinkForge.
func standardWerte() kern.Einstellungen {
	heim, _ := os.UserHomeDir()
	basis := filepath.Join(heim, "shrinkforge")
	e := kern.Standard()
	endung := "" // Windows (seit 1.0.0): ffmpeg.exe, wie werkzeuge.go es auspackt
	if runtime.GOOS == "windows" {
		endung = ".exe"
	}
	e.FFmpegPfad = filepath.Join(basis, "tools", "ffmpeg"+endung)
	e.FFprobePfad = filepath.Join(basis, "tools", "ffprobe"+endung)
	e.ArbeitsOrdner = filepath.Join(basis, "arbeit")
	e.AusgabeOrdnerName = "output"
	e.OriginalOrdnerName = "originals"
	e.OriginalBehandlung = OriginalVerschieben
	e.VorschauBeimAbbruch = true // seit 1.2.0, wie NVENCForges .preview.mkv
	e.Reparieren = true          // seit 1.6.0 (reparatur.go)
	return e
}

// iniZeile beschreibt einen Schlüssel für das Schreiben und Nachrüsten der INI.
type iniZeile struct {
	schluessel string
	wert       func(kern.Einstellungen) string
	erklaerung string
}

// iniAufbau bestimmt Reihenfolge und Kommentare der INI-Datei. Eine neue
// Einstellung wird hier eingetragen und ist damit automatisch les-, schreib-
// und nachrüstbar.
func iniAufbau() []iniZeile {
	return []iniZeile{
		{"ffmpegPfad", func(e kern.Einstellungen) string { return e.FFmpegPfad },
			"Pfad zu ffmpeg. Muss libvmaf, libsvtav1 und libx265 koennen -\n# Ubuntus eigenes ffmpeg hat KEIN libvmaf."},
		{"ffprobePfad", func(e kern.Einstellungen) string { return e.FFprobePfad }, ""},

		{"quellOrdner", func(e kern.Einstellungen) string { return strings.Join(e.QuellOrdner, "|") },
			"Ordner, die der Automatik-Modus abarbeitet. Mehrere mit | trennen.\n# Leer lassen, wenn nur per Drag and Drop gearbeitet wird."},
		{"arbeitsOrdner", func(e kern.Einstellungen) string { return e.ArbeitsOrdner },
			"Lokale Zwischenablage. Niemals direkt in der Cloud rechnen."},
		{"ausgabeOrdnerName", func(e kern.Einstellungen) string { return e.AusgabeOrdnerName },
			"Unterordner neben der Quelldatei fuer das Ergebnis."},
		{"originalOrdnerName", func(e kern.Einstellungen) string { return e.OriginalOrdnerName },
			"Unterordner neben der Quelldatei fuer das Original."},

		{"namensfilter", func(e kern.Einstellungen) string { return namen.FilterText(e.NamensFilter) },
			"Woerter, die aus den Namen der Ergebnisse fallen (seit 0.28.0), mit Komma\n# getrennt. Sie fallen nur hinter dem Titel weg (nach Jahr, Folge S01E01\n# oder der ersten Angabe wie 1080p) und nur neben einer anderen Angabe\n# oder ganz am Ende: \"Charlottes.Web.2006.German.DL.1080p.BluRay\" wird\n# \"Charlottes.Web.2006.1080p\". Aufloesung, Codec und mp4/mkv fallen\n# immer weg und stehen danach genau einmal hinten. Leer = keine Woerter."},

		{"originalBehandlung", func(e kern.Einstellungen) string { return e.OriginalBehandlung },
			"verschieben = in den originals-Ordner (sicher, spart aber keinen Cloud-Platz)\n# loeschen    = in den Papierkorb (Windows, Linux-Desktop); wo es keinen\n#              gibt (Cloud-Laufwerk, Stick), geloescht - die Cloud hat\n#              ihren eigenen Papierkorb (spart dort sofort Platz)\n# behalten    = Original bleibt unberuehrt liegen"},
		{"container", func(e kern.Einstellungen) string { return e.Container },
			"Behaelter (Container) des Ergebnisses: mkv oder mp4. mp4 spielt auf dem\n# iPhone, Apple TV, per AirPlay und im Browser; H.265 bekommt dort die\n# Apple-Kennung hvc1.\n# Ton (seit 0.27.0): 1. AAC Stereo (Standardspur), 2. AAC 5.1 bei\n# Surround, danach die Originalspuren (siehe tonSprache).\n# Seit 0.27.0 wird alles MP4: Ton, den MP4 nicht aufnimmt (DTS, TrueHD,\n# Opus, FLAC), ist dort nur als AAC da; Bild-Untertitel von Blu-ray und DVD\n# kommen als Datei daneben (Film.ger.sup, Infuse und VLC laden sie);\n# Schriften entfallen. Das Protokoll nennt es jeweils.\n# Text-Untertitel kommen ins MP4-Textformat: Text und Zeiten bleiben,\n# Gestaltung faellt weg. Untertitel schalten sich nie von selbst ein,\n# ausser erzwungene (nur fremdsprachige Stellen).\n# Was nur umgepackt wird, wird MP4, wenn sein Bild H.264, H.265 oder AV1 ist.\n# Festlegen auch mit dem Symbol \"ShrinkForge: Ausgabe festlegen\",\n# shrinkforge -ausgabe oder shrinkforge -container mkv|mp4|umschalten.\n# Ab Werk mp4 (seit 0.23.1, vorher mkv)."},

		{"tonSprache", func(e kern.Einstellungen) string { return e.TonSprache },
			"Sprache der Standard-Tonspur (AAC Stereo) und der AAC-5.1-Spur, als\n# Sprachcode: ger, eng, fre ... Sie entstehen aus der ersten Tonspur in\n# dieser Sprache; gibt es keine, aus der ersten Tonspur der Datei.\n# Leer = immer die erste Tonspur. Ab Werk ger (seit 0.27.0)."},

		{"tonArt", func(e kern.Einstellungen) string { return e.TonArt },
			"Wie der Ton ins Ergebnis kommt (seit 1.2.0):\n# beides   = AAC Stereo (Standardspur) und AAC 5.1 vorn, dahinter alle\n#            Originalspuren 1:1. Spielt ueberall, nichts geht verloren.\n# kopieren = jede Tonspur 1:1, nichts neu gemacht (Spur in tonSprache\n#            vorn). In mp4 wird nur Ton AAC, den mp4 nicht aufnimmt (DTS,\n#            TrueHD); wer den behalten will, nimmt container=mkv.\n# aac      = alles AAC: Stereo und 5.1 vorn, jede weitere Spur AAC mit\n#            ihren Kanaelen (hoechstens 5.1). Spielt auf jedem Geraet und ist\n#            am kleinsten.\n# Neu gemachter Ton bekommt die Kanaele an die richtige Stelle (5.1(side)\n# wird 5.1), hoechstens 48 kHz. Ab Werk beides."},

		{"codec", func(e kern.Einstellungen) string { return e.Codec },
			"Bildformat des Ergebnisses: hevc (H.265, ab Werk seit 0.24.0) oder av1.\n# hevc spielt ueberall auf Apple-Geraeten, auch auf dem Apple TV 4K und per\n# AirPlay; av1 wird bei gleicher Qualitaet etwas kleiner und ist auf der CPU\n# schneller, spielt aber auf aelteren Geraeten nicht.\n# Festlegen auch mit dem Symbol \"ShrinkForge: Ausgabe festlegen\" oder\n# shrinkforge -ausgabe (fragt Bildformat und Behaelter ab)."},
		{"hevcPreset", func(e kern.Einstellungen) string { return e.HEVCPreset },
			kern.HEVCPresetText},
		{"hevcEncoder", func(e kern.Einstellungen) string { return e.HEVCEncoder },
			"Grafikkarte fuer hevc UND av1 (av1 seit 0.29.0):\n# auto  = NVIDIA-Grafikkarte (hevc_nvenc, av1_nvenc ab RTX 40), wenn ffmpeg\n#         sie kennt UND ein Probebild klappt, sonst die CPU (libx265,\n#         libsvtav1). Die Karte rechnet mit ihrer eigenen, in NVENCForge\n#         gemessenen CQ-Skala (hevc 26/30 in 20 bis 34, av1 24/32 in 16\n#         bis 44); die Anker unten gelten dann nicht. Sie entpackt H.264,\n#         H.265, AV1 und VP9 bis 50 Mbit/s selbst, sonst der Prozessor.\n# x265  = immer die CPU.\n# nvenc = immer die Karte, ohne Probebild."},
		{"nvencPreset", func(e kern.Einstellungen) string { return e.NVENCPreset },
			kern.NVENCPresetText},
		{"hevcAnkerNiedrig", func(e kern.Einstellungen) string { return strconv.Itoa(e.HEVCAnkerNiedrig) },
			"Wie ankerNiedrig/ankerHoch/crfMin/crfMax, aber fuer hevc (x265-Skala 0\n# bis 51). Gemessen 04.12.2026 (superfast, 10 Bit, 1080p): CRF 18 etwa\n# VMAF 97,5, CRF 20 etwa 96,8, CRF 23 etwa 95,3, CRF 26 etwa 93."},
		{"hevcAnkerHoch", func(e kern.Einstellungen) string { return strconv.Itoa(e.HEVCAnkerHoch) }, ""},
		{"hevcCrfMin", func(e kern.Einstellungen) string { return strconv.Itoa(e.HEVCCRFMin) }, ""},
		{"hevcCrfMax", func(e kern.Einstellungen) string { return strconv.Itoa(e.HEVCCRFMax) }, ""},
		{"keyframeSek", func(e kern.Einstellungen) string { return strconv.Itoa(e.KeyframeSek) },
			"Hoechstens so viele Sekunden zwischen zwei Schluesselbildern (gilt fuer\n# hevc und av1). Verlustfreies Schneiden springt auf das Schluesselbild davor:\n# kleiner = genauere Schnitte, aber etwas groessere Dateien. Erlaubt: 1 bis 10."},
		{"wechselZielVMAF", func(e kern.Einstellungen) string { return zahl(e.WechselZielVMAF) },
			"Wechsel zwischen den modernen Formaten (seit 0.26.0): Ist die Quelle AV1\n# und codec=hevc (oder H.265 und codec=av1), wird IMMER umgewandelt, auch\n# wenn die Datei groesser wird - etwa weil ein Geraet AV1 nicht abspielt.\n# Dafuer gelten strengere Ziele, denn jedes erneute Umwandeln kostet etwas\n# Qualitaet: wechselZielVMAF statt zielVMAF, wechselZielVMAFPerzentil statt\n# zielVMAFPerzentil. Gilt auch fuer den Befehl av1nachhevc. Ab Werk 96."},
		{"wechselZielVMAFPerzentil", func(e kern.Einstellungen) string { return zahl(e.WechselZielVMAFPerzentil) }, "Ab Werk 93."},
		{"wechselMaxProzent", func(e kern.Einstellungen) string { return zahl(e.WechselMaxProzent) },
			"So viel Prozent der Quelle darf das neue Bild beim Wechsel hoechstens\n# kosten. Bis dahin haelt Auto-CQ die Ziele; braucht es mehr, wird die\n# Qualitaet so weit gesenkt, dass die Grenze haelt. Umgewandelt wird trotzdem.\n# Gemessen 05.12.2026 an einem schlanken AV1 (1080p30, 1,9 Mbit/s,\n# superfast), VMAF-Mittel gegen das AV1:\n#   104 %  94,5      130 %  95,7      162 %  96,6\n# Fettere AV1 werden als H.265 oft kaum groesser oder sogar kleiner.\n# Jedes erneute Umwandeln kostet etwas Qualitaet; gruendlichere Presets\n# (faster, fast) brachten bei gleicher Groesse kaum mehr (+0,15), dauerten\n# aber 35 bis 45 % laenger. Ab Werk 140 (bis 0.25.0: av1nachhevcMaxProzent,\n# 120). Erlaubt: 100 bis 300."},
		{"preset", func(e kern.Einstellungen) string { return strconv.Itoa(e.Preset) },
			"SVT-AV1-Preset: hoeher = schneller, aber groesser bei gleicher Qualitaet.\n# 11 ist das schnellste - 12 und 13 rechnet SVT-AV1 4.2 intern als 11.\n# Gemessen 25.09.2026 auf dem netcup-Server (8 Kerne), 1080p mit 50\n# Bildern/s, 10 Bit: preset 8 = 0,91x, preset 9 = 1,27x Echtzeit.\n# Filme mit 30 Bildern/s laufen entsprechend schneller (preset 9: 2,2x)."},
		{"kerne", func(e kern.Einstellungen) string { return strconv.Itoa(e.Kerne) },
			"Parallelitaet fuer SVT-AV1 (dessen Wert lp), keine feste Kernzahl.\n# 6 ist das Maximum - hoehere Werte kappt SVT-AV1 4.2 auf 6. Ein Film\n# belegt damit gut 6 der 8 Kerne (netcup, gemessen 25.09.2026)."},
		{"parallelDateien", func(e kern.Einstellungen) string { return strconv.Itoa(e.ParallelDateien) },
			"Wie viele Dateien gleichzeitig umgewandelt werden. 1 = eine nach der\n# anderen (ab Werk). Lohnt sich auf grossen Prozessoren: Ein einzelner Film\n# nutzt bei SVT-AV1 nur gut 6 Kerne, egal wie viele der Rechner hat.\n# Gemessen 01.10.2026 auf dem netcup-Server (8 Kerne), 1080p50, preset 9:\n# 2 gleichzeitig = 17 % mehr Durchsatz; jede einzelne Datei dauert dabei\n# fast doppelt so lange. Die Kerne werden nicht aufgeteilt - mit\n# aufgeteilten Threads (lp 3 je Datei) war es 6 % LANGSAMER als nacheinander.\n# Faustregel: etwa eine Datei je 4 Kerne des Rechners (8 Kerne: 2).\n# Dabei entfaellt das Vorab-Holen der naechsten Datei (die anderen rechnen\n# derweil), jede Datei braucht ihren eigenen Platz auf der Platte und\n# Arbeitsspeicher, und maxStundenProDatei gilt mal parallelDateien.\n# -analyse misst immer eine nach der anderen. Erlaubt: 1 bis 8."},
		{"bittiefe", func(e kern.Einstellungen) string { return strconv.Itoa(e.Bittiefe) },
			"Bittiefe des Ergebnisses: 8 oder 10. 10 Bit beugt Streifen in\n# Farbverlaeufen (Banding) vor - auch bei 8-Bit-Quellen. Gemessen 25.09.2026\n# auf dem netcup-Server: 10 Bit kostet etwa 20 % Tempo, die Datei wird\n# nicht groesser. (Auf dem alten Contabo-VPS waren es noch 50 % Tempo.)"},
		{"maxAufloesung", func(e kern.Einstellungen) string { return strconv.Itoa(e.MaxAufloesung) },
			"Hoechste Aufloesung des Ergebnisses (kurze Kante), wie maxResolution in\n# NVENCForge: Groesseres Material wird verkleinert, das Seitenverhaeltnis\n# bleibt, vergroessert wird nie. 1080 = hoechstens 1920 x 1080 (hochkant\n# 1080 x 1920). Nachschaerfen siehe nachschaerfen. Erlaubt: 0 (aus, Aufloesung wie die\n# Quelle), 720, 1080, 1440, 2160. Ab Werk 0.\n# Achtung: Mit originalBehandlung=loeschen ist die hoehere Aufloesung danach\n# weg. Was nur umgepackt wird, behaelt seine Aufloesung."},
		{"nachschaerfen", func(e kern.Einstellungen) string { return zahl(e.Nachschaerfen) },
			"Nachschaerfen nach dem Verkleinern (seit 0.30.0, cas wie casStrength in\n# NVENCForge): Staerke 0 bis 1, 0 = aus. Gilt nur, wenn maxAufloesung\n# wirklich verkleinert. Ab Werk 0: es kostet viel Zeit (auf der Grafikkarte\n# muss das Bild dafuer zurueck in den Arbeitsspeicher, NVENCForge mass\n# 4K -> 1080p 28 statt 13 s je 90 s Video), auf dem Prozessor erst recht.\n# NVENCForge nimmt 0.4."},
		{"reparieren", func(e kern.Einstellungen) string { return jaNein(e.Reparieren) },
			"Fehlerhafte Videos beim Umwandeln reparieren (seit 1.6.0): ja oder nein,\n# ab Werk ja. Bilder in falscher Reihenfolge, ein falsches Tempo und\n# ungleichmaessige Bilder werden vor dem Umwandeln verlustfrei gerichtet,\n# regelmaessig doppelte Bilder (24 auf 25 oder 30 aufgeblasen) fallen beim\n# Umwandeln weg. Nur bei bewiesenen Fehlern; heile Videos kostet es ein paar\n# Sekunden. Einzeln und ohne Umwandeln: shrinkforge -reparieren DATEI."},
		{"raenderAbschneiden", func(e kern.Einstellungen) string { return jaNein(e.RaenderAbschneiden) },
			"Schwarze Raender abschneiden (seit 1.4.0, wie AutoCrop in NVENCForge): ja\n# oder nein, ab Werk nein. Gesucht wird an neun Stellen des Films; geschnitten\n# wird nur, wenn sich zwei Drittel einig sind, mindestens 2 % und hoechstens\n# 50 % der Flaeche wegfallen, nie bei Bild-Untertiteln (PGS, VobSub) und nie,\n# wenn im Balken Untertitel eingebrannt sind. Mit Auto-CQ wird das Ergebnis\n# dabei eher etwas groesser: Ohne Balken misst VMAF nur das echte Bild, und\n# der Film bekommt genau die eingestellte Qualitaet (NVENCForge, gemessen)."},
		{"festerCRF", func(e kern.Einstellungen) string { return strconv.Itoa(e.FesterCRF) },
			"Fester Wert statt Auto-CQ auf dem Prozessor (seit 1.4.0, wie \"Fixed CQ\" in\n# NVENCForge): CRF fuer x265 bzw. SVT-AV1, 1 bis 63. 0 = Auto-CQ misst (ab\n# Werk). Ohne Messung zaehlt nur noch die Mindestersparnis. Richtwerte:\n# x265 22, SVT-AV1 30."},
		{"festerCQ", func(e kern.Einstellungen) string { return strconv.Itoa(e.FesterCQ) },
			"Fester Wert statt Auto-CQ auf der Grafikkarte (seit 1.4.0): CQ fuer NVENC,\n# 1 bis 51. 0 = Auto-CQ misst (ab Werk). Richtwert: H.265 28, AV1 32."},
		{"varianceBoost", func(e kern.Einstellungen) string { return jaNein(e.VarianceBoost) },
			"Variance Boost (SVT-AV1): gibt ruhigen, glatten und dunklen Flaechen (Waende,\n# Haut, Schatten) mehr Bits - genau dort entstehen sonst Kloetzchen und\n# Streifen. Gemessen 26.09.2026 an einem 1080p50-Film: bei gleichem CRF\n# 26 % groesser und +0,56 VMAF; beim VMAF-Ziel waehlt Auto-CQ dafuer einen\n# hoeheren CRF, die Datei wird dann kaum groesser. ja oder nein, ab Werk ja\n# (seit 0.19.0, vorher nein). Mit welcher Einstellung eine Datei entstand,\n# steht im Protokoll."},
		{"varianceBoostStaerke", func(e kern.Einstellungen) string { return strconv.Itoa(e.VarianceBoostStaerke) },
			"Staerke des Variance Boost (SVT-AV1: variance-boost-strength). Wirkt nur\n# mit varianceBoost=ja - ein- und ausgeschaltet wird nur dort. Laut SVT-Doku:\n#   1 = mild   - fuer Zeichentrick und sehr glatte, ruhige Bilder\n#   2 = sanft  - passt zu den meisten echten Filmen (EMPFOHLEN, ab Werk)\n#   3 = mittel - fuer Standbilder und Filme, in denen sich sehr kontrast-\n#                reiche und sehr kontrastarme Szenen abwechseln (Horror)\n#   4 = stark  - sehr aggressiv, nur fuer Sonderfaelle, in denen Details\n#                in ruhigen Flaechen ueber allem stehen\n# Hoeher = ruhige Flaechen bekommen mehr Bits. Mit Staerke 2 blieb die Datei\n# beim VMAF-Ziel etwa gleich gross (gemessen 26.09.2026), die Bits werden\n# also eher umverteilt. Ob es besser aussieht, zeigt nur das Auge.\n# Erlaubt: 1 bis 4."},
		{"varianceOktil", func(e kern.Einstellungen) string { return strconv.Itoa(e.VarianceOktil) },
			"Wie waehlerisch der Variance Boost ist (SVT-AV1: variance-octile). Wirkt\n# nur mit varianceBoost=ja. SVT betrachtet jeden Bildblock in Achteln:\n# 1 = ein ruhiges Achtel genuegt, damit der Block mehr Bits bekommt,\n# 8 = der ganze Block muss ruhig sein. Kleiner = mehr Bloecke bekommen mehr,\n# auch unruhige - die Datei waechst. Groesser = sparsamer, aber einzelne\n# ruhige Stellen koennen schlechter aussehen als ihre Umgebung. Die SVT-Doku\n# empfiehlt 4 bis 7; 5 ist EMPFOHLEN und ab Werk (zugleich der Werkswert\n# von SVT-AV1). Erlaubt: 1 bis 8."},
		{"tune0", func(e kern.Einstellungen) string { return jaNein(e.Tune0) },
			"tune 0 (SVT-AV1): stimmt den Encoder auf den Seheindruck ab statt auf die\n# Rechengenauigkeit PSNR (Standard von SVT-AV1). Gemessen 26.09.2026 an einem\n# 1080p50-Film: beim gleichen VMAF-Ziel etwa 3 % groesser. VMAF sieht den\n# Unterschied nicht, nur das Auge. ja oder nein, ab Werk ja (seit 0.20.0,\n# vorher nein)."},
		{"filmKorn", func(e kern.Einstellungen) string { return strconv.Itoa(e.FilmKorn) },
			"Filmkorn (SVT-AV1 film-grain): Der Player legt beim Abspielen feines\n# kuenstliches Korn ueber das Bild. Das gibt koernigen Filmen ihren Look\n# zurueck und kann Kloetzchen und Streifen in dunklen, glatten Flaechen\n# ueberdecken. 0 = aus (ab Werk), 1 bis 50 = Staerke; fuer leicht koernige\n# Filme etwa 4 bis 8. Ob es gefaellt, zeigt nur das Auge.\n# ACHTUNG, SEHR LANGSAM: SVT-AV1 schaetzt dafuer das Rauschen jedes Bildes\n# ab. Gemessen 01.10.2026 auf dem netcup-Server an einem 1080p50-Film mit\n# preset 9: 280 statt 33 Sekunden je Minute Film - 8,5-mal so lange. SVT-AV1\n# raet selbst ab preset 7 davon ab.\n# Das Korn kommt nur in den fertigen Film, nie in die Messproben (sonst\n# wertet VMAF das Korn als Fehler und Auto-CQ waehlt viel zu teuer), und die\n# Quelle wird dafuer nicht entrauscht (film-grain-denoise=0): sonst passt\n# das Ergebnis nicht mehr zu den Messproben und wirkt wachsartig glatt. Die\n# Datei wird so nur rund 1 % groesser. Erlaubt: 0 bis 50."},
		{"vmafPerzentil", func(e kern.Einstellungen) string { return strconv.Itoa(e.VMAFPerzentil) },
			"Woran Auto-CQ die Qualitaet misst. 5 (ab Werk) = am 5-%-Perzentil der\n# Bildwerte: 95 % der gemessenen Bilder sind mindestens so gut. Das faengt\n# einzelne schwache Szenen, die im Mittelwert untergehen wuerden - dann\n# gilt zielVMAFPerzentil UND zusaetzlich zielVMAF fuer den Mittelwert\n# (Sicherheitsnetz). 0 = am Mittelwert wie bis 0.18.0 - dann gilt\n# zielVMAF. Erlaubt: 0 bis 50.\n# Ehrlich: In sehr dunklen Szenen ist VMAF selbst wenig empfindlich. Gegen\n# Kloetzchen in Schatten hilft dort eher varianceBoost."},
		{"zielVMAFPerzentil", func(e kern.Einstellungen) string { return zahl(e.ZielVMAFPerzentil) },
			"Qualitaetsziel fuer das Perzentil (gilt mit vmafPerzentil groesser 0) -\n# wie zielVMAF eine UNTERGRENZE. Das 5-%-Perzentil liegt immer unter dem\n# Mittelwert. Gemessen 01.10.2026 an 6 Filmen (preset 9, 10 Bit): Mit 92\n# werden die Dateien im Schnitt so gross wie mit zielVMAF=96 am Mittelwert;\n# Filme mit einzelnen schwachen Szenen bis 33 % groesser - genau dort sollen\n# die Bits hin. Gleichmaessige Filme werden kleiner, aber nie schlechter als\n# zielVMAF fuer den Mittelwert erlaubt (Sicherheitsnetz, siehe dort).\n# Faustregel: Mittelwert-Ziel minus 4 (95 -> 91, 96 -> 92, 96,5 -> 92,5\n# bis 93). Ab Werk 92."},
		{"zielVMAF", func(e kern.Einstellungen) string { return zahl(e.ZielVMAF) },
			"Qualitaetsziel fuer den Mittelwert. Gilt IMMER: mit vmafPerzentil=0\n# allein, sonst als Sicherheitsnetz zusaetzlich zum Perzentil (seit 0.19.1).\n# Anlass: Bei einem sehr gleichmaessigen Film hielt das Perzentil sein Ziel\n# schon bei CRF 40, der Mittelwert lag dort aber bei 94,4 - schlechter, als\n# es zielVMAF=95 bis dahin erlaubt hatte. Mit dem Netz wurde es CRF 36\n# (Mittel 95,1). So wird keine Datei schlechter als nur mit zielVMAF.\n# Auto-CQ haelt es als UNTERGRENZE: das Ergebnis liegt nicht\n# darunter, solange das Material es ueberhaupt hergibt. Anhaltspunkte,\n# gemessen 25.09.2026 an einer 1080p-Szene mit preset 9 und 10 Bit\n# (Original 12,3 Mbit/s):\n#   VMAF 93   = CRF 33, 2,2 Mbit/s - sichtbar weicher, Kloetzchen, Streifen\n#   VMAF 96   = CRF 28, 3,2 Mbit/s\n#   VMAF 97,5 = CRF 24, 4,2 Mbit/s\n#   VMAF 98   = CRF 20, 5,2 Mbit/s - kaum vom Original zu unterscheiden\n# 1080p-Filme mit 50 Bildern/s erreichen 98 meist gar nicht (26.09.2026:\n# nur 3 von 23 Filmen) - dort greift plateauToleranz.\n# Wer das Ziel aendert, legt die Anker so, dass der bessere darueber landet."},
		{"ankerNiedrig", func(e kern.Einstellungen) string { return strconv.Itoa(e.AV1Anker()[0]) },
			"Die zwei CRF-Werte, die Auto-CQ zuerst misst, um die Kurve zu schaetzen.\n# Der niedrige sollte ueber dem Ziel landen, der hohe darunter: fuer\n# Ziel 94 bis 95 etwa 22 und 32 (ab Werk), fuer Ziel 96 bis 98 etwa 16\n# und 26. Am Perzentil mit zielVMAFPerzentil 92 (ab Werk) passen 22 und 32\n# ebenfalls (gemessen 01.10.2026). Der niedrige ist zugleich die beste\n# Qualitaet, die Auto-CQ je anbietet."},
		{"ankerHoch", func(e kern.Einstellungen) string { return strconv.Itoa(e.AV1Anker()[1]) }, ""},
		{"crfMin", func(e kern.Einstellungen) string { return strconv.Itoa(e.AV1Anker()[2]) },
			"Klemme: Auto-CQ verlaesst diesen Bereich nie."},
		{"crfMax", func(e kern.Einstellungen) string { return strconv.Itoa(e.AV1Anker()[3]) }, ""},
		{"kostenDeckelProzent", func(e kern.Einstellungen) string { return zahl(e.KostenDeckelProzent) },
			"Kosten-Deckel wie bei NVENCForge: Das Bild darf hoechstens so viel Prozent\n# der Quelle kosten (gemessen an den Messstellen). Greift nur bei schon\n# stark komprimierten Quellen - dort sinkt die Qualitaet dann UNTER das Ziel.\n# Ab Werk 0 = kein Deckel (seit 0.11.2): Gedeckelte Vergleichsclips mit\n# VMAF 93 sahen am 27.09.2026 deutlich schlechter aus als das Original.\n# Ohne Deckel bleibt die Qualitaet beim Ziel; was dabei keine\n# mindestErsparnisProzent spart, wird nur verlustfrei umgepackt.\n# Wer ihn trotzdem will: 50 = hoechstens die Haelfte der Quelle. Ist der\n# Deckel gar nicht einzuhalten, bleibt die Qualitaetswahl stehen."},

		{"messfensterAnzahl", func(e kern.Einstellungen) string { return strconv.Itoa(e.MessfensterAnzahl) },
			"Wie viele Stichproben Auto-CQ misst (siehe messfensterGezielt). 4 ab Werk\n# (seit 0.20.0, vorher 5). Mit 3 lag die Groessen-Vorhersage am 27.09.2026\n# bis 10 Prozentpunkte neben dem ganzen Film. Mehr Stichproben messen\n# genauer, aber laenger: 5 statt 3 kostete etwa zwei Drittel mehr Messzeit."},
		{"messfensterSek", func(e kern.Einstellungen) string { return zahl(e.MessfensterSek) },
			"Laenge je Stichprobe in Sekunden, ab Werk 9 (seit 0.20.0, vorher 8).\n# NIEMALS unter 8 - kuerzere Fenster verschieben die CRF-Wahl um mehrere\n# Stufen (gemessen im NVENCForge-Projekt)."},
		{"messfensterGezielt", func(e kern.Einstellungen) string { return jaNein(e.MessfensterGezielt) },
			"Stichproben an den schwersten Stellen (seit 0.30.0, wie NVENCForge):\n# ffprobe liest einmal die Paketgroessen der Filmspur (kein Dekodieren,\n# Sekunden), die schwerste Stelle ist immer dabei, die uebrigen verteilen\n# sich ueber die schwereren 80 %. Vorspann, Abspann (je 5 %) und\n# Schwarzbilder zaehlen nicht. Ist das Profil flach oder nicht lesbar,\n# bleibt es gleichmaessig verteilt. ja oder nein, ab Werk ja."},
		{"plateauToleranz", func(e kern.Einstellungen) string { return zahl(e.PlateauToleranz) },
			"Ist das Ziel nicht erreichbar, darf Auto-CQ hoechstens so viel VMAF unter\n# dem besten Wert (bei ankerNiedrig) bleiben, um Platz zu sparen. 0,5 wie in\n# NVENCForge (Entscheidung des Nutzers: das Bild ist wichtiger als die\n# letzten Prozent Platz)."},
		{"plateauMindestSparen", func(e kern.Einstellungen) string { return zahl(e.PlateauMindestSpa) },
			"Der Aufstieg wird nur genommen, wenn er je CRF-Stufe im Mittel mindestens\n# so viel Prozent spart."},

		{"mindestErsparnisProzent", func(e kern.Einstellungen) string { return zahl(e.MindestErsparnisProzent) },
			"Wird die Datei nicht um mindestens so viel Prozent kleiner, wird sie nicht\n# umgewandelt, sondern nur verlustfrei umgepackt (Bild unveraendert, wie\n# NVENCForge; MKV oder MP4, siehe container) und als name.h264.mkv o. ae.\n# in output gelegt; das Original\n# wandert wie sonst nach originals. Zweimal geprueft: gleich nach der\n# Qualitaetsmessung aus den Messproben hochgerechnet (spart die ganze\n# Rechenzeit) und nach dem Umwandeln an der echten Datei.\n# Ab Werk 7 (seit 0.20.0, vorher 10)."},

		{"platzReserveGB", func(e kern.Einstellungen) string { return strconv.Itoa(e.PlatzReserveGB) },
			"So viel Platz bleibt immer frei. Sonst wartet das Programm."},
		{"vollpruefung", func(e kern.Einstellungen) string { return jaNein(e.Vollpruefung) },
			"Ergebnis vor dem Ablegen einmal komplett dekodieren. Gemessen 23.09.2026:\n# kostet 23-27 Min je 55-Min-Film. Die schnellen Pruefungen (Groesse,\n# Spieldauer, Ton- und Untertitelspuren) laufen immer. Einschalten, wenn die\n# Originale sofort geloescht werden (originalBehandlung=loeschen)."},
		{"maxStundenProDatei", func(e kern.Einstellungen) string { return strconv.Itoa(e.MaxStundenProDatei) },
			"Notbremse: dauert eine Datei laenger, wird sie uebersprungen."},
	}
}

func zahl(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
func jaNein(b bool) string {
	if b {
		return "ja"
	}
	return "nein"
}

// ausgemusterteSchluessel braucht das Programm nicht mehr. Beim Aufräumen
// verschwinden sie still aus der INI. Jede andere unbekannte Zeile — etwa ein
// vertippter Schlüssel — wird beim Start genannt: ihr Wert hat nie gewirkt.
var ausgemusterteSchluessel = map[string]bool{
	"autoCrop":         true, // seit 0.9.0: war nie eingebaut, täuschte eine Wirkung nur vor
	"parallelerUpload": true, // seit 0.9.0: ebenso
	"tonSchwelleKbps":  true, // seit 0.14.0: Ton wird immer 1:1 kopiert
	"tonZielKbps":      true, // seit 0.14.0: ebenso
	// seit 0.26.0: heisst wechselMaxProzent und gilt in beide Richtungen;
	// der alte Wert (ab Werk 120) soll nicht die neuen 140 verdecken.
	"av1nachhevcMaxProzent": true,
}

// iniSicherungEndung: So heisst die bisherige Fassung, bevor das Aufräumen
// die INI neu schreibt. Es gibt immer nur diese eine Sicherung.
const iniSicherungEndung = ".bak"

// utf8BOM ist die unsichtbare Markierung, die Windows-Editoren gern an den
// Anfang einer Textdatei setzen.
const utf8BOM = string(rune(0xFEFF))

// EinstellungenLaden liest die INI. Fehlt sie, wird sie mit den Standardwerten
// angelegt. Danach bringt iniAufraeumen sie in Form; was es dabei getan hat,
// steht in hinweise (für den Start-Bildschirm).
func EinstellungenLaden(pfad string) (e kern.Einstellungen, hinweise []string, err error) {
	e = standardWerte()

	alt, err := os.ReadFile(pfad)
	if errors.Is(err, fs.ErrNotExist) {
		if schreibErr := iniAnlegen(pfad, e); schreibErr != nil {
			return e, nil, fmt.Errorf("INI konnte nicht angelegt werden: %w", schreibErr)
		}
		kern.CodecWerteAnwenden(&e)
		return e, nil, nil
	}
	if err != nil {
		return e, nil, fmt.Errorf("INI nicht lesbar: %w", err)
	}

	unbekannt, err := iniWerteLesen(string(alt), &e)
	if err != nil {
		return e, nil, err
	}
	// Aufgeräumt wird mit den Werten, wie der Nutzer sie eingetragen hat.
	// pruefeGrenzen ändert danach nur, womit das Programm rechnet.
	hinweise = iniAufraeumen(pfad, string(alt), e, unbekannt)
	pruefeGrenzen(&e)
	return e, hinweise, nil
}

// iniWerteLesen übernimmt jede Zeile schluessel=wert in e. Zurück kommen die
// Zeilen, die das Programm nicht kennt — ausgemusterte Schlüssel ausgenommen.
// Ein ungültiger Wert ist ein Fehler: dann wird auch nichts aufgeräumt.
func iniWerteLesen(inhalt string, e *kern.Einstellungen) (unbekannt []string, err error) {
	// Windows-Editoren setzen gern eine unsichtbare Markierung (BOM) an den
	// Anfang — sie gehört nicht zur ersten Zeile.
	inhalt = strings.TrimPrefix(inhalt, utf8BOM)
	bekannt := bekannteSchluessel()
	for nummer, zeile := range strings.Split(inhalt, "\n") {
		zeile = strings.TrimSpace(zeile)
		if zeile == "" || strings.HasPrefix(zeile, "#") {
			continue
		}
		schluessel, wert, ok := strings.Cut(zeile, "=")
		if !ok {
			unbekannt = append(unbekannt, zeile)
			continue
		}
		schluessel, wert = strings.TrimSpace(schluessel), strings.TrimSpace(wert)
		if !bekannt[schluessel] {
			if !ausgemusterteSchluessel[schluessel] {
				unbekannt = append(unbekannt, schluessel)
			}
			continue
		}
		if err := wertUebernehmen(e, schluessel, wert); err != nil {
			return nil, fmt.Errorf("INI Zeile %d (%s): %w", nummer+1, schluessel, err)
		}
	}
	return unbekannt, nil
}

func bekannteSchluessel() map[string]bool {
	bekannt := make(map[string]bool)
	for _, z := range iniAufbau() {
		bekannt[z.schluessel] = true
	}
	return bekannt
}

// iniAufraeumen schreibt die INI neu, wenn sie von der Werksform abweicht:
// Reihenfolge und Erklärungen aus iniAufbau, die Werte aus e. Vorher kommt
// die bisherige Fassung in die Sicherung — mit allem, was danach nicht mehr
// drinsteht (eigene Kommentare, unbekannte Zeilen).
//
// Scheitert etwas, bleibt die INI, wie sie ist. Die Werte gelten trotzdem,
// nur die Form ist nicht aufgeräumt — deshalb ein Hinweis statt eines
// Fehlers, der den Lauf verhindern würde.
func iniAufraeumen(pfad, alt string, e kern.Einstellungen, unbekannt []string) []string {
	neu := iniText(e)
	if neu == alt {
		return nil
	}
	sicherung := pfad + iniSicherungEndung
	if err := dateiErsetzen(sicherung, alt); err != nil {
		return []string{fmt.Sprintf("INI nicht aufgeraeumt, Sicherung nicht schreibbar: %v", err)}
	}
	if err := dateiErsetzen(pfad, neu); err != nil {
		return []string{fmt.Sprintf("INI nicht aufgeraeumt: %v", err)}
	}
	hinweise := []string{"INI aufgeraeumt (Reihenfolge und Erklaerungen wie ab Werk, deine Werte bleiben)," +
		" vorherige Fassung: " + sicherung}
	if len(unbekannt) > 0 {
		hinweise = append(hinweise, "Unbekannt und deshalb entfernt (steht noch in der Sicherung): "+
			strings.Join(unbekannt, ", "))
	}
	return hinweise
}

// wertUebernehmen setzt genau einen Schlüssel. Ein unbekannter Schlüssel ist
// kein Fehler — so überlebt eine INI auch das Zurückrüsten auf eine ältere
// Programmfassung.
func wertUebernehmen(e *kern.Einstellungen, schluessel, wert string) error {
	switch schluessel {
	case "ffmpegPfad":
		e.FFmpegPfad = wert
	case "ffprobePfad":
		e.FFprobePfad = wert
	case "quellOrdner":
		e.QuellOrdner = ordnerlisteLesen(wert)
	case "arbeitsOrdner":
		e.ArbeitsOrdner = wert
	case "ausgabeOrdnerName":
		e.AusgabeOrdnerName = wert
	case "originalOrdnerName":
		e.OriginalOrdnerName = wert
	case "namensfilter":
		e.NamensFilter = namen.FilterLesen(wert)
	case "originalBehandlung":
		return behandlungLesen(e, wert)
	case "container":
		return containerLesen(e, wert)
	case "tonSprache":
		e.TonSprache = strings.ToLower(strings.TrimSpace(wert))
	case "tonArt":
		return kern.TonArtLesen(e, wert)
	case "codec":
		return kern.CodecLesen(e, wert)
	case "hevcPreset":
		return kern.HEVCPresetLesen(e, wert)
	case "hevcEncoder":
		return kern.HEVCEncoderLesen(e, wert)
	case "nvencPreset":
		return kern.NVENCPresetLesen(e, wert)
	case "hevcAnkerNiedrig":
		return ganzzahl(wert, 0, maxCRFHEVC, &e.HEVCAnkerNiedrig)
	case "hevcAnkerHoch":
		return ganzzahl(wert, 0, maxCRFHEVC, &e.HEVCAnkerHoch)
	case "hevcCrfMin":
		return ganzzahl(wert, 0, maxCRFHEVC, &e.HEVCCRFMin)
	case "hevcCrfMax":
		return ganzzahl(wert, 0, maxCRFHEVC, &e.HEVCCRFMax)
	case "keyframeSek":
		return ganzzahl(wert, 1, 10, &e.KeyframeSek)
	case "wechselZielVMAF":
		return kommazahl(wert, 1, 100, &e.WechselZielVMAF)
	case "wechselZielVMAFPerzentil":
		return kommazahl(wert, 1, 100, &e.WechselZielVMAFPerzentil)
	case "wechselMaxProzent":
		return kommazahl(wert, 100, 300, &e.WechselMaxProzent)
	case "preset":
		return ganzzahl(wert, 0, 13, &e.Preset)
	case "kerne":
		return ganzzahl(wert, 1, maxKerneHart, &e.Kerne)
	case "parallelDateien":
		return ganzzahl(wert, 1, maxParallelDateien, &e.ParallelDateien)
	case "bittiefe":
		return bittiefeLesen(e, wert)
	case "maxAufloesung":
		return maxAufloesungLesen(e, wert)
	case "varianceBoost":
		e.VarianceBoost = istJa(wert)
	case "varianceBoostStaerke":
		return varianceReglerLesen(wert, 4, &e.VarianceBoostStaerke)
	case "varianceOktil":
		return varianceReglerLesen(wert, 8, &e.VarianceOktil)
	case "tune0":
		e.Tune0 = istJa(wert)
	case "filmKorn":
		return ganzzahl(wert, 0, maxFilmKorn, &e.FilmKorn)
	case "vmafPerzentil":
		return ganzzahl(wert, 0, maxVMAFPerzentil, &e.VMAFPerzentil)
	case "zielVMAFPerzentil":
		return kommazahl(wert, 1, 100, &e.ZielVMAFPerzentil)
	case "zielVMAF":
		return kommazahl(wert, 1, 100, &e.ZielVMAF)
	case "ankerNiedrig":
		return ganzzahl(wert, 0, maxCRFHart, &e.AnkerNiedrig)
	case "ankerHoch":
		return ganzzahl(wert, 0, maxCRFHart, &e.AnkerHoch)
	case "crfMin":
		return ganzzahl(wert, 0, maxCRFHart, &e.CRFMin)
	case "crfMax":
		return ganzzahl(wert, 0, maxCRFHart, &e.CRFMax)
	case "messfensterAnzahl":
		return ganzzahl(wert, 1, 10, &e.MessfensterAnzahl)
	case "messfensterSek":
		return kommazahl(wert, minMessfensterSec, 60, &e.MessfensterSek)
	case "messfensterGezielt":
		e.MessfensterGezielt = istJa(wert)
	case "nachschaerfen":
		return kommazahl(wert, 0, 1, &e.Nachschaerfen)
	case "plateauToleranz":
		return kommazahl(wert, 0, 20, &e.PlateauToleranz)
	case "plateauMindestSparen":
		return kommazahl(wert, 0, 100, &e.PlateauMindestSpa)
	case "kostenDeckelProzent":
		return kommazahl(wert, 0, 100, &e.KostenDeckelProzent)
	case "mindestErsparnisProzent":
		return kommazahl(wert, 0, 99, &e.MindestErsparnisProzent)
	case "platzReserveGB":
		return ganzzahl(wert, 0, 10000, &e.PlatzReserveGB)
	case "reparieren":
		e.Reparieren = istJa(wert)
	case "raenderAbschneiden":
		e.RaenderAbschneiden = istJa(wert)
	case "festerCRF":
		return ganzzahl(wert, 0, 63, &e.FesterCRF)
	case "festerCQ":
		return ganzzahl(wert, 0, 51, &e.FesterCQ)
	case "vollpruefung":
		e.Vollpruefung = istJa(wert)
	case "maxStundenProDatei":
		return ganzzahl(wert, 1, 240, &e.MaxStundenProDatei)
	}
	// Unbekannte Schlüssel werden übergangen, alte INIs laden damit weiter
	// fehlerfrei. Beim Aufräumen verschwinden sie aus der Datei (siehe
	// ausgemusterteSchluessel).
	return nil
}

func behandlungLesen(e *kern.Einstellungen, wert string) error {
	switch strings.ToLower(wert) {
	case OriginalVerschieben, OriginalLoeschen, OriginalBehalten:
		e.OriginalBehandlung = strings.ToLower(wert)
		return nil
	}
	return fmt.Errorf("unbekannter Wert %q (erlaubt: %s, %s, %s)",
		wert, OriginalVerschieben, OriginalLoeschen, OriginalBehalten)
}

func containerLesen(e *kern.Einstellungen, wert string) error {
	switch strings.ToLower(wert) {
	case kern.ContainerMKV, kern.ContainerMP4:
		e.Container = strings.ToLower(wert)
		return nil
	}
	return fmt.Errorf("unbekannter Wert %q (erlaubt: %s oder %s)", wert, kern.ContainerMKV, kern.ContainerMP4)
}

// bittiefeLesen lässt nur 8 und 10 zu — alles andere kann SVT-AV1 hier nicht.
func bittiefeLesen(e *kern.Einstellungen, wert string) error {
	switch wert {
	case "8":
		e.Bittiefe = 8
	case "10":
		e.Bittiefe = 10
	default:
		return fmt.Errorf("unbekannter Wert %q (erlaubt: 8 oder 10)", wert)
	}
	return nil
}

// maxAufloesungLesen lässt nur die Stufen aus NVENCForge zu — ein Tippfehler
// wie 1800 soll auffallen, statt still eine krumme Grösse zu erzeugen.
func maxAufloesungLesen(e *kern.Einstellungen, wert string) error {
	zahl, err := strconv.Atoi(wert)
	if err != nil || !kern.ErlaubteMaxAufloesungen[zahl] {
		return fmt.Errorf("unbekannter Wert %q (erlaubt: 0 = aus, 720, 1080, 1440, 2160)", wert)
	}
	e.MaxAufloesung = zahl
	return nil
}

// varianceReglerLesen liest Stärke und Oktil des Variance Boost (ab 1 bis
// max, wie SVT-AV1 sie annimmt). Eine 0 oder ein leerer Wert soll auffallen,
// statt still „aus" zu bedeuten: ein- und ausgeschaltet wird nur mit
// varianceBoost — der Hinweis sagt das gleich dazu.
func varianceReglerLesen(wert string, max int, ziel *int) error {
	if err := ganzzahl(wert, 1, max, ziel); err != nil {
		return fmt.Errorf("%w - ein- und ausgeschaltet wird mit varianceBoost=ja/nein", err)
	}
	return nil
}

func ordnerlisteLesen(wert string) []string {
	var ordner []string
	for _, teil := range strings.Split(wert, "|") {
		if teil = strings.TrimSpace(teil); teil != "" {
			ordner = append(ordner, teil)
		}
	}
	return ordner
}

func ganzzahl(wert string, min, max int, ziel *int) error {
	n, err := strconv.Atoi(wert)
	if err != nil {
		return fmt.Errorf("%q ist keine ganze Zahl", wert)
	}
	if n < min || n > max {
		return fmt.Errorf("%d liegt ausserhalb von %d bis %d", n, min, max)
	}
	*ziel = n
	return nil
}

func kommazahl(wert string, min, max float64, ziel *float64) error {
	// Immer mit Punkt als Trennzeichen lesen, damit eine deutsche
	// Spracheinstellung nichts verfälscht.
	f, err := strconv.ParseFloat(strings.Replace(wert, ",", ".", 1), 64)
	if err != nil {
		return fmt.Errorf("%q ist keine Zahl", wert)
	}
	if f < min || f > max {
		return fmt.Errorf("%v liegt ausserhalb von %v bis %v", f, min, max)
	}
	*ziel = f
	return nil
}

func istJa(wert string) bool {
	switch strings.ToLower(strings.TrimSpace(wert)) {
	case "ja", "true", "1", "an", "yes":
		return true
	}
	return false
}

// pruefeGrenzen fängt Wertekombinationen ab, die einzeln gültig sind, aber
// zusammen keinen Sinn ergeben.
func pruefeGrenzen(e *kern.Einstellungen) {
	if e.AnkerNiedrig >= e.AnkerHoch {
		e.AnkerNiedrig, e.AnkerHoch = standardWerte().AnkerNiedrig, standardWerte().AnkerHoch
	}
	if e.CRFMin >= e.CRFMax {
		e.CRFMin, e.CRFMax = standardWerte().CRFMin, standardWerte().CRFMax
	}
	if e.Kerne > maxKerneHart {
		e.Kerne = maxKerneHart
	}
	if e.HEVCAnkerNiedrig >= e.HEVCAnkerHoch {
		e.HEVCAnkerNiedrig, e.HEVCAnkerHoch = standardWerte().HEVCAnkerNiedrig, standardWerte().HEVCAnkerHoch
	}
	if e.HEVCCRFMin >= e.HEVCCRFMax {
		e.HEVCCRFMin, e.HEVCCRFMax = standardWerte().HEVCCRFMin, standardWerte().HEVCCRFMax
	}
	kern.CodecWerteAnwenden(e)
}

// iniText ist die INI in Werksform mit den Werten aus e.
func iniText(e kern.Einstellungen) string {
	var inhalt strings.Builder
	inhalt.WriteString("# ShrinkForge — Einstellungen\n")
	inhalt.WriteString("# Zeilen mit # sind Kommentare. Beim Start bringt ShrinkForge diese Datei in\n")
	inhalt.WriteString("# Form: Reihenfolge und Erklaerungen wie ab Werk, deine Werte bleiben.\n")
	inhalt.WriteString("# Eigene Kommentare und unbekannte Zeilen stehen danach nur noch in der\n")
	inhalt.WriteString("# Sicherung daneben (gleicher Name mit " + iniSicherungEndung + ").\n")

	for _, z := range iniAufbau() {
		inhalt.WriteString("\n")
		if z.erklaerung != "" {
			inhalt.WriteString("# " + z.erklaerung + "\n")
		}
		inhalt.WriteString(z.schluessel + "=" + z.wert(e) + "\n")
	}
	return inhalt.String()
}

func iniAnlegen(pfad string, e kern.Einstellungen) error {
	if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
		return err
	}
	return dateiErsetzen(pfad, iniText(e))
}

// dateiErsetzen schreibt über eine Nebendatei und Umbenennen, damit ein
// Absturz mitten im Schreiben nie eine halbe Datei hinterlässt.
func dateiErsetzen(pfad, inhalt string) error {
	tarnPfad := pfad + ".neu"
	if err := os.WriteFile(tarnPfad, []byte(inhalt), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tarnPfad, pfad); err != nil {
		os.Remove(tarnPfad)
		return err
	}
	return nil
}

// IniWertSetzen ändert einen einzelnen Schlüssel in der INI und lässt alles
// andere — Kommentare, Reihenfolge, eigene Werte — unberührt. Fehlt der
// Schlüssel, wird er angehängt.
func IniWertSetzen(pfad, schluessel, wert string) error {
	inhalt, err := os.ReadFile(pfad)
	if err != nil {
		return fmt.Errorf("INI nicht lesbar: %w", err)
	}

	neueZeile := schluessel + "=" + wert
	zeilen := strings.Split(string(inhalt), "\n")
	gesetzt := false
	for i, zeile := range zeilen {
		sauber := strings.TrimSpace(zeile)
		if strings.HasPrefix(sauber, "#") {
			continue
		}
		links, _, ok := strings.Cut(sauber, "=")
		if ok && strings.TrimSpace(links) == schluessel {
			zeilen[i] = neueZeile
			gesetzt = true
			break
		}
	}

	if !gesetzt {
		// Vor der abschliessenden Leerzeile einfügen, damit die Datei sauber
		// mit einem Zeilenumbruch endet.
		if letzte := len(zeilen) - 1; letzte >= 0 && zeilen[letzte] == "" {
			zeilen = append(zeilen[:letzte], neueZeile, "")
		} else {
			zeilen = append(zeilen, neueZeile)
		}
	}

	if err := dateiErsetzen(pfad, strings.Join(zeilen, "\n")); err != nil {
		return fmt.Errorf("INI nicht schreibbar: %w", err)
	}
	return nil
}

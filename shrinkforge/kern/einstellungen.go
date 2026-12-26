// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Die Einstellungen des Kerns: alles, was Messen, Umwandeln und Prüfen
// brauchen (seit 0.28.0 ein eigener Baustein, damit CryptBridge-v2 genau
// dieselben Werte und Abläufe nutzt). Gelesen und geschrieben werden sie vom
// Programm (CloudForge: die INI in config.go).

import "github.com/burnersen/ShrinkForge/shrinkforge/namen"

// Einstellungen hält alle Werte, die das Programm zur Laufzeit braucht.
type Einstellungen struct {
	// Werkzeuge
	FFmpegPfad  string
	FFprobePfad string

	// Ordner
	QuellOrdner        []string // von der Automatik abgearbeitet
	ArbeitsOrdner      string   // lokale Zwischenablage auf dem VPS
	AusgabeOrdnerName  string   // Unterordner neben der Quelle
	OriginalOrdnerName string   // Unterordner neben der Quelle

	// Was mit dem Original geschieht
	OriginalBehandlung string

	// Behälter des Ergebnisses: ContainerMKV oder ContainerMP4 (seit 0.21.0,
	// container.go)
	Container string

	// TonSprache: aus der ersten Tonspur in dieser Sprache entstehen die
	// AAC-Spuren vorn (seit 0.27.0, ton.go); fehlt sie, aus der ersten Spur.
	TonSprache string

	// TonArt (seit 1.2.0, ton.go): TonBeides (ab Werk, leer gilt auch),
	// TonKopieren (jede Spur 1:1) oder TonAAC (alles AAC, spielt überall).
	TonArt string

	// VorschauBeimAbbruch (seit 1.2.0, wie NVENCForges .preview.mkv): wird
	// das Umwandeln abgebrochen, endet ffmpeg sanft ("q") und das bis dahin
	// Umgewandelte bleibt als abspielbare Datei im Arbeitsplatz liegen
	// (VorschauDatei). Ab Werk aus; ShrinkForge selbst schaltet es ein.
	VorschauBeimAbbruch bool

	// Bildformat des Ergebnisses: CodecHEVC oder CodecAV1 (seit 0.24.0,
	// codec.go). Die HEVC-Werte stehen getrennt in der INI; Auto-CQ rechnet
	// aber nur mit AnkerNiedrig bis CRFMax — CodecWerteAnwenden setzt dort
	// nach dem Laden die Werte des gewählten Codecs ein.
	Codec            string
	HEVCPreset       string // x265-Preset (ultrafast ... veryslow)
	HEVCEncoder      string // auto, x265 oder nvenc (INI); seit 0.29.0 für beide Bildformate
	NVENCPreset      string // Preset der Grafikkarte p1 ... p7 (seit 0.29.0, grafikkarte.go)
	HEVCAnkerNiedrig int
	HEVCAnkerHoch    int
	HEVCCRFMin       int
	HEVCCRFMax       int
	// KeyframeSek: höchstens so viele Sekunden zwischen zwei Schlüsselbildern
	// (seit 0.24.0), damit verlustfreies Schneiden genau wird.
	KeyframeSek int
	// Wechsel (seit 0.26.0): Ist die Quelle das andere moderne Format (AV1
	// bei codec=hevc, H.265 bei codec=av1), wird immer umgewandelt, mit
	// strengeren Zielen. Das Bild darf dafür höchstens WechselMaxProzent der
	// Quelle kosten (Kosten-Deckel; bis 0.25.0 av1nachhevcMaxProzent).
	WechselZielVMAF          float64
	WechselZielVMAFPerzentil float64
	WechselMaxProzent        float64

	// Nur zur Laufzeit, nie aus der INI:
	// HEVCEncoderAktiv ist der Encoder, den GrafikkarteWaehlen ermittelt hat
	// (libx265 oder hevc_nvenc); leer = libx265. AV1EncoderAktiv ebenso für
	// AV1 (libsvtav1 oder av1_nvenc, seit 0.29.0); leer = libsvtav1. Karte
	// sagt, was die Grafikkarte kann (grafikkarte.go).
	HEVCEncoderAktiv string
	AV1EncoderAktiv  string
	Karte            Karte
	// AV1NachHEVC: Befehl av1nachhevc (seit 0.24.0). AV1-Dateien werden auch
	// dann nach HEVC gebracht, wenn das Ergebnis grösser wird.
	AV1NachHEVC bool
	// NamensFilter: Wörter, die aus den Namen fallen (seit 0.28.0, INI
	// namensfilter; ab Werk namen.StandardFilter).
	NamensFilter []string
	// PruefzeichenUebergehen: das Prüfzeichen im Namen zählt nicht, es wird
	// trotzdem gemessen (seit 0.28.0; CryptBridge-v2: "trotzdem anhaken").
	PruefzeichenUebergehen bool
	// ImmerUmwandeln: diese Datei wird umgewandelt, auch wenn sie dabei kaum
	// kleiner oder sogar grösser wird (seit 0.25.0): ihr Bild ist weder im
	// Zielformat noch H.264, etwa AV1, MPEG-2 oder VC-1 (entscheidung.go).
	ImmerUmwandeln bool
	// av1Werte hält AnkerNiedrig, AnkerHoch, CRFMin und CRFMax von AV1 fest,
	// solange dort die HEVC-Werte stehen (CodecWerteAnwenden) — damit die INI
	// immer die richtigen AV1-Werte schreibt (AV1Anker).
	av1Werte *[4]int
	// bildRate und hdr gelten je Datei (einstellungenFuerDatei, codec.go).
	bildRate float64
	hdr      hdrAngaben

	// Encoder
	Preset          int
	Kerne           int
	ParallelDateien int  // so viele Dateien gleichzeitig (seit 0.19.0), 1 = nacheinander
	Bittiefe        int  // 8 oder 10
	MaxAufloesung   int  // kurze Kante des Ergebnisses höchstens (bildformat.go), 0 = wie die Quelle
	VarianceBoost   bool // SVT-AV1: ruhigen, dunklen Flächen mehr Bits geben
	// Feinregler des Variance Boost (seit 0.18.0), wirken nur mit VarianceBoost
	VarianceBoostStaerke int  // SVT variance-boost-strength, 1 bis 4
	VarianceOktil        int  // SVT variance-octile, 1 bis 8
	Tune0                bool // SVT-AV1 tune 0 (Seheindruck) statt tune 1 (PSNR)
	FilmKorn             int  // SVT film-grain 1 bis 50 nur im finalen Encode, 0 = aus (seit 0.19.0)
	ZielVMAF             float64
	// Seit 0.19.0: 0 = Auto-CQ misst am Mittelwert (ZielVMAF), sonst am
	// unteren Perzentil der Bildwerte (ZielVMAFPerzentil), siehe vmafZiel.
	VMAFPerzentil     int
	ZielVMAFPerzentil float64
	AnkerNiedrig      int // CRF des besseren Ankers
	AnkerHoch         int // CRF des sparsameren Ankers
	CRFMin            int
	CRFMax            int

	// Auto-CQ-Verhalten
	MessfensterAnzahl int
	MessfensterSek    float64
	// Nachschaerfen (seit 0.30.0, bildformat.go): Stärke von cas nach dem
	// Verkleinern, 0 = aus (Standard), NVENCForge nimmt 0,4.
	Nachschaerfen float64

	// RaenderAbschneiden (seit 1.4.0, raender.go, NVENCForges autoCrop):
	// schwarze Ränder vor dem Messen und Umwandeln abschneiden. Standard aus.
	RaenderAbschneiden bool

	// Reparieren (seit 1.6.0, reparatur.go im Programm): die geholte Datei vor
	// dem Umwandeln auf Fehler ansehen und verlustfrei reparieren, doppelte
	// Bilder weglassen. Der Kern selbst tut hier nichts. Standard an. Nicht im
	// JSON: Die gemerkten Messwerte (gemessen.go) sollen weiter gelten.
	Reparieren bool `json:"-"`

	// FesterCRF und FesterCQ (seit 1.4.0, NVENCForges "Fixed CQ"): ein fester
	// Wert statt Auto-CQ, FesterCRF für den Prozessor (x265, SVT-AV1),
	// FesterCQ für die Grafikkarte (NVENC). 0 = Auto-CQ misst (Standard).
	FesterCRF int
	FesterCQ  int
	// MessfensterGezielt (seit 0.30.0, fenster.go): die Fenster liegen auf
	// den schwersten Stellen der Quelle, wie in NVENCForge.
	MessfensterGezielt bool
	PlateauToleranz    float64 // wie viel VMAF eine Sprosse kosten darf
	PlateauMindestSpa  float64 // wie viel Prozent sie mindestens sparen muss

	// Kosten-Deckel (deckel.go): höchstens so viel Prozent der Quelle, 0 = aus
	KostenDeckelProzent float64

	// Was übersprungen wird
	MindestErsparnisProzent float64

	// Betrieb
	PlatzReserveGB     int
	Vollpruefung       bool // Ergebnis vor dem Ablegen komplett dekodieren
	MaxStundenProDatei int
}

// Standard liefert die Voreinstellung — seit 0.7.1 genau die Werte, die
// der Nutzer auf dem netcup-Server gewählt hat, damit eine Neuinstallation
// gleich so arbeitet wie sein eingerichteter Server:
//   - Ziel 95 als Untergrenze (seit 0.15.0, Nutzerwahl 28.09.2026 nach einem
//     Dauerlauf mit 95, der ihn überzeugt hat). Der Weg dahin: 98 am 25.09. an
//     Vergleichsclips gewählt, 97 ab 0.10.0 als Mittelweg, 96 ab 0.11.3;
//     gedeckelte Clips mit 93 waren ihm zu schlecht.
//   - Anker 22/32 (seit 0.15.0, vorher 16/26 für Ziel 96 bis 98): Einer soll
//     über, einer unter dem Ziel landen. Mit 16/26 lagen bei Ziel 95 meist
//     beide darüber — der hohe lag bei vielen Filmen um 96. Bis 0.29.0
//     war der niedrige zugleich die beste Qualität, die Auto-CQ je anbot;
//     seit 0.30.0 geht es darunter, solange es sich lohnt (bremse.go).
//   - 4 Messfenster zu je 9 s (seit 0.20.0, Nutzerwahl 03.10.2026 nach
//     seinen Läufen mit 0.19.x; 0.11.3 bis 0.19.1: 5 x 8 s). Weniger als 4
//     sollen es nicht werden: Mit 3 lag der hochgerechnete Anteil am
//     27.09.2026 bis 10 Prozentpunkte neben dem ganzen Film (bei einem: 42
//     statt 31 %), obwohl die Proben an den Messstellen genau stimmten — die
//     drei Stellen trafen den Schnitt des Films nicht. 4 x 9 s gegen 5 x 8 s
//     ist nicht eigens gemessen (36 statt 40 s Material); Grenzfälle an der
//     Mindestersparnis prüft ohnehin die Grössenprobe an 20 Stellen.
//   - 10 Bit gegen Streifen in Farbverläufen, kostet dort nur ~20 % Tempo.
//   - preset 9: 1080p50 mit 1,27x Echtzeit, preset 8 wäre knapp darunter.
//   - Variance Boost an (seit 0.19.0, vorher aus): Er gibt kontrastarmen,
//     glatten Flächen mehr Bits — genau dort blockt AV1 zuerst, und das Ziel
//     des Nutzers ist ein Bild ohne Klötzchen in ruhigen Flächen und Schatten.
//     Beim Qualitätsziel wurde die Datei damit kaum grösser (gemessen
//     26.09.2026), der Nutzer fährt ihn seit 26.09. selbst.
//   - tune 0 an (seit 0.20.0, vorher aus): Es kostet beim selben Ziel etwa
//     3 % Grösse (gemessen 26.09.2026). VMAF sieht den Nutzen nicht; der
//     Nutzer fährt es seit 26.09. und hat am 03.10.2026 nach seinen Läufen
//     entschieden, dass ihm das Bild so gefällt.
//   - Variance Boost Stärke 2, Oktil 5 (seit 0.18.0): die Empfehlung der
//     SVT-AV1-Doku für echte Filme und zugleich die Werkswerte von SVT-AV1 —
//     wer nur varianceBoost=ja setzt, bekommt dasselbe wie bis 0.17.0.
//   - Auto-CQ misst seit 0.19.0 am 5-%-Perzentil der Bildwerte statt am
//     Mittelwert (Nutzerwunsch 01.10.2026): Der Mittelwert kann gut aussehen,
//     während einzelne Szenen deutlich schlechter sind. Ziel 92, gemessen
//     01.10.2026 an je 5 x 8 s aus 6 Filmen (preset 9, 10 Bit, seine
//     Schalter): Mit 92 werden die Dateien im Schnitt so gross wie mit
//     Mittelwert 96 (seiner INI), -0,6 % — gleichmässige Filme bis 19 %
//     kleiner, Filme mit einzelnen schwachen Szenen bis 33 % grösser. Die
//     erste Schätzung 93 hätte im Schnitt 18 % mehr gekostet.
//   - Filmkorn aus: Es kostet bei preset 9 an einem echten 1080p50-Film das
//     8,5-fache an Zeit (gemessen 01.10.2026).
//   - Eine Datei nach der anderen: Mehrere gleichzeitig muss der Nutzer
//     bewusst einschalten.
//
// Die frühere Aussage "VMAF 96 ist nicht erreichbar" (21.09., Contabo) war
// vermutlich ein Messfehler (Bildpaarung nach Zeit, siehe VMAFMessen).
//
// Pfade, Ordner und der Umgang mit dem Original gehören dem Programm, das den
// Kern nutzt (CloudForge: standardWerte in config.go); sie bleiben hier leer.
func Standard() Einstellungen {
	return Einstellungen{
		// MKV wie bis 0.20.0: Wer aktualisiert, bekommt nicht ungefragt
		// andere Dateien. MP4 schaltet der Nutzer selbst ein.
		Container: ContainerMP4, // seit 0.23.1 (Nutzerwunsch 04.12.2026), vorher mkv

		TonSprache: "ger",     // seit 0.27.0 (Nutzerwunsch 11.12.2026)
		TonArt:     TonBeides, // seit 1.2.0 (Nutzerwunsch 18.12.2026), wie bisher

		NamensFilter: append([]string{}, namen.StandardFilter...), // seit 0.28.0 (Nutzerwunsch 18.12.2026)

		// HEVC ab Werk (seit 0.24.0, Nutzerwunsch 04.12.2026): Das Apple TV 4K
		// spielt kein AV1, per AirPlay kam nur Ton. Preset und Anker gemessen
		// 04.12.2026 auf 4 Kernen (codec.go, HEVCPresetText).
		Codec:            CodecHEVC,
		HEVCPreset:       "superfast",
		HEVCEncoder:      HEVCEncoderAuto,
		NVENCPreset:      NVENCPresetStd,
		HEVCAnkerNiedrig: 18,
		HEVCAnkerHoch:    26,
		HEVCCRFMin:       12,
		HEVCCRFMax:       34,
		KeyframeSek:      2,
		// Nutzerwunsch 05.12.2026: lieber etwas grösser, dafür sicher gut.
		// Gemessen 05.12.2026 an einem schlanken AV1 (1080p30, superfast).
		WechselZielVMAF:          96,
		WechselZielVMAFPerzentil: 93,
		WechselMaxProzent:        140,

		Preset:               9,
		Kerne:                6,
		ParallelDateien:      1,
		Bittiefe:             10,
		MaxAufloesung:        0, // aus: niemandem ungefragt die Auflösung nehmen, mit "loeschen" wäre sie weg
		VarianceBoost:        true,
		VarianceBoostStaerke: 2,
		VarianceOktil:        5,
		Tune0:                true,
		FilmKorn:             0,
		ZielVMAF:             95,
		VMAFPerzentil:        5,
		ZielVMAFPerzentil:    92,
		AnkerNiedrig:         22,
		AnkerHoch:            32,
		CRFMin:               14,
		CRFMax:               44,

		MessfensterAnzahl: 4,
		MessfensterSek:    9,
		// Gezielte Fenster (seit 0.30.0, Nutzerwunsch 18.12.2026: NVENCForges
		// bewährtes System mit den schwersten Stellen).
		MessfensterGezielt: true,
		PlateauToleranz:    0.5, // wie in NVENCForge: Bild vor den letzten Prozent Platz
		PlateauMindestSpa:  5,

		// Den Deckel (bis 0.11.1: 50) hat der Nutzer am 27.09.2026
		// abgeschaltet: gedeckelte Clips mit VMAF 93 sahen für ihn deutlich
		// schlechter aus als das Original — die Qualität geht vor. Begrenzt
		// wird nur noch über die Mindestersparnis: seit 0.20.0 7 % (die Wahl
		// des Nutzers in seiner INI; 0.19.x 10 %, 0.11.3 bis 0.18.0 15 %,
		// davor 30). Die Qualität sichert das VMAF-Ziel; darunter lohnt die
		// Rechenzeit kaum, und das Original bleibt verlustfrei erhalten.
		KostenDeckelProzent:     0,
		MindestErsparnisProzent: 7,

		PlatzReserveGB:     20,
		Vollpruefung:       false,
		MaxStundenProDatei: 8,
	}
}

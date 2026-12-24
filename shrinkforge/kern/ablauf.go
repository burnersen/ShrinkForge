// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Der Ablauf für eine Datei, die schon auf der Platte liegt: Qualität
// messen, umwandeln oder umpacken, prüfen (seit 0.28.0 im Kern, vorher in
// verarbeiten.go). Holen und Ablegen gehören dem Programm: CloudForge holt
// aus der pCloud und legt in den output-Ordner, CryptBridge-v2 holt aus
// einem Tresor und legt neben das Original.
//
// Die Reihenfolge ist bewusst so gewählt, dass das Original erst ganz zum
// Schluss angefasst wird — nach der vollständigen Prüfung und nachdem das
// Ergebnis nachweislich am Ziel angekommen ist. Das Anfassen bleibt deshalb
// beim Programm.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Die fünf Schritte, die in der Anzeige erscheinen. Holen und Ablegen zeigt
// das Programm selbst an.
const (
	SchritteGesamt = 5
	SchrittHolen   = 1
	SchrittMessen  = 2
	SchrittWandeln = 3
	SchrittPruefen = 4
	SchrittAblegen = 5
)

// Die Namen der Schritte, wie der Melder sie bekommt. Ein Programm mit
// eigenen Worten erkennt die Schritte daran (Schritt 2 kann auch die
// Grössenprobe sein).
const (
	NameMessen   = "Qualitaet messen"
	NameGroesse  = "Groesse pruefen"
	NameWandeln  = "Umwandeln"
	NameUmpacken = "Umpacken"
	NamePruefen  = "Pruefen"
)

// Fehlschlag sagt, in welchem Teil eine Datei gescheitert ist ("Umwandeln
// fehlgeschlagen") und woran. Err darf fehlen, dann sagt Teil alles.
type Fehlschlag struct {
	Teil string
	Err  error
}

func (f *Fehlschlag) Error() string {
	switch {
	case f.Err == nil:
		return f.Teil
	case f.Teil == "":
		return f.Err.Error()
	}
	return f.Teil + ": " + f.Err.Error()
}

func (f *Fehlschlag) Unwrap() error { return f.Err }

func fehlschlag(teil string, err error) error { return &Fehlschlag{Teil: teil, Err: err} }

// Vorbereiten stellt die Einstellungen auf eine Datei ein, bevor sie geholt
// wird: Umwandeln ohne Mindestersparnis (mit den strengeren Zielen beim
// Wechsel AV1 <-> H.265), Bildrate, 10 Bit für HDR und die HDR10-Angaben.
// pfad ist die Datei, wo sie gerade liegt; gelesen werden nur Kopfdaten.
func Vorbereiten(k Kandidat, e Einstellungen, pfad string, m Melder) Einstellungen {
	info := k.Info
	if k.ImmerUmwandeln {
		// Weder Zielformat noch H.264: umwandeln, auch wenn es kaum kleiner
		// wird. Beim Wechsel AV1 <-> H.265 mit strengeren Zielen und dem
		// Deckel wechselMaxProzent (seit 0.26.0).
		e.ImmerUmwandeln = true
		if IstWechsel(info, e) {
			e = WechselWerte(e)
		}
		if !e.AV1NachHEVC && !info.Dopplung.Gesetzt() { // die nennt Verarbeiten
			m.Zeile("  %s.", ImmerUmwandelnText(info, e))
		}
	}
	if !k.NurUmpacken() {
		// Bildrate, 10 Bit für HDR, HDR10-Angaben: gilt für Messproben und
		// den finalen Encode gleichermassen (seit 0.24.0, codec.go).
		e = einstellungenFuerDatei(e, info, hdrAngabenLesen(e.FFprobePfad, pfad, info))
		if info.DolbyVision {
			m.Zeile("  Dolby Vision Profil %d: wird als %s umgewandelt, die Dolby-Vision-Zusatzdaten entfallen.",
				info.DolbyVisionProfil, hdrName(info))
		}
	}
	return e
}

// Auftrag ist eine geholte Datei für Verarbeiten.
type Auftrag struct {
	Quelle        string        // die geholte Kopie
	Arbeitsplatz  string        // eigener Ordner für Proben und Ergebnis, räumt das Programm weg
	Kandidat      Kandidat      // aus InhaltPruefen
	Einstellungen Einstellungen // aus Vorbereiten
	Melder        Melder

	// VorDemWandeln wird gerufen, kurz bevor die ganze Datei umgewandelt
	// oder umgepackt wird (CloudForge holt dann schon die nächste Datei).
	// nil ist erlaubt.
	VorDemWandeln func()

	// QuelleRepariert (seit 1.6.0): Die geholte Kopie ist repariert, das
	// Original nicht. Bleibt das Bild, liegt also nichts "schon richtig": die
	// Kopie wird umgepackt und abgelegt, damit die Reparatur ankommt.
	QuelleRepariert bool

	// OhneUmpacken: wo CloudForge umpacken würde, weil sich das Umwandeln
	// nicht lohnt, bleibt das Original, und es entsteht nichts Neues
	// (Ausgang NichtAngefasst). Für ein Programm, bei dem Umpacken ein
	// Auftrag für sich ist (CryptBridge-v2: "MP4 mit einem Klick").
	OhneUmpacken bool
}

// Ausgang sagt, was aus einer Datei geworden ist.
type Ausgang int

const (
	// Umgewandelt: Ergebnis.Datei ist umgewandelt und geprüft.
	Umgewandelt Ausgang = iota + 1
	// Umgepackt: das Bild blieb, Ergebnis.Datei ist verlustfrei umgepackt
	// und geprüft; Ergebnis.Grund sagt, warum nicht umgewandelt wurde.
	Umgepackt
	// LiegtRichtig: das Bild bleibt, und Behälter, Kennung und Ton passen
	// schon. Es gibt nichts abzulegen; Ergebnis.Grund sagt, warum.
	LiegtRichtig
	// NichtAngefasst: umwandeln lohnt nicht, und nur umpacken hilft auch
	// nicht (Dolby Vision, av1nachhevc, versteckter Vorlauf). Das Original
	// bleibt; Ergebnis.Grund sagt alles.
	NichtAngefasst
)

// Ergebnis ist, was Verarbeiten hinterlässt.
type Ergebnis struct {
	Ausgang Ausgang
	Datei   string // das lokale Ergebnis im Arbeitsplatz (Umgewandelt, Umgepackt)
	Endung  string // ".mkv" oder ".mp4"
	Bytes   int64
	AutoCQ  AutoCQErgebnis // nur bei Umgewandelt
	Grund   string         // warum das Bild blieb, als Text

	// Bleibt sagt dasselbe wie Grund für ein Programm, das eigene Texte
	// zeigt (CryptBridge-v2, deutsch und englisch). Ersparnis ist bei
	// BleibtLohntNicht die vorhergesagte oder gemessene Ersparnis in
	// Prozent, negativ, wenn die Datei grösser würde.
	Bleibt    Bleibt
	Ersparnis float64
}

// Bleibt sagt, warum das Bild blieb, wie es ist.
type Bleibt string

const (
	// BleibtSchon: schon vor dem Messen klar (Kandidat.NurUmpacken), der
	// Grund steht in Kandidat.Grund.
	BleibtSchon Bleibt = "schon"
	// BleibtLohntNicht: zu wenig Ersparnis, siehe Ergebnis.Ersparnis.
	BleibtLohntNicht Bleibt = "lohnt-nicht"
	// BleibtBilderFehlen: im Umgewandelten fehlten Bilder.
	BleibtBilderFehlen Bleibt = "bilder-fehlen"
)

// Verarbeiten misst, wandelt um oder packt um und prüft eine geholte Datei.
// Ein Fehler ist ein *Fehlschlag oder ErrAbgebrochen.
func Verarbeiten(ctx context.Context, a Auftrag) (Ergebnis, error) {
	if !a.Kandidat.NurUmpacken() {
		// Eine Reparatur und doppelte Bilder ändern die Bildrate nach dem
		// Vorbereiten (seit 1.6.0).
		a.Einstellungen.bildRate = a.Kandidat.Info.ErgebnisFPS()
	}
	e, anz, info := a.Einstellungen, a.Melder, a.Kandidat.Info
	vorDemWandeln := func() {
		if a.VorDemWandeln != nil {
			a.VorDemWandeln()
		}
	}

	// 2. Auto-CQ: den passenden CRF für genau diese Datei suchen — entfällt,
	//    wenn schon vorher feststeht, dass nur umgepackt wird.
	anz.Schritt(SchrittMessen, SchritteGesamt, NameMessen)
	if a.Kandidat.NurUmpacken() {
		anz.SchrittFertig("entfaellt")
		return umpacken(ctx, a, warumBleibt{UmpackGrund(a.Kandidat, e), BleibtSchon, 0}, vorDemWandeln)
	}
	// Schwarze Ränder (seit 1.4.0, raender.go) vor dem Messen: VMAF soll nur
	// das echte Bild sehen.
	if e.RaenderAbschneiden {
		info = raenderAnwenden(ctx, anz, a.Quelle, info, e)
		if ctx.Err() != nil {
			return Ergebnis{}, fehlschlag("", ErrAbgebrochen)
		}
	}
	var autoCQ AutoCQErgebnis
	var err error
	fest, istFest := FesterWert(e)
	switch {
	case istFest:
		autoCQ = fest
	case a.Kandidat.OhneMessung:
		autoCQ = FesterCRF(e)
	default:
		if autoCQ, err = CRFFinden(ctx, a.Quelle, info, a.Arbeitsplatz, e, anz.Messung); err != nil {
			return Ergebnis{}, fehlschlag("Qualitaetsmessung fehlgeschlagen", err)
		}
	}
	anz.SchrittFertig(AutoCQText(autoCQ))
	if autoCQ.Gezielt {
		anz.Zeile("  Gemessen an den schwersten Stellen der Quelle (Bitraten-Profil).")
	}
	werte, mitWerten := anz.(Wertemelder)
	if mitWerten {
		werte.Gewaehlt(autoCQ)
	}
	if autoCQ.Gedeckelt || !autoCQ.ZielErreichbar || autoCQ.DeckelNichtEinhaltbar {
		anz.Zeile("  Hinweis: %s", autoCQ.Hinweis)
	}
	if anschlag := CRFAnschlagText(autoCQ, e); anschlag != "" {
		anz.Zeile("  %s", anschlag)
	}

	// Lohnt es sich? Aus den Messproben hochgerechnet — BEVOR eine halbe
	// Stunde gerechnet wird. Am 25.09.2026 lief eine dünne Quelle 20 Minuten,
	// bis die Anzeige zeigte, dass sie grösser wird. Dann nur umpacken. Knapp
	// an der Schwelle entscheidet seit 0.13.0 die genauere Grössenprobe.
	// Wird immer umgewandelt (AV1, MPEG-2 …), gilt keine Mindestersparnis;
	// die Grössenprobe spart dort nur Zeit ein (gemessen: 1 Minute je Datei).
	if !e.ImmerUmwandeln {
		erwartet, ok, err := ErsparnisVorhersagen(ctx, anz, SchrittMessen, SchritteGesamt,
			a.Quelle, info, autoCQ, a.Arbeitsplatz, e)
		if err != nil {
			return Ergebnis{}, fehlschlag("Groessenprobe", err)
		}
		if ok && mitWerten {
			werte.Vorhergesagt(erwartet)
		}
		if ok && erwartet < e.MindestErsparnisProzent {
			return bildBehalten(ctx, a, warumBleibt{"lohnt nicht umzuwandeln: " + LohntNichtText(erwartet, e.MindestErsparnisProzent),
				BleibtLohntNicht, erwartet}, vorDemWandeln)
		}
	}

	// 3. Die ganze Datei umwandeln. Die Notbremse verhindert, dass ein
	//    einzelnes Schwergewicht die Warteschlange tagelang blockiert. Laufen
	//    mehrere Dateien gleichzeitig, braucht jede entsprechend länger —
	//    die Notbremse wächst deshalb mit (seit 0.19.0).
	notbremse := time.Duration(e.MaxStundenProDatei*max(1, e.ParallelDateien)) * time.Hour
	encodeCtx, aufgeben := context.WithTimeout(ctx, notbremse)
	defer aufgeben()

	// Während umgewandelt wird, darf das Programm schon die nächste Datei
	// holen — mit seinem eigenen ctx: die Notbremse gilt nur dieser Datei.
	vorDemWandeln()

	endung := endungWaehlen(anz, info, e, false)
	if !IstMP4(endung) && e.Codec == CodecHEVC {
		anz.Zeile("  Hinweis: H.265 in MKV spielt das Apple TV nur mit Infuse, nicht per AirPlay oder im Browser.")
	}

	anz.Schritt(SchrittWandeln, SchritteGesamt, NameWandeln)
	lokalesErgebnis := filepath.Join(a.Arbeitsplatz, "ergebnis"+endung)
	auftrag := EncodeAuftrag{
		Quelle:              a.Quelle,
		Ziel:                lokalesErgebnis,
		CRF:                 autoCQ.CRF,
		UntertitelCodecs:    info.UntertitelCodecs,
		UntertitelSprachen:  info.UntertitelSprachen,
		UntertitelErzwungen: info.UntertitelErzwungen,
		Tonspuren:           info.Tonspuren,
		QuellBildCodec:      info.VideoCodec,
		Verkleinern:         verkleinernFilter(info, e),
		Farbangaben:         farbArgumente(info),
		MitFilmKorn:         true, // nur hier, nie in den Proben (filmKorn=0 = aus)
		KarteEntpacken:      KarteEntpacken(e, info),
		Hinweis:             zeilenHinweis(anz),
		Sanft:               e.VorschauBeimAbbruch,
		FesteBildrate:       info.Dopplung.Gesetzt(),
	}
	if info.Halbbilder {
		anz.Zeile("  Halbbilder (interlaced): werden mit bwdif zu Vollbildern, wie in NVENCForge.")
	}
	if info.Dopplung.Gesetzt() {
		anz.Zeile("  Doppelte Bilder: jedes %d. fällt weg, aus %s werden %s Bilder/s.",
			info.Dopplung.Takt, Komma(info.Dopplung.FPS, 2), Komma(info.Dopplung.Nachher(), 2))
	}
	if auftrag.KarteEntpacken {
		auftrag.KarteVerkleinern, auftrag.BildAufKarte = karteVerkleinernFilter(info, e)
	}
	switch {
	case auftrag.KarteVerkleinern != "":
		anz.Zeile("  Die Grafikkarte entpackt und verkleinert die Quelle (klappt das nicht, der Prozessor).")
	case auftrag.KarteEntpacken:
		anz.Zeile("  Die Grafikkarte entpackt die Quelle (klappt das nicht, der Prozessor).")
	}
	if err := Kodieren(encodeCtx, auftrag, e, info.DauerSek, anz.Stand); err != nil {
		if auftrag.Sanft && (errors.Is(err, ErrAbgebrochen) || ctx.Err() != nil) {
			vorschauBehalten(a.Arbeitsplatz, lokalesErgebnis)
		}
		return Ergebnis{}, fehlschlag("Umwandeln fehlgeschlagen", err)
	}
	ergebnisBytes := DateiGroesse(lokalesErgebnis)
	anz.SchrittFertig(fmt.Sprintf("%s statt %s", GroesseText(ergebnisBytes), GroesseText(info.GroesseBytes)))

	// Hat sich die Mühe gelohnt? Bei zu wenig Ersparnis wird das Umgewandelte
	// verworfen und stattdessen umgepackt — wie NVENCForge, wenn sein Ergebnis
	// nicht kleiner wurde. Die Quelle liegt ja noch hier, das geht schnell.
	// Das steht VOR der Prüfkette: die würde ein grösseres Ergebnis sonst als
	// Fehler werten, statt es durch das Umpacken zu ersetzen.
	gespartProzent := ProzentKleiner(info.GroesseBytes, ergebnisBytes)
	if gespartProzent < e.MindestErsparnisProzent && !e.ImmerUmwandeln {
		os.Remove(lokalesErgebnis)
		return bildBehalten(ctx, a, warumBleibt{fmt.Sprintf("lohnt nicht umzuwandeln: umgewandelt nur %.1f%% kleiner, verlangt sind %.0f%%",
			gespartProzent, e.MindestErsparnisProzent), BleibtLohntNicht, gespartProzent}, vorDemWandeln)
	}

	// 4. Prüfkette. Erst wenn sie vollständig besteht, geht es weiter.
	anz.Schritt(SchrittPruefen, SchritteGesamt, NamePruefen)
	pruefung := ErgebnisPruefen(ctx, info, a.Quelle, lokalesErgebnis, e, anz.Stand)
	if ctx.Err() != nil {
		return Ergebnis{}, fehlschlag("", ErrAbgebrochen)
	}
	// Fehlen im Umgewandelten Bilder, wird es verworfen und die Datei nur
	// verlustfrei umgepackt (seit 0.23.1, Nutzerwunsch 04.12.2026: lieber nicht
	// umwandeln als kaputt). So gilt sie danach als erledigt und wird nicht
	// bei jedem Lauf erneut stundenlang umgewandelt.
	// Beim Wechsel (AV1 <-> H.265) hilft das nicht: das Bild bliebe im
	// Format, das nicht gewollt ist. Dann ist es ein Fehler, und das Original
	// bleibt für den nächsten Lauf (seit 0.26.0).
	if !pruefung.Bestanden && pruefung.BilderFehlen && IstWechsel(info, e) {
		return Ergebnis{}, fehlschlag("beim Umwandeln fehlten Bilder ("+pruefung.ErsterFehler()+
			") - das Original bleibt und wird beim naechsten Lauf erneut versucht", nil)
	}
	if !pruefung.Bestanden && pruefung.BilderFehlen {
		os.Remove(lokalesErgebnis)
		return bildBehalten(ctx, a, warumBleibt{"beim Umwandeln wuerden Bilder fehlen (" + pruefung.ErsterFehler() + "), das Bild bleibt deshalb wie im Original",
			BleibtBilderFehlen, 0}, vorDemWandeln)
	}
	if !pruefung.Bestanden {
		return Ergebnis{}, fehlschlag("Pruefung nicht bestanden - "+pruefung.ErsterFehler(), nil)
	}
	anz.SchrittFertig("alles in Ordnung")
	return Ergebnis{Ausgang: Umgewandelt, Datei: lokalesErgebnis, Endung: endung, Bytes: ergebnisBytes, AutoCQ: autoCQ}, nil
}

// raenderAnwenden sucht die Ränder und trägt den Schnitt in info ein; was
// gefunden wurde oder warum nicht, steht im Protokoll.
func raenderAnwenden(ctx context.Context, anz Melder, quelle string, info VideoInfo, e Einstellungen) VideoInfo {
	pruefling := info
	pruefling.Pfad = quelle
	z, warum := RaenderFinden(ctx, e.FFmpegPfad, pruefling)
	if !z.Gesetzt() {
		anz.Zeile("  Ränder: das ganze Bild bleibt (%s).", warum)
		return info
	}
	info.Zuschnitt = z
	anz.Zeile("  Ränder: schwarze Balken gefunden, abgeschnitten %s -> %dx%d (%.0f %% weniger Bildpunkte).",
		z.Beschreibung(info.Breite, info.Hoehe), z.Breite, z.Hoehe, z.WegProzent(info.Breite, info.Hoehe))
	return info
}

// endungWaehlen entscheidet, ob das Ergebnis MKV oder MP4 wird
// (ergebnisEndung). Wird es trotz container=mp4 MKV, steht der Grund in der
// Anzeige — sonst wundert sich der Nutzer über die MKV.
func endungWaehlen(anz Melder, info VideoInfo, e Einstellungen, umpacken bool) string {
	endung, mkvGrund := ergebnisEndung(info, e, umpacken)
	if mkvGrund != "" {
		anz.Zeile("  Wird MKV statt MP4 - Grund: %s.", mkvGrund)
	}
	// Was mit Ton und Untertiteln geschieht, wo es vom Kopieren abweicht
	// (seit 0.24.0, ton.go).
	for _, hinweis := range spurenHinweise(info, endung == EndungMP4, e) {
		anz.Zeile("  %s.", hinweis)
	}
	return endung
}

// warumBleibt ist der Grund, warum das Bild bleibt, als Text und für ein
// Programm (Ergebnis.Bleibt, Ergebnis.Ersparnis).
type warumBleibt struct {
	text      string
	bleibt    Bleibt
	ersparnis float64
}

// ergebnis ist ein Ergebnis mit diesem Grund.
func (w warumBleibt) ergebnis(ausgang Ausgang, text string) Ergebnis {
	return Ergebnis{Ausgang: ausgang, Grund: text, Bleibt: w.bleibt, Ersparnis: w.ersparnis}
}

// bildBehalten: Umwandeln lohnt nicht, das Bild bleibt. Liegt die Datei
// schon im richtigen Behälter, bleibt sie, wo sie ist (seit 0.25.0) — sonst
// wird umgepackt. Bei Dolby Vision und av1nachhevc lehnt umpacken ab und
// nennt den Grund.
func bildBehalten(ctx context.Context, a Auftrag, warum warumBleibt, vorDemWandeln func()) (Ergebnis, error) {
	info := a.Kandidat.Info
	if !a.QuelleRepariert && !info.DolbyVision && !a.Einstellungen.AV1NachHEVC && behaelterPasst(info, a.Einstellungen) {
		return warum.ergebnis(LiegtRichtig, warum.text), nil
	}
	return umpacken(ctx, a, warum, vorDemWandeln)
}

// umpacken packt die geholte Datei verlustfrei um (MKV oder MP4) und prüft
// das Ergebnis — wie NVENCForge, wenn sich das Umwandeln nicht lohnt
// (Nutzerwunsch 26.09.2026). Das Bild bleibt Bit für Bit gleich, nur der
// Behälter wechselt.
func umpacken(ctx context.Context, a Auftrag, warum warumBleibt, vorDemWandeln func()) (Ergebnis, error) {
	e, anz, info, grund := a.Einstellungen, a.Melder, a.Kandidat.Info, warum.text
	if a.OhneUmpacken {
		return warum.ergebnis(NichtAngefasst, grund+" - Original bleibt"), nil
	}

	// Nur umpacken behielte das Bild, wie es ist. Bei Dolby Vision und bei
	// av1nachhevc ist genau das nicht gewollt: dann bleibt das Original.
	if info.DolbyVision || e.AV1NachHEVC {
		hindernis := "Dolby Vision bliebe erhalten"
		if e.AV1NachHEVC {
			hindernis = "das Bild bliebe AV1"
		}
		return warum.ergebnis(NichtAngefasst, grund+" - und nur umpacken hilft nicht ("+hindernis+") - Original bleibt"), nil
	}

	// Versteckter Vorlauf (ohne Neukodieren geschnittene MP4) lässt sich nicht
	// verlustfrei nach MKV bringen — dann bleibt das Original, wie vor 0.11.0.
	// Für MP4 als Ziel gilt dasselbe: ob ffmpeg das Ausblenden dort sauber
	// mitnimmt, ist nicht geprüft.
	versteckt, err := VorlaufVersteckt(e.FFprobePfad, a.Quelle)
	if err != nil {
		return Ergebnis{}, fehlschlag("Vor dem Umpacken", err)
	}
	if versteckt {
		return warum.ergebnis(NichtAngefasst, grund+" - und verlustfrei umpacken geht nicht: "+
			"die Datei beginnt mit verstecktem Vorlauf (ohne Neukodieren geschnitten) - Original bleibt"), nil
	}
	endung := endungWaehlen(anz, info, e, true)
	anz.Zeile("  %s - das Bild bleibt, wird verlustfrei nach %s umgepackt.", GrossAnfang(grund), containerName(endung))

	// Auch hier darf das Programm schon die nächste Datei holen.
	vorDemWandeln()

	// 3. Umpacken: Bild unverändert, Ton und Untertitel wie beim Umwandeln.
	anz.Schritt(SchrittWandeln, SchritteGesamt, NameUmpacken)
	lokalesErgebnis := filepath.Join(a.Arbeitsplatz, "umgepackt"+endung)
	auftrag := EncodeAuftrag{Quelle: a.Quelle, Ziel: lokalesErgebnis,
		UntertitelCodecs: info.UntertitelCodecs, UntertitelSprachen: info.UntertitelSprachen,
		UntertitelErzwungen: info.UntertitelErzwungen,
		Tonspuren:           info.Tonspuren, QuellBildCodec: info.VideoCodec, Umpacken: true,
		Hinweis: zeilenHinweis(anz)}
	if err := Kodieren(ctx, auftrag, e, info.DauerSek, anz.Stand); err != nil {
		return Ergebnis{}, fehlschlag("Umpacken fehlgeschlagen", err)
	}
	ergebnisBytes := DateiGroesse(lokalesErgebnis)
	anz.SchrittFertig(fmt.Sprintf("%s statt %s", GroesseText(ergebnisBytes), GroesseText(info.GroesseBytes)))

	// 4. Dieselbe Prüfkette wie beim Umwandeln, nur ohne "kleiner geworden".
	anz.Schritt(SchrittPruefen, SchritteGesamt, NamePruefen)
	pruefung := UmpackErgebnisPruefen(ctx, info, lokalesErgebnis, e, anz.Stand)
	if ctx.Err() != nil {
		return Ergebnis{}, fehlschlag("", ErrAbgebrochen)
	}
	if !pruefung.Bestanden {
		return Ergebnis{}, fehlschlag("Pruefung nicht bestanden - "+pruefung.ErsterFehler(), nil)
	}
	anz.SchrittFertig("alles in Ordnung")
	ergebnis := warum.ergebnis(Umgepackt, grund)
	ergebnis.Datei, ergebnis.Endung, ergebnis.Bytes = lokalesErgebnis, endung, ergebnisBytes
	return ergebnis, nil
}

// zeilenHinweis gibt die Hinweise der Rückfall-Kaskade als Zeilen aus.
func zeilenHinweis(anz Melder) func(string) {
	return func(text string) { anz.Zeile("  %s", text) }
}

// vorschauName: so heisst das bis zum Abbruch Umgewandelte im Arbeitsplatz.
const vorschauName = "vorschau"

// vorschauBehalten legt das sanft beendete Ergebnis als Vorschau beiseite;
// nur eine Datei, die ffprobe-tauglich wirkt (nicht leer), zählt.
func vorschauBehalten(arbeitsplatz, ergebnis string) {
	if DateiGroesse(ergebnis) <= 0 {
		return
	}
	_ = os.Rename(ergebnis, filepath.Join(arbeitsplatz, vorschauName+filepath.Ext(ergebnis))) // ohne Vorschau ist auch recht
}

// VorschauDatei (seit 1.2.0, VorschauBeimAbbruch) nennt die Vorschau eines
// abgebrochenen Umwandelns im Arbeitsplatz; leer, wenn es keine gibt.
func VorschauDatei(arbeitsplatz string) string {
	for _, endung := range ErgebnisEndungen {
		pfad := filepath.Join(arbeitsplatz, vorschauName+endung)
		if DateiGroesse(pfad) > 0 {
			return pfad
		}
	}
	return ""
}

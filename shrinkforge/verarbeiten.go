// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Der Ablauf für eine einzelne Datei, von der Cloud bis zurück in die Cloud.
//
// Die Reihenfolge ist bewusst so gewählt, dass das Original erst ganz zum
// Schluss angefasst wird — nach der vollständigen Prüfung und nachdem das
// Ergebnis nachweislich am Ziel angekommen ist.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
	"github.com/burnersen/ShrinkForge/shrinkforge/repair"
)

// Ablauf führt eine Datei durch alle Schritte.
type Ablauf struct {
	Einstellungen kern.Einstellungen
	Zustand       *Zustand
	Anzeige       *Anzeige

	// Naechste ist die Datei, die danach drankommt (leer bei der letzten).
	// Während umgewandelt wird, holt der Ablauf sie schon (vorab.go).
	Naechste string
	vorab    *VorabKopie

	// Platzbuch ist gesetzt, wenn mehrere Dateien gleichzeitig laufen
	// (seit 0.19.0): Dann merkt sich jede vor, wie viel Platz sie braucht.
	Platzbuch *Platzbuch
}

// platzSichern prüft, ob für diese Datei genug Platz frei ist — mit
// Platzbuch zusätzlich zu dem, was die gleichzeitig laufenden Dateien schon
// vorgemerkt haben; dann wird notfalls gewartet, bis eine davon fertig ist.
// freigeben gibt die Vormerkung zurück und darf mehrfach aufgerufen werden.
func (a *Ablauf) platzSichern(ctx context.Context, bedarf int64) (freigeben func(), err error) {
	e := a.Einstellungen
	if a.Platzbuch == nil {
		return func() {}, PlatzPruefen(e.ArbeitsOrdner, bedarf, e)
	}
	return a.Platzbuch.Vormerken(ctx, e.ArbeitsOrdner, bedarf, e, func() {
		a.Anzeige.Zeile("  Wartet auf Platz auf der Platte, bis eine der anderen Dateien fertig ist ...")
	})
}

// DateiErgebnis fasst zusammen, was bei einer Datei herauskam.
type DateiErgebnis struct {
	Eintrag      Eintrag
	Dauer        time.Duration
	ErgebnisPfad string // wo das Ergebnis jetzt liegt
	OriginalPfad string // wo das Original jetzt liegt, leer wenn gelöscht
}

// umpackBytesProSek schätzt, wie schnell eine Datei durchläuft, die nur
// umgepackt wird: Das Holen aus der pCloud bestimmt das Tempo (gemessen am
// 25./26.09.2026: 19 bis 24 MB/s), das Umpacken selbst ist nur Kopieren.
const umpackBytesProSek = 20e6

// fehlerEintrag hält fest, woran eine Datei gescheitert ist. Ein Abbruch durch
// den Nutzer bekommt immer dieselbe Meldung, damit er erkannt wird (Abgebrochen).
func fehlerEintrag(quelleBytes int64, meldung string, err error) Eintrag {
	if errors.Is(err, kern.ErrAbgebrochen) {
		meldung = kern.ErrAbgebrochen.Error()
	} else if err != nil {
		meldung = meldung + ": " + err.Error()
	}
	return Eintrag{Status: StatusFehler, QuelleBytes: quelleBytes, Meldung: meldung}
}

// erfahrung liefert das bisher gemessene Tempo, ohne Zustand die Startwerte.
func (a *Ablauf) erfahrung() Erfahrung {
	if a.Zustand == nil {
		return startErfahrung
	}
	return a.Zustand.Erfahrung()
}

// Abgebrochen sagt, ob die Datei wegen eines Abbruchs durch den Nutzer
// nicht fertig wurde. So etwas wird nicht als Fehler vermerkt.
func (d DateiErgebnis) Abgebrochen() bool {
	return d.Eintrag.Status == StatusFehler && d.Eintrag.Meldung == kern.ErrAbgebrochen.Error()
}

// EineDatei arbeitet eine Quelldatei vollständig ab.
func (a *Ablauf) EineDatei(ctx context.Context, quellPfad string) DateiErgebnis {
	beginn := time.Now()
	e := a.Einstellungen
	anz := a.Anzeige

	fertig := func(eintrag Eintrag) DateiErgebnis {
		return DateiErgebnis{Eintrag: eintrag, Dauer: time.Since(beginn)}
	}

	// Liegt diese Datei schon vorab geholt bereit? Was immer aus der Kopie
	// wird — übernommen oder nicht —, ihr Ordner verschwindet am Ende.
	vorab := a.vorabFuer(quellPfad)
	defer vorab.Verwerfen()

	// Lohnt sich die Datei überhaupt? Was sich nicht umzuwandeln lohnt, aber
	// eine brauchbare Videospur hat, wird seit 0.11.0 umgepackt statt liegen
	// gelassen — wie in NVENCForge.
	kandidat := KandidatPruefen(quellPfad, e)
	if kandidat.Fehler != nil {
		return fertig(Eintrag{Status: StatusFehler, Meldung: kandidat.Fehler.Error()})
	}
	if !kandidat.Lohnt() && !kandidat.NurUmpacken() {
		return fertig(Eintrag{
			Status:      StatusUebersprungen,
			QuelleBytes: kandidat.Info.GroesseBytes,
			Meldung:     string(kandidat.Grund),
		})
	}
	info := kandidat.Info
	// Bild bleibt, und die Datei liegt schon richtig: nichts holen, nichts
	// rechnen (seit 0.25.0, entscheidung.go).
	if kandidat.NurUmpacken() && kandidat.LiegtRichtig {
		return fertig(liegenLassen(info, kern.UmpackGrund(kandidat, e), false))
	}
	// Umwandeln ohne Mindestersparnis, Bildrate, 10 Bit für HDR und die
	// HDR10-Angaben stellt der Kern ein (kern/ablauf.go).
	// Schon mit "Qualität messen" gemessen (seit 1.5.0, gemessen.go)? Dann
	// gilt dieser Wert, und es wird nicht noch einmal gemessen.
	var gemessenVMAF float64
	if m, ok := GemessenerWert(e, quellPfad); ok && !kandidat.NurUmpacken() {
		e = MesswertEinsetzen(e, m)
		gemessenVMAF = m.VMAF
		mass := "CRF"
		if kern.AufKarte(e) {
			mass = "CQ"
		}
		anz.Zeile("  Qualität vom Messen übernommen: %s %d (VMAF %s), wird nicht noch einmal gemessen.", mass, m.CRF, kern.Komma(m.VMAF, 2))
	}
	e = kern.Vorbereiten(kandidat, e, quellPfad, anz)

	bilder := info.DauerSek * info.FPS
	erfahrung := a.erfahrung()
	geschaetzt := erfahrung.DauerFuerBilder(bilder)
	if geschaetzt <= 0 { // Bildrate unbekannt
		geschaetzt = erfahrung.DauerFuerBytes(info.GroesseBytes)
	}
	vorhaben := "dauert etwa " + uhrText(geschaetzt)
	maxAufloesung := e.MaxAufloesung
	if kandidat.NurUmpacken() {
		geschaetzt = time.Duration(float64(info.GroesseBytes) / umpackBytesProSek * float64(time.Second))
		vorhaben = "wird nur umgepackt" // den Grund nennt umpackenUndAblegen
		maxAufloesung = 0               // Umpacken lässt das Bild, wie es ist
	}
	anz.Zeile("  %s  |  %s mit %s Bildern/s  |  %s Film  |  %s",
		kern.GroesseText(info.GroesseBytes), kern.AufloesungText(info, maxAufloesung), kern.Komma(info.FPS, 0),
		uhrText(time.Duration(info.DauerSek)*time.Second), vorhaben)
	anz.DateiInfo(info.GroesseBytes, geschaetzt)

	fehler := func(meldung string, err error) DateiErgebnis {
		return fertig(fehlerEintrag(info.GroesseBytes, meldung, err))
	}

	// Ist genug Platz da? Sonst gar nicht erst anfangen. Eine vorab geholte
	// Kopie liegt schon auf der Platte und zählt nicht noch einmal.
	bedarf := info.GroesseBytes * 2
	if vorab != nil {
		bedarf = info.GroesseBytes
	}
	platzFrei, err := a.platzSichern(ctx, bedarf)
	if err != nil {
		return fehler("Platz", err)
	}
	defer platzFrei() // erst nach dem Aufräumen des Arbeitsplatzes (defer: zuletzt)

	// Ein eigener Arbeitsplatz für diese Datei, der am Ende zuverlässig
	// wieder verschwindet — auch wenn unterwegs etwas schiefgeht.
	arbeitsplatz, err := os.MkdirTemp(e.ArbeitsOrdner, arbeitsVorsilbe)
	if err != nil {
		return fehler("Arbeitsordner nicht anlegbar", err)
	}
	defer os.RemoveAll(arbeitsplatz)

	// 1. Holen. Ab hier wird nur noch lokal gearbeitet.
	anz.Schritt(kern.SchrittHolen, kern.SchritteGesamt, "Datei holen")
	lokaleQuelle := filepath.Join(arbeitsplatz, filepath.Base(quellPfad))
	woher, err := a.holen(ctx, vorab, quellPfad, lokaleQuelle)
	if err != nil {
		return fehler("Datei holen fehlgeschlagen", err)
	}
	anz.SchrittFertig(kern.GroesseText(info.GroesseBytes) + woher)

	// Fehler der Quelle kämen sonst ins Ergebnis (seit 1.6.0, reparatur.go).
	var repariert []repair.Fault
	if e.Reparieren {
		info, repariert, err = quelleReparieren(ctx, anz, e, lokaleQuelle, arbeitsplatz, info, !kandidat.NurUmpacken())
		if err != nil {
			return fehler("", err)
		}
		kandidat.Info = info
	}

	// 2. bis 4. Messen, umwandeln oder umpacken, prüfen: der Kern. Während
	// umgewandelt wird, schon die nächste Datei holen — mit dem Lauf-ctx:
	// die Notbremse des Kerns gilt nur dieser Datei.
	ergebnis, err := kern.Verarbeiten(ctx, kern.Auftrag{
		Quelle:        lokaleQuelle,
		Arbeitsplatz:  arbeitsplatz,
		Kandidat:      kandidat,
		Einstellungen: e,
		Melder:        anz,
		VorDemWandeln: func() { a.naechsteVorabHolen(ctx, info.GroesseBytes) },
		// Doppelte Bilder allein: da ist an der Kopie nichts besser.
		QuelleRepariert: slices.ContainsFunc(repariert, func(f repair.Fault) bool { return f != repair.Doubled }),
	})
	if err != nil {
		vorschauAblegen(anz, arbeitsplatz, quellPfad, e)
		var fehlschlag *kern.Fehlschlag
		if errors.As(err, &fehlschlag) {
			return fehler(fehlschlag.Teil, fehlschlag.Err)
		}
		return fehler("", err)
	}
	return a.abschliessen(ctx, ergebnis, geholteDatei{quellPfad: quellPfad, lokaleQuelle: lokaleQuelle,
		arbeitsplatz: arbeitsplatz, info: info, beginn: beginn, bilder: bilder, gemessenVMAF: gemessenVMAF, repariert: repariert}, e)
}

// geholteDatei beschreibt eine Datei, die im Arbeitsplatz liegt.
type geholteDatei struct {
	quellPfad    string // in der Cloud
	lokaleQuelle string // die geholte Kopie im Arbeitsplatz
	arbeitsplatz string
	info         kern.VideoInfo
	beginn       time.Time
	bilder       float64
	gemessenVMAF float64        // der VMAF von "Qualität messen", wenn dessen Wert galt (seit 1.5.0)
	repariert    []repair.Fault // was vor dem Umwandeln gut gemacht wurde (seit 1.6.0)
}

// abschliessen macht aus dem, was der Kern hinterlässt, das Ende der Datei:
// liegen lassen, das Original behalten oder das Ergebnis ablegen und danach
// erst das Original wegräumen. e sind die Einstellungen aus kern.Vorbereiten.
func (a *Ablauf) abschliessen(ctx context.Context, k kern.Ergebnis, d geholteDatei, e kern.Einstellungen) DateiErgebnis {
	fertig := func(eintrag Eintrag) DateiErgebnis {
		return DateiErgebnis{Eintrag: eintrag, Dauer: time.Since(d.beginn)}
	}
	fehler := func(meldung string, err error) DateiErgebnis {
		return fertig(fehlerEintrag(d.info.GroesseBytes, meldung, err))
	}

	// Lohnte sich das Umwandeln nach der Messung nicht, trägt der Name danach
	// das Prüfzeichen: beim nächsten Mal wird nicht wieder gemessen.
	geprueft := k.Bleibt == kern.BleibtLohntNicht
	// Doppelte Bilder verschwinden nur beim Umwandeln (reparatur.go).
	if doppelt := slices.Index(d.repariert, repair.Doubled); doppelt >= 0 && k.Ausgang != kern.Umgewandelt {
		d.repariert = slices.Delete(slices.Clone(d.repariert), doppelt, doppelt+1)
		a.Anzeige.Zeile("  Die doppelten Bilder bleiben, weil nicht umgewandelt wurde. Der Reiter \"Reparieren\" entfernt sie trotzdem.")
	}
	var zielPfad string
	switch k.Ausgang {
	case kern.LiegtRichtig:
		// Das Bild bleibt, und die Datei liegt schon richtig (seit 0.25.0).
		return fertig(liegenLassen(d.info, k.Grund, geprueft))
	case kern.NichtAngefasst:
		return fertig(Eintrag{Status: StatusUebersprungen, QuelleBytes: d.info.GroesseBytes, Meldung: k.Grund})
	case kern.Umgepackt:
		zielPfad = mitPruefzeichen(UmpackPfadFuer(d.quellPfad, d.info.VideoCodec, k.Endung, e), geprueft)
	case kern.Umgewandelt:
		zielPfad = ZielPfadFuer(d.quellPfad, k.Endung, e)
	default:
		return fehler(fmt.Sprintf("unbekannter Ausgang %d", k.Ausgang), nil)
	}

	// 5. Ablegen, danach erst das Original.
	meldung, originalPfad, err := a.ablegen(ctx, k.Datei, zielPfad, d.quellPfad, k.Bytes, d.lokaleQuelle, d.info, d.arbeitsplatz)
	if err != nil {
		return fehler("Ablegen fehlgeschlagen", err)
	}
	eintrag := Eintrag{
		Status:        StatusUmgepackt,
		QuelleBytes:   d.info.GroesseBytes,
		ErgebnisBytes: k.Bytes,
		Meldung:       meldung,
		RechenSek:     time.Since(d.beginn).Seconds(),
		Repariert:     fehlerNamen(d.repariert),
	}
	if k.Ausgang == kern.Umgewandelt {
		eintrag.Status = StatusErledigt
		eintrag.CRF = k.AutoCQ.CRF
		eintrag.VMAF = k.AutoCQ.ErwarteterWert()
		eintrag.VMAFMittel = k.AutoCQ.ErwarteterMittelwert()
		if eintrag.VMAF <= 0 && d.gemessenVMAF > 0 {
			eintrag.VMAF = d.gemessenVMAF // fester Wert aus der Messung: deren VMAF
		}
		eintrag.Bilder = int64(math.Round(d.bilder))
	}
	ergebnis := fertig(eintrag)
	ergebnis.ErgebnisPfad = zielPfad
	ergebnis.OriginalPfad = originalPfad
	return ergebnis
}

// ablegen bringt ein fertiges Ergebnis in den output-Ordner — unter
// Tarnnamen, erst am Ende umbenannt — und räumt danach das Original weg.
// Scheitert nur das Wegräumen, ist die Datei trotzdem fertig: das Ergebnis
// liegt dann schon sicher am Ziel, meldung sagt es. Bei einer MP4 kommen
// Bild-Untertitel der Quelle vorher als Dateien daneben (beilagen.go).
func (a *Ablauf) ablegen(ctx context.Context, lokalesErgebnis, zielPfad, quellPfad string, ergebnisBytes int64,
	lokaleQuelle string, info kern.VideoInfo, arbeitsplatz string) (meldung, originalPfad string, err error) {
	anz := a.Anzeige
	anz.Schritt(kern.SchrittAblegen, kern.SchritteGesamt, "Ergebnis ablegen")
	if kern.IstMP4(zielPfad) {
		beilagen, err := kern.BeilagenSchreiben(ctx, lokaleQuelle, arbeitsplatz, info, a.Einstellungen)
		if err == nil {
			err = beilagenAblegen(ctx, beilagen, zielPfad)
		}
		if err != nil {
			return "", "", err
		}
	}
	if err := Kopieren(ctx, lokalesErgebnis, zielPfad, anz.Stand); err != nil {
		return "", "", err
	}
	if angekommen := kern.DateiGroesse(zielPfad); angekommen != ergebnisBytes {
		os.Remove(zielPfad)
		return "", "", fmt.Errorf("am Ziel kamen %d statt %d Bytes an - Ergebnis verworfen", angekommen, ergebnisBytes)
	}
	if err := datumUebernehmen(quellPfad, zielPfad); err != nil {
		anz.Zeile("Datum des Originals nicht übernommen: " + err.Error())
	}
	vorschauWegraeumen(anz, quellPfad, a.Einstellungen)

	was, neuerOrt, err := OriginalWegraeumen(quellPfad, a.Einstellungen)
	if err != nil {
		meldung, neuerOrt = "fertig, aber das Original blieb liegen: "+err.Error(), quellPfad
	} else {
		meldung = was
	}
	anz.SchrittFertig(meldung)
	return meldung, neuerOrt, nil
}

// beilagenAblegen kopiert die Beilagen neben zielPfad, vor dem Ergebnis
// selbst: Liegt das Ergebnis da, ist die Datei erledigt.
func beilagenAblegen(ctx context.Context, plan []kern.Beilage, zielPfad string) error {
	basis := strings.TrimSuffix(zielPfad, filepath.Ext(zielPfad))
	for _, b := range plan {
		ziel := basis + b.Zusatz
		if err := Kopieren(ctx, b.Lokal, ziel, nil); err != nil {
			return fmt.Errorf("Untertitel-Datei %s: %w", filepath.Base(ziel), err)
		}
		if kern.DateiGroesse(ziel) != kern.DateiGroesse(b.Lokal) {
			os.Remove(ziel)
			return fmt.Errorf("Untertitel-Datei %s kam unvollstaendig an", filepath.Base(ziel))
		}
	}
	return nil
}

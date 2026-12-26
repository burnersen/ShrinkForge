// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Videos reparieren (seit 1.6.0, Nutzerwunsch 24.12.2026). Was ein Fehler ist
// und wie er verlustfrei verschwindet, weiss das Paket repair; hier steht nur,
// was ShrinkForge damit tut:
//
//   - vor dem Umwandeln (INI reparieren, ab Werk ja): quelleReparieren sieht
//     sich die geholte Kopie an. Umgewandelt wird sonst mitsamt dem Fehler.
//   - "shrinkforge -reparieren DATEIEN" und der Reiter "Reparieren": prüfen
//     und reparieren, ohne umzuwandeln; das Original bleibt.
//
// Repariert wird durch Kopieren, das Bild bleibt Bit für Bit gleich. Die
// eine Ausnahme sind doppelte Bilder (24 auf 30 aufgeblasen): Da hilft nur
// neu umwandeln, auf der Grafikkarte, wenn eine da ist (neuUmwandeln).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
	"github.com/burnersen/ShrinkForge/shrinkforge/oberflaeche"
	"github.com/burnersen/ShrinkForge/shrinkforge/repair"
)

// reparaturVorsilbe: der Arbeitsordner je Datei. Bewusst nicht
// arbeitsVorsilbe: Ein Umwandeln in einem anderen Fenster räumt die als Reste
// weg (ArbeitsresteEntfernen).
const reparaturVorsilbe = "reparatur-"

// reparaturWort steht im Namen der reparierten Datei: "Film (repariert).mp4".
const reparaturWort = "repariert"

// reparaturWerkzeuge sind ffmpeg und ffprobe für das Paket repair.
func reparaturWerkzeuge(e kern.Einstellungen) repair.Tools {
	lauf := func(programm string) repair.Runner {
		return func(ctx context.Context, args []string, zeile func(bool, string)) error {
			if zeile == nil {
				zeile = func(bool, string) {}
			}
			return kern.BefehlLesen(ctx, programm, args, zeile)
		}
	}
	return repair.Tools{FFmpeg: lauf(e.FFmpegPfad), FFprobe: lauf(e.FFprobePfad)}
}

// fehlerSuchen sieht sich eine Datei an. mitBild: auch einige Sekunden
// entpacken, für doppelte und fehlende Bilder.
func fehlerSuchen(ctx context.Context, e kern.Einstellungen, pfad string, mitBild bool) (repair.Report, error) {
	f, err := os.Open(pfad)
	if err != nil {
		return repair.Report{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return repair.Report{}, err
	}
	return repair.Look(ctx, reparaturWerkzeuge(e), repair.Film{Src: pfad, Name: filepath.Base(pfad), Data: f, Size: info.Size(), Pictures: mitBild})
}

// fehlerText sagt einen Fund für Terminal und Protokoll; die Oberfläche hat
// ihre eigenen Worte (web/reparieren.js).
func fehlerText(f repair.Finding) string {
	text := map[repair.Fault]string{
		repair.Order:   "Bilder in falscher Reihenfolge, ruckelt ueberall",
		repair.Speed:   fmt.Sprintf("falsches Tempo: laeuft mit %s statt %s Bildern/s, der Ton laeuft weg", kern.Komma(f.From, 2), kern.Komma(f.To, 2)),
		repair.Uneven:  "Bilder kommen ungleichmaessig, es ruckelt",
		repair.Tag:     "zeigt auf iPhone, iPad und Mac kein Bild (hev1)",
		repair.Sounds:  "mehrere Tonspuren gleichzeitig an, auf Apple-Geraeten stumm",
		repair.Length:  "sagt nicht, wie lang es ist, Player koennen nicht springen",
		repair.Index:   "startet uebers Netz langsam (sonst in Ordnung)",
		repair.Doubled: fmt.Sprintf("jedes %d. Bild ist doppelt, es ruckelt - da hilft nur Umwandeln", f.Cycle),
		repair.Missing: "es fehlen Bilder, es bleibt stehen und springt - da hilft nur eine andere Kopie",
	}[f.Fault]
	if text == "" {
		text = string(f.Fault)
	}
	if !f.Sure {
		text = "vermutlich " + text
	}
	return text
}

func fehlerTexte(funde []repair.Finding) string {
	texte := make([]string, len(funde))
	for i, f := range funde {
		texte[i] = fehlerText(f)
	}
	return strings.Join(texte, "; ")
}

func fehlerNamen(fehler []repair.Fault) []string {
	namen := make([]string, len(fehler))
	for i, f := range fehler {
		namen[i] = string(f)
	}
	return namen
}

// vorDemUmwandeln sind die Fehler, die ins Ergebnis kämen: die mit den Zeiten
// der Bilder. Kennung, Tonspuren, Länge und Inhaltsverzeichnis schreibt
// ShrinkForge beim Umwandeln und Umpacken ohnehin neu.
var vorDemUmwandeln = []repair.Fault{repair.Order, repair.Speed, repair.Uneven}

// quelleReparieren sieht sich die geholte Kopie an, repariert sie an Ort und
// Stelle und liefert ihre Kopfdaten, mit den doppelten Bildern (Dopplung),
// die beim Umwandeln wegfallen. repariert nennt, was gut gemacht wurde.
// Klappt etwas nicht, geht es mit der Kopie weiter, wie sie ist; ein Fehler
// kommt nur bei einem Abbruch.
func quelleReparieren(ctx context.Context, anz *Anzeige, e kern.Einstellungen, lokal, arbeitsplatz string,
	info kern.VideoInfo, wirdUmgewandelt bool) (neu kern.VideoInfo, repariert []repair.Fault, err error) {
	ansehen := func() (repair.Report, bool) {
		bericht, err := fehlerSuchen(ctx, e, lokal, wirdUmgewandelt)
		if err != nil && ctx.Err() == nil {
			anz.Zeile("  Auf Fehler ansehen ging nicht: %v", err)
		}
		return bericht, err == nil && !bericht.Unreadable
	}
	bericht, ok := ansehen()
	if ctx.Err() != nil {
		return info, nil, kern.ErrAbgebrochen
	}
	if !ok {
		return info, nil, nil
	}
	fehler := slices.DeleteFunc(bericht.Proved(), func(f repair.Fault) bool { return !slices.Contains(vorDemUmwandeln, f) })
	if len(fehler) > 0 {
		for _, f := range fehler {
			fund, _ := bericht.Get(f)
			anz.Zeile("  Fehler im Video: %s. Wird erst verlustfrei repariert.", fehlerText(fund))
		}
		besser, err := kopieReparieren(ctx, anz, e, bericht, fehler, lokal, arbeitsplatz, info)
		switch {
		case ctx.Err() != nil:
			return info, nil, kern.ErrAbgebrochen
		case err != nil:
			anz.Zeile("  Reparieren ging nicht (%v), es geht mit dem Video weiter, wie es ist.", err)
		default:
			anz.Zeile("  Repariert und geprueft.")
			info, repariert = besser, fehler
			// Doppelte Bilder erkennt man erst, wenn die Zeiten stimmen.
			if wirdUmgewandelt {
				if bericht, ok = ansehen(); ctx.Err() != nil {
					return info, nil, kern.ErrAbgebrochen
				} else if !ok {
					return info, repariert, nil
				}
			}
		}
	}
	if fund, da := bericht.Get(repair.Doubled); da && fund.Sure && wirdUmgewandelt {
		info.Dopplung = kern.Dopplung{Takt: fund.Cycle, FPS: fund.From}
		repariert = append(repariert, repair.Doubled)
	}
	if fund, da := bericht.Get(repair.Missing); da {
		anz.Zeile("  Hinweis: %s.", kern.GrossAnfang(fehlerText(fund)))
	}
	return info, repariert, nil
}

// kopieReparieren setzt die reparierte Kopie an die Stelle der geholten.
func kopieReparieren(ctx context.Context, anz *Anzeige, e kern.Einstellungen, bericht repair.Report, fehler []repair.Fault,
	lokal, arbeitsplatz string, info kern.VideoInfo) (kern.VideoInfo, error) {
	neu := filepath.Join(arbeitsplatz, "repariert"+strings.ToLower(filepath.Ext(lokal)))
	defer os.Remove(neu) // umbenannt oder misslungen
	if err := repair.Repair(ctx, reparaturWerkzeuge(e), bericht, fehler, lokal, neu, func(a float64) { anz.Stand(kern.Stand{Anteil: a}) }); err != nil {
		return info, err
	}
	besser, err := kern.KopfdatenLesen(e.FFprobePfad, neu)
	if err != nil {
		return info, err
	}
	// Name und Grösse sind weiter die des Originals: Danach heisst das
	// Ergebnis, und daran misst sich die Ersparnis.
	besser.Pfad, besser.GroesseBytes = info.Pfad, info.GroesseBytes
	if err := os.Remove(lokal); err != nil { // Windows benennt sonst nicht darüber
		return info, err
	}
	if err := os.Rename(neu, lokal); err != nil {
		return info, fmt.Errorf("%w: %w", errKopieWeg, err)
	}
	return besser, nil
}

// errKopieWeg: die geholte Kopie ist weg, die reparierte nicht an ihrem Platz.
var errKopieWeg = errors.New("die reparierte Kopie liess sich nicht umbenennen")

// ---- "shrinkforge -reparieren" und der Reiter "Reparieren" ----

type reparaturLauf struct {
	e         kern.Einstellungen
	anz       *Anzeige
	ersetzen  bool
	wort      string
	freigeben func() // die Sperre, sobald neu umgewandelt wird
}

// reparierenStarten führt "-reparieren" aus. nurAnsehen (-bericht) ändert
// nichts.
func reparierenStarten(ctx context.Context, pfade []string, wunschPfad string, ersetzen, nurAnsehen bool, e kern.Einstellungen) error {
	wunsch := oberflaeche.ReparaturWahl{Ersetzen: ersetzen, Wort: reparaturWort}
	if wunschPfad != "" {
		inhalt, err := os.ReadFile(wunschPfad)
		_ = os.Remove(wunschPfad) // eine Nachricht der Oberfläche, nur einmal gebraucht
		if err != nil {
			return fmt.Errorf("Auswahl nicht lesbar: %w", err)
		}
		if err := json.Unmarshal(inhalt, &wunsch); err != nil {
			return fmt.Errorf("Auswahl kaputt: %w", err)
		}
	} else {
		dateien, err := VideoDateienSuchen(pfade, e)
		if err != nil {
			return err
		}
		for _, d := range dateien {
			wunsch.Dateien = append(wunsch.Dateien, oberflaeche.ReparaturDatei{Pfad: d})
		}
	}
	if wunsch.Wort == "" {
		wunsch.Wort = reparaturWort
	}
	if len(wunsch.Dateien) == 0 {
		return Hinweis("-reparieren braucht Videos oder Ordner mit Videos")
	}
	if err := os.MkdirAll(e.ArbeitsOrdner, 0o755); err != nil {
		return fmt.Errorf("Arbeitsordner nicht nutzbar: %w", err)
	}
	reparaturResteEntfernen(e.ArbeitsOrdner, time.Now())

	anz := NeueAnzeige()
	ctx, abbrechen := context.WithCancel(ctx)
	defer abbrechen()
	defer wachHalten(abbrechen)()
	if !nurAnsehen {
		protokoll := protokollStarten(e, anz, false, len(wunsch.Dateien))
		defer protokoll.Schliessen()
	}
	l := &reparaturLauf{e: e, anz: anz, ersetzen: wunsch.Ersetzen, wort: wunsch.Wort}
	defer func() {
		if l.freigeben != nil {
			l.freigeben()
		}
	}()

	alle := make([]string, len(wunsch.Dateien))
	for i, d := range wunsch.Dateien {
		alle[i] = d.Pfad
	}
	anz.MassSetzen(kern.AufKarte(e))
	anz.Liste(alle, groessenVon(alle))
	var mu sync.Mutex
	ausgelassen := map[string]bool{}
	begonnen := map[string]bool{}
	auslassenSetzen(func(pfad string) {
		mu.Lock()
		defer mu.Unlock()
		if !begonnen[pfad] && !ausgelassen[pfad] {
			ausgelassen[pfad] = true
			anz.Ausgelassen(pfad)
		}
	})
	defer auslassenSetzen(nil)

	repariert, schon, heil, gescheitert, offen := 0, 0, 0, 0, 0
	for i, d := range wunsch.Dateien {
		mu.Lock()
		weg := ausgelassen[d.Pfad]
		begonnen[d.Pfad] = !weg
		mu.Unlock()
		if weg {
			continue
		}
		if ctx.Err() == nil {
			anz.Datei(i+1, len(wunsch.Dateien), d.Pfad)
			ziel, funde, err := l.eineDatei(ctx, d, nurAnsehen)
			werte := map[string]any{"funde": funde, "vorher": kern.DateiGroesse(d.Pfad)}
			switch {
			case ctx.Err() != nil: // unten
			case errors.Is(err, errSchonRepariert):
				schon++
				werte["grund"] = err.Error()
				anz.Zeile("  %s.", kern.GrossAnfang(err.Error()))
				anz.DateiAbgeschlossen(StatusUebersprungen, err.Error(), werte)
			case err != nil:
				gescheitert++
				werte["grund"] = err.Error()
				anz.Zeile("  FEHLER: %v. Das Original ist unberuehrt.", err)
				anz.DateiAbgeschlossen(StatusFehler, err.Error(), werte)
			case ziel != "":
				repariert++
				werte["ergebnis"], werte["nachher"] = ziel, kern.DateiGroesse(ziel)
				anz.Zeile("  Repariert: %s", ziel)
				anz.DateiAbgeschlossen(StatusErledigt, filepath.Base(ziel), werte)
			default:
				kurz := "in Ordnung"
				if len(funde) > 0 {
					offen++
					kurz = fehlerTexte(funde)
				} else {
					heil++
				}
				werte["grund"] = kurz
				anz.Zeile("  %s", kern.GrossAnfang(kurz))
				anz.DateiAbgeschlossen(StatusUebersprungen, kurz, werte)
			}
		}
		if ctx.Err() != nil {
			anz.Zeile("\nABGEBROCHEN. Das Original ist unberuehrt, Halbfertiges entfernt.")
			return nil
		}
	}
	anz.Zeile("\nFertig: %d repariert, %d schon frueher repariert, %d in Ordnung, %d mit Fehler nicht repariert, %d gescheitert.",
		repariert, schon, heil, offen, gescheitert)
	return nil
}

// eineDatei prüft eine Datei und repariert, was gewünscht und möglich ist;
// ohne Auswahl (Fehler == nil) alles, was bewiesen ist.
// ziel ist leer, wenn nichts repariert wurde.
func (l *reparaturLauf) eineDatei(ctx context.Context, d oberflaeche.ReparaturDatei, nurAnsehen bool) (ziel string, funde []repair.Finding, err error) {
	if !repair.Known(d.Pfad) {
		return "", nil, fmt.Errorf("%s-Dateien kann ShrinkForge nicht pruefen", filepath.Ext(d.Pfad))
	}
	l.anz.Schritt(1, 3, "Nachsehen")
	bericht, err := fehlerSuchen(ctx, l.e, d.Pfad, true)
	switch {
	case err != nil:
		return "", nil, err
	case bericht.Unreadable:
		return "", nil, errors.New("das Video ist nicht lesbar")
	}
	funde = bericht.Findings
	l.anz.SchrittFertig(fmt.Sprintf("%d Fehler", len(funde)))
	for _, f := range funde {
		l.anz.Zeile("  %s", kern.GrossAnfang(fehlerText(f)))
	}
	if nurAnsehen {
		return "", funde, nil
	}
	if d.Fehler == nil && len(bericht.Proved()) > 0 && schonRepariert(d.Pfad, l.wort) {
		return "", funde, errSchonRepariert
	}
	fehler := bericht.Proved()
	neuUmwandeln := false
	if d.Fehler != nil {
		fehler = slices.DeleteFunc(bericht.Repairable(), func(f repair.Fault) bool { return !slices.Contains(d.Fehler, f) })
		neuUmwandeln = bericht.Has(repair.Doubled) && slices.Contains(d.Fehler, repair.Doubled)
	}
	switch {
	case neuUmwandeln:
		ziel, err = l.neuUmwandeln(ctx, d.Pfad)
	case len(fehler) > 0:
		ziel, err = l.kopieren(ctx, d.Pfad, bericht, fehler)
	}
	return ziel, funde, err
}

// arbeitsplatz legt den Ordner für eine Datei an, wenn der Platz reicht.
func (l *reparaturLauf) arbeitsplatz(bedarf int64) (string, error) {
	if err := PlatzPruefen(l.e.ArbeitsOrdner, bedarf, l.e); err != nil {
		return "", err
	}
	ordner, err := os.MkdirTemp(l.e.ArbeitsOrdner, reparaturVorsilbe)
	if err != nil {
		return "", fmt.Errorf("Arbeitsordner nicht anlegbar: %w", err)
	}
	return ordner, nil
}

// kopieren repariert ohne Umwandeln: gelesen wird vom Original, geschrieben
// auf die eigene Platte, und erst die geprüfte Kopie kommt daneben.
func (l *reparaturLauf) kopieren(ctx context.Context, pfad string, bericht repair.Report, fehler []repair.Fault) (string, error) {
	ordner, err := l.arbeitsplatz(kern.DateiGroesse(pfad))
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(ordner)
	l.anz.Schritt(2, 3, "Reparieren")
	lokal := filepath.Join(ordner, "repariert"+strings.ToLower(filepath.Ext(pfad)))
	if err := repair.Repair(ctx, reparaturWerkzeuge(l.e), bericht, fehler, pfad, lokal, func(a float64) { l.anz.Stand(kern.Stand{Anteil: a}) }); err != nil {
		return "", err
	}
	l.anz.SchrittFertig("geprueft")
	l.anz.Schritt(3, 3, "Ablegen")
	return l.ablegen(ctx, pfad, filepath.Base(pfad), lokal, nil)
}

// neuUmwandeln entfernt doppelte Bilder: dasselbe Umwandeln wie sonst, mit
// denselben Einstellungen (Auto-CQ, Grafikkarte, Format, Ton), nur auf jeden
// Fall und neben das Original.
func (l *reparaturLauf) neuUmwandeln(ctx context.Context, pfad string) (string, error) {
	if l.freigeben == nil {
		freigeben, err := sperreFuerLauf(ctx, l.e, l.anz, false)
		if err != nil {
			return "", err
		}
		l.freigeben = freigeben
	}
	info, err := kern.KopfdatenLesen(l.e.FFprobePfad, pfad)
	if err != nil {
		return "", err
	}
	ordner, err := l.arbeitsplatz(2 * info.GroesseBytes)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(ordner)
	l.anz.Schritt(kern.SchrittHolen, kern.SchritteGesamt, "Datei holen")
	lokal := filepath.Join(ordner, filepath.Base(pfad))
	if err := Kopieren(ctx, pfad, lokal, l.anz.Stand); err != nil {
		return "", err
	}
	info, _, err = quelleReparieren(ctx, l.anz, l.e, lokal, ordner, info, true)
	if err != nil {
		return "", err
	}
	if !info.Dopplung.Gesetzt() {
		return "", errors.New("die doppelten Bilder lassen sich nicht sicher erkennen")
	}
	k := kern.KandidatErzwingen(info)
	if !k.Lohnt() {
		return "", errors.New(string(k.Grund))
	}
	ergebnis, err := kern.Verarbeiten(ctx, kern.Auftrag{
		Quelle: lokal, Arbeitsplatz: ordner, Kandidat: k,
		Einstellungen: kern.Vorbereiten(k, l.e, lokal, l.anz), Melder: l.anz, OhneUmpacken: true,
	})
	if err != nil {
		return "", err
	}
	if ergebnis.Ausgang != kern.Umgewandelt {
		return "", errors.New(ergebnis.Grund)
	}
	l.anz.Schritt(kern.SchrittAblegen, kern.SchritteGesamt, "Ergebnis ablegen")
	var beilagen []kern.Beilage
	if kern.IstMP4(ergebnis.Datei) {
		if beilagen, err = kern.BeilagenSchreiben(ctx, lokal, ordner, info, l.e); err != nil {
			return "", err
		}
	}
	// Steht das Bildformat im Namen, soll es das neue sein.
	name := kern.RohName(pfad)
	if ohne := kennungenEntfernen(name); ohne != name {
		name = ohne + umpackSuffix(l.e.Codec)
	}
	return l.ablegen(ctx, pfad, name+filepath.Ext(ergebnis.Datei), ergebnis.Datei, beilagen)
}

// ablegen bringt die reparierte Datei neben das Original, mit dessen Datum.
// name ist ihr Name ohne das Wort "repariert". Mit ersetzen tauschen die
// beiden den Platz, aber erst, wenn die neue da ist.
func (l *reparaturLauf) ablegen(ctx context.Context, pfad, name, lokal string, beilagen []kern.Beilage) (string, error) {
	ziel := freierPfad(filepath.Join(filepath.Dir(pfad), repair.Name(name, l.wort)))
	if err := beilagenAblegen(ctx, beilagen, ziel); err != nil {
		return "", err
	}
	if err := Kopieren(ctx, lokal, ziel, l.anz.Stand); err != nil {
		return "", err
	}
	if soll, da := kern.DateiGroesse(lokal), kern.DateiGroesse(ziel); soll != da {
		os.Remove(ziel)
		return "", fmt.Errorf("am Ziel kamen %d statt %d Bytes an - verworfen", da, soll)
	}
	if err := datumUebernehmen(pfad, ziel); err != nil {
		l.anz.Zeile("  Datum des Originals nicht uebernommen: %v", err)
	}
	if !l.ersetzen {
		return ziel, nil
	}
	original := freierPfad(OriginalPfadFuer(pfad, l.e))
	if err := Verschieben(pfad, original); err != nil {
		l.anz.Zeile("  Das Original blieb an seinem Platz: %v", err)
		return ziel, nil
	}
	platz := filepath.Join(filepath.Dir(pfad), name)
	if _, err := os.Stat(platz); err == nil || !errors.Is(err, os.ErrNotExist) {
		l.anz.Zeile("  %s gibt es schon, die reparierte Datei behaelt ihren Namen.", filepath.Base(platz))
		return ziel, nil
	}
	if err := os.Rename(ziel, platz); err != nil {
		l.anz.Zeile("  Umbenennen ging nicht: %v", err)
		return ziel, nil
	}
	l.anz.Zeile("  Original:  %s", original)
	return platz, nil
}

// errSchonRepariert: Ein zweiter Lauf über denselben Ordner soll nicht noch
// einmal dasselbe daneben legen.
var errSchonRepariert = errors.New("liegt schon repariert daneben")

// schonRepariert sagt, ob neben pfad eine reparierte Datei liegt.
func schonRepariert(pfad, wort string) bool {
	_, err := os.Stat(filepath.Join(filepath.Dir(pfad), repair.Name(filepath.Base(pfad), wort)))
	return err == nil
}

// freierPfad hängt " 2", " 3" ... an, bis es die Datei noch nicht gibt.
func freierPfad(pfad string) string {
	endung := filepath.Ext(pfad)
	stamm := strings.TrimSuffix(pfad, endung)
	for n := 2; ; n++ {
		if _, err := os.Lstat(pfad); errors.Is(err, os.ErrNotExist) || n > 9999 {
			return pfad
		}
		pfad = fmt.Sprintf("%s %d%s", stamm, n, endung)
	}
}

// reparaturResteEntfernen räumt Arbeitsordner weg, die ein Absturz liegen
// liess. Eine Sperre gibt es beim Kopieren nicht, darum zählt das Alter.
func reparaturResteEntfernen(ordner string, jetzt time.Time) {
	eintraege, err := os.ReadDir(ordner)
	if err != nil {
		return
	}
	for _, eintrag := range eintraege {
		info, err := eintrag.Info()
		if err == nil && eintrag.IsDir() && strings.HasPrefix(eintrag.Name(), reparaturVorsilbe) && jetzt.Sub(info.ModTime()) > 48*time.Hour {
			_ = os.RemoveAll(filepath.Join(ordner, eintrag.Name())) // beim nächsten Mal noch einmal
		}
	}
}

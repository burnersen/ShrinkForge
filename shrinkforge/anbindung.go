// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Die Anbindung der Oberfläche (Paket oberflaeche) an das Programm: hier und
// nur hier trifft die Seite auf INI, Suche und Prüfung. Umgewandelt wird nie
// in diesem Prozess, sondern in einem eigenen Lauf "shrinkforge -json ..."
// (LaufBefehl), genau wie im Terminal.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
	"github.com/burnersen/ShrinkForge/shrinkforge/oberflaeche"
)

// hoechstensPruefen begrenzt eine Prüfung: mehr Zeilen liest niemand, und
// jede kostet einen ffprobe-Aufruf.
const hoechstensPruefen = 2000

type programmAnbindung struct {
	iniPfad string

	werkzeugMu      sync.Mutex
	werkzeugKennung string // Pfad, Größe und Zeit des geprüften ffmpeg
	werkzeugFehlt   []string
	werkzeugFassung string
	werkzeugAlt     bool // von ShrinkForge geladen und überholt (werkzeuge_alt.go)
}

var _ oberflaeche.Anbindung = (*programmAnbindung)(nil)

func (p *programmAnbindung) Version() string { return appVersion }

func (p *programmAnbindung) IstVideo(name string) bool { return istVideodatei(name) }

// einstellungen liest die INI (und legt sie an, wenn sie fehlt).
func (p *programmAnbindung) einstellungen() (kern.Einstellungen, error) {
	e, _, err := EinstellungenLaden(p.iniPfad)
	return e, err
}

// Felder zeigt die Werte, wie sie in der INI stehen (nicht wie das Programm
// sie nach pruefeGrenzen rechnet): die Seite schreibt sie so auch zurück.
func (p *programmAnbindung) Felder() ([]oberflaeche.Feld, error) {
	if _, err := p.einstellungen(); err != nil {
		return nil, err
	}
	inhalt, err := os.ReadFile(p.iniPfad)
	if err != nil {
		return nil, fmt.Errorf("INI nicht lesbar: %w", err)
	}
	e := standardWerte()
	if _, err := iniWerteLesen(string(inhalt), &e); err != nil {
		return nil, err
	}
	standard := standardWerte()
	var felder []oberflaeche.Feld
	for _, z := range iniAufbau() {
		felder = append(felder, oberflaeche.Feld{
			Schluessel: z.schluessel,
			Wert:       z.wert(e),
			Standard:   z.wert(standard),
			Erklaerung: strings.ReplaceAll(z.erklaerung, "\n# ", "\n"),
		})
	}
	return felder, nil
}

// FelderSetzen prüft erst alle Werte und schreibt dann. Ein falscher Wert
// ändert gar nichts.
func (p *programmAnbindung) FelderSetzen(werte map[string]string) error {
	if _, err := p.einstellungen(); err != nil {
		return err
	}
	bekannt := bekannteSchluessel()
	probe := standardWerte()
	schluessel := make([]string, 0, len(werte))
	for k, wert := range werte {
		if !bekannt[k] {
			return fmt.Errorf("unbekannte Einstellung %q", k)
		}
		if strings.ContainsAny(wert, "\r\n") {
			return fmt.Errorf("%s: nur eine Zeile erlaubt", k)
		}
		if err := wertUebernehmen(&probe, k, strings.TrimSpace(wert)); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
		schluessel = append(schluessel, k)
	}
	sort.Strings(schluessel)
	for _, k := range schluessel {
		if err := IniWertSetzen(p.iniPfad, k, strings.TrimSpace(werte[k])); err != nil {
			return err
		}
	}
	_, err := p.einstellungen() // räumt auf wie beim Start
	return err
}

// VideosIn sucht wie der Lauf (VideoDateienSuchen).
func (p *programmAnbindung) VideosIn(ctx context.Context, pfad string) ([]string, error) {
	e, err := p.einstellungen()
	if err != nil {
		return nil, err
	}
	return VideoDateienSuchen([]string{pfad}, e)
}

// Pruefen sagt für jedes Video, was ein Lauf mit ihm täte: dieselbe Suche
// und dieselbe Prüfung wie der Lauf und "-bericht".
func (p *programmAnbindung) Pruefen(ctx context.Context, pfade []string) ([]oberflaeche.Pruefung, error) {
	e, err := p.einstellungen()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(e.FFprobePfad); err != nil {
		return nil, fmt.Errorf("ffprobe fehlt (%s) - erst die Werkzeuge einrichten", e.FFprobePfad)
	}
	dateien, err := VideoDateienSuchen(pfade, e)
	if err != nil {
		return nil, err
	}
	if len(dateien) > hoechstensPruefen {
		dateien = dateien[:hoechstensPruefen]
	}
	liste := make([]oberflaeche.Pruefung, 0, len(dateien))
	for _, pfad := range dateien {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		liste = append(liste, pruefungFuer(ctx, pfad, e))
	}
	return liste, nil
}

func pruefungFuer(ctx context.Context, pfad string, e kern.Einstellungen) oberflaeche.Pruefung {
	pr := oberflaeche.Pruefung{Pfad: pfad, Name: filepath.Base(pfad)}
	if info, err := os.Stat(pfad); err == nil {
		pr.Bytes = info.Size()
	}
	if VorhandenesErgebnis(pfad, e) != "" {
		pr.Grund = string(kern.ErgebnisDa)
		return pr
	}
	k := KandidatPruefen(pfad, e)
	pr.Codec, pr.Hoehe = k.Info.VideoCodec, k.Info.Hoehe
	switch {
	case k.Fehler != nil:
		pr.Grund = k.Fehler.Error()
	case k.Lohnt():
		pr.Umwandeln, pr.SparMB = true, k.SparSchaetzungMB
		// Ränder (seit 1.4.0): dieselbe Suche wie beim Umwandeln, rund 2 s.
		if e.RaenderAbschneiden {
			if z, _ := kern.RaenderFinden(ctx, e.FFmpegPfad, k.Info); z.Gesetzt() {
				pr.Raender = fmt.Sprintf("%dx%d, %s", z.Breite, z.Hoehe, z.Beschreibung(k.Info.Breite, k.Info.Hoehe))
			}
		}
	case k.NurUmpacken() && !k.LiegtRichtig:
		pr.Umpacken, pr.Grund = true, string(k.Grund)
	default:
		pr.Grund = string(k.Grund)
	}
	return pr
}

// LaufBefehl startet dieses Programm noch einmal, mit -json. "--" trennt die
// Pfade ab, damit auch ein Name mit "-" am Anfang ein Pfad bleibt.
func (p *programmAnbindung) LaufBefehl(pfade []string, automatik bool) (*exec.Cmd, error) {
	programm, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("eigener Programmpfad nicht ermittelbar: %w", err)
	}
	args := []string{"-json", "-ini", p.iniPfad}
	if automatik {
		e, err := p.einstellungen()
		if err != nil {
			return nil, err
		}
		if len(e.QuellOrdner) == 0 {
			return nil, errors.New("es ist noch kein Automatik-Ordner eingetragen")
		}
		args = append(args, "-automatik")
	} else {
		if len(pfade) == 0 {
			return nil, errors.New("nichts ausgewählt")
		}
		args = append(append(args, "--"), pfade...)
	}
	return exec.Command(programm, args...), nil
}

// Protokoll ist das Ende der jüngsten Tagesdatei.
func (p *programmAnbindung) Protokoll(zeilen int) (string, error) {
	e, err := p.einstellungen()
	if err != nil {
		return "", err
	}
	ordner := ProtokollOrdner(e)
	eintraege, err := os.ReadDir(ordner)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	juengste := ""
	for _, eintrag := range eintraege {
		if protokollName.MatchString(eintrag.Name()) && eintrag.Name() > juengste {
			juengste = eintrag.Name()
		}
	}
	if juengste == "" {
		return "", nil
	}
	inhalt, err := os.ReadFile(filepath.Join(ordner, juengste))
	if err != nil {
		return "", err
	}
	return letzteZeilen(string(inhalt), zeilen), nil
}

func letzteZeilen(text string, anzahl int) string {
	zeilen := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(zeilen) > anzahl {
		zeilen = zeilen[len(zeilen)-anzahl:]
	}
	return strings.Join(zeilen, "\n")
}

func (p *programmAnbindung) Zeitplan() (bool, error) { return zeitplanAn() }

func (p *programmAnbindung) ZeitplanSchalten(an bool) error {
	e, err := p.einstellungen()
	if err != nil {
		return err
	}
	return ZeitplanSchalten(an, p.iniPfad, e)
}

// Werkzeuge prüft ffmpeg nur neu, wenn sich die Datei geändert hat: die
// Seite fragt oft, und jede Prüfung startet ffmpeg zweimal.
func (p *programmAnbindung) Werkzeuge() oberflaeche.Werkzeugstand {
	stand := oberflaeche.Werkzeugstand{Ladbar: werkzeugeLadbar, Fassung: ffmpegFassung}
	if werkzeugeLadbar {
		stand.Geprueft = ffmpegPaket.Fassung
	}
	e, err := p.einstellungen()
	if err != nil {
		stand.Hinweis = err.Error()
		return stand
	}
	stand.Ordner = filepath.Dir(e.FFmpegPfad)
	ffmpeg, err1 := os.Stat(e.FFmpegPfad)
	_, err2 := os.Stat(e.FFprobePfad)
	if err1 != nil || err2 != nil {
		stand.Hinweis = "ffmpeg und ffprobe fehlen"
		return stand
	}
	kennung := fmt.Sprintf("%s|%d|%d", e.FFmpegPfad, ffmpeg.Size(), ffmpeg.ModTime().UnixNano())
	p.werkzeugMu.Lock()
	defer p.werkzeugMu.Unlock()
	if kennung != p.werkzeugKennung {
		fehlt, err := fehlendeBausteine(e.FFmpegPfad)
		if err != nil {
			stand.Hinweis = err.Error()
			return stand
		}
		p.werkzeugKennung, p.werkzeugFehlt = kennung, fehlt
		p.werkzeugFassung = ffmpegFassungLesen(e.FFmpegPfad)
		p.werkzeugAlt = werkzeugeVeraltet(werkzeugOrdner(p.iniPfad), e)
	}
	if p.werkzeugFassung != "" {
		stand.Fassung = p.werkzeugFassung
	}
	stand.Abweichend = werkzeugeLadbar && p.werkzeugFassung != geprueftFassung
	stand.Veraltet = p.werkzeugAlt && !schonAbgeloest(werkzeugOrdner(p.iniPfad))
	if len(p.werkzeugFehlt) > 0 {
		stand.Hinweis = "diesem ffmpeg fehlt: " + strings.Join(p.werkzeugFehlt, ", ")
		return stand
	}
	stand.Bereit = true
	return stand
}

// WerkzeugeLaden holt ffmpeg und ffprobe (werkzeuge.go) und trägt sie in die
// INI ein.
func (p *programmAnbindung) WerkzeugeLaden(ctx context.Context, melde func(anteil float64)) error {
	if !werkzeugeLadbar {
		return errors.New("für dieses System hat ShrinkForge kein geprüftes ffmpeg-Paket")
	}
	if _, err := p.einstellungen(); err != nil {
		return err
	}
	ordner := werkzeugOrdner(p.iniPfad)
	ctx, fertig := context.WithTimeout(ctx, time.Hour)
	defer fertig()
	ffmpeg, ffprobe, err := WerkzeugeHolen(ctx, ordner, ffmpegPaket, melde)
	if err != nil {
		return err
	}
	if err := IniWertSetzen(p.iniPfad, "ffmpegPfad", ffmpeg); err != nil {
		return err
	}
	if err := IniWertSetzen(p.iniPfad, "ffprobePfad", ffprobe); err != nil {
		return err
	}
	return abgeloestMerken(ordner)
}

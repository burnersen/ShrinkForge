// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Die Anbindung der Oberfläche, Teil 1.2.0: Gerät, Gesamtbilanz, Profile,
// Herunterfahren, DaVinci und der Untertitel-Reiniger.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/burnersen/ShrinkForge/shrinkforge/davinci"
	"github.com/burnersen/ShrinkForge/shrinkforge/oberflaeche"
)

func (p *programmAnbindung) System() oberflaeche.Systemstand {
	return oberflaeche.Systemstand{Karte: karteText(), Kerne: runtime.NumCPU(), System: runtime.GOOS + "/" + runtime.GOARCH}
}

func (p *programmAnbindung) Bilanz() (oberflaeche.Bilanz, error) {
	e, err := p.einstellungen()
	if err != nil {
		return oberflaeche.Bilanz{}, err
	}
	z, err := ZustandLaden(StandardZustandPfad(e))
	if z == nil {
		return oberflaeche.Bilanz{}, err
	}
	return oberflaeche.Bilanz{GespartBytes: z.GesamtGespartBytes, Sekunden: z.GesamtRechenSek, Dateien: z.GesamtDateien}, nil
}

func (p *programmAnbindung) BilanzZuruecksetzen() error {
	e, err := p.einstellungen()
	if err != nil {
		return err
	}
	z, err := ZustandLaden(StandardZustandPfad(e))
	if z == nil {
		return err
	}
	z.BilanzZuruecksetzen()
	return z.Speichern()
}

func (p *programmAnbindung) Profile() (oberflaeche.Profile, error) {
	d, err := profileLesen(p.iniPfad)
	return oberflaeche.Profile{Namen: d.namen(), Automatik: d.Automatik}, err
}

func (p *programmAnbindung) ProfilAendern(aktion, name string) error {
	d, err := profileLesen(p.iniPfad)
	if err != nil {
		return err
	}
	if aktion == "automatik" && name == "" {
		d.Automatik = ""
		return profileSchreiben(p.iniPfad, d)
	}
	if name, err = profilNamePruefen(name); err != nil {
		return err
	}
	switch aktion {
	case "speichern":
		werte, err := profilAusIni(p.iniPfad)
		if err != nil {
			return err
		}
		d.Profile[name] = werte
	case "anwenden":
		werte, ok := d.Profile[name]
		if !ok {
			return fmt.Errorf("Profil %q gibt es nicht", name)
		}
		bekannt := bekannteSchluessel()
		setzen := map[string]string{}
		for k, v := range werte {
			if bekannt[k] && !ohneProfil[k] {
				setzen[k] = v
			}
		}
		return p.FelderSetzen(setzen)
	case "loeschen":
		delete(d.Profile, name)
		if d.Automatik == name {
			d.Automatik = ""
		}
	case "automatik":
		if _, ok := d.Profile[name]; !ok {
			return fmt.Errorf("Profil %q gibt es nicht", name)
		}
		d.Automatik = name
	default:
		return fmt.Errorf("unbekannte Aktion %q", aktion)
	}
	return profileSchreiben(p.iniPfad, d)
}

func (p *programmAnbindung) Herunterfahren() error {
	b, err := herunterfahrenBefehl()
	if err != nil {
		return err
	}
	ohneFenster(b)
	if aus, err := b.CombinedOutput(); err != nil {
		return fmt.Errorf("Herunterfahren ging nicht: %v %s", err, strings.TrimSpace(string(aus)))
	}
	return nil
}

func (p *programmAnbindung) Spuren(ctx context.Context, pfad string) (davinci.Datei, error) {
	e, err := p.einstellungen()
	if err != nil {
		return davinci.Datei{}, err
	}
	return davinci.Lesen(ctx, davinciWerkzeuge(e), pfad)
}

// DavinciBefehl startet "shrinkforge -json -davinci ART", die Wahl der
// Spuren als JSON-Datei, die der Lauf liest und löscht.
func (p *programmAnbindung) DavinciBefehl(art string, pfade []string, wahl map[string]davinci.Wahl) (*exec.Cmd, error) {
	if len(pfade) == 0 {
		return nil, errors.New("keine Videos ausgewählt")
	}
	programm, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("eigener Programmpfad nicht ermittelbar: %w", err)
	}
	args := []string{"-json", "-ini", p.iniPfad, "-davinci", art}
	if (art == "zerlegen" || art == "split") && len(wahl) > 0 {
		inhalt, err := json.Marshal(wahl)
		if err != nil {
			return nil, err
		}
		f, err := os.CreateTemp("", "shrinkforge-wahl-*.json")
		if err != nil {
			return nil, err
		}
		_, schreib := f.Write(inhalt)
		if err := errors.Join(schreib, f.Close()); err != nil {
			_ = os.Remove(f.Name())
			return nil, err
		}
		args = append(args, "-wahl", f.Name())
	}
	args = append(append(args, "--"), pfade...)
	return exec.Command(programm, args...), nil
}

func (p *programmAnbindung) Reiniger() string { return reinigerText(p.iniPfad) }

func (p *programmAnbindung) ReinigerSetzen(text string) error {
	if len(text) > 64<<10 {
		return errors.New("die Liste ist zu lang")
	}
	if strings.TrimSpace(text) == "" {
		// Leer: zurück zur Standardliste (wer keine will, schreibt nur "# keine").
		if err := os.Remove(reinigerPfad(p.iniPfad)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if err := os.MkdirAll(filepath.Dir(reinigerPfad(p.iniPfad)), 0o755); err != nil {
		return err
	}
	return dateiErsetzen(reinigerPfad(p.iniPfad), text)
}

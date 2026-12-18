// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Profile (seit 1.2.0, wie in NVENCForgeGUI): die Einstellungen unter einem
// Namen, mit einem Klick wieder da. Ein Profil hält alle Werte der INI
// ausser denen, die zu diesem Rechner gehören (ohneProfil). Eins davon kann
// für die Automatik gelten: Dann rechnet sie damit, die INI bleibt, wie sie
// ist. Alles steht in profile.json neben der INI.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// ohneProfil: diese Werte gehören zum Rechner, nicht zum Geschmack.
var ohneProfil = map[string]bool{"quellOrdner": true, "ffmpegPfad": true, "ffprobePfad": true, "arbeitsOrdner": true}

// profilDatei ist der Inhalt von profile.json.
type profilDatei struct {
	Automatik string                       `json:"automatik,omitempty"`
	Profile   map[string]map[string]string `json:"profile"`
}

func profilPfad(iniPfad string) string {
	return filepath.Join(filepath.Dir(iniPfad), "profile.json")
}

func profileLesen(iniPfad string) (profilDatei, error) {
	p := profilDatei{Profile: map[string]map[string]string{}}
	inhalt, err := os.ReadFile(profilPfad(iniPfad))
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(inhalt, &p); err != nil {
		return p, fmt.Errorf("profile.json kaputt: %w", err)
	}
	if p.Profile == nil {
		p.Profile = map[string]map[string]string{}
	}
	return p, nil
}

func profileSchreiben(iniPfad string, p profilDatei) error {
	inhalt, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return dateiErsetzen(profilPfad(iniPfad), string(inhalt)+"\n")
}

// profilNamePruefen: ein Name, den man lesen kann.
func profilNamePruefen(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 60 || strings.ContainsAny(name, "\r\n\t") {
		return "", errors.New("Name fehlt oder ist zu lang (höchstens 60 Zeichen)")
	}
	return name, nil
}

// profilNamen sind alle Profile, sortiert.
func (p profilDatei) namen() []string {
	namen := make([]string, 0, len(p.Profile))
	for n := range p.Profile {
		namen = append(namen, n)
	}
	sort.Strings(namen)
	return namen
}

// profilAusIni nimmt die Werte der INI, wie sie dort stehen.
func profilAusIni(iniPfad string) (map[string]string, error) {
	inhalt, err := os.ReadFile(iniPfad)
	if err != nil {
		return nil, fmt.Errorf("INI nicht lesbar: %w", err)
	}
	e := standardWerte()
	if _, err := iniWerteLesen(string(inhalt), &e); err != nil {
		return nil, err
	}
	werte := map[string]string{}
	for _, z := range iniAufbau() {
		if !ohneProfil[z.schluessel] {
			werte[z.schluessel] = z.wert(e)
		}
	}
	return werte, nil
}

// automatikProfilAnwenden: gilt ein Profil für die Automatik, rechnet sie
// mit dessen Werten auf der Grundlage der INI. name ist leer, wenn keins gilt.
func automatikProfilAnwenden(iniPfad string, e kern.Einstellungen) (kern.Einstellungen, string, error) {
	p, err := profileLesen(iniPfad)
	if err != nil || p.Automatik == "" {
		return e, "", err
	}
	werte, ok := p.Profile[p.Automatik]
	if !ok {
		return e, "", fmt.Errorf("Profil %q für die Automatik gibt es nicht mehr", p.Automatik)
	}
	inhalt, err := os.ReadFile(iniPfad)
	if err != nil {
		return e, "", err
	}
	neu := standardWerte()
	if _, err := iniWerteLesen(string(inhalt), &neu); err != nil {
		return e, "", err
	}
	bekannt := bekannteSchluessel()
	for k, v := range werte {
		if ohneProfil[k] || !bekannt[k] {
			continue // ein Profil einer älteren oder neueren Fassung
		}
		if err := wertUebernehmen(&neu, k, v); err != nil {
			return e, "", fmt.Errorf("Profil %q, %s: %w", p.Automatik, k, err)
		}
	}
	pruefeGrenzen(&neu)
	return neu, p.Automatik, nil
}

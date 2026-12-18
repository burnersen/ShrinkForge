// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Start der Oberfläche (seit 1.0.0): "shrinkforge -oberflaeche", unter
// Windows auch ein Doppelklick. Die Adresse steht fest in oberflaeche.json
// neben der INI (Port ab 47850, Schlüssel), "shrinkforge -adresse" nennt
// sie, "shrinkforge -adresse neu" gibt ihr einen neuen Schlüssel. Läuft die
// Oberfläche schon, öffnet ein zweiter Start nur die Seite.

import (
	"context"
	"fmt"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/burnersen/ShrinkForge/shrinkforge/oberflaeche"
)

func adressPfad(iniPfad string) string {
	return filepath.Join(filepath.Dir(iniPfad), "oberflaeche.json")
}

// adresseZeigen nennt die Adresse; mit neu bekommt sie einen neuen
// Schlüssel (eine laufende Oberfläche merkt das erst nach einem Neustart).
func adresseZeigen(iniPfad string, neu bool) error {
	pfad := adressPfad(iniPfad)
	a, err := oberflaeche.AdresseLaden(pfad)
	if err != nil {
		return err
	}
	if neu {
		a.Schluessel = oberflaeche.NeuerSchluessel()
		if err := oberflaeche.AdresseSpeichern(pfad, a); err != nil {
			return err
		}
		fmt.Println("\nNeuer Schluessel. Eine laufende Oberflaeche bitte beenden und neu starten.")
	}
	fmt.Printf("\nAdresse der Oberflaeche:\n  %s\n\nGespeichert in %s\n", a.URL(), pfad)
	return nil
}

// oberflaecheStarten lauscht, bis die Seite "Beenden" sagt oder das
// Programm ein Signal bekommt, und öffnet die Seite einmal im Browser.
// vorgemerkt (seit 1.1.0): auf exe oder Symbol gezogene Dateien und
// Ordner; die Seite nimmt sie in "Ausgewählt" auf, auch eine schon laufende.
func oberflaecheStarten(iniPfad string, vorgemerkt []string, browser bool) error {
	if _, _, err := EinstellungenLaden(iniPfad); err != nil {
		return err
	}
	// Den eigenen Pfad merken, bevor ein Update die Datei tauscht (update.go).
	if _, err := eigeneDatei(); err != nil {
		return err
	}
	pfad := adressPfad(iniPfad)
	a, err := oberflaeche.AdresseLaden(pfad)
	if err != nil {
		return err
	}
	if len(vorgemerkt) > 0 {
		absolut := make([]string, 0, len(vorgemerkt))
		for _, p := range vorgemerkt {
			if voll, err := filepath.Abs(p); err == nil {
				absolut = append(absolut, voll)
			}
		}
		if err := oberflaeche.Vormerken(oberflaeche.VormerkPfad(pfad), absolut); err != nil {
			return err
		}
	}
	if oberflaeche.LaeuftDort(a) {
		fmt.Printf("\nDie Oberflaeche laeuft schon: %s\n", a.URL())
		if err := seiteOeffnen(a.URL(), a.AlsApp()); err != nil {
			fmt.Printf("Browser nicht startbar (%v) - die Adresse oben im Browser oeffnen.\n", err)
		}
		return nil
	}
	if !oberflaeche.PortFrei(a.Port) {
		// Ein anderes Programm hat den Port genommen: ein neuer, fest wie der alte.
		alt := a.Port
		if a.Port, err = oberflaeche.FreierPort(oberflaeche.StandardPort); err != nil {
			return err
		}
		if err := oberflaeche.AdresseSpeichern(pfad, a); err != nil {
			return err
		}
		fmt.Printf("\nPort %d ist belegt, die Oberflaeche nimmt ab jetzt %d.\n", alt, a.Port)
	}

	ctx, aufhoeren := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer aufhoeren()
	server := oberflaeche.NeuerServer(&programmAnbindung{iniPfad: iniPfad}, a, pfad, aufhoeren)
	geoeffnet := false
	return server.Laufen(ctx, func(a oberflaeche.Adresse) {
		fmt.Printf("\nOberflaeche: %s\n(Beenden: Knopf auf der Seite oder Strg+C)\n", a.URL())
		if !geoeffnet && browser {
			geoeffnet = true
			if err := seiteOeffnen(a.URL(), a.AlsApp()); err != nil {
				fmt.Printf("Browser nicht startbar (%v) - die Adresse oben im Browser oeffnen.\n", err)
			}
		}
	})
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// ShrinkForge — wandelt Videos aus einem Cloud-Ordner nach H.265 oder AV1 um.
//
// Aufrufe:
//   shrinkforge DATEI|ORDNER ...    verarbeitet genau das Uebergebene
//   shrinkforge -automatik          arbeitet die Ordner aus der INI ab
//   shrinkforge -bericht [PFAD...]  zeigt nur, was zu tun waere
//   shrinkforge -analyse DATEI ...  misst Auto-CQ, ohne umzuwandeln
//   shrinkforge -starter            legt die Symbole auf dem Schreibtisch an
//   shrinkforge -zeitplan an|aus    alle 30 Minuten die Automatik im Hintergrund
//   shrinkforge -protokoll          zeigt das Protokoll laufend an
//   shrinkforge -container mkv|mp4|umschalten  Behaelter der Ergebnisse
//   shrinkforge -codec hevc|av1|umschalten     Bildformat der Ergebnisse
//   shrinkforge -ausgabe            fragt Bildformat und Behaelter ab
//   shrinkforge -av1nachhevc        AV1 im aktuellen Ordner nach H.265 (Befehl av1nachhevc)
//   shrinkforge -mkv2mp4            alle MKV im aktuellen Ordner nach MP4 (Befehl mkv2mp4)
//   shrinkforge -hilfe              erklaert die Aufrufe

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

const appVersion = "1.6.1"

// stillerLauf: der Zeitplan; er zeigt nie ein Meldungsfenster.
var stillerLauf bool

// keineKonsole: niemand liest die Ausgabe (Windows: Doppelklick, Draufziehen).
var keineKonsole bool

func main() {
	// Windows: ohne Konsole (Doppelklick, Zeitplan) zeigt ein Fehler ein
	// Meldungsfenster (system_windows.go).
	keineKonsole = konsoleVorbereiten()
	err := starten()

	var hinweis Hinweis
	switch {
	case err == nil:
	case errors.As(err, &hinweis):
		fmt.Printf("\nHINWEIS: %v\n", hinweis)
		if keineKonsole && !jsonModus && !stillerLauf {
			fehlerFenster("ShrinkForge", hinweis.Error())
		}
	default:
		fmt.Fprintf(os.Stderr, "\nFEHLER: %v\n", err)
		if keineKonsole && !jsonModus && !stillerLauf {
			fehlerFenster("ShrinkForge", err.Error())
		}
		os.Exit(1)
	}
}

func starten() error {
	automatik := flag.Bool("automatik", false, "die Ordner aus der INI abarbeiten")
	bericht := flag.Bool("bericht", false, "nur zeigen, was zu tun waere; nichts veraendern")
	analyse := flag.Bool("analyse", false, "Auto-CQ an den Dateien messen, aber nicht umwandeln")
	starter := flag.Bool("starter", false, "Symbole auf dem Schreibtisch anlegen")
	hintergrund := flag.Bool("hintergrund", false, "mit -automatik: ohne Fenster, fuer den Zeitplan")
	zeitplan := flag.String("zeitplan", "", "an oder aus: alle 30 Minuten die Automatik-Ordner abarbeiten")
	protokollZeigen := flag.Bool("protokoll", false, "das Protokoll laufend ansehen")
	container := flag.String("container", "", "mkv, mp4 oder umschalten: Behaelter der Ergebnisse festlegen")
	mkv2mp4 := flag.Bool("mkv2mp4", false, "alle MKV im aktuellen Ordner verlustfrei nach MP4 umpacken")
	codec := flag.String("codec", "", "hevc, av1 oder umschalten: Bildformat der Ergebnisse festlegen")
	ausgabe := flag.Bool("ausgabe", false, "Bildformat und Behaelter abfragen und festlegen")
	av1NachHEVC := flag.Bool("av1nachhevc", false, "alle AV1-Videos im aktuellen Ordner nach H.265 umwandeln")
	davinciArt := flag.String("davinci", "", "zerlegen oder zusammen: Videos fuer DaVinci Resolve auseinandernehmen oder wieder zusammenfuegen; split oder join: dasselbe verlustfrei 1:1")
	davinciWahl := flag.String("wahl", "", "mit -davinci zerlegen/split oder -reparieren: JSON-Datei mit der Auswahl (von der Oberflaeche)")
	reparieren := flag.Bool("reparieren", false, "Videos auf Fehler pruefen und verlustfrei reparieren, neben das Original; mit -bericht nur pruefen")
	ersetzen := flag.Bool("ersetzen", false, "mit -reparieren: das Original in den originals-Ordner, die reparierte Datei an seinen Platz")
	hilfe := flag.Bool("hilfe", false, "Erklaerung der Aufrufe")
	flag.BoolVar(&jsonModus, "json", false, "Ereignisse fuer die Oberflaeche ausgeben, Stopp ueber die Eingabe")
	iniPfad := flag.String("ini", standardINIPfad(), "Pfad zur Einstellungsdatei")
	oberflaecheZeigen := flag.Bool("oberflaeche", false, "die Weboberflaeche starten und im Browser oeffnen")
	adresse := flag.Bool("adresse", false, "die Adresse der Oberflaeche zeigen (\"-adresse neu\": neuer Schluessel)")
	version := flag.Bool("version", false, "nur die Fassung nennen")
	nach := flag.Int("nach", 0, "mit -oberflaeche: erst warten, bis dieser Prozess endet (nach einem Update)")
	flag.Parse()

	if *version {
		fmt.Printf("ShrinkForge %s\n", appVersion)
		return nil
	}

	stillerLauf = *hintergrund
	if *hilfe {
		hilfeAusgeben()
		return nil
	}
	if *hintergrund && !*automatik {
		return Hinweis("-hintergrund gibt es nur zusammen mit -automatik (so startet ihn der Zeitplan)")
	}

	kopfAusgeben()

	// Die Oberfläche (seit 1.0.0); unter Windows auch ohne jedes Argument,
	// also beim Doppelklick.
	if *adresse {
		return adresseZeigen(*iniPfad, flag.Arg(0) == "neu")
	}
	// Unter Windows ohne Konsole mit Dateien: auf die exe gezogen (seit 1.1.0).
	gezogen := runtime.GOOS == "windows" && keineKonsole && flag.NFlag() == 0
	if *oberflaecheZeigen || (runtime.GOOS == "windows" && len(os.Args) == 1) || gezogen {
		if *nach > 0 {
			if err := nachAltemWarten(*nach); err != nil {
				return err
			}
			return oberflaecheStarten(*iniPfad, nil, false)
		}
		return oberflaecheStarten(*iniPfad, langeArgumente(flag.Args()), true)
	}

	e, iniHinweise, err := EinstellungenLaden(*iniPfad)
	if err != nil {
		return err
	}
	fmt.Printf("Einstellungen: %s\n", *iniPfad)
	for _, hinweis := range iniHinweise {
		fmt.Printf("  %s\n", hinweis)
	}
	if *automatik || *hintergrund {
		var profil string
		if e, profil, err = automatikProfilAnwenden(*iniPfad, e); err != nil {
			return err
		}
		if profil != "" {
			fmt.Printf("Profil der Automatik: %s\n", profil)
		}
	}

	// Starter, Behälter und Protokoll brauchen kein ffmpeg — das darf auch
	// gehen, bevor alles Weitere eingerichtet ist.
	if *starter {
		return StarterAnlegen()
	}
	if *container != "" {
		return ContainerSchalten(*iniPfad, e, *container)
	}
	if *codec != "" {
		return CodecSchalten(*iniPfad, e, *codec)
	}
	if *ausgabe {
		if !eingabeVomTerminal() {
			return Hinweis("-ausgabe fragt nach - bitte in einem Terminal aufrufen")
		}
		return AusgabeFestlegen(*iniPfad, e, os.Stdin)
	}
	if *protokollZeigen {
		ctx, aufhoeren := laufKontext()
		defer aufhoeren()
		return ProtokollVerfolgen(ctx, ProtokollOrdner(e), os.Stdout)
	}

	if *av1NachHEVC {
		e = av1NachHEVCEinstellungen(e)
	}
	if !jsonModus {
		alteWerkzeugeErsetzen(*iniPfad, e)
	}
	if err := WerkzeugePruefen(e); err != nil {
		return err
	}
	// Grafikkarte (seit 0.29.0): für H.265 und AV1, mit ihrer eigenen Skala.
	kern.GrafikkarteWaehlen(&e)
	// Ab hier wird gerechnet: der Mensch am Rechner hat Vorrang (vorrang_linux.go).
	defer kern.SitzungZurueckstellen()()

	// mkv2mp4 läuft ohne Sperre, auch neben einem ShrinkForge-Lauf (mkv2mp4.go).
	if *mkv2mp4 {
		return mkv2mp4Starten(langeArgumente(flag.Args()), e)
	}
	if *av1NachHEVC {
		ctx, aufhoeren := laufKontext()
		defer aufhoeren()
		return av1NachHEVCStarten(ctx, langeArgumente(flag.Args()), e)
	}
	if *davinciArt != "" {
		ctx, aufhoeren := laufKontext()
		defer aufhoeren()
		return davinciStarten(ctx, *davinciArt, langeArgumente(flag.Args()), *davinciWahl, *iniPfad, e)
	}
	if *reparieren {
		ctx, aufhoeren := laufKontext()
		defer aufhoeren()
		return reparierenStarten(ctx, langeArgumente(flag.Args()), *davinciWahl, *ersetzen, *bericht, e)
	}

	switch *zeitplan {
	case "":
	case "an", "aus":
		return ZeitplanSchalten(*zeitplan == "an", *iniPfad, e)
	default:
		return Hinweis(fmt.Sprintf("-zeitplan kennt nur \"an\" oder \"aus\", nicht %q", *zeitplan))
	}
	if *hintergrund && len(e.QuellOrdner) == 0 {
		return Hinweis("fuer den Zeitplan ist kein Ordner eingetragen (quellOrdner= in der INI)")
	}

	pfade, err := pfadeBestimmen(langeArgumente(flag.Args()), *automatik, e, *iniPfad)
	if err != nil {
		return err
	}

	if *bericht {
		return berichtAusgeben(pfade, e)
	}

	// Fenster schliessen, Strg+C oder Herunterfahren beenden den Lauf
	// geordnet: die angefangene Datei wird verworfen und aufgeräumt, alles
	// Fertige bleibt vermerkt.
	ctx, aufhoeren := laufKontext()
	defer aufhoeren()

	if *analyse {
		return analyseAusgeben(ctx, pfade, e)
	}
	return verarbeitenStarten(ctx, pfade, e, *hintergrund, *automatik || *hintergrund)
}

// dazuNehmen hängt die Videos unter pfad an die laufende Schlange (seit
// 1.2.0, "dazu PFAD" von der Oberfläche): dieselbe Suche wie beim Start,
// Erledigtes bleibt draussen, Doppelte auch.
func dazuNehmen(anz *Anzeige, schlange *dateiSchlange, pfad string, e kern.Einstellungen, automatik bool) {
	dateien, err := VideoDateienSuchen([]string{pfad}, e)
	if err != nil {
		anz.Zeile("Nicht dazugenommen: %s - %v", filepath.Base(pfad), err)
		anz.Dazu(pfad, 0)
		return
	}
	if automatik {
		dateien, _ = ruhendeDateien(dateien, time.Now(), ruhezeit)
	}
	offen, _ := nachOrdnernAufteilen(dateien, e)
	offen, groessen := nachGroesseOrdnen(offen)
	neu := schlange.dazu(offen, groessen)
	if neu > 0 {
		anz.Liste(schlange.liste())
		anz.Zeile("Dazugenommen: %d Datei(en) aus %s", neu, filepath.Base(pfad))
	}
	anz.Dazu(pfad, neu)
}

// verarbeitenStarten arbeitet die Warteschlange ab. Nach jeder Datei wird der
// Stand gesichert, damit ein Abbruch nichts kostet.
//
// hintergrund (seit 0.9.0, Zeitplan): kein Fenster, das zusieht. Deshalb wird
// nie gewartet und nie gefragt — gibt es nichts zu tun (Ordner fehlt, weil
// die pCloud-App nicht läuft; ein anderes ShrinkForge arbeitet; nichts Neues),
// endet der Lauf still, und der nächste Takt versucht es wieder.
//
// automatik (seit 1.2.0): Dateien, die sich eben erst geändert haben (ein
// Download läuft), bleiben bis zum nächsten Mal liegen (wachsend.go).
func verarbeitenStarten(ctx context.Context, pfade []string, e kern.Einstellungen, hintergrund, automatik bool) (err error) {
	if hintergrund {
		if pfade = vorhandeneOrdner(pfade); len(pfade) == 0 {
			fmt.Fprintln(os.Stderr, "Automatik-Ordner nicht da (laeuft die pCloud-App?) - nichts zu tun.")
			return nil
		}
	}
	dateien, err := VideoDateienSuchen(pfade, e)
	if err != nil {
		return err
	}
	if automatik {
		var wachsend int
		if dateien, wachsend = ruhendeDateien(dateien, time.Now(), ruhezeit); wachsend > 0 && !hintergrund {
			fmt.Printf("%d Datei(en) aendern sich gerade noch (Download?) - sie kommen beim naechsten Mal dran.\n", wachsend)
		}
	}
	if len(dateien) == 0 {
		if hintergrund {
			return nil
		}
		return Hinweis("unter dem Uebergebenen sind keine Videodateien")
	}
	if err := os.MkdirAll(e.ArbeitsOrdner, 0o755); err != nil {
		return fmt.Errorf("Arbeitsordner nicht nutzbar: %w", err)
	}

	anz := NeueAnzeige()
	freigeben, err := sperreFuerLauf(ctx, e, anz, hintergrund)
	if err != nil || freigeben == nil {
		return err
	}
	defer freigeben()

	// Solange umgewandelt wird: kein Ruhezustand, und Abmelden oder
	// Herunterfahren fragt erst (wachhalten_windows.go). Sagt der Mensch
	// trotzdem ja, endet der Lauf geordnet wie bei Strg+C.
	ctx, laufAbbrechen := context.WithCancel(ctx)
	defer laufAbbrechen()
	defer wachHalten(laufAbbrechen)()

	// Erst jetzt, mit der Sperre in der Hand, ist sicher, dass liegengebliebene
	// Reste niemandem mehr gehören.
	reste := ArbeitsresteEntfernen(e.ArbeitsOrdner)

	// Das Gedächtnis (Gesamtbilanz, Tempo) erst nach der Sperre lesen: hat ein
	// anderes Fenster vorher gearbeitet, ist dessen Beitrag so schon mit drin.
	zustand, zustandFehler := ZustandLaden(StandardZustandPfad(e))

	// Was erledigt ist, sagen allein die Ordner (seit 0.11.0): liegt schon ein
	// Ergebnis im output-Ordner, ist die Datei fertig.
	offen, erledigt := nachOrdnernAufteilen(dateien, e)
	if len(offen) == 0 {
		if !hintergrund {
			erledigteZeigen(anz, erledigt, e)
			gesamtBilanzZeigen(anz, zustand)
		}
		return nil
	}

	// Die dicksten Dateien zuerst (Nutzer-Entscheidung 25.09.2026): sie
	// bringen den meisten Platz, und wird der Lauf unterbrochen, ist das
	// Wichtigste schon erledigt. Die Grössen braucht auch die Restzeit-Schätzung.
	offen, groessen := nachGroesseOrdnen(offen)

	// Ab hier gibt es Arbeit — ab hier wird protokolliert.
	protokoll := protokollStarten(e, anz, hintergrund, len(offen))
	defer protokoll.Schliessen()
	defer func() {
		if err != nil {
			protokoll.Zeile("FEHLER: " + err.Error())
		}
	}()

	if reste > 0 {
		anz.Zeile("%d Rest(e) eines abgebrochenen Laufs aufgeraeumt.", reste)
	}
	if zustandFehler != nil {
		anz.Zeile("Hinweis: %v", zustandFehler)
	}
	anz.Zeile("\n%d Datei(en) gefunden, davon %d noch offen - die groessten zuerst.", len(dateien), len(offen))

	// Mehrere Dateien gleichzeitig nur, wenn eingeschaltet (parallelDateien)
	// und wenn es so viele gibt. Die Kerne werden dabei nicht aufgeteilt
	// (gemessen, siehe svtParameter); mit der tatsächlichen Zahl wächst nur
	// die Notbremse je Datei (verarbeiten.go).
	parallel := min(max(e.ParallelDateien, 1), len(offen))
	eDatei := e
	eDatei.ParallelDateien = parallel
	var platzbuch *Platzbuch
	if parallel > 1 {
		platzbuch = NeuesPlatzbuch()
	}
	ablaeufe := make([]*Ablauf, 0, parallel)
	for _, platzAnzeige := range anz.Plaetze(parallel) {
		ablaeufe = append(ablaeufe,
			&Ablauf{Einstellungen: eDatei, Zustand: zustand, Anzeige: platzAnzeige, Platzbuch: platzbuch})
	}
	defer func() {
		for _, ablauf := range ablaeufe {
			ablauf.VorabVerwerfen() // eine nicht mehr abgeholte Vorab-Kopie
		}
	}()
	if !hintergrund {
		laufHinweiseZeigen(eDatei, ablaeufe[0].erfahrung())
	}
	if parallel > 1 {
		anz.Zeile("%d Dateien werden gleichzeitig bearbeitet.", parallel)
	}
	var lauf laufBilanz

	// Ab hier zeigt das Terminal die feste Übersicht. Jeder Weg aus dieser
	// Funktion schliesst sie wieder — auch ein Abbruch.
	anz.UebersichtOeffnen()
	defer anz.UebersichtSchliessen()

	schlange := neueDateiSchlange(offen, groessen)
	anz.MassSetzen(kern.AufKarte(e))
	anz.Liste(schlange.liste())
	auslassenSetzen(func(pfad string) {
		switch {
		case schlange.auslassen(pfad):
			anz.Ausgelassen(pfad)
			anz.Zeile("Aus der Warteschlange genommen: %s", filepath.Base(pfad))
		case schlange.einzelnStoppen(pfad):
			anz.Zeile("Wird abgebrochen: %s", filepath.Base(pfad))
		}
	})
	defer auslassenSetzen(nil)
	dazuSetzen(func(pfad string) { dazuNehmen(anz, schlange, pfad, e, automatik) })
	defer dazuSetzen(nil)
	abgebrochen, vorfahrt := false, false
	dateienAbarbeiten(ctx, schlange, ablaeufe, func(platzAnzeige *Anzeige, pfad string, ergebnis DateiErgebnis) bool {
		// Ein Abbruch durch den Nutzer ist kein Fehler der Datei und wird
		// deshalb nicht vermerkt — beim nächsten Mal kommt sie wieder dran.
		if ergebnis.Abgebrochen() || (ctx.Err() != nil && ergebnis.Eintrag.Status == StatusFehler) {
			if !abgebrochen {
				anz.Zeile("")
				anz.Zeile("ABGEBROCHEN. Das Original ist unangetastet, Halbfertiges wurde entfernt.")
				if parallel > 1 {
					anz.Zeile("Beim naechsten Mal fangen die angefangenen Dateien einfach von vorn an.")
				} else {
					anz.Zeile("Beim naechsten Mal faengt diese Datei einfach von vorn an.")
				}
			}
			abgebrochen = true
			return false
		}

		zeigeDateiErgebnis(platzAnzeige, ergebnis)
		if ergebnis.Eintrag.Meldung == string(kern.NichtMehrDa) {
			return true // nichts zu zählen, die Datei gibt es nicht mehr
		}
		lauf.dazu(pfad, ergebnis)
		if err := zustand.DateiFertig(ergebnis.Eintrag); err != nil {
			// Nur die Gesamtbilanz leidet — was erledigt ist, zeigen die Ordner.
			platzAnzeige.Zeile("  Hinweis: Gesamtbilanz nicht gespeichert: %v", err)
		}

		// Kam der Abbruch erst beim Ablegen, ist diese Datei trotzdem sauber
		// fertig geworden — aber die nächste wird nicht mehr angefangen.
		if ctx.Err() != nil {
			if !abgebrochen {
				anz.Zeile("")
				anz.Zeile("ABGEBROCHEN nach dieser Datei. Beim naechsten Mal geht es mit der naechsten weiter.")
			}
			abgebrochen = true
			return false
		}

		// Wartet ein Fenster (jemand hat Dateien aufs Symbol gezogen), macht
		// der Hintergrundlauf jetzt Platz. Der nächste Takt macht weiter.
		// Laufen mehrere Dateien, werden die angefangenen noch fertig.
		if hintergrund && (vorfahrt || (len(schlange.nichtAngefangen()) > 0 && VorfahrtGewuenscht(vorfahrtPfad(e)))) {
			if !vorfahrt {
				anz.Zeile("")
				anz.Zeile("VORFAHRT: Ein Fenster wartet mit eigenen Dateien - der Zeitplan macht spaeter weiter.")
			}
			vorfahrt = true
			return false
		}
		return true
	})
	if abgebrochen {
		return nil
	}

	anz.UebersichtSchliessen()
	anz.Zeile("")
	lauf.zeigen(anz)
	gesamtBilanzZeigen(anz, zustand)
	if lauf.umgewandelt+lauf.umgepackt > 0 && e.OriginalBehandlung == OriginalVerschieben {
		anz.Zeile("")
		anz.Zeile("Wichtig: In der Cloud wird der Platz erst frei, wenn du die Ordner")
		anz.Zeile("\"%s\" loeschst. Schau dir vorher ein paar Ergebnisse an.", e.OriginalOrdnerName)
	}
	fertigMelden(anz, lauf, hintergrund)
	return nil
}

// sperreFuerLauf holt die Sperre. Im Fenster wird gewartet (mit Vorfahrt vor
// einem Hintergrundlauf), im Hintergrund nie: freigeben == nil ohne Fehler
// heisst dann "belegt, nichts zu tun".
func sperreFuerLauf(ctx context.Context, e kern.Einstellungen, anz *Anzeige, hintergrund bool) (func(), error) {
	if hintergrund {
		freigeben, frei, err := SperreVersuchen(sperrPfad(e))
		if err != nil {
			return nil, err
		}
		if !frei {
			fmt.Fprintln(os.Stderr, "Ein anderes ShrinkForge arbeitet gerade - der naechste Takt versucht es wieder.")
			return nil, nil
		}
		return freigeben, nil
	}

	freigeben, err := laufSperren(ctx, e, anz)
	if err != nil {
		if ctx.Err() != nil {
			return nil, Hinweis("abgebrochen, bevor es losging - es wurde nichts veraendert")
		}
		return nil, err
	}
	return freigeben, nil
}

// protokollStarten öffnet das Protokoll und hängt es an die Anzeige. Geht das
// nicht, läuft die Umwandlung trotzdem — nur ohne Protokoll.
func protokollStarten(e kern.Einstellungen, anz *Anzeige, hintergrund bool, offen int) *Protokoll {
	protokoll, err := ProtokollOeffnen(ProtokollOrdner(e))
	if err != nil {
		anz.Zeile("Hinweis: %v - es wird ohne Protokoll gearbeitet.", err)
		return nil
	}
	art := "Fenster"
	if hintergrund {
		art = "Zeitplan im Hintergrund"
	}
	protokoll.Zeile(fmt.Sprintf("===== ShrinkForge %s - Lauf beginnt (%s), %d Datei(en) offen =====", appVersion, art, offen))
	protokoll.Zeile("Einstellungen: " + einstellungenText(e))
	protokoll.Zeile("Werkzeuge: " + kern.WerkzeugVersionen(e))
	anz.ProtokollSetzen(protokoll)
	return protokoll
}

// vorhandeneOrdner lässt weg, was es gerade nicht gibt — im Hintergrund der
// Normalfall, solange die pCloud-App nicht läuft.
func vorhandeneOrdner(pfade []string) []string {
	var da []string
	for _, pfad := range pfade {
		if _, err := os.Stat(pfad); err == nil {
			da = append(da, pfad)
		}
	}
	return da
}

// nachGroesseOrdnen sortiert absteigend nach Dateigrösse und liefert die
// Grössen passend dazu. Bei gleicher Grösse bleibt die gefundene Reihenfolge.
func nachGroesseOrdnen(pfade []string) ([]string, []int64) {
	type datei struct {
		pfad    string
		groesse int64
	}
	liste := make([]datei, len(pfade))
	for i, pfad := range pfade {
		liste[i] = datei{pfad, kern.DateiGroesse(pfad)}
	}
	sort.SliceStable(liste, func(i, j int) bool { return liste[i].groesse > liste[j].groesse })

	sortiert := make([]string, len(liste))
	groessen := make([]int64, len(liste))
	for i, d := range liste {
		sortiert[i], groessen[i] = d.pfad, d.groesse
	}
	return sortiert, groessen
}

// sperrPfad und vorfahrtPfad liegen neben der INI.
func sperrPfad(e kern.Einstellungen) string {
	return filepath.Join(filepath.Dir(e.ArbeitsOrdner), "shrinkforge.lock")
}

func vorfahrtPfad(e kern.Einstellungen) string {
	return filepath.Join(filepath.Dir(e.ArbeitsOrdner), "shrinkforge.vorfahrt")
}

// restDauer schätzt, wie lange die noch wartenden Dateien zusammen brauchen.
func restDauer(groessen []int64, erfahrung Erfahrung) time.Duration {
	var summe time.Duration
	for _, groesse := range groessen {
		summe += erfahrung.DauerFuerBytes(groesse)
	}
	return summe
}

func zeigeDateiErgebnis(anz *Anzeige, ergebnis DateiErgebnis) {
	eintrag := ergebnis.Eintrag
	anz.DateiAbgeschlossen(eintrag.Status, kurzErgebnis(ergebnis), ergebnisWerte(eintrag))

	switch eintrag.Status {
	case StatusErledigt:
		anz.Zeile("  FERTIG nach %s: %s statt %s (%s), %s",
			uhrText(ergebnis.Dauer),
			kern.GroesseText(eintrag.ErgebnisBytes), kern.GroesseText(eintrag.QuelleBytes),
			aenderungText(eintrag.QuelleBytes, eintrag.ErgebnisBytes, false),
			kern.VMAFText(eintrag.VMAF, eintrag.VMAFMittel))
		wohinZeigen(anz, ergebnis)

	case StatusUmgepackt:
		// Den Grund hat umpackenUndAblegen schon genannt, hier nur das Ergebnis.
		anz.Zeile("  UMGEPACKT nach %s: %s statt %s (Bild unveraendert)",
			uhrText(ergebnis.Dauer), kern.GroesseText(eintrag.ErgebnisBytes), kern.GroesseText(eintrag.QuelleBytes))
		wohinZeigen(anz, ergebnis)

	case StatusUebersprungen:
		anz.Zeile("  UEBERSPRUNGEN: %s", eintrag.Meldung)

	case StatusFehler:
		anz.Zeile("  FEHLER: %s", eintrag.Meldung)
		anz.Zeile("  Das Original wurde nicht angetastet.")
	}
}

// wohinZeigen sagt nach einer fertigen Datei, wo Ergebnis und Original liegen.
func wohinZeigen(anz *Anzeige, ergebnis DateiErgebnis) {
	anz.Zeile("  Ergebnis:  %s", ergebnis.ErgebnisPfad)
	switch {
	case strings.HasPrefix(ergebnis.Eintrag.Meldung, "fertig, aber"):
		anz.Zeile("  ACHTUNG:   %s", ergebnis.Eintrag.Meldung)
	case ergebnis.OriginalPfad == "":
		anz.Zeile("  Original:  geloescht")
	default:
		anz.Zeile("  Original:  %s", ergebnis.OriginalPfad)
	}
}

// aenderungText nennt die Grössenänderung mit dem richtigen Vorzeichen:
// "12 % kleiner" oder "3 % groesser" (kurz: "–12 %" oder "+3 %"). Grösser
// kann ein Ergebnis bei av1nachhevc werden; vorher stand dort "–-3 %".
func aenderungText(quelleBytes, ergebnisBytes int64, kurz bool) string {
	prozent := kern.ProzentKleiner(quelleBytes, ergebnisBytes)
	switch {
	case kurz && prozent < 0:
		return "+" + kern.Komma(-prozent, 0) + " %"
	case kurz:
		return "–" + kern.Komma(prozent, 0) + " %"
	case prozent < 0:
		return kern.Komma(-prozent, 0) + " % groesser"
	default:
		return kern.Komma(prozent, 0) + " % kleiner"
	}
}

// kurzErgebnis fasst eine Datei in einer Zeile für den Verlauf der
// Übersicht zusammen.
// ergebnisWerte: die Zahlen einer fertigen Datei für die Oberfläche.
func ergebnisWerte(eintrag Eintrag) map[string]any {
	w := map[string]any{"vorher": eintrag.QuelleBytes}
	if eintrag.ErgebnisBytes > 0 {
		w["nachher"] = eintrag.ErgebnisBytes
	}
	if eintrag.Status == StatusErledigt && eintrag.CRF > 0 {
		w["crf"] = eintrag.CRF
		w["vmaf"] = eintrag.VMAF
	}
	if eintrag.Status != StatusErledigt && eintrag.Status != StatusUmgepackt {
		w["grund"] = eintrag.Meldung
	}
	if len(eintrag.Repariert) > 0 {
		w["repariert"] = eintrag.Repariert
	}
	return w
}

func kurzErgebnis(ergebnis DateiErgebnis) string {
	eintrag := ergebnis.Eintrag
	switch eintrag.Status {
	case StatusErledigt:
		return fmt.Sprintf("%s → %s  (%s)  %s  in %s",
			kern.GroesseText(eintrag.QuelleBytes), kern.GroesseText(eintrag.ErgebnisBytes),
			aenderungText(eintrag.QuelleBytes, eintrag.ErgebnisBytes, true),
			kern.VMAFText(eintrag.VMAF, eintrag.VMAFMittel), uhrText(ergebnis.Dauer))
	case StatusUmgepackt:
		return fmt.Sprintf("%s → %s  umgepackt (lohnt nicht)  in %s",
			kern.GroesseText(eintrag.QuelleBytes), kern.GroesseText(eintrag.ErgebnisBytes), uhrText(ergebnis.Dauer))
	case StatusUebersprungen:
		return "uebersprungen: " + eintrag.Meldung
	default:
		return eintrag.Meldung
	}
}

// analyseAusgeben laesst Auto-CQ die uebergebenen Dateien vermessen und zeigt
// das Ergebnis, ohne etwas umzuwandeln. Nuetzlich, um vor einem langen Lauf
// zu sehen, was herauskommen wird.
func analyseAusgeben(ctx context.Context, pfade []string, e kern.Einstellungen) error {
	// Gemessen wird immer eine Datei nach der anderen — mit allen Kernen,
	// auch wenn für das Umwandeln parallelDateien eingestellt ist.
	e.ParallelDateien = 1
	dateien, err := VideoDateienSuchen(pfade, e)
	if err != nil {
		return err
	}
	if len(dateien) == 0 {
		return Hinweis("unter dem Uebergebenen sind keine Videodateien")
	}
	if err := os.MkdirAll(e.ArbeitsOrdner, 0o755); err != nil {
		return fmt.Errorf("Arbeitsordner nicht nutzbar: %w", err)
	}

	anz := NeueAnzeige()
	freigeben, err := laufSperren(ctx, e, anz)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	defer freigeben()
	ArbeitsresteEntfernen(e.ArbeitsOrdner)

	anz.Zeile("\nAuto-CQ misst %d Datei(en). Ziel-VMAF %s, Anker CRF %d und %d.",
		len(dateien), kern.VMAFZielText(e), e.AnkerNiedrig, e.AnkerHoch)
	// Für die Oberfläche (seit 1.5.0): die Warteschlange und CQ oder CRF.
	anz.MassSetzen(kern.AufKarte(e))
	anz.Liste(dateien, groessenVon(dateien))

	for nummer, pfad := range dateien {
		err := eineDateiAnalysieren(ctx, anz, nummer+1, len(dateien), pfad, e)
		if errors.Is(err, kern.ErrAbgebrochen) || ctx.Err() != nil {
			anz.Zeile("\nABGEBROCHEN.")
			return nil
		}
		if err != nil {
			anz.Zeile("  FEHLER: %v", err)
			anz.DateiAbgeschlossen(StatusFehler, err.Error(), map[string]any{"grund": err.Error()})
		}
	}
	return nil
}

// analyseMelden schliesst eine Datei von "Qualität messen" für die
// Oberfläche ab: gemessen mit Wert, oder warum nicht gemessen wurde.
func analyseMelden(anz *Anzeige, pfad string, grund string, werte map[string]any) {
	if werte == nil {
		werte = map[string]any{}
	}
	if info, err := os.Stat(pfad); err == nil {
		werte["vorher"] = info.Size()
	}
	if grund != "" {
		werte["grund"] = grund
		anz.DateiAbgeschlossen(StatusUebersprungen, grund, werte)
		return
	}
	anz.DateiAbgeschlossen("gemessen", "gemessen", werte)
}

func eineDateiAnalysieren(ctx context.Context, anz *Anzeige, nummer, gesamt int, pfad string, e kern.Einstellungen) error {
	anz.Datei(nummer, gesamt, pfad)

	info, err := kern.KopfdatenLesen(e.FFprobePfad, pfad)
	if err != nil {
		return err
	}
	anz.Zeile("  %s  |  %s mit %s Bildern/s  |  %s Film",
		kern.GroesseText(info.GroesseBytes), kern.AufloesungText(info, e.MaxAufloesung), kern.Komma(info.FPS, 0),
		uhrText(time.Duration(info.DauerSek)*time.Second))

	// Wie im echten Lauf (KandidatPruefen): Was nur umgepackt wird oder
	// schon fertig ist, wird gar nicht gemessen.
	basis := e // so, wie der Lauf vor kern.Vorbereiten nachschlägt (gemessen.go)
	k := KandidatPruefen(pfad, e)
	switch {
	case k.Fehler != nil:
		return k.Fehler
	case k.NurUmpacken() && k.LiegtRichtig:
		anz.Zeile("  Bleibt, wie es ist: %s - liegt schon richtig", kern.UmpackGrund(k, e))
		analyseMelden(anz, pfad, "bleibt, wie es ist: "+kern.UmpackGrund(k, e), nil)
		return nil
	case k.NurUmpacken():
		anz.Zeile("  Wuerde nur verlustfrei UMGEPACKT: %s", kern.UmpackGrund(k, e))
		analyseMelden(anz, pfad, "würde nur umgepackt: "+kern.UmpackGrund(k, e), nil)
		return nil
	case !k.Lohnt():
		anz.Zeile("  Wuerde UEBERSPRUNGEN: %s", k.Grund)
		analyseMelden(anz, pfad, string(k.Grund), nil)
		return nil
	case k.ImmerUmwandeln && k.OhneMessung:
		e = kern.Vorbereiten(k, e, pfad, anz)
		anz.Zeile("  Wuerde umgewandelt: %s", kern.AutoCQText(kern.FesterCRF(e)))
		analyseMelden(anz, pfad, "zu kurz zum Messen, fester Wert", nil)
		return nil
	}
	// Dieselben Einstellungen wie der Lauf (seit 1.5.0): Wechsel AV1/H.265,
	// Bildrate, 10 Bit für HDR, und die Ränder, wenn sie abgeschnitten werden.
	e = kern.Vorbereiten(k, e, pfad, anz)
	if e.RaenderAbschneiden {
		if z, _ := kern.RaenderFinden(ctx, e.FFmpegPfad, info); z.Gesetzt() {
			info.Zuschnitt = z
			anz.Zeile("  Ränder: abgeschnitten %s -> %dx%d.", z.Beschreibung(info.Breite, info.Hoehe), z.Breite, z.Hoehe)
		}
	}

	arbeitsplatz, err := os.MkdirTemp(e.ArbeitsOrdner, arbeitsVorsilbe)
	if err != nil {
		return fmt.Errorf("Arbeitsordner nicht anlegbar: %w", err)
	}
	defer os.RemoveAll(arbeitsplatz)

	anz.Schritt(1, 1, "Qualitaet messen")
	ergebnis, err := kern.CRFFinden(ctx, pfad, info, arbeitsplatz, e, anz.Messung)
	if err != nil {
		return err
	}
	anz.SchrittFertig(kern.AutoCQText(ergebnis))
	if ergebnis.Hinweis != "" && (ergebnis.Gedeckelt || !ergebnis.ZielErreichbar || ergebnis.DeckelNichtEinhaltbar || ergebnis.AnteilQuelle <= 0) {
		anz.Zeile("  Hinweis: %s", ergebnis.Hinweis)
	}
	if anschlag := kern.CRFAnschlagText(ergebnis, e); anschlag != "" {
		anz.Zeile("  %s", anschlag)
	}
	if err := MesswertMerken(basis, pfad, ergebnis.CRF, ergebnis.ErwarteterVMAF); err != nil {
		anz.Zeile("  Messwert nicht gemerkt: %v", err)
	}
	werte := map[string]any{"crf": ergebnis.CRF, "vmaf": ergebnis.ErwarteterVMAF}
	if ergebnis.AnteilQuelle > 0 {
		werte["nachher"] = int64(float64(info.GroesseBytes) * ergebnis.AnteilQuelle)
	}
	if e.ImmerUmwandeln {
		anz.Zeile("  Wuerde umgewandelt, auch ohne Ersparnis")
		analyseMelden(anz, pfad, "", werte)
		return nil
	}
	// Dieselbe Entscheidung, die ein echter Lauf vor dem Umwandeln trifft —
	// knapp an der Schwelle also mit Grössenprobe.
	erwartet, ok, err := kern.ErsparnisVorhersagen(ctx, anz, 1, 1, pfad, info, ergebnis, arbeitsplatz, e)
	if err != nil {
		return err
	}
	if ok {
		werte["nachher"] = int64(float64(info.GroesseBytes) * (1 - erwartet/100))
		if erwartet < e.MindestErsparnisProzent {
			anz.Zeile("  Wuerde nur verlustfrei UMGEPACKT: %s", kern.LohntNichtText(erwartet, e.MindestErsparnisProzent))
			werte["lohntNicht"] = true
		} else {
			anz.Zeile("  Wuerde umgewandelt: voraussichtlich %.0f %% kleiner", erwartet)
		}
	}
	analyseMelden(anz, pfad, "", werte)
	return nil
}

func kopfAusgeben() {
	fmt.Printf("\nShrinkForge %s\n", appVersion)
	fmt.Println(strings.Repeat("=", 60))
}

func standardINIPfad() string {
	heim, err := os.UserHomeDir()
	if err != nil {
		return "shrinkforge.ini"
	}
	return filepath.Join(heim, "shrinkforge", "shrinkforge.ini")
}

// pfadeBestimmen entscheidet, womit gearbeitet wird: mit dem, was uebergeben
// wurde, oder mit den Ordnern aus der INI.
//
// Bewusst getrennt: wer Dateien uebergibt, bekommt GENAU diese verarbeitet —
// die Automatik laeuft dann nicht zusaetzlich mit.
func pfadeBestimmen(argumente []string, automatik bool, e kern.Einstellungen, iniPfad string) ([]string, error) {
	if len(argumente) > 0 {
		if automatik {
			return nil, fmt.Errorf("entweder Dateien uebergeben ODER -automatik, nicht beides")
		}
		return argumente, nil
	}
	if automatik {
		if len(e.QuellOrdner) == 0 {
			return automatikOrdnerErfragen(iniPfad)
		}
		return e.QuellOrdner, nil
	}
	return nil, keineDateienHinweis()
}

// WerkzeugePruefen stellt sicher, dass ffmpeg und ffprobe da sind und ffmpeg
// wirklich kann, was gebraucht wird. Ohne libvmaf gibt es kein Auto-CQ —
// das faellt lieber sofort auf als nach der ersten Stunde Rechenzeit.
func WerkzeugePruefen(e kern.Einstellungen) error {
	for name, pfad := range map[string]string{"ffmpeg": e.FFmpegPfad, "ffprobe": e.FFprobePfad} {
		if _, err := os.Stat(pfad); err != nil {
			return fmt.Errorf("%s nicht gefunden: %s\n       Pfad in der INI pruefen.", name, pfad)
		}
	}

	fehlend, err := fehlendeBausteine(e.FFmpegPfad)
	if err != nil {
		return err
	}
	if len(fehlend) > 0 {
		return fmt.Errorf("diesem ffmpeg fehlt: %s\n"+
			"       Ubuntus eigenes ffmpeg bringt KEIN libvmaf mit.\n"+
			"       Gebraucht wird ein Build von github.com/BtbN/FFmpeg-Builds.",
			strings.Join(fehlend, ", "))
	}
	return nil
}

// fehlendeBausteine fragt ffmpeg, was es kann, und meldet, was fehlt.
func fehlendeBausteine(ffmpegPfad string) ([]string, error) {
	abfrage := func(was string) *exec.Cmd {
		b := exec.Command(ffmpegPfad, "-hide_banner", was)
		ohneFenster(b)
		return b
	}
	filter, err := abfrage("-filters").Output()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg laesst sich nicht starten: %w", err)
	}
	encoder, err := abfrage("-encoders").Output()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg laesst sich nicht starten: %w", err)
	}

	var fehlend []string
	if !strings.Contains(string(filter), "libvmaf") {
		fehlend = append(fehlend, "libvmaf (fuer die Qualitaetsmessung)")
	}
	if !strings.Contains(string(encoder), "libsvtav1") {
		fehlend = append(fehlend, "libsvtav1 (der AV1-Encoder)")
	}
	if !strings.Contains(string(encoder), kern.EncoderX265) {
		fehlend = append(fehlend, "libx265 (der H.265-Encoder)")
	}
	return fehlend, nil
}

// berichtAusgeben prueft alle gefundenen Dateien und zeigt das Ergebnis,
// ohne irgendetwas zu veraendern.
func berichtAusgeben(pfade []string, e kern.Einstellungen) error {
	fmt.Println("\nSuche Videodateien ...")
	dateien, err := VideoDateienSuchen(pfade, e)
	if err != nil {
		return err
	}
	if len(dateien) == 0 {
		fmt.Println("Keine Videodateien gefunden.")
		return nil
	}
	fmt.Printf("%d Videodateien gefunden. Lese Kopfdaten ...\n\n", len(dateien))

	kandidaten := make([]kern.Kandidat, 0, len(dateien))
	fortschritt := NeuerFortschritt(len(dateien))
	for _, pfad := range dateien {
		fortschritt.Schritt()
		kandidaten = append(kandidaten, KandidatPruefen(pfad, e))
	}
	fortschritt.Fertig()

	zeigeLohnende(kandidaten)
	zeigeUebersprungene(kandidaten)
	zeigeZusammenfassung(kandidaten, ErfahrungLesen(StandardZustandPfad(e)))
	return nil
}

func zeigeLohnende(kandidaten []kern.Kandidat) {
	lohnende := make([]kern.Kandidat, 0, len(kandidaten))
	for _, k := range kandidaten {
		if k.Lohnt() {
			lohnende = append(lohnende, k)
		}
	}
	if len(lohnende) == 0 {
		fmt.Println("Keine Datei, bei der sich das Umwandeln lohnt.")
		return
	}

	// Ertragreichste zuerst — in dieser Reihenfolge wuerde auch gearbeitet,
	// damit der Platzgewinn frueh anfaellt.
	sort.Slice(lohnende, func(a, b int) bool {
		return lohnende[a].SparSchaetzungMB > lohnende[b].SparSchaetzungMB
	})

	fmt.Printf("ZU VERARBEITEN (%d Dateien, ertragreichste zuerst)\n", len(lohnende))
	fmt.Println(strings.Repeat("-", 78))
	fmt.Printf("%-40s %9s %8s %7s %10s\n", "Datei", "Groesse", "Bitrate", "fps", "spart ca.")
	fmt.Println(strings.Repeat("-", 78))

	const zeigeHoechstens = 25
	for i, k := range lohnende {
		if i >= zeigeHoechstens {
			fmt.Printf("... und %d weitere\n", len(lohnende)-zeigeHoechstens)
			break
		}
		fmt.Printf("%-40s %8.0fM %6dk %7.0f %9.0fM\n",
			kuerzen(filepath.Base(k.Info.Pfad), 40),
			k.Info.GroesseMB(),
			k.Info.VideoBitrateKbps,
			k.Info.FPS,
			k.SparSchaetzungMB)
	}
	fmt.Println()
}

func zeigeUebersprungene(kandidaten []kern.Kandidat) {
	umpacken := make(map[kern.Uebersprungen]int)
	liegtRichtig := make(map[kern.Uebersprungen]int)
	uebersprungen := make(map[kern.Uebersprungen]int)
	for _, k := range kandidaten {
		switch {
		case k.Lohnt():
		case k.NurUmpacken() && k.LiegtRichtig:
			liegtRichtig[k.Grund]++
		case k.NurUmpacken():
			umpacken[k.Grund]++
		default:
			uebersprungen[k.Grund]++
		}
	}
	gruendeZeigen("NUR VERLUSTFREI UMPACKEN (das Bild bleibt)", umpacken)
	gruendeZeigen("BLEIBT, WIE ES IST (liegt schon richtig)", liegtRichtig)
	gruendeZeigen("UEBERSPRUNGEN", uebersprungen)
}

func gruendeZeigen(ueberschrift string, nachGrund map[kern.Uebersprungen]int) {
	if len(nachGrund) == 0 {
		return
	}
	fmt.Println(ueberschrift)
	fmt.Println(strings.Repeat("-", 78))
	for grund, anzahl := range nachGrund {
		fmt.Printf("  %4d x  %s\n", anzahl, grund)
	}
	fmt.Println()
}

func zeigeZusammenfassung(kandidaten []kern.Kandidat, erfahrung Erfahrung) {
	var gesamtMB, sparMB, spielzeitSek, bilder float64
	lohnende := 0
	for _, k := range kandidaten {
		gesamtMB += k.Info.GroesseMB()
		if k.Lohnt() {
			lohnende++
			sparMB += k.SparSchaetzungMB
			spielzeitSek += k.Info.DauerSek
			bilder += k.Info.DauerSek * k.Info.FPS
		}
	}

	fmt.Println(strings.Repeat("=", 78))
	fmt.Printf("Gefunden:       %d Dateien, %.1f GB\n", len(kandidaten), gesamtMB/1024)
	fmt.Printf("Zu verarbeiten: %d Dateien, %s Spielzeit\n", lohnende, spielzeitText(spielzeitSek))
	fmt.Printf("Ersparnis:      geschaetzt %.1f GB (%.0f%%)\n", sparMB/1024, anteil(sparMB, gesamtMB))
	fmt.Println()

	herkunft := "Startwert - noch keine Datei mit Zeitmessung fertig"
	if erfahrung.Dateien > 0 {
		herkunft = fmt.Sprintf("gemessen an den letzten %d fertigen Dateien", erfahrung.Dateien)
	}
	fmt.Printf("Rechenzeit:     geschaetzt %s durchgehend\n", dauerText(erfahrung.DauerFuerBilder(bilder)))
	fmt.Printf("                (%s Bilder je Sekunde, %s)\n", kern.Komma(erfahrung.BilderProSek, 0), herkunft)
	fmt.Println()
	fmt.Println("Beide Zahlen sind SCHAETZUNGEN, keine Zusagen. Die Ersparnis stammt aus")
	fmt.Println("der Quellbitrate - den echten Wert kennt erst Auto-CQ nach dem Messen.")
}

func anteil(teil, ganzes float64) float64 {
	if ganzes <= 0 {
		return 0
	}
	return teil / ganzes * 100
}

// spielzeitText gibt lange Spielzeiten in Tagen aus, sonst in Stunden.
func spielzeitText(sekunden float64) string {
	stunden := sekunden / 3600
	if stunden >= 48 {
		return fmt.Sprintf("%.1f Tage", stunden/24)
	}
	return fmt.Sprintf("%.1f Stunden", stunden)
}

func kuerzen(text string, laenge int) string {
	if len(text) <= laenge {
		return text
	}
	if laenge <= 3 {
		return text[:laenge]
	}
	return text[:laenge-3] + "..."
}

func hilfeAusgeben() {
	fmt.Printf(`ShrinkForge %s - wandelt Videos nach H.265 oder AV1 um und spart Platz

AM EINFACHSTEN
  Die Oberflaeche: Symbol "ShrinkForge: Oberflaeche" (Windows: Doppelklick
  auf shrinkforge.exe). Ordner waehlen, pruefen, starten.
  Oder Videodateien und Ordner mit der Maus auf das Schreibtisch-Symbol
  "ShrinkForge: Dateien umwandeln" ziehen (Linux).

OBERFLAECHE
  shrinkforge -oberflaeche        startet die Oberflaeche und oeffnet sie im
                                 Browser (nur auf diesem Rechner erreichbar,
                                 feste Adresse mit Schluessel). Laeuft sie
                                 schon, oeffnet sich nur die Seite.
  shrinkforge -adresse            zeigt ihre Adresse.
  shrinkforge -adresse neu        gibt ihr einen neuen Schluessel.

AUFRUFE IM TERMINAL
  shrinkforge DATEI|ORDNER ...    verarbeitet genau das Uebergebene.
                                 Ein Ordner wird mit allen Unterordnern
                                 durchsucht. Die Automatik laeuft dabei NICHT
                                 zusaetzlich mit.

  shrinkforge -automatik          arbeitet den Ordner aus der INI ab
                                 (quellOrdner). Ist keiner eingetragen, wird
                                 beim ersten Mal danach gefragt.

  shrinkforge -bericht [PFAD...]  zeigt nur, was zu tun waere: welche Dateien
                                 sich lohnen, welche uebersprungen werden und
                                 wie viel Platz ungefaehr zu holen ist.
                                 Veraendert nichts.

  shrinkforge -analyse DATEI ...  misst mit Auto-CQ, welcher CRF gewaehlt
                                 wuerde, ohne umzuwandeln.

  shrinkforge -starter            legt die Symbole auf dem Schreibtisch neu an.

  shrinkforge -zeitplan an        arbeitet alle 30 Minuten von selbst die
                                 Automatik-Ordner ab - ohne Fenster, solange
                                 du angemeldet bist und die pCloud-App laeuft.
  shrinkforge -zeitplan aus       schaltet das wieder ab.

  shrinkforge -protokoll          zeigt laufend, was ShrinkForge tut - auch im
                                 Hintergrund (Symbol "Protokoll ansehen").

  shrinkforge -ausgabe            fragt, ob Ergebnisse H.265 oder AV1 werden
                                 und ob MP4 oder MKV (Symbol "Ausgabe
                                 festlegen"). Gilt ab dem naechsten Start.
  shrinkforge -codec hevc|av1     legt nur das Bildformat fest, "umschalten"
                                 wechselt.
  shrinkforge -container mp4      legt nur den Behaelter fest: MP4 (spielt auf
                                 Apple-Geraeten und im Browser) oder "mkv";
                                 "umschalten" wechselt.

  av1nachhevc                    wandelt alle AV1-Videos im aktuellen Ordner
                                 nach H.265 um (auch fruehere Ergebnisse wie
                                 film.av1.mp4) und legt sie als film.h265.mp4
                                 daneben. Das Original geht erst nach
                                 bestandener Pruefung weg, wie in der INI
                                 eingestellt (originals-Ordner, Papierkorb
                                 oder behalten). Fragt vorher nach.

  mkv2mp4                        packt alle MKV im aktuellen Ordner verlustfrei
                                 nach MP4 um, legt sie in den Unterordner
                                 "output" und loescht danach die Originale
                                 (fragt vorher nach). Laeuft auch neben einem
                                 ShrinkForge-Lauf. Vorn kommt eine AAC-Spur
                                 dazu. Was MP4 nicht verlustfrei aufnimmt
                                 (DTS, Bild-Untertitel), bleibt MKV.

  shrinkforge -reparieren DATEI|ORDNER ...
                                 prueft Videos auf Fehler (ruckelt, falsches
                                 Tempo, stumm oder ohne Bild auf Apple ...) und
                                 repariert sie verlustfrei, ohne umzuwandeln.
                                 Das Ergebnis liegt als "NAME (repariert)" neben
                                 dem Original. Mit -bericht wird nur geprueft,
                                 mit -ersetzen kommt das Original in den
                                 originals-Ordner und die reparierte Datei an
                                 seinen Platz.

  shrinkforge -davinci zerlegen DATEI ...
                                 fuer DaVinci Resolve: das Bild unveraendert
                                 als NAME.NoSound.mp4, jede Tonspur so, dass
                                 Resolve sie liest (sonst AAC), Untertitel
                                 gereinigt als .srt - alles neben das Original.
  shrinkforge -davinci zusammen DATEI|ORDNER ...
                                 fuegt Bild, Ton und Untertitel je Film wieder
                                 zu NAME.sub.mkv zusammen (nach den Namen).
                                 Der Reiniger liest untertitel-reiniger.txt
                                 neben der INI.
  shrinkforge -davinci split DATEI ...
                                 verlustfrei 1:1: Bild als NAME.NoSound.mkv
                                 (MP4 bleibt MP4), jede Tonspur in ihrem
                                 eigenen Format (.ac3 .dts .m4a ...), jeder
                                 Untertitel unveraendert (.srt .ass .sup ...).
  shrinkforge -davinci join DATEI|ORDNER ...
                                 fuegt die Teile 1:1 zu NAME.joined.mkv
                                 zusammen, nichts neu gemacht, nichts gereinigt.

  shrinkforge -ini PFAD           andere Einstellungsdatei benutzen.
  shrinkforge -hilfe              diese Uebersicht.

SO ARBEITET ES
  Fuer jede Datei entsteht neben der Quelle ein Unterordner (Voreinstellung
  "output") mit dem Ergebnis. Das Original wandert in "originals".
  Beides laesst sich in der INI aendern.

  Die groessten Dateien kommen zuerst dran - sie bringen den meisten Platz.

  Was drin ist, entscheidet, nicht der Name (mit codec=hevc und
  container=mp4):
    H.265 in MP4         bleibt liegen, nichts zu tun
    H.265 sonst          wird nur umgepackt (Bild bleibt)
    H.264                wird umgewandelt, wenn es mindestens um
                         mindestErsparnisProzent kleiner wird (steht nach
                         der Qualitaetsmessung fest); sonst bleibt das Bild
                         und die Datei heisst danach NAME.h264.mp4
    alles andere (AV1,   wird immer umgewandelt, auch kurze Clips (dann
    MPEG-2, VC-1 ...)    mit festem CRF statt Messung)
  AV1 wird immer H.265 (mit codec=av1: H.265 immer AV1), auch mit
  Halbbildern, mit strengeren Zielen (wechselZielVMAF 96) und hoechstens
  wechselMaxProzent (140 %%) des alten Bildes. Fehlen danach Bilder, bleibt
  das Original und wird beim naechsten Lauf erneut versucht. Ziehst du den
  output-Ordner selbst hinein, bleiben die Ergebnisse darin.
  MP4 wird es nur, wenn nichts verloren geht (DTS-Ton, Bild-Untertitel und
  Schriften passen nicht hinein) - sonst MKV. Vorn kommt immer eine
  AAC-Tonspur dazu. Was schon ein Ergebnis in output hat, wird
  uebersprungen.

  Es rechnet immer nur ein ShrinkForge gleichzeitig. Ziehst du waehrenddessen
  weitere Dateien auf das Symbol, warten sie und kommen danach dran. Ein
  Hintergrundlauf des Zeitplans macht nach seiner aktuellen Datei Platz.

  Jeder Lauf schreibt ein Protokoll nach ~/shrinkforge/protokoll/ (30 Tage).

  Abbrechen: Fenster schliessen oder Strg+C. Das Original bleibt unberuehrt,
  Fertiges bleibt fertig, die angefangene Datei beginnt beim naechsten Mal neu.

EINSTELLUNGEN
  %s
  Fehlt die Datei, wird sie beim ersten Start angelegt.
`, appVersion, standardINIPfad())
}

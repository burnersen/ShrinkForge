// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Alte ffmpeg-Kopien ablösen (seit 1.6.1): FFmpeg bis 9.0.2 hat eine
// Sicherheitslücke (CVE-2026-125178). Die Fassungen vor 1.4.0 haben genau
// solche geladen, und was im Ordner tools liegt, hat sonst immer Vorrang. Darum
// wird eine Kopie, die ShrinkForge selbst geladen hat, einmal durch die
// geprüfte Fassung ersetzt. Selbst Hineingelegtes bleibt: Unter Windows zählt
// nur genau die früher gepinnte Datei (SHA-256), unter Linux nur die
// BtbN-Builds der Zweige, die das Einrichtungs-Skript bis 1.3.0 holte. Die
// Merkdatei sorgt für das "einmal": Wer danach bewusst wieder eine alte
// Fassung hineinlegt, behält sie.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
)

// abgeloestDatei liegt im Ordner tools; installieren.sh kennt sie auch.
const abgeloestDatei = "ffmpeg-abgeloest.txt"

// alteWindowsWerkzeuge: Grösse und SHA-256 von ffmpeg.exe und ffprobe.exe aus
// dem Paket 9.0.2 von gyan.dev, gepinnt von 1.0.0 bis 1.3.0.
var alteWindowsWerkzeuge = map[int64]string{
	227823104: "589e50b766d251afdf181dd664d40bd94407e200b019989fd7468c7d118a28d0",
	227621376: "02264dfa4f56baaa31e443ece8aa16d397f6b008200e7fd184d22b9009e75fd3",
}

// alteLinuxFassung: "ffmpeg version n8.1.2-21-gabc-20261015 ..." von BtbN. Das
// Einrichtungs-Skript nahm 8.1, ohne 8.1 die neueste stabile (damals 9.0).
var alteLinuxFassung = regexp.MustCompile(`^ff(?:mpeg|probe) version n(?:8\.1|9\.0)(?:\.\d+)?-\d+-g[0-9a-f]+-\d{8}\b`)

// werkzeugOrdner ist der Ordner, in den ShrinkForge selbst lädt.
func werkzeugOrdner(iniPfad string) string {
	return filepath.Join(filepath.Dir(iniPfad), "tools")
}

// werkzeugeVeraltet: Im eigenen Ordner liegt noch ein früher geladenes ffmpeg
// oder ffprobe. Ein Pfad, der woanders hinzeigt, gehört dem Nutzer.
func werkzeugeVeraltet(ordner string, e kern.Einstellungen) bool {
	if !werkzeugeLadbar || schonAbgeloest(ordner) {
		return false
	}
	for _, pfad := range []string{e.FFmpegPfad, e.FFprobePfad} {
		if filepath.Dir(filepath.Clean(pfad)) != filepath.Clean(ordner) {
			return false
		}
	}
	return altesWerkzeug(e.FFmpegPfad) || altesWerkzeug(e.FFprobePfad)
}

func altesWerkzeug(pfad string) bool {
	if runtime.GOOS == "windows" {
		return bekannteDatei(pfad, alteWindowsWerkzeuge)
	}
	b := exec.Command(pfad, "-version")
	ohneFenster(b)
	aus, err := b.Output()
	return err == nil && alteLinuxFassung.Match(aus)
}

// bekannteDatei rechnet die Prüfsumme nur, wenn schon die Grösse passt.
func bekannteDatei(pfad string, bekannt map[int64]string) bool {
	info, err := os.Stat(pfad)
	if err != nil {
		return false
	}
	soll, ok := bekannt[info.Size()]
	if !ok {
		return false
	}
	datei, err := os.Open(pfad)
	if err != nil {
		return false
	}
	defer datei.Close()
	summe := sha256.New()
	if _, err := io.Copy(summe, datei); err != nil {
		return false
	}
	return hex.EncodeToString(summe.Sum(nil)) == soll
}

func schonAbgeloest(ordner string) bool {
	_, err := os.Stat(filepath.Join(ordner, abgeloestDatei))
	return err == nil
}

func abgeloestMerken(ordner string) error {
	return os.WriteFile(filepath.Join(ordner, abgeloestDatei),
		[]byte("ShrinkForge hat hier FFmpeg "+geprueftFassung+" abgelegt und tauscht ab jetzt nichts mehr von selbst aus.\n"), 0o644)
}

// alteWerkzeugeErsetzen gilt für Läufe im Terminal und den Zeitplan; auf der
// Seite stösst app.js dasselbe an und zeigt den Fortschritt. Geht es nicht
// (kein Netz, Datei in Benutzung), läuft es mit der alten weiter, und der
// nächste Start versucht es wieder.
func alteWerkzeugeErsetzen(iniPfad string, e kern.Einstellungen) {
	if !werkzeugeVeraltet(werkzeugOrdner(iniPfad), e) {
		return
	}
	fmt.Printf("Das alte ffmpeg hat eine Sicherheitsluecke und wird durch %s ersetzt ...\n", ffmpegFassung)
	if err := (&programmAnbindung{iniPfad: iniPfad}).WerkzeugeLaden(context.Background(), nil); err != nil {
		fmt.Printf("  Das ging nicht (%v), der naechste Start versucht es wieder.\n", err)
		return
	}
	fmt.Println("  Erledigt.")
}

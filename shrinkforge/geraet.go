// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Was die Oberfläche oben über den Rechner zeigt (seit 1.2.0, wie die
// Kärtchen von NVENCForgeGUI) und das Herunterfahren nach einem Lauf.

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// karteText fragt nvidia-smi nach Name, Treiber und Speicher der Karte.
// Leer, wenn es keine NVIDIA-Karte (oder kein nvidia-smi) gibt.
var karteText = sync.OnceValue(func() string {
	ctx, fertig := context.WithTimeout(context.Background(), 5*time.Second)
	defer fertig()
	b := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=name,driver_version,memory.total", "--format=csv,noheader,nounits")
	ohneFenster(b)
	aus, err := b.Output()
	if err != nil {
		return ""
	}
	return karteAusNvidiaSmi(string(aus))
})

// karteAusNvidiaSmi macht aus "NVIDIA GeForce RTX 4070, 581.57, 12282" die
// Zeile "NVIDIA GeForce RTX 4070 · Treiber 581.57 · 12 GB" (nur die erste Karte).
func karteAusNvidiaSmi(aus string) string {
	zeile, _, _ := strings.Cut(strings.TrimSpace(aus), "\n")
	teile := strings.Split(zeile, ",")
	if len(teile) < 2 || strings.TrimSpace(teile[0]) == "" {
		return ""
	}
	text := strings.TrimSpace(teile[0]) + " · Treiber " + strings.TrimSpace(teile[1])
	if len(teile) >= 3 {
		var mb int
		if _, err := fmt.Sscan(strings.TrimSpace(teile[2]), &mb); err == nil && mb > 0 {
			text += fmt.Sprintf(" · %d GB", (mb+512)/1024)
		}
	}
	return text
}

// herunterfahrenBefehl schaltet den Rechner sofort aus. Die Minute zum
// Abbrechen zählt die Oberfläche selbst.
func herunterfahrenBefehl() (*exec.Cmd, error) {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("shutdown", "/s", "/t", "0"), nil
	case "linux":
		return exec.Command("systemctl", "poweroff"), nil
	}
	return nil, errors.New("Herunterfahren kann ShrinkForge auf diesem System nicht")
}

// fassungMuster findet 9.0.2 in "ffmpeg version n9.0.2-39-g..." (BtbN) und
// "ffmpeg version 9.0.2-full_build-www.gyan.dev".
var fassungMuster = regexp.MustCompile(`^ffmpeg version n?(\d+\.\d+(?:\.\d+)?)`)

// ffmpegFassungLesen fragt ffmpeg nach seiner Fassung (für die Pille oben);
// leer, wenn es nichts Lesbares sagt.
func ffmpegFassungLesen(ffmpegPfad string) string {
	b := exec.Command(ffmpegPfad, "-hide_banner", "-version")
	ohneFenster(b)
	aus, err := b.Output()
	if err != nil {
		return ""
	}
	return fassungAusText(string(aus))
}

func fassungAusText(text string) string {
	if m := fassungMuster.FindStringSubmatch(strings.TrimSpace(text)); m != nil {
		return m[1]
	}
	return ""
}

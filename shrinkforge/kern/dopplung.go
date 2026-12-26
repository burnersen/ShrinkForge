// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Doppelte Bilder entfernen (seit 1.6.0, Nutzerwunsch 24.12.2026): Ein Film
// mit 24 Bildern je Sekunde, den jemand auf 30 aufgeblasen hat, zeigt jedes
// fünfte Bild zweimal und ruckelt deshalb bei jedem Schwenk. Umwandeln ist
// die einzige Gelegenheit, das loszuwerden: Der Filter decimate lässt aus
// jeder Gruppe das doppelte Bild weg.
//
// decimate zählt die Bilder und rechnet ihre Zeiten daraus aus. Fehlen in
// der Quelle irgendwo Bilder, liefe der Ton danach davon (gemessen: 2 s Loch,
// 2 s Versatz). Darum steht fps davor: Der Filter füllt Löcher auf und lässt
// eine heile Quelle, wie sie ist.

import (
	"fmt"
	"math"
)

// Dopplung sagt, dass von Takt Bildern immer eines doppelt ist. FPS sind die
// Bilder je Sekunde der Quelle (mit den doppelten).
type Dopplung struct {
	Takt int
	FPS  float64
}

// Gesetzt sagt, ob es doppelte Bilder gibt.
func (d Dopplung) Gesetzt() bool { return d.Takt > 1 && d.Takt <= 25 && d.FPS > 0 }

// Nachher sind die Bilder je Sekunde ohne die doppelten.
func (d Dopplung) Nachher() float64 {
	if !d.Gesetzt() {
		return d.FPS
	}
	return d.FPS * float64(d.Takt-1) / float64(d.Takt)
}

// Filter ist der ffmpeg-Filter dafür.
func (d Dopplung) Filter() string {
	return fmt.Sprintf("fps=%s,decimate=cycle=%d", bildrateBruch(d.FPS), d.Takt)
}

// bildrateBruch schreibt 29,97 als 30000/1001: Gerundet liefe der Ton über
// einen Spielfilm hinweg langsam davon.
func bildrateBruch(fps float64) string {
	ganz := math.Round(fps)
	if math.Abs(fps-ganz) < 0.002 {
		return fmt.Sprintf("%.0f", ganz)
	}
	if oben := math.Round(fps*1001/1000) * 1000; math.Abs(fps-oben/1001) < 0.002 {
		return fmt.Sprintf("%.0f/1001", oben)
	}
	return zahlText(fps)
}

// ErgebnisFPS sind die Bilder je Sekunde des Ergebnisses.
func (v VideoInfo) ErgebnisFPS() float64 {
	if v.Dopplung.Gesetzt() {
		return v.Dopplung.Nachher()
	}
	return v.FPS
}

// ergebnisBilder: so viele Bilder bleiben von bilder übrig.
func (v VideoInfo) ergebnisBilder(bilder int) int {
	if !v.Dopplung.Gesetzt() {
		return bilder
	}
	return int(math.Round(float64(bilder) * float64(v.Dopplung.Takt-1) / float64(v.Dopplung.Takt)))
}

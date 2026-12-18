// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

// Package papierkorb legt eine Datei in den Papierkorb des Systems (seit
// 1.2.0, wie retireMode=recyclebin in NVENCForge): unter Windows in den
// Papierkorb des Laufwerks, unter Linux in den des Benutzers
// (freedesktop.org, ~/.local/share/Trash), den Dateimanager und Desktop zeigen.
//
// Wo es keinen Papierkorb gibt oder er die Datei nicht aufnehmen kann
// (Netz- und Cloud-Laufwerke, Sticks, eine andere Platte als die des
// Benutzers unter Linux, eine Datei grösser als der Papierkorb), kommt
// ErrKeiner, und die Datei ist unberührt. Was dann geschieht, entscheidet
// der Aufrufer.
package papierkorb

import "errors"

// ErrKeiner: hier gibt es keinen Papierkorb für diese Datei; sie liegt noch da.
var ErrKeiner = errors.New("kein Papierkorb für diese Datei")

// Wegwerfen legt die Datei pfad in den Papierkorb. nil heisst: sie ist dort.
func Wegwerfen(pfad string) error {
	return wegwerfen(pfad)
}

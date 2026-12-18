// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !linux

package kern

import "os/exec"

// Autogroups gibt es nur unter Linux (vorrang_linux.go). Diese Fassung dient
// nur dazu, dass sich der Quelltext auf dem Entwicklungsrechner übersetzen lässt.
func SitzungZurueckstellen() (zurueck func()) { return func() {} }

// EigeneSitzung gibt es nur unter Linux (vorrang_linux.go); unter Windows
// läuft jedes Kind ohnehin mit niedrigster Priorität (befehl_windows.go).
func EigeneSitzung(*exec.Cmd) {}

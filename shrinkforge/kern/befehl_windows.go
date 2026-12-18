// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package kern

import (
	"os/exec"
	"syscall"
)

// Aus der Windows-API (CreateProcess, dwCreationFlags).
const (
	createNoWindow    = 0x08000000
	idlePriorityClass = 0x00000040
)

// systemAnpassen: kein Konsolenfenster (ein Programm ohne Konsole bekäme
// sonst für jedes ffmpeg eines), und niedrigste Priorität wie unter Linux
// mit nice und chrt (schonenderBefehl): Wer am Rechner arbeitet, hat Vorrang.
func systemAnpassen(b *exec.Cmd) {
	b.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow | idlePriorityClass}
}

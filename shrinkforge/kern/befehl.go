// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Jeder Kindprozess des Kerns entsteht in kindBefehl (seit 0.28.0). Ein
// Programm, das den Kern einbindet, kann dort eingreifen: CryptBridge-v2
// legt die Läufe unter Windows in ein Job-Objekt, damit sie mit dem Programm
// enden, und gibt ihnen unter Linux eine eigene, zurückgestellte Sitzung
// (EigeneSitzung), weil sein eigener Prozess Vorrang behalten muss: Er
// streamt, während umgewandelt wird. Unter Windows läuft jedes Kind ohne
// Konsolenfenster und mit niedrigster Priorität (befehl_windows.go).

import (
	"context"
	"os/exec"
)

// BefehlAnpassen wird vor dem Start jedes Kindprozesses gerufen, nil heisst
// nichts. lang sagt, ob es ein langer Lauf ist, der schonend rechnen soll
// (schonenderBefehl: Umwandeln, Umpacken, Proben, VMAF-Messung), und keine
// der kurzen Abfragen, die nach Sekunden enden. Einmal setzen, bevor der
// Kern zum ersten Mal etwas startet.
var BefehlAnpassen func(b *exec.Cmd, lang bool)

// BefehlGestartet wird gleich nach dem Start der langen Läufe gerufen, nil
// heisst nichts. Einmal setzen wie oben.
var BefehlGestartet func(*exec.Cmd)

// kindBefehl baut einen Kindprozess für eine kurze Abfrage, wie
// exec.CommandContext, mit den Anpassungen des Systems und des Programms.
func kindBefehl(ctx context.Context, programm string, args ...string) *exec.Cmd {
	return neuerBefehl(ctx, false, programm, args...)
}

// neuerBefehl baut jeden Kindprozess; lang siehe BefehlAnpassen.
func neuerBefehl(ctx context.Context, lang bool, programm string, args ...string) *exec.Cmd {
	b := exec.CommandContext(ctx, programm, args...)
	systemAnpassen(b)
	if BefehlAnpassen != nil {
		BefehlAnpassen(b, lang)
	}
	return b
}

// starten startet einen langen Lauf und meldet ihn BefehlGestartet.
func starten(b *exec.Cmd) error {
	if err := b.Start(); err != nil {
		return err
	}
	if BefehlGestartet != nil {
		BefehlGestartet(b)
	}
	return nil
}

// laufen ist starten und warten, wie exec.Cmd.Run.
func laufen(b *exec.Cmd) error {
	if err := starten(b); err != nil {
		return err
	}
	return b.Wait()
}

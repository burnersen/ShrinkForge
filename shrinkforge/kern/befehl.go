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
	"bufio"
	"context"
	"io"
	"os/exec"
	"sync"
	"time"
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

// BefehlLesen (seit 1.6.0) führt einen langen Lauf aus und reicht jede Zeile
// weiter, die er schreibt; fehlerausgabe sagt, woher sie kommt. zeile wird
// nie zweimal zugleich gerufen. Für Programme, die mit den Werkzeugen des
// Kerns eigene Arbeit tun (Paket repair).
func BefehlLesen(ctx context.Context, programm string, args []string, zeile func(fehlerausgabe bool, text string)) error {
	b := schonenderBefehl(ctx, programm, args...)
	b.WaitDelay = 10 * time.Second
	aus, err := b.StdoutPipe()
	if err != nil {
		return err
	}
	fehler, err := b.StderrPipe()
	if err != nil {
		return err
	}
	if err := starten(b); err != nil {
		return err
	}
	var mu sync.Mutex
	zu := false // nach dem Ende ruft niemand mehr zeile
	var beide sync.WaitGroup
	lesen := func(r io.Reader, fehlerausgabe bool) {
		defer beide.Done()
		leser := bufio.NewScanner(r)
		leser.Buffer(make([]byte, 64<<10), 16<<20)
		for leser.Scan() {
			mu.Lock()
			if !zu {
				zeile(fehlerausgabe, leser.Text())
			}
			mu.Unlock()
		}
		// Eine übergrosse Zeile beendet das Lesen; der Rest muss trotzdem
		// abfliessen, sonst wartet das Kind ewig.
		_, _ = io.Copy(io.Discard, r)
	}
	beide.Add(2)
	go lesen(aus, false)
	go lesen(fehler, true)
	gelesen := make(chan struct{})
	go func() { beide.Wait(); close(gelesen) }()
	select {
	case <-gelesen:
	case <-ctx.Done():
		// Das Programm selbst ist dann beendet. Hat es ein eigenes Kind, hält
		// das die Leitungen offen; darauf wird nicht gewartet.
		select {
		case <-gelesen:
		case <-time.After(nachlauf):
		}
	}
	err = b.Wait() // schliesst die Leitungen
	mu.Lock()
	zu = true
	mu.Unlock()
	return err
}

// nachlauf: so lange darf nach einem Abbruch noch etwas aus den Leitungen
// kommen.
const nachlauf = 2 * time.Second

// laufen ist starten und warten, wie exec.Cmd.Run.
func laufen(b *exec.Cmd) error {
	if err := starten(b); err != nil {
		return err
	}
	return b.Wait()
}

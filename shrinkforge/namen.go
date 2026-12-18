// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Die Regeln der Ergebnisnamen stehen seit 0.28.0 im Paket namen
// (namen/namen.go), damit CryptBridge-v2 genau dieselben nutzt.

import (
	"github.com/burnersen/ShrinkForge/shrinkforge/kern"
	"github.com/burnersen/ShrinkForge/shrinkforge/namen"
)

// namenBereinigen: siehe namen.Bereinigen.
func namenBereinigen(ohneEndung string) string { return namen.Bereinigen(ohneEndung) }

// namensRegeln sind die Namensregeln mit der Filterliste der INI
// (namensfilter, seit 0.28.0).
func namensRegeln(e kern.Einstellungen) namen.Regeln { return namen.Regeln{Filter: e.NamensFilter} }

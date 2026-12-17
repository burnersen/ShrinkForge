// CloudForge (https://github.com/burnersen/cloudForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

// Die Regeln der Ergebnisnamen stehen seit 0.28.0 im Paket namen
// (namen/namen.go), damit CryptBridge-v2 genau dieselben nutzt.

import "github.com/burnersen/cloudForge/cloudforge/namen"

// namenBereinigen: siehe namen.Bereinigen.
func namenBereinigen(ohneEndung string) string { return namen.Bereinigen(ohneEndung) }

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

import "os"

// erstelldatumUebernehmen: Linux kennt kein setzbares Erstelldatum.
func erstelldatumUebernehmen(os.FileInfo, string) error { return nil }

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

// langerPfad: Kurznamen (8.3) gibt es nur unter Windows.
func langerPfad(pfad string) string { return pfad }

func kurzerPfad(pfad string) string { return "" }

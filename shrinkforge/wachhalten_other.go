// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows && !linux

package main

// wachHalten: auf anderen Systemen nichts (siehe wachhalten_windows.go).
func wachHalten(abbrechen func()) (loslassen func()) { return func() {} }

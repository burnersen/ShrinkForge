// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows && !linux

package papierkorb

func wegwerfen(string) error { return ErrKeiner }

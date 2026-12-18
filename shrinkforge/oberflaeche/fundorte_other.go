// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package oberflaeche

import "context"

// systemFundorte: außerhalb von Windows gibt es keinen Explorer zu fragen;
// gesucht wird in den üblichen Ordnern (heimOrdner) und dem der Seite.
func systemFundorte(context.Context) Fundorte { return Fundorte{} }

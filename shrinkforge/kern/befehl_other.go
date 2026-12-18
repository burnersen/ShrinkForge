// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package kern

import "os/exec"

// systemAnpassen: unter Linux sorgt schonenderBefehl für die Priorität.
func systemAnpassen(*exec.Cmd) {}

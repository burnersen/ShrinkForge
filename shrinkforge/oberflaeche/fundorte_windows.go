// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

import (
	"context"
	"encoding/base64"
	"os/exec"
	"syscall"
	"unicode/utf16"
)

// explorerSkript nennt die markierten Dateien und die Ordner aller offenen
// Explorer-Fenster (Shell.Application), dazu Desktop, Videos und Dokumente,
// wie Windows sie kennt (auch wenn OneDrive den Desktop verlegt hat).
const explorerSkript = `$ErrorActionPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$auswahl = @(); $ordner = @()
foreach ($w in (New-Object -ComObject Shell.Application).Windows()) {
  $d = $w.Document
  if ($d -and $d.Folder) {
    $ordner += [string]$d.Folder.Self.Path
    foreach ($i in $d.SelectedItems()) { $auswahl += [string]$i.Path }
  }
}
foreach ($k in 'Desktop', 'CommonDesktopDirectory', 'MyVideos', 'MyDocuments') { $ordner += [Environment]::GetFolderPath($k) }
ConvertTo-Json -Compress -InputObject @{ auswahl = [string[]]$auswahl; ordner = [string[]]$ordner }`

const keinFensterFlag = 0x08000000 // CREATE_NO_WINDOW

func systemFundorte(ctx context.Context) Fundorte {
	kodiert := utf16.Encode([]rune(explorerSkript))
	bytes := make([]byte, 0, 2*len(kodiert))
	for _, z := range kodiert {
		bytes = append(bytes, byte(z), byte(z>>8))
	}
	b := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-EncodedCommand", base64.StdEncoding.EncodeToString(bytes))
	b.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: keinFensterFlag}
	aus, err := b.Output()
	if err != nil {
		return Fundorte{}
	}
	return fundorteLesen(aus)
}

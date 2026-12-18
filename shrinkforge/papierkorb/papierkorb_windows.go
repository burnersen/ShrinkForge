// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package papierkorb

// Der Papierkorb von Windows, übernommen aus NVENCForge (SysUtils.go,
// sendToRecycleBin): erst prüfen, ob das Laufwerk die Datei aufnehmen kann,
// denn ist sie grösser als sein Papierkorb, löscht SHFileOperation mit
// FOF_NOCONFIRMATION lautlos endgültig. Danach nachsehen, ob sie wirklich
// angekommen ist.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	foDelete       = 0x0003
	fofSilent      = 0x0004
	fofNoConfirm   = 0x0010
	fofAllowUndo   = 0x0040
	fofNoErrorUI   = 0x0400
	driveRemovable = 2
	driveRemote    = 4
	driveCDROM     = 5
	korbSchluessel = `SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\BitBucket\Volume\`
	bytesJeMB      = 1024 * 1024
)

var (
	shell32              = syscall.NewLazyDLL("shell32.dll")
	procSHFileOperation  = shell32.NewProc("SHFileOperationW")
	procSHQueryRecycle   = shell32.NewProc("SHQueryRecycleBinW")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procVolumePathName   = kernel32.NewProc("GetVolumePathNameW")
	procVolumeNameForMnt = kernel32.NewProc("GetVolumeNameForVolumeMountPointW")
	procDriveType        = kernel32.NewProc("GetDriveTypeW")
)

// shFileOpStruct ist SHFILEOPSTRUCTW auf 64 Bit (x64 und ARM64).
type shFileOpStruct struct {
	hwnd                  uintptr
	wFunc                 uint32
	_                     uint32
	pFrom                 uintptr
	pTo                   uintptr
	fFlags                uint16
	_                     uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     uintptr
}

// shQueryRBInfo ist SHQUERYRBINFO.
type shQueryRBInfo struct {
	cbSize  uint32
	_       uint32
	groesse int64
	anzahl  int64
}

// Die Grössen müssen stimmen, sonst bricht der Bau ab.
var (
	_ [unsafe.Sizeof(shFileOpStruct{}) - 56]byte
	_ [56 - unsafe.Sizeof(shFileOpStruct{})]byte
	_ [unsafe.Sizeof(shQueryRBInfo{}) - 24]byte
	_ [24 - unsafe.Sizeof(shQueryRBInfo{})]byte
)

func wegwerfen(pfad string) error {
	abs, err := filepath.Abs(pfad)
	if err != nil {
		return err
	}
	abs = strings.TrimPrefix(abs, `\\?\`)
	groesse := int64(-1)
	if info, err := os.Stat(abs); err == nil {
		groesse = info.Size()
	}
	wurzel, ok := aufnehmbar(abs, groesse)
	if !ok {
		return ErrKeiner
	}
	vorher, vorherOK := korbStand(wurzel)

	von, err := syscall.UTF16FromString(abs)
	if err != nil {
		return err
	}
	von = append(von, 0) // doppelt null-terminiert
	op := shFileOpStruct{wFunc: foDelete, pFrom: uintptr(unsafe.Pointer(&von[0])),
		fFlags: fofNoConfirm | fofSilent | fofAllowUndo | fofNoErrorUI}
	ret, _, _ := procSHFileOperation.Call(uintptr(unsafe.Pointer(&op)))
	runtime.KeepAlive(von)
	if ret != 0 || op.fAnyOperationsAborted != 0 {
		if _, err := os.Stat(abs); err == nil {
			return ErrKeiner // nichts geschehen
		}
		return fmt.Errorf("SHFileOperation: Code %d", ret)
	}
	if vorherOK {
		if nachher, ok := korbStand(wurzel); ok && nachher.anzahl <= vorher.anzahl && nachher.groesse <= vorher.groesse {
			return errors.New("gelöscht, aber nicht im Papierkorb angekommen")
		}
	}
	return nil
}

// aufnehmbar: kann der Papierkorb des Laufwerks die Datei nehmen? Wo
// Windows keine Auskunft gibt, wird es versucht (die Nachkontrolle fängt den
// Rest).
func aufnehmbar(abs string, groesse int64) (wurzel string, ok bool) {
	if strings.HasPrefix(abs, `\\`) {
		return "", false // Netzwerkpfad
	}
	wurzel, err := laufwerkWurzel(abs)
	if err != nil {
		return "", true
	}
	if w, err := syscall.UTF16PtrFromString(wurzel); err == nil {
		switch art, _, _ := procDriveType.Call(uintptr(unsafe.Pointer(w))); art {
		case driveRemovable, driveRemote, driveCDROM:
			return wurzel, false
		}
	}
	schluessel, err := volumeSchluessel(wurzel)
	if err != nil {
		return wurzel, true
	}
	if aus, ok := dword(schluessel, "NukeOnDelete"); ok && aus == 1 {
		return wurzel, false
	}
	if mb, ok := dword(schluessel, "MaxCapacity"); ok && groesse >= 0 && groesse > int64(mb)*bytesJeMB {
		return wurzel, false
	}
	return wurzel, true
}

func laufwerkWurzel(abs string) (string, error) {
	p, err := syscall.UTF16PtrFromString(abs)
	if err != nil {
		return "", err
	}
	puffer := make([]uint16, syscall.MAX_PATH+1)
	ret, _, err := procVolumePathName.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&puffer[0])), uintptr(len(puffer)))
	if ret == 0 {
		return "", err
	}
	return syscall.UTF16ToString(puffer), nil
}

func volumeSchluessel(wurzel string) (string, error) {
	p, err := syscall.UTF16PtrFromString(wurzel)
	if err != nil {
		return "", err
	}
	puffer := make([]uint16, 64)
	ret, _, err := procVolumeNameForMnt.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&puffer[0])), uintptr(len(puffer)))
	if ret == 0 {
		return "", err
	}
	guid := strings.TrimSuffix(strings.TrimPrefix(syscall.UTF16ToString(puffer), `\\?\`), `\`)
	return korbSchluessel + strings.TrimPrefix(guid, "Volume"), nil
}

func dword(schluessel, name string) (uint32, bool) {
	k, err := syscall.UTF16PtrFromString(schluessel)
	if err != nil {
		return 0, false
	}
	var h syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, k, 0, syscall.KEY_READ, &h) != nil {
		return 0, false
	}
	defer syscall.RegCloseKey(h)
	n, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0, false
	}
	var typ, wert uint32
	groesse := uint32(4)
	if syscall.RegQueryValueEx(h, n, nil, &typ, (*byte)(unsafe.Pointer(&wert)), &groesse) != nil || typ != syscall.REG_DWORD {
		return 0, false
	}
	return wert, true
}

func korbStand(wurzel string) (shQueryRBInfo, bool) {
	info := shQueryRBInfo{cbSize: uint32(unsafe.Sizeof(shQueryRBInfo{}))}
	if wurzel == "" {
		return info, false
	}
	p, err := syscall.UTF16PtrFromString(wurzel)
	if err != nil {
		return info, false
	}
	ret, _, _ := procSHQueryRecycle.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&info)))
	return info, ret == 0
}

// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

//go:build windows

package main

// Wach halten (seit 1.4.0, Nutzerwunsch 18.12.2026: solange umgewandelt
// wird, darf nichts den Lauf beenden, ausser man will es selbst):
//
//   - Ruhezustand: eine Energie-Anforderung "System gebraucht" (wie ein
//     Videoplayer). Der Bildschirm darf trotzdem ausgehen. powercfg /requests
//     zeigt sie mit dem Grund an.
//   - Abmelden, Neustart, Herunterfahren: ein unsichtbares Fenster sagt
//     Windows "noch nicht" (WM_QUERYENDSESSION) und nennt den Grund
//     (ShutdownBlockReasonCreate). Windows zeigt ihn an, und der Mensch
//     entscheidet; wählt er "Trotzdem", wird der Lauf geordnet abgebrochen
//     (das Original bleibt).
//
// Klappt etwas davon nicht, läuft alles wie vorher weiter: Wach halten ist
// eine Hilfe, nie ein Grund, nicht umzuwandeln.

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	procPowerCreateRequest   = kernel32.NewProc("PowerCreateRequest")
	procPowerSetRequest      = kernel32.NewProc("PowerSetRequest")
	procPowerClearRequest    = kernel32.NewProc("PowerClearRequest")
	procCloseHandle          = kernel32.NewProc("CloseHandle")
	procGetModuleHandle      = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassEx      = user32.NewProc("RegisterClassExW")
	procCreateWindowEx       = user32.NewProc("CreateWindowExW")
	procDefWindowProc        = user32.NewProc("DefWindowProcW")
	procDestroyWindow        = user32.NewProc("DestroyWindow")
	procGetMessage           = user32.NewProc("GetMessageW")
	procDispatchMessage      = user32.NewProc("DispatchMessageW")
	procPostMessage          = user32.NewProc("PostMessageW")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procShutdownBlockCreate  = user32.NewProc("ShutdownBlockReasonCreate")
	procShutdownBlockDestroy = user32.NewProc("ShutdownBlockReasonDestroy")
)

const (
	wmDestroy         = 0x0002
	wmClose           = 0x0010
	wmQueryEndSession = 0x0011
	wmEndSession      = 0x0016

	powerRequestSystemRequired = 1
	powerRequestSimpleString   = 0x1
)

// wachGrund steht in der Windows-Anzeige ("Diese Apps verhindern ...") und
// in powercfg /requests.
const wachGrund = "ShrinkForge wandelt noch Videos um. Beim Fortfahren wird der Lauf abgebrochen, die Originale bleiben."

type grundKontext struct {
	Version uint32
	Flags   uint32
	Text    *uint16
}

type fensterKlasse struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type fensterNachricht struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

var (
	// Windows behält jeden Rückruf bis zum Ende; darum nur einen, für alle
	// Läufe dieses Prozesses. abbruchMu schützt, wen er beim Abmelden ruft.
	fensterRueckruf     uintptr
	fensterRueckrufEins sync.Once
	abbruchMu           sync.Mutex
	beimAbmelden        func()
)

func fensterAblauf(hwnd, nachricht, wparam, lparam uintptr) uintptr {
	switch nachricht {
	case wmQueryEndSession:
		return 0 // noch nicht: Windows zeigt den Grund, der Mensch entscheidet
	case wmEndSession:
		if wparam != 0 {
			abbruchMu.Lock()
			f := beimAbmelden
			abbruchMu.Unlock()
			if f != nil {
				f()
			}
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, nachricht, wparam, lparam)
	return r
}

// wachHalten hält den Rechner wach und das Abmelden auf, bis die
// zurückgegebene Funktion gerufen wird. abbrechen wird gerufen, wenn
// Windows trotzdem beendet.
func wachHalten(abbrechen func()) (loslassen func()) {
	grund, err := syscall.UTF16PtrFromString(wachGrund)
	if err != nil {
		return func() {}
	}

	var anforderung uintptr
	if procPowerCreateRequest.Find() == nil {
		k := grundKontext{Flags: powerRequestSimpleString, Text: grund}
		h, _, _ := procPowerCreateRequest.Call(uintptr(unsafe.Pointer(&k)))
		if h != 0 && h != ^uintptr(0) {
			if r, _, _ := procPowerSetRequest.Call(h, powerRequestSystemRequired); r != 0 {
				anforderung = h
			} else {
				procCloseHandle.Call(h)
			}
		}
	}

	abbruchMu.Lock()
	beimAbmelden = abbrechen
	abbruchMu.Unlock()

	fenster := make(chan uintptr, 1)
	fertig := make(chan struct{})
	go func() {
		defer close(fertig)
		// Fenster und ihre Nachrichten gehören zu einem Faden.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hwnd := verstecktesFenster()
		fenster <- hwnd
		if hwnd == 0 {
			return
		}
		procShutdownBlockCreate.Call(hwnd, uintptr(unsafe.Pointer(grund)))
		var n fensterNachricht
		for {
			r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&n)), 0, 0, 0)
			if r == 0 || r == ^uintptr(0) {
				break
			}
			procDispatchMessage.Call(uintptr(unsafe.Pointer(&n)))
		}
	}()
	hwnd := <-fenster

	var einmal sync.Once
	return func() {
		einmal.Do(func() {
			if hwnd != 0 {
				procShutdownBlockDestroy.Call(hwnd)
				procPostMessage.Call(hwnd, wmClose, 0, 0)
				<-fertig
			}
			abbruchMu.Lock()
			beimAbmelden = nil
			abbruchMu.Unlock()
			if anforderung != 0 {
				procPowerClearRequest.Call(anforderung, powerRequestSystemRequired)
				procCloseHandle.Call(anforderung)
			}
			runtime.KeepAlive(grund)
		})
	}
}

// verstecktesFenster legt ein Fenster an, das nie gezeigt wird. Es muss ein
// echtes (kein reines Nachrichten-) Fenster sein: nur solche fragt Windows
// beim Abmelden.
func verstecktesFenster() uintptr {
	klasse, _ := syscall.UTF16PtrFromString("ShrinkForgeWach")
	titel, _ := syscall.UTF16PtrFromString("ShrinkForge")
	if klasse == nil || titel == nil {
		return 0
	}
	instanz, _, _ := procGetModuleHandle.Call(0)
	fensterRueckrufEins.Do(func() {
		fensterRueckruf = syscall.NewCallback(fensterAblauf)
		k := fensterKlasse{WndProc: fensterRueckruf, Instance: instanz, ClassName: klasse}
		k.Size = uint32(unsafe.Sizeof(k))
		procRegisterClassEx.Call(uintptr(unsafe.Pointer(&k)))
	})
	hwnd, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(klasse)), uintptr(unsafe.Pointer(titel)),
		0, 0, 0, 0, 0, 0, 0, instanz, 0)
	return hwnd
}

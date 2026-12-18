// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"testing"
)

func TestKarteAusNvidiaSmi(t *testing.T) {
	faelle := map[string]string{
		"NVIDIA GeForce RTX 4070, 581.57, 12282\n":                     "NVIDIA GeForce RTX 4070 · Treiber 581.57 · 12 GB",
		"NVIDIA GeForce GTX 1060 6GB, 535.183, 6144\nTesla T4, 1, 1\n": "NVIDIA GeForce GTX 1060 6GB · Treiber 535.183 · 6 GB",
		"Quadro P400, 470.1, [N/A]":                                    "Quadro P400 · Treiber 470.1",
		"":                                                             "",
		"No devices were found":                                        "",
	}
	for ein, want := range faelle {
		if got := karteAusNvidiaSmi(ein); got != want {
			t.Errorf("%q: %q, erwartet %q", ein, got, want)
		}
	}
}

func TestHerunterfahrenBefehl(t *testing.T) {
	b, err := herunterfahrenBefehl()
	if err != nil {
		t.Skip(err)
	}
	if len(b.Args) < 2 {
		t.Errorf("Befehl %v", b.Args)
	}
}

func TestFFmpegFassung(t *testing.T) {
	for text, want := range map[string]string{
		"ffmpeg version n9.0.2-39-g1a2b3c-20261031 Copyright (c) 2000-2026": "9.0.2",
		"ffmpeg version 9.0.2-full_build-www.gyan.dev Copyright":            "9.0.2",
		"ffmpeg version 8.1 Copyright":                                      "8.1",
		"ffmpeg version N-12345-gabcdef Copyright":                          "",
		"": "",
	} {
		if got := fassungAusText(text); got != want {
			t.Errorf("%q: %q, will %q", text, got, want)
		}
	}
	if os.Getenv("SHRINKFORGE_TEST_FFMPEG") != "" && ffmpegFassungLesen(os.Getenv("SHRINKFORGE_TEST_FFMPEG")) == "" {
		t.Error("echtes ffmpeg nennt keine Fassung")
	}
}

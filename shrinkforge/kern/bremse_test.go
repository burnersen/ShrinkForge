// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"strings"
	"testing"
)

// kartenSuche: H.265 auf der Karte mit ihrer Skala (26/30 in 20 bis 34).
func kartenSuche(ziel float64, punkte map[int]float64) *crfSuche {
	s := testSuche(ziel, [2]int{26, 30}, nil)
	s.e.Codec = CodecHEVC
	s.e.HEVCEncoderAktiv = encoderNVENC
	s.e.CRFMin, s.e.CRFMax = 20, 34
	s.probe = protokollKurve(punkte, 0.93)
	return s
}

func gemesseneCRF(a AutoCQErgebnis) []int {
	var crf []int
	for _, m := range a.Messungen {
		crf = append(crf, m.CRF)
	}
	return crf
}

// Eine schwere Szene: der Anker verfehlt das Ziel knapp, zwei Stufen tiefer
// hält es. Bis 0.29.0 blieb es beim Anker (unter dem Ziel).
func TestUnterAnkerFindetDasZiel(t *testing.T) {
	s := kartenSuche(95, map[int]float64{20: 97.6, 23: 96.4, 24: 95.4, 25: 94.9, 26: 94.4, 30: 92.0, 34: 89})
	a, err := s.suchen()
	if err != nil {
		t.Fatal(err)
	}
	if a.CRF != 24 || !a.ZielErreichbar {
		t.Errorf("CRF 24 hält das Ziel, bekommen CRF %d (erreichbar %v), gemessen %v", a.CRF, a.ZielErreichbar, gemesseneCRF(a))
	}
}

// Sparbremse: eine Stufe tiefer bringt messbar etwas, aber zu wenig (0,2
// VMAF, die Karte verlangt 0,3) — der Anker bleibt, ohne Aufstieg.
func TestSparbremseBehaeltDenAnker(t *testing.T) {
	s := kartenSuche(95, map[int]float64{20: 95.2, 25: 94.2, 26: 94.0, 30: 91.6, 34: 89})
	a, err := s.suchen()
	if err != nil {
		t.Fatal(err)
	}
	if a.CRF != 26 || a.ZielErreichbar {
		t.Errorf("der Anker CRF 26 bleibt (unter dem Ziel), bekommen CRF %d (erreichbar %v)", a.CRF, a.ZielErreichbar)
	}
	if got := gemesseneCRF(a); len(got) != 3 {
		t.Errorf("drei Messungen erwartet (Anker, Anker, eine darunter), bekommen %v", got)
	}
	if !strings.Contains(a.Hinweis, "lohnt den Platz nicht") {
		t.Errorf("der Hinweis soll sagen, warum: %q", a.Hinweis)
	}
}

// Sättigung: unter dem Anker bringt eine Stufe fast nichts — die Kurve ist
// tot, dann wie bisher der Plateau-Weg (er darf von dort aufsteigen).
func TestSaettigungFuehrtZumPlateau(t *testing.T) {
	s := kartenSuche(95, map[int]float64{20: 94.3, 25: 94.05, 26: 94.0, 27: 93.8, 28: 93.6, 29: 93.3, 30: 91.6, 34: 89})
	a, err := s.suchen()
	if err != nil {
		t.Fatal(err)
	}
	if a.ZielErreichbar || a.CRF < 26 {
		t.Errorf("Plateau-Weg ab dem Anker erwartet, bekommen CRF %d (erreichbar %v)", a.CRF, a.ZielErreichbar)
	}
	if !strings.Contains(a.Hinweis, "nicht erreichbar") {
		t.Errorf("Hinweis des Plateau-Wegs erwartet: %q", a.Hinweis)
	}
}

// Schon zwischen den Ankern flach: keine Probe unter dem Anker.
func TestFlacheAnkerSparenDieProbe(t *testing.T) {
	s := kartenSuche(95, map[int]float64{26: 94.0, 27: 93.99, 28: 93.98, 29: 93.97, 30: 93.96})
	a, err := s.suchen()
	if err != nil {
		t.Fatal(err)
	}
	for _, crf := range gemesseneCRF(a) {
		if crf < 26 {
			t.Errorf("unter dem Anker gemessen (CRF %d), obwohl die Kurve flach ist", crf)
		}
	}
}

// Jede Stufe lohnt sich, das Ziel liegt trotzdem zu hoch: Schluss bei crfMin.
func TestUnterAnkerEndetBeiCRFMin(t *testing.T) {
	punkte := map[int]float64{}
	for crf := 20; crf <= 34; crf++ {
		punkte[crf] = 94 - 0.6*float64(crf-26)
	}
	s := kartenSuche(99, punkte)
	a, err := s.suchen()
	if err != nil {
		t.Fatal(err)
	}
	if a.CRF != 20 || a.ZielErreichbar {
		t.Errorf("CRF 20 (= crfMin) unter dem Ziel erwartet, bekommen CRF %d (erreichbar %v)", a.CRF, a.ZielErreichbar)
	}
	for i, crf := range gemesseneCRF(a)[2:] {
		if i == 0 && crf != 23 {
			t.Errorf("höchstens 3 Stufen auf einmal (26 -> 23), bekommen %d", crf)
		}
	}
}

// Scheitert schon die erste Probe unter dem Anker, gilt der Weg von 0.29.0.
func TestUnterAnkerOhneProbeWieFrueher(t *testing.T) {
	s := kartenSuche(95, map[int]float64{26: 94.0, 27: 93.5, 28: 93.0, 29: 92.5, 30: 92.0})
	a, err := s.suchen()
	if err != nil {
		t.Fatal(err)
	}
	if a.ZielErreichbar || a.CRF < 26 {
		t.Errorf("Plateau-Weg erwartet, bekommen CRF %d", a.CRF)
	}
}

func TestBremseFuer(t *testing.T) {
	e := Standard()
	e.Codec = CodecHEVC
	e.HEVCEncoderAktiv = encoderNVENC
	if bremseFuer(e) != bremseHEVCKarte {
		t.Error("H.265 auf der Karte")
	}
	e.HEVCEncoderAktiv = "libx265"
	if bremseFuer(e) != bremseX265 {
		t.Error("H.265 auf dem Prozessor")
	}
	e.Codec = CodecAV1
	e.AV1EncoderAktiv = EncoderAV1NVENC
	if bremseFuer(e) != bremseAV1Karte {
		t.Error("AV1 auf der Karte")
	}
	e.AV1EncoderAktiv = EncoderSVTAV1
	if bremseFuer(e) != bremseSVTAV1 {
		t.Error("AV1 auf dem Prozessor")
	}
	for _, b := range []stufenBremse{bremseHEVCKarte, bremseAV1Karte, bremseX265, bremseSVTAV1} {
		if b.maxRunter <= 0 || b.saettigung <= 0 || b.mindestGewinn <= b.saettigung {
			t.Errorf("unstimmige Bremse %+v: die Sparbremse muss über der Sättigung liegen", b)
		}
	}
}

func TestStufeRunter(t *testing.T) {
	b := bremseHEVCKarte
	faelle := []struct {
		crf            int
		ziel, vmaf, st float64
		crfMin, want   int
	}{
		{26, 95, 94.4, -0.6, 20, 25}, // eine Stufe reicht
		{26, 95, 93.0, -0.5, 20, 23}, // vier verlangt, höchstens drei
		{21, 95, 93.0, -0.5, 20, 20}, // nie unter crfMin
		{26, 95, 94.9, 0, 20, 25},    // ohne Steigung eine Stufe
	}
	for _, f := range faelle {
		if got := stufeRunter(b, f.crf, f.ziel, f.vmaf, f.st, f.crfMin); got != f.want {
			t.Errorf("stufeRunter(%d, %.1f, %.1f, %.1f) = %d, erwartet %d", f.crf, f.ziel, f.vmaf, f.st, got, f.want)
		}
	}
}

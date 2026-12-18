// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Unter den besseren Anker, solange es sich lohnt (seit 0.30.0, wie
// NVENCForges autoCQHoldTarget mit Sättigungs- und Sparbremse,
// Nutzerwunsch 18.12.2026).
//
// Bis 0.29.0 suchte Auto-CQ nie tiefer als ankerNiedrig: Verfehlte schon er
// das Ziel, galt es als unerreichbar (plateauWeg). Bei schweren Szenen, die
// die gezielten Messfenster (fenster.go) jetzt finden, ist das oft falsch —
// eine oder zwei Stufen tiefer hält das Ziel. NVENCForge geht deshalb weiter
// hinunter, aber mit zwei Bremsen, beide gemessen am Gewinn je Stufe vom
// Anker bis zur neuen Messung:
//   - Sättigung: bringt eine Stufe fast nichts mehr, ist die Kurve tot (eine
//     schon stark komprimierte Quelle) — dann wie bisher plateauWeg.
//   - Sparbremse: bringt sie messbar etwas, aber zu wenig für die Grösse, die
//     sie kostet (eine H.265-Stufe der Karte etwa 7 %), bleibt der Anker.
// Die Werte hängen an der Schrittweite des Encoders und stammen aus
// NVENCForges Messreihen (AutoCQ.go, autoCQScale).

import (
	"fmt"
	"math"
)

// stufenBremse sind die schrittabhängigen Werte eines Encoders.
type stufenBremse struct {
	maxRunter     int     // so viele Stufen korrigiert eine Messung höchstens auf einmal
	saettigung    float64 // darunter (VMAF je Stufe) ist die Kurve tot
	mindestGewinn float64 // darunter lohnt die Stufe ihren Platz nicht
}

var (
	bremseHEVCKarte = stufenBremse{maxRunter: 3, saettigung: 0.10, mindestGewinn: 0.30}
	bremseAV1Karte  = stufenBremse{maxRunter: 6, saettigung: 0.05, mindestGewinn: 0.15}
	bremseX265      = stufenBremse{maxRunter: 4, saettigung: 0.08, mindestGewinn: 0.24}
	bremseSVTAV1    = stufenBremse{maxRunter: 5, saettigung: 0.04, mindestGewinn: 0.12}
)

// bremseFuer nennt die Bremse des Encoders, mit dem gemessen wird.
func bremseFuer(e Einstellungen) stufenBremse {
	switch {
	case e.Codec == CodecHEVC && AufKarte(e):
		return bremseHEVCKarte
	case e.Codec == CodecHEVC:
		return bremseX265
	case AufKarte(e):
		return bremseAV1Karte
	}
	return bremseSVTAV1
}

// gewinnJeStufe: so viel VMAF hat im Mittel jede Stufe vom Anker bis m gebracht.
func gewinnJeStufe(anker, m Messung) float64 {
	if anker.CRF > m.CRF {
		return (m.VMAF - anker.VMAF) / float64(anker.CRF-m.CRF)
	}
	return 0
}

// stufeRunter ist der nächste CRF nach einer Messung unter dem Ziel: so viele
// Stufen, wie die Steigung verlangt, höchstens maxRunter, nie unter crfMin.
func stufeRunter(b stufenBremse, crf int, ziel, vmaf, steigung float64, crfMin int) int {
	stufen := 1
	if steigung < -0.01 {
		stufen = max(stufen, int(math.Ceil((ziel-vmaf)/-steigung)))
	}
	return max(crf-min(stufen, b.maxRunter), crfMin)
}

// oertlicheSteigung ist die Steigung zwischen m und dem nächsten gemessenen
// Punkt mit höherem CRF — die Kurve genau dort, wo die Suche steht. Unter dem
// Anker ist die Anker-Steigung nachweislich zu optimistisch (NVENCForge,
// gemessen 27.08.2026). Ohne fallenden Nachbarn gilt ersatz.
func (s *crfSuche) oertlicheSteigung(m Messung, ersatz float64) float64 {
	var nachbar Messung
	gefunden := false
	for _, n := range s.messungen {
		if n.CRF > m.CRF && (!gefunden || n.CRF < nachbar.CRF) {
			nachbar, gefunden = n, true
		}
	}
	if gefunden {
		if steigung := (nachbar.VMAF - m.VMAF) / float64(nachbar.CRF-m.CRF); steigung < -0.01 {
			return steigung
		}
	}
	return ersatz
}

// unterAnker greift, wenn schon der bessere Anker das Ziel verfehlt: Stufe
// für Stufe tiefer, solange keine Bremse zieht.
func (s *crfSuche) unterAnker(niedrig, hoch Messung) (AutoCQErgebnis, error) {
	b := bremseFuer(s.e)
	ankerSteigung := 0.0
	if hoch.CRF > niedrig.CRF {
		ankerSteigung = (hoch.VMAF - niedrig.VMAF) / float64(hoch.CRF-niedrig.CRF)
	}
	// Schon zwischen den Ankern flach: links davon ist die Kurve noch flacher
	// (sie läuft nach oben aus), eine Probe darunter wäre verschenkt.
	if niedrig.CRF <= s.e.CRFMin || -ankerSteigung < b.saettigung {
		return s.plateauWeg(niedrig, hoch)
	}

	verfehlt := niedrig
	for verfehlt.CRF > s.e.CRFMin {
		naechster := stufeRunter(b, verfehlt.CRF, s.ziel(), verfehlt.VMAF,
			s.oertlicheSteigung(verfehlt, ankerSteigung), s.e.CRFMin)
		neu, err := s.messen(naechster)
		switch {
		case s.ctx.Err() != nil:
			return AutoCQErgebnis{}, ErrAbgebrochen
		case err != nil && verfehlt.CRF == niedrig.CRF:
			// Schon die erste Probe darunter scheitert: wie bis 0.29.0.
			return s.plateauWeg(niedrig, hoch)
		case err != nil:
			// Die letzte Stufe hat sich gelohnt (sonst wären wir nicht hier).
			return s.unterZiel(verfehlt, fmt.Sprintf("die Suche unter CRF %d endete bei CRF %d", niedrig.CRF, verfehlt.CRF)), nil
		case neu.VMAF >= s.ziel():
			gewaehlt, err := s.einschachteln(s.ziel(), verfehlt)
			if err != nil {
				return AutoCQErgebnis{}, err
			}
			return AutoCQErgebnis{
				CRF:            gewaehlt.CRF,
				ErwarteterVMAF: gewaehlt.VMAF,
				ZielErreichbar: true,
				Hinweis: fmt.Sprintf("CRF %d (Anker) verfehlte das Ziel, CRF %d haelt es. %s",
					niedrig.CRF, gewaehlt.CRF, s.hinweisZurWahl(gewaehlt)),
				Messungen: s.messungen,
			}, nil
		case gewinnJeStufe(niedrig, neu) < b.saettigung:
			return s.plateauWeg(niedrig, hoch)
		case gewinnJeStufe(niedrig, neu) < b.mindestGewinn:
			return s.unterZiel(niedrig, fmt.Sprintf(
				"jede Stufe unter CRF %d bringt nur %.2f VMAF (CRF %d: %s), das lohnt den Platz nicht",
				niedrig.CRF, gewinnJeStufe(niedrig, neu), neu.CRF, VMAFText(neu.Wert, neu.Mittel))), nil
		}
		verfehlt = neu
	}
	return s.unterZiel(verfehlt, fmt.Sprintf("crfMin (CRF %d) erreicht", s.e.CRFMin)), nil
}

// unterZiel ist eine Wahl unter dem Ziel, das mit vertretbarem Aufwand nicht
// zu erreichen ist.
func (s *crfSuche) unterZiel(gewaehlt Messung, warum string) AutoCQErgebnis {
	return AutoCQErgebnis{
		CRF:            gewaehlt.CRF,
		ErwarteterVMAF: gewaehlt.VMAF,
		ZielErreichbar: false,
		Hinweis: fmt.Sprintf("Ziel %s nicht erreicht: %s. Gewaehlt CRF %d mit %s.",
			VMAFZielText(s.e), warum, gewaehlt.CRF, VMAFText(gewaehlt.Wert, gewaehlt.Mittel)),
		Messungen: s.messungen,
	}
}

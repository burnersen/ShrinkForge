// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

// Die NVIDIA-Grafikkarte (seit 0.29.0, Nutzerwunsch 18.12.2026: "schneller,
// aber so wie CloudForge"). Der Ablauf bleibt CloudForges — Auto-CQ, Ton,
// Prüfkette, Namen —, von NVENCForge kommen nur die Stellen, die dort an
// echten Karten gemessen sind:
//   - die eigenen CQ-Skalen von hevc_nvenc und av1_nvenc (Anker, Grenzen).
//     Bis 0.28.0 rechnete NVENC mit den x265-Ankern 18/26; auf der Skala der
//     Karte sind das viel zu teure Stellen (NVENCForge: x265-CRF ist etwa
//     NVENC-CQ minus 7), die Suche brauchte Umwege.
//   - die Encoder-Einstellungen: Lookahead, B-Frames, AQ-Stärke 2, Multipass
//     mit temporal AQ, B-Frames als Referenz. Was die Karte nicht kann, wird
//     wie in NVENCForge einzeln abgefragt und weggelassen (kartePruefen).
//   - AV1 auf der Karte (av1_nvenc, ab RTX 40); sonst SVT-AV1 wie bisher.
//   - Entpacken auf der Karte (CUDA) im finalen Encode, nur für sichere
//     Formate bis 50 Mbit/s; scheitert es, läuft derselbe Encode noch einmal
//     mit dem Prozessor (Kodieren).

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Die ffmpeg-Namen der Karten-Encoder.
const (
	EncoderHEVCNVENC = encoderNVENC
	EncoderAV1NVENC  = "av1_nvenc"
	EncoderSVTAV1    = videoCodec
)

// NVENC-Einstellungen, wie NVENCForge sie ab Werk fährt (Config.go,
// Converter.go buildNVENCOptsWithCQ, gemessen dort):
//   - Lookahead 32 Bilder.
//   - 5 B-Frames: mit aq-strength 2 statt 8 und einem B-Frame mehr 8 bis 28 %
//     kleiner bei gleichem Tempo (NVENCForge, 15.08.2026, vier Quellen).
//   - aq-strength 2: höhere Werte waren dort durchweg grösser UND schlechter.
//   - av1_nvenc wählt B-Frames selbst (5 mit b_ref_mode middle, bitgleich zu
//     "-bf 5", RTX 5070 Ti, 30.09.2026); jede Abweichung war grösser.
const (
	nvencLookahead  = 32
	nvencBFrames    = 5
	nvencAQStaerke  = 2
	NVENCPresetStd  = "p5"
	nvencProbeBild  = "color=c=black:s=1920x1080:d=1"
	nvencProbeLimit = 20 * time.Second
)

// NVENCPresets: die Presets der Karte, vom schnellsten zum gründlichsten.
var NVENCPresets = []string{"p1", "p2", "p3", "p4", "p5", "p6", "p7"}

// NVENCPresetText erklärt nvencPreset in der INI.
const NVENCPresetText = "NVENC-Preset der Grafikkarte (H.265 und AV1): p1 schnellste bis p7\n" +
	"# gruendlichste. Gruendlicher = kleiner bei gleicher Qualitaet, dauert\n" +
	"# laenger. Ab Werk p5 wie in NVENCForge. Erlaubt: p1 bis p7."

// NVENCPresetLesen prüft den INI-Wert.
func NVENCPresetLesen(e *Einstellungen, wert string) error {
	wert = strings.ToLower(strings.TrimSpace(wert))
	for _, p := range NVENCPresets {
		if p == wert {
			e.NVENCPreset = wert
			return nil
		}
	}
	return fmt.Errorf("unbekannter Wert %q (erlaubt: %s)", wert, strings.Join(NVENCPresets, ", "))
}

// nvencPreset: das eingestellte Preset, leer oder falsch = p5.
func nvencPreset(e Einstellungen) string {
	for _, p := range NVENCPresets {
		if p == e.NVENCPreset {
			return p
		}
	}
	return NVENCPresetStd
}

// Karte sagt, was die Grafikkarte kann — einmal je Lauf abgefragt
// (GrafikkarteWaehlen). Der Nullwert ist "keine Karte".
type Karte struct {
	HEVC bool // hevc_nvenc kodiert ein Probebild
	AV1  bool // av1_nvenc ebenso (ab RTX 40)

	// Was hevc_nvenc davon kann (kartePruefen). Ältere Karten lehnen einzelne
	// Merkmale ab; ohne sie läuft die Karte trotzdem.
	Lookahead   int
	BFrames     int
	BRefMode    bool // B-Frames als Referenz (-b_ref_mode 2)
	MultipassAQ bool // -multipass qres -temporal-aq 1 (ab RTX 20)
}

// volleKarte: alles an, so wie NVENCForge es zuerst versucht.
func volleKarte() Karte {
	return Karte{HEVC: true, Lookahead: nvencLookahead, BFrames: nvencBFrames, BRefMode: true, MultipassAQ: true}
}

// Die gemessenen CQ-Skalen der Karte aus NVENCForge (AutoCQ.go): H.265
// Anker 26/30 in 20 bis 34 (NVENCForge_Qualitaetsanalyse.md), AV1 auf der
// doppelt so feinen Skala von av1_nvenc 24/32 in 16 bis 44 (gemessen dort
// 06.07.2026).
var (
	skalaHEVCNVENC = [4]int{26, 30, 20, 34}
	skalaAV1NVENC  = [4]int{24, 32, 16, 44}
)

// AufKarte sagt, ob das eingestellte Bildformat auf der Karte kodiert wird.
func AufKarte(e Einstellungen) bool {
	if e.Codec == CodecAV1 {
		return e.AV1EncoderAktiv == EncoderAV1NVENC
	}
	return e.HEVCEncoderAktiv == encoderNVENC
}

// EncoderName nennt den Encoder des eingestellten Bildformats für Anzeige
// und Protokoll.
func EncoderName(e Einstellungen) string {
	if e.Codec == CodecAV1 {
		if e.AV1EncoderAktiv == EncoderAV1NVENC {
			return "NVENC AV1 (Grafikkarte)"
		}
		return "SVT-AV1 (CPU)"
	}
	return HEVCEncoderName(e)
}

// GrafikkarteWaehlen entscheidet einmal je Lauf, womit kodiert wird, und
// stellt die Einstellungen darauf ein: Encoder für H.265 und AV1, was die
// Karte kann, und auf der Karte ihre eigene CQ-Skala. Aufzurufen nach
// CodecWerteAnwenden und vor dem ersten Messen. hevcEncoder (INI) gilt seit
// 0.29.0 für beide Bildformate: auto = die Karte, wenn sie ein Probebild
// schafft; x265 = nur der Prozessor; nvenc = die Karte ohne Probe.
func GrafikkarteWaehlen(e *Einstellungen) {
	versuch := func(args []string) error {
		ctx, aufhoeren := context.WithTimeout(context.Background(), nvencProbeLimit)
		defer aufhoeren()
		return kindBefehl(ctx, e.FFmpegPfad, args...).Run()
	}
	kennt := func(encoder string) bool {
		ctx, aufhoeren := context.WithTimeout(context.Background(), nvencProbeLimit)
		defer aufhoeren()
		liste, err := kindBefehl(ctx, e.FFmpegPfad, "-hide_banner", "-encoders").Output()
		return err == nil && strings.Contains(string(liste), encoder)
	}
	karteEinstellen(e, waehleKarte(*e, kennt, versuch))
}

// waehleKarte fragt die Karte ab; kennt und versuch sind im Test simuliert.
// Die Builds von BtbN listen die NVENC-Encoder auch auf Rechnern ganz ohne
// Karte, deshalb zählt erst ein Probebild.
func waehleKarte(e Einstellungen, kennt func(string) bool, versuch func([]string) error) Karte {
	switch e.HEVCEncoder {
	case HEVCEncoderX265:
		return Karte{}
	case HEVCEncoderNVENC:
		// Erzwungen: die Karte auch dann, wenn die Probe scheitert — mit dem,
		// was sie kann, sonst mit der vollen Einstellung.
		k, ok := kartePruefen(e, versuch)
		if !ok {
			k = volleKarte()
		}
		k.AV1 = versuch(av1ProbeArgumente(e)) == nil
		return k
	}
	var k Karte
	if kennt(encoderNVENC) {
		k, _ = kartePruefen(e, versuch)
	}
	if kennt(EncoderAV1NVENC) {
		k.AV1 = versuch(av1ProbeArgumente(e)) == nil
	}
	return k
}

// karteEinstellen trägt das Urteil ein: Encoder beider Bildformate und, wenn
// das eingestellte auf der Karte läuft, deren CQ-Skala. Die Werte der INI
// bleiben dabei, wo die INI sie liest (av1Werte, HEVC-Felder).
func karteEinstellen(e *Einstellungen, k Karte) {
	e.Karte = k
	e.HEVCEncoderAktiv, e.AV1EncoderAktiv = EncoderX265, EncoderSVTAV1
	if k.HEVC {
		e.HEVCEncoderAktiv = encoderNVENC
	}
	if k.AV1 {
		e.AV1EncoderAktiv = EncoderAV1NVENC
	}
	if !AufKarte(*e) {
		return
	}
	if e.av1Werte == nil {
		e.av1Werte = &[4]int{e.AnkerNiedrig, e.AnkerHoch, e.CRFMin, e.CRFMax}
	}
	skala := skalaHEVCNVENC
	if e.Codec == CodecAV1 {
		skala = skalaAV1NVENC
	}
	e.AnkerNiedrig, e.AnkerHoch, e.CRFMin, e.CRFMax = skala[0], skala[1], skala[2], skala[3]
}

// kartePruefen probiert hevc_nvenc mit denselben Schaltern wie der echte
// Encode, so dass eine Karte, die hier besteht, nicht später an jeder Datei
// scheitert. Der Normalfall kostet genau eine Probe. Lehnt die Karte ab,
// wird wie in NVENCForge (probeNVENCFeatures) Merkmal für Merkmal gefragt,
// statt nach einer Liste von Kartenmodellen zu raten: erst ohne B-Frames und
// Multipass (der Lookahead belegt Grafikspeicher und wird bei Bedarf
// kleiner), dann Multipass mit temporal AQ, dann die meisten B-Frames, die
// sie annimmt, zuletzt B-Frames als Referenz. ok = false: die Karte kodiert
// gar nicht.
func kartePruefen(e Einstellungen, versuch func([]string) error) (Karte, bool) {
	k := volleKarte()
	if versuch(hevcProbeArgumente(e, k)) == nil {
		return k, true
	}
	basis := Karte{HEVC: true, Lookahead: nvencLookahead}
	err := versuch(hevcProbeArgumente(e, basis))
	for _, kleiner := range []int{16, 8, 0} {
		if err == nil {
			break
		}
		basis.Lookahead = kleiner
		err = versuch(hevcProbeArgumente(e, basis))
	}
	if err != nil {
		return Karte{}, false
	}
	mitAQ := basis
	mitAQ.MultipassAQ = true
	if versuch(hevcProbeArgumente(e, mitAQ)) == nil {
		basis = mitAQ
	}
	for n := nvencBFrames; n >= 1; n-- {
		probe := basis
		probe.BFrames = n
		if versuch(hevcProbeArgumente(e, probe)) == nil {
			basis = probe
			break
		}
	}
	if basis.BFrames > 0 {
		probe := basis
		probe.BRefMode = true
		if versuch(hevcProbeArgumente(e, probe)) == nil {
			basis = probe
		}
	}
	return basis, true
}

// probeAnfang: ein schwarzes Bild in Full HD, eine Sekunde (NVENCForge).
func probeAnfang() []string {
	return []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", nvencProbeBild}
}

func hevcProbeArgumente(e Einstellungen, k Karte) []string {
	args := append(probeAnfang(), nvencHEVCArgumente(0, e, k)...)
	return append(args, "-f", "null", "-")
}

func av1ProbeArgumente(e Einstellungen) []string {
	args := append(probeAnfang(), nvencAV1Argumente(0, e)...)
	return append(args, "-f", "null", "-")
}

// nvencPixel: das Pixelformat der Karte zur Bittiefe.
func nvencPixel(e Einstellungen) string {
	if e.Bittiefe == 10 {
		return "p010le"
	}
	return "yuv420p"
}

// nvencHEVCArgumente: hevc_nvenc wie NVENCForges buildNVENCOptsWithCQ, mit
// dem, was die Karte kann. Ohne -maxrate (wie NVENCForge seit 2.0.0: der CQ
// allein entscheidet das Bild). crf 0 = die Probe, dort zählt nur, ob die
// Karte die Schalter annimmt.
func nvencHEVCArgumente(crf int, e Einstellungen, k Karte) []string {
	profil := "main"
	if e.Bittiefe == 10 {
		profil = "main10"
	}
	cq := crf
	if cq <= 0 {
		cq = skalaHEVCNVENC[0]
	}
	args := []string{
		"-c:v", encoderNVENC,
		"-rc", "vbr", "-cq", fmt.Sprint(cq), "-b:v", "0",
		"-profile:v", profil,
		"-preset", nvencPreset(e), "-tune", "hq",
		"-rc-lookahead", fmt.Sprint(k.Lookahead),
		"-spatial-aq", "1", "-aq-strength", fmt.Sprint(nvencAQStaerke),
		"-pix_fmt", nvencPixel(e),
	}
	if k.MultipassAQ {
		args = append(args, "-multipass", "qres", "-temporal-aq", "1")
	}
	if k.BFrames > 0 {
		args = append(args, "-bf", fmt.Sprint(k.BFrames))
		if k.BRefMode {
			args = append(args, "-b_ref_mode", "2")
		}
	}
	return args
}

// nvencAV1Argumente: av1_nvenc wie NVENCForges buildAV1OptsWithCQ. Karten mit
// AV1 (ab RTX 40) können Multipass und temporal AQ immer.
func nvencAV1Argumente(crf int, e Einstellungen) []string {
	cq := crf
	if cq <= 0 {
		cq = skalaAV1NVENC[0]
	}
	return []string{
		"-c:v", EncoderAV1NVENC,
		"-rc", "vbr", "-cq", fmt.Sprint(cq), "-b:v", "0",
		"-preset", nvencPreset(e), "-tune", "hq",
		"-multipass", "qres", "-rc-lookahead", fmt.Sprint(nvencLookahead),
		"-spatial-aq", "1", "-temporal-aq", "1", "-aq-strength", fmt.Sprint(nvencAQStaerke),
		"-pix_fmt", nvencPixel(e),
	}
}

// Entpacken auf der Karte (NVENCForge gpuDecodeArgs): NVDEC liefert bei
// diesen Formaten bitgenau dieselben Bilder wie der Prozessor (dort per
// framemd5 nachgewiesen, 29.07.2026); schneller wird nur der Weg dorthin.
// Die Bitratengrenze ist ein Sicherheitsventil, kein Tempo-Regler: an einer
// H.265-Datei mit etwa 400 Mbit/s riss NVDEC den Grafiktreiber mit — das
// fängt kein Rückfall auf. Im Zweifel (unbekannte Bitrate, anderes Format)
// entpackt der Prozessor.
var karteEntpacktSicher = map[string]bool{"h264": true, "hevc": true, "av1": true, "vp9": true}

const karteEntpackenMaxKbps = 50_000

// KarteEntpacken sagt, ob der finale Encode dieser Datei auf der Karte
// entpackt: nur wenn auch auf ihr kodiert wird.
func KarteEntpacken(e Einstellungen, info VideoInfo) bool {
	if !AufKarte(e) {
		return false
	}
	if !karteEntpacktSicher[strings.ToLower(strings.TrimSpace(info.VideoCodec))] {
		return false
	}
	return info.VideoBitrateKbps > 0 && info.VideoBitrateKbps <= karteEntpackenMaxKbps
}

// EncoderPreset nennt das Preset des Encoders, der das eingestellte
// Bildformat kodiert.
func EncoderPreset(e Einstellungen) string {
	switch {
	case AufKarte(e):
		return nvencPreset(e)
	case e.Codec == CodecAV1:
		return fmt.Sprint(e.Preset)
	}
	return e.HEVCPreset
}

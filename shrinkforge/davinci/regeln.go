// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

// Was DaVinci Resolve liest, nach NVENCForge (Converter.go, Streams.go):
// AAC nur mit den klassischen Kanal-Anordnungen bis 5.1 und höchstens
// 48 kHz; 7.1-AAC bliebe in Resolve stumm, darum wird mehr als 5.1 auf 5.1
// gemischt.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// resolveFilter bringt jeden neu gemachten Ton in eine Form, die Resolve liest.
const resolveFilter = "aformat=sample_rates=48000:channel_layouts=mono|stereo|5.1"

const (
	hoechstensKanaele = 6
	hoechstensHz      = 48000
	kbpsJeKanal       = 96
	kbpsMindestens    = 128
	kbpsHoechstens    = 640
)

// resolveLiestNicht: diese Tonformate kennt Resolve nicht.
func resolveLiestNicht(codec string) bool {
	switch strings.ToLower(strings.TrimSpace(codec)) {
	case "ac3", "eac3", "dts", "truehd", "mlp", "opus", "vorbis", "flac":
		return true
	}
	return false
}

func layoutPasst(layout string, kanaele int) bool {
	switch l := strings.ToLower(strings.TrimSpace(layout)); l {
	case "mono", "stereo", "5.1", "5.1(back)":
		return true
	case "", "unknown":
		return kanaele == 1 || kanaele == 2
	}
	return false
}

// tonNeuMachen: muss diese Spur für Resolve AAC werden?
func tonNeuMachen(s Spur) bool {
	return resolveLiestNicht(s.Codec) || !layoutPasst(s.Layout, s.Kanaele) || s.Hz > hoechstensHz
}

// aacWerte: Kanäle des Ergebnisses (höchstens 5.1) und die Bitrate in kbit/s.
func aacWerte(kanaele int) (aus, kbps int) {
	aus = kanaele
	if aus <= 0 {
		aus = 2
	}
	aus = min(aus, hoechstensKanaele)
	kbps = min(max(aus*kbpsJeKanal, kbpsMindestens), kbpsHoechstens)
	return aus, kbps
}

// tonZiel sagt, was aus der Spur wird.
func tonZiel(s Spur) string {
	if !tonNeuMachen(s) {
		return "kopiert"
	}
	aus, _ := aacWerte(s.Kanaele)
	switch aus {
	case 1:
		return "AAC Mono"
	case 2:
		return "AAC Stereo"
	}
	return "AAC 5.1"
}

// tonEndung: in welche Datei eine kopierte Spur kommt.
func tonEndung(codec string) string {
	switch c := strings.ToLower(codec); {
	case c == "mp3":
		return "mp3"
	case strings.HasPrefix(c, "pcm_"):
		return "wav"
	}
	return "m4a"
}

// verlustfreiBildBehaelter: das stumme Bild beim Split. MP4-Familie bleibt
// MP4, Transportströme werden MP4 (MKV lehnt ihre Pakete ohne Zeitstempel
// ab), alles andere MKV, das jeden Codec nimmt (NVENCForge,
// losslessVideoContainerExt).
func verlustfreiBildBehaelter(quelle string) string {
	switch strings.ToLower(filepath.Ext(quelle)) {
	case ".mp4", ".m4v", ".mov", ".ts", ".m2ts", ".mts", ".m2t":
		return ".mp4"
	}
	return ".mkv"
}

// verlustfreiTonEndung: der Behälter, der den Ton ohne Neumachen hält;
// Unbekanntes kommt in Matroska-Ton (.mka), das alles schluckt.
func verlustfreiTonEndung(codec string) string {
	switch c := strings.ToLower(strings.TrimSpace(codec)); {
	case c == "aac":
		return "m4a"
	case c == "ac3", c == "eac3", c == "dts", c == "flac", c == "opus", c == "mp3":
		return c
	case c == "truehd", c == "mlp":
		return "thd"
	case c == "vorbis":
		return "ogg"
	case strings.HasPrefix(c, "pcm_"):
		return "wav"
	}
	return "mka"
}

// verlustfreiUntertitel: Endung und ffmpeg-Codec für einen 1:1-Untertitel.
// mov_text hat keinen eigenen Behälter, sein Text geht 1:1 in SRT.
func verlustfreiUntertitel(codec string) (endung, ffCodec string) {
	switch strings.ToLower(codec) {
	case "subrip", "srt":
		return "srt", "copy"
	case "mov_text", "text":
		return "srt", "srt"
	case "ass", "ssa":
		return "ass", "copy"
	case "webvtt":
		return "vtt", "copy"
	case "hdmv_pgs_subtitle":
		return "sup", "copy"
	case "dvd_subtitle":
		return "idx", "copy"
	}
	return "", ""
}

// untertitelEndung: Text wird .srt, Blu-ray .sup, DVD .idx (mit .sub).
// Leer: lässt sich nicht herausziehen.
func untertitelEndung(codec string) string {
	switch strings.ToLower(codec) {
	case "subrip", "srt", "ass", "ssa", "mov_text", "webvtt", "text":
		return "srt"
	case "hdmv_pgs_subtitle":
		return "sup"
	case "dvd_subtitle":
		return "idx"
	}
	return ""
}

// sprachen: zwei- und dreibuchstabige Kürzel auf ISO 639-2/B, wie MKV es will.
var sprachen = map[string]string{
	"de": "ger", "deu": "ger", "ger": "ger", "en": "eng", "eng": "eng",
	"fr": "fre", "fra": "fre", "fre": "fre", "es": "spa", "spa": "spa",
	"it": "ita", "ita": "ita", "ja": "jpn", "jpn": "jpn", "ko": "kor", "kor": "kor",
	"zh": "chi", "chi": "chi", "zho": "chi", "pt": "por", "por": "por",
	"ru": "rus", "rus": "rus", "nl": "dut", "nld": "dut", "dut": "dut",
	"pl": "pol", "pol": "pol", "sv": "swe", "swe": "swe", "da": "dan", "dan": "dan",
	"no": "nor", "nor": "nor", "fi": "fin", "fin": "fin", "tr": "tur", "tur": "tur",
	"ar": "ara", "ara": "ara", "cs": "cze", "ces": "cze", "cze": "cze",
	"el": "gre", "ell": "gre", "gre": "gre", "hu": "hun", "hun": "hun",
	"ro": "rum", "ron": "rum", "rum": "rum", "th": "tha", "tha": "tha",
	"uk": "ukr", "ukr": "ukr", "hi": "hin", "hin": "hin", "bg": "bul", "bul": "bul",
	"hr": "hrv", "hrv": "hrv", "sk": "slo", "slk": "slo", "slo": "slo",
	"sl": "slv", "slv": "slv", "sr": "srp", "srp": "srp", "und": "und",
}

// Sprache macht aus einem Kürzel ISO 639-2/B, "und" wenn unbekannt.
func Sprache(kuerzel string) string {
	if s, ok := sprachen[strings.ToLower(strings.TrimSpace(kuerzel))]; ok {
		return s
	}
	return "und"
}

// stamm: der Name ohne Endung und ohne das, was ShrinkForge oder NVENCForge
// hinten anhängen (nur ganze Punktabschnitte von hinten).
func stamm(dateiname string) string {
	name := strings.TrimSuffix(dateiname, filepath.Ext(dateiname))
	for {
		punkt := strings.LastIndex(name, ".")
		if punkt <= 0 {
			return name
		}
		t := strings.ToLower(name[punkt+1:])
		subN := false
		if rest, ok := strings.CutPrefix(t, "sub"); ok && rest != "" {
			_, err := strconv.Atoi(rest)
			subN = err == nil
		}
		switch t {
		case "sub", "subbed", "nosound", "joined", "video", "preview", "remux", "h264", "h265", "av1":
		default:
			if !subN {
				return name
			}
		}
		name = name[:punkt]
	}
}

// sprachMuster findet .ger, .ger.forced, .eng.sdh.2, .ger.stereo vor der Endung.
var sprachMuster = regexp.MustCompile(`\.([a-z]{2,3})(?:\.(?:forced|sdh))?(?:\.\d+)?(?:\.stereo)?\.[a-z0-9]+$`)

// SpracheAusName liest die Sprache aus einem Dateinamen, wie Zerlegen sie schreibt.
func SpracheAusName(pfad string) string {
	m := sprachMuster.FindStringSubmatch(strings.ToLower(filepath.Base(pfad)))
	if m == nil {
		return "und"
	}
	return Sprache(m[1])
}

// untertitelMarken: erzwungen (nur fremdsprachige Stellen) und für Hörgeschädigte.
func untertitelMarken(pfad string) (erzwungen, sdh bool) {
	n := strings.ToLower(filepath.Base(pfad))
	return strings.Contains(n, ".forced."), strings.Contains(n, ".sdh.")
}

// spurNamen vergibt die Namensteile je Spur: ger, ger.2, ger.forced ...
type spurNamen map[string]int

func (n spurNamen) naechster(teil string) string {
	n[teil]++
	if n[teil] > 1 {
		return fmt.Sprintf("%s.%d", teil, n[teil])
	}
	return teil
}

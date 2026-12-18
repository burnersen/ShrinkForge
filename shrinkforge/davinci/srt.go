// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package davinci

// Der Untertitel-Reiniger, aus NVENCForge übernommen (Streams.go, cleanSRT):
//   - Zustandsautomat, der Leerzeilen im Text und fehlende Nummern übersteht
//   - HTML-Marken (<i>, <font ...>) und ASS-Marken ({\an8}) weg
//   - HTML-Zeichen (&amp;) zurück, unsichtbare Zeichen (weiches Trennzeichen,
//     ZWSP) weg
//   - leere Blöcke und Blöcke mit einer Phrase der Liste weg, neu nummeriert
//   - 1 ms Abstand, wo ein Block genau dort anfängt, wo der vorige endet
//   - Windows-1252 wird erkannt, geschrieben wird UTF-8 mit CRLF, ersetzt erst
//     am Ende (kein halber Untertitel bei einem Abbruch)

import (
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// StandardPhrasen sind die Werbezeilen, die der Reiniger ab Werk entfernt
// (wie SRTCleaner_config.txt in NVENCForge). Ohne Vorsilbe: der Block
// enthält sie irgendwo; mit "=": der Block ist genau das.
var StandardPhrasen = []string{"untertitel", "funk, 2017", "©", "whisper", "copyright", "uebersetzung von"}

// PhrasenLesen liest eine Liste: eine Phrase je Zeile, # leitet Kommentare ein.
func PhrasenLesen(text string) []string {
	var phrasen []string
	for _, zeile := range strings.Split(zeilenEnden(text), "\n") {
		zeile = strings.TrimSpace(zeile)
		if zeile != "" && !strings.HasPrefix(zeile, "#") {
			phrasen = append(phrasen, strings.ToLower(zeile))
		}
	}
	return phrasen
}

type srtBlock struct {
	nummer       int
	zeit         string
	anfang, ende int // Millisekunden
	text         string
}

var (
	srtZeit = regexp.MustCompile(`^(\d{2}:\d{2}:\d{2}[.,]\d{3})\s+-->\s+(\d{2}:\d{2}:\d{2}[.,]\d{3})`)
	htmlTag = regexp.MustCompile(`<[^>]+>`)
	assTag  = regexp.MustCompile(`\{[^}]+\}`)
)

// cp1252 sind die Zeichen 0x80 bis 0x9F von Windows-1252; der Rest ist Latin-1.
var cp1252 = [32]rune{
	'€', 0x81, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0x8D, 'Ž', 0x8F,
	0x90, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0x9D, 'ž', 'Ÿ',
}

// SRTDateiReinigen reinigt eine .srt an Ort und Stelle und sagt, wie viele
// Blöcke wegfielen. Eine Datei, aus der nichts übrig bliebe, bleibt, wie sie ist.
func SRTDateiReinigen(pfad string, phrasen []string) (int, error) {
	const hoechstens = 20 << 20 // grösser ist kein Untertitel
	info, err := os.Stat(pfad)
	if err != nil {
		return 0, err
	}
	if info.Size() > hoechstens {
		return 0, errors.New("zu gross für einen Untertitel")
	}
	roh, err := os.ReadFile(pfad)
	if err != nil {
		return 0, err
	}
	neu, weg, ok := SRTReinigen(roh, phrasen)
	if !ok {
		return 0, nil
	}
	tmp, err := os.CreateTemp(filepath.Dir(pfad), filepath.Base(pfad)+".*.tmp")
	if err != nil {
		return 0, err
	}
	_, schreib := tmp.WriteString(neu)
	if err := errors.Join(schreib, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return 0, err
	}
	if err := os.Rename(tmp.Name(), pfad); err != nil {
		_ = os.Remove(tmp.Name())
		return 0, err
	}
	return weg, nil
}

// SRTReinigen macht aus roh den gereinigten Text. ok ist false, wenn nichts
// Lesbares darin war oder alles wegfiele.
func SRTReinigen(roh []byte, phrasen []string) (text string, weg int, ok bool) {
	var dekodiert string
	if utf8.Valid(roh) {
		dekodiert = string(roh)
	} else {
		zeichen := make([]rune, len(roh))
		for i, b := range roh {
			if b >= 0x80 && b <= 0x9F {
				zeichen[i] = cp1252[b-0x80]
			} else {
				zeichen[i] = rune(b)
			}
		}
		dekodiert = string(zeichen)
	}
	bloecke := srtZerlegen(zeilenEnden(strings.TrimPrefix(dekodiert, "\uFEFF")))
	if len(bloecke) == 0 {
		return "", 0, false
	}
	sauber, weg := srtFiltern(bloecke, phrasen)
	if len(sauber) == 0 {
		return "", 0, false
	}
	for i := 1; i < len(sauber); i++ {
		if sauber[i].anfang == sauber[i-1].ende {
			sauber[i].anfang++
			sauber[i].zeit = msText(sauber[i].anfang) + " --> " + msText(sauber[i].ende)
		}
	}
	var sb strings.Builder
	for i, b := range sauber {
		if i > 0 {
			sb.WriteString("\r\n")
		}
		fmt.Fprintf(&sb, "%d\r\n%s\r\n%s\r\n", b.nummer, b.zeit, strings.ReplaceAll(b.text, "\n", "\r\n"))
	}
	return sb.String(), weg, true
}

func zeilenEnden(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// srtZerlegen: Nummer, Zeit, Text. Eine Leerzeile beendet den Text nur, wenn
// danach ein neuer Block anfängt.
func srtZerlegen(inhalt string) []srtBlock {
	const (
		erwarteNummer = iota
		erwarteZeit
		erwarteText
	)
	var bloecke []srtBlock
	zustand := erwarteNummer
	var nummer, anfang, ende, leer int
	var zeit string
	var zeilen []string

	abschliessen := func() {
		if zeit != "" {
			bloecke = append(bloecke, srtBlock{nummer, zeit, anfang, ende, strings.Join(zeilen, "\n")})
		}
		zeit, zeilen, leer = "", nil, 0
	}
	zeitNehmen := func(m []string) {
		zeit = m[1] + " --> " + m[2]
		anfang, ende = msLesen(m[1]), msLesen(m[2])
	}
	// neuerBlock wertet eine Zeile am Blockanfang aus.
	neuerBlock := func(z string) {
		if n, err := strconv.Atoi(z); err == nil {
			nummer, zustand = n, erwarteZeit
			return
		}
		if m := srtZeit.FindStringSubmatch(z); m != nil { // Nummer fehlt
			nummer = len(bloecke) + 1
			zeitNehmen(m)
			zustand = erwarteText
		}
	}
	for _, zeile := range strings.Split(inhalt, "\n") {
		z := strings.TrimSpace(zeile)
		switch zustand {
		case erwarteNummer:
			if z != "" {
				neuerBlock(z)
			}
		case erwarteZeit:
			if m := srtZeit.FindStringSubmatch(z); m != nil {
				zeitNehmen(m)
				zustand = erwarteText
			} else {
				zustand = erwarteNummer
			}
		case erwarteText:
			if z == "" {
				leer++
				continue
			}
			_, istZahl := strconv.Atoi(z)
			if leer > 0 && (istZahl == nil || srtZeit.MatchString(z)) {
				abschliessen()
				zustand = erwarteNummer
				neuerBlock(z)
				continue
			}
			for ; leer > 0; leer-- {
				zeilen = append(zeilen, "")
			}
			zeilen = append(zeilen, zeile)
		}
	}
	if zustand == erwarteText {
		abschliessen()
	}
	return bloecke
}

func srtFiltern(bloecke []srtBlock, phrasen []string) ([]srtBlock, int) {
	var sauber []srtBlock
	weg := 0
	for _, b := range bloecke {
		t := assTag.ReplaceAllString(htmlTag.ReplaceAllString(b.text, ""), "")
		t = html.UnescapeString(t)
		var zeilen []string
		for _, z := range strings.Split(t, "\n") {
			if z = strings.TrimSpace(z); z != "" {
				zeilen = append(zeilen, z)
			}
		}
		t = strings.Map(func(r rune) rune {
			switch r {
			case '\u00AD', '\u200B', '\u200C', '\u200D', '\uFEFF':
				return -1
			}
			return r
		}, strings.Join(zeilen, "\n"))
		if strings.TrimSpace(t) == "" || passt(strings.ToLower(t), phrasen) {
			weg++
			continue
		}
		b.text = t
		b.nummer = len(sauber) + 1
		sauber = append(sauber, b)
	}
	return sauber, weg
}

func passt(text string, phrasen []string) bool {
	for _, p := range phrasen {
		if genau, ok := strings.CutPrefix(p, "="); ok {
			if text == genau {
				return true
			}
		} else if strings.Contains(text, p) {
			return true
		}
	}
	return false
}

func msLesen(ts string) int {
	var h, m, s, ms int
	_, _ = fmt.Sscanf(strings.ReplaceAll(ts, ".", ","), "%d:%d:%d,%d", &h, &m, &s, &ms) // das Muster passte schon
	return ((h*60+m)*60+s)*1000 + ms
}

func msText(ms int) string {
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

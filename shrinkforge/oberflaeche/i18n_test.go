// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package oberflaeche

import (
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	tAufruf   = regexp.MustCompile(`\bT\(\s*("(?:[^"\\]|\\.)*")`)
	dataT     = regexp.MustCompile(`data-t(?:-title)?="([^"]*)"`)
	englischZ = regexp.MustCompile(`(?m)^\s*("(?:[^"\\]|\\.)*")\s*:`)
)

// englischeTexte liest die Schlüssel der Tabelle Englisch in i18n.js.
func englischeTexte(t *testing.T) map[string]bool {
	t.Helper()
	inhalt, err := fs.ReadFile(webDateien, "web/i18n.js")
	if err != nil {
		t.Fatal(err)
	}
	tabelle, _, _ := strings.Cut(string(inhalt), "\n};")
	texte := map[string]bool{}
	for _, m := range englischZ.FindAllStringSubmatch(tabelle, -1) {
		text, err := strconv.Unquote(m[1])
		if err != nil {
			t.Fatalf("%s: %v", m[1], err)
		}
		texte[text] = true
	}
	if len(texte) < 50 {
		t.Fatalf("nur %d englische Texte gefunden - Tabelle nicht erkannt", len(texte))
	}
	return texte
}

// TestJederTextHatEnglisch: jeder feste Text der Seite (T("...") in den
// Skripten, data-t in index.html) steht in der englischen Tabelle.
func TestJederTextHatEnglisch(t *testing.T) {
	englisch := englischeTexte(t)
	err := fs.WalkDir(webDateien, "web", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		inhalt, err := fs.ReadFile(webDateien, pfad)
		if err != nil {
			return err
		}
		var texte []string
		switch {
		case strings.HasSuffix(pfad, ".js") && pfad != "web/i18n.js": // dort nur die Tabelle
			for _, m := range tAufruf.FindAllStringSubmatch(string(inhalt), -1) {
				text, err := strconv.Unquote(m[1])
				if err != nil {
					t.Errorf("%s: %s: %v", pfad, m[1], err)
					continue
				}
				texte = append(texte, text)
			}
		case strings.HasSuffix(pfad, ".html"):
			for _, m := range dataT.FindAllStringSubmatch(string(inhalt), -1) {
				texte = append(texte, m[1])
			}
		}
		for _, text := range texte {
			if !englisch[text] {
				t.Errorf("%s: kein Englisch für %q", pfad, text)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

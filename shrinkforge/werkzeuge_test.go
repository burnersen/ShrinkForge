// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/ulikunitz/xz"
)

// testTarXZ baut ein Paket wie die von BtbN: ein Ordner, darin bin/ mit
// ffmpeg, ffprobe und ffplay, dazu ein Verweis, der übergangen werden muss.
func testTarXZ(t *testing.T) []byte {
	t.Helper()
	var roh bytes.Buffer
	w := tar.NewWriter(&roh)
	dateien := []struct{ name, inhalt string }{
		{"ffmpeg-n9.1-linux64-gpl-9.1/LICENSE.txt", "GPL"},
		{"ffmpeg-n9.1-linux64-gpl-9.1/bin/ffplay", "FFPLAY"},
		{"ffmpeg-n9.1-linux64-gpl-9.1/bin/ffprobe", "FFPROBE"},
		{"ffmpeg-n9.1-linux64-gpl-9.1/bin/ffmpeg", "FFMPEG"},
	}
	if err := w.WriteHeader(&tar.Header{Name: "ffmpeg-n9.1-linux64-gpl-9.1/doc/ffmpeg", Typeflag: tar.TypeSymlink, Linkname: "../bin/ffmpeg"}); err != nil {
		t.Fatal(err)
	}
	for _, d := range dateien {
		if err := w.WriteHeader(&tar.Header{Name: d.name, Mode: 0o755, Size: int64(len(d.inhalt)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(d.inhalt))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var gepackt bytes.Buffer
	x, err := xz.NewWriter(&gepackt)
	if err != nil {
		t.Fatal(err)
	}
	x.Write(roh.Bytes())
	if err := x.Close(); err != nil {
		t.Fatal(err)
	}
	return gepackt.Bytes()
}

// TestWerkzeugeHolenTarXZ: das Linux-Paket (seit 1.4.0) wird genauso geprüft
// und ausgepackt wie das ZIP für Windows; der Verweis zählt nicht als ffmpeg.
func TestWerkzeugeHolenTarXZ(t *testing.T) {
	paket := testTarXZ(t)
	summe := sha256.Sum256(paket)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(paket)
	}))
	defer server.Close()
	p := WerkzeugPaket{Groesse: int64(len(paket)), SHA256: hex.EncodeToString(summe[:]),
		Quellen: []string{server.URL + "/ffmpeg.tar.xz"}, FFmpeg: "/bin/ffmpeg", FFprobe: "/bin/ffprobe"}
	ordner := t.TempDir()
	ffmpeg, ffprobe, err := WerkzeugeHolen(context.Background(), ordner, p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if inhalt, _ := os.ReadFile(ffmpeg); string(inhalt) != "FFMPEG" {
		t.Errorf("ffmpeg %q", inhalt)
	}
	if inhalt, _ := os.ReadFile(ffprobe); string(inhalt) != "FFPROBE" {
		t.Errorf("ffprobe %q", inhalt)
	}
	// Windows kennt kein Ausführbar-Bit.
	if info, err := os.Stat(ffmpeg); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0) {
		t.Errorf("ffmpeg nicht ausführbar: %v %v", info, err)
	}
	eintraege, _ := os.ReadDir(ordner)
	if len(eintraege) != 2 {
		t.Errorf("Reste im Ordner: %v", eintraege)
	}

	// Ein altes ffmpeg bleibt stehen, wenn das neue Paket kaputt ist.
	os.WriteFile(ffmpeg, []byte("ALT"), 0o755)
	p.SHA256 = strings.Repeat("0", 64)
	if _, _, err := WerkzeugeHolen(context.Background(), ordner, p, nil); err == nil {
		t.Fatal("falsche Prüfsumme angenommen")
	}
	if inhalt, _ := os.ReadFile(ffmpeg); string(inhalt) != "ALT" {
		t.Errorf("altes ffmpeg überschrieben: %q", inhalt)
	}
}

// TestFFmpegPakete: jedes System hat sein gepinntes Paket, alle mit derselben
// Fassung, Spiegel zuerst, und die Fassung ist die, die ffmpeg -version nennt.
func TestFFmpegPakete(t *testing.T) {
	hex64 := regexp.MustCompile(`^[0-9a-f]{64}$`)
	for _, sys := range [][2]string{{"windows", "amd64"}, {"windows", "arm64"}, {"linux", "amd64"}, {"linux", "arm64"}} {
		p, ok := ffmpegPaketFuer(sys[0], sys[1])
		if !ok {
			t.Fatalf("%v: kein Paket", sys)
		}
		if p.Groesse <= 0 || !hex64.MatchString(p.SHA256) || len(p.Quellen) < 2 {
			t.Errorf("%v: unvollständig %+v", sys, p)
		}
		if !strings.HasPrefix(p.Quellen[0], ffmpegSpiegel) {
			t.Errorf("%v: Spiegel nicht zuerst: %v", sys, p.Quellen)
		}
		for _, q := range p.Quellen {
			if strings.Contains(q, "latest") {
				t.Errorf("%v: ungepinnte Quelle %s", sys, q)
			}
			if !strings.Contains(q, geprueftFassung) {
				t.Errorf("%v: Quelle ohne Fassung %s: %s", sys, geprueftFassung, q)
			}
		}
		if !strings.HasPrefix(p.Fassung, geprueftFassung+" ") {
			t.Errorf("%v: Fassung %q", sys, p.Fassung)
		}
	}
	if _, ok := ffmpegPaketFuer("darwin", "arm64"); ok {
		t.Error("macOS hat kein Paket")
	}
	for text, fassung := range map[string]string{
		"ffmpeg version 9.1-full_build-www.gyan.dev Copyright": "9.1",
		"ffmpeg version n9.1-7-gb19b76de55-20261130 Copyright": "9.1",
	} {
		if got := fassungAusText(text); got != fassung || got != geprueftFassung {
			t.Errorf("%q: %q", text, got)
		}
	}
}

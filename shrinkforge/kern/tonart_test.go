// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Mit echtem FFmpeg: jede TonArt baut ein MP4, das die Prüfkette besteht,
// und der neu gemachte Ton hat eine klassische Belegung (5.1(side) wird 5.1).
func TestTonArtenEcht(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	quelle := filepath.Join(ordner, "film.mkv")
	if aus, err := exec.Command(ffmpeg, "-nostdin", "-v", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25:duration=3",
		"-f", "lavfi", "-i", "sine=f=440:d=3", "-f", "lavfi", "-i", "sine=f=660:d=3",
		"-map", "0", "-map", "1", "-map", "2", "-c:v", "libx264", "-preset", "ultrafast",
		"-c:a:0", "ac3", "-ac:a:0", "6", "-channel_layout:a:0", "5.1(side)", "-c:a:1", "aac", "-ac:a:1", "2",
		"-metadata:s:a:0", "language=ger", "-metadata:s:a:1", "language=eng", quelle).CombinedOutput(); err != nil {
		t.Fatalf("Quelle: %v %s", err, aus)
	}
	info, err := KopfdatenLesen(ffprobe, quelle)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Tonspuren) != 2 || info.Tonspuren[0].Layout != "5.1(side)" || info.Tonspuren[0].Hz != 44100 {
		t.Fatalf("Kopfdaten %+v", info.Tonspuren)
	}
	for art, erwartet := range map[string][]string{
		TonBeides:   {"aac/stereo", "aac/5.1", "ac3/5.1(side)", "aac/stereo"},
		TonKopieren: {"ac3/5.1(side)", "aac/stereo"},
		TonAAC:      {"aac/stereo", "aac/5.1", "aac/stereo"},
	} {
		e := Standard()
		e.FFmpegPfad, e.FFprobePfad, e.TonArt = ffmpeg, ffprobe, art
		ziel := filepath.Join(ordner, art+".mp4")
		args := append([]string{"-nostdin", "-v", "error", "-y", "-i", quelle, "-map", "0:v", "-c:v", "copy"},
			tonArgumente(tonPlanFuer(info.Tonspuren, true, e))...)
		if aus, err := exec.Command(ffmpeg, append(args, ziel)...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", art, err, aus)
		}
		neu, err := KopfdatenLesen(ffprobe, ziel)
		if err != nil {
			t.Fatal(err)
		}
		var spuren []string
		for _, s := range neu.Tonspuren {
			spuren = append(spuren, s.Codec+"/"+s.Layout)
		}
		if len(spuren) != len(erwartet) {
			t.Errorf("%s: %v, erwartet %v", art, spuren, erwartet)
			continue
		}
		for i := range erwartet {
			if spuren[i] != erwartet[i] {
				t.Errorf("%s: %v, erwartet %v", art, spuren, erwartet)
				break
			}
		}
		if p := UmpackErgebnisPruefen(context.Background(), info, ziel, e, nil); !p.Bestanden {
			t.Errorf("%s: Prüfkette: %s", art, p.ErsterFehler())
		}
	}
}

// Mit echtem FFmpeg (seit 1.2.0, wie NVENCForge): die Statistik-Tags von
// mkvmerge fallen weg, die Sprache bleibt.
func TestAlteStatistikWegEcht(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ordner := t.TempDir()
	quelle, ziel := filepath.Join(ordner, "quelle.mkv"), filepath.Join(ordner, "ziel.mkv")
	if aus, err := exec.Command(ffmpeg, "-nostdin", "-v", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=25:duration=1", "-c:v", "libx264", "-preset", "ultrafast",
		"-metadata:s:v", "BPS=99999999", "-metadata:s:v", "BPS-eng=99999999", "-metadata:s:v", "NUMBER_OF_BYTES-eng=1",
		"-metadata:s:v", "language=ger", quelle).CombinedOutput(); err != nil {
		t.Fatalf("Quelle: %v %s", err, aus)
	}
	args := append([]string{"-nostdin", "-v", "error", "-y", "-i", quelle, "-map", "0", "-c", "copy", "-map_metadata", "0"}, alteStatistikWeg()...)
	if aus, err := exec.Command(ffmpeg, append(args, ziel)...).CombinedOutput(); err != nil {
		t.Fatalf("Ziel: %v %s", err, aus)
	}
	for pfad, mitBPS := range map[string]bool{quelle: true, ziel: false} {
		aus, err := exec.Command(ffprobe, "-v", "error", "-show_entries", "stream_tags", "-of", "default=nw=1", pfad).Output()
		if err != nil {
			t.Fatal(err)
		}
		text := string(aus)
		if strings.Contains(text, "BPS") != mitBPS || !strings.Contains(text, "language=ger") {
			t.Errorf("%s: %s", filepath.Base(pfad), text)
		}
	}
}

// Mit echtem FFmpeg (seit 1.2.0, VorschauBeimAbbruch): sanft abgebrochen
// schliesst ffmpeg die MP4 ab; sie ist lesbar und kürzer als die Quelle.
func TestSanftAbbrechenEcht(t *testing.T) {
	ffmpeg, ffprobe := os.Getenv("SHRINKFORGE_TEST_FFMPEG"), os.Getenv("SHRINKFORGE_TEST_FFPROBE")
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("SHRINKFORGE_TEST_FFMPEG und SHRINKFORGE_TEST_FFPROBE nicht gesetzt")
	}
	ziel := filepath.Join(t.TempDir(), "ergebnis.mp4")
	args := []string{"-nostdin", "-y", "-re", "-f", "lavfi", "-i", "testsrc=size=320x240:rate=25:duration=60",
		"-c:v", "libx264", "-preset", "ultrafast", "-movflags", "+faststart", ziel}
	ctx, abbrechen := context.WithCancel(context.Background())
	defer abbrechen()
	_, err := ffmpegLaufenMit(ctx, ffmpeg, args, 60, func(s Stand) {
		if s.Position >= 2 {
			abbrechen()
		}
	}, true)
	if !errors.Is(err, ErrAbgebrochen) {
		t.Fatalf("Fehler %v, erwartet ErrAbgebrochen", err)
	}
	info, err := KopfdatenLesen(ffprobe, ziel)
	if err != nil {
		t.Fatalf("Vorschau nicht lesbar: %v", err)
	}
	if info.DauerSek < 1 || info.DauerSek > 30 {
		t.Errorf("Vorschau %.1f s lang", info.DauerSek)
	}

	// Ohne sanft bleibt eine hart beendete MP4 unlesbar: genau dafür gibt es sanft.
	if ohne := ohneNostdin([]string{"-nostdin", "-y", "-nostdin"}); len(ohne) != 1 || ohne[0] != "-y" {
		t.Errorf("ohneNostdin %v", ohne)
	}
}

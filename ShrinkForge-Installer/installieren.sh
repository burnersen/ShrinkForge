#!/usr/bin/env bash
# ShrinkForge (https://github.com/burnersen/ShrinkForge)
# Copyright (C) 2026 burnersen
# SPDX-License-Identifier: GPL-3.0-only
#
# ShrinkForge einrichten
#
# Richtet ShrinkForge fuer den angemeldeten Benutzer ein - ohne sudo und ohne
# etwas am System zu veraendern. Alles landet in ~/shrinkforge.
#
# Mehrfach ausfuehren schadet nicht: Einstellungen bleiben erhalten, ein
# schon geladenes ffmpeg wird wiederverwendet, das bisherige Programm wird
# als shrinkforge.vorher gesichert.
#
# Aufruf:   bash installieren.sh

set -uo pipefail

ZIEL="$HOME/shrinkforge"
WERKZEUGE="$ZIEL/tools"
QUELLE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# ffmpeg ist gepinnt (seit 1.4.0, Nutzerwunsch 18.12.2026: nur geprueft
# und stabil, keine Betas, nie "latest"): FFmpeg 9.1, die statischen
# GPL-Pakete von BtbN vom Monatsende November 2026, dieselben Dateien wie im
# Programm (werkzeuge.go) und in CryptBridge-v2 (runtime.json). Erst der
# eigene Spiegel, dann BtbN; genommen wird nur eine Datei mit genau dieser
# Pruefsumme. Das ffmpeg aus den Paketquellen von Ubuntu taugt NICHT: ihm
# fehlt libvmaf, ohne das die Qualitaetsmessung nicht geht.
FFMPEG_FASSUNG="9.1"
FFMPEG_SPIEGEL="https://github.com/burnersen/cryptbridge-v2/releases/download/ffmpeg-9.1"
FFMPEG_BTBN="https://github.com/BtbN/FFmpeg-Builds/releases/download/autobuild-2026-11-30-12-45"

AUFRAEUMEN=""
trap '[ -n "$AUFRAEUMEN" ] && rm -rf "$AUFRAEUMEN"' EXIT

schritt() { printf '\n==> %s\n' "$1"; }
ok()      { printf '    OK: %s\n' "$1"; }
fehler() {
    printf '\nFEHLER: %s\n' "$1" >&2
    shift
    for zeile in "$@"; do printf '       %s\n' "$zeile" >&2; done
    printf '\nEs wurde nichts kaputt gemacht. Nach dem Beheben einfach noch einmal starten.\n' >&2
    exit 1
}

# ---------------------------------------------------------------------------

echo
echo "ShrinkForge wird eingerichtet"
echo "============================"

if [ "$(id -u)" -eq 0 ]; then
    fehler "Bitte NICHT mit sudo oder als root starten." \
           "ShrinkForge gehoert zum normalen Benutzer. Einfach so aufrufen:" \
           "  bash installieren.sh"
fi

[ "$(uname -s)" = "Linux" ] || fehler "ShrinkForge laeuft nur unter Linux."

case "$(uname -m)" in
    x86_64 | amd64)  PROGRAMM="shrinkforge-x86_64";  BTBN_SYSTEM="linux64" ;;
    aarch64 | arm64) PROGRAMM="shrinkforge-aarch64"; BTBN_SYSTEM="linuxarm64" ;;
    *) fehler "Dieser Rechnertyp ($(uname -m)) wird nicht unterstuetzt." \
              "Moeglich sind x86_64 (normale PCs und Server) und aarch64 (ARM)." ;;
esac

[ -f "$QUELLE/$PROGRAMM" ] || fehler "Die Datei $PROGRAMM fehlt neben diesem Skript." \
    "Bitte den GANZEN Ordner mit allen Dateien kopieren, nicht nur das Skript."

# ---------------------------------------------------------------------------

schritt "Pruefe die noetigen Werkzeuge"

if command -v curl >/dev/null 2>&1; then
    LADER="curl"
elif command -v wget >/dev/null 2>&1; then
    LADER="wget"
else
    fehler "Zum Herunterladen fehlt curl (und auch wget)." \
           "Einmal nachinstallieren mit:" "  sudo apt install curl"
fi
command -v tar >/dev/null 2>&1 || fehler "tar fehlt." "  sudo apt install tar"
command -v xz  >/dev/null 2>&1 || fehler "xz fehlt (zum Entpacken von ffmpeg)." "  sudo apt install xz-utils"
command -v sha256sum >/dev/null 2>&1 || fehler "sha256sum fehlt (zum Pruefen von ffmpeg)." "  sudo apt install coreutils"
ok "$LADER, tar und xz sind da"

# ---------------------------------------------------------------------------

# Umzug von CloudForge (seit 0.32.0): Bis 0.31.x hiess das Programm
# CloudForge und lag in ~/cloudforge. Einmal alles mitnehmen: Einstellungen,
# Werkzeuge, Protokoll, Stand. Der Zeitplan wird unter neuem Namen wieder
# eingeschaltet, wenn er an war.
ALT="$HOME/cloudforge"
ZEITPLAN_WAR_AN=""
if [ -d "$ALT" ] && [ ! -e "$ZIEL" ]; then
    schritt "Ziehe CloudForge nach $ZIEL um (ShrinkForge ist der neue Name)"
    if systemctl --user is-enabled cloudforge-zeitplan.timer >/dev/null 2>&1; then
        ZEITPLAN_WAR_AN="ja"
    fi
    systemctl --user disable --now cloudforge-zeitplan.timer >/dev/null 2>&1 || true
    rm -f "$HOME/.config/systemd/user/cloudforge-zeitplan.timer" \
          "$HOME/.config/systemd/user/cloudforge-zeitplan.service"
    systemctl --user daemon-reload >/dev/null 2>&1 || true
    mv "$ALT" "$ZIEL" || fehler "$ALT liess sich nicht nach $ZIEL verschieben."
    if [ -f "$ZIEL/cloudforge.ini" ]; then
        # Pfade, die noch auf den alten Ordner zeigen, zeigen jetzt auf den neuen.
        sed "s#$ALT/#$ZIEL/#g; s#$ALT\$#$ZIEL#g" "$ZIEL/cloudforge.ini" > "$ZIEL/shrinkforge.ini" \
            && rm -f "$ZIEL/cloudforge.ini" \
            || fehler "Die Einstellungen liessen sich nicht uebernehmen."
    fi
    [ -f "$ZIEL/cloudforge" ] && mv -f "$ZIEL/cloudforge" "$ZIEL/shrinkforge.vorher"
    rm -f "$ZIEL/cloudforge.vorher" "$ZIEL/cloudforge-fenster.sh" "$ZIEL/cloudforge.lock" "$ZIEL/cloudforge.vorfahrt"
    for ordner in "$HOME/.local/share/applications" "$(xdg-user-dir DESKTOP 2>/dev/null || echo "$HOME/Desktop")" \
                  "$HOME/Desktop" "$HOME/Schreibtisch" "$HOME/Arbeitsfläche"; do
        rm -f "$ordner"/cloudforge-*.desktop "$ordner/CloudForge-Anleitung.txt" 2>/dev/null
    done
    rm -f "$HOME/.local/bin/cloudforge"
    ok "alles liegt jetzt in $ZIEL, die alten Symbole sind weg"
fi

schritt "Kopiere ShrinkForge nach $ZIEL"

mkdir -p "$ZIEL" "$WERKZEUGE" "$ZIEL/arbeit" \
    || fehler "Der Ordner $ZIEL laesst sich nicht anlegen."

if [ -f "$ZIEL/shrinkforge" ]; then
    cp -p "$ZIEL/shrinkforge" "$ZIEL/shrinkforge.vorher" \
        || fehler "Die bisherige Fassung liess sich nicht sichern."
    ok "bisherige Fassung gesichert als shrinkforge.vorher"
fi

# Erst daneben ablegen, dann umbenennen: so klappt es auch, wenn ShrinkForge
# gerade laeuft (eine laufende Programmdatei laesst sich nicht ueberschreiben).
cp "$QUELLE/$PROGRAMM" "$ZIEL/shrinkforge.neu" \
    && chmod 755 "$ZIEL/shrinkforge.neu" \
    && mv -f "$ZIEL/shrinkforge.neu" "$ZIEL/shrinkforge" \
    || fehler "Das Programm liess sich nicht nach $ZIEL kopieren."

"$ZIEL/shrinkforge" -hilfe >/dev/null 2>&1 \
    || fehler "Das Programm startet auf diesem Rechner nicht."
ok "$("$ZIEL/shrinkforge" -hilfe | head -1)"

# ---------------------------------------------------------------------------

ffmpeg_taugt() {
    local programm="$1" filter encoder
    [ -x "$programm" ] || return 1
    filter=$("$programm" -hide_banner -filters 2>/dev/null) || return 1
    encoder=$("$programm" -hide_banner -encoders 2>/dev/null) || return 1
    grep -q libvmaf <<<"$filter" \
        && grep -q libsvtav1 <<<"$encoder"
}

datei_laden() {
    if [ "$LADER" = "curl" ]; then
        curl -fL --progress-bar -o "$2" "$1"
    else
        wget -q --show-progress -O "$2" "$1"
    fi
}

# Das gepinnte Paket fuer diesen Rechnertyp: Name, Groesse, SHA-256.
ffmpeg_paket() {
    case "$BTBN_SYSTEM" in
        linux64)
            FFMPEG_DATEI="ffmpeg-n9.1-7-gb19b76de55-linux64-gpl-9.1.tar.xz"
            FFMPEG_SHA256="1baa4ab43583a6c9882e7c7e61ed3bf16f8f09254c9a4265d616c30fe1fdf173" ;;
        linuxarm64)
            FFMPEG_DATEI="ffmpeg-n9.1-7-gb19b76de55-linuxarm64-gpl-9.1.tar.xz"
            FFMPEG_SHA256="4d1269102e02fc809d6564c8c914b955e8210c7cda4a0ae6abaa8601a6388c0f" ;;
    esac
}

# Laedt das Paket nach $1: erst vom Spiegel, dann von BtbN, jedes Mal mit
# Pruefsumme. Eine falsche Datei wird verworfen.
ffmpeg_laden() {
    local ziel="$1" quelle
    for quelle in "$FFMPEG_SPIEGEL/$FFMPEG_DATEI" "$FFMPEG_BTBN/$FFMPEG_DATEI"; do
        rm -f "$ziel"
        echo "    von $quelle"
        if datei_laden "$quelle" "$ziel" \
            && [ "$(sha256sum "$ziel" | cut -d' ' -f1)" = "$FFMPEG_SHA256" ]; then
            return 0
        fi
        echo "    (diese Quelle ging nicht oder die Pruefsumme stimmt nicht)"
    done
    return 1
}

# Seit 1.6.1 (wie werkzeuge_alt.go): Bis 1.3.0 lud dieses Skript BtbN-Builds
# von 8.1 (oder 9.0), die eine Sicherheitsluecke haben (CVE-2026-125178). Die
# werden einmal ersetzt; danach merkt sich das eine Datei, und eine bewusst
# hineingelegte alte Fassung bleibt.
ABGELOEST="$WERKZEUGE/ffmpeg-abgeloest.txt"
ffmpeg_veraltet() {
    [ -e "$ABGELOEST" ] && return 1
    local werkzeug
    for werkzeug in ffmpeg ffprobe; do
        "$WERKZEUGE/$werkzeug" -version 2>/dev/null | head -1 \
            | grep -qE '^ff(mpeg|probe) version n(8\.1|9\.0)(\.[0-9]+)?-[0-9]+-g[0-9a-f]+-[0-9]{8}' \
            && return 0
    done
    return 1
}

schritt "Pruefe ffmpeg"

if ffmpeg_taugt "$WERKZEUGE/ffmpeg" && [ -x "$WERKZEUGE/ffprobe" ] && ! ffmpeg_veraltet; then
    ok "schon da und tauglich: $("$WERKZEUGE/ffmpeg" -hide_banner -version | head -1 | cut -d' ' -f1-3)"
else
    ffmpeg_paket
    echo "    Lade FFmpeg $FFMPEG_FASSUNG ($FFMPEG_DATEI)"
    echo "    (rund 60 MB - je nach Leitung einige Sekunden bis Minuten)"

    AUFRAEUMEN=$(mktemp -d "$ZIEL/.installation-XXXXXX") \
        || fehler "Kein Platz fuer die Zwischendateien in $ZIEL."

    ffmpeg_laden "$AUFRAEUMEN/ffmpeg.tar.xz" \
        || fehler "Herunterladen fehlgeschlagen." \
                  "Datei: $FFMPEG_DATEI" \
                  "Bitte die Internetverbindung pruefen."
    tar -xJf "$AUFRAEUMEN/ffmpeg.tar.xz" -C "$AUFRAEUMEN" \
        || fehler "Entpacken fehlgeschlagen - die Datei ist vermutlich unvollstaendig."

    BINORDNER=$(dirname "$(find "$AUFRAEUMEN" -type f -name ffmpeg -path '*/bin/*' | head -1)")
    [ -x "$BINORDNER/ffmpeg" ] && [ -x "$BINORDNER/ffprobe" ] \
        || fehler "Im heruntergeladenen Paket fehlen ffmpeg oder ffprobe."
    ffmpeg_taugt "$BINORDNER/ffmpeg" \
        || fehler "Das geladene ffmpeg kann nicht alles, was ShrinkForge braucht" \
                  "(libvmaf, libsvtav1)."

    for werkzeug in ffmpeg ffprobe; do
        cp "$BINORDNER/$werkzeug" "$WERKZEUGE/$werkzeug.neu" \
            && chmod 755 "$WERKZEUGE/$werkzeug.neu" \
            && mv -f "$WERKZEUGE/$werkzeug.neu" "$WERKZEUGE/$werkzeug" \
            || fehler "$werkzeug liess sich nicht nach $WERKZEUGE kopieren."
    done
    echo "ShrinkForge hat hier FFmpeg $FFMPEG_FASSUNG abgelegt und tauscht ab jetzt nichts mehr von selbst aus." > "$ABGELOEST"
    ok "$("$WERKZEUGE/ffmpeg" -hide_banner -version | head -1 | cut -d' ' -f1-3) mit libvmaf und SVT-AV1"
fi

# ---------------------------------------------------------------------------

schritt "Lege Einstellungen und Schreibtisch-Symbole an"

"$ZIEL/shrinkforge" -starter || fehler "Die Symbole liessen sich nicht anlegen."

# Sucht den Schreibtisch genauso wie das Programm selbst: erst das System
# fragen (der Ordner heisst je nach Sprache anders), sonst die ueblichen Namen.
schreibtisch_finden() {
    local pfad name
    pfad=$(xdg-user-dir DESKTOP 2>/dev/null || true)
    if [ -n "$pfad" ] && [ "$pfad" != "$HOME" ] && [ -d "$pfad" ]; then
        echo "$pfad"
        return
    fi
    for name in Desktop Schreibtisch Arbeitsfläche; do
        if [ -d "$HOME/$name" ]; then
            echo "$HOME/$name"
            return
        fi
    done
}

cp "$QUELLE/ANLEITUNG.txt" "$ZIEL/ANLEITUNG.txt" 2>/dev/null
SCHREIBTISCH=$(schreibtisch_finden)
if [ -n "$SCHREIBTISCH" ]; then
    cp "$QUELLE/ANLEITUNG.txt" "$SCHREIBTISCH/ShrinkForge-Anleitung.txt" 2>/dev/null \
        && ok "Anleitung liegt auf dem Schreibtisch"
fi

# Damit im Terminal einfach "shrinkforge" reicht. Ubuntu nimmt ~/.local/bin
# ab dem naechsten Anmelden von selbst in den Suchpfad auf.
mkdir -p "$HOME/.local/bin" \
    && ln -sf "$ZIEL/shrinkforge" "$HOME/.local/bin/shrinkforge" \
    && ok "im Terminal aufrufbar als: shrinkforge (ab dem naechsten Anmelden)"

# Seit 0.22.0: der Befehl mkv2mp4 (alle MKV im aktuellen Ordner nach MP4).
# Den alten Befehl gibt es noch eine Weile, er fuehrt zu ShrinkForge.
ln -sf "$ZIEL/shrinkforge" "$HOME/.local/bin/cloudforge" 2>/dev/null || true

# Ein kleines Skript statt eines Links, weil es shrinkforge mit -mkv2mp4 ruft.
cat > "$HOME/.local/bin/mkv2mp4" <<SKRIPT \
    && chmod +x "$HOME/.local/bin/mkv2mp4" \
    && ok "im Terminal aufrufbar als: mkv2mp4"
#!/bin/bash
# Von ShrinkForge angelegt: packt alle MKV im aktuellen Ordner nach MP4 um.
exec "$ZIEL/shrinkforge" -mkv2mp4 "\$@"
SKRIPT

# Seit 0.24.0: der Befehl av1nachhevc (alle AV1 im aktuellen Ordner nach H.265).
cat > "$HOME/.local/bin/av1nachhevc" <<SKRIPT \
    && chmod +x "$HOME/.local/bin/av1nachhevc" \
    && ok "im Terminal aufrufbar als: av1nachhevc"
#!/bin/bash
# Von ShrinkForge angelegt: wandelt alle AV1-Videos im aktuellen Ordner nach H.265 um.
exec "$ZIEL/shrinkforge" -av1nachhevc "\$@"
SKRIPT

if [ -n "$ZEITPLAN_WAR_AN" ]; then
    "$ZIEL/shrinkforge" -zeitplan an >/dev/null 2>&1 \
        && ok "Zeitplan wieder eingeschaltet (jetzt shrinkforge-zeitplan)" \
        || printf '    Hinweis: Zeitplan bitte neu einschalten: shrinkforge -zeitplan an\n'
fi

# ---------------------------------------------------------------------------

schritt "Abschlusspruefung"

"$ZIEL/shrinkforge" -bericht "$ZIEL/arbeit" >/dev/null 2>&1 \
    || fehler "Die Abschlusspruefung ist gescheitert." \
              "Zum Nachsehen:  $ZIEL/shrinkforge -bericht $ZIEL/arbeit"
ok "ShrinkForge findet ffmpeg und seine Einstellungen"

echo
echo "================================================================"
echo " FERTIG - ShrinkForge ist eingerichtet."
echo "================================================================"
echo
if [ -n "$SCHREIBTISCH" ]; then
    echo " So geht es: Doppelklick auf \"ShrinkForge: Oberflaeche\" - die Seite"
    echo " oeffnet sich im Browser. Oder Videodateien und Ordner mit der Maus"
    echo " auf das Symbol \"ShrinkForge: Dateien umwandeln\" ziehen."
    echo
    echo " Die Anleitung liegt auf dem Schreibtisch: ShrinkForge-Anleitung.txt"
else
    echo " Kein Schreibtisch gefunden - im Terminal benutzen:"
    echo "   $ZIEL/shrinkforge DATEI_ODER_ORDNER"
    echo " Die Oberflaeche (im Browser dieses Rechners):"
    echo "   $ZIEL/shrinkforge -oberflaeche"
    echo
    echo " Die Anleitung: $ZIEL/ANLEITUNG.txt"
fi
echo
echo " Alle Moeglichkeiten:  $ZIEL/shrinkforge -hilfe"
echo " Einstellungen:        $ZIEL/shrinkforge.ini"
echo

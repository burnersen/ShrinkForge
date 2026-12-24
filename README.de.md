<div align="center">

# 🗜️ ShrinkForge

[English](README.md) · **Deutsch**

### Videos platzsparend nach H.265 oder AV1 umwandeln – unter Linux und Windows, mit dem Prozessor oder einer NVIDIA-Karte.

**Videos auf einer einfachen Webseite auswählen (oder auf ein Schreibtisch-Symbol ziehen) – ShrinkForge misst die Qualität, wandelt um, prüft das Ergebnis und legt es ordentlich ab.**
Das Original wird erst angefasst, wenn das Ergebnis fertig, geprüft und sicher in der Cloud liegt.

<p align="center"><img src="screenshots/01-check.png" alt="Prüfen: was jedes Video spart" width="720"></p>
<p align="center"><img src="screenshots/02-converting.png" alt="Umwandeln: ShrinkForge misst zuerst die Qualität" width="720"></p>

*⚙️ Der schlanke kleine Bruder von [NVENCForge](https://github.com/burnersen/NVENCForge): gleiche Idee, gleiche Ordner-Logik, gleiche Art von Einstellungsdatei – läuft aber unter Linux und Windows, auf dem Server und zu Hause, und rechnet mit dem Prozessor (x265, SVT-AV1) oder, wenn eine da ist, mit einer NVIDIA-Karte (NVENC, mit den in NVENCForge gemessenen Einstellungen).*

[![CI](https://github.com/burnersen/ShrinkForge/actions/workflows/ci.yml/badge.svg)](https://github.com/burnersen/ShrinkForge/actions/workflows/ci.yml)
[![Linux x86_64 | ARM64](https://img.shields.io/badge/Linux-x86__64%20%7C%20ARM64-FCC624?logo=linux&logoColor=black)](#-voraussetzungen)
[![Windows x64 | ARM64](https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-0078D4)](#-voraussetzungen)
[![NVIDIA NVENC](https://img.shields.io/badge/NVIDIA-NVENC-76B900?logo=nvidia&logoColor=white)](#-voraussetzungen)
[![H.265 und AV1](https://img.shields.io/badge/H.265%20%7C%20AV1-x265%20%7C%20SVT--AV1-6E4C9E)](ANLEITUNG.md#-so-arbeitet-shrinkforge)
[![Erprobt mit pCloud Drive](https://img.shields.io/badge/Cloud-pCloud%20Drive-17BED0)](#-voraussetzungen)
[![Geschrieben in Go](https://img.shields.io/badge/Geschrieben%20in-Go-00ADD8?logo=go)](ANLEITUNG.md#-selbst-bauen)
[![Lizenz: GPLv3](https://img.shields.io/badge/Lizenz-GPLv3-blue)](#-lizenz-und-haftung)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Unterst%C3%BCtzen-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Neueste Fassung herunterladen](https://github.com/burnersen/ShrinkForge/releases/latest)** · **[📖 Ausführliche Anleitung](ShrinkForge-Installer/ANLEITUNG.txt)** · **[🌐 Webseite](https://tech.burnersen.de/tools/cloudforge/)** · **[☕ Kaffee spendieren](https://ko-fi.com/burnersen)**

<sub>🇬🇧 In English: [tech.burnersen.de/en/tools/cloudforge-en](https://tech.burnersen.de/en/tools/cloudforge-en/)</sub>

*Kostenlos für alle, privat wie beruflich – freie Software unter der [GPLv3](#-lizenz-und-haftung), Quelltext offen.*

</div>

> 💜 Gefällt dir ShrinkForge? Ein ⭐ auf GitHub hilft anderen, das Projekt zu finden. Oder [erzähl mir, wofür du es nutzt](https://github.com/burnersen/ShrinkForge/issues/new).

> ⚠️ Kostenlose Hobby-Software ohne Gewähr, Nutzung auf eigene Gefahr. Umwandeln kostet immer etwas Qualität: Von allem Unersetzlichen vorher eine unabhängige Sicherung machen.

## ✨ Was ShrinkForge macht

Gedacht für große Video-Sammlungen in einem eingebundenen Cloud-Speicher (erprobt mit **pCloud Drive**) oder einem normalen Ordner, auf Linux-Server, Linux-Desktop oder Windows-PC. Bedient wird es über eine lokale Webseite, ganz ohne Terminal.

- **Auto-CQ mit VMAF:** misst an mehreren Stellen jedes Films die Qualität und nimmt die kleinste Datei, die das Ziel noch hält.
- **H.265 oder AV1**, mit dem Prozessor (x265, SVT-AV1) oder automatisch mit einer NVIDIA-Karte (NVENC).
- **Der Inhalt entscheidet:** Was schon passt, bleibt liegen. Was sich nicht lohnt, wird nur verlustfrei umgepackt.
- **Ab Werk MP4, das iPhone, Apple TV und Co. direkt abspielen**, auf Knopfdruck MKV. Dolby Vision wird HDR10, Halbbilder werden Vollbilder.
- **Sicher für deine Originale:** Das Original wandert erst nach `originals/`, wenn das Ergebnis fertig, geprüft und hochgeladen ist.
- **Läuft im Hintergrund:** Automatik-Ordner mit Zeitplan, nächste Datei wird vorab geholt, und arbeitest du am Rechner, tritt ShrinkForge zurück.
- **Repariert Videos:** findet, warum eins ruckelt oder Bild und Ton auseinanderlaufen, und behebt es ohne Umwandeln und ohne Verlust, einzeln, für ganze Ordner oder beim Umwandeln von selbst.
- **Extras:** DaVinci-Resolve-Modus, Split und Join, Profile, Herunterfahren nach dem Lauf.

## 📋 Voraussetzungen

- **Windows** 10/11 (x64, ARM64) oder **Linux** (x86_64, aarch64), ein aktueller Browser.
- Ein normaler oder eingebundener Cloud-Ordner.
- Optional eine NVIDIA-Karte. Ohne Karte rechnet der Prozessor, das dauert nur länger.
- ffmpeg wird automatisch geladen (feste, geprüfte Fassung). Kein sudo, keine Paketinstallation.

## 📦 Einrichten

**Windows:** `shrinkforge-windows-x64.exe` aus dem [neuesten Release](https://github.com/burnersen/ShrinkForge/releases/latest) laden, doppelklicken (bei SmartScreen: *Weitere Informationen* → *Trotzdem ausführen*), auf der Seite einmal *ffmpeg laden* klicken. Fertig.

**Linux** (als normaler Benutzer, nicht mit sudo):

```bash
curl -LO https://github.com/burnersen/ShrinkForge/releases/latest/download/ShrinkForge-Installer.tar.gz
tar xzf ShrinkForge-Installer.tar.gz
bash ShrinkForge-Installer/installieren.sh
```

Das Skript richtet alles in `~/shrinkforge/` ein, samt Schreibtisch-Symbolen. Zum Aktualisieren einfach nochmal ausführen.

Wie die Seite, die Symbole und alle Einstellungen funktionieren, steht in der **[ausführlichen Anleitung](ANLEITUNG.md)**.

## 📜 Lizenz und Haftung

Freie Software unter der [GPLv3](LICENSE) (`GPL-3.0-only`), kostenlos für alle, privat wie beruflich. Wer sie weitergibt, muss den Quelltext unter derselben Lizenz mitliefern. Eine eigene Lizenz für Firmen gibt es auf Anfrage per [Issue](https://github.com/burnersen/ShrinkForge/issues). Umgewandelt wird mit [FFmpeg](https://ffmpeg.org/) (GPL), das nicht Teil dieses Repos ist.

Ohne jede Gewähr, Nutzung auf eigene Gefahr. [Rückmeldungen](https://github.com/burnersen/ShrinkForge/issues) sind immer willkommen, und wer mag, kann mir [einen Kaffee spendieren](https://ko-fi.com/burnersen). ☕

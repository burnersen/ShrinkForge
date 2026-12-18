<div align="center">

# 🗜️ ShrinkForge

[English](README.md) · **Deutsch**

### Videos platzsparend nach H.265 oder AV1 umwandeln – unter Linux und Windows, mit dem Prozessor oder einer NVIDIA-Karte.

**Videos auf einer einfachen Webseite auswählen (oder auf ein Schreibtisch-Symbol ziehen) – ShrinkForge misst die Qualität, wandelt um, prüft das Ergebnis und legt es ordentlich ab.**
Das Original wird erst angefasst, wenn das Ergebnis fertig, geprüft und sicher in der Cloud liegt.

*⚙️ Der schlanke kleine Bruder von [NVENCForge](https://github.com/burnersen/NVENCForge): gleiche Idee, gleiche Ordner-Logik, gleiche Art von Einstellungsdatei – läuft aber unter Linux und Windows, auf dem Server und zu Hause, und rechnet mit dem Prozessor (x265, SVT-AV1) oder, wenn eine da ist, mit einer NVIDIA-Karte (NVENC, mit den in NVENCForge gemessenen Einstellungen).*

[![CI](https://github.com/burnersen/ShrinkForge/actions/workflows/ci.yml/badge.svg)](https://github.com/burnersen/ShrinkForge/actions/workflows/ci.yml)
[![Linux x86_64 | ARM64](https://img.shields.io/badge/Linux-x86__64%20%7C%20ARM64-FCC624?logo=linux&logoColor=black)](#-voraussetzungen)
[![Windows x64 | ARM64](https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-0078D4)](#-voraussetzungen)
[![NVIDIA NVENC](https://img.shields.io/badge/NVIDIA-NVENC-76B900?logo=nvidia&logoColor=white)](#-voraussetzungen)
[![H.265 und AV1](https://img.shields.io/badge/H.265%20%7C%20AV1-x265%20%7C%20SVT--AV1-6E4C9E)](#-so-arbeitet-shrinkforge)
[![Erprobt mit pCloud Drive](https://img.shields.io/badge/Cloud-pCloud%20Drive-17BED0)](#-voraussetzungen)
[![Geschrieben in Go](https://img.shields.io/badge/Geschrieben%20in-Go-00ADD8?logo=go)](#-selbst-bauen)
[![Lizenz: GPLv3](https://img.shields.io/badge/Lizenz-GPLv3-blue)](#-lizenz)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Unterst%C3%BCtzen-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Neueste Fassung herunterladen](https://github.com/burnersen/ShrinkForge/releases/latest)** · **[📖 Ausführliche Anleitung](ShrinkForge-Installer/ANLEITUNG.txt)** · **[🌐 Webseite](https://tech.burnersen.de/tools/cloudforge/)** · **[☕ Kaffee spendieren](https://ko-fi.com/burnersen)**

<sub>🇬🇧 In English: [tech.burnersen.de/en/tools/cloudforge-en](https://tech.burnersen.de/en/tools/cloudforge-en/)</sub>

*Kostenlos für alle, privat wie beruflich – freie Software unter der [GPLv3](#-lizenz), Quelltext offen.*

</div>

> 💜 **Nutzt du ShrinkForge und es gefällt dir?** Ein ⭐ auf GitHub ist die einfachste Art, mir das zu sagen, und es bringt mehr, als man denkt: Sterne sind der sichtbare Beweis, dass ein Projekt gute Arbeit leistet, und darüber finden andere kleine Projekte wie dieses überhaupt erst Leute. Oder [erzähl mir, wofür du es nutzt](https://github.com/burnersen/ShrinkForge/issues/new), ich lese jede Nachricht. Danke, dass du da bist!

---

**📑 Inhalt**

- [Was ShrinkForge macht](#-was-shrinkforge-macht)
- [So arbeitet ShrinkForge](#-so-arbeitet-shrinkforge)
- [Voraussetzungen](#-voraussetzungen)
- [Einrichten](#-einrichten) (Windows und Linux)
- [Benutzen](#-benutzen)
- [Einstellungen](#-einstellungen)
- [Sicherheit für deine Originale](#-sicherheit-für-deine-originale)
- [Selbst bauen](#-selbst-bauen)
- [Aufbau des Quelltexts](#-aufbau-des-quelltexts)
- [Lizenz](#-lizenz)

---

> 🏷️ **ShrinkForge hieß bis 0.31 CloudForge.** Einmal das Einrichtungs-Skript ab 0.32 laufen lassen, und alles zieht von `~/cloudforge` nach `~/shrinkforge` um (Einstellungen, Werkzeuge, Protokoll, Zeitplan); der Befehl `cloudforge` geht noch eine Weile weiter.

> ⚠️ **Vorher lesen:** ShrinkForge ist kostenlose Hobby-Software ohne jede Gewähr, die Nutzung erfolgt auf eigene Gefahr. Umwandeln kostet immer etwas Qualität: von allem, was unersetzlich ist, vorher eine unabhängige Sicherung machen. Mehr im Haftungsausschluss am Ende.

## ✨ Was ShrinkForge macht

ShrinkForge ist für große Video-Sammlungen gedacht: in einem Cloud-Speicher, der als Ordner eingebunden ist (gebaut und erprobt mit **pCloud Drive**), oder in einem ganz normalen Ordner, auf einem Linux-Server, einem Linux-Desktop oder einem Windows-PC. Es wandelt die Videos in das platzsparende Format **H.265** (HEVC, ab Werk) oder **AV1** um und misst dabei für jede Datei selbst nach, wie stark es komprimieren darf, damit das Bild gut bleibt. Das Ergebnis ist meistens nur noch halb so groß oder kleiner.

Bedient wird es ohne Terminal: Eine Webseite, die nur dieser Rechner öffnen kann, zeigt die Ordner, sagt vorher für jedes Video, was passieren würde, startet, zeigt alles live und hat alle Einstellungen. Ihre Adresse bleibt immer gleich (Lesezeichen setzen). Videos und Ordner lassen sich aus dem Explorer direkt ins Fenster ziehen (seit 1.5.0), auf einem Linux-Desktop auch auf ein Symbol.

- **Webseite auf Deutsch und Englisch** – Videos auswählen, prüfen, umwandeln, Messungen und Fortschritt live sehen, anhalten, Automatik-Ordner und Zeitplan, alle Einstellungen, das Protokoll. Sie lauscht nur auf diesem Rechner (127.0.0.1) und nur mit ihrem Schlüssel; auf einem Server benutzt man sie über den Remote-Desktop.
- **Windows und Linux** – unter Windows eine einzige Datei (`shrinkforge-windows-x64.exe` oder ARM64), kein Installer: Doppelklick öffnet die Seite, ffmpeg kommt mit einem Klick. Unter Linux richtet das Einrichtungs-Skript alles ein, ohne sudo.
- **Prozessor oder NVIDIA-Karte** – ohne Karte rechnen x265 oder SVT-AV1. Mit einer NVIDIA-Karte nimmt ShrinkForge sie von selbst (NVENC: H.265, ab RTX 40 auch AV1), mit den in NVENCForge gemessenen Einstellungen: eigene Qualitätsskala der Karte, Lookahead, B-Frames, AQ, Entpacken und Verkleinern auf der Karte. Qualitätsziel, Ton, Prüfungen und Namen bleiben genau gleich.
- **Auto-CQ mit VMAF** – an mehreren Stellen jedes Films wird probeweise umgewandelt und mit dem Original verglichen. Gewählt wird die kleinste Datei, die das Qualitätsziel noch hält. Videos unter 1080p werden dafür auf 1080p vergrößert gemessen – so, wie sie im Vollbild aussehen. Seit 0.30.0 liegen die Stellen auf den schwersten Szenen des Films (aus den Paketgrößen gelesen, in Sekunden, ohne Dekodieren; Vorspann, Abspann und Schwarzbilder bleiben außen vor), und verfehlt schon der bessere Anker das Ziel, geht die Suche Stufe für Stufe tiefer, solange jede Stufe noch genug Qualität bringt – beides wie in NVENCForge.
- **H.265 oder AV1** – ab Werk H.265: das spielen Apple TV 4K, iPhone, Mac, Infuse und AirPlay ohne Umweg. AV1 wird bei gleicher Qualität etwa 10 % kleiner und schneller berechnet (gemessen an einem 1080p-Testclip), spielt aber längst nicht überall (das Apple TV 4K etwa zeigt dann nur Ton). Umgeschaltet wird mit einem Klick, siehe [Benutzen](#-benutzen).
- **AV1 nachträglich nach H.265** – AV1-Videos, die du aufs Symbol ziehst, werden immer H.265, ohne Lücke: auch kurze Clips, Halbbilder und AV1-Dateien in einem `output`-Ordner. Dabei gilt ein strengeres Qualitätsziel (VMAF 96, Perzentil 93), und das Bild wird höchstens 40 % größer als das AV1 (einstellbar). Der Befehl `av1nachhevc` macht das für einen ganzen Ordner an Ort und Stelle. Mit `codec=av1` geht es andersherum: H.265 wird dann immer AV1. Gemessen an einem schlanken 1080p-AV1-Testclip (1,9 Mbit/s): 30 % größer ergibt VMAF-Mittel 95,7 gegen das AV1, 62 % größer 96,6; fettere AV1 werden oft kaum größer.
- **Einfach reinziehen, der Inhalt entscheidet** – ein kurzer Blick mit ffprobe (Sekunden) entscheidet, was passiert, der Dateiname zählt nicht. Was schon passt, wird nicht angefasst, siehe [So arbeitet ShrinkForge](#-so-arbeitet-shrinkforge).
- **Lohnt sich nicht? Dann nur umpacken** – ist eine Datei schon im Zielformat, H.264 unter 720p, schon sehr schlank oder würde sie kaum kleiner, bleibt das Bild bitgleich. Liegt sie auch schon im richtigen Behälter, passiert gar nichts.
- **Auch Halbbilder** – 1080i-TV-Aufnahmen und andere Videos aus Halbbildern macht bwdif vorher zu Vollbildern, dann werden sie umgewandelt, wie in NVENCForge (seit 0.31.0).
- **Hängt nie, scheitert selten** – liefert FFmpeg 5 Minuten lang kein neues Bild, wird es beendet, statt die Warteschlange stundenlang aufzuhalten. Scheitert ein Umwandeln an Untertiteln oder einer kopierten Tonspur, gibt es einen neuen Versuch ohne Untertitel, danach nur mit den AAC-Spuren; klappt auch das nicht, bleibt das Original. Beides wie in NVENCForge.
- **Dolby Vision wird HDR10** – Profil 7 und 8 haben eine HDR10-Grundschicht, daraus wird ein HDR10-Video (mit Zeile im Protokoll). Profil 5 hat keine, solche Dateien überspringt ShrinkForge ganz, das Original bleibt, wie es ist.
- **MP4 oder MKV** – ab Werk MP4, das iPhone und andere Apple-Geräte ohne Zusatz-App abspielen (H.265 mit der Kennung `hvc1`, die Apple verlangt); auf Knopfdruck MKV. Ton: vorn AAC Stereo als Standardspur (aus Surround dialogfreundlich gemischt), bei Surround danach AAC 5.1, dann alle Originalspuren; beide AAC-Spuren entstehen aus der deutschen Spur (`tonSprache`), sonst aus der ersten. Seit 0.27.0 wird alles MP4: DTS-, TrueHD-, Opus- und FLAC-Ton ist dort nur als AAC da, Bild-Untertitel (PGS, VobSub) kommen als Datei daneben (`Film.h265.ger.sup`, Infuse und VLC laden sie), Schriften entfallen. Untertitel schalten sich nie von selbst ein, außer erzwungene. Schon fertige MKV macht der Befehl `mkv2mp4` nachträglich zu MP4, das Bild bleibt dabei bitgleich.
- **Prüfkette** – Größe, Spieldauer, Bildanzahl, Ton- und Untertitelspuren werden mit dem Original verglichen; auf Wunsch wird jedes Ergebnis komplett durchgelesen.
- **DaVinci Resolve, Split und Join** (seit 1.2.0, wie in NVENCForge) – *Zerlegen* macht aus einem Film das unveränderte Bild (`NAME.NoSound.mp4`), jede Tonspur so, dass Resolve sie liest (AC3, DTS, TrueHD, FLAC ... werden AAC, 5.1(side) und 7.1 werden 5.1 mit den Kanälen an der richtigen Stelle, höchstens 48 kHz) und gereinigte Untertitel (`.srt`, der Reiniger streicht Werbezeilen, die Liste ist änderbar). *Zusammenfügen* macht daraus nach dem Schnitt wieder eine MKV (`NAME.sub.mkv`), als Warteschlange nach den Namen. *Split* und *Join* machen dasselbe verlustfrei 1:1: jede Spur in ihrem eigenen Format (`.ac3`, `.dts`, `.ass`, `.sup` ...), nichts neu gemacht, nichts gereinigt, Ergebnis `NAME.joined.mkv`. Welche Spuren herauskommen, wählt man mit Häkchen, auch für alle Dateien auf einmal nach Sprache.
- **Ton nach Wahl** (seit 1.2.0) – `tonArt`: *beides* (ab Werk: AAC Stereo und 5.1 vorn, dahinter alle Originale 1:1), *kopieren* (jede Spur 1:1) oder *aac* (alles AAC, spielt überall). Neu gemachter Ton bekommt die Kanäle an die richtige Stelle, wie im DaVinci-Modus.
- **Profile, Herunterfahren, Papierkorb** (seit 1.2.0) – die ganzen Einstellungen unter einem Namen speichern und laden, auch eins nur für die Automatik; den Rechner nach dem Lauf herunterfahren (eine Minute zum Abbrechen); `originalBehandlung=loeschen` legt das Original in den Papierkorb von Windows oder Linux, statt es endgültig zu löschen. Die Automatik lässt Dateien liegen, die gerade noch wachsen (Download, Kopie).
- **Abbrechen ist vorgesehen**: *Anhalten* auf der Seite, Fenster zu oder Strg+C, Halbfertiges wird weggeräumt, das Original fasst ShrinkForge dabei nicht an, Fertiges bleibt fertig.
- **Nächste Datei vorab holen** – während ein Film umgewandelt wird, kommt der nächste schon aus der Cloud (spart etwa 3 Minuten je Film).
- **Übersicht wie bei NVENCForge** – Fortschritt, Tempo, Restzeit und erwartete Größe; die Zeitschätzung lernt aus den letzten Filmen.
- **Automatik und Zeitplan** – einen festen Ordner abarbeiten, auf Wunsch alle 30 Minuten von selbst, ganz ohne Fenster.
- **Bilanz und Protokoll** – was dieser Lauf und alle Läufe zusammen gespart haben; ein Protokoll je Tag.
- **Du hast Vorrang** – ffmpeg rechnet und liest nur, wenn sonst niemand etwas braucht, auch gegenüber einer RDP- oder SSH-Sitzung. Arbeitest du am Rechner, tritt ShrinkForge zurück (unter Linux gemessen: unter 5 % statt fast alle Kerne); machst du nichts, rechnet es mit voller Kraft. Ganz ohne root. Unter Windows läuft jedes ffmpeg mit der niedrigsten Priorität.

## 🔄 So arbeitet ShrinkForge

Zuerst entscheidet ein kurzer Blick auf den Inhalt, was mit einer Datei passiert (mit `codec=hevc` und `container=mp4`, wie ab Werk):

| Drin ist | Was passiert |
|---|---|
| H.265 in MP4 (mit `hvc1` und AAC Stereo vorn) | nichts, ist fertig und bleibt liegen |
| H.265 sonst | nur umpacken: richtiger Behälter, Kennung `hvc1`, AAC Stereo vorn (bei Surround dazu AAC 5.1) |
| H.264 | umwandeln, wenn es mindestens `mindestErsparnisProzent` kleiner wird; sonst bleibt das Bild, eine MKV wird umgepackt, eine MP4 bleibt liegen; so oder so bekommt der Name das Zeichen `.cf` vor Auflösung und Codec (`NAME.cf.h264.mp4`), damit sie beim nächsten Mal nicht wieder gemessen wird. Soll sie doch umgewandelt werden, nimm das `cf` aus dem Namen |
| AV1 | immer nach H.265 umwandeln, mit strengeren Zielen (`wechselZielVMAF`, `wechselZielVMAFPerzentil`) und höchstens `wechselMaxProzent` (140 %) des alten Bildes |
| alles andere (MPEG-2, VC-1, XviD …) | immer umwandeln, auch ohne Ersparnis |

Mit `codec=av1` gilt dasselbe mit AV1 als Ziel, und H.265 wird dann immer AV1, genau dafür ist der Umschalter da. Clips unter 30 Sekunden sind zu kurz zum Messen; sie werden mit festem, sicherem CRF umgewandelt (H.265: 18, etwa VMAF 97,5). Würden beim Umwandeln von AV1 nach H.265 (oder zurück) Bilder fehlen, bleibt das Original unangetastet und wird beim nächsten Lauf erneut versucht. Ziehst du den `output`-Ordner selbst hinein, entscheidet auch dort der Inhalt, und die Ergebnisse bleiben darin. Mit `container=mp4` wird seit 0.27.0 jede Datei MP4; MKV bleibt nur, was ohne Umwandeln ein Bildformat hätte, das in MP4 nicht spielt (etwa MPEG-2 aus Halbbildern).

Jede Datei, die umgewandelt wird, durchläuft fünf Schritte:

| Schritt | Was passiert |
|---|---|
| **1. Datei holen** | Kopie aus dem Cloud-Ordner auf die lokale Platte. Auf dem Cloud-Ordner selbst wird nie gerechnet. Kommt dabei 10 Minuten lang kein einziges Byte an (Cloud hängt), gibt ShrinkForge diese Datei auf und macht mit der nächsten weiter, statt ewig zu warten. |
| **2. Qualität messen** | Kurze Stücke an 5 Stellen des Films werden probeweise umgewandelt und per **VMAF** (ein Maß für die Bildqualität, 100 = wie das Original) verglichen. Gewählt wird der höchste **CRF** (Kompressionsstufe), der das Ziel mindestens hält – ab Werk ein 5-%-Perzentil von 92 (95 % der gemessenen Bilder erreichen mindestens VMAF 92) und zugleich ein Mittelwert von mindestens 95. Danach steht auch fest, wie groß das Ergebnis etwa wird; spart es zu wenig, wird die Datei nur umgepackt. Liegt die Vorhersage knapp an der Schwelle, prüft eine Größenprobe an 20 Stellen über den ganzen Film nach, bevor umgewandelt wird. |
| **3. Umwandeln** | H.265 mit x265 (ab Werk preset `superfast`, Main10) oder AV1 mit SVT-AV1 (preset 9), jeweils 10 Bit gegen Streifen in Farbverläufen, ein Schlüsselbild alle 2 Sekunden (zum Spulen und Streamen). HDR10 behält seine Farbangaben samt Mastering-Display und MaxCLL. Ton: vorn AAC Stereo (192 kbit/s, Standardspur), bei Surround AAC 5.1 (448 kbit/s), dahinter die Originale. Textuntertitel kommen in MP4 als `mov_text` mit dreistelligem Sprachcode, Bild-Untertitel wie PGS oder VobSub als Datei daneben (`.sup`, `.mks`), Ton, den MP4 nicht aufnimmt, als AAC; das Protokoll nennt es. In MKV bleiben Untertitel, Kapitel und Anhänge erhalten. Auf Wunsch wird dabei verkleinert (`maxAufloesung`, etwa 4K auf 1080p). |
| **4. Prüfen** | Das Ergebnis wird gegen das Original geprüft: Größe, Spieldauer, Anzahl der Bilder, Bildformat (bei H.265 in MP4 auch die Kennung `hvc1`), alle Spuren. |
| **5. Ergebnis ablegen** | Hochladen unter einem Zwischennamen – unter seinem richtigen Namen erscheint das Ergebnis erst, wenn es vollständig da ist. Erst dann wandert das Original nach `originals/`. |

Danach sieht der Ordner so aus:

```text
Daten/
├── output/
│   └── Film.h265.mp4     das neue, kleine Video
└── originals/
    └── Film.mp4          dein Original, unverändert
```

Der Name sagt, was drin ist: `Film.h265.mp4`, mit AV1 `Film.av1.mp4`, mit MKV `.mkv` am Ende. Nur umgepackte Dateien heißen nach ihrem Bildformat, zum Beispiel `Film.h264.mp4`. Einen Verlauf zeigt der Name nie: Wird `Film.av1.mp4` nach H.265 umgewandelt, heißt das Ergebnis `Film.h265.mp4`, nicht `Film.av1.h265.mp4`.

Der Name des Ergebnisses wird dabei aufgeräumt: Leer- und Sonderzeichen werden zu Punkten, der Titel bleibt, dahinter stehen Auflösung und HDR genau einmal, dann der Codec. Aus `Mein Film (2020) [1080p].mkv` wird `Mein.Film.2020.1080p.h265.mp4`. Wörter der Liste `namensfilter` in der INI (`bluray`, `web`, `dl`, `german`, `10bit`, `dts` …) fallen weg, aber nur hinter dem Titel (nach dem Jahr, einer Folge wie `S01E01` oder der ersten Angabe wie `1080p`) und nur neben einer anderen Angabe oder ganz am Ende. So wird `Charlottes Web (2006) German DL 1080p BluRay x264-GRP.mkv` zu `Charlottes.Web.2006.1080p.h265.mp4`, und kein Wort eines Titels geht verloren. Das Original behält seinen Namen.

## 📋 Voraussetzungen

- **Linux** auf x86_64 (normale PCs und Server) oder aarch64 (ARM), oder **Windows** 10/11 auf x64 oder ARM64. Die ARM-Fassungen werden mitgebaut, sind aber noch nicht auf echter ARM-Hardware erprobt.
- Ein Cloud-Speicher, der als Ordner eingebunden ist – erprobt mit **pCloud Drive**. Ein ganz normaler Ordner funktioniert genauso.
- Ein Browser für die Seite (jeder aktuelle). Unter Linux für die Schreibtisch-Symbole ein Desktop wie **XFCE** (dort erprobt); ohne Desktop geht alles auch im Terminal.
- Linux: `curl` oder `wget`, `tar` und `xz` für die Einrichtung. **Kein sudo, keine Paketinstallation:** ffmpeg 9.1 (mit libvmaf, x265 und SVT-AV1) lädt das Einrichtungs-Skript selbst, die statischen Builds von [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds) vom Monatsende November 2026. Das ffmpeg aus den Ubuntu-Paketquellen taugt nicht, ihm fehlt libvmaf. Windows: nichts; ffmpeg 9.1 von [gyan.dev](https://www.gyan.dev/ffmpeg/builds/) holt die Seite mit einem Klick (rund 265 MB).
- **Feste FFmpeg-Fassung:** Geladen wird immer genau die geprüfte Fassung 9.1, fest über Größe und SHA-256, erst aus dem Spiegel im Release [ffmpeg-9.1](https://github.com/burnersen/cryptbridge-v2/releases/tag/ffmpeg-9.1) von CryptBridge-v2, dann von der Quelle. Keine Betas, nie „latest“. Wer selbst eine andere Fassung in den Ordner `tools` legt (ältere oder neuere), bekommt genau diese; die Seite zeigt dann „eigene“, und *Über → Auf die geprüfte Fassung zurücksetzen* holt 9.1 wieder.
- **Wahlweise eine NVIDIA-Grafikkarte** mit aktuellem Treiber. ShrinkForge findet sie selbst und nimmt den Prozessor, wenn sie fehlt oder sich verweigert.
- **Geduld** ohne Karte: gemessen auf 4 Kernen an 1080p mit 30 Bildern/s rechnet H.265 (`superfast`) 1,3-mal so schnell wie Echtzeit (mit 8 Bit 1,5-mal), AV1 (preset 9) 2,15-mal. Dazu kommen einige Minuten für die Qualitätsmessung je Film. Mit einer NVIDIA-Karte geht es um ein Vielfaches schneller.
- Die Seite spricht **Deutsch und Englisch** (oben rechts umschalten). Terminal, Einstellungsdatei und Anleitung sind deutsch.

## 📦 Einrichten

### Windows

1. `shrinkforge-windows-x64.exe` vom [neuesten Release](https://github.com/burnersen/ShrinkForge/releases/latest) laden (auf einem ARM-PC `shrinkforge-windows-arm64.exe`), nach Belieben in `shrinkforge.exe` umbenennen und in einen Ordner deiner Wahl legen.
2. Doppelklick. Die Seite öffnet sich im Browser. Windows SmartScreen warnt beim ersten Mal vielleicht, weil das Programm nicht signiert ist: *Weitere Informationen* → *Trotzdem ausführen*.
3. Auf der Seite einmal *ffmpeg laden* klicken. Fertig.

Einstellungen, Protokoll und ffmpeg liegen in `C:\Users\NAME\shrinkforge\`. Die Seite geht als eigenes Fenster auf (Edge oder Chrome im App-Modus, mit dem Symbol von ShrinkForge in der Taskleiste; unter *Einstellungen* lässt sich auf einen normalen Browser-Tab umstellen). Ein zweiter Doppelklick öffnet sie wieder; *Beenden* unten links beendet ShrinkForge, während eines Laufs erst nach einer Rückfrage. Aktualisieren: die exe ersetzen.

### Linux

Im Terminal – als normaler Benutzer, **nicht** mit sudo:

```bash
curl -LO https://github.com/burnersen/ShrinkForge/releases/latest/download/ShrinkForge-Installer.tar.gz
tar xzf ShrinkForge-Installer.tar.gz
bash ShrinkForge-Installer/installieren.sh
```

Ohne curl geht die erste Zeile genauso mit `wget` statt `curl -LO`.

Das Paket enthält das Einrichtungs-Skript, die Anleitung und das Programm für beide Rechnertypen; das Skript nimmt das passende. Es

- kopiert ShrinkForge nach `~/shrinkforge/` (eine vorhandene Fassung bleibt als `shrinkforge.vorher` erhalten),
- lädt ffmpeg und ffprobe nach `~/shrinkforge/tools/` (die geprüfte Fassung 9.1, rund 60 MB, mit Prüfsumme; ein schon vorhandenes taugliches ffmpeg bleibt),
- legt die Einstellungsdatei `~/shrinkforge/shrinkforge.ini` und fünf Schreibtisch-Symbole an (gleich als vertrauenswürdig markiert), darunter **ShrinkForge: Oberfläche** für die Seite,
- legt die Anleitung auf den Schreibtisch und macht `shrinkforge`, `mkv2mp4` und `av1nachhevc` im Terminal aufrufbar.

Mehrmals ausführen schadet nicht, die Einstellungen bleiben erhalten. **Aktualisieren** geht genauso. Was sich in welcher Fassung geändert hat, steht bei den [Releases](https://github.com/burnersen/ShrinkForge/releases).

## 🚀 Benutzen

### Die Seite

Gestartet wird sie mit Doppelklick auf die exe (Windows), dem Symbol **ShrinkForge: Oberfläche** (Linux) oder `shrinkforge -oberflaeche`. Links stehen sechs Reiter, darunter Tag, Nacht oder System als Symbole (die Akzentfarbe, Orange ab Werk, Lila, Blau, Grün, Rot, steht seit 1.4.0 unter *Einstellungen*), oben die Grafikkarte samt Treiber (oder der Prozessor) und FFmpeg, unten die Gesamtbilanz:

| Reiter | Wozu |
|---|---|
| **Umwandeln** | Aufgebaut wie ein klassischer Umwandler (seit 1.3.0): oben eine Leiste (*+ Videos oder Ordner*, *Prüfen*, *Leeren*, *Umwandeln starten* oder *Anhalten*), in der Mitte die Warteschlange, rechts die *Optionen für diesen Lauf* (Bildformat, Grafikkarte, Behälter, Ton, Auflösung, Bittiefe, 1 bis 3 Dateien gleichzeitig, Original danach, Profile und *Rechner herunterfahren, wenn alles fertig ist*), unten die Gesamtbilanz. *+ Videos oder Ordner* öffnet die Ordner des Rechners in einem Fenster (Spalten Name, Typ, Datum und Größe, ein Klick auf eine Spalte sortiert); angehakte Videos und ganze Ordner kommen in die Warteschlange, ein Ordner sofort als seine Videos samt Unterordnern (seit 1.5.0). Die Warteschlange hat feste Spalten: *Größe*, *wird* (vorher geschätzt, im Lauf live, am Ende echt mit „x % kleiner“) und *Qualität* (CQ auf der Grafikkarte, CRF beim Prozessor, mit VMAF). *Qualität messen* misst für jedes Video den Wert und die Endgröße, ohne umzuwandeln; ein Lauf danach nimmt diese Werte und misst nicht noch einmal, solange Datei und Bildeinstellungen gleich sind. Nach jedem Lauf steht eine Abschlusszeile da („5 Videos: 3 umgewandelt, 1 bleibt, 1 nicht fertig · 4,2 GB gespart in 1:20:00“). *Prüfen* zeigt für jedes Video darin, ob es umgewandelt, nur umgepackt wird oder bleibt, warum, und was es spart. Im Lauf zeigt dieselbe Warteschlange je Datei Schritt, Messungen (CRF und VMAF), Fortschritt, Tempo, Restzeit, die erwartete Größe und am Ende das Ergebnis („1,80 GB → 640 MB · 65 % kleiner · CRF 33"); eine wartende Datei lässt sich mit ✕ auslassen, die laufende allein abbrechen (das bis dahin Umgewandelte bleibt als `NAME.preview.mp4` im output-Ordner, das Original unangetastet); *+ Videos oder Ordner* hängt im Lauf weitere Videos hinten an; der Fortschritt steht auch im Titel des Browser-Tabs, am Ende „✓ Fertig“ und eine Meldung des Browsers. *Anhalten* beendet den Lauf sauber, auch dann bleibt eine Vorschau. Das Ergebnis trägt das Datum des Originals. |
| **DaVinci · Split · Join** | Vier Arten: *DaVinci: zerlegen*, *DaVinci: zusammenfügen*, *Split 1:1*, *Join 1:1* (siehe oben). *Spuren ansehen* zeigt jede Ton- und Untertitelspur mit Häkchen und was daraus wird, *Aufträge ansehen* zeigt, welche Teile zu welchem Bild gehören. Zum Zusammenfügen reicht der Ordner oder das stumme Bild, die Teile daneben findet ShrinkForge am Namen. |
| **Automatik** | Die Ordner, die die Automatik abarbeitet, ein Knopf für jetzt sofort, das Profil der Automatik und der Zeitplan (alle 30 Minuten von selbst: unter Linux systemd, unter Windows die Aufgabenplanung). |
| **Einstellungen** | Die wichtigsten Einstellungen mit Erklärung, alles Weitere unter *Für Fortgeschrittene*, jeder Wert mit *Standard*. Seit 1.4.0 auch *Schwarze Ränder* (bleiben ab Werk, auf Wunsch abgeschnitten, wie AutoCrop in NVENCForge; *Prüfen* zeigt die gefundenen Ränder) und *Qualität* (ab Werk misst Auto-CQ je Film, auf Wunsch ein fester CRF für den Prozessor oder CQ für die Grafikkarte). Darunter *Aussehen und Fenster*, die Phrasen des Untertitel-Reinigers und die Adresse der Seite. |
| **Protokoll** | Das Protokoll von heute, auch das des Zeitplans; *Kopieren* und *Anzeige leeren* (die Datei bleibt). |
| **Über** | Fassung und Updates, Grafikkarte, Kerne und FFmpeg dieses Rechners (mit *Auf die geprüfte Fassung zurücksetzen*), *Bilanz zurücksetzen*. |

**Während umgewandelt wird** (seit 1.4.0): Der Rechner geht nicht in den Ruhezustand (der Bildschirm darf aus). *Beenden* und das Schließen des Fensters fragen erst nach. Unter Windows fragt auch Abmelden oder Herunterfahren: Windows nennt ShrinkForge mit dem Grund, und du entscheidest; bei „Trotzdem“ endet der Lauf geordnet, die Originale bleiben.

**Drag and Drop:** Videos oder Ordner aus dem Explorer oder Dateimanager auf `shrinkforge.exe` (Windows) oder das Symbol **ShrinkForge: Oberfläche** (Linux) ziehen: Die Seite öffnet sich mit ihnen in der Warteschlange, auch wenn sie schon läuft. Seit 1.5.0 geht es auch direkt ins Fenster: Der Browser nennt dabei nur Name und Größe, ShrinkForge findet die Datei dort, wo sie im Explorer markiert ist (sonst auf dem Desktop, in Downloads, Videos, Dokumente oder dem zuletzt geöffneten Ordner). Was sich so nicht finden lässt, meldet die Seite.

**Updates:** Gibt es eine neuere Fassung, sagt die Seite es oben (sie fragt beim Öffnen bei GitHub nach, höchstens alle 30 Minuten). *Jetzt aktualisieren* lädt sie, prüft sie gegen `SHA256SUMS.txt`, startet sie einmal zur Probe, tauscht die Datei und startet neu; die Seite lädt sich selbst neu. Die alte Datei bleibt als `.bak`, *Über → Vorige Fassung zurückholen* tauscht zurück. Nie während eines Laufs.

Die Adresse ist fest (`http://127.0.0.1:47850/?t=SCHLÜSSEL`, der erste freie Port ab 47850, damit nichts mit CryptBridge-v2 oder Caddy kollidiert) und steht in `~/shrinkforge/oberflaeche.json`. `shrinkforge -adresse` zeigt sie, auf der Seite lassen sich Port und Schlüssel ändern. Die Seite lauscht nur auf diesem Rechner; wer die Adresse mit Schlüssel kennt, kann ShrinkForge dort bedienen.

### Schreibtisch-Symbole (Linux)

| Schreibtisch-Symbol | Wozu |
|---|---|
| **ShrinkForge: Oberfläche** | Öffnet die Seite. |
| **ShrinkForge: Dateien umwandeln** | Videos oder ganze Ordner mit der Maus daraufziehen. Ein Fenster zeigt die Übersicht; am Ende steht, wo jede Datei liegt, und die Bilanz. |
| **ShrinkForge: Automatik** | Arbeitet immer denselben Ordner ab. Beim ersten Mal fragt es, welcher Ordner das sein soll. |
| **ShrinkForge: Protokoll ansehen** | Zeigt, was gerade passiert – auch wenn der Zeitplan ohne Fenster arbeitet. |
| **ShrinkForge: Ausgabe festlegen** | Fragt nacheinander: H.265 oder AV1? MP4 oder MKV? Die Eingabetaste allein behält den bisherigen Wert. Das gilt dann für alle weiteren Läufe. |

Alles geht auch im Terminal:

| Aufruf | Wirkung |
|---|---|
| `shrinkforge -oberflaeche` | die Seite starten und im Browser öffnen |
| `shrinkforge -adresse` | die Adresse der Seite zeigen (`-adresse neu`: neuer Schlüssel) |
| `shrinkforge DATEI_ODER_ORDNER` | umwandeln |
| `shrinkforge -automatik` | den eingestellten Ordner abarbeiten |
| `shrinkforge -bericht ORDNER` | nur anzeigen, was zu tun wäre und wie viel Platz es bringt |
| `shrinkforge -analyse DATEI` | nur messen, welche Qualitätsstufe gewählt würde |
| `shrinkforge -zeitplan an` | alle 30 Minuten von selbst abarbeiten (`aus` schaltet es ab) |
| `shrinkforge -protokoll` | das Protokoll laufend ansehen |
| `shrinkforge -ausgabe` | Bildformat und Behälter abfragen und festlegen (wie das Symbol) |
| `shrinkforge -codec hevc` | ab jetzt H.265 erzeugen (`av1` für AV1, `umschalten` wechselt) |
| `shrinkforge -container mp4` | Ergebnisse ab jetzt als MP4 speichern (`mkv` zurück, `umschalten` wechselt) |
| `av1nachhevc` | alle AV1-Videos im aktuellen Ordner nach H.265 umwandeln und als `NAME.h265.mp4` daneben legen. Das Original geht erst nach bestandener Prüfung weg, so wie `originalBehandlung` es sagt. Fragt vorher nach. |
| `mkv2mp4` | alle MKV im aktuellen Ordner nach MP4 umpacken (Bild bitgleich, vorn AAC Stereo und bei Surround AAC 5.1), nach `output/` legen und die Originale löschen – erst nach Rückfrage und nur, wenn die MP4 geprüft am Ziel liegt. Was MP4 nicht verlustfrei aufnimmt (DTS-Ton, Bild-Untertitel, Schriften), bleibt MKV. Läuft auch neben einem ShrinkForge-Lauf. |
| `shrinkforge -starter` | die Schreibtisch-Symbole neu anlegen |
| `shrinkforge -hilfe` | alle Möglichkeiten |

Immer nur ein ShrinkForge rechnet gleichzeitig. Zieht man während eines Laufs weitere Dateien auf das Symbol, wartet das zweite Fenster und macht danach von selbst weiter. Unter Windows gehen die Aufrufe auch in einem Terminal (`shrinkforge.exe -bericht D:\Filme`); die Eingabezeile kommt sofort wieder, die Ausgabe folgt trotzdem.

Die [Anleitung](ShrinkForge-Installer/ANLEITUNG.txt) erklärt alles Schritt für Schritt – auch, was bei Meldungen wie „übersprungen" oder „zu wenig Platz" zu tun ist.

## 🔧 Einstellungen

Die Einstellungen stehen in `~/shrinkforge/shrinkforge.ini` (Windows: `C:\Users\NAME\shrinkforge\shrinkforge.ini`); jeder Eintrag ist dort erklärt. Die Seite zeigt sie alle unter *Einstellungen*. Die wichtigsten:

| Eintrag | Ab Werk | Bedeutung |
|---|---|---|
| `vmafPerzentil` | `5` | Woran Auto-CQ misst: am 5-%-Perzentil der Bildwerte, damit einzelne schwache Szenen nicht im Durchschnitt untergehen. `0` = am Mittelwert wie bis 0.18.0. |
| `zielVMAFPerzentil` | `92` | Qualitätsziel für das Perzentil, gilt als Untergrenze. 92 ergibt im Schnitt so große Dateien wie Mittelwert 96 (gemessen an 6 Filmen). |
| `zielVMAF` | `95` | Qualitätsziel für den Mittelwert – gilt immer, beim Perzentil als Sicherheitsnetz zusätzlich. So wird keine Datei schlechter als mit diesem Wert allein. 93 = sichtbar weicher, 98 = kaum vom Original zu unterscheiden. |
| `originalBehandlung` | `verschieben` | `verschieben` (nach `originals/`), `loeschen` (seit 1.2.0 in den Papierkorb, wo es einen gibt) oder `behalten` |
| `codec` | `hevc` | `hevc` (H.265, spielt fast überall) oder `av1` (etwas kleiner, schneller berechnet, spielt nicht überall). |
| `container` | `mp4` | `mkv` oder `mp4` (spielt auf iPhone und Mac ohne Zusatz-App). In MP4 wird DTS-Ton AAC, Bild-Untertitel kommen als `.sup` daneben, Schriften entfallen. |
| `tonArt` | `beides` | `beides` = AAC Stereo und 5.1 vorn, dahinter alle Originale 1:1; `kopieren` = jede Tonspur 1:1 (in MP4 wird nur DTS/TrueHD AAC); `aac` = alles AAC, spielt überall, am kleinsten. |
| `tonSprache` | `ger` | Aus der ersten Tonspur in dieser Sprache entstehen AAC Stereo (Standard) und AAC 5.1; gibt es keine, aus der ersten Spur. Leer = immer die erste. |
| `hevcPreset` | `superfast` | x265-Preset. Gemessen auf 4 Kernen bei gleichem VMAF: `superfast` 1,3x Echtzeit, `faster` gleich groß, aber nur 1,0x, `medium` 7 % kleiner bei 0,65x, `ultrafast` 1,7x, aber 30 % größer. |
| `hevcEncoder` | `auto` | Für H.265 und AV1: `auto` nimmt die Nvidia-Karte (NVENC), wenn ein Probebild klappt, sonst den Prozessor (x265, SVT-AV1); `x265` = immer der Prozessor, `nvenc` = immer die Karte. |
| `nvencPreset` | `p5` | Preset der Grafikkarte, `p1` (schnellstes) bis `p7` (gründlichstes): gründlicher = kleiner bei gleicher Qualität, dauert länger. |
| `keyframeSek` | `2` | Abstand der Schlüsselbilder in Sekunden (1 bis 10). |
| `wechselZielVMAF`, `wechselZielVMAFPerzentil` | `96`, `93` | Strengere Qualitätsziele, wenn AV1 zu H.265 wird (oder mit `codec=av1` H.265 zu AV1): jedes Umwandeln kostet etwas Qualität. Gilt auch für `av1nachhevc`. |
| `wechselMaxProzent` | `140` | So viel Prozent des alten Bildes darf das neue dabei höchstens kosten (100 bis 300); umgewandelt wird trotzdem. Bis 0.25.0 hieß das `av1nachhevcMaxProzent` (120), es verschwindet aus der INI. |
| `mindestErsparnisProzent` | `7` | Wird eine Datei nicht mindestens so viel kleiner, wird sie nur verlustfrei umgepackt. |
| `kostenDeckelProzent` | `0` (aus) | Deckel wie bei NVENCForge: das neue Bild darf höchstens so viel Prozent des alten kosten – notfalls unter dem Qualitätsziel. |
| `messfensterAnzahl`, `messfensterSek` | `4`, `9` | An so vielen Stellen wird die Qualität gemessen, je so viele Sekunden lang (nie unter 8). |
| `messfensterGezielt` | `ja` | Die Stellen liegen auf den schwersten Szenen (die schwerste immer), wie in NVENCForge; `nein` = gleichmäßig verteilt. |
| `preset` | `9` | SVT-AV1-Preset (nur bei `codec=av1`): höher = schneller, aber größer bei gleicher Qualität. |
| `bittiefe` | `10` | 10 Bit beugt Streifen in Farbverläufen vor, 8 ist etwas schneller. |
| `maxAufloesung` | `0` | Höchste Auflösung des Ergebnisses (kurze Kante: 720, 1080, 1440, 2160; 0 = aus), wie in NVENCForge – größeres Material wird verkleinert (auf der Grafikkarte, wenn sie entpackt). |
| `nachschaerfen` | `0` (aus) | Nachschärfen nach dem Verkleinern (`cas`, 0 bis 1, NVENCForge nimmt 0,4). Nur, wenn `maxAufloesung` wirklich verkleinert. Ab Werk aus: kostet viel Zeit, schon auf der Karte. |
| `kerne` | `6` | Wie stark SVT-AV1 parallel rechnet; 6 ist das Maximum. |
| `varianceBoost` | `ja` | SVT-AV1 gibt ruhigen, glatten und dunklen Flächen mehr Daten – dort entstehen sonst zuerst Klötzchen. Die Datei wird beim Qualitätsziel kaum größer. |
| `tune0` | `ja` | SVT-AV1 auf den Seheindruck abgestimmt statt auf PSNR; etwa 3 % größer, ob es besser aussieht, zeigt nur das Auge. |
| `varianceBoostStaerke`, `varianceOktil` | `2`, `5` | Feinregler des Variance Boost (Stärke 1–4, Oktil 1–8), wirken nur mit `varianceBoost=ja`. Ab Werk die Empfehlung von SVT-AV1 für echte Filme. |
| `filmKorn` | `0` (aus) | Filmkorn von SVT-AV1 (1–50), nur im fertigen Film, nie in den Messproben; die Quelle wird dafür nicht entrauscht. Kostet viel Rechenzeit. |
| `parallelDateien` | `1` | So viele Dateien gleichzeitig; jede rechnet mit voller Kernzahl (aufgeteilt war es langsamer). Lohnt sich vor allem auf großen Prozessoren. |
| `vollpruefung` | `nein` | Jedes Ergebnis vor dem Ablegen komplett durchlesen (sicherer, aber langsam). |
| `quellOrdner` | leer | Der Ordner für die Automatik. |

Beim Start bringt ShrinkForge die Datei in Form: Reihenfolge und Erklärungen wie ab Werk, deine Werte bleiben. Weicht sie davon ab, liegt die vorherige Fassung danach als `shrinkforge.ini.bak` daneben – mit eigenen Kommentaren und unbekannten Zeilen, die in der aufgeräumten Datei fehlen.

## 🔒 So schützt ShrinkForge deine Originale

So ist ShrinkForge gebaut. Eine eigene Sicherung von allem, was unersetzlich ist, ersetzt das nicht.

- **Auf dem Cloud-Ordner wird nie gerechnet:** erst herunterkopieren, dann arbeiten, dann hochkopieren.
- **Ein abgebrochener Upload sieht nie wie ein fertiges Ergebnis aus:** Dateien erscheinen erst vollständig unter ihrem richtigen Namen.
- **Das Original wird erst bewegt, wenn das Ergebnis die Prüfkette bestanden hat** – und ab Werk nur nach `originals/` verschoben, nicht gelöscht.
- **Nichts wird doppelt gemacht:** Was schon ein Ergebnis in `output/` hat, wird übersprungen, und in die Ordner `output/` und `originals/` schaut ShrinkForge nicht, wenn du einen Ordner reinziehst. Was schon fertig ist, bleibt unangetastet (der Inhalt entscheidet, nicht der Name). Eine Datei, bei der sich das Umwandeln nicht lohnt, trägt danach das Zeichen `.cf` (`NAME.cf.h264.mp4`) und wird nicht noch einmal gemessen; `.h264` allein sagt nur, was drin ist.
- **Platz in der Cloud wird erst frei, wenn du die `originals/`-Ordner löschst.** Schau dir vorher ein paar Ergebnisse an.

## 🔨 Selbst bauen

Gebraucht wird nur [Go](https://go.dev/dl/) in einer aktuellen Fassung (mindestens 1.22). ShrinkForge nutzt ausschließlich die Standardbibliothek – keine fremden Pakete.

```bash
cd shrinkforge
gofmt -l .      # darf nichts ausgeben
go vet ./...
go test ./...
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../ShrinkForge-Installer/shrinkforge-x86_64 .
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../ShrinkForge-Installer/shrinkforge-aarch64 .
```

Unter Windows in PowerShell sehen die beiden Bau-Befehle so aus:

```powershell
$env:GOOS = "linux"; $env:GOARCH = "amd64"; go build -trimpath -ldflags="-s -w" -o ../ShrinkForge-Installer/shrinkforge-x86_64 .
$env:GOARCH = "arm64"; go build -trimpath -ldflags="-s -w" -o ../ShrinkForge-Installer/shrinkforge-aarch64 .
Remove-Item Env:GOOS, Env:GOARCH   # sonst baut und testet dieses Fenster weiter für Linux
```

Danach ist der Ordner `ShrinkForge-Installer/` ein vollständiges Einrichtungspaket. Die Windows-Programme (`-H windowsgui`: ohne eigenes Konsolenfenster):

```bash
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H windowsgui" -o ../shrinkforge-windows-x64.exe .
GOOS=windows GOARCH=arm64 go build -trimpath -ldflags="-s -w -H windowsgui" -o ../shrinkforge-windows-arm64.exe .
```

Die Tests mit echtem ffmpeg laufen nur, wenn `SHRINKFORGE_TEST_FFMPEG` und `SHRINKFORGE_TEST_FFPROBE` auf ein passendes ffmpeg und ffprobe zeigen (mit libvmaf, x265 und SVT-AV1); sonst werden sie übersprungen.

**Neue Fassung veröffentlichen:** `appVersion` in `shrinkforge/main.go` erhöhen und `.github/release-notes/vX.Y.Z.md` schreiben; ist das auf `main`, legt der Workflow *Freigabe* das Tag an (seine Nachricht wird der Release-Text), und der Release-Workflow prüft, ob Tag und `appVersion` zusammenpassen, baut das Linux-Paket und die Windows-Programme und veröffentlicht sie. Ein annotiertes Tag `vX.Y.Z` von Hand hochladen geht auch.

## 📁 Aufbau des Quelltexts

| Datei | Aufgabe |
|---|---|
| `main.go` | Aufrufe, Ablauf eines Laufs, Hilfe |
| `aktualisierung/` | Das Update auf Klick (derselbe Baustein wie in CryptBridge-v2): neueste Fassung, Laden, Prüfsumme, Probestart, Tausch, zurück |
| `update.go` | Die Seite des Programms beim Update; `-version`, `-nach PID` für den Neustart |
| `oberflaeche/` | Die Webseite, ein eigenes Paket: Server, Schlüssel und Adresse (`adresse.go`), ein Lauf als eigener Prozess `shrinkforge -json` (`lauf.go`), Ordner (`ordner.go`), die Seite selbst (`web/`, Deutsch und Englisch). Es kennt nur die Schnittstelle `Anbindung` |
| `anbindung.go`, `oberflaeche_start.go`, `ereignisse.go` | Die Seite des Programms: Einstellungen, Prüfen, Lauf, Protokoll, Zeitplan; Start der Seite; die Ereignisse eines Laufs (`-json`) |
| `system_*.go`, `werkzeuge.go`, `aufgabe.go` | Windows: kein Konsolenfenster, Fehlerfenster, Browser öffnen, freier Platz; ffmpeg auf Klick (fest gepinnt); der Zeitplan in der Aufgabenplanung |
| `kern/` | Der Kern des Umwandelns, ein eigenes Paket, das auch [CryptBridge-v2](https://github.com/burnersen/cryptbridge-v2) nutzt, damit er an einer Stelle gepflegt wird: Einstellungen (`einstellungen.go`), die Entscheidung je Datei (`kandidat.go`, `entscheidung.go`) und der Weg einer Datei, die auf der lokalen Platte liegt: messen, umwandeln oder umpacken, prüfen (`ablauf.go`) |
| `davinci/`, `davinci_lauf.go` | DaVinci Resolve, Split und Join, ein eigenes Paket: Spuren lesen (`davinci.go`), Regeln für Resolve und 1:1 (`regeln.go`), zerlegen, zusammenfügen, Aufträge nach Namen (`gruppen.go`), der Untertitel-Reiniger (`srt.go`); `-davinci zerlegen\|zusammen\|split\|join` |
| `papierkorb/` | Original in den Papierkorb (Windows: Shell mit Rückgängig, Linux: freedesktop-Papierkorb) |
| `profile.go`, `geraet.go`, `wachsend.go` | Profile (`profile.json` neben der INI), Grafikkarte, FFmpeg-Fassung und Herunterfahren, wachsende Dateien der Automatik |
| `namen/` | Die Regeln der Ergebnisnamen (ein eigenes Paket, das auch [CryptBridge-v2](https://github.com/burnersen/cryptbridge-v2) nutzt, damit sie an einer Stelle gepflegt werden) |
| `schlange.go` | Warteschlange der Dateien, auch für mehrere gleichzeitig; eine laufende allein abbrechen, Dateien im Lauf nachschieben |
| `vorschau.go` | Die Vorschau eines abgebrochenen Umwandelns (`NAME.preview.mp4`) |
| `datum.go` | Das Ergebnis trägt das Datum des Originals |
| `langname.go` | Windows-Kurznamen (8.3) werden lange Namen |
| `kern/versionen.go` | Fassungen von ffmpeg, SVT-AV1 und libvmaf fürs Protokoll |
| `verarbeiten.go` | Der Weg einer Datei von der Cloud bis zurück in die Cloud – holen, der Kern (`kern.Verarbeiten`), Ergebnis ablegen, erst dann das Original |
| `kern/autocq.go`, `kern/fenster.go`, `kern/bremse.go`, `kern/deckel.go`, `kern/groessenprobe.go` | Auto-CQ (CRF-Suche nach VMAF-Ziel), Messstellen auf den schwersten Szenen, Suche unter dem Anker mit ihren Bremsen, Kosten-Deckel und Grössenprobe |
| `kern/encoder.go`, `kern/befehl*.go`, `kern/vorrang_*.go` | Alle ffmpeg-Aufrufe an einer Stelle, jeder Kindprozess mit niedrigster Priorität |
| `kern/codec.go`, `kern/ton.go`, `kern/container.go` | H.265 oder AV1, HDR10-Angaben, Tonspuren (AAC Stereo zuerst), Untertitel, MKV oder MP4 |
| `kern/beilagen.go` | Bild-Untertitel als Datei neben der MP4 |
| `av1nachhevc.go`, `mkv2mp4.go`, `ausgabe.go` | Die Befehle `av1nachhevc` und `mkv2mp4`, Ausgabe festlegen |
| `kern/verify.go` | Die Prüfkette |
| `cloud.go`, `vorab.go` | Dateien zwischen Cloud und lokaler Platte bewegen, nächste Datei vorab holen |
| `scan.go`, `kern/streams.go` | Dateisuche, Vorauswahl, Auswertung der Kopfdaten per ffprobe |
| `anzeige.go`, `bildschirm*.go`, `fortschritt.go` | Fortschritt und Übersicht im Terminal |
| `bilanz.go`, `queue.go`, `protokoll.go` | Bilanz, Gedächtnis zwischen den Läufen, Tagesprotokoll |
| `config.go` | Die Einstellungsdatei mit ihren Erklärungen |
| `bedienung.go`, `starter.go` | Bedienung ohne Technikkenntnisse, Schreibtisch-Symbole |
| `sperre_*.go`, `zeitplan.go`, `platz_*.go` | Nur ein Lauf gleichzeitig (Linux und Windows), Zeitplan (systemd-Benutzerdienst), freier Platz |
| `ShrinkForge-Installer/` | Einrichtungs-Skript und Anleitung |

Die Kommentare im Quelltext sind deutsch und erklären vor allem das *Warum* – oft mit den Messungen, auf denen eine Entscheidung beruht.

## 📜 Lizenz

ShrinkForge ist freie Software unter der [GNU General Public License, Version 3](LICENSE) – nur dieser Version (`GPL-3.0-only`).

- **Benutzen:** Jeder darf ShrinkForge kostenlos benutzen, privat wie beruflich, den Quelltext lesen, verändern und weitergeben.
- **Die eine Bedingung:** Wer ShrinkForge oder Teile davon weitergibt – unverändert, verändert oder eingebaut in ein eigenes Programm –, muss den vollständigen Quelltext mitliefern und alles unter derselben Lizenz weitergeben. Ein geschlossenes Kaufprodukt mit ShrinkForge darin geht damit nicht.
- **Kostenlos:** ShrinkForge ist und bleibt kostenlos. Die offizielle Quelle ist [github.com/burnersen/ShrinkForge](https://github.com/burnersen/ShrinkForge) – wer Geld für ShrinkForge verlangt, verkauft dir, was es hier gratis gibt.
- **Eigene Lizenz für Firmen:** Wer ShrinkForge in ein Produkt einbauen möchte, das nicht unter der GPLv3 stehen soll, kann beim Autor eine eigene Lizenz anfragen – einfach ein [Issue eröffnen](https://github.com/burnersen/ShrinkForge/issues).

**Worauf ShrinkForge aufbaut:** Umgewandelt wird mit [FFmpeg](https://ffmpeg.org/) (GPL) samt x265, SVT-AV1 und libvmaf. FFmpeg ist nicht Teil dieses Repos – unter Linux die fertigen Builds von [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds), unter Windows der Build von [gyan.dev](https://www.gyan.dev/ffmpeg/builds/), beide in Fassung 9.1 fest über Größe und SHA-256 und gespiegelt im Release [ffmpeg-9.1](https://github.com/burnersen/cryptbridge-v2/releases/tag/ffmpeg-9.1) von CryptBridge-v2. Diese stehen unter ihren eigenen Lizenzen; die Lizenz oben gilt für den Code in diesem Repository.

---

## 💬 Rückmeldung

Fehler gefunden oder eine Idee? [Issue eröffnen](https://github.com/burnersen/ShrinkForge/issues).

---

## ☕ Unterstützen

ShrinkForge ist kostenlos und entsteht in meiner Freizeit, auf meiner eigenen Hardware und Stromrechnung. Wenn es dir Platz und Zeit gespart hat und du Danke sagen möchtest, kannst du [ein kleines Trinkgeld bei Ko-fi dalassen](https://ko-fi.com/burnersen), das hält die Schmiede heiß. 🔥 Völlig freiwillig, und in jedem Fall: danke fürs Benutzen!

## ⚠️ Haftungsausschluss

ShrinkForge ist kostenlose Hobby-Software und wird **so, wie es ist, ohne jede Gewähr** bereitgestellt. Es ist mit Sorgfalt gebaut und getestet, die Nutzung erfolgt aber **auf eigene Gefahr**. Bewahre von allem, was unersetzlich ist, eine unabhängige Sicherung auf, bevor du es umwandelst: der Ordner `originals/` ist ein Sicherheitsnetz, keine Sicherung.

Wo diese Anleitung beschreibt, was ShrinkForge tut, prüft oder nie tut, steht dort, wie es gedacht und gebaut ist, keine Zusage und keine Garantie: Software kann Fehler haben, und Systeme, Dienste und andere Programme verhalten sich nicht immer wie erwartet. Soweit gesetzlich zulässig, haftet der Autor nicht für Schäden oder Datenverlust durch die Nutzung dieser Software. Siehe Abschnitte 15 und 16 der [Lizenz](LICENSE).

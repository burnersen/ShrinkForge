<div align="center">

# 🗜️ ShrinkForge

**English** · [Deutsch](README.de.md)

### Shrink your videos to H.265 or AV1 – on Linux and Windows, with the processor or an NVIDIA card.

**Pick videos in a simple web page (or drag them onto a desktop icon) – ShrinkForge measures the quality, converts, checks the result and files it neatly.**
The original is only touched once the result is finished, checked and safely back in the cloud.

*⚙️ The lean little brother of [NVENCForge](https://github.com/burnersen/NVENCForge): same idea, same folder logic, same kind of settings file – but it runs on Linux and Windows, on a server or at home, and computes with the processor (x265, SVT-AV1) or, when there is one, with an NVIDIA card (NVENC, with the settings measured in NVENCForge).*

[![CI](https://github.com/burnersen/ShrinkForge/actions/workflows/ci.yml/badge.svg)](https://github.com/burnersen/ShrinkForge/actions/workflows/ci.yml)
[![Linux x86_64 | ARM64](https://img.shields.io/badge/Linux-x86__64%20%7C%20ARM64-FCC624?logo=linux&logoColor=black)](#-requirements)
[![Windows x64 | ARM64](https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-0078D4)](#-requirements)
[![NVIDIA NVENC](https://img.shields.io/badge/NVIDIA-NVENC-76B900?logo=nvidia&logoColor=white)](#-requirements)
[![H.265 and AV1](https://img.shields.io/badge/H.265%20%7C%20AV1-x265%20%7C%20SVT--AV1-6E4C9E)](#-how-shrinkforge-works)
[![Tested with pCloud Drive](https://img.shields.io/badge/Cloud-pCloud%20Drive-17BED0)](#-requirements)
[![Written in Go](https://img.shields.io/badge/Written%20in-Go-00ADD8?logo=go)](#-building-it-yourself)
[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue)](#-license)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Download the latest release](https://github.com/burnersen/ShrinkForge/releases/latest)** · **[📖 Full guide (German)](ShrinkForge-Installer/ANLEITUNG.txt)** · **[🌐 Website](https://tech.burnersen.de/en/tools/cloudforge-en/)** · **[☕ Buy me a coffee](https://ko-fi.com/burnersen)**

*Free for everyone, private and commercial – free software under the [GPLv3](#-license), open source.*

</div>

> 💜 **Do you use ShrinkForge and like it?** A ⭐ on GitHub is the easiest way to tell me, and it does more than you would think: stars are the visible proof that a project does good work, and they are how small projects like this one get found at all. Or [tell me what you use it for](https://github.com/burnersen/ShrinkForge/issues/new), I read every message. Thanks for being here!

---

**📑 Contents**

- [What ShrinkForge does](#-what-shrinkforge-does)
- [How ShrinkForge works](#-how-shrinkforge-works)
- [Requirements](#-requirements)
- [Installing](#-installing) (Windows and Linux)
- [Using it](#-using-it)
- [Settings](#-settings)
- [How ShrinkForge protects your originals](#-how-shrinkforge-protects-your-originals)
- [Building it yourself](#-building-it-yourself)
- [Source layout](#-source-layout)
- [License](#-license)

---

> 🏷️ **ShrinkForge was called CloudForge until 0.31.** Running the installer of 0.32 or newer once moves everything from `~/cloudforge` to `~/shrinkforge` (settings, tools, log, schedule); the command `cloudforge` keeps working for a while.

> ⚠️ **Read first:** ShrinkForge is free hobby software without any warranty, use it at your own risk. Converting always costs some quality: make an independent backup of anything irreplaceable first. More in the disclaimer at the end.

## ✨ What ShrinkForge does

ShrinkForge is made for large video collections: in a cloud storage that is mounted as a folder (built and tested with **pCloud Drive**) or in any normal folder, on a Linux server, a Linux desktop or a Windows PC. It converts the videos to the space-saving format **H.265** (HEVC, the default) or **AV1**, and for every file it measures how hard it may compress while the picture stays good. The result is usually half the size or less.

No terminal needed: a web page that only this computer can open lets you pick folders and videos, see beforehand what would happen with each of them, start, watch live and change every setting. Its address stays the same (bookmark it). On a Linux desktop you can also drag files onto an icon.

- **Web page in German and English** – choose videos, check, convert, watch the measurements and the progress live, stop, automatic folders and schedule, all settings, the log. It only listens on this computer (127.0.0.1) and only with its key; on a server you use it through the remote desktop.
- **Windows and Linux** – on Windows one file (`shrinkforge-windows-x64.exe`, or ARM64), no installer: a double click opens the page, ffmpeg comes with one click. On Linux the setup script installs everything, without sudo.
- **Processor or NVIDIA card** – without a card x265 or SVT-AV1 do the work. With an NVIDIA card ShrinkForge takes it by itself (NVENC: H.265, and AV1 from RTX 40 on), with the settings measured in NVENCForge: the card's own quality scale, lookahead, B-frames, AQ, decoding and scaling on the card. Quality target, sound, checks and names stay exactly the same.
- **Auto-CQ with VMAF** – several spots of every film are converted as a trial and compared with the original. ShrinkForge picks the smallest file that still meets the quality target. Videos below 1080p are measured scaled up to 1080p, the way they look full screen. Since 0.30.0 the spots lie on the hardest scenes of the film (read from the packet sizes in seconds, without decoding; intro, credits and black frames left out), and when even the better anchor misses the target, the search goes lower step by step as long as every step still buys enough quality – both as in NVENCForge.
- **H.265 or AV1** – H.265 by default: Apple TV 4K, iPhone, Mac, Infuse and AirPlay play it directly. AV1 is about 10 % smaller at the same quality and faster to compute (measured on a 1080p test clip), but does not play everywhere (the Apple TV 4K, for example, only plays the sound). Switching takes one click, see [Using it](#-using-it).
- **AV1 to H.265 afterwards** – AV1 videos you drop onto the icon always become H.265, without gaps: also short clips, interlaced ones and AV1 files inside an `output` folder. A stricter quality target applies (VMAF 96, percentile 93), and the picture gets at most 40 % bigger than the AV1 (adjustable). The command `av1nachhevc` does it for a whole folder in place. With `codec=av1` it works the other way round: H.265 always becomes AV1. Measured on a lean 1080p AV1 test clip (1.9 Mbit/s): 30 % bigger gives VMAF mean 95.7 against the AV1, 62 % bigger 96.6; fatter AV1 files often hardly grow.
- **Just drop files, the content decides** – a quick look with ffprobe (seconds) decides what happens, the file name does not matter. What is already right stays untouched, see [How ShrinkForge works](#-how-shrinkforge-works).
- **Not worth it? Then only remux** – if a file is already in the target format, H.264 smaller than 720p, already very lean, or would hardly get smaller, the picture stays bit-identical. If the container is already right too, nothing is done at all.
- **Interlaced recordings too** – 1080i TV recordings and other interlaced videos are turned into full frames with bwdif first and then converted, as in NVENCForge (since 0.31.0).
- **Never stuck, rarely failing** – if FFmpeg delivers no new frame for 5 minutes, it is stopped instead of blocking the queue for hours. If a conversion fails at the subtitles or a copied sound track, it is tried again without subtitles, then with the AAC tracks only; the original stays if that fails too. Both as in NVENCForge.
- **Dolby Vision becomes HDR10** – profiles 7 and 8 carry an HDR10 base layer, so they become an HDR10 video (with a line in the log). Profile 5 has none; such files are skipped and the original stays as it is.
- **MP4 or MKV** – MP4 by default, which iPhone and other Apple devices play without an extra app (H.265 with the `hvc1` tag Apple requires); MKV on request. Audio: AAC stereo first as the default track (mixed from surround so dialogue stays clear), then AAC 5.1 for surround sources, then all original tracks; both AAC tracks are made from the German track (`tonSprache`), otherwise from the first. Since 0.27.0 everything becomes MP4: DTS, TrueHD, Opus and FLAC sound is only there as AAC, picture subtitles (PGS, VobSub) go next to it as a file (`Film.h265.ger.sup`, Infuse and VLC load them), fonts are dropped. Subtitles never switch on by themselves, except forced ones. The command `mkv2mp4` turns finished MKV files into MP4 later, with a bit-identical picture.
- **Check chain** – size, duration, frame count, video format, audio and subtitle tracks are compared with the original; on request every result is read completely.
- **Cancelling is expected**: *Stop* on the page, close the window or press Ctrl+C, half-done work is cleaned up, ShrinkForge does not touch the original, finished work stays finished.
- **Fetch the next file ahead** – while one film is converted, the next one is already coming from the cloud (saves about 3 minutes per film).
- **Overview like NVENCForge** – progress, speed, time left and expected size; the time estimate learns from the last films.
- **Automatic mode and schedule** – work through a fixed folder, on request every 30 minutes on its own, without any window.
- **Balance and log** – what this run and all runs together have saved; one log per day.
- **DaVinci Resolve, Split and Join** (since 1.2.0, as in NVENCForge) – *split for DaVinci* turns a film into the untouched picture (`NAME.NoSound.mp4`), every audio track in a form Resolve reads (AC3, DTS, TrueHD, FLAC ... become AAC, 5.1(side) and 7.1 become 5.1 with every channel in its right place, at most 48 kHz) and cleaned subtitles (`.srt`, the cleaner drops advertising lines, the list can be changed). *Merge* puts it back together after editing (`NAME.sub.mkv`), as a queue by name. *Split* and *Join* do the same losslessly 1:1: every track in its own format (`.ac3`, `.dts`, `.ass`, `.sup` ...), nothing re-encoded, nothing cleaned, result `NAME.joined.mkv`. Ticks choose the tracks, also for all files at once by language.
- **Audio as you like** (since 1.2.0) – `tonArt`: *beides* (default: AAC stereo and 5.1 in front, all originals 1:1 behind), *kopieren* (every track 1:1) or *aac* (everything AAC, plays everywhere). New audio gets every channel in its right place, as in the DaVinci mode.
- **Profiles, shutdown, recycle bin** (since 1.2.0) – save and load all settings under a name, also one just for the automatic mode; shut the computer down after the run (one minute to cancel); `originalBehandlung=loeschen` puts the original into the recycle bin of Windows or Linux instead of deleting it for good. The automatic mode leaves files that are still growing (download, copy).
- **You come first** – ffmpeg only computes and reads when nothing else needs the machine, also against an RDP or SSH session. When you work on the computer, ShrinkForge steps back (measured on Linux: below 5 % instead of almost all cores); when you do nothing, it runs at full power. No root needed. On Windows every ffmpeg runs at the lowest priority.

## 🔄 How ShrinkForge works

First a quick look at the content decides what happens with a file (with `codec=hevc` and `container=mp4`, as shipped):

| Inside | What happens |
|---|---|
| H.265 in MP4 (with `hvc1` and AAC stereo in front) | nothing, it is finished and stays where it is |
| H.265 otherwise | only remuxed: right container, `hvc1` tag, AAC stereo in front (plus AAC 5.1 for surround) |
| H.264 | converted if it gets at least `mindestErsparnisProzent` smaller; otherwise the picture stays, an MKV is remuxed, an MP4 stays; either way the name gets the mark `.cf` before resolution and codec (`NAME.cf.h264.mp4`), so it is not measured again next time. To convert it anyway, take the `cf` out of the name |
| AV1 | always converted to H.265, with stricter targets (`wechselZielVMAF`, `wechselZielVMAFPerzentil`) and at most `wechselMaxProzent` (140 %) of the old picture |
| anything else (MPEG-2, VC-1, XviD …) | always converted, also without saving space |

With `codec=av1` the same applies with AV1 as the target, and H.265 then always becomes AV1, which is what the switch is for. Clips under 30 seconds are too short to measure; they are converted with a fixed, safe CRF (H.265: 18, about VMAF 97.5). If frames would be missing after converting AV1 to H.265 (or back), the original stays untouched and is tried again on the next run. If you drop the `output` folder itself, its files are handled by content too and the results stay in it. With `container=mp4` every file becomes MP4 since 0.27.0; only a file that is just remuxed and whose video format does not play in MP4 (such as interlaced MPEG-2) stays MKV.

Every file that is converted goes through five steps:

| Step | What happens |
|---|---|
| **1. Fetch the file** | Copy from the cloud folder to the local disk. ShrinkForge never computes on the cloud folder itself. If not a single byte arrives for 10 minutes (the cloud hangs), ShrinkForge gives up on this file and moves on to the next instead of waiting forever. |
| **2. Measure quality** | Short pieces at 5 spots of the film are converted as a trial and compared with **VMAF** (a measure of picture quality, 100 = like the original). ShrinkForge picks the highest **CRF** (compression level) that still meets the target – by default a 5 % percentile of 92 (95 % of the measured frames reach at least VMAF 92) and at the same time a mean of at least 95. After that, the size of the result is roughly known; if it saves too little, the file is only remuxed. If the prediction is close to the threshold, a size probe at 20 spots across the whole film checks again before converting. |
| **3. Convert** | H.265 with x265 (by default preset `superfast`, Main10) or AV1 with SVT-AV1 (preset 9), both 10 bit against banding in gradients, a keyframe every 2 seconds (for seeking and streaming). HDR10 keeps its colour information including mastering display and MaxCLL. Audio: AAC stereo first (192 kbit/s, default track), AAC 5.1 for surround (448 kbit/s), the originals behind. Text subtitles go into MP4 as `mov_text` with a three-letter language code, picture subtitles such as PGS or VobSub as a file next to it (`.sup`, `.mks`), sound MP4 cannot hold as AAC; the log says so. In MKV, subtitles, chapters and attachments stay. On request the picture is scaled down (`maxAufloesung`, such as 4K to 1080p). |
| **4. Check** | The result is checked against the original: size, duration, frame count, video format (for H.265 in MP4 also the `hvc1` tag), all tracks. |
| **5. File the result** | Upload under a temporary name – the result only appears under its real name once it is complete. Only then does the original move to `originals/`. |

Afterwards the folder looks like this:

```text
Data/
├── output/
│   └── Film.h265.mp4     the new, small video
└── originals/
    └── Film.mp4          your original, unchanged
```

The name says what is inside: `Film.h265.mp4`, with AV1 `Film.av1.mp4`, with MKV ending in `.mkv`. Remuxed files are named after their video format, for example `Film.h264.mp4`. A name never shows a history: when `Film.av1.mp4` is converted to H.265, the result is `Film.h265.mp4`, not `Film.av1.h265.mp4`.

The name of the result is cleaned up: spaces and odd characters become dots, the title stays, behind it resolution and HDR once, then the codec. Words of the list `namensfilter` in the INI (`bluray`, `web`, `dl`, `german`, `10bit`, `dts` ...) are dropped, but only behind the title (after the year, an episode like `S01E01` or the first mark like `1080p`) and only next to another mark or at the very end, so `Charlottes Web (2006) German DL 1080p BluRay x264-GRP.mkv` becomes `Charlottes.Web.2006.1080p.h265.mp4` and no word of a title is lost. The original keeps its name.


## 📋 Requirements

- **Linux** on x86_64 (normal PCs and servers) or aarch64 (ARM), or **Windows** 10/11 on x64 or ARM64. The ARM builds are made, but not yet tried on real ARM hardware.
- A cloud storage mounted as a folder – tested with **pCloud Drive**. A plain folder works just as well.
- A browser for the page (any current one). On Linux, for the desktop icons, a desktop like **XFCE** (tested there); without a desktop everything works in the terminal too.
- Linux: `curl` or `wget`, `tar` and `xz` for the setup. **No sudo, no package installation:** the setup script fetches ffmpeg 9.1 (with libvmaf, x265 and SVT-AV1) itself, the static builds of [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds) from the end of November 2026. The ffmpeg from the Ubuntu repositories does not work, it lacks libvmaf. Windows: nothing; the page fetches ffmpeg 9.1 of [gyan.dev](https://www.gyan.dev/ffmpeg/builds/) on a click (about 265 MB).
- **Pinned FFmpeg:** always exactly the tested version 9.1, pinned by size and SHA-256, first from the mirror in the release [ffmpeg-9.1](https://github.com/burnersen/cryptbridge-v2/releases/tag/ffmpeg-9.1) of CryptBridge-v2, then from the source. No betas, never "latest". Put another version into the `tools` folder yourself (older or newer) and ShrinkForge uses exactly that one; the page then says "own", and *About → Back to the tested version* fetches 9.1 again.
- **Optional: an NVIDIA graphics card** with a current driver. ShrinkForge finds it by itself and falls back to the processor when it is missing or refuses.
- **Patience** without a card: measured on 4 cores with 1080p at 30 frames/s, H.265 (`superfast`) runs at 1.3 times real time (1.5 times with 8 bit), AV1 (preset 9) at 2.15 times. Add a few minutes per film for the quality measurement. With an NVIDIA card it is many times faster.
- The page speaks **German and English** (switch at the top right). The terminal, the settings file and the guide are in German.

## 📦 Installing

### Windows

1. Download `shrinkforge-windows-x64.exe` from the [latest release](https://github.com/burnersen/ShrinkForge/releases/latest) (on an ARM PC `shrinkforge-windows-arm64.exe`), rename it to `shrinkforge.exe` if you like and put it into a folder of your choice.
2. Double-click it. The page opens in your browser. Windows SmartScreen may warn the first time, because the program is not signed: *More info* → *Run anyway*.
3. On the page, click *Download ffmpeg* once. Done.

Settings, log and ffmpeg live in `C:\Users\NAME\shrinkforge\`. The page opens as a window of its own (Edge or Chrome in app mode, with ShrinkForge's icon in the taskbar; *Settings* switches to a plain browser tab). A second double click opens it again; *Quit* at the bottom left ends ShrinkForge, during a run only after asking. To update, replace the exe.

### Linux

In the terminal – as a normal user, **not** with sudo:

```bash
curl -LO https://github.com/burnersen/ShrinkForge/releases/latest/download/ShrinkForge-Installer.tar.gz
tar xzf ShrinkForge-Installer.tar.gz
bash ShrinkForge-Installer/installieren.sh
```

Without curl, the first line works the same with `wget` instead of `curl -LO`.

The package holds the setup script, the guide and the program for both machine types; the script takes the right one. It

- copies ShrinkForge to `~/shrinkforge/` (an existing version is kept as `shrinkforge.vorher`),
- fetches ffmpeg and ffprobe into `~/shrinkforge/tools/` (the tested version 9.1, about 60 MB, checked by its checksum; a suitable ffmpeg already there stays),
- creates the settings file `~/shrinkforge/shrinkforge.ini` and five desktop icons (marked as trusted right away), among them **ShrinkForge: Oberfläche** for the page,
- puts the guide on the desktop and makes `shrinkforge`, `mkv2mp4` and `av1nachhevc` callable in the terminal.

Running it several times does no harm, the settings are kept. **Updating** works the same way. What changed in which version is in the [releases](https://github.com/burnersen/ShrinkForge/releases).

## 🚀 Using it

### The page

Start it with a double click on the exe (Windows), the icon **ShrinkForge: Oberfläche** (Linux) or `shrinkforge -oberflaeche`. Six tabs on the left, below them day, night or system as symbols (the accent colour, orange by default, purple, blue, green, red, is under *Settings* since 1.4.0), at the top the graphics card with its driver (or the processor) and FFmpeg, at the bottom the total savings:

| Tab | What for |
|---|---|
| **Convert** | Laid out as a classic converter (since 1.3.0): a toolbar at the top (*+ Videos or folders*, *Check*, *Clear*, *Start converting* or *Stop*), the queue in the middle, the *options for this run* on the right (format, graphics card, container, audio, resolution, bit depth, 1 to 3 files at once, original afterwards, profiles and *shut down the computer when everything is done*), the total savings at the bottom. *+ Videos or folders* opens the folders of the computer in a window (columns name, type, date and size, a click on a column sorts); ticked videos and whole folders go into the queue, a folder at once as its videos including subfolders (since 1.5.0). The queue has fixed columns: *Size*, *becomes* (estimated before, live during the run, real in the end with "x % smaller") and *Quality* (CQ on the graphics card, CRF on the processor, with VMAF). *Measure quality* measures the value and the final size of every video without converting; a run afterwards takes these values and does not measure again while file and picture settings stay the same. After every run a summary line stays ("5 videos: 3 converted, 1 stays, 1 not finished · 4.2 GB saved in 1:20:00"). *Check* shows for every video in the queue whether it will be converted, only remuxed or stays, why, and what it saves. During the run the same queue shows per file the step, the measurements (CRF and VMAF), progress, speed, time left, the expected size and in the end the result ("1.80 GB → 640 MB · 65 % smaller · CRF 33"); ✕ leaves out a waiting file or stops only the running one (what was converted so far stays as `NAME.preview.mp4` in the output folder, the original untouched); *+ Videos or folders* during a run appends more videos; the progress is also in the title of the browser tab, at the end "✓ Done" and a browser notification. *Stop* ends the run cleanly, also keeping a preview. The result keeps the date of the original. |
| **DaVinci · Split · Join** | Four kinds: *DaVinci: split*, *DaVinci: merge*, *Split 1:1*, *Join 1:1* (see above). *Look at the tracks* shows every audio and subtitle track with a tick and what it becomes, *Look at the jobs* shows which parts belong to which picture. For merging, the folder or the silent picture is enough: ShrinkForge finds the parts next to it by name. |
| **Automatic** | The folders that automatic mode works through, a button to run them now, and the schedule (every 30 minutes on its own: systemd on Linux, the Task Scheduler on Windows). |
| **Settings** | The most important settings with explanations, everything else under *For the experienced*, every value with *Default*. Since 1.4.0 also *Black bars* (kept by default, cut off on request, like AutoCrop in NVENCForge; *Check* shows the bars found) and *Quality* (by default Auto-CQ measures every film, on request a fixed CRF for the processor or CQ for the graphics card). Below that *Look and window* and the address of the page. |
| **Log** | The log of today, also of the schedule; *Copy* and *Clear the view* (the file stays). |
| **About** | Version and updates, graphics card, cores and FFmpeg of this computer (with *Back to the tested version*), *Reset the balance*. |

**While converting** (since 1.4.0): the computer does not go to sleep (the screen may turn off). *Quit* and closing the window ask first. On Windows signing out or shutting down asks too: Windows names ShrinkForge with the reason and you decide; with "anyway" the run ends cleanly, the originals stay.

**Drag and drop:** drag videos or folders from Explorer or the file manager onto `shrinkforge.exe` (Windows) or the icon **ShrinkForge: Oberfläche** (Linux): the page opens with them in the queue, also when it runs already. Since 1.5.0 dropping straight into the window works too: the browser only tells name and size, ShrinkForge finds the file where it is selected in Explorer (else on the desktop, in Downloads, Videos, Documents or the folder opened last). What cannot be found that way, the page says.

**Updates:** when a newer version is out, the page says so at the top (it asks GitHub when it is opened, at most every 30 minutes). *Update now* downloads it, checks it against `SHA256SUMS.txt`, starts it once as a test, swaps the file and restarts; the page reloads by itself. The old file stays as `.bak`, *About → Bring back the version before* swaps back. Never while a run works.

The address is fixed (`http://127.0.0.1:47850/?t=KEY`, the first free port from 47850 on, so it does not collide with CryptBridge-v2 or Caddy) and kept in `~/shrinkforge/oberflaeche.json`. `shrinkforge -adresse` shows it, the page lets you change port and key. The page only listens on this computer; whoever knows the address with its key can use ShrinkForge on it.

### Desktop icons (Linux)

| Desktop icon | What for |
|---|---|
| **ShrinkForge: Oberfläche** | Opens the page. |
| **ShrinkForge: Dateien umwandeln** | Drag videos or whole folders onto it. A window shows the overview; at the end it says where every file is, and the balance. |
| **ShrinkForge: Automatik** | Always works through the same folder. The first time it asks which folder that is. |
| **ShrinkForge: Protokoll ansehen** | Shows what is happening right now – also when the schedule runs without a window. |
| **ShrinkForge: Ausgabe festlegen** | Asks one after the other: H.265 or AV1? MP4 or MKV? Enter alone keeps the current value. That then applies to all further runs. |

Everything works in the terminal too:

| Command | Effect |
|---|---|
| `shrinkforge -oberflaeche` | start the page and open it in the browser |
| `shrinkforge -adresse` | show the address of the page (`-adresse neu`: a new key) |
| `shrinkforge FILE_OR_FOLDER` | convert |
| `shrinkforge -automatik` | work through the configured folder |
| `shrinkforge -bericht FOLDER` | only show what would be done and how much space it saves |
| `shrinkforge -analyse FILE` | only measure which quality level would be chosen |
| `shrinkforge -zeitplan an` | work through it every 30 minutes on its own (`aus` turns it off) |
| `shrinkforge -protokoll` | follow the log |
| `shrinkforge -ausgabe` | ask for and set video format and container (like the icon) |
| `shrinkforge -codec hevc` | make H.265 from now on (`av1` for AV1, `umschalten` toggles) |
| `shrinkforge -container mp4` | save results as MP4 from now on (`mkv` back, `umschalten` toggles) |
| `av1nachhevc` | convert all AV1 videos in the current folder to H.265 and put them next to it as `NAME.h265.mp4`. The original only goes after the check has passed, the way `originalBehandlung` says. Asks first. |
| `mkv2mp4` | remux all MKV in the current folder to MP4 (picture bit-identical, AAC stereo and for surround AAC 5.1 in front), put them into `output/` and delete the originals – only after asking and only once the MP4 is checked at its destination. What MP4 cannot take without loss (DTS sound, picture subtitles, fonts) stays MKV. Also runs next to a ShrinkForge run. |
| `shrinkforge -starter` | create the desktop icons again |
| `shrinkforge -hilfe` | all options |

Only one ShrinkForge computes at a time. If you drag more files onto the icon during a run, the second window waits and continues by itself afterwards. On Windows the commands work in a terminal too (`shrinkforge.exe -bericht D:\Filme`); the prompt comes back at once, the output still follows.

The [guide](ShrinkForge-Installer/ANLEITUNG.txt) (German) explains everything step by step – also what to do with messages like "übersprungen" (skipped) or "zu wenig Platz" (not enough space).

## 🔧 Settings

The settings are in `~/shrinkforge/shrinkforge.ini` (Windows: `C:\Users\NAME\shrinkforge\shrinkforge.ini`); every entry is explained there (in German). The page shows all of them under *Settings*. The most important ones:

| Entry | Default | Meaning |
|---|---|---|
| `vmafPerzentil` | `5` | What Auto-CQ measures: the 5 % percentile of the frame values, so single weak scenes do not get lost in the average. `0` = the mean, as up to 0.18.0. |
| `zielVMAFPerzentil` | `92` | Quality target for the percentile, a lower limit. 92 gives files as big as a mean of 96 on average (measured on 6 films). |
| `zielVMAF` | `95` | Quality target for the mean – always applies, with the percentile as an extra safety net. So no file gets worse than with this value alone. 93 = visibly softer, 98 = hardly distinguishable from the original. |
| `originalBehandlung` | `verschieben` | `verschieben` (move to `originals/`), `loeschen` (delete) or `behalten` (keep) |
| `codec` | `hevc` | `hevc` (H.265, plays almost everywhere) or `av1` (a bit smaller, faster to compute, does not play everywhere). |
| `container` | `mp4` | `mkv` or `mp4` (plays on iPhone and Mac without an extra app). In MP4, DTS sound becomes AAC, picture subtitles go next to it as `.sup`, fonts are dropped. |
| `tonArt` | `beides` | `beides` = AAC stereo and 5.1 in front, all originals 1:1 behind; `kopieren` = every audio track 1:1 (in MP4 only DTS/TrueHD become AAC); `aac` = everything AAC, plays everywhere, smallest. |
| `tonSprache` | `ger` | AAC stereo (default) and AAC 5.1 are made from the first audio track in this language; if there is none, from the first track. Empty = always the first. |
| `hevcPreset` | `superfast` | x265 preset. Measured on 4 cores at the same VMAF: `superfast` 1.3x real time, `faster` the same size but only 1.0x, `medium` 7 % smaller at 0.65x, `ultrafast` 1.7x but 30 % bigger. |
| `hevcEncoder` | `auto` | For H.265 and AV1: `auto` takes the Nvidia card (NVENC) if a test picture works, otherwise the processor (x265, SVT-AV1); `x265` = always the processor, `nvenc` = always the card. |
| `nvencPreset` | `p5` | Preset of the graphics card, `p1` (fastest) to `p7` (most thorough): more thorough = smaller at the same quality, but slower. |
| `keyframeSek` | `2` | Distance between keyframes in seconds (1 to 10). |
| `wechselZielVMAF`, `wechselZielVMAFPerzentil` | `96`, `93` | Stricter quality targets when AV1 becomes H.265 (or H.265 becomes AV1 with `codec=av1`): every conversion costs some quality. Also used by `av1nachhevc`. |
| `wechselMaxProzent` | `140` | In that case the new picture may cost at most this percentage of the old one (100 to 300); converted anyway. Up to 0.25.0 this was `av1nachhevcMaxProzent` (120), which is removed from the INI. |
| `mindestErsparnisProzent` | `7` | If a file does not get at least this much smaller, it is only remuxed without loss. |
| `kostenDeckelProzent` | `0` (off) | Cap like in NVENCForge: the new picture may cost at most this percentage of the old one – below the quality target if need be. |
| `messfensterAnzahl`, `messfensterSek` | `4`, `9` | At this many spots the quality is measured, each this many seconds long (never below 8). |
| `messfensterGezielt` | `ja` | The spots lie on the hardest scenes (the heaviest one always), as in NVENCForge; `nein` = spread evenly. |
| `preset` | `9` | SVT-AV1 preset (only with `codec=av1`): higher = faster, but bigger at the same quality. |
| `bittiefe` | `10` | 10 bit prevents banding in gradients, 8 is a bit faster. |
| `maxAufloesung` | `0` | Highest resolution of the result (short edge: 720, 1080, 1440, 2160; 0 = off), like in NVENCForge – bigger material is scaled down (on the graphics card when it decodes). |
| `nachschaerfen` | `0` (off) | Sharpening after scaling down (`cas`, 0 to 1, NVENCForge uses 0.4). Only when `maxAufloesung` really scales down. Off by default: it costs a lot of time, even on the card. |
| `kerne` | `6` | How much SVT-AV1 computes in parallel; 6 is the maximum. |
| `varianceBoost` | `ja` | SVT-AV1 gives calm, smooth and dark areas more data – that is where blocks appear first. At the quality target the file hardly grows. |
| `tune0` | `ja` | SVT-AV1 tuned for visual impression instead of PSNR; about 3 % bigger, only your eyes can tell whether it looks better. |
| `varianceBoostStaerke`, `varianceOktil` | `2`, `5` | Fine controls of the variance boost (strength 1–4, octile 1–8), only with `varianceBoost=ja`. By default SVT-AV1's recommendation for real films. |
| `filmKorn` | `0` (off) | Film grain of SVT-AV1 (1–50), only in the finished film, never in the measuring samples; the source is not denoised for it. Costs a lot of computing time. |
| `parallelDateien` | `1` | This many files at the same time; each computes with the full number of cores (splitting them was slower). Mainly worth it on big processors. |
| `vollpruefung` | `nein` | Read every result completely before filing it (safer, but slow). |
| `quellOrdner` | empty | The folder for automatic mode. |

At start, ShrinkForge puts the file into shape: order and explanations as shipped, your values stay. If it differed, the previous version is kept next to it as `shrinkforge.ini.bak` – with your own comments and unknown lines that are missing from the tidied file.

## 🔒 How ShrinkForge protects your originals

This is how ShrinkForge is built. It does not replace your own backup of anything irreplaceable.

- **It never computes on the cloud folder:** first copy down, then work, then copy up.
- **An interrupted upload never looks like a finished result:** files only appear under their real name once complete.
- **The original only moves once the result has passed the check chain** – and by default it is only moved to `originals/`, not deleted.
- **Nothing is done twice:** whatever already has a result in `output/` is skipped, and ShrinkForge does not look into the folders `output/` and `originals/` when you drop a folder. What is already finished stays untouched (the content decides, not the name). A file that is not worth converting carries the mark `.cf` afterwards (`NAME.cf.h264.mp4`) and is not measured again; `.h264` alone only says what is inside.
- **Space in the cloud is only freed once you delete the `originals/` folders.** Look at a few results first.

## 🔨 Building it yourself

All you need is a current [Go](https://go.dev/dl/) (at least 1.22). ShrinkForge only uses the standard library – no third-party packages.

```bash
cd shrinkforge
gofmt -l .      # must print nothing
go vet ./...
go test ./...
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../ShrinkForge-Installer/shrinkforge-x86_64 .
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../ShrinkForge-Installer/shrinkforge-aarch64 .
```

On Windows in PowerShell the two build commands look like this:

```powershell
$env:GOOS = "linux"; $env:GOARCH = "amd64"; go build -trimpath -ldflags="-s -w" -o ../ShrinkForge-Installer/shrinkforge-x86_64 .
$env:GOARCH = "arm64"; go build -trimpath -ldflags="-s -w" -o ../ShrinkForge-Installer/shrinkforge-aarch64 .
Remove-Item Env:GOOS, Env:GOARCH   # otherwise this window keeps building and testing for Linux
```

After that, the folder `ShrinkForge-Installer/` is a complete setup package. The Windows programs (`-H windowsgui`: no console window of their own):

```bash
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H windowsgui" -o ../shrinkforge-windows-x64.exe .
GOOS=windows GOARCH=arm64 go build -trimpath -ldflags="-s -w -H windowsgui" -o ../shrinkforge-windows-arm64.exe .
```

The tests with a real ffmpeg only run when `SHRINKFORGE_TEST_FFMPEG` and `SHRINKFORGE_TEST_FFPROBE` point to a suitable ffmpeg and ffprobe (with libvmaf, x265 and SVT-AV1); otherwise they are skipped.

**Publishing a new version:** raise `appVersion` in `shrinkforge/main.go` and write `.github/release-notes/vX.Y.Z.md`; once that is on `main`, the workflow *Freigabe* creates the tag (its message is the release text) and the release workflow checks that tag and `appVersion` match, builds the Linux package and the Windows programs and publishes them. Pushing an annotated tag `vX.Y.Z` by hand works too.

## 📁 Source layout

| File | Job |
|---|---|
| `main.go` | Commands, the course of a run, help |
| `aktualisierung/` | The update on a click (the same building block as in CryptBridge-v2): newest release, download, checksum, test start, swap, back |
| `update.go` | The program's side of the update; `-version`, `-nach PID` for the restart |
| `oberflaeche/` | The web page, a package of its own: server, key and address (`adresse.go`), a run as its own process `shrinkforge -json` (`lauf.go`), folders (`ordner.go`), the page itself (`web/`, German and English). It only knows the interface `Anbindung` |
| `anbindung.go`, `oberflaeche_start.go`, `ereignisse.go` | The program's side of the page: settings, check, run, log, schedule; starting the page; the events of a run (`-json`) |
| `system_*.go`, `werkzeuge.go`, `aufgabe.go` | Windows: no console window, error window, opening the browser, free space; ffmpeg on a click (pinned); the schedule in the Task Scheduler |
| `kern/` | The core of converting, a package of its own that [CryptBridge-v2](https://github.com/burnersen/cryptbridge-v2) uses too, so it is kept in one place: settings (`einstellungen.go`), the decision per file (`kandidat.go`, `entscheidung.go`) and the way of a file that lies on the local disk: measure, convert or remux, check (`ablauf.go`) |
| `davinci/`, `davinci_lauf.go` | DaVinci Resolve, Split and Join, a package of its own: reading the tracks (`davinci.go`), the rules for Resolve and 1:1 (`regeln.go`), splitting, merging, jobs by name (`gruppen.go`), the subtitle cleaner (`srt.go`); `-davinci zerlegen\|zusammen\|split\|join` |
| `papierkorb/` | The original into the recycle bin (Windows: the shell with undo, Linux: the freedesktop trash) |
| `profile.go`, `geraet.go`, `wachsend.go` | Profiles (`profile.json` beside the INI), graphics card, FFmpeg version and shutdown, growing files of the automatic mode |
| `namen/` | The rules of the result names (a package of its own, also used by [CryptBridge-v2](https://github.com/burnersen/cryptbridge-v2), so they are kept in one place) |
| `schlange.go` | Queue of files, also for several at once; stopping one running file, adding files during a run |
| `vorschau.go` | The preview of an interrupted conversion (`NAME.preview.mp4`) |
| `datum.go` | The result keeps the date of the original |
| `langname.go` | Windows short names (8.3) become long names |
| `kern/versionen.go` | Versions of ffmpeg, SVT-AV1 and libvmaf for the log |
| `verarbeiten.go` | The way of one file from the cloud back to the cloud – fetch, the core (`kern.Verarbeiten`), place the result, only then the original |
| `kern/autocq.go`, `kern/fenster.go`, `kern/bremse.go`, `kern/deckel.go`, `kern/groessenprobe.go` | Auto-CQ (CRF search for the VMAF target), the spots on the hardest scenes, the search below the anchor with its brakes, the cost cap and the size probe |
| `kern/encoder.go`, `kern/befehl*.go`, `kern/vorrang_*.go` | All ffmpeg calls in one place, every child process at the lowest priority |
| `kern/codec.go`, `kern/ton.go`, `kern/container.go` | H.265 or AV1, HDR10 data, audio tracks (AAC stereo first), subtitles, MKV or MP4 |
| `kern/beilagen.go` | picture subtitles as a file next to the MP4 |
| `av1nachhevc.go`, `mkv2mp4.go`, `ausgabe.go` | The commands `av1nachhevc` and `mkv2mp4`, setting the output |
| `kern/verify.go` | The check chain |
| `cloud.go`, `vorab.go` | Moving files between cloud and local disk, fetching the next file ahead |
| `scan.go`, `kern/streams.go` | File search, preselection, reading the headers with ffprobe |
| `anzeige.go`, `bildschirm*.go`, `fortschritt.go` | Progress and overview in the terminal |
| `bilanz.go`, `queue.go`, `protokoll.go` | Balance, memory between runs, daily log |
| `config.go` | The settings file with its explanations |
| `bedienung.go`, `starter.go` | Use without technical knowledge, desktop icons |
| `sperre_*.go`, `zeitplan.go`, `platz_*.go` | Only one run at a time (Linux and Windows), schedule (systemd user service), free space |
| `ShrinkForge-Installer/` | Setup script and guide |

The comments in the source are German and mainly explain the *why* – often with the measurements a decision is based on.

## 📜 License

ShrinkForge is free software under the [GNU General Public License, version 3](LICENSE) – this version only (`GPL-3.0-only`).

- **Use:** anyone may use ShrinkForge for free, private and commercial, read the source, change it and pass it on.
- **The one condition:** whoever passes on ShrinkForge or parts of it – unchanged, changed or built into their own program – must include the complete source and pass everything on under the same license. A closed commercial product with ShrinkForge inside is not possible that way.
- **Free:** ShrinkForge is and stays free. The official source is [github.com/burnersen/ShrinkForge](https://github.com/burnersen/ShrinkForge) – whoever asks money for ShrinkForge sells you what you get here for free.
- **Separate license for companies:** if you want to build ShrinkForge into a product that should not be under the GPLv3, you can ask the author for a separate license – just [open an issue](https://github.com/burnersen/ShrinkForge/issues).

**What ShrinkForge builds on:** converting is done with [FFmpeg](https://ffmpeg.org/) (GPL) including x265, SVT-AV1 and libvmaf. FFmpeg is not part of this repo – on Linux the ready builds from [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds), on Windows the build of [gyan.dev](https://www.gyan.dev/ffmpeg/builds/), both version 9.1 pinned by size and SHA-256 and mirrored in the release [ffmpeg-9.1](https://github.com/burnersen/cryptbridge-v2/releases/tag/ffmpeg-9.1) of CryptBridge-v2. They are under their own licenses; the license above applies to the code in this repository.

---

## 💬 Feedback

Found a bug or have an idea? [Open an issue](https://github.com/burnersen/ShrinkForge/issues).

---

## ☕ Support

ShrinkForge is free and made in my spare time, on my own hardware and electricity bill. If it saved you space and time and you want to say thanks, you can [leave a small tip on Ko-fi](https://ko-fi.com/burnersen), it keeps the forge hot. 🔥 Completely voluntary, and either way: thanks for using it!

## ⚠️ Disclaimer

ShrinkForge is free hobby software and is provided **as is, without any warranty**. It is built and tested with care, but you use it **at your own risk**. Keep an independent backup of anything irreplaceable before converting it: the `originals/` folder is a safety net, not a backup.

Where this guide describes what ShrinkForge does, checks or never does, it says how it is meant and built, not a promise and not a guarantee: software can have bugs, and systems, services and other programs do not always behave as expected. As far as the law allows, the author is not liable for damage or data loss caused by using this software. See sections 15 and 16 of the [license](LICENSE).

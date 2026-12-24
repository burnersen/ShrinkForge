<div align="center">

# 🗜️ ShrinkForge

**English** · [Deutsch](README.de.md)

### Shrink your videos to H.265 or AV1 – on Linux and Windows, with the processor or an NVIDIA card.

**Pick videos in a simple web page (or drag them onto a desktop icon) – ShrinkForge measures the quality, converts, checks the result and files it neatly.**
The original is only touched once the result is finished, checked and safely back in the cloud.

<p align="center"><img src="screenshots/01-check.png" alt="Check: what each video will save" width="720"></p>
<p align="center"><img src="screenshots/02-converting.png" alt="Converting: ShrinkForge measures the quality first" width="720"></p>

*⚙️ The lean little brother of [NVENCForge](https://github.com/burnersen/NVENCForge): same idea, same folder logic, same kind of settings file – but it runs on Linux and Windows, on a server or at home, and computes with the processor (x265, SVT-AV1) or, when there is one, with an NVIDIA card (NVENC, with the settings measured in NVENCForge).*

[![CI](https://github.com/burnersen/ShrinkForge/actions/workflows/ci.yml/badge.svg)](https://github.com/burnersen/ShrinkForge/actions/workflows/ci.yml)
[![Linux x86_64 | ARM64](https://img.shields.io/badge/Linux-x86__64%20%7C%20ARM64-FCC624?logo=linux&logoColor=black)](#-requirements)
[![Windows x64 | ARM64](https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-0078D4)](#-requirements)
[![NVIDIA NVENC](https://img.shields.io/badge/NVIDIA-NVENC-76B900?logo=nvidia&logoColor=white)](#-requirements)
[![H.265 and AV1](https://img.shields.io/badge/H.265%20%7C%20AV1-x265%20%7C%20SVT--AV1-6E4C9E)](MANUAL.md#-how-shrinkforge-works)
[![Tested with pCloud Drive](https://img.shields.io/badge/Cloud-pCloud%20Drive-17BED0)](#-requirements)
[![Written in Go](https://img.shields.io/badge/Written%20in-Go-00ADD8?logo=go)](MANUAL.md#-building-it-yourself)
[![License: GPLv3](https://img.shields.io/badge/License-GPLv3-blue)](#-license-and-disclaimer)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Download the latest release](https://github.com/burnersen/ShrinkForge/releases/latest)** · **[📖 Full guide (German)](ShrinkForge-Installer/ANLEITUNG.txt)** · **[🌐 Website](https://tech.burnersen.de/en/tools/cloudforge-en/)** · **[☕ Buy me a coffee](https://ko-fi.com/burnersen)**

*Free for everyone, private and commercial – free software under the [GPLv3](#-license-and-disclaimer), open source.*

</div>

> 💜 Do you like ShrinkForge? A ⭐ on GitHub helps others find it. Or [tell me what you use it for](https://github.com/burnersen/ShrinkForge/issues/new).

> ⚠️ Free hobby software without warranty, use at your own risk. Converting always costs some quality: keep an independent backup of anything irreplaceable.

## ✨ What ShrinkForge does

Built for large video collections in a mounted cloud drive (tested with **pCloud Drive**) or a normal folder, on a Linux server, a Linux desktop or a Windows PC. You use it through a local web page, no terminal needed.

- **Auto-CQ with VMAF:** measures the quality at several spots of every film and picks the smallest file that still holds the target.
- **H.265 or AV1**, on the processor (x265, SVT-AV1) or automatically on an NVIDIA card (NVENC).
- **The content decides:** what already fits is left alone, what isn't worth it is only repackaged losslessly.
- **MP4 by default that iPhone, Apple TV and co. play directly**, MKV at the push of a button. Dolby Vision becomes HDR10, interlaced becomes progressive.
- **Safe for your originals:** the original only moves to `originals/` once the result is finished, checked and uploaded.
- **Runs in the background:** watch folder with schedule, the next file is fetched ahead, and when you work on the machine, ShrinkForge steps back.
- **Repairs videos:** finds why one stutters or why picture and sound drift apart, and fixes it without converting and without loss, one by one, for whole folders or by itself when converting.
- **Extras:** DaVinci Resolve mode, split and join, profiles, shut down after the run.

## 📋 Requirements

- **Windows** 10/11 (x64, ARM64) or **Linux** (x86_64, aarch64), a current browser.
- A normal or mounted cloud folder.
- Optionally an NVIDIA card. Without one the processor does the work, it just takes longer.
- ffmpeg is downloaded automatically (a fixed, verified build). No sudo, no package installation.

## 📦 Installing

**Windows:** download `shrinkforge-windows-x64.exe` from the [latest release](https://github.com/burnersen/ShrinkForge/releases/latest), double-click it (on SmartScreen: *More info* → *Run anyway*), click *Download ffmpeg* once on the page. Done.

**Linux** (as a normal user, not with sudo):

```bash
curl -LO https://github.com/burnersen/ShrinkForge/releases/latest/download/ShrinkForge-Installer.tar.gz
tar xzf ShrinkForge-Installer.tar.gz
bash ShrinkForge-Installer/installieren.sh
```

The script sets everything up in `~/shrinkforge/`, desktop icons included. To update, just run it again.

How the page, the icons and all settings work is in the **[full guide](MANUAL.md)**.

## 📜 License and disclaimer

Free software under the [GPLv3](LICENSE) (`GPL-3.0-only`), free for everyone, at home or at work. Whoever passes it on must include the source under the same license. A separate license for companies is available on request via an [issue](https://github.com/burnersen/ShrinkForge/issues). Converting is done by [FFmpeg](https://ffmpeg.org/) (GPL), which is not part of this repository.

No warranty, use at your own risk. [Feedback](https://github.com/burnersen/ShrinkForge/issues) is always welcome, and if you like you can [buy me a coffee](https://ko-fi.com/burnersen). ☕

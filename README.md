<div align="center">
<img src="https://github.com/AshBuk/dabri/raw/master/icons/io.github.ashbuk.dabri-logo.svg" width="300" alt="Dabri"/>
  
> 🗣️ **Linux speech-to-text, the Unix way**

<p style="margin-bottom: 12px;">
<a href="https://pkg.go.dev/github.com/AshBuk/dabri/v2">
  <img src="https://pkg.go.dev/badge/github.com/AshBuk/dabri/v2.svg" alt="Go Reference">
</a>
<a href="https://go.dev/">
  <img src="https://img.shields.io/badge/go-1.26-00ADD8?logo=go" alt="Go Version">
</a>
</p>
  
[![CI](https://github.com/AshBuk/dabri/actions/workflows/ci.yml/badge.svg)](https://github.com/AshBuk/dabri/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AshBuk/dabri?sort=semver)](https://github.com/AshBuk/dabri/releases)
[![Flathub](https://img.shields.io/flathub/v/io.github.ashbuk.dabri?logo=flathub)](https://flathub.org/apps/io.github.ashbuk.dabri)
[![AppImage](https://img.shields.io/badge/AppImage-available-0a7cff?logo=appimage)](https://github.com/AshBuk/dabri/releases)
[![AUR](https://img.shields.io/aur/version/dabri?logo=archlinux)](https://aur.archlinux.org/packages/dabri)
[![COPR](https://img.shields.io/badge/COPR-Fedora-51a2da?logo=fedora)](https://copr.fedorainfracloud.org/coprs/ashbuk/dabri/)

</div>

**Dabri** is a **minimalist**, **privacy-first** application for **offline voice recognition** directly into any active window (editors, browsers, IDEs, AI assistants).  

Written in **[Go](https://github.com/golang/go)** with a *short dependency list*, Dabri runs Whisper and NVIDIA Parakeet models natively on your machine via **[whisper.cpp](https://github.com/ggml-org/whisper.cpp)**, on the GPU through Vulkan or on the CPU. It works on practically any Linux distro: press a hotkey, speak, and the text appears where your cursor is.

https://github.com/user-attachments/assets/b798f350-c6a8-4408-83eb-51eef392a731

## Features

[![Privacy](https://img.shields.io/badge/Privacy-Offline-blueviolet)](#-features)
[![Security](https://snyk.io/test/github/AshBuk/dabri/badge.svg)](https://snyk.io/test/github/AshBuk/dabri)
[![gosec](https://img.shields.io/badge/gosec-passing-brightgreen)](https://github.com/AshBuk/dabri/security/code-scanning)

▸ **<img src="icons/io.github.ashbuk.dabri.png" width="18" height="18" align="absmiddle">aemon:** Dabri runs quietly in the background and integrates into the system tray for convenient management.

▸ **Terminal:** it can also be invoked as a CLI tool (see **[CLI Usage Guide](docs/CLI_USAGE.md)**) for scripting purposes. 

- **Offline speech-to-text, privacy-first**: all processing happens locally
- **Portable**: Flatpak and AppImage packages
- **Cross-platform support** for X11 and Wayland
- **Linux DEs**: native integration with GNOME, KDE, and others
- **GPU + CPU support**: Vulkan backend for faster transcription (auto-fallback to CPU)
- **Voice typing or clipboard mode**
- **Flexible audio recording**: arecord (ALSA) or ffmpeg (PulseAudio/PipeWire), see [audio pipeline](docs/AUDIO_PIPELINE_DIAGRAM.txt)
- **Multi-language support, custom hotkey binding, visual notifications**
- **Dictionary**: teach Dabri the names and terms the model gets wrong. In the main window, enter the correct word and how it was misheard (separate several variants with commas), or use the [CLI](docs/CLI_USAGE.md#dictionary). **Show Dictionary File** in the tray opens the whole list. Changes apply from the next dictation
- **Model management**: switch between Whisper models (base, small, medium, large-v3-turbo, large-v3), NVIDIA Parakeet TDT 0.6B v3 and Parakeet Ultra via tray or CLI

## Scripting and automation

Recording, transcripts, the dictionary and model switching are also CLI commands. `dabri stop --json` returns the transcript as JSON, so a shell script can act on what you said:

```bash
# Voice command → smart home action
transcript=$(dabri stop --json | jq -r '.data.transcript')
[[ "$transcript" == *"lights off"* ]] && curl -X POST http://hub/lights/off
```

Other programs can use the WebSocket API on `localhost:8080`: it starts and stops recording and returns the transcript. It is off by default (enable it with `web_server.enabled: true` in the config) and supports a Bearer token. When part of the desktop stack is missing, Dabri falls back instead of failing: from the D-Bus hotkey portal to evdev, from typing to the clipboard.

## ✦ Installation

### Flatpak

<a href="https://flathub.org/apps/io.github.ashbuk.dabri">
  <img src="https://flathub.org/api/badge?locale=en" width="190" alt="Get it on Flathub">
</a>

```bash
flatpak install flathub io.github.ashbuk.dabri
```

### AppImage

Download the latest AppImage from [Releases](https://github.com/AshBuk/dabri/releases):

```bash
# Download the file, then:
chmod +x dabri-*.AppImage
./dabri-*.AppImage
```

### Arch Linux [AUR](https://aur.archlinux.org/packages/dabri):
```bash
yay -S dabri
```

### Fedora [COPR](https://copr.fedorainfracloud.org/coprs/ashbuk/dabri/):
```bash
sudo dnf copr enable ashbuk/dabri
sudo dnf install dabri
```

## Desktop Environment Compatibility

[![OS](https://img.shields.io/badge/OS-Linux-34a853?logo=linux)](#-system-requirements)
[![Display](https://img.shields.io/badge/Display-Wayland%20%2F%20X11-ff69b4)](#-features)

📋 **[Desktop Environment Support Guide](docs/Desktop_Environment_Support.md)** - help us test different desktop environments!

**For system tray integration on GNOME — [install the AppIndicator extension](docs/Desktop_Environment_Support.md#for-system-tray-on-gnome---to-have-full-featured-ux-with-menu) ↑**
> KDE and other DEs have built-in system tray support out of the box

**Automatic typing and clipboard modes both work out of the box — [details & options](docs/Desktop_Environment_Support.md#text-output-status-outputter-for-automatic-text-insertion-into-active-window) ↑**  

For issues and bug reports: [GitHub Issues](https://github.com/AshBuk/dabri/issues)

See changes: [Releases](https://github.com/AshBuk/dabri/releases)

### System Requirements

| Category | Requirement |
|----------|-------------|
| **OS** | Linux with glibc 2.35+ (2.39+ for the ARM64 AppImage) |
| **Desktop** | X11 or Wayland |
| **Audio** | Microphone capability |
| **Storage** | ~54MB + model (57MB–1.1GB) |
| **Memory** | ~300MB RAM |
| **CPU** | x86_64 with AVX (Intel/AMD 2011+) or ARM64 |

<details>
<summary><b>📋 Supported Distributions</b></summary>

| Family | Distributions |
|--------|---------------|
| **Ubuntu-based** | Ubuntu 22.04+, Linux Mint 21+, Pop!_OS 22.04+, Elementary OS 7+, Zorin OS 17+ |
| **Debian-based** | Debian 12+ |
| **Fedora** | Fedora 36+ |
| **Rolling release** | Arch Linux, Manjaro, EndeavourOS, openSUSE Tumbleweed |

</details>


## For Developers

Start onboarding with:

- [ARCHITECTURE.md](docs/ARCHITECTURE.md) — system architecture and component design
- [DEVELOPMENT.md](docs/DEVELOPMENT.md) — development workflow and build instructions
- [CONTRIBUTING.md](docs/CONTRIBUTING.md) — contribution guidelines and how to help improve the project
- [docker/README.md](docker/README.md) — Docker-based development
- [Article](https://ashbuk.dev/posts/dabri/)

## ✦ Acknowledgments

- [whisper.cpp](https://github.com/ggml-org/whisper.cpp) for the C++ implementation of OpenAI Whisper
- [fyne.io/systray](https://github.com/fyne-io/systray) for cross-platform system tray support
- [ydotool](https://github.com/ReimuNotMoe/ydotool) and [wtype](https://github.com/atx/wtype) for Wayland-compatible input automation
- OpenAI for the original Whisper model and NVIDIA for the Parakeet models
- [Moondream](https://huggingface.co/moondream/parakeet-ultra) for Parakeet Ultra (CC-BY-4.0), converted for whisper.cpp in [AshBuk/dabri-models](https://huggingface.co/AshBuk/dabri-models)

## ✦ MIT [LICENSE](LICENSE)

If you use this project, please link back to this repo and ⭐ it if it helped you.
- Consider contributing back improvements

---

Sharing with the community for privacy-conscious Linux users

---

## Sponsor

[![Sponsor](https://img.shields.io/badge/Sponsor-💖-pink?style=for-the-badge&logo=github)](https://github.com/sponsors/AshBuk) [![PayPal](https://img.shields.io/badge/PayPal-00457C?style=for-the-badge&logo=paypal&logoColor=white)](https://www.paypal.com/donate/?hosted_button_id=R3HZH8DX7SCJG)

Please consider supporting development

<p align="center">
  <img src="docs/logo.svg" alt="progress-cli logo" width="96">
</p>

<h1 align="center">progress-cli</h1>

<p align="center">
  <a href="https://github.com/ademboukabes/progress-cli/actions/workflows/ci.yml"><img src="https://github.com/ademboukabes/progress-cli/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/ademboukabes/progress-cli/releases/latest"><img src="https://img.shields.io/github/v/release/ademboukabes/progress-cli" alt="Latest release"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/ademboukabes/progress-cli" alt="Go version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
</p>

<p align="center">Check your <b>PROGRES (WebEtu)</b> grades right from the terminal, without opening the mobile app.</p>

<p align="center">
  <img src="docs/demo.gif" alt="progress-cli demo: login, grades, transcript, SETRAM card and switching to French" width="760">
  <br>
  <sub>Demo with fictional data from a local fake server, not a real account.</sub>
</p>

## Features

- **Exam grades**: regular and make-up (rattrapage) sessions
- **Semester transcripts**: teaching units (UE), subjects, coefficients, credits
- **Annual summary**: average, credits and jury decision
- **SETRAM card**: your student tramway card and its QR code, or the status of your request while it is not issued yet
- **Continuous assessment**, **profile**, **section and group**
- Multiple academic years
- English or French interface
- Remembered session: no need to log in every time
- Works on macOS, Linux and Windows, as a single binary

## Installation

### Download a binary (no Go needed)

Copy the lines for your system into a terminal. They download the latest release and extract the `progress` program into the current folder.

**macOS (Apple Silicon: M1, M2, M3…)**

```bash
curl -fsSL https://github.com/ademboukabes/progress-cli/releases/latest/download/progress_darwin_arm64.tar.gz | tar xz progress
xattr -d com.apple.quarantine progress 2>/dev/null
./progress
```

**macOS (Intel)**

```bash
curl -fsSL https://github.com/ademboukabes/progress-cli/releases/latest/download/progress_darwin_amd64.tar.gz | tar xz progress
xattr -d com.apple.quarantine progress 2>/dev/null
./progress
```

The `xattr` line is needed once: the binary is not signed, so macOS would otherwise block it.

**Linux (x86-64)**

```bash
curl -fsSL https://github.com/ademboukabes/progress-cli/releases/latest/download/progress_linux_amd64.tar.gz | tar xz progress
./progress
```

For ARM64 (Raspberry Pi…), use `progress_linux_arm64.tar.gz`.

**Windows**

Download [progress_windows_amd64.zip](https://github.com/ademboukabes/progress-cli/releases/latest/download/progress_windows_amd64.zip), extract it, then run `progress.exe` from a terminal (PowerShell or Windows Terminal). If SmartScreen warns you, click *More info* then *Run anyway*: the binary is not signed.

To run `progress` from any folder, move it into a folder of your `PATH`, for example `sudo mv progress /usr/local/bin/` on macOS and Linux.

Each [release](https://github.com/ademboukabes/progress-cli/releases/latest) also has a `checksums.txt` file to verify your download.

### With Go

Requires [Go](https://go.dev/dl/) 1.27.5 or newer.

```bash
go install github.com/ademboukabes/progress-cli/cmd/progress@latest
```

This installs `progress` in `$(go env GOPATH)/bin`. Make sure that folder is in your `PATH`. If Go says `switching to go1.27.5`, that is normal: it downloads the Go version the project needs.

### From source

```bash
git clone https://github.com/ademboukabes/progress-cli.git
cd progress-cli
make install
```

This installs the binary as `progress` in `$(go env GOPATH)/bin`. Make sure that folder is in your `PATH`.

## Usage

```bash
progress
```

Log in with your **student ID** (matricule) and your **PROGRES password**, then use the menu.

```bash
progress --lang fr   # French interface (saved for next time)
progress --version   # print the version
progress --help      # show help
```

### Language

The interface is in **English** by default and also available in **French**. To switch:

- pick *Langue : Français* in the menu, or press `Ctrl+L` on the login screen;
- or start with `progress --lang fr`, or set `PROGRESS_LANG=fr`.

Your choice is saved for next time. Subject names, semesters and jury decisions come from PROGRES itself, so they stay in French.

## Keyboard shortcuts

| Key                 | Action              |
|---------------------|---------------------|
| `↑` `↓` / `j` `k`   | Navigate, scroll    |
| `Enter`             | Select              |
| `PgUp` / `PgDn`     | Scroll one page     |
| `g` / `G`, `Home` / `End` | Top / bottom  |
| Mouse wheel         | Scroll              |
| `b` / `Esc`         | Back to menu        |
| `q` / `Ctrl+C`      | Quit                |
| `Tab`               | Next field (login)  |
| `Ctrl+L`            | Switch language (login) |

## Privacy

- Your password is **never stored**.
- Only the session token is saved, in `~/.config/progress-cli/session.json` (readable by you only). It expires after 24 hours.
- **Log out** in the menu deletes that file. Your language choice is kept separately in `settings.json`, in the same folder.
- The app only talks to the official PROGRES servers: `progres.mesrs.dz`, or `api-webetu.mesrs.dz` (used by the official app) when the first one does not answer.

## FAQ

**The SETRAM card screen says no card is available.**
The card only appears once the administration has generated its QR code. Until then, the screen shows the date of your transport request and whether it is paid. The official app shows nothing in that case either.

**I get a connection error.**
The PROGRES server sometimes drops connections. The app already retries automatically on both official servers; if it still fails, the server is probably down. Try again a little later.

## Development

```bash
make test    # go vet + tests
make build   # build ./progress
```

The demo GIF is recorded with [VHS](https://github.com/charmbracelet/vhs) against a fake server: see the header of `demo/demo.tape` for the steps.

To add a language, copy `internal/i18n/fr.go`: each English message maps to its translation, and missing ones fall back to English.

How the PROGRES API works (hosts, login, endpoints, response fields) is described in [docs/API.md](docs/API.md).

Releases are built by [GoReleaser](https://goreleaser.com) when a `v*` tag is pushed.

## Disclaimer

This is an **unofficial** project. It is not affiliated with, endorsed by, or supported by the Algerian Ministry of Higher Education (MESRS) or the PROGRES platform. It only uses your own account, with your own credentials, to read your own data.

## Project structure

```
cmd/progress/     the progress command
internal/api/     HTTP client for the PROGRES API, token parsing
internal/config/  session and settings files
internal/i18n/    English and French messages
internal/models/  API response types
internal/ui/      terminal interface (Bubble Tea), one file per screen
demo/             fake server and script for the README demo
docs/             API notes, logo, demo GIF
```

## License

[MIT](LICENSE)

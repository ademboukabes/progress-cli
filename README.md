<p align="center">
  <img src="docs/logo.svg" alt="progress-cli logo" width="96">
</p>

<h1 align="center">progress-cli</h1>

<p align="center">

[![CI](https://github.com/ademboukabes/progress-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/ademboukabes/progress-cli/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ademboukabes/progress-cli)](https://github.com/ademboukabes/progress-cli/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/ademboukabes/progress-cli)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

</p>

<p align="center">Check your <b>PROGRES (WebEtu)</b> grades right from the terminal, without opening the mobile app.</p>

<p align="center">
  <img src="docs/demo.gif" alt="progress-cli demo: login, grades, transcript, SETRAM card and switching to French" width="760">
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


> The interface is in **English** by default and also available in **French**: run `progress --lang fr`, set `PROGRESS_LANG=fr`, press `Ctrl+L` on the login screen, or pick *Langue : Français* in the menu. Your choice is saved.

## Installation

### Download a binary (no Go needed)

Get the archive for your system from the [latest release](https://github.com/ademboukabes/progress-cli/releases/latest):

| System | File |
|---|---|
| macOS (Apple Silicon) | `progress_<version>_darwin_arm64.tar.gz` |
| macOS (Intel) | `progress_<version>_darwin_amd64.tar.gz` |
| Linux (x86-64) | `progress_<version>_linux_amd64.tar.gz` |
| Linux (ARM64) | `progress_<version>_linux_arm64.tar.gz` |
| Windows | `progress_<version>_windows_amd64.zip` |

Then extract it and run `progress` (`progress.exe` on Windows).

On macOS, the binary is not signed: if macOS blocks it, run
`xattr -d com.apple.quarantine progress` once.

Each release also has a `checksums.txt` file to verify your download.

### With Go

Requires [Go](https://go.dev/dl/) 1.27 or newer.

```bash
go install github.com/ademboukabes/progress-cli@latest
```

This installs the binary as `progress-cli` in `$(go env GOPATH)/bin`.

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

## Privacy

- Your password is **never stored**.
- Only the session token is saved, in `~/.config/progress-cli/session.json` (readable by you only). It expires after 24 hours.
- **Log out** in the menu deletes that file.
- The app only talks to the official PROGRES servers: `progres.mesrs.dz`, or `api-webetu.mesrs.dz` (used by the official app) when the first one does not answer.

> The demo above uses fictional data from a local fake server (`demo/server`), not a real account.

## FAQ

**The SETRAM card screen says no card is available.**
The card only appears once the administration has generated its QR code. Until then, the screen shows the date of your transport request and whether it is paid. The official app shows nothing in that case either.

**I get a connection error.**
The PROGRES server sometimes drops connections. The app already retries automatically on both official servers; if it still fails, the server is probably down. Try again a little later.

## Development

```bash
make test    # go vet + tests
vhs demo/demo.tape   # re-record docs/demo.gif (see the file header)
make build   # build ./progress
```

Releases are built by [GoReleaser](https://goreleaser.com) when a `v*` tag is pushed.

## Disclaimer

This is an **unofficial** project. It is not affiliated with, endorsed by, or supported by the Algerian Ministry of Higher Education (MESRS) or the PROGRES platform. It only uses your own account, with your own credentials, to read your own data.

## Project structure

```
api/      HTTP client for the PROGRES API
config/   session persistence
models/   data types
ui/       terminal interface (Bubble Tea)
main.go   entry point
```

## License

[MIT](LICENSE)

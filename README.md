# PROGRES CLI

Check your **PROGRES (WebEtu)** grades right from the terminal, without opening the mobile app.

<p align="center">
  <img src="docs/menu.svg" alt="Main menu" width="420">
  <img src="docs/notes.svg" alt="Exam grades" width="620">
</p>

## Features

- **Exam grades**: regular and make-up (rattrapage) sessions, with pass / fail status
- **Semester transcripts**: teaching units (UE), subjects, coefficients, credits
- **Annual summary**: average, credits and jury decision
- **Continuous assessment**, **profile**, **section and group**
- **SETRAM card**: your student tramway card and its QR code
- Multiple academic years
- Remembered session: no need to log in every time

<p align="center">
  <img src="docs/releve.svg" alt="Transcript and annual summary" width="620">
</p>

> The interface is in French, like PROGRES itself.

## Installation

Requires [Go](https://go.dev/dl/) 1.27 or newer.

```bash
git clone https://github.com/ademboukabes/progress-cli.git
cd progress-cli
make install
```

The `progress` binary is installed in `$(go env GOPATH)/bin`. Make sure that folder is in your `PATH`.

## Usage

```bash
progress
```

Log in with your **student ID** (matricule) and your **PROGRES password**, then use the menu.

Without installing: `make run`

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
- Only the session token is saved, in `~/.config/progress-cli/session.json` (readable by you only).
- **Se deconnecter** (log out) in the menu deletes that file.
- The app only talks to the official PROGRES servers: `progres.mesrs.dz`, or `api-webetu.mesrs.dz` (used by the official app) when the first one does not answer.

> The screenshots above use fictional data.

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

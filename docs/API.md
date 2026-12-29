# PROGRES API

This is a short guide to the part of the PROGRES (WebEtu) API that progress-cli uses.

> **Unofficial.** MESRS publishes no documentation for this API. What follows was worked out from the official mobile app and from real responses. It can change without notice. Only use it with your own account. All examples use fictional data.

## Hosts

The same API answers on two hosts:

| Host | Notes |
|---|---|
| `https://progres.mesrs.dz` | Main host |
| `https://api-webetu.mesrs.dz` | Used by the official app |

Either host sometimes refuses connections. When that happens, retry on the other one. See `do` in [`internal/api/client.go`](../internal/api/client.go).

### TLS handshake failures

Go 1.24 and newer offer a post-quantum key exchange (ML-KEM) by default. With it, the server randomly fails the handshake with `remote error: tls: handshake failure`. Offering only the classic curves avoids that:

```go
&tls.Config{CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256, tls.CurveP384}}
```

## Authentication

### `POST /api/authentication/v1/`

```json
{ "username": "202300000000", "password": "…" }
```

`username` is the student ID (matricule).

| Status | Meaning |
|---|---|
| `200` | `{ "token": "eyJ…" }` |
| `401` | Wrong student ID or password |

The token is a JWT. Its payload holds the claims you need:

```json
{ "uuid": "00000000-0000-4000-8000-000000000001", "exp": 1767225600 }
```

- `uuid` identifies the student in the paths below. Read it from the token: no other call returns it.
- `exp` is the expiry time, about 24 hours after login. After that, any call answers `401` and you must log in again.

### Authenticated requests

Send the token **as is** in the `authorization` header, without a `Bearer ` prefix:

```
authorization: eyJ…
Accept: application/json
```

## Enrollments: the `dia` ID

Most paths need a **dia** ID. A dia is one enrollment: one academic year, in one level and one program. Get the list first:

### `GET /api/infos/bac/{uuid}/dias`

```json
[
  {
    "id": 102,
    "anneeAcademiqueCode": "2025/2026",
    "codeNiveau": "L3",
    "niveauLibelleLongLt": "Licence 3 Informatique",
    "ofLlFiliere": "Informatique",
    "ofLlSpecialite": "Informatique",
    "llEtablissementLatin": "Université des Sciences et de la Technologie Houari Boumediene",
    "numeroInscription": "…",
    "refLibelleCycle": "Licence",
    "individuNomLatin": "BENALI",
    "individuPrenomLatin": "Yacine"
  }
]
```

Use `id` as `{dia}` below. The list usually starts with the current year.

## Endpoints

All of them are `GET`. A year with nothing published yet answers `200` with `[]`, not an error.

| Data | Path |
|---|---|
| Identity | `/api/infos/bac/{uuid}/individu` |
| Enrollments | `/api/infos/bac/{uuid}/dias` |
| Exam grades | `/api/infos/planningSession/dia/{dia}/noteExamens` |
| Continuous assessment | `/api/infos/controleContinue/dia/{dia}/notesCC` |
| Semester transcripts | `/api/infos/bac/{uuid}/dias/{dia}/periode/bilans` |
| Annual summary | `/api/infos/bac/{uuid}/dia/{dia}/annuel/bilan` |
| Section and group | `/api/infos/dia/{dia}/groups` |
| SETRAM card | `/api/infos/getCardeTransportSetram/{uuid}/{dia}` |

The spellings `Carde` and `rattrappage` are the API's own: keep them.

### Identity: `/api/infos/bac/{uuid}/individu`

```json
{
  "id": 1,
  "nomLatin": "BENALI", "prenomLatin": "Yacine",
  "nomArabe": "بن علي", "prenomArabe": "ياسين",
  "dateNaissance": "2004-03-14", "lieuNaissance": "Alger"
}
```

### Exam grades: `/api/infos/planningSession/dia/{dia}/noteExamens`

```json
[
  {
    "mcLibelleFr": "Théorie des graphes",
    "noteExamen": 16,
    "rattachementMcCoefficient": 3,
    "planningSessionIntitule": "session_1",
    "dateLimiteDepotRecours": "2026-01-29"
  }
]
```

- `noteExamen` is `null` until the grade is entered.
- `planningSessionIntitule` is `session_1` for the regular session. For the make-up session it contains `rattrappage`.
- `dateLimiteDepotRecours` is the deadline to contest the grade.

### Continuous assessment: `/api/infos/controleContinue/dia/{dia}/notesCC`

```json
[{ "mcLibelleFr": "Théorie des graphes", "noteCC": 15, "coefficient": 3 }]
```

### Semester transcripts: `/api/infos/bac/{uuid}/dias/{dia}/periode/bilans`

One entry per semester. Each semester has teaching units (`bilanUes`), and each unit has subjects (`bilanMcs`).

```json
[
  {
    "periodeLibelleFr": "Semestre 5",
    "moyenne": 12.48,
    "creditAcquis": 30,
    "bilanUes": [
      {
        "ueLibelleFr": "UE Fondamentale 1",
        "ueNatureLcFr": "Fondamentale",
        "moyenne": 13.37, "credit": 12, "creditAcquis": 12,
        "bilanMcs": [
          { "mcLibelleFr": "Algorithmique et complexité", "moyenneGenerale": 14.5, "coefficient": 4, "creditObtenu": 6 }
        ]
      }
    ]
  }
]
```

### Annual summary: `/api/infos/bac/{uuid}/dia/{dia}/annuel/bilan`

An array. When there are several entries, the last one is the most recent (for example, after the make-up session).

```json
[{ "moyenne": 12.48, "creditAcquis": 60, "typeDecisionLibelleFr": "Admis(e)", "typeDecisionLibelleAr": "ناجح(ة)" }]
```

### Section and group: `/api/infos/dia/{dia}/groups`

One entry per semester.

```json
[{ "nomSection": "Section A", "nomGroupePedagogique": "Groupe 2", "periodeLibelleLongLt": "Semestre 5" }]
```

### SETRAM card: `/api/infos/getCardeTransportSetram/{uuid}/{dia}`

```json
{
  "qrCodeCardSetram": "…",
  "dateExpirationCardSetram": "2026-08-31",
  "dateDemandeTransport": "2025-10-01",
  "transportPayed": true
}
```

- `qrCodeCardSetram` is the text to encode as a QR code. The tram's validators scan that code.
- Until the card is issued, the QR field is empty, but the request date and payment status are filled in.
- When there is no transport request at all, the body is empty.

## Errors

| Status | Meaning |
|---|---|
| `401` | Token missing, invalid or expired: log in again |
| `404` | Wrong path or ID |
| `5xx` | Server problem. Retrying right away rarely helps |

## Try it without an account

[`demo/server`](../demo/server/main.go) is a fake server that answers these same paths with fictional data:

```bash
go run ./demo/server     # http://127.0.0.1:8765
curl -s -X POST http://127.0.0.1:8765/api/authentication/v1/ -d '{}'
```

# PROGRES CLI

Interface terminal pour consulter vos donnees universitaires PROGRES (WebEtu) sans ouvrir l'application mobile.

## Fonctionnalites

- Connexion securisee avec votre matricule et mot de passe PROGRES
- Session persistante (reconnexion automatique)
- Notes d'examens (Session 1 & Rattrapage)
- Notes de controle continu (TD/TP)
- Releve de notes semestriel detaille (UE, matieres, coefficients)
- Bilan annuel et decision du jury
- Profil et historique des inscriptions
- Section et groupe TD/TP
- Navigation au clavier, defilement, multi-annees

## Installation

```bash
git clone https://github.com/ademboukabes/progress-cli.git
cd progress-cli
make install
```

Le binaire `progress` sera installe dans `$GOPATH/bin`.

## Utilisation

```bash
progress
```

Ou sans installer :

```bash
make run
```

## Raccourcis clavier

| Touche          | Action                 |
|-----------------|------------------------|
| `j` / `k`       | Naviguer / defiler     |
| `Entree`        | Selectionner           |
| `b` / `Echap`   | Retour au menu         |
| `PgUp` / `PgDn` | Defiler par page       |
| `q`             | Quitter                |
| `Ctrl+C`        | Quitter (partout)      |

## Session

Vos identifiants ne sont jamais stockes. Seul le token JWT est sauvegarde dans `~/.config/progress-cli/session.json` (permissions 0600).

## Structure

```
progress-cli/
  api/        - Client HTTP PROGRES API
  config/     - Persistance de session
  models/     - Types de donnees
  ui/         - Interface Bubbletea (TUI)
  main.go     - Point d'entree
```

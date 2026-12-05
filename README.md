# PROGRES CLI

Consulte tes notes **PROGRES (WebEtu)** directement depuis le terminal, sans ouvrir l'application mobile.

<p align="center">
  <img src="docs/menu.svg" alt="Menu principal" width="420">
  <img src="docs/notes.svg" alt="Notes d'examens" width="620">
</p>

## Fonctionnalités

- **Notes d'examens** : session normale et rattrapage, avec le statut Validé / Non validé
- **Relevé de notes** par semestre : UE, matières, coefficients, crédits
- **Bilan annuel** : moyenne, crédits et décision du jury
- **Contrôle continu**, **profil**, **section et groupe**
- Plusieurs années universitaires
- Session mémorisée : pas besoin de se reconnecter à chaque fois

<p align="center">
  <img src="docs/releve.svg" alt="Relevé de notes et bilan annuel" width="620">
</p>

## Installation

Il faut [Go](https://go.dev/dl/) 1.27 ou plus récent.

```bash
git clone https://github.com/ademboukabes/progress-cli.git
cd progress-cli
make install
```

Le binaire `progress` est installé dans `$(go env GOPATH)/bin`. Vérifie que ce dossier est dans ton `PATH`.

## Utilisation

```bash
progress
```

Connecte-toi avec ton **matricule** et ton **mot de passe PROGRES**, puis navigue dans le menu.

Sans installer : `make run`

## Raccourcis

| Touche              | Action             |
|---------------------|--------------------|
| `↑` `↓` / `j` `k`   | Naviguer, défiler  |
| `Entrée`            | Sélectionner       |
| `PgUp` / `PgDn`     | Défiler d'une page |
| `b` / `Échap`       | Retour au menu     |
| `q` / `Ctrl+C`      | Quitter            |

## Confidentialité

- Ton mot de passe n'est **jamais enregistré**.
- Seul le jeton de session est stocké, dans `~/.config/progress-cli/session.json` (lisible par toi seul).
- **Se déconnecter** dans le menu supprime ce fichier.
- L'application parle uniquement au serveur officiel `progres.mesrs.dz`.

> Les captures ci-dessus utilisent des données fictives.

## Structure

```
api/      client HTTP de l'API PROGRES
config/   sauvegarde de la session
models/   types de données
ui/       interface terminal (Bubble Tea)
main.go   point d'entrée
```

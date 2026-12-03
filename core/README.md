# devzone-core

Code natif de devzone : la logique du programme, séparée du projet grand public
(le README et le mode d'emploi restent dans le dépôt `devzone`).

Ce dépôt contient ce qui est compilé et empaqueté : la commande `devzone` en Go,
les charts Helm des services, et le point d'entrée shell qui la lance.

## Contenu

| Dossier | Rôle |
|---|---|
| `lib/cmd/` | Les commandes Go : `devzone` (programme), `devzone-build` (six binaires croisés), `devzone-checks` (contrôles du code), tests d'essai |
| `lib/internal/` | La logique : cluster, GitOps Argo CD, GitLab, PostgreSQL, MySQL, workspace, mises à jour |
| `lib/manage/` | Le point d'entrée shell `devzone` et ses scripts restants |
| `charts/` | Les charts Helm : `devzone-workspace`, `devzone-argocd`, `devzone-gitlab`, `devzone-postgres`, `devzone-mysql` |
| `package.json` | Le paquet npm (`bin/`, `lib/manage/devzone`, `charts/`) |

## Prérequis

- Go 1.27 (la version est celle du workflow `go.yml`).
- Helm et kubectl pour les essais sur cluster, pas pour les tests unitaires.

## Tester

```sh
go vet ./lib/cmd/... ./lib/internal/...
gofmt -l lib/cmd lib/internal        # doit ne rien afficher
go test ./lib/cmd/... ./lib/internal/... -count=1
go run ./lib/cmd/devzone-checks layout   # aucun fichier Go de plus de 250 lignes
```

Le workflow `.github/workflows/go.yml` fait ces contrôles, plus un build croisé
(linux, darwin, windows ; amd64, arm64) et les tests de la couche Windows.

## Règles du code

- Code et commentaires en anglais ; la documentation est en français.
- 250 lignes au plus par fichier Go (contrôlé par `devzone-checks layout`).
- Un fichier, une responsabilité : les commandes restent fines, la logique vit dans `lib/internal/`.

## Ce qui reste dans le dépôt `devzone`

Le paquet npm est construit depuis ce dossier, mais deux éléments viennent encore de la racine
de `devzone` et ne sont pas encore dans ce dépôt :

- le `.devcontainer/Dockerfile` qui fixe la version de Go lue par `devzone-build` ;
- le job `package` (construction et contrôle du paquet npm), qui reste dans `devzone`.

Tant que ces deux points ne sont pas autonomes, `devzone-build` ne tourne que dans le dépôt `devzone`.

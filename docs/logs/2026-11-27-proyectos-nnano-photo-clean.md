# 2026-11-27 · Proyectos: nnano y photo-clean con web + repo

## Objetivo

- Añadir `nnano` y `Photo Clean` a la sección Proyectos.
- Dar acceso dual: página publicada y repositorio.

## Cambios

- `components/projects/projects.go`
  - `Project` incorpora `Repo` (`json:"repo"`).
- `components/projects/projects.json`
  - Nuevos: `nnano` → web `https://nestorpons.github.io/neo-nano/` · repo `https://github.com/nestorPons/neo-nano`.
  - Nuevos: `photo-clean` → web `https://photo-clean.nestorpons.com` · repo `https://github.com/nestorPons/photo-clean`.
  - `Plugin kimai` y `Tpv Online`: `url` → `repo` (solo tenían repositorio).
- `components/projects/projects.html`
  - Card reestructurada: cabecera + descripción dentro de `.card-anchor`, y fila `.links` con «Página» y/o «Repositorio».
  - Etiquetas con `data-i18n` para el traductor.
  - `.link` pierde `margin-bottom`; el espaciado pasa a `.links`.
- `public_html/assets/images/nnano.svg`, `photo-clean.svg`
  - Favicons de cada proyecto copiados como logo de la card.

## Verificación

- `python3 -m json.tool` → JSON válido.
- `go vet ./...` + `go build ./...` OK.
- `curl /api/components/projects`: 200, ambas cards con 2 enlaces; `/` y ambos logos 200.

## Archivos modificados

- `components/projects/projects.go`
- `components/projects/projects.json`
- `components/projects/projects.html`
- `public_html/assets/images/nnano.svg` (nuevo)
- `public_html/assets/images/photo-clean.svg` (nuevo)
- `docs/logs/2026-11-27-proyectos-nnano-photo-clean.md`
- `docs/CHANGELOG.md`

## Deploy

- Commit `42f4157` en `main` + push a `origin`; el workflow `Deploy a producción` (rsync + `docker compose up -d --build`) terminó en `success` (run `45972416174`).
- Verificado y reforzado a mano: rsync sin borrados (`--delete` dry-run limpio) a
  `vps-hostinger:/root/projects/nestorgo.com/` + `docker compose up -d --build`.
- Contenedor `nestorgo-landing` recreado (`nestorgocom-nestorgo-landing:latest`), `Up`.
- Comprobado en `https://nestorpons.com`: `/` 200, `/api/components/projects` 200 con 10 cards,
  enlaces «Página»/«Repositorio» de `nnano` y `photo-clean`, ambos logos 200.

## Notas

- `~/Proyectos/nestorpons.com/.vscode/sftp.json` apunta a `projects/nestorgo.com`, pero en el VPS ese
  directorio es la landing antigua de `nestorpons.site` (`nestorpons-old-landing`). El proyecto Go de
  `nestorpons.com` vive en `/root/projects/nestorgo.com`. Conviene corregir `remotePath` cuando se toque el SFTP.

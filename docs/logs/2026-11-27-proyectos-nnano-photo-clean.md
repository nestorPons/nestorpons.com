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

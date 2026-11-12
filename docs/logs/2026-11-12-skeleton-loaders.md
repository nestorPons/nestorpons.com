# 2026-11-12 · Skeleton loaders y carga inmediata

## Objetivo

- Evitar secciones vacías durante la carga de fragmentos HTMX.
- Eliminar la carga diferida (`intersect once`) de las secciones.

## Cambios

- `public_html/index.html`
  - `chat`: placeholder de texto → skeleton de chat.
  - `projects`: `hx-trigger="intersect once"` → `load`; skeleton de 3 cards.
  - `skills`: `hx-trigger="intersect once"` → `load`; skeleton de rueda.
  - `experience`: `hx-trigger="intersect once"` → `load`; skeleton de timeline.
  - `contact`: contenedor vacío → skeleton de formulario.
  - Añadido `role="status"` + `.sr-only` con texto de carga traducible.

- `public_html/assets/css/styles.css`
  - Eliminado `.loading-placeholder`.
  - Añadido `.skeleton` con shimmer, `.sr-only` y clases `sk-*`.
  - Skeletons responsive (timeline móvil) y `prefers-reduced-motion`.

## Verificación

- `grep`: sin `intersect once` ni `loading-placeholder`.
- HTML parseado sin etiquetas desbalanceadas.
- Capturas headless en desktop de chat, proyectos, skills, experiencia y contacto.
- `go test ./...`: fallo preexistente en `components/chat/chat_test.go` (`TestBuildPromptVars`), ajeno a estos cambios.

## Deploy

- VPS `93.127.203.142` (`/root/projects/nestorgo.com`).
- Subidos: `public_html/index.html` y `public_html/assets/css/styles.css`.
- Aplicado en caliente: `public_html` es bind-mount del contenedor `nestorgo-landing`; sin rebuild ni restart.
- Verificado en `https://nestorpons.com`: 80 referencias `skeleton`, 6 `hx-trigger="load"`, CSS 200.
- Commit `f3ee761` en `main` + push a `origin`.

## Archivos modificados

- `public_html/index.html`
- `public_html/assets/css/styles.css`
- `docs/logs/2026-11-12-skeleton-loaders.md`

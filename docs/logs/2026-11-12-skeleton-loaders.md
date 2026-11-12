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

## Archivos modificados

- `public_html/index.html`
- `public_html/assets/css/styles.css`
- `docs/logs/2026-11-12-skeleton-loaders.md`

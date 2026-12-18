# 2026-12-18 · Barra de navegación compartida en el blog

## Objetivo

- El blog (`/blog/`, entradas y 404) debe mostrar la misma barra de navegación que la home.

## Cambios

- `components/blog/layout.html`
  - Cabecera igual a `components/header/header.html`: logo como `div` y enlaces Perfil, Integración, Proyectos, Experiencia, Blog (activo), Tecnologías, Asistente y Contacto.
  - Enlaces de sección apuntan a `/#...` para volver a la home desde el blog.
  - Añadido el selector de idioma (`#lang-switch`) y el script `/api/components/header/translator.js`.
- `components/blog/blog_test.go`
  - Nuevo test `TestBlogKeepsSiteNavigation` que verifica los enlaces, el logo y el selector de idioma en `/blog/`.

## Verificación

- `go test ./...` OK.
- `go vet ./...` OK.
- Servidor local (`PORT=8099`): `/blog/` 200, `/blog/<slug>/` 200, `/api/components/header` 200; la cabecera del blog contiene los 8 enlaces, el logo y el selector de idioma.

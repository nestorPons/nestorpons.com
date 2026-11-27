# Changelog

## 2026-11-27

- **Proyectos** (`components/projects/*`):
  - Añadidos `nnano` (web `https://nestorpons.github.io/neo-nano/`, repo `https://github.com/nestorPons/neo-nano`) y `Photo Clean` (web `https://photo-clean.nestorpons.com`, repo `https://github.com/nestorPons/photo-clean`).
  - Nueva clave `repo` en el modelo; cada card muestra enlaces «Página» y/o «Repositorio».
  - `Plugin kimai` y `Tpv Online` pasan de `url` a `repo` (solo tenían repositorio).
  - Logos locales: `public_html/assets/images/nnano.svg` y `photo-clean.svg`.
- **Verificación**: JSON válido, `go build ./...` OK, `/api/components/projects` 200 con los dos enlaces.

## 2026-11-02

- **Proyectos** (`components/projects/projects.json`):
  - Añadido `Klowna` como primer proyecto → `https://klowna.com` · Go, MariaDB, Docker, HTMX, SaaS · logo `public_html/assets/images/klowna.svg`.
  - Sustituido `AIBOT · Radar Workana` por `AIBOT` → `https://aibotia.com` · Go, WhatsApp API, OpenAI, PostgreSQL, Docker · logo `public_html/assets/images/aibotia.webp`.
  - Eliminado el proyecto de Workana.
- **Verificación**: JSON válido; `curl /api/components/projects` devuelve ambas tarjetas. `go test ./...` mantiene el fallo previo de `components/chat` (`TestBuildPromptVars`, ajeno a este cambio).
- **Despliegue**: commit en `main` → GitHub Actions `deploy.yml` (rsync + `docker compose up -d --build`).

# Changelog

## 2026-11-02

- **Proyectos** (`components/projects/projects.json`):
  - Añadido `Klowna` como primer proyecto → `https://klowna.com` · Go, MariaDB, Docker, HTMX, SaaS · logo `public_html/assets/images/klowna.svg`.
  - Sustituido `AIBOT · Radar Workana` por `AIBOT` → `https://aibotia.com` · Go, WhatsApp API, OpenAI, PostgreSQL, Docker · logo `public_html/assets/images/aibotia.webp`.
  - Eliminado el proyecto de Workana.
- **Verificación**: JSON válido; `curl /api/components/projects` devuelve ambas tarjetas. `go test ./...` mantiene el fallo previo de `components/chat` (`TestBuildPromptVars`, ajeno a este cambio).
- **Despliegue**: commit en `main` → GitHub Actions `deploy.yml` (rsync + `docker compose up -d --build`).

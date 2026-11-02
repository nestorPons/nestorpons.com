# Changelog

## 2026-11-02

- **Proyectos**: añadido `Klowna` (`components/projects/projects.json`) como primer proyecto.
  - URL: `https://klowna.com`
  - Tecnologías: Go, MariaDB, Docker, HTMX, SaaS
  - Logo: `public_html/assets/images/klowna.svg` (favicon de Klowna, servido local)
- **Verificación**: `curl /api/components/projects` devuelve la tarjeta; JSON válido; `go test ./...` mantiene el fallo previo de `components/chat` (`TestBuildPromptVars`, ajeno a este cambio).
- **Despliegue**: commit en `main` → GitHub Actions `deploy.yml` (rsync + `docker compose up -d --build`).

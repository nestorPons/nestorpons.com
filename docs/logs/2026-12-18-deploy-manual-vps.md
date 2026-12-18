# 2026-12-18 · Deploy manual al VPS y retirada de GitHub Actions

## Cambios

- `components/blog/layout.html` y `components/blog/blog_test.go`: barra de navegación del blog igual a la del sitio.
- Eliminado `.github/workflows/deploy.yml` (sin GitHub Actions en el repo).
- `README.md`: sección Deploy actualizada al procedimiento manual por rsync + Docker Compose.

## Deploy

- Subida directa por rsync a `vps-hostinger:/root/projects/nestorgo.com` (excluye `.git/`, `.env*`, `docker-compose.yml`, `*.md` salvo `components/blog/posts/`).
- Servidor: `docker compose up -d --build` en `/root/projects/nestorgo.com`.
- Commit y push a `main`.

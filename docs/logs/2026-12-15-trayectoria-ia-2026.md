# 2026-12-15 · Trayectoria: separar Full Stack (2022-2025) de Integración de IA (2026-)

## Problema

- La trayectoria ponía «Integración de IA en empresas · Full Stack» con periodo `2022 - Presente`, pero la integración de IA en empresas empieza en 2026; de 2022 a 2025 era desarrollo Full Stack.

## Cambios

- `components/experience/experience.json`
  - Nueva entrada `job` «Integración de IA en empresas» · `2026 - Presente` (procesos con IA: nóminas, facturas, gestión, almacén, atención; APIs, automatización y despliegue).
  - Nueva entrada `job` «Full Stack Developer» · `2022 - 2025` (aplicaciones web y APIs, automatización, migraciones Odoo 16 → 18).
  - Eliminada la entrada unificada antigua.
- `components/chat/prompt.md`
  - Perfil: freelance desde 2022 y centrado en integración de IA en empresas desde 2026.
  - Experiencia: dos viñetas (`2026 – actualidad` IA; `2022 – 2025` full stack).
- `docs/CHANGELOG.md` (entrada 2026-12-15).

## Verificación

- `python3 -m json.tool components/experience/experience.json` OK.
- `go test ./...` OK (incluido `components/chat`).
- `GET /api/components/experience` 200 con las dos entradas y sus periodos.
- Chromium headless 1440×900, sección Experiencia: primer ítem `2026 - Presente · Integración de IA en empresas`, segundo `2022 - 2025 · Full Stack Developer`; panel 1268/900 px (scrollea con rueda/teclado, barra del documento para secciones).

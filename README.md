# nestorgo.com — Portfolio Néstor Pons

Landing + portfolio personal. Backend mínimo en Go que sirve estático y expone componentes HTML vía htmx.

- URL: https://nestorpons.com
- Stack: Go 1.22 · htmx · CSS propio · Docker + Traefik

## Estructura

- `main.go` — estático (`SERVE_DIR`) + registro `/api/components/*`
- `components/` — `registry.go` + 1 carpeta por componente (`*.go` + `*.json` + `*.html`)
  - `skills` / `projects` / `experience` — leen `*.json`, renderizan `*.html`
  - `contact` — `GET` sirve `form.html`, `POST` exige checkbox privacidad + Turnstile y envía por SMTP; `form.html` registra la herramienta WebMCP `fill_contact_form` (imperative `document.modelContext.registerTool`) para que agentes rellenen nombre/email/mensaje y lleven el foco al formulario sin tocar privacidad ni Turnstile
  - `header` — `GET` sirve el header (logo + menú + selector idioma) y `GET /api/components/header/translator.js` sirve su JS de traducción; `main.js` usa delegación al inyectarse por HTMX
  - `chat` — `GET` sirve la UI; `POST /api/components/chat` responde JSON `{reply, response_id}`; `POST /api/components/chat/stream` reenvía SSE `data: {"delta"}` … `{"done", "response_id"}`. Proxy a OpenAI Responses API; el prompt vive en `components/chat/prompt.md` y se envía como `instructions` (los prompts guardados del dashboard ya no existen en la API). La key nunca sale al frontend
  - `blog` — `GET /blog/` (índice con filtro `?categoria=`), `GET /blog/<slug>/` (entrada) y `GET /blog/feed` (RSS 2.0). Las entradas son Markdown en `components/blog/posts/*.md` con front matter (`title`, `date`, `category`, `tags`, `excerpt`, `draft`); el HTML se renderiza en Go sin dependencias externas
  - Diagnóstico: `GET /api/components/chat/status?message=hola&lang=es` muestra la config efectiva y el JSON exacto enviado a OpenAI (sin secretos)
- `public_html/` — `index.html`, `privacidad.html` + `assets/` (`js/deck.js`, `js/main.js`, `js/tour.js`, `css/styles.css`, `images/`, `cv.pdf`)
- Deck (`assets/js/deck.js`) — las secciones son pantallas que se funden al scrollear (`#deck-track` da la altura de scroll y `#deck-stage` queda fijo). Por debajo de `901px` de ancho o `560px` de alto vuelven a apilarse en flujo normal; sin JS también.
- `Dockerfile` — multi-stage `golang:1.22-alpine` → `alpine:3.19`
- `docker-compose.yml` — servicio + labels Traefik

## Requisitos

- Go 1.22+ (solo dev local)
- Docker + Compose (deploy)
- Red externa `traefik-net`

## Uso local

```bash
go run .                          # PORT=8080 SERVE_DIR=./public_html go run .
```

- Web: http://localhost:80 (o `PORT` definido)
- Componentes: `GET /api/components/{skills,projects,experience,contact,chat}` + `POST /api/components/chat{,/stream}`

## Uso con Docker

```bash
docker compose up -d --build
docker compose logs -f
```

- Desarrollo local (puerto 8001, sin Traefik): `docker compose -f docker-compose.dev.yml up --build` → http://localhost:8001. Fichero ignorado por git y sftp; no toca producción.

## Env vars

| Var | Uso | Defecto |
|---|---|---|
| `PORT` | puerto escucha | `80` |
| `SERVE_DIR` | raíz estática | `/var/www/html` |
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_USER` / `SMTP_PASS` / `SMTP_TO` | envío formulario contacto | — |
| `TURNSTILE_SECRET` | verificación anti-spam contacto | — |
| `RECAPTCHA_SKIP=true` | bypassea Turnstile (solo dev) | — |
| `OPENAI_API_KEY` | proxy del chat (Responses API) | — (chat desactivado sin ella) |
| `OPENAI_MODEL` | modelo del asistente | `gpt-5.4-mini` |

## Añadir componente

1. Crear `components/<nombre>/` con handler `Handler(w, r)`.
2. Registrar en `components/registry.go`: `"nombre": nombre.Handler`.
3. Consumir desde HTML: `hx-get="/api/components/<nombre>"`.

## Blog

- URL: `/blog/` · entradas: `/blog/<slug>/` · RSS: `/blog/feed`.
- Añadir una entrada: crear `components/blog/posts/<slug>.md` con front matter:

```md
---
title: Título de la entrada
date: 2026-12-17
category: IA
tags: IA, procesos, pymes
excerpt: Resumen corto para el listado y la meta descripción.
---

Texto en Markdown: ## secciones, listas, **negrita**, `código`, citas y bloques ```.
```

- `draft: true` la oculta. El slug sale del nombre del archivo; la fecha ordena el listado.
- Markdown soportado: títulos (`##`/`###`), párrafos, listas, citas, código, enlaces, imágenes, negrita, cursiva y separadores.
- Plantillas en `components/blog/layout.html`, `index.html`, `post.html` y `notfound.html`.

## Deploy

- Traefik: host `nestorpons.com`, entrypoints `web,websecure`, `certresolver=myresolver`.
- Volúmenes: `./public_html:/var/www/html` y `./components:/app/components`.
- Deploy manual directo por rsync al VPS (`/root/projects/nestorgo.com`) excluyendo `.git/`, `.env*`, `docker-compose.yml`, `*.md` salvo `components/blog/posts/`; después `docker compose up -d --build` en el servidor.
- Sin GitHub Actions en el repositorio.

## Seguridad

- Secretos (`SMTP_*`, `TURNSTILE_SECRET`) solo en `.env` local (ignorado); el repo lleva `.env.example`.
- Nunca commitear `.env`.

# Changelog

## 2026-12-17

- **Blog** (`components/blog/*`, `main.go`, `components/header/header.html`, `public_html/index.html`, `public_html/assets/css/styles.css`): nuevo blog en `/blog/` con entradas Markdown en `components/blog/posts/`, índice con filtro por categoría, páginas de entrada, RSS en `/blog/feed` y 404. Plantillas propias con el diseño del sitio; enlace «Blog» en el menú y pie de la home. Workflow de deploy actualizado para incluir `components/blog/posts/*.md`. Log: `docs/logs/2026-12-17-blog.md`.
- **Deck** (`public_html/assets/js/deck.js`): umbral de alto para activar el deck de `660px` a `560px`, para que funcione en ventanas de portátil (1366×768 sin pantalla completa → viewport ~625px). Log: `docs/logs/2026-12-17-umbral-deck.md`.
- **Deploy** (`public_html/index.html`, `privacidad.html`, `condiciones.html`): assets (CSS, JS, traductor) con `?v=20261217` para saltar la caché de Cloudflare que servía versiones de noviembre. Log: `docs/logs/2026-12-17-deploy-produccion.md`.

## 2026-12-15

- **Contacto** (`components/chat/prompt.md`): añadido LinkedIn a la información del asistente; el icono ya existía en el hero. También añadido al perfil/identidad de la base de conocimiento (`profile/identidad`, `profile/identidad-y-posicionamiento`, `profile/perfil-profesional-nestor-pons`). Log: `docs/logs/2026-12-15-linkedin-pagina-y-conocimiento.md`.
- **Deck** (`public_html/assets/js/deck.js`): la barra única recorre ahora también el contenido largo de cada sección, no solo el cambio entre secciones; el progreso de la barra sincroniza el scroll interno del panel activo. Log: `docs/logs/2026-12-15-scrollbar-contenido-deck.md`.
- **Chat** (`components/chat/*`): OpenAI ha retirado los prompts guardados (`saved_prompts_deprecated`); el texto pasa a `components/chat/prompt.md` embebido y se envía como `instructions`, con `model` explícito (`OPENAI_MODEL`, defecto `gpt-5.4-mini`). Prompt nuevo construido desde el perfil/CV y los datos de la web. Fuera `OPENAI_PROMPT_ID`, `OPENAI_PROMPT_VERSION`, `OPENAI_PROMPT_VARIABLES` y `OPENAI_LANG_VAR`. Tests actualizados. Log: `docs/logs/2026-12-15-chat-prompt-migracion.md`.
- **Deck** (`public_html/assets/css/styles.css`): la barra del documento vuelve a verse en deck (`thin`, pulgar al 20 % y acento al hover) para poder cambiar de sección arrastrándola; la barra interna de `.deck-panel` se oculta y su scroll sigue por rueda/teclado/táctil. Log: `docs/logs/2026-12-15-scrollbar-deck.md`.
- **Trayectoria** (`components/experience/experience.json`, `components/chat/prompt.md`): se separa «Full Stack Developer» (`2022 - 2025`) de «Integración de IA en empresas» (`2026 - Presente`); antes una única entrada atribuía la IA a todo el periodo desde 2022. Log: `docs/logs/2026-12-15-trayectoria-ia-2026.md`.

## 2026-12-14

- **Deck** (`public_html/assets/js/deck.js`, nuevo):
  - Las secciones dejan de apilarse: `#deck-track` da la altura de scroll y `#deck-stage` queda fijo; al scrollear una sección sale con fundido y entra la siguiente sin desplazamiento vertical.
  - Al entrar en una sección su scroll interno vuelve a 0.
  - Una sola barra de scroll: se oculta la del documento y queda la de la sección que desborda; la rueda scrollea el contenido y al llegar al final pasa a la siguiente sección.
  - Menú y `#hash` mueven el deck; sin rail lateral; por debajo de 901×660 px vuelve a apilarse (también sin JS).
  - El tour apila las secciones temporalmente (`html.tour-open`) y restaura scroll y deck al cerrar.
- **Footer**: pasa a ser la última sección del deck (`#footer`, colofón con CTA y WhatsApp); ya no hay barra fija.
- **Posicionamiento**: la web pasa a *integración de IA en empresas*. Nueva sección `#integracion` (facturas, nóminas, gestión, almacén, atención + método en 4 pasos), hero y microcopy reescritos.
- **Experiencia** (`components/experience/*`): timeline compacta de una columna y cursos en rejilla; descripción del puesto actual centrada en integración de IA. Eliminada la entrada duplicada “Detective Privado”.
- **Skills** (`components/skills/*`): grupo “IA en procesos” al frente (extracción, RAG, agentes, integración, evaluación); rueda más grande en deck y núcleo compacto para que no se corte ningún grupo (textos de apoyo acortados).
- **Hero**: ficha con foco “Pymes y autónomos”.
- **CSS**: nuevo bloque deck/colofón/modo tour; scrollbar del documento oculta en deck; menú con subrayado y estado activo; eliminado `.timeline-item` (usaba `border-left` de color) y el `border-left` del idioma activo.
- **Verificación**: `go build`/`go vet` OK; JSON válido; navegación, fundido, rueda y tour probados en headless a 1440×900, 1024×768 y 430×900. Log: `docs/logs/2026-12-14-deck-fade-integracion-ia.md`.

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

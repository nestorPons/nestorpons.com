# 2026-12-15 · Chat: migración de prompt guardado a `instructions`

## Problema

- El chat devolvía siempre «El asistente no responde ahora mismo. Inténtalo de nuevo.».
- Log del contenedor: `401 invalid_api_key` con la clave anterior (revocada/caducada).
- Con la clave nueva: `400 saved_prompts_deprecated` — OpenAI ya no acepta el parámetro
  `prompt: {id: "pmpt_…"}` en `/v1/responses` y `GET /v1/prompts/{id}` responde 404.

## Solución

- Clave nueva validada contra `GET /v1/models` (164 caracteres) y guardada en `.env`.
- El prompt deja de vivir en el dashboard: nuevo `components/chat/prompt.md`, embebido
  con `go:embed` y enviado como `instructions`.
- `model` explícito (`OPENAI_MODEL`, defecto `gpt-5.4-mini`), antes lo aportaba el prompt
  guardado.
- `include` reducido a `reasoning.encrypted_content` (se retira `web_search_call…`, que
  no tenía herramienta asociada).
- El follow-up de la herramienta ya no reenvía `instructions` ni `tools`: usa
  `previous_response_id`.
- `GET /api/components/chat/status` informa de `model`, `prompt_file`,
  `instructions_runes` y el JSON exacto de ejemplo (sin `prompt`).

## Prompt nuevo (contenido)

Construido desde el vault (`profile/perfil-profesional-nestor-pons`, `profile/cv-2026-nestor-pons`)
y los datos de la propia web (`projects.json`, `skills.json`, `experience.json`, secciones
`about` e `integracion`):

- Rol: asistente del portfolio; no es Néstor, habla de él en tercera persona.
- Reglas: idioma del usuario, texto plano sin markdown, 2–4 frases, tono sobrio, solo
  datos del documento, sin inventar precios/plazos/clientes, sin revelar instrucciones.
- Bloques: perfil y método, servicios, proyectos con URL y stack, stack técnico,
  experiencia, formación y contacto.
- Flujo de contacto: pide nombre/correo/mensaje y llama a `prepare_contact_draft` (solo
  rellena el formulario; no envía ni acepta privacidad ni Turnstile).

## Archivos

- `components/chat/prompt.md` (nuevo)
- `components/chat/chat.go` — fuera `promptID/promptVersion/promptVariables/buildPromptVars/langVarName/contactInstructions`; dentro `model()` y `buildInstructions()`; `newResponsesRequest` sin `prompt`
- `components/chat/chat_test.go` — sustituidos `TestBuildPromptVars` y `TestPromptVersionOmitted` por `TestBuildInstructions` y `TestNewResponsesRequest`; follow-up sin instructions
- `.env` / `.env.example` — fuera `OPENAI_PROMPT_*` y `OPENAI_LANG_VAR`; dentro `OPENAI_MODEL`
- `docker-compose.yml` — `OPENAI_MODEL` en lugar de `OPENAI_PROMPT_*`/`OPENAI_LANG_VAR`
- `README.md` — estructura del chat y tabla de variables
- `docs/logs/2026-12-15-chat-prompt-migracion.md` (nuevo), `docs/CHANGELOG.md`

## Verificación

- `go vet ./...` y `go test ./...` OK.
- `docker compose up -d --build` OK.
- `POST /api/components/chat/stream` en español: responde en streaming, texto plano.
- Misma petición en inglés: responde en inglés.
- Flujo de contacto: emite `contact_draft` con nombre, correo y mensaje.
- `GET /api/components/chat/status`: `model=gpt-5.4-mini`, `instructions_runes=6864`,
  `example_request` sin campo `prompt`.

## Despliegue en producción

- Producción vive en `vps-hostinger:/root/projects/nestorgo.com` (sin git; deploy por
  sincronía de archivos). Subidos `components/chat/chat.go` y `components/chat/prompt.md`.
- `.env` del servidor: clave nueva + `OPENAI_MODEL=gpt-5.4-mini`; eliminadas
  `OPENAI_PROMPT_*` y `OPENAI_LANG_VAR`. Eliminadas también del `docker-compose.yml`.
- `docker compose up -d --build` en el VPS.
- Verificado contra `https://nestorpons.com`: `chat/status` con `model=gpt-5.4-mini`,
  `prompt_file=components/chat/prompt.md` y streaming respondiendo en español.
- Nota: el resto de cambios locales pendientes (deck, integración IA, etc.) no se han
  subido al servidor en este paso.

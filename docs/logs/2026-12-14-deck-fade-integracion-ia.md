# 2026-12-14 · Deck con fundido + nueva etapa: integración de IA

## Objetivo

- Las secciones dejan de ir una debajo de otra: al scrollear se funden (fade out → fade in) sin desplazarse hacia abajo.
- Reposicionar la web: de “Full Stack Developer” a **integración de IA en empresas** (nóminas, facturas, gestión, almacén, atención al cliente).

## Estructura

- `#deck` → `.deck-track` (da la altura de scroll: `n × 100vh`) + `.deck-stage` (fijo, `inset: 0`).
- `<main>` agrupa las secciones; el `footer` es el último `.deck-panel` (colofón), dentro del escenario y fuera de `main`.
- Cada `<section class="deck-panel">` llena el escenario; `.deck-inner` centra con `margin-block: auto` (no recorta si desborda).
- Sin rail lateral: la única orientación es el enlace activo del menú.

## Comportamiento

| Caso | Qué pasa |
|---|---|
| `≥901px` ancho y `≥660px` alto | Deck activo (`html.deck-on`) |
| Menos que eso | Secciones apiladas en flujo normal (`deck.js` no hace nada) |
| Sin JS | Apiladas, porque `.deck-on` la añade el JS |
| Tour abierto | `html.tour-open` apila las secciones para poder anotarlas; al cerrar se restauran scroll y deck |
| `prefers-reduced-motion` | Sin transición de fundido |

- **Una sola barra de scroll**: en deck se oculta la del documento (`html.deck-on:not(.tour-open)`); solo se ve la de la sección que desborda. Al salir del tour vuelve la del documento.
- Fundido: la sección actual sale (0,3 s) y la siguiente entra (0,5 s con 0,18 s de espera). No hay cruce a medias, así que no se solapan dos textos.
- Al entrar en una sección, **su scroll interno vuelve a 0** (también al volver a una sección ya visitada y al pulsar un enlace del menú).
- Cambio de sección por scroll (`Math.round` de la posición en la pista), por menú o por `#hash` de la URL.
- La rueda scrollea primero el contenido de la sección; al llegar al final encadena y pasa a la siguiente (y al principio para volver atrás).
- El colofón cierra el deck: reclamo, CTA a `#contact` y WhatsApp, y la línea legal/técnica.

## Cambios

- `public_html/index.html`
  - Secciones reordenadas: about → integración → proyectos → experiencia → stack → asistente → contacto → footer.
  - Nuevo bloque `#integracion`: 5 procesos (facturas/contabilidad 7, nóminas/personas 5, gestión 4, almacén 4, atención 4) + método en 4 pasos + nota.
  - Hero: nuevo titular, dos párrafos y ficha `<dl>` (sistemas desde 2010 · especialización IA/Big Data · foco pymes y autónomos).
  - El footer pasa a ser la última sección del deck (`#footer`), con CTA a `#contact`, WhatsApp y línea legal/técnica; se elimina la barra fija.
  - Eliminado el rail lateral de puntos (`#deck-rail`).
- `public_html/assets/js/deck.js` (nuevo) — pista, fundido, anclas, hash, resize, reinicio del scroll interno al entrar y pausa durante el tour.
- `public_html/assets/js/main.js` — anclas delegadas (ceden el paso al deck) y guardas del header.
- `public_html/assets/js/tour.js` — `enterDocumentMode()/exitDocumentMode()`: apila secciones, guarda y restaura el scroll; nueva nota “IA en la operación diaria”.
- `public_html/assets/css/styles.css`
  - Bloque deck + colofón + modo tour; scrollbar del documento oculta en deck.
  - Estilos de `.hero-facts`, `.offer-grid`, `.offer-card`, `.method`, `.offer-note`, `.footer-panel`.
  - Rueda de skills en deck: `min(58vh, 540px)` para que quepa sin recortar los 4 grupos.
  - Menú: 7 enlaces, subrayado que se dibuja y estado activo.
  - Eliminadas `.timeline`/`.timeline-item` (código muerto y `border-left` de color, prohibido por AGENTS).
  - `.lang-btn.active`: `border-left` → fondo + `box-shadow` interior.
- `components/skills/skills.html` — núcleo más grande (`inset: 11%`), panel con `overflow: hidden` y textos compactos para que los 5 ítems quepan.
- `components/skills/skills.json` — grupos reordenados (“IA en procesos” al frente) y textos de apoyo acortados.
- `components/experience/experience.html` — de timeline alterna a lista compacta (periodo + cuerpo) y cursos en rejilla de 3 columnas.
- `components/experience/experience.json` — nueva descripción del puesto actual centrada en integración de IA; eliminada la entrada “Detective Privado” (describía la especialización en IA: era un duplicado).
- `components/header/header.html` — menú en el orden nuevo (7 enlaces).
- `components/chat/chat.html`, `components/contact/form.html` — títulos y microcopy orientados a “qué proceso automatizar”.
- `README.md` — stack real (CSS propio) y nota del deck.

## Verificación

- `go build ./...`, `go vet ./...` OK. `python3 -m json.tool` OK en `skills.json` y `experience.json`.
- Navegador headless (Chromium + CDP) a 1440×900, 1024×768 y 430×900:
  - `deck-on` a 1440/1024; apilado a 430.
  - Fundido medido: saliente 1→0 en ~0,3 s; entrante arranca a los 0,18 s y llega a 1 en ~0,5 s.
  - Rueda dentro de Proyectos: al llegar al final encadena y avanza a Experiencia.
  - Tour: 11 notas, documento apilado; al cerrar, scroll y sección restaurados.
  - Resize 1440 → 800 → 1440: el deck se apaga y vuelve, aterrizando en la misma sección.
  - Scroll interno: se deja Proyectos a 500px, se sale a Experiencia y se vuelve → 0.
  - Colofón: 8 paneles, `#footer` activo al final y el CTA lleva a `#contact`.
  - Skills: rueda 522px y núcleo 405px a 1440×900; 445/345 a 1024×768; `scrollHeight == clientHeight` en los 4 grupos (ninguno se corta).
  - Barra de scroll: el documento queda con `scrollbar-width: none` en deck; la única visible es la de la sección que desborda.
- Alturas: about 905/900 px, integración 900/900, proyectos 1580/900, experiencia 1235/900, stack/chat/contacto/colofón caben.

## Pendiente / decisiones

- Regla de radios ≤6px (AGENTS): aplicada a los bloques nuevos (tarjetas de integración, chips, footer). El resto de componentes (cards de proyectos 20px, chat 18px, CTA pill) sigue como estaba para no cambiar la identidad visual; falta una pasada global si se quiere.
- El prompt del asistente vive en el dashboard de OpenAI (`OPENAI_PROMPT_ID`): su texto no se ha tocado y puede seguir respondiendo con el perfil antiguo.
- Precios del método no publicados: el plan interno los define, la web solo describe alcance y plazos.

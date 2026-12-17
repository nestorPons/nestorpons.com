# 2026-12-15 · Barra de scroll visible en el deck

## Problema

- En modo deck la barra del documento estaba oculta (`scrollbar-width: none`), así que la única forma de cambiar de sección era la rueda/teclado. No se podía arrastrar la barra.

## Solución

- La barra del documento vuelve a mostrarse en deck: su recorrido **es** el del deck (`scrollY / (track − viewport)` → índice de sección), así que arrastrarla cambia de sección igual que la rueda.
- Se oculta la barra interna de `.deck-panel`: el scroll de una sección larga sigue funcionando con rueda, teclado y táctil, pero no hay dos raíles pegados al borde derecho.
- Barra afinada al tema oscuro: `thin`, raíl transparente, pulgar blanco al 20 % y verde acento al pasar el ratón.

## Comportamiento

| Caso | Qué pasa |
|---|---|
| Deck activo (`≥901×660`) | Una sola barra, la del documento; arrastrarla recorre secciones |
| Sección larga (proyectos, experiencia) | La barra mueve secciones; el contenido se desplaza con rueda/teclado |
| Tour abierto | Vuelve la barra normal del documento con las secciones apiladas |
| Móvil / viewport bajo | Sin deck: barra del documento normal (`scrollbar-width: auto`) |

## Archivos

- `public_html/assets/css/styles.css`
  - `html.deck-on:not(.tour-open)`: de `scrollbar-width: none` a `thin` + `scrollbar-color`; `::-webkit-scrollbar` de 10 px con raíl transparente y pulgar redondeado (hover acento).
  - `html.deck-on .deck-panel`: eliminados `scrollbar-width`/`scrollbar-color`; la barra propia se anula con `html.deck-on:not(.tour-open) .deck-panel` (`scrollbar-width: none`, `::-webkit-scrollbar` 0).
- `docs/logs/2026-12-15-scrollbar-deck.md` (nuevo), `docs/CHANGELOG.md`.

## Verificación

- `go build ./...` OK.
- Chromium headless (`--headless=new`, CDP) a 1440×900:
  - `deck-on` activo, `innerWidth − clientWidth = 10 px` → barra visible; `getComputedStyle(html).scrollbarWidth = "thin"`.
  - Salto con la barra al 57 % de la pista → `#skills` activo (índice 4 de 8) y `hash` actualizado.
  - Proyectos: `scrollHeight 1632 / clientHeight 900`, `scrollTop` programático funciona → el scroll interno sigue vivo sin barra.
  - `.deck-inner` acaba en 1430 px = `clientWidth`: el contenido no queda bajo la barra.
  - Captura 1440×900 en Proyectos: una sola barra, en el borde derecho.
  - A 430×900: `deck-on` apagado y barra normal (`auto`).

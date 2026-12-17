# 2026-12-15 · Scroll de contenido en la barra del deck

## Cambio

- La barra única del documento representa cada sección y toda su altura de contenido.
- Al arrastrarla, el panel activo sincroniza su scroll interno; las secciones cortas siguen ocupando un tramo de viewport.
- Los enlaces del menú aterrizan al inicio de su sección. Si se desactiva el deck, se conserva la posición de contenido.

## Archivos

- `public_html/assets/js/deck.js`
- `public_html/assets/css/styles.css`
- `docs/CHANGELOG.md`
- `docs/logs/2026-12-15-scrollbar-contenido-deck.md`

## Verificación

- `go test ./...` OK.
- `node --check public_html/assets/js/deck.js` OK.

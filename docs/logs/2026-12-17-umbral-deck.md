# 2026-12-17 · Umbral de alto del deck

## Problema

- En una ventana de Chromium 1366×715 (pantalla 1366×768 con panel superior, sin pantalla completa) el viewport útil queda en ~625 px de alto.
- `deck.js` exigía `min-height: 660px`, así que el deck no se activaba y las secciones volvían a apilarse en flujo normal (sin fundido).

## Solución

- `public_html/assets/js/deck.js`: umbral `min-height` de `660px` a `560px`. El ancho mínimo sigue en `901px`.
- `README.md`: nota del umbral actualizada.

## Verificación

- `node --check public_html/assets/js/deck.js` OK.
- Headless Chromium: 1366×625, 1366×600, 1366×560, 1024×600 y 1024×560 activan `deck-on` y `deck-ready`; 900×700 (ancho) y 1366×559 (alto) quedan apilados.
- A 1366×625: fundido al cambiar de sección, rueda scrollea el contenido interno y al final encadena a la siguiente sección.

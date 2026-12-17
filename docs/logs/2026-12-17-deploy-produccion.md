# 2026-12-17 · Deploy a producción + cache-busting de assets

## Cambios

- Commit `356c75a` desplegado en `main` con el deck por secciones, integración de IA y umbral de alto 560 px.
- Cloudflare servía versiones antiguas (HIT, `max-age=14400`) de `styles.css`, `main.js` y `tour.js` con fechas de noviembre.
- Añadido `?v=20261217` a CSS, JS y traductor en `index.html`, `privacidad.html` y `condiciones.html` para forzar descarga de la versión actual.

## Verificación

- GitHub Actions «Deploy a producción» completado con éxito.
- `https://nestorpons.com/` sirve el HTML con `.deck-panel` y `deck.js` con umbral 560 px.

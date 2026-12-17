# 2026-12-15 · Menos espacio antes del título en chat y contacto

- **Problema:** en modo deck, las secciones centraban su bloque verticalmente (`margin-block: auto`), así que el título cambiaba de altura según el contenido (más hueco en chat/contacto). Además `#contact` conservaba `padding: 5rem` por especificidad de ID, sumando 80px extra.
- **Cambio:** en `public_html/assets/css/styles.css`, todos los hijos directos de `.deck-inner` usan `margin-block: 0` (títulos alineados bajo el header en todas las secciones) y `html.deck-on #contact { padding: 0 }`.
- **Archivos:** `public_html/assets/css/styles.css`.

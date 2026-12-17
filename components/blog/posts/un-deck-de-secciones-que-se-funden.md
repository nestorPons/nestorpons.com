---
title: Un deck de secciones que se funden, sin frameworks
date: 2026-12-15
category: Web
tags: Go, HTMX, CSS, accesibilidad
excerpt: Cómo convertí esta web en una pista de scroll que funde secciones sin moverlas, con Go y HTMX detrás y sin añadir dependencias al frontend.
---

Esta web dejó de apilar secciones una debajo de otra. Ahora hay una pista de scroll larga, un escenario fijo y un fundido entre secciones: la actual sale y la siguiente entra en el mismo sitio, sin desplazamiento vertical.

## La idea

- `#deck-track` ocupa la altura de scroll necesaria para recorrer todas las secciones y su contenido interno.
- `#deck-stage` queda fijo a pantalla completa y contiene los paneles.
- Cada panel es `position: absolute` con `opacity` y `visibility`: solo el activo es visible.
- El scroll de la ventana decide qué panel está activo y cuánto se ha recorrido su contenido.

## Detalles que importan

- **Una sola barra de scroll**: la del documento. Las secciones largas se desplazan con rueda o teclado y el panel sincroniza su posición.
- **Fundido en dos tiempos**: primero sale la sección actual y después entra la siguiente, para que no se solapen dos textos.
- **Accesibilidad**: el panel inactivo lleva `inert`, `aria-hidden` y `visibility: hidden`; con `prefers-reduced-motion` no hay transición.
- **Modo apilado**: por debajo de 901 px de ancho o 560 px de alto las secciones vuelven al flujo normal, también sin JavaScript.
- **Tour**: cuando se abre la capa de anotaciones, las secciones se apilan temporalmente y al cerrar se restaura la sección y el scroll.

## El backend

El servidor está escrito en Go y sirve los archivos estáticos. Los fragmentos de proyectos, experiencia, skills, chat y contacto se piden con HTMX y se insertan en el DOM sin recargar la página.

```go
fs := http.FileServer(http.Dir(dir))
http.Handle("/", fs)
http.HandleFunc("/blog", blog.Handler)
http.HandleFunc("/blog/", blog.Handler)
```

Sin framework de frontend, sin build step y con CSS propio. Para un proyecto personal es suficiente, y cada pieza se puede explicar en una frase.

Este blog también vive ahí: las entradas son archivos Markdown que el propio servidor en Go convierte a HTML.

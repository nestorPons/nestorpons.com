// Deck de secciones: una pista de scroll larga mueve el scroll y un escenario
// fijo funde las secciones (opacity) sin desplazarlas. Fuera del deck (móvil o
// viewport bajo) el CSS deja las secciones apiladas y esto no hace nada.
(function () {
    'use strict';

    var doc = document.documentElement;
    var stage = document.getElementById('deck-stage');
    var track = document.getElementById('deck-track');
    if (!stage || !track) return;

    var panels = Array.prototype.slice.call(stage.querySelectorAll('.deck-panel'));
    if (!panels.length) return;

    var deckQuery = window.matchMedia('(min-width: 901px) and (min-height: 560px)');
    var reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)');

    var enabled = false;
    var activeIndex = -1;
    var segmentHeights = [];
    var frame = 0;
    var resizeTimer = null;
    var readyTimer = null;
    var pendingIndex = null;

    function clamp(value, min, max) {
        return value < min ? min : value > max ? max : value;
    }

    function lastIndex() { return panels.length - 1; }

    function tourOpen() { return doc.classList.contains('tour-open'); }

    function maxScroll() {
        return segmentHeights.reduce(function (total, height) { return total + height; }, 0);
    }

    function indexToY(index) {
        var y = 0;
        for (var i = 0; i < index; i++) y += segmentHeights[i] || 0;
        return y;
    }

    function scrollState() {
        var y = clamp(window.scrollY || 0, 0, maxScroll());
        var start = 0;

        for (var i = 0; i < panels.length; i++) {
            var height = segmentHeights[i] || window.innerHeight;
            if (y < start + height || i === lastIndex()) {
                var progress = height ? clamp((y - start) / height, 0, 1) : 0;
                var panel = panels[i];
                var panelMax = Math.max(0, panel.scrollHeight - panel.clientHeight);
                return { index: i, progress: progress, scrollTop: progress * panelMax };
            }
            start += height;
        }

        return { index: 0, progress: 0, scrollTop: 0 };
    }

    function scrollToY(y, smooth) {
        var behavior = smooth && !reduceMotion.matches ? 'smooth' : 'auto';
        window.scrollTo({ top: y, behavior: behavior });
    }

    function syncMenu() {
        var id = panels[activeIndex] ? panels[activeIndex].id : '';
        document.querySelectorAll('.menu a[href^="#"]').forEach(function (link) {
            link.classList.toggle('is-active', link.getAttribute('href') === '#' + id);
        });
    }

    // Los enlaces del menú empiezan la sección desde arriba.
    function resetScroll(panel) {
        if (panel && panel.scrollTop !== 0) panel.scrollTop = 0;
    }

    function setActive(index) {
        if (index === activeIndex) return;
        activeIndex = index;

        panels.forEach(function (panel, i) {
            var on = i === index;
            panel.classList.toggle('is-active', on);
            panel.toggleAttribute('inert', !on);
            panel.setAttribute('aria-hidden', on ? 'false' : 'true');
        });

        var id = panels[index] ? panels[index].id : '';

        syncMenu();

        if (id && window.history && history.replaceState) {
            try { history.replaceState(null, '', '#' + id); } catch (err) { /* ignorar */ }
        }
    }

    function paint() {
        if (!enabled || tourOpen()) return;
        var state = scrollState();
        setActive(state.index);
        if (panels[state.index]) panels[state.index].scrollTop = state.scrollTop;
    }

    function onScroll() {
        if (frame) return;
        frame = requestAnimationFrame(function () {
            frame = 0;
            paint();
        });
    }

    function sizeTrack() {
        if (!enabled) {
            track.style.height = '0px';
            segmentHeights = [];
            return;
        }

        var viewport = window.innerHeight;
        segmentHeights = panels.map(function (panel) {
            return Math.max(viewport, panel.scrollHeight);
        });
        // Cada tramo de la barra representa una sección completa, incluida
        // la parte que antes solo se recorría con el scroll interno.
        track.style.height = maxScroll() + viewport + 'px';
    }

    function enable(startIndex) {
        if (enabled) return;
        enabled = true;
        doc.classList.add('deck-on');
        sizeTrack();
        window.addEventListener('scroll', onScroll, { passive: true });
        activeIndex = -1;

        var index = typeof startIndex === 'number'
            ? clamp(startIndex, 0, lastIndex())
            : clamp(pendingIndex !== null ? pendingIndex : initialIndex, 0, lastIndex());
        pendingIndex = null;
        scrollToY(indexToY(index), false);
        setActive(index);

        // Las transiciones se activan después del primer pintado para que al
        // cargar no se vea un fundido desde negro.
        clearTimeout(readyTimer);
        readyTimer = setTimeout(function () {
            if (enabled) doc.classList.add('deck-ready');
        }, 60);
    }

    function disable() {
        if (!enabled) return;
        var state = scrollState();
        var index = state.index;
        var innerScroll = state.scrollTop;
        enabled = false;
        pendingIndex = index;
        clearTimeout(readyTimer);
        window.removeEventListener('scroll', onScroll);
        doc.classList.remove('deck-on');
        doc.classList.remove('deck-ready');
        track.style.height = '0px';
        segmentHeights = [];

        panels.forEach(function (panel) {
            panel.classList.remove('is-active');
            panel.removeAttribute('inert');
            panel.removeAttribute('aria-hidden');
        });
        activeIndex = -1;

        // Aterriza en la misma sección, ahora dentro del flujo normal.
        var target = panels[index];
        if (target) {
            var top = target.getBoundingClientRect().top + (window.scrollY || 0) + innerScroll - 84;
            scrollToY(Math.max(0, top), false);
        } else {
            scrollToY(0, false);
        }
    }

    function goTo(selector) {
        if (!enabled) return false;
        var target = typeof selector === 'string'
            ? document.querySelector(selector)
            : selector;
        if (!target) return false;
        var index = panels.indexOf(target);
        if (index < 0) return false;
        if (index !== activeIndex) resetScroll(target);
        scrollToY(indexToY(index), true);
        return true;
    }

    function relayout() {
        if (!enabled) return;
        var state = scrollState();
        sizeTrack();
        var nextY = indexToY(state.index) + state.progress * (segmentHeights[state.index] || 0);
        scrollToY(nextY, false);
        paint();
    }

    function sync() {
        // Mientras el tour está abierto manda él: las secciones están apiladas
        // para poder anotarlas y el deck no debe recolocarse.
        if (tourOpen()) return;

        var wantsDeck = deckQuery.matches;
        if (wantsDeck && !enabled) enable();
        else if (!wantsDeck && enabled) disable();
        else if (enabled) relayout();
        else paint();
    }

    // Enlaces internos: los maneja el deck cuando está activo.
    document.addEventListener('click', function (event) {
        var link = event.target.closest ? event.target.closest('a[href^="#"]') : null;
        if (!link) return;
        var href = link.getAttribute('href') || '';
        if (href.length < 2) return;
        if (!enabled) return;
        if (goTo(href)) event.preventDefault();
    });

    window.addEventListener('resize', function () {
        clearTimeout(resizeTimer);
        resizeTimer = setTimeout(sync, 120);
    });

    if (deckQuery.addEventListener) {
        deckQuery.addEventListener('change', sync);
    } else if (deckQuery.addListener) {
        deckQuery.addListener(sync);
    }

    document.addEventListener('npdeck:sync', sync);

    // El header llega por HTMX después de arrancar: repinta el enlace activo.
    document.body.addEventListener('htmx:afterSettle', function () {
        if (enabled) {
            syncMenu();
            relayout();
        }
    });

    // Arranque: si la URL trae una sección, se entra en ella.
    var initialIndex = 0;
    if (window.location.hash) {
        panels.forEach(function (panel, i) {
            if ('#' + panel.id === window.location.hash) initialIndex = i;
        });
    }

    sync();
    if (enabled && initialIndex > 0) {
        scrollToY(indexToY(initialIndex), false);
        paint();
    }

    window.NPDeck = {
        goTo: goTo,
        refresh: relayout,
        isActive: function () { return enabled; },
        panels: panels
    };
})();

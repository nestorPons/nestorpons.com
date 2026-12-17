// ANCLAS: dentro del deck las gestiona deck.js; aquí solo el caso apilado
// (móvil o sin deck). Delegado porque el header entra por HTMX.
document.addEventListener('click', function (event) {
    if (event.defaultPrevented) return;

    var link = event.target.closest('a[href^="#"]');
    if (!link) return;

    var target = link.getAttribute('href');
    if (!target || target === '#') return;

    var node = document.querySelector(target);
    if (!node) return;

    event.preventDefault();
    node.scrollIntoView({ behavior: 'smooth', block: 'start' });
});

// PARTÍCULAS del hero (el canvas solo existe al cargar).
if (typeof particlesJS === 'function' && document.getElementById('particles-container')) {
    particlesJS('particles-container', {
        particles: {
            number: { value: 60 },
            color: { value: '#ffffff' },
            shape: { type: 'circle' },
            opacity: { value: 0.3 },
            size: { value: 2.5 },
            line_linked: {
                enable: true,
                distance: 150,
                color: '#ffffff',
                opacity: 0.2,
                width: 1
            },
            move: { enable: true, speed: 1.5 }
        },
        interactivity: {
            detect_on: 'canvas',
            events: {
                onhover: { enable: true, mode: 'grab' },
                onclick: { enable: true, mode: 'push' }
            }
        }
    });
}

// MENU (delegado: el header se inyecta por HTMX y no existe al cargar)
document.addEventListener('click', function (e) {
    if (e.target.closest('#hamburger')) {
        document.getElementById('hamburger')?.classList.toggle('open');
        document.querySelector('.menu')?.classList.toggle('open');
        return;
    }
    if (e.target.closest('.menu a')) {
        document.getElementById('hamburger')?.classList.remove('open');
        document.querySelector('.menu')?.classList.remove('open');
    }
});

// Header compacto al scrollear (vale para el flujo normal y para el deck).
window.addEventListener('scroll', function () {
    const menu = document.getElementById('main-menu');
    if (!menu) return;

    if (window.scrollY > 50) {
        menu.classList.add('scrolled');
    } else {
        menu.classList.remove('scrolled');
    }
}, { passive: true });

// AVATAR: reejecutar el vídeo de saludo al pasar el ratón
document.querySelector('.avatar')?.addEventListener('mouseenter', () => {
    const v = document.querySelector('.avatar video');
    if (!v) return;
    try {
        v.currentTime = 0;
        const p = v.play();
        if (p && p.catch) p.catch(() => {});
    } catch (e) { /* vídeo no listo, ignorar */ }
});

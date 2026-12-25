/* UI JS - Handling theme and responsivity */
'use strict';

// [Section 1] Element/Class Selector

// Selector
function getEl(selector) {
    return document.querySelector(selector);
}

// Selector for element
const els = {
    root: document.documentElement,
    app: getEl('.app'),
    sidebar: getEl('#sidebar'),
    sidebarToggle: getEl('#sidebar-toggle'),
    overlay: getEl('#sidebar-overlay'),
    themeToggle: getEl('#theme-toggle'),
    clock: getEl('#clock'),
    connStatus: getEl('#conn-status'),
    connText: getEl('#conn-text')
};

// [Section 2] Sidebar and Responsivity

// Check if is it mobile
function isMobile() {
    return window.matchMedia('(max-width: 1200px)').matches;
}

// Change overlay to be visible
function showOverlay() {
    els.overlay.classList.add('visible');
}

// Hide overlay for mobile
function hideOverlayIfClosed() {
    if (!els.app.classList.contains('sidebar-open')) {
        els.overlay.hidden = true;
    }
}

// Mark overlay to be closed soon
function closeOverlaySoon() {
    setTimeout(hideOverlayIfClosed, CONFIG.overlayTimeOutMs);
}

// Toggle sidebar to be open or not
function toggleSidebar() {
    if (isMobile()) {
        const open = els.app.classList.toggle('sidebar-open');

        if (open) {
            els.overlay.hidden = false;
            requestAnimationFrame(showOverlay);
        }
        else {
            els.overlay.classList.remove('visible');
            closeOverlaySoon();
        }

        els.sidebarToggle.setAttribute('aria-expanded', String(open));
    }
    else {
        const collapsed = els.app.classList.toggle('sidebar-collapsed');
        els.sidebarToggle.setAttribute('aria-expanded', String(!collapsed));
    }
}

// Close mobile sidebar
function closeMobileSidebar() {
    els.app.classList.remove('sidebar-open');
    els.app.classList.remove('sidebar-collapsed')
    els.overlay.classList.remove('visible');
    closeOverlaySoon();
    els.sidebarToggle.setAttribute('aria-expanded', isMobile() ? 'false' : 'true');
}

// Handling resize
function handleResize() {
    if (!isMobile()) {
        closeMobileSidebar();
    }
}

// Mark active nav
function markActiveNav() {
    const path = location.pathname === '/index.html' ? '/' : location.pathname;
    const items = document.querySelectorAll('.nav-item[href]');

    for (const item of items) {
        const isActive = item.getAttribute('href') === path;
        item.classList.toggle('active', isActive);
        if (isActive) {
            item.setAttribute('aria-current', 'page');
        }
        else {
            item.removeAttribute('aria-current');
        }
    }
}

// [Section 3] Dark/White Theme Handler

// Apply dark/white theme
function applyTheme(theme) {
    els.root.setAttribute('data-theme', theme);
    const label = theme === 'dark' ? 'Ganti ke tema terang' : 'Ganti ke tema gelap';
    els.themeToggle.setAttribute('aria-label', label);
}

// Handling theme toffle
function handleThemeToggle() {
    const current = els.root.getAttribute('data-theme');
    const next = current === 'dark' ? 'light' : 'dark';
    applyTheme(next);
    localStorage.setItem(CONFIG.themeStorageKey, next);
}

// Initialize theme
function initTheme() {
    const saved = localStorage.getItem(CONFIG.themeStorageKey);
    const prefersLight = window.matchMedia('(prefers-color-scheme: light)').matches;
    const defaultTheme = prefersLight ? 'light' : 'dark';

    applyTheme(saved || defaultTheme);
    els.themeToggle.addEventListener('click', handleThemeToggle);
}

// [Section 4] Clock Handler

// Update clock each seconds
function updateClock() {
    els.clock.textContent = new Date().toLocaleTimeString('id-ID', { hour12: false });
}

// Initialize clock
function startClock() {
    updateClock();
    setInterval(updateClock, 1000);
}

// [Section 5] Connection state setup

// Setting connection state
/** @param {'online'|'offline'|'pending'} state */
function setConnState(state) {
    els.connStatus.dataset.state = state;

    if (state === 'online') {
        els.connText.textContent = 'Online';
    } else if (state === 'offline') {
        els.connText.textContent = 'Offline';
    } else {
        els.connText.textContent = 'Connecting…';
    }
}

// [Section 6] Main UI initializer

// Initalize UI
function initUI() {
    initTheme();
    startClock();
    markActiveNav();

    els.sidebarToggle.addEventListener('click', toggleSidebar);
    els.overlay.addEventListener('click', closeMobileSidebar);
    window.addEventListener('resize', handleResize);
}

// Pseudo method to be called by other component
const UI = {
    init: initUI,
    setConnState: setConnState,
};

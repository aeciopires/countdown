'use strict';

// Color theme: "dark" (default) or "light", switched by the "Dark mode"
// switch in the header. The choice is saved in the browser (localStorage)
// and restored on the next visit.
//
// Loaded without defer in <head> so the saved theme is applied before the
// first paint (no flash of the wrong theme). style.css maps
// <html data-theme> to color-scheme, and light-dark() does the rest.
(() => {
    const KEY = 'countdown-theme';
    const DEFAULT_THEME = 'dark';
    const BAR_COLORS = { light: '#fef7ff', dark: '#141218' }; // M3 surface
    const root = document.documentElement;

    function load() {
        try {
            const saved = localStorage.getItem(KEY);
            return saved === 'light' || saved === 'dark' ? saved : DEFAULT_THEME;
        } catch {
            return DEFAULT_THEME; // storage blocked (privacy mode, sandboxed iframe)
        }
    }

    function save(theme) {
        try {
            localStorage.setItem(KEY, theme);
        } catch {
            // Not persisted; the choice still applies to this page view.
        }
    }

    function apply(theme) {
        root.dataset.theme = theme;
        // Browser UI color (address bar on phones) follows the page.
        const meta = document.querySelector('meta[name="theme-color"]');
        if (meta) meta.content = BAR_COLORS[theme];
    }

    let current = load();
    apply(current);

    document.addEventListener('DOMContentLoaded', () => {
        const toggle = document.getElementById('theme-toggle');
        if (!toggle) return;
        const sync = () => toggle.setAttribute('aria-checked', String(current === 'dark'));
        sync();
        toggle.addEventListener('click', () => {
            current = current === 'dark' ? 'light' : 'dark';
            apply(current);
            save(current);
            sync();
        });
    });
})();

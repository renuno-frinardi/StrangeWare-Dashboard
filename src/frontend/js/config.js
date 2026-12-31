/* Config JS - Frontend JS configuration for constant */

const CONFIG = Object.freeze({
    // Base URL API backend
    apiBase: '/api/v1',

    // Metric polling interval
    refreshIntervalMs: 3000,

    // Timeout per request fetch
    fetchTimeoutMs: 5000,

    // Timeout overlay untuk menutup
    overlayTimeOutMs: 300,

    // Metric threshold
    thresholds: Object.freeze({
        warn: 70,
        crit: 90,
    }),

    // Full-scale speeds for the outer (download) and inner (upload) rings.
    network: Object.freeze({
        maxDownloadMbps: 100,
        maxUploadMbps: 100,
    }),

    // Local storage key for theme preferences
    themeStorageKey: 'sw-theme',
});

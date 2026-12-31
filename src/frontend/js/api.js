/* API JS - Script to fetch API from backend to frontend  */

'use strict';

// [Section 1] JSON fetcher

// Fetch data from JSON response
async function getJSON(path) {
    const controller = new AbortController();

    function abortRequest() {
        controller.abort();
    }

    const timer = setTimeout(abortRequest, CONFIG.fetchTimeoutMs);
    try {
        const res = await fetch(`${CONFIG.apiBase}${path}`, {
            signal: controller.signal,
            headers: { 'Accept': 'application/json' },
            cache: 'no-store',
        });

        if (!res.ok) {
            throw new Error(`HTTP ${res.status} ${res.statusText}`);
        }

        return await res.json();
    } finally {
        clearTimeout(timer);
    }
}

// [Section 2] API Caller

// Get Metrics
function getMetrics() {
    return getJSON('/metrics');
}

// Wrapper for each function
const API = {
    getMetrics: getMetrics,
    getTemperature(range, component, since) {
        const params = new URLSearchParams({ range, component });
        if (since) {
            params.set('since', since);
        }
        return getJSON('/temperature/history?' + params);
    },
};

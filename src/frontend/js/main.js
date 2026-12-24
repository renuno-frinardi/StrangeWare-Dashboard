/* Main JS - Main entrypoint for javascript */
'use strict';

let inFlight = false;
let pollTimer = null;

// Function for backend data polling
async function poll() {
    if (inFlight) {
        return;
    }

    inFlight = true;

    try {
        const metrics = await API.getMetrics();
        Dashboard.render(metrics);
    } catch (err) {
        console.warn('[Dashboard] Failed to fetch metrics:', err.message);
        UI.setConnState('offline');
        Dashboard.renderOffline();
    } finally {
        inFlight = false;
    }

    try {
        UI.setConnState('online');
    } catch (err) {
        console.error('[Dashboard] Failed to render metrics:', err);
    }
}

// Function to start the Polling
function startPolling() {
    poll();
    pollTimer = setInterval(poll, CONFIG.refreshIntervalMs);
}

// Function to stop the Polling
function stopPolling() {
    clearInterval(pollTimer);
    pollTimer = null;
}

// Function to stop the polling when tab is not opened
function handleVisibilityChange() {
    if (document.hidden) {
        stopPolling();
    }
    else if (!pollTimer) {
        startPolling();
    }
}

// Dashboard initializer
function initDashboard() {
    UI.init();
    startPolling();

    document.addEventListener('visibilitychange', handleVisibilityChange);
}

document.addEventListener('DOMContentLoaded', initDashboard)

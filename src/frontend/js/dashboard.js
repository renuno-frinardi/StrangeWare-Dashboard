/* Dashboard JS - Render all the metrics fetched from the API to frontend */

'use strict';

// [Section 1] Selector

// Selector
function getEl(selector) {
    return document.querySelector(selector);
}

// [Section 2] Formatter

// Format byte to the best metric
function formatBytes(bytes, decimals = 1) {
    if (!Number.isFinite(bytes) || bytes < 0) {
        return '—';
    }
    if (bytes === 0) {
        return '0 B';
    }

    const k = 1024;
    const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
    const i = Math.max(0, Math.min(Math.floor(Math.log(bytes) / Math.log(k)), units.length - 1));
    const value = (bytes / Math.pow(k, i)).toFixed(i === 0 ? 0 : decimals);

    return `${value} ${units[i]}`;
}

// Format rate
function formatRate(bytesPerSec) {
    if (!Number.isFinite(bytesPerSec) || bytesPerSec < 0) {
        return '—';
    }
    return `${formatBytes(bytesPerSec)}/s`;
}

// Format up time
function formatUptime(sec) {
    if (sec == null || isNaN(sec)) {
        return '—';
    }

    const days = Math.floor(sec / 86400);
    const hours = Math.floor((sec % 86400) / 3600);
    const minutes = Math.floor((sec % 3600) / 60);

    if (days > 0) {
        return `${days}d ${hours}h ${minutes}m`;
    }
    if (hours > 0) {
        return `${hours}h ${minutes}m`;
    }

    return `${minutes}m`;
}

// [Section 3] Status & Meter

function levelFor(percent) {
    if (!Number.isFinite(percent)) {
        return 'idle';
    }
    if (percent >= CONFIG.thresholds.crit) {
        return 'crit';
    }
    if (percent >= CONFIG.thresholds.warn) {
        return 'warn';
    }
    return 'ok';
}

function updateRing(name, percent) {
    const fill = Number.isFinite(percent) ? Math.max(0, Math.min(100, percent)) : 0;
    getEl(`#progress-${name}`).style.strokeDashoffset = 100 - fill;
}

function setMeter(name, percent, detail) {
    getEl(`#card-${name}`).dataset.level = levelFor(percent);
    getEl(`#${name}-percent`).textContent = Number.isFinite(percent) ? `${percent.toFixed(1)}%` : '—';
    getEl(`#${name}-sub`).textContent = detail;
    updateRing(name, percent);
}

function setRate(direction, bytesPerSec, maxMbps) {
    getEl(`#net-${direction}`).textContent = formatRate(bytesPerSec);
    getEl(`#net-label-${direction}`).title = `Skala penuh ring: ${maxMbps} Mbps`;
    const percent = maxMbps > 0 ? bytesPerSec * 8 / (maxMbps * 1_000_000) * 100 : 0;
    updateRing(direction, percent);
}

function usageDetail(stats) {
    if (!stats?.total) {
        return '—';
    }
    return `${formatBytes(stats.used)} used\nof ${formatBytes(stats.total)}`;
}

// Picking disk to monitor
function pickPrimaryDisk(disks) {
    if (!Array.isArray(disks) || disks.length === 0) {
        return null;
    }

    let largest = disks[0];
    for (const disk of disks) {
        if (disk.mount === '/') {
            return disk;
        }
        if (disk.total > largest.total) {
            largest = disk;
        }
    }
    return largest;
}

// [Section 4] Rendering all the metrics

function renderMeters(m) {
    const load = m.load?.avg1?.toFixed(2) ?? '—';
    setMeter('cpu', m.cpu?.percent, `Load (1 min)\n${load}`);
    getEl('#cpu-cores').textContent = m.cpu?.cores || '—';

    const memory = m.memory;
    setMeter('memory', memory?.total ? memory.percent : null, usageDetail(memory));
    getEl('#memory-remaining').textContent = memory?.total ? formatBytes(memory.total - memory.used) : '—';

    const disk = pickPrimaryDisk(m.disks);
    setMeter('disk', disk?.total ? disk.percent : null, usageDetail(disk));
    getEl('#disk-mount').textContent = disk?.mount || '—';
    getEl('#disk-fstype').textContent = disk?.fstype || '—';

    const network = m.network;
    setRate('down', network?.bytes_recv_per_sec, CONFIG.network.maxDownloadMbps);
    setRate('up', network?.bytes_sent_per_sec, CONFIG.network.maxUploadMbps);
    getEl('#net-recv').textContent = `↓ ${formatBytes(network?.total_recv)}`;
    getEl('#net-sent').textContent = `↑ ${formatBytes(network?.total_sent)}`;
}

function renderDashboard(m) {
    renderMeters(m);

    // Render System Info
    const host = m.host || {};
    getEl('#server-hostname').textContent = host.hostname || '-';
    getEl('#info-uptime').textContent = formatUptime(host.uptime_sec);

    for (const minutes of [1, 5, 15]) {
        const average = m.load?.[`avg${minutes}`];
        getEl(`#load-${minutes}`).textContent = average?.toFixed(2) ?? '—';
    }

    const osText = host.os ? `${host.os}${host.platform ? ' | ' + host.platform : ''}` : '-';
    getEl('#info-os').textContent = osText;

    const ipText = Array.isArray(host.ips) && host.ips.length ? host.ips.join(', ') : '-';
    getEl('#info-ip').textContent = ipText;

    // Time Stamp for footer update
    const lastUpdate = getEl('#last-update');
    if (lastUpdate) {
        const now = new Date(m.timestamp || Date.now());
        lastUpdate.textContent = now.toLocaleTimeString('id-ID', { hour12: false });
    }
}

// Render if offline
function renderOffline() {
    renderMeters({});
    getEl('#server-hostname').textContent = 'Server tidak terjangkau';
}

// Wrapper for dashboard function
const Dashboard = {
    render: renderDashboard,
    renderOffline: renderOffline,
};

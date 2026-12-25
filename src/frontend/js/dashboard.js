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
    if (bytes == null || isNaN(bytes)) {
        return '-';
    }
    if (bytes === 0) {
        return '0 B';
    }

    const k = 1024;
    const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
    const i = Math.min(Math.floor(Math.log(bytes) / Math.log(k)), units.length - 1);
    const value = (bytes / Math.pow(k, i)).toFixed(i === 0 ? 0 : decimals);

    return `${value} ${units[i]}`;
}

// Format rate
function formatRate(bytesPerSec) {
    if (bytesPerSec == null || isNaN(bytesPerSec)) {
        return '-';
    }
    return `${formatBytes(bytesPerSec)}/s`;
}

// Format up time
function formatUptime(sec) {
    if (sec == null || isNaN(sec)) {
        return '-';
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

// Constant text definition
const BADGE_TEXT = {
    idle: '-',
    ok: 'Normal',
    warn: 'Warning',
    crit: 'Critical'
}

// Mapping interval to constant
function levelFor(percent) {
    if (percent == null || isNaN(percent)) {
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

// Setting metric cards meter
function setMeter(prefix, percent, subText) {
    const level = levelFor(percent);
    const valEl = getEl(`#${prefix}-percent`);
    const barEl = getEl(`#progress-${prefix}`);
    const badgeEl = getEl(`#badge-${prefix}`);
    const subEl = getEl(`#${prefix}-sub`);

    if (valEl) {
        valEl.textContent = percent != null ? percent.toFixed(1) : '-';
    }
    if (barEl) {
        barEl.dataset.level = level;
        const clamped = Math.max(0, Math.min(100, percent || 0));
        barEl.querySelector('.progress-fill').style.width = `${clamped}%`;
    }
    if (badgeEl) {
        badgeEl.dataset.level = level;
        badgeEl.textContent = BADGE_TEXT[level];
    }
    if (subEl && subText != null) {
        subEl.textContent = subText;
    }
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

// Render the whole metric page with m as response from metric backend
function renderDashboard(m) {
    // Render CPU
    const cpuPercent = m.cpu?.percent;
    const cpuCores = m.cpu?.cores ?? '-';
    const load1 = m.load?.avg1?.toFixed(2) ?? '-';
    setMeter('cpu', cpuPercent, `${cpuCores} cores · load ${load1}`);

    // Render Memory
    const memUsed = formatBytes(m.memory?.used);
    const memTotal = formatBytes(m.memory?.total);
    setMeter('memory', m.memory?.percent, `${memUsed} / ${memTotal}`);

    // Render Disk
    const disk = pickPrimaryDisk(m.disks);
    const mountEl = getEl('#disk-mount');
    if (mountEl) {
        mountEl.textContent = disk ? disk.mount : '';
    }

    const diskSub = disk ? `${formatBytes(disk.used)} / ${formatBytes(disk.total)} · ${disk.fstype || ''}` : '-';
    setMeter('disk', disk?.percent, diskSub);

    // Render Network Rate
    const upEl = getEl('#net-up');
    const downEl = getEl('#net-down');
    const netSubEl = getEl('#net-sub');
    const badgeNet = getEl('#badge-network');

    if (upEl) {
        upEl.textContent = formatRate(m.network?.bytes_sent_per_sec);
    }
    if (downEl) {
        downEl.textContent = formatRate(m.network?.bytes_recv_per_sec);
    }
    if (netSubEl) {
        const totalSent = formatBytes(m.network?.total_sent);
        const totalRecv = formatBytes(m.network?.total_recv);
        netSubEl.textContent = `Today ↑ ${totalSent} | ↓ ${totalRecv}`;
    }
    if (badgeNet) {
        badgeNet.dataset.level = 'ok';
        badgeNet.textContent = 'Active';
    }

    // Render System Info
    const host = m.host || {};
    getEl('#server-hostname').textContent = host.hostname || '-';
    getEl('#info-uptime').textContent = formatUptime(host.uptime_sec);

    const loadText = m.load ? `${m.load.avg1.toFixed(2)} - ${m.load.avg5.toFixed(2)} - ${m.load.avg15.toFixed(2)}` : '-';
    getEl('#info-load').textContent = loadText;

    const osText = host.os ? `${host.os}${host.platform ? ' · ' + host.platform : ''}` : '-';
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
    getEl('#server-hostname').textContent = 'Server tidak terjangkau';
}

// Wrapper for dashboard function
const Dashboard = {
    render: renderDashboard,
    renderOffline: renderOffline,
};

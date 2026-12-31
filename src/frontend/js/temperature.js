/* Temp JS - Temperature show handler for frontend */
'use strict';

let tempConfig = CONFIG.temperature;
let tempPanel = document.querySelector('.temperature');
let tempButtons = [...tempPanel.querySelectorAll('.temperature-components button')];
let componentKey = 'sw-temperature-component';

let tempCanvas = tempPanel.querySelector('canvas');
let tempCtx = tempCanvas.getContext('2d');
let tempStatus = tempPanel.querySelector('#temperature-status');
let tempCursor = tempPanel.querySelector('.temperature-cursor');
let tempTooltip = tempPanel.querySelector('.temperature-tooltip');

let timeFormat = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit' });
let fullTime = new Intl.DateTimeFormat('en-GB', { timeStyle: 'medium' });

let activeComponent = tempButtons[0];
let activeRange = tempConfig.defaultRange;
let tempHistory = null;
let tempTimer = null;
let tempRequest = 0;
let selectedSample = -1;
let chartScale = null;

// Function to format temperature value into Celsius
function formatTemp(value) {
    if (Number.isFinite(value)) {
        return value.toFixed(1) + ' °C';
    }
    return '—';
}

// Function to render temperature metrics, component buttons, and status text
function renderTemp(offline = false) {
    let current = tempPanel.querySelector('#temp-current');
    let value = offline ? null : tempHistory?.current;
    current.textContent = formatTemp(value);

    let isCpu = activeComponent.value === 'cpu';
    let high = isCpu ? (tempConfig.warn ?? tempHistory?.high) : tempHistory?.high;
    let critical = isCpu ? (tempConfig.crit ?? tempHistory?.critical) : tempHistory?.critical;

    let level = '';
    if (Number.isFinite(value)) {
        if (critical && value >= critical) {
            level = 'crit';
        }
        else if (high && value >= high) {
            level = 'warn';
        }
        else if (high || critical) {
            level = 'ok';
        }
    }
    current.dataset.level = level;

    for (let name of ['min', 'avg', 'max']) {
        tempPanel.querySelector('#temp-' + name).textContent = formatTemp(tempHistory?.summary?.[name]);
    }

    let source = tempPanel.querySelector('#temperature-source');
    let label = activeComponent.querySelector('span').textContent;
    source.textContent = label + ' Temperature';

    if (activeComponent.value === 'memory' && tempHistory?.available) {
        source.textContent += ' | Hottest module';
    }

    source.title = tempHistory?.sensor || '';
    tempCanvas.setAttribute(
        'aria-label',
        'Riwayat suhu ' + label + ' dalam derajat Celsius. Gunakan panah kiri atau kanan untuk memeriksa sampel.'
    );

    for (let button of tempButtons) {
        button.setAttribute('aria-pressed', String(button === activeComponent));

        if (!tempHistory && !offline) {
            continue;
        }

        let reading = tempHistory?.readings?.[button.value] ?? (button === activeComponent ? value : null);
        let text = button.querySelector('strong');

        if (offline) {
            text.textContent = '—';
        }
        else if (Number.isFinite(reading)) {
            text.textContent = formatTemp(reading);
        }
        else {
            text.textContent = 'N/A';
        }

        text.classList.toggle('missing', offline || !Number.isFinite(reading));
    }

    let last = tempHistory?.samples.at(-1);
    let lastTime = last ? 'Last reading ' + fullTime.format(last.time) : '';

    if (offline) {
        tempStatus.textContent = last ? 'Offline | ' + lastTime : 'History unavailable';
    }
    else if (!tempHistory) {
        tempStatus.textContent = 'Loading…';
    }
    else if (!tempHistory.available) {
        tempStatus.textContent = last ? 'Sensor unavailable | ' + lastTime : label + ' sensor unavailable';
    }
    else {
        tempStatus.textContent = lastTime;
    }

    drawTempChart();
}

// Function to group sample points into drawable segments per pixel
function buildSegments(points, gap) {
    let paths = [];
    let path = null;
    let low = null;
    let high = null;
    let previous = null;

    // Keep peaks and valleys in chronological order within each pixel
    function flush() {
        if (low === high) {
            path.push(low);
        }
        else if (low.time < high.time) {
            path.push(low, high);
        }
        else {
            path.push(high, low);
        }
    }

    for (let point of points) {
        let disconnected = !previous || (point.time - previous.time > gap);
        let movedPixel = previous && (Math.floor(chartScale.x(point.time)) !== Math.floor(chartScale.x(previous.time)));

        if (disconnected || movedPixel) {
            if (previous) {
                flush();
            }

            if (disconnected) {
                path = [];
                paths.push(path);
            }

            low = point;
            high = point;
        }

        if (point.temperature < low.temperature) {
            low = point;
        }

        if (point.temperature > high.temperature) {
            high = point;
        }

        previous = point;
    }

    if (previous) {
        flush();
    }

    return paths;
}

// Function to draw the temperature chart on canvas
function drawTempChart() {
    let width = tempCanvas.clientWidth;
    let height = tempCanvas.clientHeight;

    if (!width || !height) {
        return;
    }

    let ratio = window.devicePixelRatio || 1;
    tempCanvas.width = Math.round(width * ratio);
    tempCanvas.height = Math.round(height * ratio);
    tempCtx.scale(ratio, ratio);

    let style = getComputedStyle(tempPanel);

    function getColor(name) {
        return style.getPropertyValue('--' + name).trim();
    }

    let left = 46;
    let right = width - 8;
    let top = 12;
    let bottom = height - 30;

    let end = tempHistory ? Date.parse(tempHistory.end) : Date.now();
    let span = parseInt(activeRange, 10) * 3600000;
    let start = end - span;

    let min = tempHistory?.summary?.min ?? 30;
    let max = tempHistory?.summary?.max ?? 80;
    let step = Math.max(5, Math.ceil((max - min + 4) / 25) * 5);
    let base = Math.floor((min - 2) / step) * step;
    let rows = Math.max(4, Math.ceil((max + 2 - base) / step));

    function mapX(time) {
        return left + (time - start) / span * (right - left);
    }

    function mapY(value) {
        return bottom - (value - base) / (rows * step) * (bottom - top);
    }

    chartScale = { x: mapX, start: start, span: span, left: left, right: right };

    // Draw horizontal temperature grid lines and labels
    tempCtx.font = '12px ' + style.fontFamily;
    tempCtx.fillStyle = getColor('text-muted');
    tempCtx.strokeStyle = getColor('border');
    tempCtx.textAlign = 'right';
    tempCtx.textBaseline = 'middle';

    tempCtx.beginPath();
    for (let i = 0; i <= rows; i++) {
        let value = base + i * step;
        let line = Math.round(mapY(value)) + 0.5;
        tempCtx.fillText(value + '°C', left - 8, line);
        tempCtx.moveTo(left, line);
        tempCtx.lineTo(right, line);
    }
    tempCtx.stroke();

    // Draw vertical time grid lines and labels
    tempCtx.setLineDash([3, 5]);
    tempCtx.beginPath();

    let maxTicks = activeRange === '1h' ? 6 : parseInt(activeRange, 10);
    let ticks = Math.min(maxTicks, Math.max(2, Math.floor((right - left) / 72)));

    for (let i = 0; i <= ticks; i++) {
        let time = start + span * i / ticks;
        let line = Math.round(mapX(time)) + 0.5;
        tempCtx.moveTo(line, top);
        tempCtx.lineTo(line, bottom);
        tempCtx.textAlign = i === ticks ? 'right' : 'center';
        tempCtx.fillText(timeFormat.format(time), line, bottom + 18);
    }
    tempCtx.stroke();
    tempCtx.setLineDash([]);

    if (!tempHistory?.samples.length) {
        return;
    }

    // Draw temperature line and gradient area fill
    let accent = getColor('accent');
    let area = tempCtx.createLinearGradient(0, top, 0, bottom);
    area.addColorStop(0, accent + '66');
    area.addColorStop(1, accent + '05');

    tempCtx.fillStyle = area;
    tempCtx.strokeStyle = accent;
    tempCtx.lineWidth = 2;
    tempCtx.lineJoin = 'round';

    let paths = buildSegments(tempHistory.samples, tempHistory.interval_sec * 1500);
    for (let path of paths) {
        if (path.length === 1) {
            tempCtx.fillStyle = accent;
            tempCtx.beginPath();
            tempCtx.arc(mapX(path[0].time), mapY(path[0].temperature), 2, 0, 2 * Math.PI);
            tempCtx.fill();
            tempCtx.fillStyle = area;
            continue;
        }

        tempCtx.beginPath();
        for (let point of path) {
            tempCtx.lineTo(mapX(point.time), mapY(point.temperature));
        }
        tempCtx.stroke();

        tempCtx.lineTo(mapX(path.at(-1).time), bottom);
        tempCtx.lineTo(mapX(path[0].time), bottom);
        tempCtx.fill();
    }

    // Draw indicator dot on the latest sample
    let last = tempHistory.samples.at(-1);
    tempCtx.beginPath();
    tempCtx.arc(mapX(last.time), mapY(last.temperature), 4, 0, 2 * Math.PI);
    tempCtx.fillStyle = accent;
    tempCtx.fill();
    tempCtx.strokeStyle = getColor('surface');
    tempCtx.stroke();

    inspectSample(selectedSample);
}

// Function to show cursor and tooltip for a selected sample
function inspectSample(index) {
    let sample = tempHistory?.samples[index];
    selectedSample = sample ? index : -1;
    tempTooltip.hidden = !sample;
    tempCursor.hidden = !sample;

    if (!sample) {
        return;
    }

    let x = chartScale.x(sample.time);
    let label = activeComponent.querySelector('span').textContent;

    tempCursor.style.left = x + 'px';
    tempTooltip.textContent = fullTime.format(sample.time) + '\n' + label + '   ' + formatTemp(sample.temperature);

    let fitsRight = x + 10 + tempTooltip.offsetWidth <= tempCanvas.clientWidth;
    let left = fitsRight ? x + 10 : x - tempTooltip.offsetWidth - 10;
    tempTooltip.style.left = Math.max(0, left) + 'px';
}

// Function to find the nearest sample from pointer position
function handlePointer(event) {
    if (!tempHistory?.samples.length) {
        return;
    }

    let start = chartScale.start;
    let span = chartScale.span;
    let left = chartScale.left;
    let right = chartScale.right;

    let x = event.clientX - tempCanvas.getBoundingClientRect().left;
    let time = start + span * (x - left) / (right - left);

    let distance = Math.max(tempHistory.interval_sec * 1000, span * 6 / (right - left));
    let nearest = -1;

    for (let [i, sample] of tempHistory.samples.entries()) {
        let diff = Math.abs(sample.time - time);
        if (diff < distance) {
            distance = diff;
            nearest = i;
        }
    }

    inspectSample(nearest);
}

// Function to fetch temperature history from backend
async function refreshTemp() {
    let id = ++tempRequest;
    let previous = tempHistory?.samples || [];

    try {
        let data = await API.getTemperature(activeRange, activeComponent.value, previous.at(-1)?.timestamp);
        if (id !== tempRequest) {
            return;
        }

        // Older backends ignore component and always return CPU history
        if ((data.component ?? 'cpu') !== activeComponent.value) {
            renderTemp(true);
            tempStatus.textContent = 'Restart the updated backend for additional sensors';
            return;
        }

        for (let sample of data.samples) {
            sample.time = Date.parse(sample.timestamp);
        }

        // Merge incremental samples while respecting server retained count
        if (data.delta) {
            data.samples = previous.concat(data.samples).slice(-data.count);
        }

        if (selectedSample >= 0) {
            selectedSample = data.samples.indexOf(previous[selectedSample]);
        }

        tempHistory = data;
        renderTemp();
    } catch (error) {
        if (id !== tempRequest) {
            return;
        }
        console.warn('[Temperature]', error.message);
        renderTemp(true);
    } finally {
        if (id === tempRequest) {
            tempPanel.removeAttribute('aria-busy');
        }
    }
}

// Function to switch active time range and reload data
function chooseRange(value) {
    activeRange = value;
    tempHistory = null;
    inspectSample(-1);
    tempPanel.setAttribute('aria-busy', 'true');

    for (let button of tempPanel.querySelectorAll('.temperature-ranges button')) {
        button.setAttribute('aria-pressed', String(button.value === activeRange));
    }

    renderTemp();
    refreshTemp();
}

// Function to clear sample inspection when pointer leaves canvas
function clearInspect() {
    inspectSample(-1);
}

// Function to handle keyboard navigation on temperature chart
function handleKeydown(event) {
    if (event.key === 'Escape') {
        inspectSample(-1);
    }

    let last = (tempHistory?.samples.length || 0) - 1;
    if (last < 0 || !['ArrowLeft', 'ArrowRight'].includes(event.key)) {
        return;
    }

    event.preventDefault();
    let step = event.key === 'ArrowLeft' ? -1 : 1;
    let nextIndex = selectedSample === -1 ? last : Math.max(0, Math.min(last, selectedSample + step));
    inspectSample(nextIndex);
}

// Temperature panel initializer
function initTemp() {
    let savedComponent = localStorage.getItem(componentKey);
    activeComponent = tempButtons.find(function(button) {
        return button.value === savedComponent;
    }) || tempButtons[0];

    for (let button of tempButtons) {
        button.setAttribute('aria-pressed', String(button === activeComponent));
        button.onclick = function() {
            if (activeComponent === button) {
                return;
            }
            activeComponent = button;
            chooseRange(activeRange);
            localStorage.setItem(componentKey, button.value);
        };
    }

    let savedRange = localStorage.getItem(tempConfig.storageKey);
    if (tempConfig.ranges.includes(savedRange)) {
        activeRange = savedRange;
    }

    for (let value of tempConfig.ranges) {
        let button = document.createElement('button');
        button.type = 'button';
        button.value = value;
        button.textContent = value.toUpperCase();
        button.setAttribute('aria-label', value.slice(0, -1) + ' jam terakhir');
        button.setAttribute('aria-pressed', String(value === activeRange));

        button.onclick = function() {
            if (value === activeRange) {
                return;
            }
            chooseRange(value);
            localStorage.setItem(tempConfig.storageKey, value);
        };

        tempPanel.querySelector('.temperature-ranges').append(button);
    }

    tempCanvas.addEventListener('pointermove', handlePointer);
    tempCanvas.addEventListener('pointerdown', handlePointer);

    for (let name of ['pointerleave', 'pointercancel', 'blur']) {
        tempCanvas.addEventListener(name, clearInspect);
    }

    tempCanvas.addEventListener('keydown', handleKeydown);

    new ResizeObserver(drawTempChart).observe(tempCanvas);
    new MutationObserver(drawTempChart).observe(document.documentElement, { attributeFilter: ['data-theme'] });
}

// Function to start temperature polling
function startTemp() {
    refreshTemp();
    tempTimer = setInterval(refreshTemp, tempConfig.refreshIntervalMs);
}

// Function to stop temperature polling
function stopTemp() {
    clearInterval(tempTimer);
    tempTimer = null;
    tempRequest++;
}

// Expose Temperature methods for Main JS
window.Temperature = {
    init: initTemp,
    start: startTemp,
    stop: stopTemp
};

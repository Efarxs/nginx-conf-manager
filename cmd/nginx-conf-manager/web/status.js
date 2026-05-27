const API = '/api';
let logs = [];

async function loadStatus() {
    try {
        const res = await fetch(`${API}/nginx/status`);
        const json = await res.json();
        if (json.code === 0) {
            const running = json.data.status === 'running';
            const dot = document.getElementById('status-dot');
            const text = document.getElementById('status-text');
            dot.className = 'status-dot ' + (running ? 'status-running' : 'status-stopped');
            text.textContent = running ? 'Running' : 'Stopped';
        }
    } catch (e) {}
}

async function loadLogs() {
    try {
        const res = await fetch(`${API}/nginx/logs`);
        const json = await res.json();
        if (json.code === 0) {
            logs = json.data || [];
            renderLogs();
        }
    } catch (e) {}
}

function renderLogs() {
    const container = document.getElementById('log-list');
    const empty = document.getElementById('log-empty');

    if (logs.length === 0) {
        container.innerHTML = '';
        empty.style.display = 'block';
        return;
    }

    empty.style.display = 'none';
    container.innerHTML = logs.map(l => {
        const time = new Date(l.time).toLocaleTimeString();
        const cls = l.level === 'error' ? 'log-error' : 'log-info';
        return `<div class="log-entry ${cls}"><span class="log-time">${time}</span>${esc(l.message)}</div>`;
    }).join('');
    container.scrollTop = container.scrollHeight;
}

function clearLogs() {
    logs = [];
    renderLogs();
}

function esc(s) {
    if (s == null) return '';
    const d = document.createElement('div');
    d.textContent = s;
    return d.innerHTML;
}

async function startNginx() {
    try {
        const res = await fetch(`${API}/nginx/start`, { method: 'POST' });
        const json = await res.json();
        showToast(json.code === 0 ? 'Start triggered' : json.message, json.code === 0 ? 'success' : 'error');
        setTimeout(() => { loadStatus(); loadLogs(); }, 500);
    } catch (e) {
        showToast('Failed to start nginx', 'error');
    }
}

async function reloadNginx() {
    try {
        const res = await fetch(`${API}/reload`, { method: 'POST' });
        const json = await res.json();
        showToast(json.code === 0 ? 'Reload triggered' : json.message, json.code === 0 ? 'success' : 'error');
        setTimeout(() => { loadStatus(); loadLogs(); }, 500);
    } catch (e) {
        showToast('Failed to reload nginx', 'error');
    }
}

async function stopNginx() {
    try {
        const res = await fetch(`${API}/nginx/stop`, { method: 'POST' });
        const json = await res.json();
        showToast(json.code === 0 ? 'Stop triggered' : json.message, json.code === 0 ? 'success' : 'error');
        setTimeout(() => { loadStatus(); loadLogs(); }, 500);
    } catch (e) {
        showToast('Failed to stop nginx', 'error');
    }
}

function showToast(msg, type) {
    const toast = document.getElementById('toast');
    toast.textContent = msg;
    toast.className = `toast toast-${type} show`;
    setTimeout(() => toast.className = 'toast', 3000);
}

// Poll every 3 seconds
loadStatus();
loadLogs();
setInterval(() => { loadStatus(); loadLogs(); }, 3000);

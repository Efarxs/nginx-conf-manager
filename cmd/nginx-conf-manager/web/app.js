const API = '/api';
let confs = [];

async function loadConfs() {
    try {
        const res = await fetch(`${API}/confs`);
        const json = await res.json();
        if (json.code === 0) {
            confs = json.data || [];
            renderGroups();
        } else {
            showToast(json.message, 'error');
        }
    } catch (e) {
        showToast('Failed to load configs', 'error');
    }
}

function renderGroups() {
    const container = document.getElementById('conf-groups');

    if (confs.length === 0) {
        container.innerHTML = '<p class="empty">No config files found</p>';
        return;
    }

    container.innerHTML = confs.map(c => {
        const count = (c.entries || []).length;
        return `
        <div class="conf-group" id="group-${cssEsc(c.filename)}">
            <div class="group-header" onclick="toggleGroup('${cssEsc(c.filename)}')">
                <div class="group-info">
                    <span class="group-arrow" id="arrow-${cssEsc(c.filename)}">&#9654;</span>
                    <strong>${esc(c.filename)}</strong>
                    <span class="group-count">${count} service${count !== 1 ? 's' : ''}</span>
                </div>
                <div class="group-actions" onclick="event.stopPropagation()">
                    <button class="btn btn-small btn-primary" onclick="showAddEntryForm('${cssEsc(c.filename)}')">+ Add</button>
                    <button class="btn btn-small btn-danger" onclick="deleteGroup('${cssEsc(c.filename)}')">Delete File</button>
                </div>
            </div>
            <div class="group-body" id="body-${cssEsc(c.filename)}" style="display:none">
                ${(c.entries || []).map((e, i) => renderEntry(c.filename, e, i)).join('')}
            </div>
        </div>`;
    }).join('');
}

function renderEntry(filename, entry, index) {
    const headers = entry.headers || {};
    const headerTags = Object.entries(headers).map(([k, v]) =>
        `<span class="header-tag">${esc(k)}=${esc(v)}</span>`
    ).join('');

    return `
    <div class="entry-row">
        <div class="entry-main">
            <span class="badge badge-${esc(entry.protocol)}">${esc(entry.protocol).toUpperCase()}</span>
            <span class="entry-port">:${entry.listen}</span>
            <span class="entry-arrow">&rarr;</span>
            <span class="entry-server">${esc(entry.server)}</span>
            <span class="entry-upstream">[${esc(entry.upstream)}]</span>
        </div>
        <div class="entry-headers">${headerTags}</div>
        <div class="entry-actions">
            <button class="btn btn-small btn-secondary" onclick="showEditEntryForm('${cssEsc(filename)}', ${index})">Edit</button>
            <button class="btn btn-small btn-danger" onclick="deleteEntry('${cssEsc(filename)}', ${index})">Delete</button>
        </div>
    </div>`;
}

function toggleGroup(filename) {
    const body = document.getElementById('body-' + filename);
    const arrow = document.getElementById('arrow-' + filename);
    if (body.style.display === 'none') {
        body.style.display = 'block';
        arrow.innerHTML = '&#9660;';
    } else {
        body.style.display = 'none';
        arrow.innerHTML = '&#9654;';
    }
}

function esc(s) {
    if (s == null) return '';
    const d = document.createElement('div');
    d.textContent = s;
    return d.innerHTML;
}

function cssEsc(s) {
    return s.replace(/'/g, "\\'");
}

function openModal() {
    document.getElementById('modal-overlay').classList.add('active');
}

function closeModal() {
    document.getElementById('modal-overlay').classList.remove('active');
}

function showCreateGroupForm() {
    document.getElementById('modal-title').textContent = 'New Config';
    document.getElementById('edit-conf').value = '';
    document.getElementById('edit-index').value = '-1';
    document.getElementById('group-name-group').style.display = 'block';
    document.getElementById('group-name').value = '';
    document.getElementById('group-name').disabled = false;
    resetEntryForm();
    addHeaderRow('service', '');
    openModal();
}

function showAddEntryForm(filename) {
    document.getElementById('modal-title').textContent = 'Add Entry to ' + filename;
    document.getElementById('edit-conf').value = filename;
    document.getElementById('edit-index').value = '-1';
    document.getElementById('group-name-group').style.display = 'none';
    resetEntryForm();
    addHeaderRow('service', '');
    openModal();
}

function showEditEntryForm(filename, index) {
    const conf = confs.find(c => c.filename === filename);
    if (!conf) return;
    const entry = conf.entries[index];
    if (!entry) return;

    document.getElementById('modal-title').textContent = 'Edit Entry';
    document.getElementById('edit-conf').value = filename;
    document.getElementById('edit-index').value = index;
    document.getElementById('group-name-group').style.display = 'none';

    document.querySelector(`input[name="protocol"][value="${entry.protocol}"]`).checked = true;
    document.getElementById('upstream').value = entry.upstream;
    document.getElementById('server').value = entry.server;
    document.getElementById('listen').value = entry.listen;

    document.getElementById('headers-container').innerHTML = '';
    if (entry.headers) {
        for (const [k, v] of Object.entries(entry.headers)) {
            addHeaderRow(k, v);
        }
    }
    openModal();
}

function resetEntryForm() {
    document.querySelector('input[name="protocol"][value="grpc"]').checked = true;
    document.getElementById('upstream').value = '';
    document.getElementById('server').value = '';
    document.getElementById('listen').value = '';
    document.getElementById('headers-container').innerHTML = '';
}

async function saveEntry(e) {
    e.preventDefault();

    const confName = document.getElementById('edit-conf').value;
    const editIndex = parseInt(document.getElementById('edit-index').value);

    const headers = {};
    document.querySelectorAll('.header-row').forEach(row => {
        const key = row.querySelector('.header-key').value.trim();
        const val = row.querySelector('.header-val').value.trim();
        if (key) headers[key] = val;
    });

    const entry = {
        protocol: document.querySelector('input[name="protocol"]:checked').value,
        upstream: document.getElementById('upstream').value.trim(),
        server: document.getElementById('server').value.trim(),
        listen: parseInt(document.getElementById('listen').value),
        headers
    };

    // Creating a new group
    if (!confName) {
        const name = document.getElementById('group-name').value.trim();
        if (!name) {
            showToast('Config name is required', 'error');
            return;
        }
        try {
            const res = await fetch(`${API}/confs`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name, entries: [entry] })
            });
            const json = await res.json();
            if (json.code === 0) {
                showToast('Config created, nginx reloading...', 'success');
                closeModal();
                loadConfs();
            } else {
                showToast(json.message, 'error');
            }
        } catch (e) {
            showToast('Failed to create config', 'error');
        }
        return;
    }

    // Adding or editing entry in existing group
    const conf = confs.find(c => c.filename === confName);
    if (!conf) return;

    const entries = conf.entries.map(e => ({ ...e }));
    if (editIndex === -1) {
        entries.push(entry);
    } else {
        entries[editIndex] = entry;
    }

    try {
        const res = await fetch(`${API}/confs/${encodeURIComponent(confName)}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ entries })
        });
        const json = await res.json();
        if (json.code === 0) {
            showToast('Saved, nginx reloading...', 'success');
            closeModal();
            loadConfs();
        } else {
            showToast(json.message, 'error');
        }
    } catch (e) {
        showToast('Failed to save', 'error');
    }
}

async function deleteEntry(filename, index) {
    const conf = confs.find(c => c.filename === filename);
    if (!conf) return;
    const entry = conf.entries[index];

    if (!confirm(`Delete ${entry.upstream} (${entry.protocol} :${entry.listen})?`)) return;

    const entries = conf.entries.filter((_, i) => i !== index);

    try {
        const res = await fetch(`${API}/confs/${encodeURIComponent(filename)}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ entries })
        });
        const json = await res.json();
        if (json.code === 0) {
            showToast('Entry deleted, nginx reloading...', 'success');
            loadConfs();
        } else {
            showToast(json.message, 'error');
        }
    } catch (e) {
        showToast('Failed to delete entry', 'error');
    }
}

async function deleteGroup(filename) {
    if (!confirm(`Delete entire config file ${filename}?`)) return;

    try {
        const res = await fetch(`${API}/confs/${encodeURIComponent(filename)}`, { method: 'DELETE' });
        const json = await res.json();
        if (json.code === 0) {
            showToast('Config deleted, nginx reloading...', 'success');
            loadConfs();
        } else {
            showToast(json.message, 'error');
        }
    } catch (e) {
        showToast('Failed to delete config', 'error');
    }
}

function addHeaderRow(key, val) {
    const container = document.getElementById('headers-container');
    const row = document.createElement('div');
    row.className = 'header-row';
    row.innerHTML = `
        <input type="text" class="header-key" placeholder="Key" value="${esc(key || '')}">
        <input type="text" class="header-val" placeholder="Value" value="${esc(val || '')}">
        <button type="button" class="btn-remove" onclick="this.parentElement.remove()">&times;</button>
    `;
    container.appendChild(row);
}

function showToast(msg, type) {
    const toast = document.getElementById('toast');
    toast.textContent = msg;
    toast.className = `toast toast-${type} show`;
    setTimeout(() => toast.className = 'toast', 3000);
}

loadConfs();

(() => {
  'use strict';

  const API_BASE = window.location.origin;
  const WS_BASE  = API_BASE.replace(/^http/, 'ws');

  // DOM refs
  const form      = document.getElementById('search-form');
  const logBody   = document.getElementById('log-body');
  const tailBtn   = document.getElementById('tail-btn');
  const pauseChk  = document.getElementById('tail-pause');
  const wsStatus  = document.getElementById('ws-status');

  let ws       = null;
  let tailing  = false;

  // ── Utilities ────────────────────────────────────────────────────────────

  const SEV_NAMES = ['DEBUG', 'INFO', 'WARN', 'ERROR', 'FATAL'];

  function sevName(sev) {
    // sev arrives as an integer (0=DEBUG … 4=FATAL) or already a string
    return (typeof sev === 'number') ? (SEV_NAMES[sev] || String(sev)) : sev;
  }

  function severityClass(sev) {
    const name = sevName(sev);
    const map = { DEBUG: 'sev-DEBUG', INFO: 'sev-INFO', WARN: 'sev-WARN', ERROR: 'sev-ERROR', FATAL: 'sev-FATAL' };
    return map[name] || '';
  }

  function formatTime(ts) {
    return new Date(ts).toISOString().replace('T', ' ').replace('Z', '');
  }

  function appendRow(entry) {
    if (pauseChk.checked) return;
    const tr = document.createElement('tr');
    tr.innerHTML = `
      <td class="ts">${formatTime(entry.timestamp)}</td>
      <td class="sev ${severityClass(entry.severity)}">${sevName(entry.severity)}</td>
      <td class="service">${entry.service}</td>
      <td class="msg">${escapeHtml(entry.message)}</td>
    `;
    logBody.prepend(tr);

    // Keep DOM lean — max 2000 rows.
    while (logBody.children.length > 2000) {
      logBody.removeChild(logBody.lastChild);
    }
  }

  function escapeHtml(str) {
    return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  }

  function setWsStatus(connected) {
    wsStatus.textContent  = connected ? 'connected' : 'disconnected';
    wsStatus.className    = 'badge ' + (connected ? 'connected' : 'disconnected');
  }

  // ── Search ───────────────────────────────────────────────────────────────

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const params = new URLSearchParams();
    const q        = document.getElementById('q').value.trim();
    const service  = document.getElementById('service').value.trim();
    const severity = document.getElementById('severity').value;
    const from     = document.getElementById('from').value;
    const to       = document.getElementById('to').value;

    if (q)        params.set('q',        q);
    if (service)  params.set('service',  service);
    if (severity) params.set('severity', severity);
    if (from)     params.set('from',     new Date(from).toISOString());
    if (to)       params.set('to',       new Date(to).toISOString());
    params.set('limit', '500');

    try {
      const resp = await fetch(`${API_BASE}/api/v1/query?${params}`);
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
      const data = await resp.json();
      logBody.innerHTML = '';
      (data.entries || []).forEach(appendRow);
    } catch (err) {
      alert(`Search failed: ${err.message}`);
    }
  });

  document.getElementById('clear-btn').addEventListener('click', () => {
    logBody.innerHTML = '';
  });

  // ── Live tail ────────────────────────────────────────────────────────────

  tailBtn.addEventListener('click', () => {
    if (tailing) {
      stopTail();
    } else {
      startTail();
    }
  });

  function startTail() {
    const params = new URLSearchParams();
    const service  = document.getElementById('service').value.trim();
    const severity = document.getElementById('severity').value;
    if (service)  params.set('service',  service);
    if (severity) params.set('severity', severity);

    ws = new WebSocket(`${WS_BASE}/api/v1/tail?${params}`);
    ws.onopen    = () => { tailing = true; tailBtn.textContent = 'Stop live tail'; setWsStatus(true); };
    ws.onclose   = () => { tailing = false; tailBtn.textContent = 'Start live tail'; setWsStatus(false); };
    ws.onerror   = () => ws.close();
    ws.onmessage = (ev) => {
      try { appendRow(JSON.parse(ev.data)); } catch (_) {}
    };
  }

  function stopTail() {
    if (ws) ws.close();
  }
})();

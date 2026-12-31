(function () {
  'use strict';
  const byId = function (id) { return document.getElementById(id); };
  const params = new URLSearchParams(window.location.search);
  const isLocal = ['localhost', '127.0.0.1'].indexOf(window.location.hostname) >= 0;
  const defaultHub = isLocal ? 'http://127.0.0.1:9000' : 'https://hub.uosa.io';
  const state = {
    hub: normalize(params.get('hub') || defaultHub),
    apiKey: params.get('api_key') || '',
    live: false,
    demo: params.get('demo') === '1'
  };

  function normalize(value) {
    let url = (value || '').trim().replace(/\/+$/, '');
    if (url && !/^https?:\/\//.test(url)) url = 'http://' + url;
    return url;
  }
  function escapeHTML(value) {
    return String(value == null ? '' : value).replace(/[&<>"']/g, function (character) {
      return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[character];
    });
  }
  function number(value) {
    return Number(value || 0).toLocaleString();
  }
  function setConnection(text, className) {
    const element = byId('connection');
    element.textContent = text;
    element.className = 'connection ' + (className || '');
  }
  function requestHeaders() {
    const headers = {'Accept':'application/json'};
    if (state.apiKey) headers.Authorization = 'Bearer ' + state.apiKey;
    return headers;
  }
  async function fetchJSON(path) {
    const controller = new AbortController();
    const timer = window.setTimeout(function () { controller.abort(); }, 6000);
    try {
      const response = await fetch(state.hub + path, {headers:requestHeaders(), signal:controller.signal});
      if (!response.ok) throw new Error('HTTP ' + response.status);
      return await response.json();
    } finally {
      window.clearTimeout(timer);
    }
  }
  function renderStats(stats) {
    byId('metricNodes').textContent = number(stats.total_nodes);
    byId('metricOnline').textContent = number(stats.online_nodes);
    byId('metricGpus').textContent = number(stats.total_gpus);
    byId('metricVram').textContent = Number(stats.total_vram_gb || 0).toFixed(1);
    byId('metricJobs').textContent = number(stats.total_jobs);
    byId('metricCompleted').textContent = number(stats.completed_jobs);
    byId('metricFailed').textContent = number(stats.failed_jobs);
  }
  function renderNodes(nodes) {
    const body = byId('nodesBody');
    if (!Array.isArray(nodes) || nodes.length === 0) {
      body.innerHTML = '<tr><td colspan="7">No registered nodes. Start an Agent and configure UOSA_HUB_URL.</td></tr>';
      return;
    }
    body.innerHTML = nodes.map(function (node) {
      const gpus = Array.isArray(node.gpus) ? node.gpus.length : 0;
      const models = Array.isArray(node.models) ? node.models.join(', ') : '';
      return '<tr>' +
        '<td>' + escapeHTML(node.node_name || node.node_id) + '<br><span class="small dim">' + escapeHTML(node.node_id) + '</span></td>' +
        '<td>' + escapeHTML(node.status || 'unknown') + '</td>' +
        '<td>' + escapeHTML(node.endpoint || '—') + '</td>' +
        '<td>' + escapeHTML(models || '—') + '</td>' +
        '<td>' + number(gpus) + '</td>' +
        '<td>' + number(node.total_jobs) + '</td>' +
        '<td>' + escapeHTML(node.last_seen || '—') + '</td></tr>';
    }).join('');
  }
  function renderDemo() {
    state.live = false;
    byId('dashboardBanner').classList.add('show');
    setConnection('Hub unavailable or unauthorized — demo data', 'error');
    renderStats({total_nodes:2, online_nodes:1, total_gpus:2, total_vram_gb:48, total_jobs:3, completed_jobs:2, failed_jobs:1});
    renderNodes([
      {node_id:'demo-node-a', node_name:'demo-node-a', status:'online', endpoint:'demo://node-a', models:['demo-model'], gpus:[{}], total_jobs:2, last_seen:'demo timestamp'},
      {node_id:'demo-node-b', node_name:'demo-node-b', status:'offline', endpoint:'demo://node-b', models:['demo-model'], gpus:[], total_jobs:1, last_seen:'demo timestamp'}
    ]);
  }
  async function load() {
    if (!state.hub || state.demo) { renderDemo(); return; }
    setConnection('Connecting to ' + state.hub + '…', '');
    try {
      const results = await Promise.all([fetchJSON('/v1/nodes'), fetchJSON('/v1/stats')]);
      state.live = true;
      byId('dashboardBanner').classList.remove('show');
      setConnection('LIVE · ' + state.hub, 'ok');
      renderNodes(results[0]);
      renderStats(results[1]);
      byId('lastRefresh').textContent = 'Last refresh: ' + new Date().toLocaleString();
    } catch (error) {
      renderDemo();
      byId('lastRefresh').textContent = 'Connection error: ' + error.message;
    }
  }
  function saveConnection() {
    try {
      localStorage.setItem('uosa-hub-url', state.hub);
      localStorage.setItem('uosa-hub-api-key', state.apiKey);
    } catch (ignored) {}
  }
  byId('hubUrl').value = state.hub;
  byId('hubApiKey').value = state.apiKey;
  byId('hubForm').addEventListener('submit', function (event) {
    event.preventDefault();
    state.hub = normalize(byId('hubUrl').value);
    state.apiKey = byId('hubApiKey').value.trim();
    state.demo = false;
    byId('hubUrl').value = state.hub;
    saveConnection();
    load();
  });
  byId('jobForm').addEventListener('submit', async function (event) {
    event.preventDefault();
    const jobId = byId('jobId').value.trim();
    const output = byId('jobOutput');
    if (!jobId || !state.hub) { output.textContent = 'Enter a Hub URL and job ID first.'; return; }
    output.textContent = 'Loading job…';
    const controller = new AbortController();
    const timer = window.setTimeout(function () { controller.abort(); }, 6000);
    try {
      const response = await fetch(state.hub + '/v1/jobs/' + encodeURIComponent(jobId), {headers:requestHeaders(), signal:controller.signal});
      if (!response.ok) throw new Error('HTTP ' + response.status);
      output.textContent = JSON.stringify(await response.json(), null, 2);
    } catch (error) {
      output.textContent = 'Job lookup failed: ' + error.message;
    } finally {
      window.clearTimeout(timer);
    }
  });
  let savedHub = null;
  let savedKey = null;
  try {
    savedHub = localStorage.getItem('uosa-hub-url');
    savedKey = localStorage.getItem('uosa-hub-api-key');
  } catch (ignored) {}
  if (!params.get('hub') && savedHub) { state.hub = normalize(savedHub); byId('hubUrl').value = state.hub; }
  if (!params.get('api_key') && savedKey) { state.apiKey = savedKey; byId('hubApiKey').value = state.apiKey; }
  load();
  window.setInterval(function () { if (state.live) load(); }, 15000);
}());

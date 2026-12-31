const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

const source = fs.readFileSync(__dirname + '/dashboard.js', 'utf8');

function element(elements, id) {
  if (!elements[id]) {
    const classes = new Set();
    elements[id] = {
      value: '', textContent: '', innerHTML: '', className: '',
      classList: {
        add: name => classes.add(name),
        remove: name => classes.delete(name),
        contains: name => classes.has(name)
      },
      addEventListener: () => {}
    };
  }
  return elements[id];
}

async function run(mode, search = '') {
  const elements = {};
  const context = {
    console,
    URLSearchParams,
    AbortController,
    encodeURIComponent,
    document: { getElementById: id => element(elements, id) },
    window: {
      location: { hostname: '127.0.0.1', search },
      setTimeout,
      clearTimeout,
      setInterval: () => 0
    },
    localStorage: { getItem: () => null, setItem: () => {} },
    fetch: async (url, options) => {
      if (mode === 'demo') throw new Error('offline');
      if (options.headers.Authorization !== 'Bearer secret') throw new Error('missing API key');
      if (url === 'http://hub.test:9999/v1/nodes') {
        return { ok: true, json: async () => [{
          node_id: 'node-live', node_name: 'live-node', status: 'online',
          endpoint: 'https://agent.example', models: ['model-a'], gpus: [{}],
          total_jobs: 4, last_seen: 'now'
        }] };
      }
      if (url === 'http://hub.test:9999/v1/stats') {
        return { ok: true, json: async () => ({
          total_nodes: 1, online_nodes: 1, total_gpus: 1,
          total_vram_gb: 24, total_jobs: 4, completed_jobs: 3, failed_jobs: 1
        }) };
      }
      throw new Error('unexpected URL: ' + url);
    }
  };
  vm.runInNewContext(source, context, { filename: 'dashboard.js' });
  await new Promise(resolve => setTimeout(resolve, 100));
  return elements;
}

(async () => {
  const live = await run('live', '?hub=http%3A%2F%2Fhub.test%3A9999&api_key=secret');
  assert.equal(element(live, 'metricNodes').textContent, '1');
  assert.equal(element(live, 'dashboardBanner').classList.contains('show'), false);
  assert.match(element(live, 'connection').textContent, /LIVE · http:\/\/hub\.test:9999/);
  assert.match(element(live, 'nodesBody').innerHTML, /node-live/);

  const demo = await run('demo');
  assert.equal(element(demo, 'dashboardBanner').classList.contains('show'), true);
  assert.match(element(demo, 'nodesBody').innerHTML, /demo-node-a/);
  console.log('Dashboard regression tests PASS: live Hub URL, live rendering and explicit demo fallback');
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});

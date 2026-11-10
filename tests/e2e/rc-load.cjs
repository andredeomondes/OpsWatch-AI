const assert = require('node:assert/strict');
const { execFile, execFileSync } = require('node:child_process');
const { setTimeout: sleep } = require('node:timers/promises');

const project = process.env.OPSWATCH_E2E_PROJECT;
const origin = process.env.OPSWATCH_E2E_URL;
const bootstrap = process.env.OPSWATCH_BOOTSTRAP_TOKEN;
const webhook = process.env.OPSWATCH_ALERTMANAGER_TOKEN;
const serviceName = 'rc-load-checkout';
const containers = ['opswatch', 'postgres', 'prometheus', 'loki'].map(name => project + '-' + name + '-1');
const samples = [];
let cookie;

function docker(...args) {
 return execFileSync('docker', args, { encoding: 'utf8', timeout: 25000 }).trim();
}

async function api(path, { method = 'GET', data, token } = {}) {
 const response = await fetch(origin + '/api/' + path, {
  method, signal: AbortSignal.timeout(9000), redirect: 'error',
  headers: { Origin: origin, ...(cookie && { Cookie: cookie }), ...(token && { Authorization: 'Bearer ' + token }),
   ...(data && { 'Content-Type': 'application/json' }) },
  body: data && JSON.stringify(data),
 });
 if (path === 'setup/bootstrap') cookie = response.headers.get('set-cookie')?.split(';')[0];
 assert.ok(response.ok, method + ' ' + path + ' HTTP ' + response.status);
 return response.json();
}

async function waitFor(check, label, seconds = 45) {
 const end = Date.now() + seconds * 1000;
 while (Date.now() < end) {
  const result = await check();
  if (result) return result;
  await sleep(300);
 }
 throw new Error('Tempo excedido: ' + label);
}

async function burst(name, total, operation) {
 const start = performance.now();
 const times = [];
 const errors = {};
 let next = 0;
 await Promise.all(Array.from({ length: 4 }, async () => {
  while (next < total) {
   const index = next++;
   const started = performance.now();
   try { await operation(index); }
   catch (error) { errors[error.message] = (errors[error.message] ?? 0) + 1; }
   times.push(performance.now() - started);
  }
 }));
 times.sort((a, b) => a - b);
 const elapsed = performance.now() - start;
 const errorCount = Object.values(errors).reduce((sum, count) => sum + count, 0);
 const percentile = p => +times[Math.ceil(p * total) - 1].toFixed(1);
 console.log(JSON.stringify({ phase: name, requests: total, concurrency: 4, errors, p50Ms: percentile(0.5),
  p95Ms: percentile(0.95), elapsedMs: +elapsed.toFixed(1), successPerSecond: +((total - errorCount) * 1000 / elapsed).toFixed(1) }));
 assert.equal(errorCount, 0);
}

async function main() {
 assert.match(project ?? '', /^opswatch-rc-load-[a-z0-9-]+$/);
 assert.match(origin ?? '', /^http:\/\/127\.0\.0\.1:[1-9][0-9]{3,4}$/);
 assert.ok(bootstrap && webhook && process.env.OPSWATCH_RC_LOAD_ISOLATED === '1', 'Use a dedicated, empty Compose project.');
 assert.match(docker('port', containers[0], '8080/tcp'), new RegExp('^' + new URL(origin).host.replaceAll('.', '\\.') + '$'));
 assert.deepEqual(await api('setup/status'), { initialized: false });
 await api('setup/bootstrap', { method: 'POST', data: { name: 'RC Test', email: 'rc@example.test', password: 'isolated workload fixture', bootstrapToken: bootstrap } });
 assert.ok(cookie);
 const write = (path, data, method = 'POST') => api(path, { method, data });
 const source = await write('sources', { name: 'Prometheus RC', kind: 'prometheus', endpoint: 'http://prometheus:9090', timeoutSeconds: 3, enabled: true });
 const metricPath = '/telemetry?range=15m&kind=prometheus';
 const service = await write('services', { name: serviceName, environment: 'synthetic', description: '', bindings: [
  { sourceId: source.id, kind: 'prometheus', labelName: 'service', labelValue: 'checkout-lab', metricName: 'opswatch_lab_checkout_last_duration_seconds' },
 ] });
 await waitFor(async () => (await api('services/' + service.id + metricPath)).points.length, 'scrape Prometheus');
 const provider = await write('ai/providers', { name: 'RC mock', kind: 'ollama', endpoint: 'http://ai-mock:8099/secondary', model: 'fixture-local', priority: 1, enabled: true, jsonConfirmed: false, freeConfirmed: false });
 await write('ai/providers/' + provider.id + '/test');
 const settings = await api('ai/settings');
 assert.ok(!settings.allowPaid && !settings.allowPaidFallback);
 assert.deepEqual(await api('investigations/privacy'), { localOnly: true, allowExternal: false });
 const control = new AbortController();
 const stats = (async () => {
  while (!control.signal.aborted) {
   const output = await new Promise(resolve => {
    // Sample outside the request loop so docker stats latency does not affect timings.
    execFile('docker', ['stats', '--no-stream', '--format', '{{json .}}', ...containers],
     { timeout: 7000 }, (error, stdout) => resolve(error ? '' : stdout));
   });
   for (const row of output.trim().split('\n').filter(Boolean)) {
    const { Name, CPUPerc, MemUsage } = JSON.parse(row);
    samples.push({ container: Name, cpu: CPUPerc, memory: MemUsage.split(' / ')[0] });
   }
   await sleep(1000, undefined, { signal: control.signal }).catch(() => {});
  }
 })();
 try {
  const startedAt = new Date(Date.now() - 2000).toISOString();
  const fire = (name, service) => api('webhooks/alertmanager', { method: 'POST', token: webhook, data: { version: '4', status: 'firing',
    alerts: [{ status: 'firing', fingerprint: name, startsAt: startedAt,
     labels: { alertname: name, service, environment: 'synthetic', severity: 'warning' }, annotations: { summary: 'Carga sintética RC' } }],
   } });
  await burst('webhook', 12, index => fire('RCLoad' + index, serviceName));
  const incidents = (await api('incidents')).items;
  assert.equal(incidents.length, 12);
  await burst('incidents', 24, index => api('incidents/' + incidents[index % incidents.length].id));
  await burst('metrics', 24, async () => assert.ok((await api('services/' + service.id + metricPath)).points.length));
  const jobs = [];
  const queued = Date.now();
  await burst('enqueue', 6, async index => jobs.push((await write('investigations', { incidentId: incidents[index].id })).id));
  let recovering;
  const reserved = await waitFor(async () => {
   for (const id of jobs) {
    const analysis = await api('investigations/' + id + '/analysis');
    if (analysis.attempts.some(attempt => attempt.outcome === 'reserved')) return id;
   }
  }, 'tentativa reservada');
  const reservationObservedMs = Date.now() - queued;
  const before = await api('investigations/' + reserved + '/progress');
  assert.equal(before.length, 7);
  const restartAt = Date.now();
  docker('restart', containers[0]);
  await waitFor(() => fetch(origin + '/api/readyz', { signal: AbortSignal.timeout(1500) }).then(r => r.ok).catch(() => false), 'readiness após reinício');
  const readyMs = Date.now() - restartAt;
  await waitFor(async () => {
   const states = await Promise.all(jobs.map(id => api('investigations/' + id + '/analysis')));
   if (!states.every(state => state.report)) return false;
   recovering = states[jobs.indexOf(reserved)];
   assert.ok(states.every(state => state.attempts.filter(attempt => attempt.outcome === 'completed').length === 1));
   return true;
  }, 'seis relatórios após reinício', 90);
  assert.ok(recovering.attempts.some(attempt => attempt.outcome === 'interrupted'));
  const after = await api('investigations/' + reserved + '/progress');
  assert.equal(after.length, 8);
  assert.deepEqual(after.slice(0, 7), before);
  console.log(JSON.stringify({ phase: 'recovery', jobs: jobs.length, reservationObservedMs,
   readyMs, allReportsMs: Date.now() - queued, completedPerSecond: +(jobs.length * 1000 / (Date.now() - queued)).toFixed(2), retainedCheckpoints: before.length }));
  const timeoutService = 'RC Timeout Fixture';
  await write('services', { name: timeoutService, environment: 'synthetic', description: '', bindings: [] });
  await write('ai/settings', { ...settings, maxAttempts: 1 }, 'PUT');
  await fire('RCTimeout', timeoutService);
  const timeoutIncident = (await api('incidents')).items.find(item => item.serviceName === timeoutService);
  assert.ok(timeoutIncident);
  const timeoutJob = (await write('investigations', { incidentId: timeoutIncident.id })).id;
  const path = 'investigations/' + timeoutJob;
  await waitFor(async () => (await api(path + '/analysis')).attempts.some(attempt => attempt.outcome === 'reserved'), 'reserva para timeout');
  const timeoutCheckpoints = await api(path + '/progress');
  await waitFor(async () => (await api(path)).status === 'Waiting for Provider', 'timeout e espera por configuração', 65);
  const timedOut = await api(path + '/analysis');
  assert.equal(timedOut.attempts[0].outcome, 'timeout');
  assert.equal(timedOut.report, null);
  assert.equal(timeoutCheckpoints.length, 7);
  assert.deepEqual(await api(path + '/progress'), timeoutCheckpoints);
  console.log(JSON.stringify({ phase: 'timeout', outcome: 'timeout', retainedCheckpoints: timeoutCheckpoints.length }));
 } finally {
  control.abort();
  await stats;
  console.log(JSON.stringify({ phase: 'docker-stats', samples }));
 }
}

main().catch(error => { console.error(error.message); process.exitCode = 1; });

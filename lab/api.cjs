const { createServer } = require('node:http');
const { setTimeout: sleep } = require('node:timers/promises');
const { performance } = require('node:perf_hooks');

const service = 'checkout-lab';
const environment = 'laboratorio';
const scenarios = {
 normal: { delay: 25, status: 200, message: 'checkout concluído' },
 latency: { delay: 850, status: 200, message: 'checkout lento' },
 errors: { delay: 25, status: 500, message: 'erro interno sintético' },
 dependency: { delay: 150, status: 503, message: 'dependência sintética indisponível' },
};
const loki = 'http://loki:3100/loki/api/v1/push';
let scenario = 'normal';
let expiresAt = 0;
let lastDuration = 0;
let lastStatus = 200;
let logDeliveryHealthy = false;
const requests = { 200: 0, 500: 0, 503: 0 };

function json(res, status, body) {
 res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8' });
 res.end(JSON.stringify(body));
}

async function serve(req, res) {
 const path = req.url;
 if (req.method === 'POST' && path.startsWith('/scenario/')) {
  // Only a command executed inside this container may change the synthetic workload.
  if (req.socket.remoteAddress !== '127.0.0.1') return json(res, 403, { error: 'local control only' });
  const next = path.slice('/scenario/'.length);
  if (!Object.hasOwn(scenarios, next)) return json(res, 400, { error: 'unknown scenario' });
  scenario = next;
  expiresAt = next === 'normal' ? 0 : Date.now() + 90_000;
  return json(res, 200, { scenario, expiresAt });
 }
 if (req.method !== 'GET') return json(res, 405, { error: 'method not allowed' });
 if (path === '/healthz') {
  const ready = await fetch('http://loki:3100/ready', { signal: AbortSignal.timeout(1500) }).catch(() => null);
  const healthy = Boolean(ready?.ok && logDeliveryHealthy);
  await ready?.body?.cancel();
  return json(res, healthy ? 200 : 503, { logDeliveryHealthy });
 }
 if (path === '/metrics') {
  const labels = `service="${service}",environment="${environment}"`;
  res.writeHead(200, { 'Content-Type': 'text/plain; version=0.0.4' });
  return res.end([
   '# TYPE opswatch_lab_checkout_last_duration_seconds gauge',
   `opswatch_lab_checkout_last_duration_seconds{${labels}} ${lastDuration}`,
   '# TYPE opswatch_lab_checkout_last_http_status gauge',
   `opswatch_lab_checkout_last_http_status{${labels}} ${lastStatus}`,
   '# TYPE opswatch_lab_checkout_requests_total counter',
   ...Object.entries(requests).map(([status, count]) => `opswatch_lab_checkout_requests_total{${labels},status="${status}"} ${count}`),
   '',
  ].join('\n'));
 }
 if (path !== '/checkout') return json(res, 404, { error: 'not found' });
 const active = Date.now() < expiresAt ? scenario : 'normal';
 const { delay, status, message } = scenarios[active];
 const started = performance.now();
 await sleep(delay);
 lastDuration = (performance.now() - started) / 1000;
 lastStatus = status;
 requests[status]++;
 const line = JSON.stringify({ scenario: active, status, durationMs: Math.round(lastDuration * 1000), message });
 try {
  const delivery = await fetch(loki, {
   method: 'POST',
   headers: { 'Content-Type': 'application/json' },
   body: JSON.stringify({ streams: [{ stream: { service, environment }, values: [[(BigInt(Date.now()) * 1_000_000n).toString(), line]] }] }),
   signal: AbortSignal.timeout(2000),
  });
  logDeliveryHealthy = delivery.ok;
  await delivery.body?.cancel();
 } catch {
  logDeliveryHealthy = false;
 }
 return json(res, status, { message });
}

createServer((req, res) => {
 serve(req, res).catch(() => json(res, 500, { error: 'laboratory request failed' }));
}).listen(8080, '0.0.0.0', async () => {
 // One bounded request at a time produces genuine HTTP metrics and log events.
 for (;;) {
  try {
   const response = await fetch('http://127.0.0.1:8080/checkout', { signal: AbortSignal.timeout(4000) });
   await response.arrayBuffer();
  } catch {
   logDeliveryHealthy = false;
  }
  await sleep(2000);
 }
});

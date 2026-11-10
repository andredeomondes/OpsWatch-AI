const assert = require('node:assert/strict');
const { setTimeout: sleep } = require('node:timers/promises');
const { chromium } = require('playwright');

const origin = process.env.OPSWATCH_E2E_URL ?? 'http://127.0.0.1:18487';
const alertmanager = process.env.OPSWATCH_E2E_ALERTMANAGER_URL ?? 'http://127.0.0.1:19793';
const modelID = process.env.OPSWATCH_LIVE_OLLAMA_MODEL;
const compatible = process.env.OPSWATCH_LIVE_LOCAL_COMPATIBLE === '1';

async function until(check, label, seconds = 45) {
 const end = Date.now() + seconds * 1000;
 while (Date.now() < end) {
  const value = await check();
  if (value) return value;
  await sleep(350);
 }
 throw new Error('Timed out: ' + label);
}

async function main() {
 assert.equal(process.env.OPSWATCH_LIVE_ISOLATED, '1', 'Use a dedicated empty installation');
 for (const url of [origin, alertmanager]) assert.equal(new URL(url).hostname, '127.0.0.1');
 assert.ok(modelID, 'Set an actually installed model in OPSWATCH_LIVE_OLLAMA_MODEL');
 const bootstrapToken = process.env.OPSWATCH_BOOTSTRAP_TOKEN;
 assert.ok(bootstrapToken);
 assert.deepEqual(await (await fetch(origin + '/api/setup/status')).json(), { initialized: false });
 const browser = await chromium.launch({ executablePath: process.env.OPSWATCH_E2E_CHROME });
 try {
  const page = await browser.newPage();
  const headers = { Origin: origin };
  const api = async (path, options = {}, status = 200) => {
   const response = await page.request.fetch(origin + '/api/' + path, { ...options, headers });
   assert.equal(response.status(), status, path);
   return response.json();
  };
  await api('setup/bootstrap', {
   method: 'POST', data: { name: 'Synthetic Lab', email: 'lab@example.test', password: 'disposable laboratory password', bootstrapToken },
  }, 201);
  const settings = await api('ai/settings');
  assert.equal(settings.allowPaid, false);
  assert.equal(settings.allowPaidFallback, false);
  assert.equal(settings.maxSpendMicros, 0);
  assert.deepEqual(await api('investigations/privacy'), { localOnly: true, allowExternal: false });
  await page.goto(origin + '/investigations/settings');
  await page.getByRole('heading', { name: 'Configurações de IA' }).waitFor();

  async function validate(kind, endpoint, service, external) {
   const draft = { name: service, kind, endpoint, model: '', enabled: true, priority: 1, jsonConfirmed: external, freeConfirmed: external };
   const provider = await api('ai/providers', { method: 'POST', data: draft }, 201);
   const models = await api('ai/providers/' + provider.id + '/models', { method: 'POST' });
   assert.ok(models.some(item => item.id === modelID && item.free), 'installed model must be discovered');
   await api('ai/providers/' + provider.id, { method: 'PUT', data: { ...draft, model: modelID, version: provider.version } });
   const verified = await api('ai/providers/' + provider.id + '/test', { method: 'POST' });
   assert.ok(verified.verifiedAt && verified.verifiedFree);
   await api('ai/settings', { method: 'PUT', data: { ...settings, strategy: 'manual', manualProviderId: provider.id, maxAttempts: 1, dailyRequests: 2, maxOutputTokens: 768 } });
   await api('services', { method: 'POST', data: { name: service, environment: 'synthetic', description: '', bindings: [] } }, 201);
   const now = Date.now();
   const sent = await fetch(alertmanager + '/api/v2/alerts', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, signal: AbortSignal.timeout(5000),
    body: JSON.stringify([{
     labels: { alertname: 'SyntheticCheckoutAlert', service, environment: 'synthetic', severity: 'warning' },
     annotations: { summary: 'Alerta sintético de latência no checkout. password=fixture-validation-secret' },
     startsAt: new Date(now - 3000).toISOString(), endsAt: new Date(now + 120000).toISOString(),
    }]),
   });
   assert.ok(sent.ok);
   const incident = await until(async () => (await api('incidents')).items.find(item => item.serviceName === service), 'synthetic incident');
   await page.goto(origin + '/incidents/' + incident.id);
   await page.getByRole('button', { name: 'Iniciar investigação' }).click();
   await page.waitForURL('**/investigations/*');
   const path = 'investigations/' + page.url().split('/').at(-1);
   const done = await until(async () => {
    const job = await api(path);
    const state = await api(path + '/analysis');
    if (state.report) return state;
    if (job.status === 'Waiting for Provider' || job.status === 'Failed') {
     throw new Error(kind + ': ' + job.errorCode + ' (' + state.attempts.map(attempt => attempt.outcome).join(', ') + ')');
    }
   }, 'validated live report', 65);
   assert.equal(done.report.version, 1);
   assert.equal(done.attempts.length, 1);
   const [attempt] = done.attempts;
   assert.equal(attempt.model, modelID);
   assert.equal(attempt.actualModel, modelID);
   assert.equal(attempt.external, external);
   assert.equal(attempt.outcome, 'completed');
   assert.equal(attempt.estimatedNanos, 0);
   assert.ok(attempt.inputTokens > 0 && attempt.outputTokens > 0);
   const evidence = await api(path + '/evidence');
   assert.ok(evidence.length > 0);
   assert.ok(!JSON.stringify(evidence).includes('fixture-validation-secret'));
   assert.equal((await api(path + '/progress')).length, 8);
   await page.getByRole('heading', { name: /Relatório da investigação|Análise inconclusiva/ }).waitFor();
   console.log(kind + ': catálogo, inferência e relatório v1; modelo=' + attempt.actualModel +
    '; tokens de entrada=' + attempt.inputTokens + '; tokens de saída=' + attempt.outputTokens);
  }

  await validate('ollama', 'http://ai-live-ollama:11434', 'Synthetic Checkout Local', false);
  if (compatible) {
   // This exact fixture destination is attached to the isolated inference network.
   await api('investigations/privacy', { method: 'PUT', data: { localOnly: false, allowExternal: true } });
   try {
    await validate('compatible', 'https://ai-live-compatible/v1', 'Synthetic Checkout Compatible', true);
   } finally {
    await api('investigations/privacy', { method: 'PUT', data: { localOnly: true, allowExternal: false } });
   }
  }
 } finally {
  await browser.close();
 }
}

main().catch(error => { console.error(error.message); process.exitCode = 1; });

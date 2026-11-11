const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const { setTimeout: sleep } = require('node:timers/promises');
const { chromium } = require('playwright');

const origin = process.env.OPSWATCH_E2E_URL ?? 'http://127.0.0.1:18096';
const project = process.env.OPSWATCH_E2E_PROJECT ?? 'opswatch-first-incident-e2e';
const metric = 'opswatch_lab_checkout_last_duration_seconds';
const liveModel = process.env.OPSWATCH_LAB_LIVE_MODEL;
const composeFiles = ['-f', 'compose.yaml', '-f', 'lab/compose.yaml'];
if (!liveModel) composeFiles.push('-f', 'tests/e2e/ai.compose.yaml');

function compose(...args) {
 return execFileSync('docker', ['compose', '-p', project, ...composeFiles, ...args], { encoding: 'utf8', timeout: 45000 }).trim();
}

function labNode(code, ...args) {
 return compose('exec', '-T', 'example-api', 'node', '-e', code, ...args);
}

async function eventually(check, label, timeout = 45000) {
 const end = Date.now() + timeout;
 while (Date.now() < end) {
  const result = await check();
  if (result) return result;
  await sleep(400);
 }
 throw new Error('Tempo excedido: ' + label);
}

async function verifyBrowserNotices(page) {
 const path = '/third-party-licenses.html';
 const response = await page.request.get(origin + path);
 assert.equal(response.status(), 200);
 assert.match(response.headers()['content-type'], /^text\/html\b/);
 for (const internal of ['/docs/PROVENANCE_REVIEW.md', '/docs/THIRD_PARTY_LICENSE_TEXTS.txt', '/THIRD_PARTY_NOTICES.md']) {
  assert.equal((await page.request.get(origin + internal)).status(), 404, internal);
 }

 const collected = readFileSync(join(__dirname, '../../docs/THIRD_PARTY_LICENSE_TEXTS.txt'), 'utf8').replace(/\r\n/g, '\n');
 const [, ...sections] = collected.split('\n' + '='.repeat(72) + '\n');
 const expected = {};
 for (let index = 0; index < sections.length; index += 2) {
  const label = sections[index];
  if (label.startsWith('Go ')) break;
  expected[label] = sections[index + 1].trim();
 }

 await page.getByRole('link', { name: 'Licenças de terceiros', exact: true }).click();
 await page.waitForURL(origin + path);
 await page.getByRole('heading', { name: 'Licenças de terceiros', exact: true }).waitFor();
 const notices = await page.locator('pre[data-notice]').evaluateAll(elements =>
  elements.map(element => [element.dataset.notice, element.textContent.trim()]));
 assert.equal(notices.length, Object.keys(expected).length);
 assert.deepEqual(Object.fromEntries(notices), expected);
 await page.locator('details').first().locator('summary').click();
 await page.locator('details').first().locator('pre').waitFor({ state: 'visible' });
 await page.getByRole('link', { name: 'Licença SIL Open Font License 1.1 da fonte Inter' }).waitFor();
 await page.getByRole('link', { name: 'Voltar ao OpsWatch AI' }).click();
 await page.waitForURL(origin + '/');
}

async function main() {
 assert.equal(new URL(origin).hostname, '127.0.0.1');
 const token = process.env.OPSWATCH_BOOTSTRAP_TOKEN;
 assert.ok(token, 'Informe o código de uma instalação de teste vazia.');
 assert.deepEqual(await (await fetch(origin + '/api/setup/status')).json(), { initialized: false });
 for (const health of ['healthz', 'readyz']) assert.ok((await fetch(origin + '/api/' + health)).ok);
 for (const url of ['http://127.0.0.1:8080/healthz', 'http://prometheus:9090/-/ready', 'http://loki:3100/ready', 'http://alertmanager:9093/-/ready']) {
  assert.equal(labNode('fetch(process.argv[1],{signal:AbortSignal.timeout(3000)}).then(r=>console.log(r.status))', url), '200', url);
 }
 assert.equal(labNode("fetch('http://example-api:8080/scenario/errors',{method:'POST'}).then(r=>console.log(r.status))"), '403');
 const browser = await chromium.launch({ executablePath: process.env.OPSWATCH_E2E_CHROME });
 try {
  const page = await browser.newPage();
  page.setDefaultTimeout(15000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  const heading = name => page.getByRole('heading', { name, exact: true }).waitFor();
  const button = name => page.getByRole('button', { name, exact: true });
  const field = name => page.getByLabel(name, { exact: true });
  const api = async (path, options = {}) => {
   const response = await page.request.fetch(origin + '/api/' + path, { ...options, headers: { Origin: origin } });
   assert.ok(response.ok(), path + ' HTTP ' + response.status());
   return response.json();
  };
  await page.goto(origin);
  await verifyBrowserNotices(page);
  await button('Continuar').click();
  await field('Nome').fill('Admin do laboratório');
  await field('E-mail').fill('lab@example.test');
  await field('Senha').fill('long password for laboratory only');
  await field('Confirmar senha').fill('long password for laboratory only');
  await field('Código de instalação').fill(token);
  await button('Criar administrador').click();
  await heading('Seu primeiro incidente');
  assert.equal(await page.getByRole('link', { name: 'Licenças de terceiros', exact: true }).getAttribute('href'), '/third-party-licenses.html');
  assert.deepEqual(await api('investigations/privacy'), { localOnly: true, allowExternal: false });

  async function connect(name, kind, endpoint) {
   await page.goto(origin + '/data-sources/new');
   await field('Nome da fonte').fill(name);
   await field('Tipo').selectOption(kind);
   await field('URL base').fill(endpoint);
   await button('Salvar fonte').click();
   await heading(name);
   await button('Testar conexão').click();
   await page.getByRole('status').filter({ hasText: 'Conexão validada' }).waitFor();
  }
  await connect('Prometheus do laboratório', 'prometheus', 'http://prometheus:9090');
  await button('Listar métricas').click();
  await page.getByText(metric, { exact: true }).waitFor();
  await connect('Loki do laboratório', 'loki', 'http://loki:3100');
  await button('Listar labels de logs').click();
  await page.getByText('service', { exact: true }).waitFor();
  await page.getByText('Ver até cinco logs pelo label', { exact: true }).click();
  await field('Nome do label').fill('service');
  await field('Valor do label').fill('checkout-lab');
  await button('Consultar amostra de logs').click();
  await page.getByText(/checkout concluído/).first().waitFor();

  await page.goto(origin + '/services/new');
  await field('Nome do serviço').fill('checkout-lab');
  await field('Ambiente').fill('laboratorio');
  for (const [name, label] of [['Prometheus', 'Prometheus do laboratório'], ['Loki', 'Loki do laboratório']]) {
   await field('Fonte ' + name).selectOption({ label });
   await field('Label ' + name).fill('service');
   await field('Valor do label ' + name).fill('checkout-lab');
  }
  await page.getByRole('textbox', { name: /^Nome da métrica/ }).fill(metric);
  await button('Salvar serviço').click();
  await heading('checkout-lab');
  const serviceID = new URL(page.url()).pathname.split('/').at(-1);
  const servicePath = 'services/' + serviceID + '/telemetry?range=15m&kind=';
  await page.getByRole('img', { name: 'Gráfico da métrica ' + metric }).waitFor();
  await page.getByText(/checkout concluído/).first().waitFor();
  assert.equal((await api('services/' + serviceID)).bindings.length, 2);

  const model = liveModel || 'fixture-local';
  const endpoint = liveModel ? process.env.OPSWATCH_LAB_LIVE_URL : 'http://ai-mock:8099/secondary';
  assert.ok(endpoint, 'Informe o endpoint local autorizado em OPSWATCH_LAB_LIVE_URL.');
  const draft = { name: liveModel ? 'Ollama do laboratório' : 'Adaptador simulado do E2E', kind: 'ollama', endpoint, model, priority: 1, enabled: true, jsonConfirmed: false, freeConfirmed: false };
  const provider = await api('ai/providers', { method: 'POST', data: draft });
  assert.ok((await api('ai/providers/' + provider.id + '/models', { method: 'POST' })).some(item => item.id === model));
  assert.ok((await api('ai/providers/' + provider.id + '/test', { method: 'POST' })).verifiedAt);
  if (liveModel) {
   const settings = await api('ai/settings');
   const maxOutputTokens = Number(process.env.OPSWATCH_LAB_LIVE_OUTPUT_TOKENS ?? settings.maxOutputTokens);
   assert.ok(Number.isInteger(maxOutputTokens) && maxOutputTokens >= 256 && maxOutputTokens <= settings.maxOutputTokens);
   await api('ai/settings', { method: 'PUT', data: { ...settings, strategy: 'manual', manualProviderId: provider.id,
    maxOutputTokens, maxAttempts: 1, allowPaid: false, allowPaidFallback: false, maxSpendMicros: 0 } });
  }

  const checkout = "fetch('http://127.0.0.1:8080/checkout').then(r=>console.log(r.status))";
  assert.equal(labNode(checkout), '200');
  compose('exec', '-T', 'example-api', 'node', '/lab/scenario.cjs', 'dependency');
  assert.equal(labNode(checkout), '503');
  compose('exec', '-T', 'example-api', 'node', '/lab/scenario.cjs', 'latency');
  const delayed = JSON.parse(labNode("const start=Date.now();fetch('http://127.0.0.1:8080/checkout').then(r=>console.log(JSON.stringify([r.status,Date.now()-start])))"));
  assert.equal(delayed[0], 200);
  assert.ok(delayed[1] >= 700);
  await eventually(async () => (await api(servicePath + 'prometheus')).points.some(point => point.value > 0.5), 'amostra de latência');
  compose('exec', '-T', 'example-api', 'node', '/lab/scenario.cjs', 'errors');
  assert.equal(labNode(checkout), '500');
  const incident = await eventually(async () => (await api('incidents')).items.find(item =>
   item.serviceName === 'checkout-lab' && item.title.includes('CheckoutLaboratorioDegradado')), 'alerta real vinculado ao serviço');
  assert.equal(String(incident.serviceId), serviceID);
  const alerts = await api('alerts?incidentId=' + incident.id);
  assert.ok(alerts.items.some(alert => alert.name === 'CheckoutLaboratorioDegradado' && alert.incidentId === incident.id && !alert.isTest));
  await eventually(async () => (await api(servicePath + 'loki')).logs.some(log => log.line.includes('"status":500')), 'log do HTTP 500');
  await page.goto(origin + '/incidents/' + incident.id);
  await button('Iniciar investigação').click();
  await page.waitForURL('**/investigations/*');
  const path = 'investigations/' + new URL(page.url()).pathname.split('/').at(-1);
  const report = await eventually(async () => {
   const state = await api(path + '/analysis');
   if (state.report) return state;
   const job = await api(path);
   assert.ok(!['Failed', 'Waiting for Provider'].includes(job.status),
    job.status + ': ' + job.errorCode + ' (' + state.attempts.map(attempt => attempt.outcome).join(', ') + ')');
  }, 'relatório da investigação', 90000);
  assert.equal(report.report.version, 1);
  assert.ok(report.attempts.some(attempt => attempt.outcome === 'completed' && attempt.actualModel === model));
  const evidence = await api(path + '/evidence');
  for (const kind of ['alert', 'metric', 'log']) assert.ok(evidence.some(item => item.kind === kind), kind);
  await page.getByRole('heading', { name: /Relatório da investigação|Análise inconclusiva/ }).waitFor();
  if (!liveModel) {
   const hypotheses = page.getByRole('heading', { name: 'Hipóteses de causa' }).locator('..');
   await hypotheses.locator('summary').first().click();
   const reference = hypotheses.getByRole('link', { name: /Evidência #/ }).first();
   const target = await reference.getAttribute('href');
   await reference.click();
   await page.locator(target).locator('details[open]').waitFor();
  }
  const timeline = page.getByText('Etapas e checkpoints · 8 de 8', { exact: true });
  await timeline.click();
  const steps = timeline.locator('..').getByRole('listitem').filter({ hasText: 'Checkpoint salvo' });
  await steps.nth(7).waitFor();
  assert.equal(await steps.count(), 8);
  const checkpoints = await api(path + '/progress');
  assert.equal(checkpoints.length, 8);
  compose('exec', '-T', 'example-api', 'node', '/lab/scenario.cjs', 'normal');
  await eventually(async () => (await api('incidents')).items.find(item => item.id === incident.id)?.status === 'Resolved', 'resolução após normalizar');
  compose('stop', 'opswatch');
  compose('restart', 'postgres');
  await eventually(() => {
   try {
    compose('exec', '-T', 'postgres', 'pg_isready', '-h', '127.0.0.1', '-U', 'opswatch', '-d', 'opswatch');
    return true;
   } catch {
    return false;
   }
  }, 'PostgreSQL após reiniciar');
  compose('start', 'opswatch');
  await eventually(async () => (await fetch(origin + '/api/readyz', { signal: AbortSignal.timeout(1500) }).catch(() => null))?.ok, 'reinício');
  await page.reload();
  await page.getByRole('heading', { name: /Relatório da investigação|Análise inconclusiva/ }).waitFor();
  assert.deepEqual(await api(path + '/analysis'), report);
  assert.deepEqual(await api(path + '/progress'), checkpoints);
  assert.deepEqual(await api(path + '/evidence'), evidence);
  await page.goto(origin + '/demo/overview', { waitUntil: 'domcontentloaded' });
  await page.getByText('Modo demonstração · dados fictícios.', { exact: false }).first().waitFor();
  assert.equal(await page.getByRole('link', { name: 'Licenças de terceiros', exact: true }).getAttribute('href'), '/third-party-licenses.html');
  assert.deepEqual(errors, []);
  console.log('E2E do laboratório aprovado. Telemetria, alerta e incidente reais. IA: ' + (liveModel ? 'Ollama local real' : 'adaptador simulado') + '.');
 } finally {
  await browser.close();
 }
}

main().catch(error => { console.error(error); process.exitCode = 1; });

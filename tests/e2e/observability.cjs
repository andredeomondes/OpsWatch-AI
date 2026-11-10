const assert = require('node:assert/strict');
const { randomUUID } = require('node:crypto');
const { setTimeout: sleep } = require('node:timers/promises');
const { chromium } = require('playwright');

const origin = process.env.OPSWATCH_E2E_URL ?? 'http://127.0.0.1:18084';
const loki = process.env.OPSWATCH_E2E_LOKI_URL ?? 'http://127.0.0.1:13100';
const bootstrapToken = process.env.OPSWATCH_BOOTSTRAP_TOKEN;

async function seedLoki() {
 const label = randomUUID();
 const line = 'OpsWatch E2E ' + label;
 const deadline = Date.now() + 45_000;
 while (Date.now() < deadline) {
  const ready = await fetch(loki + '/ready', { signal: AbortSignal.timeout(3000) }).catch(() => null);
  if (ready?.ok) {
   const time = (BigInt(Date.now() - 1000) * 1000000n).toString();
   const response = await fetch(loki + '/loki/api/v1/push', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ streams: [{ stream: { service_name: label }, values: [[time, line]] }] }),
    signal: AbortSignal.timeout(3000),
   });
   if (response.ok) return { label, line };
   throw new Error('Loki rejected test log with HTTP ' + response.status);
  }
  await sleep(500);
 }
 throw new Error('Loki did not become ready');
}

async function main() {
 assert.ok(bootstrapToken, 'Set OPSWATCH_BOOTSTRAP_TOKEN for a fresh test installation');
 const status = await fetch(origin + '/api/setup/status');
 assert.deepEqual(await status.json(), { initialized: false }, 'Use a fresh, isolated Compose project');
 const sample = await seedLoki();
 const browser = await chromium.launch({ executablePath: process.env.OPSWATCH_E2E_CHROME });
 try {
  const page = await browser.newPage();
  page.setDefaultTimeout(15000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  const title = name => page.getByRole('heading', { name, exact: true }).waitFor();
  const button = name => page.getByRole('button', { name, exact: true });
  const link = name => page.getByRole('link', { name, exact: true });
  const field = name => page.getByLabel(name, { exact: true });
  await page.goto(origin);
  await button('Continuar').click();
  await field('Nome').fill('Admin E2E');
  await field('E-mail').fill('admin@example.test');
  await field('Senha').fill('long password for browser testing');
  await field('Confirmar senha').fill('long password for browser testing');
  await field('Código de instalação').fill(bootstrapToken);
  await button('Criar administrador').click();
  await title('Visão geral');

  async function addSource(name, kind, endpoint) {
   await page.goto(origin + '/data-sources/new');
   await field('Nome da fonte').fill(name);
   await field('Tipo').selectOption(kind);
   if (kind === 'prometheus') {
    await field('URL base').fill('http://169.254.169.254');
    await button('Salvar fonte').click();
    await page.getByRole('alert').filter({ hasText: 'não está autorizado' }).waitFor();
   }
   await field('URL base').fill(endpoint);
   await button('Salvar fonte').click();
   await title(name);
   await button('Testar conexão').click();
   await page.getByRole('status').filter({ hasText: 'Conexão validada' }).waitFor();
   return page.url();
  }

  const promPage = await addSource('Prometheus E2E', 'prometheus', 'http://prometheus:9090');
  await addSource('Loki E2E', 'loki', 'http://loki:3100');
  await page.goto(origin + '/services/new');
  await field('Nome do serviço').fill('Checkout E2E');
  await field('Ambiente').fill('Teste');
  await field('Fonte Prometheus').selectOption({ label: 'Prometheus E2E' });
  await field('Valor do label Prometheus').fill('opswatch-e2e');
  await field('Fonte Loki').selectOption({ label: 'Loki E2E' });
  await field('Valor do label Loki').fill(sample.label);
  await button('Salvar serviço').click();
  await title('Checkout E2E');
  const servicePage = page.url();
  await page.getByRole('img', { name: 'Gráfico da métrica up' }).waitFor();
  await page.getByText(sample.line, { exact: true }).waitFor();
  await field('Período').selectOption('15m');
  await page.getByText(sample.line, { exact: true }).waitFor();
  const refreshed = page.waitForResponse(response => response.url().includes('kind=prometheus&range=15m') && response.ok());
  await button('Atualizar telemetria').click();
  const payload = await (await refreshed).json();
  assert.ok(payload.points.some(point => point.value === 1), 'Expected a sample from the live Prometheus target');

  await page.goto(promPage);
  await field('Fonte ativada').uncheck();
  await button('Salvar fonte').click();
  await page.getByRole('status').filter({ hasText: 'Fonte salva' }).waitFor();
  await page.goto(servicePage);
  await page.getByRole('alert').filter({ hasText: 'fonte vinculada está desativada' }).waitFor();
  await page.getByText(sample.line, { exact: true }).waitFor();

  await link('Editar serviço').click();
  await field('Descrição').fill('Atualizado no navegador.');
  await button('Salvar serviço').click();
  await page.getByText('Atualizado no navegador.', { exact: true }).waitFor();
  await button('Arquivar serviço').click();
  await page.getByRole('status').filter({ hasText: 'Serviço arquivado' }).waitFor();
  await link('Voltar aos serviços').click();
  await title('Serviços');
  await field('Mostrar arquivados').check();
  await link('Checkout E2E').click();
  await button('Reativar serviço').click();
  await page.getByText(sample.line, { exact: true }).waitFor();
  await page.reload();
  await page.getByText(sample.line, { exact: true }).waitFor();

  await page.goto(origin + '/services/invalid-id');
  await title('Serviço não encontrado');
  await page.goto(origin + '/demo/overview');
  await page.getByText('Modo demonstração · dados fictícios.', { exact: false }).first().waitFor();
  await link('Abrir instalação real').click();
  await title('Visão geral');
  assert.deepEqual(errors, []);
  console.log('E2E passou com PostgreSQL, Prometheus e Loki reais.');
 } finally {
  await browser.close();
 }
}

main().catch(error => {
 console.error(error);
 process.exitCode = 1;
});

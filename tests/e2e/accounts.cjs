const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const { chromium } = require('playwright');

const origin = process.env.OPSWATCH_E2E_URL ?? 'http://127.0.0.1:18087';
const project = process.env.OPSWATCH_E2E_PROJECT ?? 'opswatch-ai-check';
const email = 'admin@example.test';
const original = 'long password for browser testing';
const recovered = 'operator reset browser fixture password';
const secret = 'rotated-selfhost-fixture-provider-credential';

function recoverArgs(action) {
 return ['compose','-f','compose.yaml','-f','tests/e2e/incidents.compose.yaml','-f','tests/e2e/ai.compose.yaml','-p',project,
  'exec','-T','opswatch','opswatch','recover',action,email];
}

async function login(page, address, password) {
 await page.goto(origin + '/login');
 await page.getByLabel('E-mail', { exact: true }).fill(address);
 await page.getByLabel('Senha', { exact: true }).fill(password);
 await page.getByRole('button', { name: 'Entrar', exact: true }).click();
 await page.getByRole('heading', { name: 'Visão geral', exact: true }).waitFor();
}

async function main() {
 const browser = await chromium.launch({ executablePath: process.env.OPSWATCH_E2E_CHROME });
 try {
  const admin = await browser.newPage();
  const member = await browser.newPage();
  await login(admin, email, original);
  await admin.getByRole('link', { name: 'Usuários' }).click();
  const own = admin.locator('details').filter({ hasText: 'Você' });
  await own.locator('summary').click();
  await own.getByLabel('Estado').selectOption('disabled');
  await own.getByRole('button', { name: 'Salvar alterações' }).click();
  await own.getByRole('alert').getByText('Mantenha pelo menos um administrador ativo.').waitFor();
  await admin.getByLabel('Nome', { exact: true }).fill('Pessoa Fixture');
  await admin.getByLabel('E-mail', { exact: true }).fill('member@example.test');
  await admin.getByLabel('Senha inicial').fill('initial member fixture password');
  await admin.getByRole('button', { name: 'Criar usuário' }).click();
  const editor = admin.locator('details').filter({ hasText: 'Pessoa Fixture' });
  await editor.locator('summary').click();
  await login(member, 'member@example.test', 'initial member fixture password');
  assert.equal((await member.request.get(origin + '/api/admin/users')).status(), 403);
  await editor.getByLabel('Papel').selectOption('Member');
  await editor.getByRole('button', { name: 'Salvar alterações' }).click();
  await editor.getByRole('status').waitFor();
  assert.equal((await member.request.get(origin + '/api/auth/session')).status(), 401);

  await login(member, 'member@example.test', 'initial member fixture password');
  await member.getByRole('link', { name: 'Minha senha' }).click();
  await member.getByLabel('Senha atual').fill('initial member fixture password');
  await member.getByLabel('Nova senha').fill('changed member fixture password');
  await member.getByRole('button', { name: 'Alterar senha' }).click();
  await member.waitForURL('**/login');
  await login(member, 'member@example.test', 'changed member fixture password');

  const token = execFileSync('docker', recoverArgs('issue'), { encoding: 'utf8', stdio: ['ignore','pipe','pipe'] }).trim();
  assert.equal(token.length, 43);
  const reset = () => spawnSync('docker', recoverArgs('reset'), {
   input: token + '\n' + recovered + '\n', encoding: 'utf8', stdio: ['pipe','pipe','pipe'],
  });
  assert.equal(reset().status, 0, 'operator password reset should succeed');
  assert.equal(reset().status, 1, 'recovery token should be single use');
  assert.equal((await admin.request.get(origin + '/api/auth/session')).status(), 401);
  await login(admin, email, recovered);

  const draft = { name: 'Restore fixture provider', kind: 'openrouter', model: 'openrouter/free', enabled: false,
   priority: 100, apiKey: 'initial-selfhost-fixture-provider-credential' };
  const headers = { Origin: origin };
  const created = await admin.request.post(origin + '/api/ai/providers', { headers, data: draft });
  assert.equal(created.status(), 201);
  const { id, version } = await created.json();
  const path = origin + '/api/ai/providers/' + id;
  const rotated = await admin.request.put(path, { headers, data: { ...draft, version, apiKey: secret } });
  assert.equal(rotated.status(), 200);
  const record = await rotated.json();
  assert.equal(record.hasKey, true);
  assert.equal(Object.hasOwn(record, 'apiKey'), false);
  assert.equal(Object.hasOwn(record, 'secret'), false);
  assert.equal((await admin.request.post(path + '/test', { headers })).status(), 403, 'local-only must block an external test');
  console.log('E2E passou: contas, último administrador, revogação, troca de senha, recuperação CLI e credencial cifrada.');
 } finally {
  await browser.close();
 }
}

main().catch(error => { console.error(error); process.exitCode = 1; });

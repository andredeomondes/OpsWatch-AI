const assert = require('node:assert/strict');
const { randomBytes } = require('node:crypto');
const { readFileSync } = require('node:fs');
const https = require('node:https');
const { chromium } = require('playwright');

const origin = process.env.OPSWATCH_PILOT_ACCESS_URL;
const httpOrigin = process.env.OPSWATCH_PILOT_ACCESS_HTTP_URL;
const phase = process.argv[2];
assert.match(origin ?? '', /^https:\/\/127\.0\.0\.1:[1-9][0-9]{3,4}$/);
assert.match(httpOrigin ?? '', /^http:\/\/127\.0\.0\.1:[1-9][0-9]{3,4}$/);
assert.ok(['denied', 'allowed'].includes(phase));
const ca = readFileSync(process.env.OPSWATCH_PILOT_ACCESS_CA);
const asset = '/opswatch-icon-transparent.png';
const licenses = '/third-party-licenses.html';

function request(path, headers = {}) {
 return new Promise((resolve, reject) => {
  const req = https.get(origin + path, { ca, headers, signal: AbortSignal.timeout(5000) }, response => {
   response.resume();
   response.on('end', () => resolve(response.statusCode));
   response.on('error', reject);
  });
  req.on('error', reject);
 });
}

async function main() {
 if (phase === 'denied') {
  for (const path of ['/', '/login', '/setup', '/api/setup/status', '/api/auth/session', '/demo/overview', asset, licenses]) {
   assert.equal(await request(path, { 'X-Forwarded-For': '127.0.0.1', 'X-Real-IP': '127.0.0.1', Forwarded: 'for=127.0.0.1' }), 403, path);
  }
  const acme = await fetch(httpOrigin + '/.well-known/acme-challenge/pilot-fixture', { signal: AbortSignal.timeout(5000) });
  assert.equal(acme.status, 200);
  assert.equal(await acme.text(), 'local-acme-path-fixture');
  const redirect = await fetch(httpOrigin + '/login', { redirect: 'manual', signal: AbortSignal.timeout(5000) });
  assert.equal(redirect.status, 308);
  assert.equal(redirect.headers.get('location'), origin + '/login');
  console.log('Denied: HTTPS routes return 403; HTTP redirects and ACME remains available.');
  return;
 }

 for (const path of ['/', '/login', '/setup', '/api/setup/status', '/demo/overview', asset, licenses]) {
  assert.equal(await request(path), 200, path);
 }
 assert.equal(await request('/api/auth/session'), 401);
 const token = process.env.OPSWATCH_BOOTSTRAP_TOKEN;
 assert.ok(token?.length >= 32, 'Use an isolated installation bootstrap token');
 const email = 'pilot-access@example.test';
 const password = randomBytes(24).toString('hex');
 const browser = await chromium.launch({ executablePath: process.env.OPSWATCH_E2E_CHROME });
 try {
  // Node verified the test CA above. This browser exception is limited to this loopback fixture.
  const context = await browser.newContext({ ignoreHTTPSErrors: true });
  const page = await context.newPage();
  const bootstrap = await page.request.post(origin + '/api/setup/bootstrap', {
   headers: { Origin: origin },
   data: { name: 'Operador do piloto', email, password, bootstrapToken: token },
  });
  assert.equal(bootstrap.status(), 201);
  await context.clearCookies();
  await page.goto(origin + '/login', { waitUntil: 'domcontentloaded' });
  await page.getByLabel('E-mail', { exact: true }).fill(email);
  await page.getByLabel('Senha', { exact: true }).fill(password);
  await page.getByRole('button', { name: 'Entrar', exact: true }).click();
  await page.getByRole('heading', { name: 'Visão geral', exact: true }).waitFor();
  const session = await page.request.get(origin + '/api/auth/session');
  assert.equal(session.status(), 200);
  assert.equal((await session.json()).email, email);
  const cookie = (await context.cookies(origin)).find(entry => entry.name.startsWith('__Host-'));
  assert.ok(cookie?.secure && cookie.httpOnly && cookie.sameSite === 'Strict');
  await page.getByRole('link', { name: 'Licenças de terceiros', exact: true }).click();
  await page.getByRole('heading', { name: 'Licenças de terceiros', exact: true }).waitFor();
  await page.goto(origin + '/demo/overview', { waitUntil: 'domcontentloaded' });
  await page.getByText('Modo demonstração · dados fictícios.', { exact: false }).first().waitFor();
  assert.equal((await page.request.get(origin + '/api/auth/session')).status(), 200);
  console.log('Allowed: verified TLS, OpsWatch login, secure session, demo, assets and licenses.');
 } finally {
  await browser.close();
 }
}

main().catch(error => { console.error(error); process.exitCode = 1; });

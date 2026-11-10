const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const { createHash } = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');
const https = require('node:https');
const { setTimeout: sleep } = require('node:timers/promises');
const { chromium } = require('playwright');

const source = process.env.OPSWATCH_E2E_PROJECT;
const sourceURL = process.env.OPSWATCH_E2E_URL;
const target = process.env.OPSWATCH_PILOT_TARGET_PROJECT;
const targetURL = 'https://127.0.0.1:' + (process.env.OPSWATCH_PILOT_HTTPS_PORT ?? '18522');
const targetEnv = { ...process.env, OPSWATCH_PORT: process.env.OPSWATCH_PILOT_TARGET_PORT ?? '18523', OPSWATCH_ORIGIN: targetURL };
const sourceFiles = ['compose.yaml', 'ops/compose.pilot.yaml', 'tests/e2e/incidents.compose.yaml', 'tests/e2e/ai.compose.yaml'];
const targetFiles = ['compose.yaml', 'ops/compose.pilot.yaml', 'tests/e2e/ai.compose.yaml', 'tests/e2e/pilot.compose.yaml'];
const tables = ['schema_migrations', 'local_users', 'local_sessions', 'admin_recovery_tokens', 'account_security_events',
 'services', 'incident_history', 'incidents', 'investigations', 'investigation_events', 'investigation_evidence',
 'investigation_checkpoints', 'investigation_reports', 'ai_providers', 'ai_attempts', 'ai_settings', 'investigation_privacy'];
let cookie;
const ownedProjects = new Set();

function docker(args, env = process.env, input) {
 return execFileSync('docker', args, { env, input, maxBuffer: 32 << 20, timeout: 180000, stdio: ['pipe', 'pipe', 'pipe'] });
}

function compose(project, files, args, env = process.env) {
 return docker(['compose', '-p', project, ...files.flatMap(file => ['-f', file]), ...args], env).toString().trim();
}

function sql(project, text) {
 return docker(['exec', '-i', project + '-postgres-1', 'psql', '-h', '127.0.0.1', '-XAt', '-v', 'ON_ERROR_STOP=1', '-U', 'opswatch', '-d', 'opswatch'],
  process.env, text).toString().trim();
}

function snapshot(project) {
 const result = {};
 for (const table of tables) {
  const [count, digest] = sql(project, `SELECT count(*),md5(coalesce(string_agg(to_jsonb(t)::text,',' ORDER BY to_jsonb(t)::text),'')) FROM ${table} t;`).split('|');
  result[table] = { count: Number(count), digest };
 }
 return result;
}

async function api(route, data) {
 const response = await fetch(sourceURL + '/api/' + route, {
  method: data ? 'POST' : 'GET', headers: { Origin: sourceURL, ...(cookie && { Cookie: cookie }), ...(data && { 'Content-Type': 'application/json' }) },
  body: data && JSON.stringify(data), signal: AbortSignal.timeout(8000), redirect: 'error',
 });
 assert.ok(response.ok, route + ' HTTP ' + response.status);
 if (route === 'auth/login') cookie = response.headers.get('set-cookie')?.split(';')[0];
 return response.json();
}

async function until(check, label, seconds = 60) {
 const end = Date.now() + seconds * 1000;
 while (Date.now() < end) {
  const value = await check();
  if (value) return value;
  await sleep(500);
 }
 throw new Error('Tempo excedido: ' + label);
}

function trustedTLS(cert) {
 return new Promise((resolve, reject) => {
  const request = https.get(targetURL + '/api/readyz', { ca: cert, rejectUnauthorized: true, timeout: 5000 }, response => {
   response.resume();
   response.on('end', () => response.statusCode === 200 ? resolve(true) : reject(new Error('TLS readiness ' + response.statusCode)));
  });
  request.on('timeout', () => request.destroy(new Error('TLS timeout')));
  request.on('error', reject);
 });
}

async function main() {
 assert.equal(process.env.OPSWATCH_PILOT_ISOLATED, '1');
 for (const project of [source, target]) assert.match(project ?? '', /^opswatch-pilot-test-[a-z0-9-]+$/);
 assert.notEqual(source, target);
 assert.match(sourceURL ?? '', /^http:\/\/127\.0\.0\.1:[1-9][0-9]{3,4}$/);
 for (const port of [process.env.OPSWATCH_PILOT_HTTPS_PORT ?? '18522', process.env.OPSWATCH_PILOT_TARGET_PORT ?? '18523',
  process.env.OPSWATCH_PILOT_HTTP_PORT ?? '18524']) {
  assert.match(port, /^[1-9][0-9]{0,4}$/);
  assert.ok(Number(port) <= 65535);
 }
 assert.ok(process.env.OPSWATCH_AI_KEY && process.env.OPSWATCH_IMAGE);
 assert.equal(docker(['ps', '-a', '--filter', 'label=com.docker.compose.project=' + target, '-q']).toString().trim(), '', 'Target project must be new');
 assert.equal(docker(['volume', 'ls', '--filter', 'label=com.docker.compose.project=' + target, '-q']).toString().trim(), '', 'Target volumes must be new');
 assert.equal(docker(['port', source + '-opswatch-1', '8080/tcp']).toString().trim(), new URL(sourceURL).host);
 const [database] = JSON.parse(docker(['inspect', source + '-postgres-1']).toString());
 assert.equal(database.Config.Labels['com.docker.compose.project'], source);
 const dataMount = database.Mounts.find(item => item.Destination === '/var/lib/postgresql/data');
 assert.equal(dataMount?.Type, 'volume');
 assert.equal(dataMount.Name, source + '_opswatch_db');
 assert.equal(docker(['volume', 'inspect', dataMount.Name, '--format', '{{index .Labels "com.docker.compose.project"}}']).toString().trim(), source);
 const [application] = JSON.parse(docker(['inspect', source + '-opswatch-1']).toString());
 assert.equal(application.Config.Labels['com.docker.compose.project'], source);
 for (const value of ['PGHOST=postgres', 'PGDATABASE=opswatch', 'PGUSER=opswatch']) assert.ok(application.Config.Env.includes(value));
 assert.ok(!database.Config.Env.some(value => value.startsWith('PGHOST=') || value.startsWith('PGSERVICE=')));
 assert.deepEqual(await api('setup/status'), { initialized: false });
 assert.equal(sql(source, 'SELECT (SELECT count(*) FROM local_users)+(SELECT count(*) FROM services)+(SELECT count(*) FROM incidents)+(SELECT count(*) FROM investigations);'), '0');
 ownedProjects.add(source);
 const record = { sourceCommit: execFileSync('git', ['rev-parse', 'HEAD'], { encoding: 'utf8' }).trim(),
  imageId: application.Image };
 for (const script of ['ai.cjs', 'accounts.cjs']) {
  const seeded = spawnSync(process.execPath, [path.join('tests/e2e', script)], { env: process.env, stdio: 'inherit', timeout: 240000 });
  assert.equal(seeded.status, 0, script);
 }
 const password = 'operator reset browser fixture password';
 await api('auth/login', { email: 'admin@example.test', password });
 await api('services', { name: 'Pilot Recovery Fixture', environment: 'synthetic', description: '', bindings: [] });
 const headers = { 'Content-Type': 'application/json', Authorization: 'Bearer ' + process.env.OPSWATCH_ALERTMANAGER_TOKEN };
 const ingested = await fetch(sourceURL + '/api/webhooks/alertmanager', { method: 'POST', headers, body: JSON.stringify({
  version: '4', status: 'firing', alerts: [{ fingerprint: 'PilotRecoveryFixture', status: 'firing', startsAt: new Date(Date.now() - 1000).toISOString(),
   labels: { alertname: 'PilotRecoveryFixture', service: 'Pilot Recovery Fixture', environment: 'synthetic', severity: 'warning' },
   annotations: { summary: 'Synthetic job for restoration' } }],
 }) });
 assert.ok(ingested.ok);
 const incident = (await api('incidents')).items.find(item => item.serviceName === 'Pilot Recovery Fixture');
 assert.ok(incident);
 // Choose the already-verified local fixture route through the normal admin API.
 const settings = await api('ai/settings');
 const secondary = (await api('ai/providers')).find(item => item.endpoint === 'http://ai-mock:8099/secondary');
 assert.ok(secondary?.verifiedAt);
 const configured = await fetch(sourceURL + '/api/ai/settings', { method: 'PUT', headers: { Origin: sourceURL, Cookie: cookie, 'Content-Type': 'application/json' },
  body: JSON.stringify({ ...settings, strategy: 'manual', manualProviderId: secondary.id }) });
 assert.ok(configured.ok);
 const job = await api('investigations', { incidentId: incident.id });
 await until(async () => (await api('investigations/' + job.id + '/analysis')).attempts.some(item => item.outcome === 'reserved'), 'source job reserved');
 const checkpoints = await api('investigations/' + job.id + '/progress');
 const evidence = await api('investigations/' + job.id + '/evidence');
 assert.equal(checkpoints.length, 7);
 const reportJob = (await api('investigations')).items.find(item => ['Completed', 'Inconclusive'].includes(item.status));
 const completedReport = await api('investigations/' + reportJob.id + '/analysis');
 compose(source, sourceFiles, ['stop', 'opswatch']);
 const seedScript = fs.readFileSync('tests/e2e/backup-restore.sh', 'utf8').replaceAll('\r\n', '\n');
 docker(['exec', '-i', source + '-postgres-1', 'sh', '-s'], process.env, seedScript);
 const original = snapshot(source);
 const snapshotAt = Date.now();
 const dumpStart = performance.now();
 const dump = docker(['exec', source + '-postgres-1', 'pg_dump', '-h', '127.0.0.1', '-U', 'opswatch', '-d', 'opswatch', '-Fc', '--no-owner', '--no-acl']);
 record.dumpMs = Math.round(performance.now() - dumpStart);
 record.dumpBytes = dump.length;
 record.dumpSha256 = createHash('sha256').update(dump).digest('hex');
 const directory = fs.mkdtempSync(path.resolve('tmp/pilot-recovery-'));
 fs.writeFileSync(path.join(directory, 'snapshot.dump'), dump, { mode: 0o600 });
 sql(source, `INSERT INTO incident_history(incident_id,kind,detail) VALUES (${incident.id},'note','POST_SNAPSHOT_SENTINEL');`);
 const recoveryStart = performance.now();
 ownedProjects.add(target);
 compose(target, targetFiles, ['up', '-d', '--no-build', '--wait', 'postgres', 'ai-mock'], targetEnv);
 assert.equal(sql(target, "SELECT count(*) FROM pg_tables WHERE schemaname='public';"), '0');
 const restoreStart = performance.now();
 docker(['exec', '-i', target + '-postgres-1', 'pg_restore', '-h', '127.0.0.1', '-U', 'opswatch', '-d', 'opswatch', '--exit-on-error', '--single-transaction', '--no-owner', '--no-acl'], targetEnv, dump);
 record.restoreMs = Math.round(performance.now() - restoreStart);
 assert.deepEqual(snapshot(target), original);
 assert.equal(sql(target, "SELECT count(*) FROM incident_history WHERE detail='POST_SNAPSHOT_SENTINEL';"), '0');
 record.rows = Object.fromEntries(Object.entries(original).map(([name, item]) => [name, item.count]));
 // Expire only copied credentials before opening the isolated application.
 sql(target, "UPDATE local_sessions SET expires_at=now()-interval '1 second'; UPDATE admin_recovery_tokens SET expires_at=now()-interval '1 second';");
 assert.equal(sql(target, "SELECT count(*) FROM local_sessions WHERE expires_at>now();"), '0');
 const cert = fs.readFileSync(path.join(process.env.OPSWATCH_PILOT_TLS_DIR, 'cert.pem'));
 compose(target, targetFiles, ['up', '-d', '--no-build', '--wait', '--wait-timeout', '90'], targetEnv);
  assert.equal(docker(['inspect', target + '-opswatch-1', '--format', '{{.Image}}']).toString().trim(), record.imageId);
  for (const name of ['opswatch', 'pilot-proxy']) {
   const bindings = JSON.parse(docker(['inspect', target + '-' + name + '-1', '--format', '{{json .HostConfig.PortBindings}}']).toString());
   for (const published of Object.values(bindings ?? {}).flat()) assert.equal(published.HostIp, '127.0.0.1');
  }
  for (const name of ['postgres', 'ai-mock']) {
   const bindings = JSON.parse(docker(['inspect', target + '-' + name + '-1', '--format', '{{json .HostConfig.PortBindings}}']).toString());
   assert.equal(Object.keys(bindings ?? {}).length, 0);
  }
 await trustedTLS(cert);
  const httpOrigin = 'http://127.0.0.1:' + (process.env.OPSWATCH_PILOT_HTTP_PORT ?? '18524');
  const challenge = await fetch(httpOrigin + '/.well-known/acme-challenge/pilot-fixture');
  assert.equal(challenge.status, 200);
  assert.equal(await challenge.text(), 'local-acme-path-fixture');
  assert.equal((await fetch(httpOrigin + '/api/readyz', { redirect: 'manual' })).status, 308);
 record.readyMs = Math.round(performance.now() - recoveryStart);
 const browser = await chromium.launch({ executablePath: process.env.OPSWATCH_E2E_CHROME });
 try {
  // The private test CA is trusted explicitly in trustedTLS. Browser bypass is restricted to this fixture.
  const page = await browser.newPage({ ignoreHTTPSErrors: true });
  assert.equal((await page.request.get(targetURL + '/api/admin/users')).status(), 401);
  const ready = await page.request.get(targetURL + '/api/readyz');
  assert.equal(ready.headers()['strict-transport-security'], 'max-age=31536000');
  await page.goto(targetURL);
  await page.getByLabel('E-mail', { exact: true }).fill('admin@example.test');
  await page.getByLabel('Senha', { exact: true }).fill(password);
  await page.getByRole('button', { name: 'Entrar', exact: true }).click();
  await page.getByRole('heading', { name: 'Visão geral', exact: true }).waitFor();
  const cookies = await page.context().cookies();
  assert.ok(cookies.some(item => item.name.startsWith('__Host-') && item.secure && item.httpOnly && item.sameSite === 'Strict'));
  assert.equal((await page.request.post(targetURL + '/api/sources/1/test', {
   headers: { Origin: 'https://wrong.example.test', 'X-Forwarded-For': '1.2.3.4' },
  })).status(), 403);
  const request = async route => {
   const response = await page.request.get(targetURL + '/api/' + route);
   assert.ok(response.ok(), route);
   return response.json();
  };
  const restoredIncident = await request('incidents/' + incident.id);
  assert.deepEqual(await request('investigations/privacy'), { localOnly: true, allowExternal: false });
  const restoredProviders = await request('ai/providers');
  const encrypted = restoredProviders.find(item => item.name === 'Restore fixture provider');
  assert.ok(encrypted?.hasKey);
  assert.equal(Object.hasOwn(encrypted, 'apiKey'), false);
  assert.equal(Object.hasOwn(encrypted, 'secret'), false);
  assert.equal(restoredIncident.title, incident.title);
  await page.goto(targetURL + '/incidents/' + incident.id);
  await page.getByRole('heading', { name: '#' + incident.id + ' · ' + incident.title, exact: true }).waitFor();
  assert.deepEqual(await request('investigations/' + reportJob.id + '/analysis'), completedReport);
  await until(async () => (await request('investigations/' + job.id + '/analysis')).report, 'restored job report', 90);
  assert.deepEqual((await request('investigations/' + job.id + '/progress')).slice(0, 7), checkpoints);
  assert.deepEqual(await request('investigations/' + job.id + '/evidence'), evidence);
  const final = await request('investigations/' + job.id + '/analysis');
  assert.equal(final.attempts.filter(item => item.outcome === 'completed').length, 1);
  assert.ok(final.attempts.some(item => item.outcome === 'interrupted'));
  assert.equal((await request('investigations/' + job.id + '/progress')).length, 8);
  record.usableMs = Math.round(performance.now() - recoveryStart);
  record.snapshotAgeAtUsableMs = Date.now() - snapshotAt;
  record.preSnapshotRowsLost = 0;
  record.postSnapshotNotesAbsent = 1;
  record.tls = 'private test certificate; public HTTPS pending';
  console.log(JSON.stringify(record));
  fs.writeFileSync(path.join(directory, 'metrics.json'), JSON.stringify(record, null, 2));
 } finally {
  await browser.close();
 }
}

main().catch(error => {
 console.error(error.message);
 if (error.stderr) console.error(String(error.stderr).slice(-1200));
 process.exitCode = 1;
}).finally(() => {
 for (const project of ownedProjects) {
  try {
   const containers = docker(['ps', '--filter', 'label=com.docker.compose.project=' + project, '-q']).toString().trim().split('\n').filter(Boolean);
   if (containers.length) docker(['stop', ...containers]);
  } catch {
   console.error('Could not stop isolated fixture containers for ' + project);
   process.exitCode = 1;
  }
 }
});

const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const { setTimeout: sleep } = require('node:timers/promises');
const { chromium } = require('playwright');

const origin = process.env.OPSWATCH_E2E_URL ?? 'http://127.0.0.1:18085';
const sender = process.env.OPSWATCH_E2E_ALERTMANAGER_URL ?? 'http://127.0.0.1:19093';
const project = process.env.OPSWATCH_E2E_PROJECT ?? 'opswatch-incident-check';

async function eventually(check, description) {
 const deadline = Date.now() + 30000;
 while (Date.now() < deadline) {
  if (await check()) return;
  await sleep(500);
 }
 throw new Error('Timeout: ' + description);
}

async function ready(url) {
 return Boolean((await fetch(url,{signal:AbortSignal.timeout(1500)}).catch(()=>null))?.ok);
}

async function notify(alerts) {
 const response = await fetch(sender + '/api/v2/alerts', {
  method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(alerts),
  signal:AbortSignal.timeout(5000),
 });
 assert.ok(response.ok, 'Alertmanager rejected fixture with HTTP ' + response.status);
}

async function restart(service) {
 execFileSync('docker',['compose','-f','compose.yaml','-f','tests/e2e/incidents.compose.yaml','-p',project,'restart',service],{stdio:'ignore'});
 await eventually(()=>ready(origin+'/api/readyz'),'OpsWatch after restart of '+service);
}

async function main() {
 assert.ok(process.env.OPSWATCH_BOOTSTRAP_TOKEN,'Set OPSWATCH_BOOTSTRAP_TOKEN');
 const setup = await fetch(origin+'/api/setup/status');
 assert.deepEqual(await setup.json(),{initialized:false},'Use a new local test project');
 await eventually(()=>ready(sender+'/-/ready'),'Alertmanager readiness');
 const anonymous=await fetch(origin+'/api/webhooks/alertmanager',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
 assert.equal(anonymous.status,401);
 const browser=await chromium.launch({executablePath:process.env.OPSWATCH_E2E_CHROME});
 try {
  const page=await browser.newPage();
  page.setDefaultTimeout(15000);
  const errors=[];
  page.on('pageerror',error=>errors.push(error.message));
  const heading=name=>page.getByRole('heading',{name,exact:true}).waitFor();
  const button=name=>page.getByRole('button',{name,exact:true});
  const link=name=>page.getByRole('link',{name,exact:true});
  const field=name=>page.getByLabel(name,{exact:true});
  const api=async path=>{
   const response=await page.request.get(origin+'/api/'+path);
   assert.equal(response.status(),200,path);
   return response.json();
  };

  await page.goto(origin);
  await button('Continuar').click();
  await field('Nome').fill('Admin E2E');
  await field('E-mail').fill('admin@example.test');
  await field('Senha').fill('long password for browser testing');
  await field('Confirmar senha').fill('long password for browser testing');
  await field('Código de instalação').fill(process.env.OPSWATCH_BOOTSTRAP_TOKEN);
  await button('Criar administrador').click();
  await heading('Visão geral');

  await link('Serviços').click();
  await link('Cadastrar serviço').click();
  await field('Nome do serviço').fill('Checkout E2E');
  await field('Ambiente').fill('Produção');
  await button('Salvar serviço').click();
  await heading('Checkout E2E');

  await link('Alertas').click();
  await link('Conectar Alertmanager').click();
  await heading('Conectar Alertmanager');
  await button('Adicionar mapeamento').click();
  await field('Valor do label de serviço 1').fill('checkout-e2e');
  await field('Valor do ambiente 1').fill('prod');
  await field('Serviço de destino 1').selectOption({label:'Checkout E2E · Produção'});
  await button('Salvar configuração').click();
  await page.getByRole('status').filter({hasText:'Configuração salva'}).waitFor();
  await button('Testar ingestão').click();
  await link('Abrir alerta de teste').click();
  await heading('OpsWatchIngestionTest');
  await page.getByText('Evento controlado de teste',{exact:true}).waitFor();
  assert.equal((await api('incidents')).items.length,0);

  const started=new Date(Date.now()-5000).toISOString();
  const alert=instance=>({
   labels:{alertname:'CheckoutUnhealthy',service:'checkout-e2e',environment:'prod',severity:'critical',instance},
   annotations:{summary:'O checkout está falhando.'},
   startsAt:started,
   endsAt:new Date(Date.now()+120000).toISOString(),
  });
  const a=alert('checkout-a'),b=alert('checkout-b');
  await notify([a,b]);
  await eventually(async()=>(await api('incidents')).items[0]?.activeAlerts===2,'two Alertmanager alerts in one incident');
  const {items}=await api('incidents');
  assert.equal(items.length,1);
  assert.equal(items[0].serviceName,'Checkout E2E');
  const id=items[0].id;
  await link('Incidentes').click();
  await link('#'+id+' · CheckoutUnhealthy').click();
  await heading('#'+id+' · CheckoutUnhealthy');

  await field('Novo status').selectOption('Investigating');
  await button('Alterar status').click();
  await page.locator('.detail-grid').getByText('Em investigação',{exact:true}).waitFor();
  await field('Responsável').selectOption({label:'Admin E2E'});
  await button('Salvar responsável').click();
  await page.locator('.detail-grid .detail-field').filter({hasText:/Responsável\s*Admin E2E/}).waitFor();
  await field('Nota').fill('Verificar a fila do checkout.');
  await button('Adicionar nota').click();
  await page.locator('.incident-timeline').getByText('Verificar a fila do checkout.',{exact:true}).waitFor();

  await notify([{...a,endsAt:new Date().toISOString()},b]);
  await eventually(async()=>(await api('incidents/'+id)).activeAlerts===1,'partial Alertmanager resolution');
  assert.equal((await api('incidents/'+id)).status,'Investigating');
  await notify([{...b,endsAt:new Date().toISOString()}]);
  await eventually(async()=>(await api('incidents/'+id)).status==='Resolved','final Alertmanager resolution');
  await button('Atualizar incidente').click();
  await page.locator('.detail-grid').getByText('Resolvido',{exact:true}).waitFor();
  await field('Novo status').selectOption('Closed');
  await button('Alterar status').click();
  await page.locator('.detail-grid').getByText('Encerrado',{exact:true}).waitFor();

  await restart('postgres');
  await restart('opswatch');
  await page.reload();
  await page.locator('.detail-grid').getByText('Encerrado',{exact:true}).waitFor();
  await page.locator('.incident-timeline').getByText('Verificar a fila do checkout.',{exact:true}).waitFor();
  assert.equal((await api('alerts?incidentId='+id)).items.length,2);
  await page.goto(origin+'/demo/overview');
  await page.getByText('Modo demonstração · dados fictícios.',{exact:false}).first().waitFor();
  assert.deepEqual(errors,[]);
  console.log('E2E passou: Alertmanager real, webhook, agrupamento, resolução parcial e final, ações na UI e persistência após reinício.');
 } finally {
  await browser.close();
 }
}

main().catch(error=>{console.error(error);process.exitCode=1;});

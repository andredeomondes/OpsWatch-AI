const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const { setTimeout: sleep } = require('node:timers/promises');
const { chromium } = require('playwright');

const origin = process.env.OPSWATCH_E2E_URL ?? 'http://127.0.0.1:18085';
const sender = process.env.OPSWATCH_E2E_ALERTMANAGER_URL ?? 'http://127.0.0.1:19093';
const project = process.env.OPSWATCH_E2E_PROJECT ?? 'opswatch-operations-check';

async function eventually(check, description) {
 const deadline = Date.now() + 30000;
 while (Date.now() < deadline) {
  if (await check()) return;
  await sleep(400);
 }
 throw new Error('Timeout: '+description);
}

async function ready(url) {
 return Boolean((await fetch(url,{signal:AbortSignal.timeout(1500)}).catch(()=>null))?.ok);
}

function compose(...args) {
 execFileSync('docker',['compose','-f','compose.yaml','-f','tests/e2e/incidents.compose.yaml','-p',project,...args],{stdio:'ignore'});
}

async function main() {
 const bootstrap=process.env.OPSWATCH_BOOTSTRAP_TOKEN;
 const token=process.env.OPSWATCH_ALERTMANAGER_TOKEN;
 assert.ok(bootstrap&&token,'Set the local bootstrap and webhook tokens');
 assert.deepEqual(await (await fetch(origin+'/api/setup/status')).json(),{initialized:false},'Use a fresh local Compose project');
 await eventually(()=>ready(sender+'/-/ready'),'Alertmanager readiness');
 const browser=await chromium.launch({executablePath:process.env.OPSWATCH_E2E_CHROME});
 try {
  const page=await browser.newPage();
  page.setDefaultTimeout(15000);
  const errors=[];
  page.on('pageerror',err=>errors.push(err.message));
  const button=name=>page.getByRole('button',{name,exact:true});
  const link=name=>page.getByRole('link',{name,exact:true});
  const field=name=>page.getByLabel(name,{exact:true});
  const title=name=>page.getByRole('heading',{name,exact:true}).waitFor();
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
  await field('Código de instalação').fill(bootstrap);
  await button('Criar administrador').click();
  await title('Visão geral');

  const malformed=await fetch(origin+'/api/webhooks/alertmanager',{
   method:'POST',headers:{'Content-Type':'application/json',Authorization:'Bearer '+token},body:'{}',
  });
  assert.equal(malformed.status,400);
  const start=new Date(Date.now()-5000).toISOString();
  const end=new Date(Date.now()+120000).toISOString();
  const payload=['a','b'].map(instance=>({
   labels:{alertname:'OperationsFailure',service:'checkout-missing',environment:'prod',instance,severity:'critical'},
   annotations:{summary:'Preserve this original annotation.'},startsAt:start,endsAt:end,
  }));
  const sent=await fetch(sender+'/api/v2/alerts',{
   method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload),signal:AbortSignal.timeout(5000),
  });
  assert.ok(sent.ok);
  await eventually(async()=>(await api('alerts?unlinked=true')).items.length===2,'two unlinked alerts');
  await link('Alertas').click();
  await link('Conectar Alertmanager').click();
  await title('Diagnóstico de ingestão');
  await page.getByText('Payload inválido',{exact:true}).waitFor();
  const diagnosis=await api('alerts/diagnostics');
  assert.equal(diagnosis.unlinked,2);
  assert.ok(diagnosis.lastDeliveryAt&&diagnosis.lastSuccessAt&&diagnosis.received>=2);
  await link('Ver alertas sem serviço (2)').click();
  assert.ok(await field('Mostrar apenas alertas sem serviço').isChecked());
  await page.getByRole('link',{name:'OperationsFailure',exact:true}).first().click();
  await page.getByText('Nenhum serviço ativo corresponde aos labels enviados.',{exact:true}).waitFor();
  await button('Reprocessar com mapeamentos').click();
  await page.getByRole('status').filter({hasText:'continua sem vínculo'}).waitFor();
  await link('Cadastrar novo serviço').click();
  await field('Nome do serviço').fill('checkout-missing');
  await field('Ambiente').fill('prod');
  await button('Salvar serviço').click();
  await title('OperationsFailure');
  await button('Associar serviço').click();
  await link('Abrir incidente').waitFor();
  await page.getByText(/Associado por Admin E2E/).waitFor();
  await link('Alertas').click();
  await field('Mostrar apenas alertas sem serviço').check();
  await link('OperationsFailure').click();
  await button('Reprocessar com mapeamentos').click();
  await link('Abrir incidente').click();
  await page.getByText('Alerta associado · Admin E2E',{exact:true}).first().waitFor();
  const {items}=await api('incidents');
  assert.equal(items.length,1);
  assert.equal(items[0].activeAlerts,2);
  await field('Novo status').selectOption('Investigating');
  await button('Alterar status').click();
  await page.locator('.detail-grid').getByText('Em investigação',{exact:true}).waitFor();
  await field('Responsável').selectOption({label:'Admin E2E'});
  await button('Salvar responsável').click();
  await page.locator('.detail-grid .detail-field').filter({hasText:/Responsável\s*Admin E2E/}).waitFor();

  await link('Notificações').click();
  await title('Notificações');
  await page.getByText(/Uma entrega autenticada do Alertmanager falhou/).waitFor();
  const feed=await api('notifications');
  for(const kind of ['incident_opened','incident_assigned','incident_status','integration_failed']){
   assert.ok(feed.items.some(item=>item.kind===kind),'Missing '+kind);
  }
  const first=page.getByRole('row').filter({hasText:'foi atribuído a você'});
  await first.getByRole('button',{name:'Marcar como lida'}).click();
  await first.getByText('Lida',{exact:true}).waitFor();

  compose('exec','-T','postgres','psql','-U','opswatch','-d','opswatch','-v','ON_ERROR_STOP=1','-c',`
   INSERT INTO alert_occurrences (fingerprint,starts_at,ends_at,status,name,labels,annotations,severity,received_at,retention_protected)
   VALUES ('e2e-expired',now()-interval '40 days',now()-interval '40 days','resolved','Expired fixture','{}','{}',0,now()-interval '40 days',false),
    ('e2e-evidence',now()-interval '40 days',now()-interval '40 days','resolved','Protected fixture','{}','{}',0,now()-interval '40 days',true);
   INSERT INTO webhook_deliveries (code,created_at) VALUES ('accepted',now()-interval '40 days');
   INSERT INTO internal_notifications (kind,message,created_at) VALUES ('fixture','Expired notification',now()-interval '40 days');
  `);
  await link('Retenção').click();
  await title('Retenção de dados');
  assert.equal(await field('Ativar limpeza periódica').isChecked(),false);
  await field('Alertas resolvidos sem vínculo (dias)').fill('7');
  await field('Eventos de entrega do webhook (dias)').fill('7');
  await field('Notificações internas (dias)').fill('7');
  await field('Ativar limpeza periódica').check();
  await button('Salvar política').click();
  await page.getByRole('status').filter({hasText:'Política salva'}).waitFor();
  compose('restart','opswatch');
  await eventually(()=>ready(origin+'/api/readyz'),'OpsWatch after restart');
  await eventually(async()=>(await api('settings/retention/audit')).items.some(row=>row.kind==='completed'),'retention worker audit');
  await page.reload();
  await page.getByText('Limpeza concluída',{exact:true}).waitFor();
  const {items:alerts}=await api('alerts');
  assert.ok(alerts.some(item=>item.name==='Protected fixture'));
  assert.ok(!alerts.some(item=>item.name==='Expired fixture'));
  assert.equal(alerts.filter(item=>item.incidentId===items[0].id).length,2);
  const audit=await api('settings/retention/audit');
  assert.deepEqual(audit.items.find(row=>row.kind==='completed').details,{alerts:1,deliveries:1,notifications:1});
  assert.deepEqual(errors,[]);
  console.log('E2E passou: diagnóstico, vínculo manual e automático, notificações, retenção e evidência preservada.');
 }finally{
  await browser.close();
 }
}

main().catch(err=>{console.error(err);process.exitCode=1;});

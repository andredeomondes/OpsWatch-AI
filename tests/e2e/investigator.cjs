const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const { randomUUID } = require('node:crypto');
const { setTimeout: sleep } = require('node:timers/promises');
const { chromium } = require('playwright');

const origin=process.env.OPSWATCH_E2E_URL??'http://127.0.0.1:18086';
const loki=process.env.OPSWATCH_E2E_LOKI_URL??'http://127.0.0.1:13100';
const sender=process.env.OPSWATCH_E2E_ALERTMANAGER_URL??'http://127.0.0.1:19093';
const project=process.env.OPSWATCH_E2E_PROJECT??'opswatch-investigation-check';

async function eventually(check,description,timeout=30000){
 const deadline=Date.now()+timeout;
 while(Date.now()<deadline){
  const value=await check();
  if(value)return value;
  await sleep(200);
 }
 throw new Error('Timeout: '+description);
}
async function ready(url){
 return Boolean((await fetch(url,{signal:AbortSignal.timeout(1500)}).catch(()=>null))?.ok);
}
function compose(...args){
 execFileSync('docker',['compose','-f','compose.yaml','-f','tests/e2e/observability.compose.yaml',
  '-f','tests/e2e/incidents.compose.yaml','-p',project,...args],{stdio:'ignore'});
}
async function post(url,body){
 const response=await fetch(url,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body),signal:AbortSignal.timeout(5000)});
 assert.ok(response.ok,url+' HTTP '+response.status);
}

async function main(){
 const bootstrap=process.env.OPSWATCH_BOOTSTRAP_TOKEN;
 assert.ok(bootstrap,'Set the local bootstrap token');
 assert.deepEqual(await(await fetch(origin+'/api/setup/status')).json(),{initialized:false},'Use a fresh local Compose project');
 await eventually(()=>ready(loki+'/ready'),'Loki readiness',45000);
 await eventually(()=>ready(sender+'/-/ready'),'Alertmanager readiness');
 const label=randomUUID();
 const logLine='Investigator E2E '+label+' token=never-store-this-token';
 await post(loki+'/loki/api/v1/push',{streams:[{stream:{service_name:label},
  values:[[(BigInt(Date.now()-1000)*1000000n).toString(),logLine]]}]});

 const browser=await chromium.launch({executablePath:process.env.OPSWATCH_E2E_CHROME});
 let lokiPaused=false;
 try{
  const page=await browser.newPage();
  page.setDefaultTimeout(15000);
  const errors=[];
  page.on('pageerror',error=>errors.push(error.message));
  const heading=name=>page.getByRole('heading',{name,exact:true}).waitFor();
  const button=name=>page.getByRole('button',{name,exact:true});
  const link=name=>page.getByRole('link',{name,exact:true});
  const field=name=>page.getByLabel(name,{exact:true});
  const api=async (path,options={})=>{
   const response=await page.request.fetch(origin+'/api/'+path,options);
   assert.ok(response.ok(),path+' HTTP '+response.status());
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
  await heading('Visão geral');

  const configure=async (path,data)=>api(path,{method:'POST',headers:{Origin:origin},data});
  const prom=await configure('sources',{name:'Prometheus E2E',kind:'prometheus',endpoint:'http://prometheus:9090',timeoutSeconds:5,enabled:true});
  const logs=await configure('sources',{name:'Loki E2E',kind:'loki',endpoint:'http://loki:3100',timeoutSeconds:5,enabled:true});
  await configure('services',{name:'Checkout Investigator',environment:'prod',description:'',bindings:[
   {kind:'prometheus',sourceId:prom.id,labelName:'job',labelValue:'opswatch-e2e',metricName:'up'},
   {kind:'loki',sourceId:logs.id,labelName:'service_name',labelValue:label,metricName:''},
  ]});
  await post(sender+'/api/v2/alerts',[{
   labels:{alertname:'InvestigatorFailure',service:'Checkout Investigator',environment:'prod',severity:'warning'},
   annotations:{summary:'Checkout degraded. api_key=private-fixture-key'},
   startsAt:new Date(Date.now()-2000).toISOString(),endsAt:new Date(Date.now()+120000).toISOString(),
  }]);
  const incident=await eventually(async()=> (await api('incidents')).items[0],'incident from Alertmanager');
  compose('pause','loki');
  lokiPaused=true;
  await page.goto(origin+'/incidents/'+incident.id);
  await button('Iniciar investigação').click();
  await page.waitForURL('**/investigations/*');
  const id=page.url().split('/').at(-1);
  await heading('Investigação #'+id);
  const metric=await eventually(async()=>{
   const [progress,state]=await Promise.all([api('investigations/'+id+'/progress'),api('investigations/'+id)]);
   return state.step===4&&state.status==='Running'&&progress.find(checkpoint=>checkpoint.step===3);
  },'metric checkpoint while Loki query is running');

  compose('restart','opswatch');
  await eventually(()=>ready(origin+'/api/readyz'),'OpsWatch restarted');
  compose('unpause','loki');
  lokiPaused=false;
  await page.reload();
  await page.locator('.detail-grid').getByText('Aguardando provedor',{exact:true}).waitFor();
  await heading('Métrica · Prometheus E2E');
  await heading('Log · Loki E2E');
  await heading('Alerta · Alertmanager');
  const progress=await api('investigations/'+id+'/progress');
  assert.equal(progress.length,7);
  assert.equal(progress.find(value=>value.step===3).createdAt,metric.createdAt);
  const events=await api('investigations/'+id+'/events');
  assert.equal(events.items.filter(event=>event.step===3&&event.kind==='started').length,1);
  assert.ok(events.items.some(event=>event.step===4&&['interrupted','recovered'].includes(event.kind)));
  const evidence=await api('investigations/'+id+'/evidence');
  const sample=JSON.stringify(evidence);
  assert.ok(sample.includes('Investigator E2E '+label));
  assert.ok(sample.includes('[REDIGIDO]'));
  assert.ok(!sample.includes('never-store-this-token')&&!sample.includes('private-fixture-key'));
  assert.ok(evidence.find(item=>item.kind==='metric').snapshot.some(point=>point.value===1));
  const audit=await api('investigations/privacy/audit');
  assert.ok(audit.items.some(item=>item.investigationId===Number(id)&&item.decision==='blocked_local_only'));
  assert.deepEqual(errors,[]);
  console.log('E2E passou: incidente real, métricas persistidas, reinício durante logs, retomada, evidências reais e redação.');
 }finally{
  if(lokiPaused)compose('unpause','loki');
  await browser.close();
 }
}
main().catch(error=>{console.error(error);process.exitCode=1;});

const assert=require('node:assert/strict');
const {execFileSync}=require('node:child_process');
const {setTimeout:sleep}=require('node:timers/promises');
const {chromium}=require('playwright');

const origin=process.env.OPSWATCH_E2E_URL??'http://127.0.0.1:18087';
const sender=process.env.OPSWATCH_E2E_ALERTMANAGER_URL??'http://127.0.0.1:19093';
const project=process.env.OPSWATCH_E2E_PROJECT??'opswatch-ai-check';

async function eventually(check,label,timeout=30000){
 const end=Date.now()+timeout;
 while(Date.now()<end){
  const result=await check();
  if(result)return result;
  await sleep(200);
 }
 throw new Error('Timeout: '+label);
}

async function ready(url){return Boolean((await fetch(url,{signal:AbortSignal.timeout(1500)}).catch(()=>null))?.ok);}
async function restart(){
 execFileSync('docker',['compose','-f','compose.yaml','-f','tests/e2e/incidents.compose.yaml','-f','tests/e2e/ai.compose.yaml','-p',project,'restart','opswatch'],{stdio:'ignore'});
 await eventually(()=>ready(origin+'/api/readyz'),'Go restarted');
}

async function main(){
 const bootstrap=process.env.OPSWATCH_BOOTSTRAP_TOKEN;
 assert.ok(bootstrap,'Set bootstrap token');
 assert.deepEqual(await(await fetch(origin+'/api/setup/status')).json(),{initialized:false},'Use a fresh Compose project');
 await eventually(()=>ready(sender+'/-/ready'),'Alertmanager readiness',45000);
 const browser=await chromium.launch({executablePath:process.env.OPSWATCH_E2E_CHROME});
 try{
  const page=await browser.newPage();
  page.setDefaultTimeout(15000);
  const errors=[];
  page.on('pageerror',error=>errors.push(error.message));
  const title=name=>page.getByRole('heading',{name,exact:true}).waitFor();
  const field=name=>page.getByLabel(name,{exact:true});
  const button=name=>page.getByRole('button',{name,exact:true});
  const link=name=>page.getByRole('link',{name,exact:true});
  const api=async(path,options={})=>{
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
  await title('Visão geral');
  await link('Investigações').click();
  await link('Configurações de IA').click();
  await title('Configurações de IA');

  async function addProvider(name,route,priority){
   await button('Adicionar provedor').click();
   const form=page.locator('section').filter({has:page.getByRole('heading',{name:'Novo provedor',exact:true})});
   await form.getByLabel('Nome do provedor').fill(name);
   await form.getByRole('textbox',{name:/URL base autorizada/}).fill('http://ai-mock:8099/'+route);
   await form.getByLabel('Prioridade',{exact:true}).fill(String(priority));
   await form.getByRole('checkbox',{name:/Ativar provedor/}).check();
   await form.getByRole('button',{name:'Salvar provedor'}).click();
   const section=page.locator('details').filter({has:page.locator('summary').filter({hasText:name})});
   await section.locator('summary').click();
   await section.getByRole('button',{name:'Descobrir modelos'}).click();
   await section.getByRole('status').filter({hasText:'1 modelos disponíveis'}).waitFor();
   await section.getByLabel('Escolher modelo descoberto').selectOption('fixture-local');
   await section.getByRole('button',{name:'Salvar provedor'}).click();
   await section.getByRole('button',{name:'Testar conexão e verificar modelo'}).click();
   await section.getByRole('status').filter({hasText:'Modelo verificado'}).waitFor();
   await section.locator('summary').click();
  }
  await addProvider('Local principal','primary',1);
  await addProvider('Local reserva','secondary',2);
  await api('services',{method:'POST',headers:{Origin:origin},data:{name:'Checkout AI',environment:'prod',description:'',bindings:[]}});
  const result=await fetch(sender+'/api/v2/alerts',{
   method:'POST',headers:{'Content-Type':'application/json'},signal:AbortSignal.timeout(5000),body:JSON.stringify([{
    labels:{alertname:'CheckoutDegraded',service:'Checkout AI',environment:'prod',severity:'warning'},
    annotations:{summary:'Checkout degradado.'},startsAt:new Date(Date.now()-2000).toISOString(),endsAt:new Date(Date.now()+120000).toISOString(),
   }]),
  });
  assert.ok(result.ok);
  const incident=await eventually(async()=>(await api('incidents')).items[0],'incident created');
  await page.goto(origin+'/incidents/'+incident.id);
  await button('Iniciar investigação').click();
  await page.waitForURL('**/investigations/*');
  const id=page.url().split('/').at(-1);
  const path='investigations/'+id;
  await eventually(async()=>{
   const state=await api(path+'/analysis');
   return state.attempts.some(item=>item.outcome==='rate_limited')&&state.attempts.some(item=>item.fallback&&item.outcome==='reserved');
  },'429 and authorized fallback reservation');
  const evidence=await api(path+'/evidence');
  const checkpoints=await api(path+'/progress');
  assert.equal(checkpoints.length,7);
  await restart();
  await page.reload();
  await title('Relatório da investigação');
  await title('Hipóteses de causa');
  await title('Evidências coletadas');
  const analysis=await api(path+'/analysis');
  assert.equal(analysis.report.version,1);
  assert.ok(analysis.attempts.some(item=>item.outcome==='interrupted'));
  assert.equal(analysis.attempts.filter(item=>item.outcome==='completed').length,1);
  assert.ok(analysis.attempts.every(item=>!item.external));
  const limited=analysis.attempts.find(item=>item.outcome==='rate_limited');
  assert.ok(Date.parse(limited.cooldownUntil)-Date.parse(limited.createdAt)>=19000);
  assert.equal((await api(path+'/progress')).length,8);
  assert.deepEqual(await api(path+'/evidence'),evidence);
  assert.equal((await api(path+'/progress'))[3].createdAt,checkpoints[3].createdAt);
  await restart();
  await page.reload();
  await title('Relatório da investigação');
  assert.deepEqual(await api(path+'/analysis'),analysis);
  await api('services',{method:'POST',headers:{Origin:origin},data:{name:'Checkout Synthetic Faults',environment:'lab',description:'',bindings:[]}});
  const fault=await fetch(sender+'/api/v2/alerts',{
   method:'POST',headers:{'Content-Type':'application/json'},signal:AbortSignal.timeout(5000),body:JSON.stringify([{
    labels:{alertname:'SyntheticProviderFault',service:'Checkout Synthetic Faults',environment:'lab',severity:'warning'},
    annotations:{summary:'Synthetic provider regression.'},startsAt:new Date(Date.now()-2000).toISOString(),endsAt:new Date(Date.now()+120000).toISOString(),
   }]),
  });
  assert.ok(fault.ok);
  const faultIncident=await eventually(async()=>(await api('incidents')).items.find(item=>item.serviceName==='Checkout Synthetic Faults'),'synthetic fault incident');
  await page.goto(origin+'/incidents/'+faultIncident.id);
  await button('Iniciar investigação').click();
  await page.waitForURL('**/investigations/*');
  const faultPath='investigations/'+page.url().split('/').at(-1);
  await eventually(async()=>{
   const job=await api(faultPath);
   return job.status==='Waiting for Provider'&&job.errorCode==='no_compatible_model';
  },'all providers exhausted',45000);
  const exhausted=await api(faultPath+'/analysis');
  assert.equal(exhausted.report,null);
  assert.deepEqual(new Set(exhausted.attempts.map(attempt=>attempt.outcome)),new Set(['invalid_output','model_unavailable']));
  assert.equal((await api(faultPath+'/progress')).length,7);
  assert.deepEqual(errors,[]);
  console.log('E2E passou: 429, fallback, reinício, relatório único e esgotamento após JSON inválido e modelo indisponível.');
 }finally{await browser.close();}
}
main().catch(error=>{console.error(error);process.exitCode=1;});

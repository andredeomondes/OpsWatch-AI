const { createServer } = require('node:http');
let secondaryRequests = 0;
createServer(async (req,res)=>{
 const send=(status,body,headers={})=>{
  if(res.destroyed)return;
  res.writeHead(status,{'Content-Type':'application/json',...headers});
  res.end(JSON.stringify(body));
 };
 if(req.url.endsWith('/api/tags'))return send(200,{models:[{name:'fixture-local'}]});
 if(req.url.endsWith('/api/show'))return send(200,{capabilities:['completion']});
 if(!req.url.endsWith('/api/chat'))return send(404,{error:'not found'});
 let body='';
 for await(const chunk of req)body+=chunk;
 const input=JSON.parse(body);
 const data=JSON.parse(input.messages[1].content);
 if(data.service==='RC Timeout Fixture'){
  const delay=setTimeout(()=>send(504,{error:'fixture timeout'}),55000);
  res.on('close',()=>clearTimeout(delay));
  return;
 }
 if(data.service==='Checkout Synthetic Faults'){
  if(req.url.startsWith('/primary')){
   return send(200,{model:'fixture-local',done:true,done_reason:'stop',message:{content:'{"version":1'}});
  }
  return send(404,{error:'fixture model unavailable'});
 }
 if(req.url.startsWith('/primary'))return send(429,{error:'fixture rate limit'},{'Retry-After':'20'});
 const evidence=data.evidence[0].id;
 const report={
  version:1,inconclusive:false,summary:'O alerta registra uma degradação no checkout.',
  affectedServices:[data.service],
  facts:[{text:'O Alertmanager registrou um alerta do checkout.',evidenceIds:[evidence]}],
  hypotheses:[{text:'Uma falha no checkout pode explicar o alerta.',supporting:[evidence],contrary:[],missing:['Logs correlacionados.']}],
  recommendations:[{text:'Verifique a fila de pedidos.',risk:'Verificação de leitura.',evidenceIds:[evidence]}],
  missingEvidence:['Métricas da fila.'],risks:['Dados limitados.'],limitations:['A origem da falha não foi confirmada.'],
 };
 const reply=()=>send(200,{model:'fixture-local',done:true,done_reason:'stop',prompt_eval_count:200,eval_count:100,message:{content:JSON.stringify(report)}});
 if(data.service==='Pilot Recovery Fixture'){
  const delay=setTimeout(reply,15000);
  res.on('close',()=>clearTimeout(delay));
  return;
 }
 secondaryRequests++;
 if(secondaryRequests===1)setTimeout(reply,15000);else reply();
}).listen(8099,'0.0.0.0');

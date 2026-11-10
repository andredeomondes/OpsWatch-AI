import { useId, useState, type FormEvent } from 'react';
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Navigate } from 'react-router-dom';
import { Button, LinkButton, PageHeader } from '../../components/shared/Primitives';
import { CatalogState } from '../observability/CatalogState';
import { describeError } from '../observability/catalog-api';
import { AttemptsTable } from './AnalysisPanel';
import { aiKey, fetchAISettings, fetchAttempts, fetchModels, fetchProviders, kindName, providerKind, saveAISettings,
 saveProvider, strategySchema, testProvider, type AISettings, type Provider, type ProviderDraft } from './ai-api';

const providerKey=[...aiKey,'providers'] as const;
const settingsKey=[...aiKey,'settings'] as const;
const newDraft:ProviderDraft={name:'',kind:'ollama',endpoint:'',model:'',apiKey:'',enabled:false,priority:10,
 jsonConfirmed:false,freeConfirmed:false,inputPrice:0,outputPrice:0,version:0};
const providerHint = {
 ollama: 'Executa na sua rede. Instale o modelo no Ollama e desative a nuvem no servidor.',
 openrouter: 'Serviço externo. A lista indica quais modelos têm preço zero no catálogo. Cada rota tem sua própria cota.',
 gemini: 'Serviço externo. Confira o preço e a cota do projeto no Google AI Studio.',
 compatible: 'Destino autorizado via HTTPS. A política trata esta conexão como externa, mesmo com um endpoint na sua rede.',
};

function draftOf(provider?:Provider):ProviderDraft{
 if(!provider)return newDraft;
 const {id,hasKey,verifiedAt,verifiedFree,...draft}=provider;
 return {...draft,apiKey:''};
}

export function AISettingsPage({admin}: {admin:boolean}){
 const providers=useQuery({queryKey:providerKey,queryFn:({signal})=>fetchProviders(signal),enabled:admin});
 const settings=useQuery({queryKey:settingsKey,queryFn:({signal})=>fetchAISettings(signal),enabled:admin});
 const [adding,setAdding]=useState(false);
 if(!admin)return <Navigate to="/investigations" replace/>;
 if(!providers.data||!settings.data)return <CatalogState error={providers.error||settings.error} title="Configuração de IA"
  back="/investigations" retry={()=>{void providers.refetch();void settings.refetch();}}/>;
 return <>
  <PageHeader title="Configurações de IA" subtitle="Escolha os provedores e os limites da análise estruturada."
   actions={<><LinkButton to="/investigations/privacy">Privacidade</LinkButton><Button onClick={()=>setAdding(value=>!value)}>{adding?'Cancelar cadastro':'Adicionar provedor'}</Button></>}/>
  <p className="notice">Local-only é o padrão. Revise a política antes de testar ou usar um provedor externo. Autorizar um provedor externo pode compartilhar amostras redigidas com ele. A redação não garante anonimização.</p>
  <details className="panel panel-pad section">
   <summary>Como validar com um incidente sintético</summary>
   <ol>
    <li>Use uma instalação de teste isolada. Cadastre um serviço fictício sem fontes de produção.</li>
    <li>Envie um alerta sintético com o nome do serviço pelo Alertmanager de teste.</li>
    <li>Abra o incidente criado e selecione Iniciar investigação. Confira o modelo usado, as tentativas e os links para as evidências.</li>
   </ol>
   <p className="secondary">A análise pode enviar o nome do serviço, amostras redigidas e referências de evidência. Para testar sem saída externa, mantenha local-only e use Ollama.</p>
   <LinkButton to="/incidents">Abrir incidentes</LinkButton>
  </details>
  {adding&&<ProviderForm onCreated={()=>setAdding(false)}/>}
  {providers.data.map(item=><details className="panel panel-pad section" key={item.id}>
   <summary>{item.name} · {kindName[item.kind]} · {item.enabled?'Ativado':'Desativado'} · {item.verifiedAt?'Modelo verificado':'Verificação pendente'}</summary>
   <ProviderForm key={`${item.id}/${item.version}`} provider={item}/>
  </details>)}
  <RoutingForm saved={settings.data} providers={providers.data}/>
  <RecentAttempts/>
 </>;
}

function ProviderForm({provider,onCreated}: {provider?:Provider;onCreated?:()=>void}){
 const cache=useQueryClient();
 const [draft,setDraft]=useState(()=>draftOf(provider));
 const catalogId=useId();
 const models=useMutation({mutationFn:()=>fetchModels(provider!.id)});
 const save=useMutation({mutationFn:()=>saveProvider(draft,provider?.id),onSuccess:async ()=>{
  setDraft(current=>({...current,apiKey:''}));
  await cache.invalidateQueries({queryKey:providerKey});
  onCreated?.();
 }});
 const verify=useMutation({mutationFn:()=>testProvider(provider!.id),onSuccess:async item=>{
  setDraft(draftOf(item));
  await cache.invalidateQueries({queryKey:providerKey});
 }});
 const busy=save.isPending||models.isPending||verify.isPending;
 const custom=draft.kind==='ollama'||draft.kind==='compatible';
 const declared=draft.kind==='gemini'||draft.kind==='compatible';
 const errors=save.error||models.error||verify.error;
 const changed=Boolean(provider&&(draft.model!==provider.model||draft.endpoint!==provider.endpoint||draft.apiKey||draft.freeConfirmed!==provider.freeConfirmed||
  draft.jsonConfirmed!==provider.jsonConfirmed||draft.inputPrice!==provider.inputPrice||draft.outputPrice!==provider.outputPrice));
 const patch=(value:Partial<ProviderDraft>)=>setDraft(current=>({...current,...value}));
 return <section className="section">
  {!provider&&<h2 className="section-title">Novo provedor</h2>}
  <form onSubmit={event=>{event.preventDefault();save.mutate();}}>
   <fieldset className="access-fields form-grid" disabled={busy}>
    <label className="form-field">Nome do provedor<input className="input" required maxLength={120} value={draft.name} onChange={e=>patch({name:e.target.value})}/></label>
    <label className="form-field">Tipo<select aria-label="Tipo de provedor" className="select" value={draft.kind} disabled={Boolean(provider)} onChange={e=>patch({kind:providerKind.parse(e.target.value)})}>
     {providerKind.options.map(kind=><option key={kind} value={kind}>{kindName[kind]}</option>)}
    </select></label>
    <p className="secondary full">{providerHint[draft.kind]}</p>
    {custom&&<label className="form-field full">URL base autorizada<input className="input" required type="url" value={draft.endpoint} onChange={e=>patch({endpoint:e.target.value})}/>
     <span className="secondary">O operador autoriza a URL em OPSWATCH_AI_TARGETS. Use o endereço alcançável pelo servidor.</span></label>}
    {draft.kind!=='ollama'&&<label className="form-field full">Chave da API<input className="input" type="password" autoComplete="new-password" value={draft.apiKey}
     onChange={e=>patch({apiKey:e.target.value})} placeholder={provider?.hasKey?'Chave armazenada. Preencha para substituir.':'Informe a chave, se exigida.'}/></label>}
    <label className="form-field">Modelo<input className="input" list={catalogId} value={draft.model} onChange={e=>patch({model:e.target.value})}/></label>
    <datalist id={catalogId}>{models.data?.map(item=><option key={item.id} value={item.id}/>)}</datalist>
    <label className="form-field">Prioridade<input className="input" type="number" required min={0} max={1000} value={draft.priority} onChange={e=>patch({priority:Number(e.target.value)})}/></label>
    {declared&&<>
     <label className="form-field full"><span><input type="checkbox" checked={draft.jsonConfirmed} onChange={e=>patch({jsonConfirmed:e.target.checked})}/> Confirmei que o modelo aceita respostas JSON.</span></label>
     <label className="form-field full"><span><input type="checkbox" checked={draft.freeConfirmed} onChange={e=>patch({freeConfirmed:e.target.checked,...(e.target.checked?{inputPrice:0,outputPrice:0}:{})})}/> Verifiquei que esta rota é gratuita na minha conta.</span></label>
     {!draft.freeConfirmed&&<>
      <label className="form-field">Preço de entrada em US$ por milhão de tokens<input className="input" type="number" min={0} max={100000} step="0.001" value={draft.inputPrice/1000} onChange={e=>patch({inputPrice:Math.round(Number(e.target.value)*1000)})}/></label>
      <label className="form-field">Preço de saída em US$ por milhão de tokens<input className="input" type="number" min={0} max={100000} step="0.001" value={draft.outputPrice/1000} onChange={e=>patch({outputPrice:Math.round(Number(e.target.value)*1000)})}/></label>
     </>}
    </>}
    <label className="form-field full"><span><input type="checkbox" checked={draft.enabled} onChange={e=>patch({enabled:e.target.checked})}/> Ativar provedor após verificar o modelo.</span></label>
   </fieldset>
   <div className="head-actions mode-notice">
    <Button type="submit" variant="primary" disabled={busy}>Salvar provedor</Button>
    {provider&&<Button disabled={busy} onClick={()=>models.mutate()}>Descobrir modelos</Button>}
    {provider&&<Button disabled={busy||!provider.model||changed} onClick={()=>verify.mutate()}>Testar conexão e verificar modelo</Button>}
   </div>
  </form>
  {models.data&&<div className="notice" role="status">{models.data.length} modelos disponíveis. Use o campo Modelo para selecionar um da lista.</div>}
  {!!models.data?.length&&<label className="form-field">Escolher modelo descoberto
   <select className="select" value={models.data.some(item=>item.id===draft.model)?draft.model:''} onChange={event=>patch({model:event.target.value})}>
    <option value="">Selecione</option>
    {models.data.map(item=><option key={item.id} value={item.id}>
     {item.id} · {draft.kind==='ollama'?'local':item.free?'gratuito':item.priceKnown?'preço informado':'preço a confirmar'}
    </option>)}
   </select>
  </label>}
  {verify.isSuccess&&<p className="notice" role="status">Modelo verificado. {verify.data.verifiedFree?'Rota gratuita registrada.':'Preço estimado registrado.'}</p>}
  {provider?.verifiedAt&&<p className="secondary">Verificação vigente: {provider.verifiedFree?'gratuito':'pago com estimativa'}.</p>}
  {errors&&<p className="notice" role="alert">{describeError(errors)}</p>}
  <p className="secondary">Salve a configuração antes de testar. A menor prioridade é escolhida primeiro. Disponibilidade e cotas dependem do provedor.</p>
 </section>;
}

const limits=[
 ['maxTokens','Máximo de tokens por investigação',1024,500000],
 ['maxOutputTokens','Máximo de tokens de saída por chamada',256,4096],
 ['maxAttempts','Máximo de tentativas',1,10],
 ['maxConcurrent','Investigações simultâneas',1,2],
 ['dailyRequests','Máximo de chamadas por dia',1,10000],
] as const;

function RoutingForm({saved,providers}: {saved:AISettings;providers:Provider[]}){
 const cache=useQueryClient();
 const [draft,setDraft]=useState(saved);
 const save=useMutation({mutationFn:saveAISettings,onSuccess:value=>{setDraft(value);cache.setQueryData(settingsKey,value);}});
 const patch=(item:Partial<AISettings>)=>setDraft(current=>({...current,...item}));
 function submit(event:FormEvent<HTMLFormElement>){event.preventDefault();save.mutate(draft);}
 return <section className="panel panel-pad section">
  <h2 className="section-title">Estratégia e orçamento</h2>
  <p className="secondary">Para configurar um fallback, cadastre e verifique outra rota com o modelo desejado. Em Custom Priority, use um número de prioridade maior para a reserva. A estratégia Manual usa somente a rota escolhida.</p>
  <form onSubmit={submit}>
   <fieldset className="access-fields form-grid" disabled={save.isPending}>
    <label className="form-field">Estratégia<select aria-label="Estratégia" className="select" value={draft.strategy} onChange={e=>patch({strategy:strategySchema.parse(e.target.value)})}>
     <option value="manual">Manual · rota escolhida</option>
     <option value="free_first">Free First · gratuidade verificada</option>
     <option value="local_first">Local First · rede local primeiro</option>
     <option value="custom_priority">Custom Priority · ordem configurada</option>
    </select></label>
    {draft.strategy==='manual'&&<label className="form-field">Provedor manual<select aria-label="Provedor manual" required className="select" value={draft.manualProviderId??''} onChange={e=>patch({manualProviderId:e.target.value?Number(e.target.value):null})}>
     <option value="">Selecione</option>{providers.map(item=><option value={item.id} key={item.id}>{item.name}</option>)}
    </select></label>}
    {limits.map(([key,label,min,max])=><label className="form-field" key={key}>{label}
     <input className="input" type="number" required min={min} max={max} value={draft[key]} onChange={e=>patch({[key]:Number(e.target.value)})}/>
    </label>)}
    <label className="form-field">Teto estimado por investigação em US$<input className="input" type="number" min={0} max={100} step="0.000001"
     value={draft.maxSpendMicros/1e6} onChange={e=>patch({maxSpendMicros:Math.round(Number(e.target.value)*1e6)})}/></label>
    <label className="form-field full"><span><input type="checkbox" checked={draft.allowPaid} onChange={e=>patch({allowPaid:e.target.checked,...(!e.target.checked?{allowPaidFallback:false}:{})})}/> Autorizo chamadas pagas dentro do teto estimado.</span></label>
    <label className="form-field full"><span><input type="checkbox" disabled={!draft.allowPaid} checked={draft.allowPaidFallback} onChange={e=>patch({allowPaidFallback:e.target.checked})}/> Autorizo tentativas pagas após uma tentativa anterior.</span></label>
   </fieldset>
   <p className="secondary">Cada chamada reserva tokens e custo antes de começar. A cobrança final depende do provedor. Free First aceita apenas rotas verificadas como gratuitas.</p>
   <Button type="submit" variant="primary" disabled={save.isPending}>Salvar estratégia e orçamento</Button>
  </form>
  {save.isSuccess&&<p className="notice" role="status">Estratégia salva.</p>}
  {save.error&&<p className="notice" role="alert">{describeError(save.error)}</p>}
 </section>;
}

function RecentAttempts(){
 const query=useInfiniteQuery({queryKey:[...aiKey,'attempts'],initialPageParam:undefined as number|undefined,
  queryFn:({pageParam,signal})=>fetchAttempts(pageParam,signal),getNextPageParam:page=>page.nextBefore??undefined});
 return <section className="section">
  <div className="section-head"><h2 className="section-title">Tentativas e falhas recentes</h2><Button onClick={()=>void query.refetch()} disabled={query.isFetching}>Atualizar tentativas</Button></div>
  {query.error&&<p className="notice" role="alert">{describeError(query.error)}</p>}
  {query.data&&<AttemptsTable items={query.data.pages.flatMap(page=>page.items)}/>}
  {query.hasNextPage&&<Button onClick={()=>void query.fetchNextPage()} disabled={query.isFetching}>Carregar anteriores</Button>}
 </section>;
}

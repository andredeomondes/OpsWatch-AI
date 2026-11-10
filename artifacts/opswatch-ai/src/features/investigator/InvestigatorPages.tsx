import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { Button, DataTable, EmptyState, LinkButton, PageHeader, StateText, TableLink } from '../../components/shared/Primitives';
import { formatTime } from '../incidents/incident-api';
import { CatalogState } from '../observability/CatalogState';
import { describeError } from '../observability/catalog-api';
import { AnalysisReport, AttemptsTable } from './AnalysisPanel';
import { fetchAnalysis, outcomeName } from './ai-api';
import { changeInvestigation, fetchEvents, fetchEvidence, fetchInvestigation, fetchInvestigations, fetchProgress, investigatorKey, stages, startInvestigation, statusName, type Investigation } from './investigator-api';

const evidenceName={alert:'Alerta',metric:'Métrica',log:'Log'};
const eventName:Record<string,string>={queued:'Na fila',started:'Etapa iniciada',checkpoint:'Checkpoint salvo',recovered:'Execução recuperada',
 retry:'Nova tentativa agendada',failed:'Falhou',interrupted:'Execução interrompida',cancelled:'Cancelada',resumed:'Retomada',
 ai_attempt:'Tentativa de análise registrada',ai_wait:'Aguardando rota elegível'};
const errorName:Record<string,string>={
 prometheus_temporary:'Prometheus temporariamente indisponível.',loki_temporary:'Loki temporariamente indisponível.',
 prometheus_rejected:'Prometheus recusou a consulta ou retornou dados inválidos.',loki_rejected:'Loki recusou a consulta ou retornou dados inválidos.',
 source_changed:'A fonte ou seu vínculo mudou. Restaure a configuração anterior ou inicie uma nova investigação.',
 checkpoint_invalid:'A etapa encontrou um checkpoint ou resultado inválido.',
 temporary_storage_error:'Falha temporária de persistência.',lease_exhausted:'O limite de tentativas após interrupções foi atingido.',
 no_compatible_model:'Nenhuma rota compatível e autorizada está disponível. Revise provedores, prioridades e privacidade.',
 analysis_budget:'O orçamento de tokens, custo ou tentativas foi atingido.',
 privacy_or_cost_policy:'As rotas disponíveis foram bloqueadas pela política de privacidade ou custo.',
 provider_verification_required:'Verifique o modelo e seu preço novamente em Configurações de IA.',
 rate_limited:'O provedor atingiu um limite de uso ou cota.',
 provider_cooldown:'Aguardando o intervalo antes de tentar um provedor novamente.',
 daily_limit:'O limite diário foi atingido. A próxima janela começa à meia-noite UTC.',
 safety_refusal:'O provedor recusou a solicitação por segurança. A análise foi interrompida.',
 billing_limit_reported:'O uso reportado pelo provedor superou a reserva. A análise foi interrompida.',
};

export function StartInvestigation({incidentId,canEdit}: {incidentId:number;canEdit:boolean}){
 const navigate=useNavigate();
 const cache=useQueryClient();
 const start=useMutation({mutationFn:()=>startInvestigation(incidentId),onSuccess:item=>{
  void cache.invalidateQueries({queryKey:investigatorKey});
  navigate(`/investigations/${item.id}`);
 }});
 return <section className="panel panel-pad section">
  <h2 className="section-title">AI Investigator</h2>
  <p className="secondary">Reúna evidências e prepare uma análise estruturada com os provedores autorizados.</p>
  <div className="head-actions">
   {canEdit&&<Button variant="primary" onClick={()=>start.mutate()} disabled={start.isPending}>Iniciar investigação</Button>}
   <LinkButton to={`/investigations?incidentId=${incidentId}`}>Ver investigações</LinkButton>
  </div>
  {start.error&&<p className="notice" role="alert">{describeError(start.error)}</p>}
 </section>;
}

export function InvestigationsPage({admin}: {admin:boolean}){
 const [params]=useSearchParams();
 const incidentId=params.get('incidentId')??undefined;
 const query=useInfiniteQuery({queryKey:[...investigatorKey,'list',incidentId],initialPageParam:undefined as number|undefined,
  queryFn:({pageParam,signal})=>fetchInvestigations(pageParam,signal,incidentId),getNextPageParam:last=>last.nextBefore??undefined});
 return <>
  <PageHeader title="Investigações" subtitle={incidentId?`Coletas de evidências do incidente #${incidentId}.`:'Coletas persistentes de alertas, métricas e logs.'}
   actions={<><Button onClick={()=>void query.refetch()} disabled={query.isFetching}>Atualizar</Button>
    {admin&&<><LinkButton to="/investigations/settings">Configurações de IA</LinkButton><LinkButton to="/investigations/privacy">Privacidade</LinkButton></>}</>}/>
  {!query.data?<CatalogState error={query.error} title="Investigações" back="/incidents" retry={()=>void query.refetch()}/>:<>
   {query.error&&<p role="alert" className="notice">{describeError(query.error)}</p>}
   <DataTable columns={['Investigação','Incidente','Solicitante','Estado','Atualizada']} empty="Abra um incidente para iniciar uma coleta de evidências."
    rows={query.data.pages.flatMap(page=>page.items).map(item=>[
     <TableLink to={`/investigations/${item.id}`}>Investigação #{item.id}</TableLink>,item.incidentTitle,item.requestedBy,
     <StateText value={statusName[item.status]}/>,formatTime(item.updatedAt),
    ])}/>
   {query.hasNextPage&&<Button onClick={()=>void query.fetchNextPage()} disabled={query.isFetching}>Carregar anteriores</Button>}
  </>}
 </>;
}

function active(item?:Investigation){
 return item?.status==='Queued'||item?.status==='Running'||item?.status==='Rate Limited';
}

export function InvestigationPage({canEdit}: {canEdit:boolean}){
 const {id=''}=useParams();
 const query=useQuery({queryKey:[...investigatorKey,'detail',id],queryFn:({signal})=>fetchInvestigation(id,signal),
  refetchInterval:query=>active(query.state.data)?1000:false});
 if(!query.data)return <CatalogState error={query.error} title="Investigação não encontrada" back="/investigations" retry={()=>void query.refetch()}/>;
 return <InvestigationDetail item={query.data} canEdit={canEdit} failure={query.error} refresh={()=>void query.refetch()}/>;
}

function InvestigationDetail({item,canEdit,failure,refresh}: {item:Investigation;canEdit:boolean;failure:unknown;refresh:()=>void}){
 const id=String(item.id);
 const cache=useQueryClient();
 const progress=useQuery({queryKey:[...investigatorKey,'progress',id,item.step],queryFn:({signal})=>fetchProgress(id,signal)});
 const evidence=useQuery({queryKey:[...investigatorKey,'evidence',id,item.step],queryFn:({signal})=>fetchEvidence(id,signal)});
 const analysis=useQuery({queryKey:[...investigatorKey,'analysis',id,item.status,item.totalAttempts],queryFn:({signal})=>fetchAnalysis(id,signal),
  enabled:item.step>=7,refetchInterval:active(item)?1500:false});
 const events=useInfiniteQuery({
  queryKey:[...investigatorKey,'events',id,item.step,item.status,item.totalAttempts],
  initialPageParam:undefined as number|undefined,queryFn:({pageParam,signal})=>fetchEvents(id,pageParam,signal),
  getNextPageParam:last=>last.nextBefore??undefined,
 });
 const change=useMutation({mutationFn:(action:'cancel'|'resume')=>changeInvestigation(id,action),
  onSuccess:()=>cache.invalidateQueries({queryKey:investigatorKey})});
 const canCancel=canEdit&&(active(item)||item.status==='Waiting for Provider');
 const canResume=canEdit&&item.step<stages.length&&item.errorCode!=='safety_refusal'&&item.errorCode!=='billing_limit_reported'&&
  (item.status==='Cancelled'||item.status==='Failed'||item.status==='Waiting for Provider');
 return <>
  <PageHeader title={`Investigação #${id}`} subtitle={item.incidentTitle} actions={<>
   <LinkButton to={`/incidents/${item.incidentId}`}>Abrir incidente</LinkButton>
   <Button onClick={()=>{refresh();void progress.refetch();void evidence.refetch();void events.refetch();}}>Atualizar</Button>
  </>}/>
  {item.status==='Waiting for Provider'&&<p className="notice">As evidências estão preservadas. Configure um provedor elegível ou revise os limites e retome a análise.</p>}
  <div className="detail-grid">
   <div className="detail-field"><div className="field-label">Estado</div><StateText value={statusName[item.status]}/></div>
   <div className="detail-field"><div className="field-label">Solicitante</div>{item.requestedBy}</div>
   <div className="detail-field"><div className="field-label">Etapas concluídas</div>{item.step} de {stages.length}</div>
   <div className="detail-field"><div className="field-label">Tentativas totais</div>{item.totalAttempts}</div>
  </div>
  {item.errorCode&&<p className="notice" role="status">{errorName[item.errorCode]??outcomeName[item.errorCode]??item.errorCode}
   {(item.status==='Queued'||item.status==='Rate Limited')&&` Próxima tentativa: ${formatTime(item.nextRunAt)}.`}</p>}
  {!analysis.data?.report&&analysis.data?.attempts.some(attempt=>attempt.outcome==='timeout')&&
   <p className="notice">Uma tentativa de IA excedeu o tempo disponível. As evidências e as etapas de coleta foram salvas. Confira o provedor e o modelo em Provedores, trocas e uso.</p>}
  {(change.error||failure)&&<p className="notice" role="alert">{describeError(change.error||failure)}</p>}
  <div className="head-actions mode-notice">
   {canCancel&&<Button disabled={change.isPending} onClick={()=>change.mutate('cancel')}>Cancelar investigação</Button>}
   {canResume&&<Button disabled={change.isPending} onClick={()=>change.mutate('resume')}>Retomar investigação</Button>}
  </div>
  {analysis.error&&<p role="alert" className="notice">{describeError(analysis.error)}</p>}
  {analysis.data?.report&&<AnalysisReport report={analysis.data.report}/>}
  <details className="panel panel-pad section" open={!analysis.data?.report}>
   <summary>Etapas e checkpoints · {item.step} de {stages.length}</summary>
   <p className="secondary">Cada checkpoint guarda uma etapa para que a investigação possa continuar após uma interrupção.</p>
   {progress.isPending&&<p role="status">Carregando etapas…</p>}
   {progress.error&&<p role="alert" className="notice">{describeError(progress.error)}</p>}
   <ol className="panel incident-timeline">
    {stages.map((label,index)=>{
     const checkpoint=progress.data?.find(value=>value.step===index);
     return <li className="list-row panel-pad" key={label}>
      <span className="timeline-time">Etapa {index+1}</span>
      <div className="timeline-body"><strong>{label}</strong>
       <p className="timeline-desc">{checkpoint?checkpoint.summary:index===item.step?'Etapa atual.':'Aguardando as etapas anteriores.'}</p>
      </div>
      <StateText value={checkpoint?'Checkpoint salvo':index===item.step?statusName[item.status]:'Pendente'}/>
     </li>;
    })}
   </ol>
  </details>
  {analysis.data&&analysis.data.attempts.length>0&&<details className="panel panel-pad section">
   <summary>Provedores, trocas e uso</summary>
   <p className="secondary">Quando uma rota falha, o OpsWatch pode usar outra rota autorizada. Isso aparece como fallback nas tentativas abaixo.</p>
   <AttemptsTable items={analysis.data.attempts}/>
  </details>}
  <section className="section">
   <h2 className="section-title">Evidências coletadas</h2>
   {evidence.isPending&&<p role="status">Carregando evidências…</p>}
   {evidence.error&&<p role="alert" className="notice">{describeError(evidence.error)}</p>}
   {evidence.data?.length===0&&<EmptyState title="Sem evidências" detail="As referências aparecem quando forem registradas."/>}
   {evidence.data?.map(value=><article id={`evidence-${value.id}`} tabIndex={-1} key={value.id} className="panel panel-pad section">
    <h3 className="section-title">{evidenceName[value.kind]} · {value.sourceName}</h3>
    <p className="secondary">{formatTime(value.start)} até {formatTime(value.end)}</p>
    {value.alertId!==null&&<LinkButton to={`/alerts/${value.alertId}`}>Ver alerta original</LinkButton>}
    <details><summary>Detalhes técnicos e amostra</summary>
     <p className="secondary">A redação cobre padrões conhecidos. Trate estas amostras como dados sensíveis.</p>
     <pre className="code incident-text">{JSON.stringify({metadados:value.metadata,amostra:value.snapshot},null,2)}</pre>
    </details>
   </article>)}
  </section>
  <details className="panel panel-pad section">
   <summary>Histórico de execução</summary>
   {events.error&&<p role="alert" className="notice">{describeError(events.error)}</p>}
   {events.data&&<DataTable columns={['Evento','Etapa','Ator','Horário']} rows={events.data.pages.flatMap(page=>page.items).map(event=>[
    eventName[event.kind]??event.kind,stages[event.step]??'Após a coleta',event.actor||'Sistema',formatTime(event.createdAt),
   ])}/>}
   {events.hasNextPage&&<Button onClick={()=>void events.fetchNextPage()} disabled={events.isFetching}>Carregar anteriores</Button>}
  </details>
 </>;
}

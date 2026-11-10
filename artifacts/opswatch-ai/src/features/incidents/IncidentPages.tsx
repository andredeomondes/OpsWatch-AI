import { useState, type FormEvent } from 'react';
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useParams, useSearchParams } from 'react-router-dom';
import { Button, DataTable, LinkButton, PageHeader, StateText, TableLink } from '../../components/shared/Primitives';
import { CatalogState } from '../observability/CatalogState';
import { StartInvestigation } from '../investigator/InvestigatorPages';
import { describeError, getServices, servicesKey } from '../observability/catalog-api';
import { addNote, assign, fetchAlert, fetchAlerts, fetchAssignees, fetchIncident, fetchIncidents, fetchTimeline, formatTime, incidentDetailKey, linkAlert, operationsKey, severityName, statusName, updateStatus, type Alert, type Incident, type IncidentStatus } from './incident-api';

const reasons:Record<string,string>={
 missing_service_label:'O alerta não tem o label de serviço configurado.',
 mapped_service_unavailable:'O mapeamento aponta para um serviço que não está ativo.',
 service_not_found:'Nenhum serviço ativo corresponde aos labels enviados.',
 ambiguous_service:'Mais de um serviço corresponde aos labels enviados.',
 legacy_unlinked:'O alerta chegou antes do diagnóstico de associação.',
};

function usePages<T>(key: readonly unknown[], load: (before?:number,signal?:AbortSignal)=>Promise<{items:T[];nextBefore:number|null}>) {
 return useInfiniteQuery({queryKey:key,queryFn:({pageParam,signal})=>load(pageParam,signal),
  initialPageParam:undefined as number|undefined,getNextPageParam:last=>last.nextBefore ?? undefined});
}

function LoadMore({next,busy,load}: {next:boolean;busy:boolean;load:()=>void}) {
 return next && <div className="head-actions mode-notice"><Button onClick={load} disabled={busy}>{busy?'Carregando…':'Carregar anteriores'}</Button></div>;
}

function AlertsTable({items}: {items:Alert[]}) {
 return <DataTable columns={['Alerta','Serviço','Severidade','Estado','Início']} empty="Nenhum alerta recebido." rows={items.map(item=>[
  <TableLink to={`/alerts/${item.id}`}>{item.name}{item.isTest?' · teste':''}</TableLink>,
  item.serviceName || 'Sem vínculo', severityName[item.severity],
  <StateText value={item.status==='firing'?'Ativo':'Resolvido'}/>,formatTime(item.startsAt),
 ])}/>;
}

export function AlertsPage({admin}: {admin:boolean}) {
 const [params,setParams]=useSearchParams();
 const unlinked=params.get('unlinked')==='true';
 const query=usePages([...operationsKey,'alerts',unlinked],(before,signal)=>fetchAlerts(before,signal,undefined,unlinked));
 return <>
  <PageHeader title="Alertas" subtitle="Notificações recebidas do Alertmanager e registradas nesta instalação." actions={<>
   <Button onClick={()=>void query.refetch()} disabled={query.isFetching}>Atualizar</Button>
   {admin&&<LinkButton to="/alerts/settings">Conectar Alertmanager</LinkButton>}
  </>}/>
  <label className="catalog-filter"><input type="checkbox" checked={unlinked} onChange={e=>setParams(e.target.checked?{unlinked:'true'}:{})}/> Mostrar apenas alertas sem serviço</label>
  {!query.data?<CatalogState error={query.error} title="Alertas" back="/overview" retry={()=>void query.refetch()}/>:<>
   {query.isError&&<p className="notice" role="alert">{describeError(query.error)}</p>}
   <AlertsTable items={query.data.pages.flatMap(page=>page.items)}/>
   <LoadMore next={query.hasNextPage} busy={query.isFetching} load={()=>void query.fetchNextPage()}/>
  </>}
 </>;
}

export function AlertPage({admin,canEdit}: {admin:boolean;canEdit:boolean}) {
 const {id=''}=useParams();
 const query=useQuery({queryKey:[...operationsKey,'alert',id],queryFn:({signal})=>fetchAlert(id,signal)});
 if(!query.data)return <CatalogState error={query.error} title="Alerta não encontrado" back="/alerts" retry={()=>void query.refetch()}/>;
 const item=query.data;
 return <>
  <PageHeader title={item.name} subtitle={item.isTest?'Evento controlado de teste':'Notificação recebida do Alertmanager'} actions={<LinkButton to="/alerts">Voltar aos alertas</LinkButton>}/>
  <div className="detail-grid">
   <div className="detail-field"><div className="field-label">Estado</div><StateText value={item.status==='firing'?'Ativo':'Resolvido'}/></div>
   <div className="detail-field"><div className="field-label">Início</div>{formatTime(item.startsAt)}</div>
   <div className="detail-field"><div className="field-label">Resolução</div>{item.endsAt?formatTime(item.endsAt):'Em aberto'}</div>
   <div className="detail-field"><div className="field-label">Serviço</div>{item.serviceId?<TableLink to={`/services/${item.serviceId}`}>{item.serviceName}</TableLink>:'Sem vínculo'}</div>
  </div>
  {item.annotations.summary&&<p className="secondary incident-text">{item.annotations.summary}</p>}
  {!item.serviceId&&!item.isTest&&<p className="notice">{reasons[item.associationReason]??'O alerta está sem associação a um serviço.'}</p>}
  {!item.serviceId&&!item.isTest&&canEdit&&<AlertAssociation key={id} item={item} admin={admin}/>}
  {item.link&&<p className="notice">Associado por {item.link.actor} em {formatTime(item.link.createdAt)} · {item.link.method==='manual'?'seleção manual':'mapeamento'}</p>}
  {item.incidentId&&<LinkButton to={`/incidents/${item.incidentId}`}>Abrir incidente</LinkButton>}
  <details className="panel panel-pad section">
   <summary>Detalhes técnicos</summary>
   <p className="secondary">Fingerprint <code>{item.fingerprint}</code></p>
   <pre className="code incident-text">{JSON.stringify({labels:item.labels,annotations:item.annotations},null,2)}</pre>
  </details>
 </>;
}

function AlertAssociation({item,admin}: {item:Alert;admin:boolean}) {
 const [params]=useSearchParams();
 const [selected,setSelected]=useState(params.get('serviceId')??'');
 const cache=useQueryClient();
 const services=useQuery({queryKey:servicesKey,queryFn:({signal})=>getServices(signal)});
 const mutation=useMutation({mutationFn:(id:number|null)=>linkAlert(item.id,id),onSuccess:alert=>{
  cache.setQueryData([...operationsKey,'alert',String(item.id)],alert);
  void cache.invalidateQueries({queryKey:operationsKey});
 }});
 const active=services.data?.filter(service=>!service.archived);
 const available=active?.some(service=>String(service.id)===selected);
 return <section className="panel panel-pad section">
  <h2 className="section-title">Associar a um serviço</h2>
  <p className="secondary">Escolha um serviço ativo ou tente novamente com os mapeamentos atuais. Um alerta ativo entra no grupo de incidentes do serviço. Alertas resolvidos ficam registrados no serviço.</p>
  {services.isError&&<p className="notice" role="alert">{describeError(services.error)}</p>}
  <label className="form-field">Serviço para associação<select aria-label="Serviço para associação" className="select" value={available?selected:''} disabled={mutation.isPending||!active?.length} onChange={e=>setSelected(e.target.value)}>
   <option value="">Selecione um serviço</option>
   {active?.map(service=><option key={service.id} value={service.id}>{service.name} · {service.environment}</option>)}
  </select></label>
  <div className="head-actions mode-notice">
   <Button variant="primary" disabled={mutation.isPending||!available} onClick={()=>mutation.mutate(Number(selected))}>Associar serviço</Button>
   <Button disabled={mutation.isPending} onClick={()=>mutation.mutate(null)}>Reprocessar com mapeamentos</Button>
   {admin&&<LinkButton to={`/services/new?alertId=${item.id}`}>Cadastrar novo serviço</LinkButton>}
  </div>
  {mutation.error&&<p role="alert" className="notice">{describeError(mutation.error)}</p>}
  {mutation.isSuccess&&!mutation.data.serviceId&&<p role="status" className="notice">O alerta continua sem vínculo. Revise os labels ou selecione um serviço.</p>}
 </section>;
}

export function IncidentsPage() {
 const query=usePages([...operationsKey,'incidents'],fetchIncidents);
 return <>
  <PageHeader title="Incidentes" subtitle="Acompanhe as ocorrências abertas a partir dos alertas vinculados a serviços." actions={<Button onClick={()=>void query.refetch()} disabled={query.isFetching}>Atualizar</Button>}/>
  {!query.data?<CatalogState error={query.error} title="Incidentes" back="/overview" retry={()=>void query.refetch()}/>:<>
   {query.isError&&<p className="notice" role="alert">{describeError(query.error)}</p>}
   <DataTable columns={['Incidente','Serviço','Severidade','Estado','Alertas ativos','Responsável']} empty="Nenhum incidente registrado." rows={query.data.pages.flatMap(page=>page.items).map(item=>[
    <TableLink to={`/incidents/${item.id}`}>#{item.id} · {item.title}</TableLink>,item.serviceName,severityName[item.severity],
    <StateText value={statusName[item.status]}/>,item.activeAlerts,item.assigneeName||'Sem responsável',
   ])}/>
   <LoadMore next={query.hasNextPage} busy={query.isFetching} load={()=>void query.fetchNextPage()}/>
  </>}
 </>;
}

export function IncidentPage({canEdit}: {canEdit:boolean}) {
 const {id=''}=useParams();
 const query=useQuery({queryKey:incidentDetailKey(id),queryFn:({signal})=>fetchIncident(id,signal)});
 if(!query.data)return <CatalogState error={query.error} title="Incidente não encontrado" back="/incidents" retry={()=>void query.refetch()}/>;
 return <IncidentDetail key={id} item={query.data} canEdit={canEdit} refresh={()=>void query.refetch()}/>;
}

function IncidentDetail({item,canEdit,refresh}: {item:Incident;canEdit:boolean;refresh:()=>void}) {
 const id=String(item.id);
 const timeline=usePages([...operationsKey,'timeline',id],(before,signal)=>fetchTimeline(id,before,signal));
 const alerts=usePages([...operationsKey,'alerts',id],(before,signal)=>fetchAlerts(before,signal,id));
 const eventLabel:Record<string,string>={opened:'Incidente aberto',status:'Status alterado',assignment:'Responsável alterado',note:'Nota',alert_firing:'Alerta ativo',alert_resolved:'Alerta resolvido',alert_superseded:'Alerta substituído por nova ocorrência',alert_linked:'Alerta associado'};
 return <>
  <PageHeader title={`#${item.id} · ${item.title}`} subtitle="Incidente aberto a partir de uma notificação do Alertmanager." actions={<>
   <LinkButton to="/incidents">Voltar aos incidentes</LinkButton>
   <Button onClick={()=>{refresh();void timeline.refetch();void alerts.refetch();}} disabled={timeline.isFetching||alerts.isFetching}>Atualizar incidente</Button>
  </>}/>
  {item.description&&<p className="secondary incident-text">{item.description}</p>}
  <div className="detail-grid">
   <div className="detail-field"><div className="field-label">Serviço</div><TableLink to={`/services/${item.serviceId}`}>{item.serviceName}</TableLink></div>
   <div className="detail-field"><div className="field-label">Status</div><StateText value={statusName[item.status]}/></div>
   <div className="detail-field"><div className="field-label">Severidade</div>{severityName[item.severity]}</div>
   <div className="detail-field"><div className="field-label">Alertas ativos</div>{item.activeAlerts}</div>
   <div className="detail-field"><div className="field-label">Responsável</div>{item.assigneeName||'Sem responsável'}</div>
   <div className="detail-field"><div className="field-label">Aberto em</div>{formatTime(item.createdAt)}</div>
  </div>
  {item.activeAlerts>0&&<p className="notice">O incidente permanece em aberto enquanto houver alertas ativos associados.</p>}
  {canEdit&&<IncidentActions item={item}/>}
  <StartInvestigation incidentId={item.id} canEdit={canEdit}/>
  <section className="section">
   <h2 className="section-title">Histórico e notas</h2>
   {timeline.isPending&&<p role="status">Carregando histórico…</p>}
   {timeline.isError&&<p role="alert" className="notice">{describeError(timeline.error)}</p>}
   {timeline.data&&<ol className="panel incident-timeline">{timeline.data.pages.flatMap(page=>page.items).map(event=><li className="list-row panel-pad" key={event.id}>
    <time className="timeline-time" dateTime={event.createdAt}>{formatTime(event.createdAt)}</time>
    <div className="timeline-body">
     <div className="timeline-title">{eventLabel[event.kind]??event.kind} · {event.actor||'Sistema'}</div>
     <div className="timeline-desc incident-text">{event.alertId?<TableLink to={`/alerts/${event.alertId}`}>{event.detail}</TableLink>:event.detail}</div>
    </div>
   </li>)}</ol>}
   <LoadMore next={timeline.hasNextPage} busy={timeline.isFetching} load={()=>void timeline.fetchNextPage()}/>
  </section>
  <details className="panel panel-pad section">
   <summary>Alertas associados e origem técnica</summary>
   {alerts.isPending&&<p role="status">Carregando alertas…</p>}
   {alerts.isError&&<p role="alert" className="notice">{describeError(alerts.error)}</p>}
   {alerts.data&&<AlertsTable items={alerts.data.pages.flatMap(page=>page.items)}/>}
   <LoadMore next={alerts.hasNextPage} busy={alerts.isFetching} load={()=>void alerts.fetchNextPage()}/>
  </details>
 </>;
}

function IncidentActions({item}: {item:Incident}) {
 const cache=useQueryClient();
 const users=useQuery({queryKey:[...operationsKey,'assignees'],queryFn:({signal})=>fetchAssignees(signal)});
 const [target,setTarget]=useState('');
 const [note,setNote]=useState('');
 const [assignee,setAssignee]=useState<string|null>(null);
 const [message,setMessage]=useState('');
 const mutation=useMutation({mutationFn:(action:()=>Promise<unknown>)=>action(),onSuccess:async()=>{
  await cache.invalidateQueries({queryKey:operationsKey});
  setMessage('Alteração registrada no histórico.');
 }});
 const activeAssignee=assignee??String(item.assigneeId??'');
 function submitNote(event:FormEvent<HTMLFormElement>) {
  event.preventDefault();
  if (!note.trim()) return;
  setMessage('');
  mutation.mutate(()=>addNote(item.id,note),{onSuccess:()=>setNote('')});
 }
 return <section className="panel panel-pad section">
  <h2 className="section-title">Gerenciar incidente</h2>
  <div className="two-col section">
   <div>
    <label className="form-field">Novo status<select aria-label="Novo status" className="select" value={target} disabled={mutation.isPending} onChange={e=>setTarget(e.target.value)}>
     <option value="">Selecione uma ação</option>
     {item.allowedStatuses.map(status=><option key={status} value={status}>{item.status==='Closed'?'Reabrir em investigação':statusName[status]}</option>)}
    </select></label>
    <div className="head-actions mode-notice"><Button disabled={mutation.isPending||!item.allowedStatuses.some(status=>status===target)} onClick={()=>{
     setMessage('');
     mutation.mutate(()=>updateStatus(item.id,target as IncidentStatus),{onSuccess:()=>setTarget('')});
    }}>Alterar status</Button></div>
   </div>
   <div>
    <label className="form-field">Responsável<select aria-label="Responsável" className="select" value={activeAssignee} disabled={!users.data||mutation.isPending} onChange={e=>setAssignee(e.target.value)}>
     <option value="">Sem responsável</option>
     {item.assigneeId!==null&&users.data&&!users.data.some(user=>user.id===item.assigneeId)&&<option value={item.assigneeId}>{item.assigneeName} (indisponível)</option>}
     {users.data?.map(user=><option key={user.id} value={user.id}>{user.name}</option>)}
    </select></label>
    {users.isError&&<p role="alert" className="notice">{describeError(users.error)}</p>}
    <div className="head-actions mode-notice"><Button disabled={!users.data||mutation.isPending||activeAssignee===String(item.assigneeId??'')} onClick={()=>{
     setMessage('');
     mutation.mutate(()=>assign(item.id,activeAssignee?Number(activeAssignee):null),{onSuccess:()=>setAssignee(null)});
    }}>Salvar responsável</Button></div>
   </div>
  </div>
  <form onSubmit={submitNote}>
   <label className="form-field">Nota<textarea className="input catalog-description" value={note} maxLength={4000} onChange={e=>setNote(e.target.value)} required/></label>
   <div className="head-actions mode-notice"><Button type="submit" disabled={mutation.isPending||!note.trim()}>Adicionar nota</Button></div>
  </form>
  {message&&<p role="status" className="notice">{message}</p>}
  {mutation.error&&<p role="alert" className="notice">{describeError(mutation.error)}</p>}
 </section>;
}

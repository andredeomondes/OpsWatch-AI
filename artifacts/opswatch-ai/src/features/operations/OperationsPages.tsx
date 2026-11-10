import { useState, type FormEvent } from 'react';
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Navigate } from 'react-router-dom';
import { Button, DataTable, LinkButton, PageHeader, StateText, TableLink } from '../../components/shared/Primitives';
import { formatTime } from '../incidents/incident-api';
import { CatalogState } from '../observability/CatalogState';
import { describeError } from '../observability/catalog-api';
import { fetchAudit, fetchNotifications, fetchPolicy, notificationsKey, readNotification, retentionKey, savePolicy, type Policy } from './operations-api';

export function RetentionPage({admin}: {admin:boolean}) {
 const query=useQuery({queryKey:retentionKey,queryFn:({signal})=>fetchPolicy(signal),enabled:admin});
 if(!admin)return <Navigate to="/overview" replace/>;
 if(!query.data)return <CatalogState error={query.error} title="Retenção" back="/overview" retry={()=>void query.refetch()}/>;
 return <RetentionForm policy={query.data}/>;
}

const policyFields=[
 {key:'alertDays',label:'Alertas resolvidos sem vínculo'},
 {key:'deliveryDays',label:'Eventos de entrega do webhook'},
 {key:'notificationDays',label:'Notificações internas'},
] as const;

function RetentionForm({policy}: {policy:Policy}) {
 const cache=useQueryClient();
 const [draft,setDraft]=useState(policy);
 const save=useMutation({mutationFn:savePolicy,onSuccess:result=>{
  setDraft(result);
  cache.setQueryData(retentionKey,result);
  void cache.invalidateQueries({queryKey:[...retentionKey,'audit']});
 }});
 const audit=useInfiniteQuery({
  queryKey:[...retentionKey,'audit'],queryFn:({pageParam,signal})=>fetchAudit(pageParam,signal),
  initialPageParam:undefined as number|undefined,getNextPageParam:page=>page.nextBefore??undefined,
 });
 function submit(event:FormEvent<HTMLFormElement>){
  event.preventDefault();
  save.mutate(draft);
 }
 return <>
  <PageHeader title="Retenção de dados" subtitle="Defina por quanto tempo manter o histórico operacional." actions={<LinkButton to="/overview">Voltar à visão geral</LinkButton>}/>
  <section className="panel panel-pad section">
   <p className="notice">O job preserva incidentes, histórico auditável e alertas ativos, vinculados ou protegidos. Ao ativar a limpeza, registros operacionais elegíveis poderão ser removidos permanentemente.</p>
   <form onSubmit={submit}>
    <fieldset className="access-fields form-grid" disabled={save.isPending}>
     <label className="catalog-filter form-field full"><input type="checkbox" checked={draft.enabled} onChange={e=>setDraft({...draft,enabled:e.target.checked})}/> Ativar limpeza periódica</label>
     {policyFields.map(({key,label})=><label className="form-field" key={key}>{label} (dias)
      <input className="input" type="number" required min={0} max={3650} value={draft[key]} onChange={e=>setDraft({...draft,[key]:Number(e.target.value)})}/>
     </label>)}
    </fieldset>
    <p className="secondary">Use 0 para preservar um tipo de dado, ou informe de 7 a 3650 dias. Cada execução apaga até 250 registros por tipo.</p>
    <Button type="submit" variant="primary" disabled={save.isPending}>Salvar política</Button>
   </form>
   {save.isSuccess&&<p role="status" className="notice">Política salva. {policy.enabled?'Limpeza periódica ativada.':'Limpeza periódica pausada.'}</p>}
   {save.error&&<p role="alert" className="notice">{describeError(save.error)}</p>}
  </section>
  <section className="section">
   <PageHeader title="Auditoria de retenção" actions={<Button onClick={()=>void audit.refetch()} disabled={audit.isFetching}>Atualizar auditoria</Button>}/>
   {audit.isPending&&<p role="status">Carregando auditoria…</p>}
   {audit.isError&&<p role="alert" className="notice">{describeError(audit.error)}</p>}
   {audit.data&&<DataTable columns={['Horário','Responsável','Evento','Resultado']} empty="Nenhuma execução ou alteração registrada." rows={audit.data.pages.flatMap(page=>page.items).map(item=>[
    formatTime(item.createdAt),item.actor||'Sistema',item.kind==='completed'?'Limpeza concluída':item.kind==='failed'?'Falha na limpeza':'Política alterada',
    'alerts' in item.details ? `${item.details.alerts} alertas · ${item.details.deliveries} entregas · ${item.details.notifications} notificações removidas`
     : 'after' in item.details ? <details><summary>Ver alteração</summary><pre className="code incident-text">{JSON.stringify(item.details,null,2)}</pre></details>
      : 'Nenhuma exclusão foi confirmada.',
   ])}/>}
   {audit.hasNextPage&&<Button disabled={audit.isFetching} onClick={()=>void audit.fetchNextPage()}>Carregar anteriores</Button>}
  </section>
 </>;
}

export function NotificationsPage() {
 const cache=useQueryClient();
 const query=useInfiniteQuery({
  queryKey:notificationsKey,queryFn:({pageParam,signal})=>fetchNotifications(pageParam,signal),
  initialPageParam:undefined as number|undefined,getNextPageParam:page=>page.nextBefore??undefined,refetchInterval:30000,
 });
 const read=useMutation({mutationFn:readNotification,onSuccess:()=>cache.invalidateQueries({queryKey:notificationsKey})});
 return <>
  <PageHeader title="Notificações" subtitle="Acompanhe incidentes, atribuições e falhas de integração desta instalação." actions={<Button onClick={()=>void query.refetch()} disabled={query.isFetching}>Atualizar</Button>}/>
  {query.isPending&&<p role="status">Carregando notificações…</p>}
  {(query.error||read.error)&&<p role="alert" className="notice">{describeError(query.error||read.error)}</p>}
  {query.data&&<DataTable columns={['Notificação','Horário','Estado','Ações']} empty="Nenhuma notificação recebida." rows={query.data.pages.flatMap(page=>page.items).map(item=>[
   item.incidentId?<TableLink to={`/incidents/${item.incidentId}`}>{item.message}</TableLink>:item.message,formatTime(item.createdAt),
   <StateText value={item.read?'Lida':'Nova'}/>,
   !item.read&&<Button disabled={read.isPending} onClick={()=>read.mutate(item.id)}>Marcar como lida</Button>,
  ])}/>}
  {query.hasNextPage&&<Button disabled={query.isFetching} onClick={()=>void query.fetchNextPage()}>Carregar anteriores</Button>}
 </>;
}

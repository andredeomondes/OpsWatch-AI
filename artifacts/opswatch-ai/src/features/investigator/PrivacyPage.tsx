import { useState, type FormEvent } from 'react';
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Navigate } from 'react-router-dom';
import { Button, DataTable, LinkButton, PageHeader } from '../../components/shared/Primitives';
import { formatTime } from '../incidents/incident-api';
import { CatalogState } from '../observability/CatalogState';
import { describeError } from '../observability/catalog-api';
import { fetchPrivacy, fetchPrivacyAudit, investigatorKey, savePrivacy, type Privacy } from './investigator-api';

const policyKey=[...investigatorKey,'privacy'] as const;
const decisionLabel:Record<string,string>={
 policy_changed:'Política alterada',blocked_local_only:'Bloqueado pelo modo local-only',
 blocked_external_disabled:'Compartilhamento externo desabilitado',eligible_no_provider:'Elegível pela política, sem provedor configurado',
 eligible_at_preparation:'Envio externo permitido pela política na preparação',
 external_attempt_authorized:'Tentativa externa autorizada',
};

export function InvestigationPrivacyPage({admin}: {admin:boolean}){
 const query=useQuery({queryKey:policyKey,queryFn:({signal})=>fetchPrivacy(signal),enabled:admin});
 if(!admin)return <Navigate to="/investigations" replace/>;
 if(!query.data)return <CatalogState error={query.error} title="Privacidade" back="/investigations" retry={()=>void query.refetch()}/>;
 return <PrivacyForm policy={query.data}/>;
}

function PrivacyForm({policy}: {policy:Privacy}){
 const cache=useQueryClient();
 const [mode,setMode]=useState(policy.localOnly?'local':policy.allowExternal?'allowed':'blocked');
 const audit=useInfiniteQuery({
  queryKey:[...policyKey,'audit'],queryFn:({pageParam,signal})=>fetchPrivacyAudit(pageParam,signal),
  initialPageParam:undefined as number|undefined,getNextPageParam:last=>last.nextBefore??undefined,
 });
 const save=useMutation({mutationFn:savePrivacy,onSuccess:async value=>{
  cache.setQueryData(policyKey,value);
  await cache.invalidateQueries({queryKey:[...policyKey,'audit']});
 }});
 function submit(event:FormEvent<HTMLFormElement>){
  event.preventDefault();
  save.mutate({localOnly:mode==='local',allowExternal:mode==='allowed'});
 }
 return <>
  <PageHeader title="Privacidade das investigações" subtitle="Controle o uso de provedores locais e a autorização de envio externo."
   actions={<LinkButton to="/investigations">Voltar às investigações</LinkButton>}/>
  <section className="panel panel-pad section">
   <p className="notice">Com envio externo habilitado, os provedores externos configurados podem receber amostras redigidas. A redação automática cobre padrões conhecidos e pode deixar dados sensíveis.</p>
   <form onSubmit={submit}>
    <label className="form-field">Política de compartilhamento<select aria-label="Política de compartilhamento" className="select" value={mode} disabled={save.isPending} onChange={e=>setMode(e.target.value)}>
     <option value="local">Local-only</option><option value="blocked">Envio externo desabilitado</option><option value="allowed">Permitir envio externo aos provedores configurados</option>
    </select></label>
    <div className="head-actions mode-notice"><Button type="submit" variant="primary" disabled={save.isPending}>Salvar política de privacidade</Button></div>
   </form>
   {save.isSuccess&&<p className="notice" role="status">Política de privacidade salva.</p>}
   {save.error&&<p className="notice" role="alert">{describeError(save.error)}</p>}
  </section>
  <section className="section">
   <div className="section-head"><h2 className="section-title">Auditoria de compartilhamento</h2><Button onClick={()=>void audit.refetch()} disabled={audit.isFetching}>Atualizar auditoria</Button></div>
   {audit.isPending&&<p role="status">Carregando auditoria…</p>}
   {audit.error&&<p role="alert" className="notice">{describeError(audit.error)}</p>}
   {audit.data&&<DataTable columns={['Horário','Ator','Decisão','Investigação']} empty="Nenhuma decisão registrada." rows={audit.data.pages.flatMap(page=>page.items).map(item=>[
    formatTime(item.createdAt),item.actor||'Sistema',decisionLabel[item.decision]??item.decision,
    item.investigationId===null?'—':<LinkButton to={`/investigations/${item.investigationId}`}>#{item.investigationId}</LinkButton>,
   ])}/>}
   {audit.hasNextPage&&<Button onClick={()=>void audit.fetchNextPage()} disabled={audit.isFetching}>Carregar anteriores</Button>}
  </section>
 </>;
}

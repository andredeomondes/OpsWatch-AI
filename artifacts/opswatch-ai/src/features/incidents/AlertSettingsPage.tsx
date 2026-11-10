import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Navigate } from 'react-router-dom';
import { Button, LinkButton, PageHeader } from '../../components/shared/Primitives';
import { CatalogState } from '../observability/CatalogState';
import { AlertDiagnostics } from '../operations/AlertDiagnostics';
import { describeError, getServices, servicesKey, type Service } from '../observability/catalog-api';
import { fetchSettings, operationsKey, saveSettings, settingsKey, testIngestion, type AlertSettings, type Mapping } from './incident-api';

export function AlertSettingsPage({admin}: {admin:boolean}) {
 const settings=useQuery({queryKey:settingsKey,queryFn:({signal})=>fetchSettings(signal),enabled:admin});
 const services=useQuery({queryKey:servicesKey,queryFn:({signal})=>getServices(signal),enabled:admin});
 if(!admin)return <Navigate to="/alerts" replace/>;
 if(!settings.data||!services.data)return <CatalogState error={settings.error||services.error} title="Configuração não encontrada" back="/alerts" retry={()=>{void settings.refetch();void services.refetch();}}/>;
 return <AlertSettingsForm settings={settings.data} services={services.data}/>;
}

function AlertSettingsForm({settings,services}: {settings:AlertSettings;services:Service[]}) {
 const cache=useQueryClient();
 const [mappings,setMappings]=useState(settings.mappings);
 const [message,setMessage]=useState('');
 const [copyMessage,setCopyMessage]=useState('');
 const [environmentLabel,setEnvironmentLabel]=useState(settings.environmentLabel);
 const save=useMutation({
  mutationFn:saveSettings,
  onSuccess:async()=>{await cache.invalidateQueries({queryKey:settingsKey});setMessage('Configuração salva para novos alertas.');},
 });
 const test=useMutation({mutationFn:testIngestion,onSuccess:()=>void cache.invalidateQueries({queryKey:[...operationsKey,'alerts']})});
 const url=window.location.origin+settings.url;
 const example=`route:
  receiver: opswatch
  group_by: [service, environment, alertname]
receivers:
  - name: opswatch
    webhook_configs:
      - url: "${url}"
        send_resolved: true
        http_config:
          authorization:
            type: Bearer
            credentials_file: /run/secrets/opswatch_alertmanager_token`;

 function patchMapping(index:number,change:Partial<Mapping>) {
  setMappings(items=>items.map((item,i)=>i===index?{...item,...change}:item));
 }
 function submit(event:FormEvent<HTMLFormElement>) {
  event.preventDefault();
  setMessage('');
  const data=new FormData(event.currentTarget);
  save.mutate({
   serviceLabel:String(data.get('serviceLabel')).trim(),environmentLabel:environmentLabel.trim(),
   groupBy:String(data.get('groupBy')).split(',').map(value=>value.trim()).filter(Boolean),
   mappings:mappings.map(mapping=>({...mapping,environment:environmentLabel.trim()?mapping.environment:''})),
  });
 }
 async function copy() {
  try { await navigator.clipboard.writeText(example); setCopyMessage('Exemplo copiado.'); }
  catch { setCopyMessage('Selecione e copie o exemplo manualmente.'); }
 }

 return <>
  <PageHeader title="Conectar Alertmanager" subtitle="Receba alertas reais e vincule-os aos serviços desta instalação." actions={<LinkButton to="/alerts">Voltar aos alertas</LinkButton>}/>
  <AlertDiagnostics enabled={settings.enabled}/>
  <section className="panel panel-pad section">
   <h2 className="section-title">1. Configure o webhook</h2>
   <p className="secondary">Use esta rota no Alertmanager. Se ele estiver em outro container, substitua o host por um endereço do OpsWatch acessível na rede dele.</p>
   <div className="code incident-text">{url}</div>
   <p className="secondary">Configure o mesmo segredo em <code>OPSWATCH_ALERTMANAGER_TOKEN</code> no OpsWatch e no arquivo de credenciais do Alertmanager. Use HTTPS fora de uma rede interna confiável.</p>
   <p className="notice">{settings.enabled?'Token configurado no servidor.':'Webhook desativado. Configure o token no servidor antes de enviar alertas.'}</p>
   <pre className="code incident-text">{example}</pre>
   <div className="head-actions mode-notice"><Button onClick={()=>void copy()}>Copiar configuração</Button></div>
   {copyMessage&&<p role="status">{copyMessage}</p>}
  </section>
  <section className="panel panel-pad section">
   <h2 className="section-title">2. Associe alertas a serviços</h2>
   <p className="secondary">Os labels são etiquetas enviadas com o alerta. Configure quais indicam o serviço e o ambiente. Sem mapeamento explícito, o OpsWatch procura um serviço ativo de mesmo nome e ambiente.</p>
   <form onSubmit={submit}>
    <fieldset className="access-fields form-grid" disabled={save.isPending}>
     <label className="form-field">Label de serviço<input className="input" name="serviceLabel" required maxLength={128} defaultValue={settings.serviceLabel}/></label>
     <label className="form-field">Label de ambiente<input className="input" name="environmentLabel" maxLength={128} value={environmentLabel} onChange={event=>setEnvironmentLabel(event.target.value)}/></label>
     <label className="form-field full">Agrupar por labels<input className="input" name="groupBy" defaultValue={settings.groupBy.join(', ')}/></label>
     <p className="secondary form-field full">Separe os nomes por vírgula. Use <code>alertname</code> para agrupar instâncias do mesmo alerta. Deixe em branco para agrupar todos os alertas de um serviço em um incidente.</p>
     {mappings.map((mapping,index)=><div className="form-grid form-field full incident-mapping" key={index}>
      <label className="form-field">Valor do label de serviço {index+1}<input className="input" required maxLength={256} value={mapping.value} onChange={e=>patchMapping(index,{value:e.target.value})}/></label>
      {environmentLabel.trim()&&<label className="form-field">Valor do ambiente {index+1}<input className="input" maxLength={256} placeholder="Qualquer ambiente" value={mapping.environment} onChange={e=>patchMapping(index,{environment:e.target.value})}/></label>}
      <label className="form-field">Serviço de destino {index+1}<select aria-label={`Serviço de destino ${index+1}`} className="select" required value={mapping.serviceId||''} onChange={e=>patchMapping(index,{serviceId:Number(e.target.value)})}>
       <option value="">Selecione um serviço ativo</option>
       {services.filter(item=>!item.archived||item.id===mapping.serviceId).map(item=><option key={item.id} value={item.id} disabled={item.archived}>{item.name} · {item.environment}{item.archived?' (arquivado)':''}</option>)}
      </select></label>
      <div className="head-actions"><Button onClick={()=>setMappings(items=>items.filter((_,i)=>i!==index))}>Remover mapeamento</Button></div>
     </div>)}
    </fieldset>
    <div className="head-actions mode-notice">
     <Button disabled={save.isPending||mappings.length>=50} onClick={()=>setMappings(items=>[...items,{value:'',environment:'',serviceId:0}])}>Adicionar mapeamento</Button>
     <Button type="submit" variant="primary" disabled={save.isPending}>{save.isPending?'Salvando…':'Salvar configuração'}</Button>
    </div>
    {save.error&&<p className="notice" role="alert">{describeError(save.error)}</p>}
    {message&&<p className="notice" role="status">{message}</p>}
   </form>
  </section>
  <section className="panel panel-pad section">
   <h2 className="section-title">3. Valide a ingestão</h2>
   <p className="secondary">O teste grava um alerta identificado como teste no PostgreSQL. Para validar a rede e as credenciais do Alertmanager, envie depois um alerta pela origem real.</p>
   <div className="head-actions mode-notice"><Button onClick={()=>test.mutate()} disabled={test.isPending||!settings.enabled}>{test.isPending?'Testando…':'Testar ingestão'}</Button></div>
   {test.error&&<p className="notice" role="alert">{describeError(test.error)}</p>}
   {test.data&&<div role="status" className="notice">Evento de teste persistido. <LinkButton to={`/alerts/${test.data.firstAlertId}`}>Abrir alerta de teste</LinkButton></div>}
   <p className="secondary">Se houver erro 401, confira o segredo configurado nos dois serviços. Para erro 400 ou 413, confira o formato v4 e os limites de tamanho. Se houver alertas sem vínculo, compare os valores de label com os mapeamentos.</p>
  </section>
 </>;
}

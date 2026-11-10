import { useQuery } from '@tanstack/react-query';
import { Button, DataTable, LinkButton } from '../../components/shared/Primitives';
import { formatTime } from '../incidents/incident-api';
import { describeError } from '../observability/catalog-api';
import { diagnosticsKey, fetchDiagnostics } from './operations-api';

const guidance:Record<string,[string,string]>={
 invalid_notification:['Payload inválido','Use notificações v4 com timestamps válidos e até 100 alertas.'],
 unsupported_media_type:['Tipo de conteúdo incorreto','Confirme que o remetente envia application/json.'],
 payload_too_large:['Payload acima de 256 KiB','Divida os grupos no Alertmanager.'],
 database_unavailable:['Persistência indisponível','Confira o estado do PostgreSQL e as tentativas do Alertmanager.'],
 truncated:['Entrega truncada pelo remetente','Revise max_alerts e o agrupamento no Alertmanager.'],
};

export function AlertDiagnostics({enabled}: {enabled:boolean}) {
 const query=useQuery({queryKey:diagnosticsKey,queryFn:({signal})=>fetchDiagnostics(signal),refetchInterval:30000});
 const data=query.data;
 return <section className="panel panel-pad section">
  <div className="section-head"><h2 className="section-title">Diagnóstico de ingestão</h2><Button onClick={()=>void query.refetch()} disabled={query.isFetching}>Atualizar diagnóstico</Button></div>
  <p className="notice">{enabled?'Webhook habilitado. O Alertmanager precisa enviar o token configurado.':'Webhook desativado. Configure OPSWATCH_ALERTMANAGER_TOKEN no servidor.'}</p>
  {query.isPending&&<p role="status">Carregando diagnóstico…</p>}
  {query.isError&&<p role="alert" className="notice">{describeError(query.error)}</p>}
  {data&&<>
   <div className="detail-grid">
    <div className="detail-field"><div className="field-label">Última entrega autenticada</div>{data.lastDeliveryAt?formatTime(data.lastDeliveryAt):'Nenhuma registrada'}</div>
    <div className="detail-field"><div className="field-label">Última entrega aceita</div>{data.lastSuccessAt?formatTime(data.lastSuccessAt):'Nenhuma registrada'}</div>
    <div className="detail-field"><div className="field-label">Alertas recebidos</div>{data.received}</div>
    <div className="detail-field"><div className="field-label">Aplicados / ignorados</div>{data.applied} / {data.ignored}</div>
    <div className="detail-field"><div className="field-label">Omitidos pelo remetente</div>{data.truncated}</div>
    <div className="detail-field"><div className="field-label">Sem associação</div><LinkButton to="/alerts?unlinked=true">Ver alertas sem serviço ({data.unlinked})</LinkButton></div>
   </div>
   <div className="section"><h3 className="section-title">Falhas conhecidas nas últimas 24 horas</h3>
    <DataTable columns={['Problema','Entregas','Como corrigir']} empty="Nenhuma falha autenticada registrada nesse período." rows={data.errors.map(item=>[
     guidance[item.code]?.[0]??item.code,item.count,guidance[item.code]?.[1]??'Verifique os logs do serviço.',
    ])}/>
   </div>
  </>}
  <p className="secondary">Se o Alertmanager mostrar HTTP 401, confira o token nos dois serviços. Requisições sem credenciais válidas e testes internos ficam fora dos contadores.</p>
 </section>;
}

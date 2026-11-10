import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Area, AreaChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { Button, EmptyState } from '../../components/shared/Primitives';
import { describeError, getLogs, getMetrics, type Service } from './catalog-api';

const periods = [['15m','Últimos 15 minutos'],['1h','Última hora'],['6h','Últimas 6 horas'],['24h','Últimas 24 horas']] as const;
const timeLabel = new Intl.DateTimeFormat('pt-BR', { hour:'2-digit', minute:'2-digit' });
const logLabel = new Intl.DateTimeFormat('pt-BR', { day:'2-digit', month:'2-digit', hour:'2-digit', minute:'2-digit', second:'2-digit' });

export function TelemetryPanels({service}: {service: Service}) {
 const [range, setRange] = useState('1h');
 const id = String(service.id);
 const prom = service.bindings.find(binding => binding.kind === 'prometheus');
 const loki = service.bindings.find(binding => binding.kind === 'loki');
 const metrics = useQuery({
  queryKey: ['catalog','telemetry',id,'prometheus',range,prom],
  queryFn: ({signal}) => getMetrics(id,range,signal),
  enabled: Boolean(prom),
 });
 const logs = useQuery({
  queryKey: ['catalog','telemetry',id,'loki',range,loki],
  queryFn: ({signal}) => getLogs(id,range,signal),
  enabled: Boolean(loki),
 });

 if (!prom && !loki) return <EmptyState title="Nenhuma fonte vinculada" detail="Associe uma fonte de métricas ou logs ao serviço para consultar telemetria."/>;

 function refresh() {
  if (prom) void metrics.refetch();
  if (loki) void logs.refetch();
 }

 return <>
  <div className="head-actions mode-notice">
   <label className="form-field">Período<select aria-label="Período" className="select" value={range} onChange={e => setRange(e.target.value)}>
    {periods.map(([value,label]) => <option key={value} value={value}>{label}</option>)}
   </select></label>
   <Button onClick={refresh} disabled={metrics.isFetching || logs.isFetching}>Atualizar telemetria</Button>
  </div>
  {prom && <section className="panel panel-pad section">
   <h2 className="section-title">Métricas · Prometheus</h2>
   <p className="secondary">{prom.metricName} · média das séries com {prom.labelName} = {prom.labelValue}</p>
   {metrics.isFetching && <p role="status">Consultando métricas…</p>}
   {metrics.isError && <p className="notice" role="alert">{describeError(metrics.error)}</p>}
   {metrics.isSuccess && (metrics.data.points.length
    ? <>
      <p className="section-meta">{metrics.data.points.length} pontos recebidos</p>
      <div className="chart telemetry-chart" role="img" aria-label={`Gráfico da métrica ${prom.metricName}`}>
       <ResponsiveContainer width="100%" height="100%"><AreaChart data={metrics.data.points}>
        <XAxis dataKey="time" type="number" domain={['dataMin','dataMax']} tickFormatter={ms => timeLabel.format(ms)} tick={{fill:'#a3a3a3'}}/>
        <YAxis tick={{fill:'#a3a3a3'}}/>
        <Tooltip labelFormatter={ms => logLabel.format(Number(ms))} contentStyle={{background:'#141414',border:'1px solid #292929'}}/>
        <Area dataKey="value" name={prom.metricName} stroke="#fafafa" fill="#737373" fillOpacity={0.2} dot={metrics.data.points.length === 1} isAnimationActive={false}/>
       </AreaChart></ResponsiveContainer>
      </div>
     </>
    : <EmptyState title="Sem amostras no período" detail="Confira o nome da métrica, o label e o intervalo selecionado."/>)}
  </section>}
  {loki && <section className="panel panel-pad section">
   <h2 className="section-title">Logs · Loki</h2>
   <p className="secondary">{loki.labelName} = {loki.labelValue}</p>
   {logs.isFetching && <p role="status">Consultando logs…</p>}
   {logs.isError && <p className="notice" role="alert">{describeError(logs.error)}</p>}
   {logs.isSuccess && (logs.data.logs.length
    ? <>
      {logs.data.limitReached && <p className="notice">Limite de 100 linhas atingido. Selecione um período menor para refinar a consulta.</p>}
      <ul className="telemetry-logs">
       {logs.data.logs.map((entry,index) => <li key={`${entry.time}-${index}`}>
        <time dateTime={entry.time}>{logLabel.format(new Date(entry.time))}</time><code>{entry.line}</code>
       </li>)}
      </ul>
     </>
    : <EmptyState title="Sem logs no período" detail="Confira se a aplicação está enviando logs com esse label."/>)}
  </section>}
 </>;
}

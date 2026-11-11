import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { ArrowUpRight, Check, CirclePlay, Plus, RefreshCw, Settings2 } from 'lucide-react';
import { useAppState } from '../../app/AppState';
import { activity, alerts, incidents as seedIncidents, investigations, logLines, serviceSeries, services, type Service } from '../../mocks/data';
import { mockService } from '../../services/mock-service';
import { Button, DataTable, Dialog, EmptyState, LinkButton, PageHeader, Pager, SearchBox, Select, Severity, StateText, TableLink } from '../../components/shared/Primitives';

function MiniMetrics() {
 const { incidents, sources, selectedServices }=useAppState();
 const selected=services.filter(service=>selectedServices.includes(service.name));
 const healthy=selected.filter(service=>service.status==='Saudável').length;
 return <div className="metric-strip">{[['Serviços',selected.length,'em monitoramento'],['Saudáveis',healthy,'sem degradação'],['Incidentes ativos',incidents.filter(i=>i.status!=='Resolvido').length,'em acompanhamento'],['Fontes conectadas',sources.filter(s=>s.enabled).length,'simulações locais']].map(([label,value,note])=><div className="metric" key={String(label)}><div className="metric-label">{label}</div><div className="metric-value">{value}<span className="metric-note">{note}</span></div></div>)}</div>;
}
const todayLocal=()=>{const now=new Date();return `${now.getFullYear()}-${String(now.getMonth()+1).padStart(2,'0')}-${String(now.getDate()).padStart(2,'0')}`;};
export function OverviewPage() {
 const { incidents,notify,selectedServices,settings }=useAppState();const [environment,setEnvironment]=useState(settings.defaultEnvironment);const [range,setRange]=useState('Últimas 24 horas');
 const serviceQuery=useQuery({queryKey:['demo','services'],queryFn:()=>mockService.load(services)});
 if(serviceQuery.isLoading)return <><PageHeader title="Visão geral" subtitle="Carregando estado local de demonstração…"/><div className="panel panel-pad">{[1,2,3,4].map(n=><div key={n} className="skeleton" style={{height:38,marginBottom:8}}/>)}</div></>;
 if(serviceQuery.error)return <><PageHeader title="Visão geral" subtitle="Não foi possível carregar os dados locais."/><div className="notice">Falha ao ler o conjunto de demonstração. Tente novamente.</div><div style={{marginTop:12}}><Button onClick={()=>void serviceQuery.refetch()}>Tentar novamente</Button></div></>;
 const inventory=(serviceQuery.data??services).filter(service=>selectedServices.includes(service.name));
 const incidentRows=incidents.filter(x=>x.status!=='Resolvido'&&selectedServices.includes(x.service)&&(environment==='Todos os ambientes'||inventory.find(s=>s.name===x.service)?.environment===environment));
 const serviceRows=inventory.filter(s=>environment==='Todos os ambientes'||s.environment===environment);
 return <><PageHeader title="Visão geral" subtitle="Estado atual dos serviços e incidentes." actions={<><Select value={environment} onChange={setEnvironment} options={['Todos os ambientes','Produção','Staging']} ariaLabel="Ambiente"/><Select value={range} onChange={setRange} options={['Última hora','Últimas 24 horas','7 dias']} ariaLabel="Período"/><Button onClick={()=>notify(`Dados de demonstração atualizados · janela: ${range}.`)}><RefreshCw/>Atualizar</Button></>}/><MiniMetrics/>
 <div className="section"><div className="section-head"><h2 className="section-title">Incidentes ativos</h2><Link to="/incidents" className="section-meta">Ver todos →</Link></div><DataTable columns={['Severidade','Incidente','Serviço','Estado','Início','Investigação']} rows={incidentRows.map(i=>[<Severity value={i.severity}/>,<TableLink to={`/incidents/${i.id}`}>{i.title}</TableLink>,i.service,<StateText value={i.status}/>,i.started,<Link className="mono" to={`/investigations/${i.investigation}`}>{i.investigation}</Link>])}/></div>
 <div className="section"><div className="section-head"><h2 className="section-title">Estado dos serviços</h2><Link to="/services" className="section-meta">Todos os serviços →</Link></div><DataTable columns={['Serviço','Ambiente','Estado','Taxa de erro','Latência p95','Atualização']} rows={serviceRows.map(s=>[<TableLink to={`/services/${s.id}`}>{s.name}</TableLink>,s.environment,<StateText value={s.status}/>,<span className="mono">{s.errorRate}</span>,<span className="mono">{s.latency}</span>,s.updated])}/></div>
 <div className="two-col"><div className="section"><div className="section-head"><h2 className="section-title">Atividade recente</h2><Link to="/activity" className="section-meta">Ver atividade →</Link></div><div className="panel panel-pad">{activity.slice(0,4).map((a,i)=><div className="list-row" key={i}><span className="timeline-time">{a.time}</span><div className="timeline-body"><div className="timeline-title">{a.event}</div><div className="timeline-desc">{a.detail}</div></div></div>)}</div></div><div className="section"><div className="section-head"><h2 className="section-title">Investigações recentes</h2><Link to="/investigations" className="section-meta">Histórico →</Link></div><div className="panel panel-pad">{investigations.slice(0,3).map(i=><Link to={`/investigations/${i.id}`} className="list-row" key={i.id}><span className="timeline-time">{i.started}</span><div className="timeline-body"><div className="timeline-title">{i.title}</div><div className="timeline-desc">{i.id} · {i.service} · {i.status}</div></div></Link>)}</div></div></div>
 <div className="notice">Ambiente de demonstração. Indicadores, conexões e eventos exibidos são dados simulados; nenhuma infraestrutura foi consultada.</div></>;
}

function useTable<T>(data:T[],searchable:(item:T)=>string) {
 const [search,setSearch]=useState('');const [page,setPage]=useState(1);
 const filtered=useMemo(()=>data.filter(item=>searchable(item).toLowerCase().includes(search.toLowerCase())),[data,search,searchable]);
 return {search,setSearch,page,setPage,filtered,visible:filtered.slice((page-1)*8,page*8)};
}
export function ServicesPage() {
 const {selectedServices}=useAppState();const [environment,setEnvironment]=useState('Todos');const [sort,setSort]=useState('Nome');const nav=useNavigate();
 const searchBy=useMemo(()=>((s:Service)=>`${s.name} ${s.environment} ${s.source} ${s.status}`),[]);
 const availableServices=services.filter(service=>selectedServices.includes(service.name));
 const table=useTable(availableServices,searchBy);
 const filtered=table.filtered.filter(s=>environment==='Todos'||s.environment===environment).sort((a,b)=>sort==='Nome'?a.name.localeCompare(b.name):a.status.localeCompare(b.status));
 return <><PageHeader title="Serviços" subtitle="Serviços descobertos e telemetria recente." actions={<Button onClick={()=>nav('/data-sources/new')}><Plus/>Adicionar fonte</Button>}/><div className="filters"><SearchBox value={table.search} onChange={v=>{table.setSearch(v);table.setPage(1)}} placeholder="Buscar serviço ou fonte"/><Select value={environment} onChange={setEnvironment} options={['Todos','Produção','Staging']} ariaLabel="Filtrar ambiente"/><Select value={sort} onChange={setSort} options={['Nome','Estado']} ariaLabel="Ordenar serviços"/></div><div className="panel table-wrap"><table><thead><tr>{['Serviço','Ambiente','Fonte de dados','Estado','Taxa de erro','Latência p95','Atualizado'].map(x=><th key={x}>{x}</th>)}</tr></thead><tbody>{filtered.slice((table.page-1)*8,table.page*8).map(s=><tr className="row-link" key={s.id} onClick={()=>nav(`/services/${s.id}`)}><td className="primary-cell">{s.name}</td><td>{s.environment}</td><td>{s.source}</td><td><StateText value={s.status}/></td><td className="mono">{s.errorRate}</td><td className="mono">{s.latency}</td><td>{s.updated}</td></tr>)}</tbody></table><Pager total={filtered.length} page={table.page} size={8} onPage={table.setPage}/></div></>;
}
export function IncidentsPage() {
 const {incidents}=useAppState();const nav=useNavigate();const [sev,setSev]=useState('Todas');const [status,setStatus]=useState('Todos');const [env,setEnv]=useState('Todos');const [service,setService]=useState('Todos os serviços');const [fromDate,setFromDate]=useState('');const [toDate,setToDate]=useState('');
 const searchBy=useMemo(()=>((i:typeof incidents[number])=>`${i.id} ${i.title} ${i.service} ${i.assignee}`),[]);
 const table=useTable(incidents,searchBy);
 const dateFits=(!fromDate||fromDate<=todayLocal())&&(!toDate||toDate>=todayLocal());
 const matched=table.filtered.filter(i=>dateFits&&(sev==='Todas'||i.severity===sev)&&(status==='Todos'||i.status===status)&&(env==='Todos'||services.find(s=>s.name===i.service)?.environment===env)&&(service==='Todos os serviços'||i.service===service));
 const rows=matched.slice((table.page-1)*8,table.page*8);
 return <><PageHeader title="Incidentes" subtitle="Eventos operacionais que requerem acompanhamento."/><div className="filters"><SearchBox value={table.search} onChange={v=>table.setSearch(v)} placeholder="Buscar por ID, título ou serviço"/><Select value={sev} onChange={setSev} options={['Todas','Crítica','Alta','Média']} ariaLabel="Filtrar severidade"/><Select value={status} onChange={setStatus} options={['Todos','Aberto','Investigando','Resolvido']} ariaLabel="Filtrar estado"/><Select value={service} onChange={setService} options={['Todos os serviços',...services.map(s=>s.name)]} ariaLabel="Filtrar serviço"/><Select value={env} onChange={setEnv} options={['Todos','Produção','Staging']} ariaLabel="Filtrar ambiente"/><input className="input" type="date" value={fromDate} onChange={e=>setFromDate(e.target.value)} aria-label="Data inicial"/><input className="input" type="date" value={toDate} onChange={e=>setToDate(e.target.value)} aria-label="Data final"/></div><div className="panel table-wrap"><table><thead><tr>{['Severidade','ID','Incidente','Serviço afetado','Estado','Início','Investigação'].map(x=><th key={x}>{x}</th>)}</tr></thead><tbody>{rows.map(i=><tr className="row-link" key={i.id} onClick={()=>nav(`/incidents/${i.id}`)}><td><Severity value={i.severity}/></td><td className="mono">{i.id}</td><td className="primary-cell">{i.title}</td><td>{i.service}</td><td><StateText value={i.status}/></td><td>{i.started}</td><td className="mono">{i.investigation}</td></tr>)}</tbody></table><Pager total={matched.length} page={table.page} size={8} onPage={table.setPage}/></div></>;
}
export function InvestigationsPage() {
 const [search,setSearch]=useState('');const [status,setStatus]=useState('Todos os estados');
 const rows=investigations.filter(i=>`${i.id} ${i.title} ${i.service} ${i.status}`.toLowerCase().includes(search.toLowerCase())&&(status==='Todos os estados'||i.status===status));
 return <><PageHeader title="Investigações" subtitle="Histórico de análises simuladas e evidências correlacionadas." actions={<span className="notice">Execução simulada · sem chamadas de IA</span>}/><div className="filters"><SearchBox value={search} onChange={setSearch} placeholder="Buscar investigações"/><Select value={status} onChange={setStatus} options={['Todos os estados','Em andamento','Concluída','Inconclusiva']} ariaLabel="Estado da investigação"/></div><DataTable columns={['ID','Investigação','Incidente','Serviço','Estado','Início','Fontes']} rows={rows.map(i=>[<TableLink to={`/investigations/${i.id}`}>{i.id}</TableLink>,<TableLink to={`/investigations/${i.id}`}>{i.title}</TableLink>,<Link to={`/incidents/${i.incidentId}`} className="mono">{i.incidentId}</Link>,i.service,<StateText value={i.status}/>,i.started,i.sources.join(', ')])}/></>;
}
export function DataSourcesPage() {
 const {sources,notify,updateSource,removeSource}=useAppState();const nav=useNavigate();const [search,setSearch]=useState('');const [provider,setProvider]=useState('Todos os provedores');const [pendingRemoval,setPendingRemoval]=useState<string|null>(null);
 const visible=sources.filter(s=>`${s.name} ${s.provider} ${s.endpoint}`.toLowerCase().includes(search.toLowerCase())&&(provider==='Todos os provedores'||s.provider===provider));
 return <><PageHeader title="Fontes de dados" subtitle="Conexões locais simuladas para métricas, logs e eventos." actions={<Button variant="primary" onClick={()=>nav('/data-sources/new')}><Plus/>Adicionar fonte</Button>}/><div className="filters"><SearchBox value={search} onChange={setSearch} placeholder="Buscar fonte ou endpoint"/><Select value={provider} onChange={setProvider} options={['Todos os provedores','Prometheus','Loki','Grafana','AWS CloudWatch']} ariaLabel="Filtrar provedor"/></div><div className="notice" style={{marginBottom:14}}>Todos os testes são demonstrações locais. Nenhum endpoint externo é acessado.</div><DataTable columns={['Nome','Provedor','Endpoint','Estado','Telemetria','Verificado','Ações']} rows={visible.map(s=>[<TableLink to={`/data-sources/${s.id}`}>{s.name}</TableLink>,s.provider,<span className="mono">{s.endpoint}</span>,<StateText value={s.status}/>,s.telemetry.join(', '),s.checked,<span style={{display:'flex',gap:6}}><Button onClick={async()=>notify((await mockService.testConnection(s.name)).message)}>Testar</Button><Button onClick={()=>updateSource({...s,enabled:!s.enabled,status:s.enabled?'Desativado':'Conectado (simulado)'})}>{s.enabled?'Desativar':'Ativar'}</Button><Button onClick={()=>setPendingRemoval(s.id)}>Remover</Button></span>])}/>{pendingRemoval&&<Dialog title="Remover fonte de dados?" onClose={()=>setPendingRemoval(null)}><p className="secondary">A fonte será removida apenas do estado desta sessão. Nenhum recurso externo será alterado.</p><div className="modal-actions"><Button onClick={()=>setPendingRemoval(null)}>Cancelar</Button><Button variant="danger" onClick={()=>{removeSource(pendingRemoval);setPendingRemoval(null);notify('Fonte removida da sessão local.');}}>Remover fonte</Button></div></Dialog>}</>;
}
export function AlertsPage() {
 const [search,setSearch]=useState('');const [state,setState]=useState('Todos os estados');const [severity,setSeverity]=useState('Todas as severidades');
 const rows=alerts.filter(a=>`${a.name} ${a.service} ${a.source}`.toLowerCase().includes(search.toLowerCase())&&(state==='Todos os estados'||a.state===state)&&(severity==='Todas as severidades'||a.severity===severity));
 return <><PageHeader title="Alertas" subtitle="Eventos recebidos das fontes de monitoramento." actions={<LinkButton to="/alerts/settings"><Settings2/>Configurações</LinkButton>}/><div className="filters"><SearchBox value={search} onChange={setSearch} placeholder="Buscar alertas"/><Select value={state} onChange={setState} options={['Todos os estados','Disparado','Resolvido']} ariaLabel="Estado"/><Select value={severity} onChange={setSeverity} options={['Todas as severidades','Crítica','Alta','Média','Baixa']} ariaLabel="Severidade"/></div><DataTable columns={['Fonte','Regra','Serviço','Severidade','Estado','Disparado','Atualizado']} rows={rows.map(a=>[a.source,<TableLink to={`/alerts/${a.id}`}>{a.name}</TableLink>,a.service,<Severity value={a.severity}/>,<StateText value={a.state}/>,a.triggered,a.updated])}/><div className="section"><div className="section-head"><h2 className="section-title">Comportamento de alertas</h2><Link to="/alerts/settings" className="section-meta">Editar preferências →</Link></div><p className="muted">As regras e notificações são exemplos locais. OpsWatch não executa um mecanismo de monitoramento.</p></div></>;
}
export function ActivityPage() {
 const [search,setSearch]=useState('');const [type,setType]=useState('Todos os tipos');const [user,setUser]=useState('Todos os usuários');const [service,setService]=useState('Todos os serviços');const [date,setDate]=useState('');
 const rows=activity.filter(a=>`${a.event} ${a.detail} ${a.user} ${a.service}`.toLowerCase().includes(search.toLowerCase())&&(type==='Todos os tipos'||a.type===type)&&(user==='Todos os usuários'||a.user===user)&&(service==='Todos os serviços'||a.service===service)&&(!date||a.date===date));
 const activityServices=['Todos os serviços',...new Set(activity.map(a=>a.service))];
 return <><PageHeader title="Atividade" subtitle="Registro cronológico de alterações e eventos operacionais."/><div className="filters"><SearchBox value={search} onChange={setSearch} placeholder="Buscar atividade"/><Select value={type} onChange={setType} options={['Todos os tipos','Incidente','Investigação','Evento','Configuração']} ariaLabel="Tipo de evento"/><Select value={user} onChange={setUser} options={['Todos os usuários','Marina Costa','Rafael Lima','Sistema local (simulado)']} ariaLabel="Usuário"/><Select value={service} onChange={setService} options={activityServices} ariaLabel="Serviço"/><input className="input" type="date" value={date} onChange={e=>setDate(e.target.value)} aria-label="Filtrar por data"/></div><div className="panel panel-pad">{rows.length?rows.map((a,i)=><div className="list-row" key={i}><span className="timeline-time">{a.time}</span><div className="timeline-body"><div className="timeline-title">{a.event}</div><div className="timeline-desc">{a.detail} · {a.user}</div></div><span className="section-meta">{a.service}</span></div>):<EmptyState title="Nenhuma atividade" detail="Ajuste os filtros para consultar outros registros."/ >}</div></>;
}

function ChartPanel({title,unit}:{title:string;unit:string}) {
 const data=serviceSeries.map((v,i)=>({time:`${String(14+Math.floor(i/4)).padStart(2,'0')}:${String((i%4)*15).padStart(2,'0')}`,value:Math.max(8, v+(title.includes('erro')? (i>25?20:0):i*8))}));
 return <div className="panel panel-pad"><div className="section-head"><h3 className="section-title">{title}</h3><span className="section-meta">últimas 12 h · {unit}</span></div><div className="chart"><ResponsiveContainer width="100%" height="100%"><AreaChart data={data}><CartesianGrid stroke="var(--line-soft)" vertical={false}/><XAxis dataKey="time" tick={{fill:'var(--muted)',fontSize:9}} axisLine={{stroke:'var(--line)'}} tickLine={false} interval={11}/><YAxis tick={{fill:'var(--muted)',fontSize:9}} axisLine={false} tickLine={false} width={30}/><Tooltip contentStyle={{background:'var(--glass-solid)',border:'1px solid var(--line)',fontSize:11}}/><Area type="monotone" dataKey="value" stroke="var(--accent)" strokeWidth={1.5} fill="transparent" dot={false}/></AreaChart></ResponsiveContainer></div></div>;
}
function MissingResource({ title, to }: { title: string; to: string }) {
 return <><PageHeader title={title} subtitle="Não há um registro com este identificador."/><LinkButton to={to}>Voltar à lista</LinkButton></>;
}
export function ServiceDetailPage() {
 const {id}=useParams();const service=services.find(s=>s.id===id);const {notify}=useAppState();
 const [tab,setTab]=useState('Visão geral');
 if (!service) return <MissingResource title="Serviço não encontrado" to="/services"/>;
 const inc=seedIncidents.filter(i=>i.service===service.name);
 const investigation=investigations.filter(i=>i.service===service.name);
 return <><PageHeader title={service.name} subtitle={`${service.type} · ${service.region}`} actions={<><StateText value={service.status}/><Button onClick={()=>notify('Métricas de demonstração atualizadas. Nenhuma fonte real foi consultada.')}><RefreshCw/>Atualizar</Button></>}/><div className="detail-grid">{[['Ambiente',service.environment],['Fonte de dados',service.source],['Última atualização',service.updated],['Requisições',service.requestRate],['Taxa de erro',service.errorRate],['Latência p95',service.latency],['Identificador',service.id]].map(([a,b])=><div className="detail-field" key={a}><div className="field-label">{a}</div><div className="field-value">{b}</div></div>)}</div>
 <div className="tabs">{['Visão geral','Eventos','Incidentes','Alertas','Investigações'].map(t=><button className={`tab ${tab===t?'active':''}`} onClick={()=>setTab(t)} key={t}>{t}</button>)}</div>
 {tab==='Visão geral'?<><div className="two-col"><ChartPanel title="Taxa de erro" unit="requisições/s"/><ChartPanel title="Latência p95" unit="ms"/></div><div className="section"><div className="section-head"><h2 className="section-title">Incidentes associados</h2><span className="section-meta">{inc.length} registro(s)</span></div><DataTable columns={['ID','Incidente','Severidade','Estado','Início']} rows={inc.map(i=>[<TableLink to={`/incidents/${i.id}`}>{i.id}</TableLink>,i.title,<Severity value={i.severity}/>,<StateText value={i.status}/>,i.started])}/></div><div className="notice">Métricas ilustrativas geradas a partir do conjunto de demonstração, sem consulta ao serviço real.</div></>:tab==='Eventos'?<div className="panel panel-pad">{service.events.map((e,i)=><div className="list-row" key={i}><span className="timeline-time">Hoje, 14:{38-i*3}</span><div className="timeline-body"><div className="timeline-title">{e}</div><div className="timeline-desc">Evento de exemplo · {service.source}</div></div></div>)}</div>:tab==='Incidentes'?<DataTable columns={['ID','Incidente','Severidade','Estado','Início']} rows={inc.map(i=>[<TableLink to={`/incidents/${i.id}`}>{i.id}</TableLink>,i.title,<Severity value={i.severity}/>,<StateText value={i.status}/>,i.started])}/>:tab==='Alertas'?<DataTable columns={['Alerta','Estado','Disparado','Fonte']} rows={alerts.filter(a=>a.service===service.name).map(a=>[<TableLink to={`/alerts/${a.id}`}>{a.name}</TableLink>,a.state,a.triggered,a.source])}/>:<DataTable columns={['ID','Resumo','Estado','Início']} rows={investigation.map(i=>[<TableLink to={`/investigations/${i.id}`}>{i.id}</TableLink>,i.title,i.status,i.started])}/>}</>;
}
export function IncidentDetailPage() {
 const {id}=useParams();const {incidents,updateIncident,notify}=useAppState();const inc=incidents.find(x=>x.id===id);
 const [tab,setTab]=useState('Visão geral');if (!inc) return <MissingResource title="Incidente não encontrado" to="/incidents"/>;
 return <><PageHeader title={inc.title} subtitle={`${inc.id} · iniciado ${inc.started}`} actions={<><Select value={inc.status} onChange={v=>{updateIncident(inc.id,{status:v as typeof inc.status});notify(`Estado atualizado para ${v} (simulado).`);}} options={['Aberto','Investigando','Resolvido']} ariaLabel="Atualizar estado"/><Select value={inc.assignee} onChange={v=>{updateIncident(inc.id,{assignee:v});notify(`Atribuição atualizada para ${v}.`);}} options={['Não atribuído','Marina Costa','Rafael Lima']} ariaLabel="Atribuir responsável"/></>}/><div className="detail-grid">{[['ID',inc.id],['Severidade',inc.severity],['Estado',inc.status],['Serviço afetado',<Link to={`/services/${services.find(s=>s.name===inc.service)?.id}`} className="primary-cell">{inc.service}</Link>],['Ambiente','Produção'],['Início',inc.started],['Responsável',inc.assignee],['Duração','21 min']].map(([a,b])=><div className="detail-field" key={String(a)}><div className="field-label">{a}</div><div className="field-value">{b}</div></div>)}</div><div className="notice" style={{marginBottom:16}}><Severity value={inc.severity}/> <span style={{marginLeft:10}}>{inc.impact}</span></div><div className="tabs">{['Visão geral','Investigação','Evidências','Linha do tempo'].map(t=><button className={`tab ${tab===t?'active':''}`} onClick={()=>setTab(t)} key={t}>{t}</button>)}</div>
 {tab==='Visão geral'?<div className="two-col"><div><div className="section-head"><h2 className="section-title">Resumo operacional</h2></div><div className="panel panel-pad"><p className="secondary" style={{lineHeight:1.7,margin:0}}>{inc.impact}</p><div className="section" style={{marginBottom:0}}><div className="field-label">Serviço</div><p><Link to={`/services/${services.find(s=>s.name===inc.service)?.id}`} className="primary-cell">{inc.service} ↗</Link></p><div className="field-label">Investigação associada</div><p><Link to={`/investigations/${inc.investigation}`} className="primary-cell">{inc.investigation} · Abrir espaço de investigação ↗</Link></p></div></div></div><div><div className="section-head"><h2 className="section-title">Acompanhamento</h2></div><div className="panel panel-pad">{[['Alerta','Disparado'],['Incidente','Criado'],['Investigação','Em andamento']].map(([a,b])=><div className="list-row" key={a}><i className="dot"/><div className="timeline-body"><div className="timeline-title">{a}</div><div className="timeline-desc">{b} · horário local simulado</div></div></div>)}</div></div></div>:tab==='Investigação'?<InvestigationWorkspace id={inc.investigation}/>:tab==='Evidências'?<EvidencePanel/>:<div className="panel panel-pad">{[['14:41','Investigação iniciada por Marina Costa'],['14:38','Incidente criado a partir do alerta ALT-8821'],['14:38','Alerta CheckoutHttp5xxRateHigh disparado'],['14:32','Deploy v2.18.3 observado']].map(([time,text])=><div className="list-row" key={time}><span className="timeline-time">Hoje, {time}</span><div className="timeline-body"><div className="timeline-title">{text}</div><div className="timeline-desc">Registro local simulado</div></div></div>)}</div>}</>;
}
function EvidencePanel() {
 const [q,setQ]=useState('');const [kind,setKind]=useState('Todas');
 const events=[...logLines.map(line=>({kind:'Logs',line})),{kind:'Métricas',line:'14:38:00 · checkout_http_5xx_rate = 4,82% · Prometheus Local'},{kind:'Evento',line:'14:32:20 · deploy checkout-service v2.18.3'},{kind:'Alerta',line:'14:38:04 · CheckoutHttp5xxRateHigh · Prometheus Local'}];
 const filtered=events.filter(e=>(kind==='Todas'||e.kind===kind)&&e.line.toLowerCase().includes(q.toLowerCase()));
 return <><div className="filters"><SearchBox value={q} onChange={setQ} placeholder="Buscar nas evidências"/><Select value={kind} onChange={setKind} options={['Todas','Logs','Métricas','Evento','Alerta']} ariaLabel="Tipo de evidência"/></div><div className="code">{filtered.map(e=>`[${e.kind.toUpperCase()}] ${e.line}`).join('\n')||'Nenhuma evidência corresponde aos filtros.'}</div><p className="section-meta">Fontes: Loki Production · Prometheus Local · registros simulados.</p></>;
}
function InvestigationWorkspace({ id }: { id: string }) {
 const investigation = investigations.find(item => item.id === id);
 if (!investigation) return <MissingResource title="Investigação não encontrada" to="/investigations"/>;
 return <InvestigationContent key={id} investigation={investigation}/>;
}
function InvestigationContent({ investigation }: { investigation: (typeof investigations)[number] }) {
 const { id } = investigation;
 type ProgressStatus = 'Não iniciada' | 'Na fila' | 'Em execução' | 'Concluída' | 'Inconclusiva' | 'Falhou';
 const [followup, setFollowup] = useState('');
 const [running, setRunning] = useState(false);
 const [progress, setProgress] = useState<ProgressStatus>(investigation.status === 'Concluída' ? 'Concluída' : 'Em execução');
 const [completedSteps, setCompletedSteps] = useState(investigation.status === 'Concluída' ? 4 : 3);
 const [simulatedResult, setSimulatedResult] = useState<'Concluída' | 'Inconclusiva' | 'Falhou'>('Concluída');
 const { notify } = useAppState();
 const stepLabels = ['Contexto carregado', 'Evidências correlacionadas', 'Hipóteses organizadas', 'Revisão humana pendente'];
 const start = async () => {
  setRunning(true);
  setProgress('Na fila');
  setCompletedSteps(0);
  await new Promise(resolve => window.setTimeout(resolve, 220));
  setProgress('Em execução');
  for (let count = 1; count <= 3; count += 1) {
   await new Promise(resolve => window.setTimeout(resolve, 180));
   setCompletedSteps(count);
  }
  try {
   await mockService.startInvestigation(id);
   setProgress(simulatedResult);
   setCompletedSteps(simulatedResult === 'Concluída' ? 4 : simulatedResult === 'Inconclusiva' ? 3 : 2);
   notify(`Resultado simulado: ${simulatedResult.toLowerCase()}. Nenhuma análise externa foi executada.`);
  } catch {
   setProgress('Falhou');
   setCompletedSteps(2);
   notify('A simulação falhou localmente. Nenhuma fonte externa foi consultada.');
  } finally {
   setRunning(false);
  }
 };
 return <div className="three-col">
  <aside className="panel panel-pad">
   <div className="field-label">Contexto</div>
   <p className="primary-cell">{investigation.incidentId}</p>
   <p><Link className="secondary" to={`/incidents/${investigation.incidentId}`}>{investigation.title} ↗</Link></p>
   <div className="field-label">Serviço</div>
   <p><Link className="primary-cell" to={`/services/${services.find(service => service.name === investigation.service)?.id}`}>{investigation.service}</Link></p>
   <div className="field-label">Início · duração</div>
   <p className="secondary">{investigation.started} · 4 min (simulado)</p>
   <div className="field-label">Fontes consultadas</div>
   <p className="secondary">{investigation.sources.join(' · ')}</p>
   <div className="field-label">Estado da execução</div>
   <StateText value={progress}/>
   <div className="field-label" style={{ marginTop: 16 }}>Progresso simulado</div>
   <ol className="steps" aria-label="Etapas da investigação">{stepLabels.map((label, index) => { const done = index < completedSteps; const current = index === completedSteps && progress === 'Em execução'; return <li key={label} className={`step ${done ? 'done' : ''} ${current ? 'current' : ''}`} style={{ ['--d' as string]: `${index * 0.18}s` }} aria-current={current ? 'step' : undefined}><span className="step-node">{done && <Check aria-hidden="true"/>}</span><span className="step-label">{label}</span></li>; })}</ol>
  </aside>
  <section>
   <div className="section-head"><h2 className="section-title">Síntese da investigação</h2><span className="section-meta">Resultado demonstrativo</span></div>
   <div className="notice" style={{ marginBottom: 12 }}>Esta investigação usa dados fixos de demonstração. Não houve chamada a um provedor de IA.</div>
   <p className="secondary" style={{ lineHeight: 1.75 }}>{investigation.summary}</p>
   <div className="section">
    <div className="section-head"><h3 className="section-title">Hipótese de causa</h3></div>
    <div className="panel panel-pad">
     <div className="timeline-title">{investigation.hypothesis}</div>
     <div className="two-col" style={{ marginTop: 14 }}>
      <div>
       <div className="field-label">Evidências favoráveis</div>
       {investigation.evidence.map(evidence => <p className="timeline-desc" key={evidence}>— {evidence}</p>)}
       <div className="field-label" style={{ marginTop: 12 }}>Evidências em conflito</div>
       {investigation.conflictingEvidence.map(evidence => <p className="timeline-desc" key={evidence}>— {evidence}</p>)}
      </div>
      <div><div className="field-label">Informação ausente</div><p className="timeline-desc">{investigation.missing}</p></div>
     </div>
    </div>
   </div>
   <div className="section">
    <div className="section-head"><h3 className="section-title">Ação sugerida · revisão humana obrigatória</h3></div>
    <div className="panel panel-pad">
     <p className="secondary">{investigation.action}</p>
     <p className="timeline-desc"><strong>Serviço:</strong> {investigation.service}</p>
     <p className="timeline-desc"><strong>Raciocínio técnico:</strong> {investigation.hypothesis}</p>
     <p className="timeline-desc"><strong>Risco:</strong> {investigation.risk}</p>
     <Button onClick={() => notify('Recomendação marcada para revisão humana. Nenhuma ação foi executada.')}>Marcar para revisão</Button>
    </div>
   </div>
   <div className="section">
    <div className="section-head"><h3 className="section-title">Acompanhamento</h3></div>
    <form onSubmit={event => { event.preventDefault(); if (followup.trim()) { notify('Pergunta registrada apenas nesta sessão de demonstração.'); setFollowup(''); } }}>
     <label className="form-field"><span>Pergunta de acompanhamento</span><textarea className="textarea" rows={3} value={followup} onChange={event => setFollowup(event.target.value)} placeholder="Registre uma pergunta para a próxima revisão"/></label>
     <label className="form-field" style={{ marginTop: 10 }}>Desfecho da simulação<select className="select" value={simulatedResult} onChange={event => setSimulatedResult(event.target.value as typeof simulatedResult)}><option>Concluída</option><option>Inconclusiva</option><option>Falhou</option></select></label>
     <div style={{ display: 'flex', gap: 8, marginTop: 9 }}>
      <Button type="submit" disabled={!followup.trim()}>Registrar pergunta</Button>
      <Button onClick={start} disabled={running}><CirclePlay/>{running ? 'Simulando etapas…' : 'Continuar investigação'}</Button>
      <Button onClick={() => { setProgress('Não iniciada'); setCompletedSteps(0); }} disabled={running}>Redefinir estado</Button>
     </div>
    </form>
   </div>
  </section>
  <aside>
   <div className="section-head"><h3 className="section-title">Referências</h3></div>
   <div className="panel panel-pad">
    <div className="field-label">Evidências relacionadas</div>
    {investigation.evidence.map((evidence, index) => <div className="list-row" key={evidence}><span className="timeline-time">REF-{String(index + 1).padStart(2, '0')}</span><div className="timeline-body"><div className="timeline-desc">{evidence}</div></div></div>)}
    <div className="field-label" style={{ marginTop: 14 }}>Logs recentes</div>
    <div className="code" style={{ padding: 8 }}>{logLines.slice(0, 3).join('\n')}</div>
    <div className="field-label" style={{ marginTop: 14 }}>Métricas</div>
    <p className="timeline-desc">HTTP 5xx · pool ativo · latência p95</p>
    <div className="field-label">Fontes</div>
    <p className="timeline-desc">{investigation.sources.join(', ')}</p>
   </div>
  </aside>
 </div>;
}
export function InvestigationDetailPage() {
 const { id } = useParams();
 const investigation = investigations.find(item => item.id === id);
 if (!investigation) return <MissingResource title="Investigação não encontrada" to="/investigations"/>;
 return <><PageHeader title={`Investigação ${investigation.id}`} subtitle="Espaço de análise técnica com dados simulados." actions={<StateText value={investigation.status}/>}/><InvestigationContent key={investigation.id} investigation={investigation}/></>;
}
const diagnosticGuidance = {
 'Conexão recusada': 'O host respondeu, mas a porta recusou a conexão. Confirme se o serviço está ativo, valide a porta configurada e revise a rota entre esta instância e o endpoint.',
 'Timeout': 'O endpoint não respondeu dentro do tempo esperado. Verifique latência, firewall e disponibilidade; aumente o timeout somente depois de confirmar a causa.',
 'Não autorizado': 'A fonte recusou a autenticação. Confirme o método configurado e a validade/escopo do token no servidor; não cole credenciais reais nesta demonstração.',
 'Permissão ausente': 'A identidade de leitura não possui acesso ao recurso solicitado. Revise as permissões somente de leitura para métricas, logs ou eventos necessários.',
 'Endpoint inválido': 'O endereço não corresponde ao formato esperado. Confira esquema, hostname, porta e caminho da API do provedor.',
 'Fonte indisponível': 'A fonte pode estar em manutenção ou sem responder. Confirme o estado do serviço e tente novamente após a recuperação.',
} as const;
type DiagnosticScenario = keyof typeof diagnosticGuidance;
export function SourceDetailPage() {
 const {id}=useParams();const {sources,updateSource,removeSource,notify}=useAppState();const source=sources.find(s=>s.id===id);const nav=useNavigate();const [edit,setEdit]=useState(false);const [confirmRemoval,setConfirmRemoval]=useState(false);const [diagnostic,setDiagnostic]=useState<DiagnosticScenario>('Endpoint inválido');const [diagnosticResult,setDiagnosticResult]=useState('');
 if(!source)return <><PageHeader title="Fonte não encontrada"/><EmptyState title="Nenhuma fonte corresponde a este endereço" detail="Volte à lista de fontes para continuar."/><LinkButton to="/data-sources">Voltar às fontes</LinkButton></>;
 return <><PageHeader title={source.name} subtitle={`${source.provider} · configuração local`} actions={<><Button onClick={async()=>notify((await mockService.testConnection(source.name)).message)}><RefreshCw/>Testar conexão</Button><Button onClick={()=>setEdit(true)}>Editar</Button><Button onClick={()=>{updateSource({...source,enabled:!source.enabled,status:source.enabled?'Desativado':'Conectado (simulado)'});notify('Estado alterado localmente.')}}>{source.enabled?'Desativar':'Ativar'}</Button><Button variant="danger" onClick={()=>setConfirmRemoval(true)}>Remover</Button></>}/><div className="notice" style={{marginBottom:16}}>Diagnóstico demonstrativo. Nenhuma conexão real foi testada.</div><div className="detail-grid">{[['Provedor',source.provider],['Endpoint',source.endpoint],['Estado',source.status],['Última verificação',source.checked],['Telemetria',source.telemetry.join(', ')],['Autenticação',source.auth],['Habilitada',source.enabled?'Sim':'Não'],['Modo','Simulação local']].map(([a,b])=><div className="detail-field" key={a}><div className="field-label">{a}</div><div className="field-value">{b}</div></div>)}</div><div className="section"><div className="section-head"><h2 className="section-title">Diagnóstico</h2><Button onClick={async()=>notify((await mockService.testConnection(source.name)).message)}>Executar teste simulado</Button></div><div className="panel panel-pad"><div className="list-row"><i className="dot"/><div className="timeline-body"><div className="timeline-title">{source.status}</div><div className="timeline-desc">Resposta de demonstração · {source.checked}</div></div></div><label className="form-field" style={{marginTop:12}}>Cenário técnico<select className="select" value={diagnostic} onChange={event=>{setDiagnostic(event.target.value as DiagnosticScenario);setDiagnosticResult('');}}>{Object.keys(diagnosticGuidance).map(scenario=><option key={scenario}>{scenario}</option>)}</select></label><p className="secondary" style={{lineHeight:1.7,marginBottom:8}}>{diagnosticGuidance[diagnostic]}</p><Button onClick={()=>{setDiagnosticResult(`Cenário “${diagnostic}” registrado apenas na sessão local.`);notify('Diagnóstico demonstrativo atualizado.');}}>Exibir orientação</Button>{diagnosticResult&&<p role="status" className="timeline-desc">{diagnosticResult}</p>}<p className="timeline-desc" style={{marginTop:12}}>Esta orientação não verifica a fonte real e não altera configurações externas.</p></div></div>{edit&&<Dialog title="Editar fonte" onClose={()=>setEdit(false)}><form onSubmit={e=>{e.preventDefault();const f=new FormData(e.currentTarget);updateSource({...source,name:String(f.get('name')),endpoint:String(f.get('endpoint'))});setEdit(false);notify('Configuração salva localmente.');}}><label className="form-field">Nome<input className="input" name="name" defaultValue={source.name}/></label><label className="form-field" style={{marginTop:12}}>Endpoint<input className="input" name="endpoint" defaultValue={source.endpoint}/></label><div className="modal-actions"><Button onClick={()=>setEdit(false)}>Cancelar</Button><Button type="submit" variant="primary">Salvar alterações</Button></div></form></Dialog>}{confirmRemoval&&<Dialog title="Remover fonte de dados?" onClose={()=>setConfirmRemoval(false)}><p className="secondary">A fonte será removida apenas desta sessão simulada.</p><div className="modal-actions"><Button onClick={()=>setConfirmRemoval(false)}>Cancelar</Button><Button variant="danger" onClick={()=>{removeSource(source.id);nav('/data-sources');notify('Fonte removida da sessão local.');}}>Remover fonte</Button></div></Dialog>}</>;
}
export function SourceAddPage() {
 const {updateSource,notify}=useAppState();const nav=useNavigate();const [provider,setProvider]=useState('Prometheus');const [name,setName]=useState('Prometheus de demonstração');const [endpoint,setEndpoint]=useState('http://prometheus.local:9090');const [testing,setTesting]=useState(false);
 const updateProvider=(v:string)=>{setProvider(v);setName(v==='AWS CloudWatch'?'AWS CloudWatch':`${v} de demonstração`);setEndpoint(v==='AWS CloudWatch'?'sa-east-1 · opswatch-prod':v==='Loki'?'http://loki.internal:3100':v==='Grafana'?'http://grafana.local:3000':'http://prometheus.local:9090');};
 const test=async()=>{setTesting(true);const result=await mockService.testConnection(name);setTesting(false);notify(result.message);};
 return <><PageHeader title="Adicionar fonte de dados" subtitle="Cadastre uma configuração de demonstração sem conectar endpoints reais."/><div className="two-col"><section><div className="panel panel-pad"><div className="form-grid"><label className="form-field">Provedor<select className="select" value={provider} onChange={e=>updateProvider(e.target.value)}>{['Prometheus','Loki','Grafana','AWS CloudWatch'].map(p=><option key={p}>{p}</option>)}</select></label><label className="form-field">Nome<input className="input" value={name} onChange={e=>setName(e.target.value)}/></label>{provider==='AWS CloudWatch'?<><label className="form-field">Região<input className="input" value="sa-east-1" readOnly/></label><label className="form-field">Método de conexão<select className="select"><option>Perfil de demonstração</option><option>Role simulada</option></select></label><div className="notice form-field full">Permissões em uma instalação real: leitura de métricas e eventos CloudWatch. Não informe credenciais.</div></>:<><label className="form-field full">URL do endpoint<input className="input" value={endpoint} onChange={e=>setEndpoint(e.target.value)}/></label><label className="form-field">Autenticação<select className="select"><option>Sem autenticação</option><option>Basic Auth simulado</option><option>Token simulado</option></select></label><label className="form-field">Timeout (segundos)<input type="number" className="input" defaultValue="10"/></label></>}</div><div className="head-actions" style={{marginTop:16}}><Button onClick={test} disabled={testing}>{testing?'Testando…':'Testar conexão'}</Button><Button variant="primary" onClick={()=>{const src={id:`src-${Date.now()}`,name,provider,endpoint,status:'Conectado (simulado)',telemetry:provider==='Loki'?['Logs']:provider==='AWS CloudWatch'?['Métricas','Eventos']:provider==='Grafana'?['Painéis']:['Métricas'],checked:'agora',auth:'Configuração simulada',enabled:true};updateSource(src);notify('Fonte adicionada à sessão local. Nenhuma conexão real foi feita.');nav('/data-sources');}}>Salvar fonte</Button><Button onClick={()=>nav('/data-sources')}>Cancelar</Button></div></div></section><aside><div className="section-head"><h2 className="section-title">Sobre a simulação</h2></div><div className="panel panel-pad"><p className="secondary" style={{lineHeight:1.7}}>A fonte aparecerá na lista da instância durante esta sessão. Testes apenas aguardam uma resposta local simulada; nenhuma rede ou credencial será utilizada.</p><div className="field-label">TIPOS DE TELEMETRIA</div><p className="timeline-desc">{provider==='Loki'?'Logs':provider==='Grafana'?'Painéis':provider==='AWS CloudWatch'?'Métricas · Eventos':'Métricas'}</p></div></aside></div></>;
}
export function AlertDetailPage() {
 const {id}=useParams();const alert=alerts.find(a=>a.id===id);
 if (!alert) return <MissingResource title="Alerta não encontrado" to="/alerts"/>;
 return <><PageHeader title={alert.name} subtitle={`${alert.id} · ${alert.source}`} actions={<StateText value={alert.state}/>}/><div className="detail-grid">{[['Fonte do alerta',alert.source],['Serviço',<Link to={`/services/${services.find(s=>s.name===alert.service)?.id}`} className="primary-cell">{alert.service}</Link>],['Severidade',alert.severity],['Estado',alert.state],['Disparado',alert.triggered],['Última atualização',alert.updated],['Condição',alert.rule],['Modo','Exemplo simulado']].map(([a,b])=><div className="detail-field" key={String(a)}><div className="field-label">{a}</div><div className="field-value">{b}</div></div>)}</div><div className="two-col"><div><div className="section-head"><h2 className="section-title">Condição de disparo</h2></div><div className="code">{alert.rule}{'\n'}janela: 5 min · origem: {alert.source}{'\n'}avaliação: simulada · sem mecanismo real de alertas</div><div className="section"><div className="section-head"><h2 className="section-title">Ocorrências recentes</h2></div><div className="panel panel-pad"><div className="list-row"><span className="timeline-time">{alert.triggered}</span><div className="timeline-body"><div className="timeline-title">Condição observada no conjunto de demonstração</div><div className="timeline-desc">{alert.service} · {alert.name}</div></div></div></div></div></div><div><div className="section-head"><h2 className="section-title">Incidente relacionado</h2></div><div className="panel panel-pad">{seedIncidents.filter(i=>i.service===alert.service).map(i=><Link className="list-row" to={`/incidents/${i.id}`} key={i.id}><div className="timeline-body"><div className="timeline-title">{i.id} · {i.title}</div><div className="timeline-desc">{i.status} · {i.started}</div></div><ArrowUpRight size={14}/></Link>)||<EmptyState title="Sem incidentes" detail="Nenhum incidente relacionado."/ >}</div></div></div></>;
}

import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Navigate, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { Button, DataTable, LinkButton, PageHeader, StateText, TableLink } from '../../components/shared/Primitives';
import { CatalogState } from './CatalogState';
import { TelemetryPanels } from './TelemetryPanels';
import { archiveService, describeError, getService, getServices, getSources, kindName, saveService, serviceKey, servicesKey, sourcesKey, type Binding, type Kind, type Service, type ServiceDraft, type Source } from './catalog-api';

const kinds = ['prometheus','loki'] as const;

export function ServicesPage({ admin }: { admin: boolean }) {
 const query = useQuery({ queryKey: servicesKey, queryFn: ({signal}) => getServices(signal) });
 const [includeArchived, setIncludeArchived] = useState(false);
 if (!query.data) return <CatalogState error={query.error} title="Serviços" back="/overview" retry={() => void query.refetch()}/>;
 const visible = query.data.filter(service => includeArchived || !service.archived);
 return <>
  <PageHeader title="Serviços" subtitle="Organize suas aplicações e associe métricas e logs por ambiente." actions={admin && <LinkButton to="/services/new">Cadastrar serviço</LinkButton>}/>
  <label className="catalog-filter"><input type="checkbox" checked={includeArchived} onChange={e => setIncludeArchived(e.target.checked)}/> Mostrar arquivados</label>
  <DataTable columns={['Serviço','Ambiente','Fontes','Estado']} empty="Nenhum serviço cadastrado." rows={visible.map(service => [
   <TableLink to={`/services/${service.id}`}>{service.name}</TableLink>, service.environment,
   service.bindings.map(binding => kindName[binding.kind]).join(' · ') || 'Sem fonte',
   <StateText value={service.archived ? 'Arquivado' : 'Ativo'}/>,
  ])}/>
 </>;
}

export function ServicePage({ admin }: { admin: boolean }) {
 const { id = '' } = useParams();
 const query = useQuery({ queryKey: serviceKey(id), queryFn: ({signal}) => getService(id, signal) });
 if (!query.data) return <CatalogState error={query.error} title="Serviço não encontrado" back="/services" retry={() => void query.refetch()}/>;
 return <ServiceDetail key={id} service={query.data} admin={admin}/>;
}

function ServiceDetail({ service, admin }: { service: Service; admin: boolean }) {
 const cache = useQueryClient();
 const id = String(service.id);
 const archive = useMutation({
  mutationFn: () => archiveService(service.id, !service.archived),
  onSuccess: () => {
   cache.setQueryData(serviceKey(id), { ...service, archived: !service.archived });
   void cache.invalidateQueries({queryKey: servicesKey});
   void cache.invalidateQueries({queryKey: ['catalog','telemetry',id]});
  },
 });

 return <>
  <PageHeader title={service.name} subtitle={service.environment} actions={<>
   <LinkButton to="/services">Voltar aos serviços</LinkButton>
   {admin && <><LinkButton to={`/services/${id}/edit`}>Editar serviço</LinkButton>
    <Button disabled={archive.isPending} onClick={() => archive.mutate()}>{service.archived ? 'Reativar serviço' : 'Arquivar serviço'}</Button></>}
  </>}/>
  {service.description && <p className="secondary">{service.description}</p>}
  {archive.error && <p role="alert" className="notice">{describeError(archive.error)}</p>}
  {service.archived
   ? <p className="notice" role="status">Serviço arquivado. Reative o serviço para consultar telemetria.</p>
   : <TelemetryPanels service={service}/>}
 </>;
}

export function ServiceEditPage({ admin, create = false }: { admin: boolean; create?: boolean }) {
 const { id = '' } = useParams();
 const service = useQuery({queryKey: serviceKey(id), queryFn: ({signal}) => getService(id, signal), enabled: admin && !create});
 const sources = useQuery({queryKey: sourcesKey, queryFn: ({signal}) => getSources(signal), enabled: admin});
 if (!admin) return <Navigate to="/services" replace/>;
 if (!create && !service.data) return <CatalogState error={service.error} title="Serviço não encontrado" back="/services" retry={() => void service.refetch()}/>;
 if (!sources.data) return <CatalogState error={sources.error} title="Fontes não encontradas" back="/services" retry={() => void sources.refetch()}/>;
 return <ServiceEditor key={id} service={service.data} sources={sources.data}/>;
}

function ServiceEditor({ service, sources }: { service?: Service; sources: Source[] }) {
 const navigate = useNavigate();
 const [params]=useSearchParams();
 const alertId=service?null:params.get('alertId');
 const returnAlert=alertId&&/^\d+$/.test(alertId)?alertId:null;
 const cache = useQueryClient();
 const save = useMutation({
  mutationFn: (draft: ServiceDraft) => saveService(draft, service?.id),
  onSuccess: item => {
   cache.setQueryData(serviceKey(String(item.id)), item);
   void cache.invalidateQueries({ queryKey: servicesKey });
   void cache.invalidateQueries({ queryKey: ['catalog','telemetry',String(item.id)] });
   navigate(returnAlert?`/alerts/${returnAlert}?serviceId=${item.id}`:`/services/${item.id}`, { replace: true });
  },
 });

 function submit(event: FormEvent<HTMLFormElement>) {
  event.preventDefault();
  const form = new FormData(event.currentTarget);
  const bindings: Binding[] = [];
  for (const kind of kinds) {
   const sourceId = Number(form.get(kind + 'Source'));
   if (sourceId > 0) bindings.push({
    kind, sourceId, labelName: String(form.get(kind + 'Label')).trim(),
    labelValue: String(form.get(kind + 'Value')), metricName: kind === 'prometheus' ? String(form.get('metric')).trim() : '',
   });
  }
  save.mutate({name: String(form.get('name')), environment: String(form.get('environment')), description: String(form.get('description')), bindings});
 }

 return <>
  <PageHeader title={service ? 'Editar serviço' : 'Cadastrar serviço'} subtitle="Informe o que você quer acompanhar. As fontes podem ser vinculadas agora ou depois." actions={<LinkButton to={returnAlert?`/alerts/${returnAlert}`:service?`/services/${service.id}`:'/services'}>Voltar</LinkButton>}/>
  <form onSubmit={submit}>
   <fieldset className="access-fields" disabled={save.isPending}>
    <section className="panel panel-pad form-grid">
     <label className="form-field">Nome do serviço<input className="input" name="name" required maxLength={120} defaultValue={service?.name}/></label>
     <label className="form-field">Ambiente<input className="input" name="environment" required maxLength={80} defaultValue={service?.environment} placeholder="Ex.: Produção"/></label>
     <label className="form-field full">Descrição<textarea className="input catalog-description" name="description" maxLength={1000} defaultValue={service?.description}/></label>
    </section>
    <div className="two-col section">
     {kinds.map(kind => <BindingFields key={kind} kind={kind} sources={sources.filter(source => source.kind === kind)} binding={service?.bindings.find(item => item.kind === kind)}/>)}
    </div>
   </fieldset>
   {save.error && <p className="notice" role="alert">{describeError(save.error)}</p>}
   <Button type="submit" variant="primary" disabled={save.isPending}>{save.isPending ? 'Salvando…' : 'Salvar serviço'}</Button>
  </form>
 </>;
}

function BindingFields({kind, sources, binding}: {kind: Kind; sources: Source[]; binding?: Binding}) {
 const [source, setSource] = useState(String(binding?.sourceId ?? ''));
 const prometheus = kind === 'prometheus';
 return <section className="panel panel-pad">
  <h2 className="section-title">{kindName[kind]} · {prometheus ? 'métricas' : 'logs'}</h2>
  <label className="form-field section">Fonte {kindName[kind]}<select aria-label={`Fonte ${kindName[kind]}`} name={kind + 'Source'} className="select" value={source} onChange={e => setSource(e.target.value)}>
   <option value="">Sem vínculo</option>
   {sources.map(item => <option key={item.id} value={item.id}>{item.name}{item.enabled ? '' : ' (desativada)'}</option>)}
  </select></label>
  {!sources.length && <p className="secondary">Cadastre uma fonte de {kindName[kind]} em <TableLink to="/data-sources">Fontes de dados</TableLink>.</p>}
  {source && <>
   <p className="secondary">Um label é uma etiqueta que identifica os dados do serviço na fonte. Use o nome e o valor exatos da etiqueta.</p>
   <p className="secondary">Confira os nomes e a coleta recente na <TableLink to={`/data-sources/${source}`}>prévia da fonte</TableLink>.</p>
   <div className="form-grid">
    <label className="form-field">Label {kindName[kind]}<input className="input" name={kind + 'Label'} required maxLength={128} defaultValue={binding?.labelName ?? (prometheus ? 'job' : 'service_name')}/></label>
    <label className="form-field">Valor do label {kindName[kind]}<input className="input" name={kind + 'Value'} required maxLength={256} defaultValue={binding?.labelValue} placeholder="Ex.: checkout"/></label>
    {prometheus && <label className="form-field full">Nome da métrica<input className="input" name="metric" required maxLength={128} defaultValue={binding?.metricName ?? 'up'}/>
     <span className="secondary">Experimente up para ver se os alvos que correspondem ao label estão respondendo. O gráfico mostra a média entre os alvos.</span>
    </label>}
   </div>
  </>}
 </section>;
}

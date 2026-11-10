import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Navigate, useNavigate, useParams } from 'react-router-dom';
import { Button, DataTable, LinkButton, PageHeader, StateText, TableLink } from '../../components/shared/Primitives';
import { CatalogState } from './CatalogState';
import { describeError, getSource, getSources, kindName, kindSchema, previewSource, saveSource, sourceKey, sourcesKey, testSource, type Source } from './catalog-api';

export function SourcesPage({ admin }: { admin: boolean }) {
 const query = useQuery({ queryKey: sourcesKey, queryFn: ({ signal }) => getSources(signal) });
 if (!query.data) return <CatalogState error={query.error} title="Fontes de dados" back="/overview" retry={() => void query.refetch()} />;
 return <>
  <PageHeader title="Fontes de dados" subtitle="Conecte os sistemas que guardam suas métricas e logs." actions={admin && <LinkButton to="/data-sources/new">Adicionar fonte</LinkButton>} />
  <DataTable columns={['Nome','Tipo','Endpoint','Estado']} empty="Nenhuma fonte cadastrada." rows={query.data.map(source => [
   <TableLink to={`/data-sources/${source.id}`}>{source.name}</TableLink>,
   kindName[source.kind], source.endpoint, <StateText value={source.enabled ? 'Ativada' : 'Desativada'}/>,
  ])}/>
 </>;
}

export function SourcePage({ admin, create = false }: { admin: boolean; create?: boolean }) {
 const { id = '' } = useParams();
 const query = useQuery({ queryKey: sourceKey(id), queryFn: ({ signal }) => getSource(id, signal), enabled: !create });
 if (create && !admin) return <Navigate to="/data-sources" replace/>;
 if (!create && !query.data) return <CatalogState error={query.error} title="Fonte não encontrada" back="/data-sources" retry={() => void query.refetch()}/>;
 return <SourceEditor key={id} source={query.data} admin={admin}/>;
}

function SourceEditor({ source, admin }: { source?: Source; admin: boolean }) {
 const navigate = useNavigate();
 const cache = useQueryClient();
 const [kind, setKind] = useState(source?.kind ?? 'prometheus');
 const [message, setMessage] = useState('');
 const example = kind === 'prometheus' ? 'http://prometheus:9090' : 'http://loki:3100';
 const [copied, setCopied] = useState('');
 const diagnosis = useMutation({ mutationFn: testSource });
 const saving = useMutation({
  mutationFn: (draft: Parameters<typeof saveSource>[0]) => saveSource(draft, source?.id),
  onSuccess: item => {
   cache.setQueryData(sourceKey(String(item.id)), item);
   void cache.invalidateQueries({ queryKey: sourcesKey });
   void cache.invalidateQueries({ queryKey: ['catalog','telemetry'] });
   setMessage('Fonte salva.');
   diagnosis.reset();
   if (!source) navigate(`/data-sources/${item.id}`, { replace: true });
  },
 });

 async function copyExample() {
  try {
   await navigator.clipboard.writeText(example);
   setCopied('URL copiada.');
  } catch {
   setCopied('Selecione a URL acima e copie manualmente.');
  }
 }

 function submit(event: FormEvent<HTMLFormElement>) {
  event.preventDefault();
  const form = new FormData(event.currentTarget);
  setMessage('');
  saving.mutate({
   name: String(form.get('name')), kind, endpoint: String(form.get('endpoint')),
   timeoutSeconds: Number(form.get('timeout')), enabled: form.has('enabled'),
  });
 }

 return <>
  <PageHeader title={source?.name ?? 'Adicionar fonte de dados'} subtitle="Informe onde o servidor do OpsWatch pode consultar sua telemetria." actions={<LinkButton to="/data-sources">Voltar às fontes</LinkButton>}/>
  <div className="two-col">
   <section className="panel panel-pad">
    {admin ? <form onSubmit={submit}>
     <fieldset className="access-fields form-grid" disabled={saving.isPending || diagnosis.isPending}>
      <label className="form-field">Nome da fonte<input className="input" name="name" required maxLength={120} defaultValue={source?.name}/></label>
      <label className="form-field">Tipo<select aria-label="Tipo" className="select" value={kind} disabled={Boolean(source)} onChange={e => { setKind(kindSchema.parse(e.target.value)); setCopied(''); }}>
       <option value="prometheus">Prometheus · métricas</option><option value="loki">Loki · logs</option>
      </select></label>
      <label className="form-field full">URL base<input className="input" name="endpoint" type="url" required maxLength={512} defaultValue={source?.endpoint} placeholder={example}/></label>
      <label className="form-field">Timeout em segundos<input className="input" name="timeout" type="number" required min={1} max={5} defaultValue={source?.timeoutSeconds ?? 3}/></label>
      <label className="setting-row"><span>Fonte ativada</span><input type="checkbox" name="enabled" defaultChecked={source?.enabled ?? true}/></label>
     </fieldset>
     {saving.error && <p className="notice" role="alert">{describeError(saving.error)}</p>}
     {message && <p className="notice" role="status">{message}</p>}
     <div className="head-actions mode-notice">
      <Button variant="primary" type="submit" disabled={saving.isPending || diagnosis.isPending}>{saving.isPending ? 'Salvando…' : 'Salvar fonte'}</Button>
      {source && <Button disabled={diagnosis.isPending || saving.isPending} onClick={() => diagnosis.mutate(source.id)}>{diagnosis.isPending ? 'Testando…' : 'Testar conexão'}</Button>}
     </div>
     {diagnosis.error && <p role="alert" className="notice">{describeError(diagnosis.error)}</p>}
     {diagnosis.data && <p role="status" className="notice">Conexão validada em {diagnosis.data.durationMs} ms. A API da fonte salva respondeu. Use a prévia para conferir os dados disponíveis.</p>}
    </form> : source && <dl className="detail-grid">
     <div className="detail-field"><dt>Tipo</dt><dd>{kindName[source.kind]}</dd></div>
     <div className="detail-field"><dt>Endpoint</dt><dd>{source.endpoint}</dd></div>
     <div className="detail-field"><dt>Estado</dt><dd>{source.enabled ? 'Ativada' : 'Desativada'}</dd></div>
    </dl>}
   </section>
   <aside className="panel panel-pad">
    <h2 className="section-title">Como conectar</h2>
    <p className="secondary">{kind === 'prometheus' ? 'O Prometheus guarda medições ao longo do tempo, como disponibilidade ou uso de CPU.' : 'O Loki guarda as mensagens de log emitidas pelas aplicações.'}</p>
    <ol className="catalog-steps secondary">
     <li>Use o endereço acessível pelo servidor do OpsWatch. No Docker, o endereço costuma ser o nome do serviço na rede.</li>
     <li>Cadastre a URL base, sem caminho de API ou credenciais. A origem precisa estar autorizada em <code>OPSWATCH_SOURCE_TARGETS</code>.</li>
     <li>Salve e use <strong>Testar conexão</strong>. O teste e a prévia usam a configuração salva.</li>
     <li>Um <strong>label</strong> é uma etiqueta como <code>service=checkout</code>. Confirme o nome e o valor na sua fonte antes de usar o filtro no serviço.</li>
    </ol>
    <details className="section">
     <summary>Exemplo de URL e como corrigir erros</summary>
     <p className="secondary">Exemplo para containers na mesma rede. Troque o host, a porta e o prefixo conforme a sua instalação.</p>
     <p><code>{example}</code></p>
     <Button onClick={() => void copyExample()}>Copiar URL de exemplo</Button>
     {copied && <p role="status" className="secondary">{copied}</p>}
     <ul className="catalog-steps secondary">
      <li>Destino bloqueado: autorize a origem exata em <code>OPSWATCH_SOURCE_TARGETS</code> e recrie o container do OpsWatch.</li>
      <li>Falha de rede ou timeout: confira se o OpsWatch e a fonte estão na mesma rede e se a porta está correta. Dentro do Docker, localhost aponta para o próprio container.</li>
      <li>Autenticação recusada: confira o token HTTPS ou o tenant do Loki na configuração do servidor.</li>
      <li>Prévia vazia: confirme se houve coleta recente e se o label existe com o valor informado.</li>
     </ul>
    </details>
    <LinkButton to="/services">Abrir serviços</LinkButton>
   </aside>
  </div>
  {admin && source?.enabled && <SourcePreview key={`${source.id}:${source.endpoint}:${source.timeoutSeconds}`} source={source}/>}
 </>;
}

function SourcePreview({ source }: { source: Source }) {
 const names = useMutation({ mutationFn: () => previewSource(source.id) });
 const logs = useMutation({
  mutationFn: (filter: { labelName: string; labelValue: string }) => previewSource(source.id, filter),
 });
 function sample(event: FormEvent<HTMLFormElement>) {
  event.preventDefault();
  const form = new FormData(event.currentTarget);
  logs.mutate({ labelName: String(form.get('labelName')), labelValue: String(form.get('labelValue')) });
 }
 const prometheus = source.kind === 'prometheus';
 return <section className="panel panel-pad section">
  <h2 className="section-title">Prévia da fonte</h2>
  <p className="secondary">Consulte até 20 {prometheus ? 'nomes de métricas' : 'labels de logs'} dos últimos 15 minutos.</p>
  <Button disabled={names.isPending} onClick={() => names.mutate()}>
   {names.isPending ? 'Consultando…' : prometheus ? 'Listar métricas' : 'Listar labels de logs'}
  </Button>
  {names.error && <p role="alert" className="notice">{describeError(names.error)}</p>}
  {names.data && (names.data.names.length
   ? <ul className="catalog-steps">{names.data.names.map(name => <li key={name}><code>{name}</code></li>)}</ul>
   : <p role="status" className="notice">A fonte não retornou nomes para esse período.</p>)}
  {prometheus ? <p className="secondary">Para ver os valores no gráfico, vincule a fonte, uma métrica e um label em Serviços.</p>
   : <details className="section">
    <summary>Ver até cinco logs pelo label</summary>
    <p className="secondary">Informe uma etiqueta exata do seu coletor. As mensagens vêm da fonte e podem conter dados sensíveis.</p>
    <form onSubmit={sample} aria-busy={logs.isPending}>
     <fieldset className="form-grid access-fields" disabled={logs.isPending}>
      <label className="form-field">Nome do label<input name="labelName" className="input" required maxLength={128}/></label>
      <label className="form-field">Valor do label<input name="labelValue" className="input" required maxLength={256}/></label>
     </fieldset>
     <Button type="submit" disabled={logs.isPending}>{logs.isPending ? 'Consultando…' : 'Consultar amostra de logs'}</Button>
    </form>
    {logs.error && <p role="alert" className="notice">{describeError(logs.error)}</p>}
    {logs.data && (logs.data.logs.length ? <ol className="catalog-steps">{logs.data.logs.map((log, index) =>
     <li key={index}><time dateTime={log.time}>{new Date(log.time).toLocaleString('pt-BR')}</time><pre className="code incident-text">{log.line}</pre></li>)}</ol>
     : <p role="status" className="notice">Nenhum log correspondeu ao label nos últimos 15 minutos.</p>)}
   </details>}
 </section>;
}

import { Button, LinkButton, PageHeader } from '../../components/shared/Primitives';
import { LocalApiError } from '../setup/local-api';
import { describeError } from './catalog-api';

export function CatalogState({ error, title, back, retry }: { error?: unknown; title: string; back: string; retry?: () => void }) {
 if (!error) return <p role="status">Carregando…</p>;
 const missing = error instanceof LocalApiError && error.status === 404;
 return <>
  <PageHeader title={missing ? title : 'Não foi possível carregar'} />
  <p role="alert" className="notice">{describeError(error)}</p>
  <div className="head-actions mode-notice">
   <LinkButton to={back}>Voltar</LinkButton>
   {!missing && retry && <Button onClick={retry}>Tentar novamente</Button>}
  </div>
 </>;
}

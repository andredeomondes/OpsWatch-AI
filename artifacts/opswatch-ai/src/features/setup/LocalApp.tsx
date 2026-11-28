import { lazy, Suspense, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Navigate, Route, Routes } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { Button, PageHeader } from '../../components/shared/Primitives';
import { SetupLayout } from './SetupLayout';
import { bootstrap, getInstallation, LocalApiError, login, logout, type Installation, type LocalUser } from './local-api';

const installationKey = ['local-installation'] as const;
const demoUrl = import.meta.env.BASE_URL + 'demo/';
const RealWorkspace = lazy(() => import('../observability/RealWorkspace'));

function errorMessage(error: unknown) {
 return error instanceof Error && error.name !== 'ZodError'
  ? error.message
  : 'O servidor retornou uma resposta inesperada.';
}

type Form = { name: string; email: string; password: string; confirm: string; bootstrapToken: string };

function AccessForm({ setup, onSignedIn, onConflict }: {
 setup: boolean;
 onSignedIn: (user: LocalUser, created: boolean) => void;
 onConflict: () => void;
}) {
 const [started, setStarted] = useState(false);
 const [error, setError] = useState('');
 const form = useForm<Form>();
 const { isSubmitting, errors } = form.formState;

 const submit = form.handleSubmit(async ({ name, email, password, confirm, bootstrapToken }) => {
  setError('');
  if (setup && password !== confirm) {
   form.setError('confirm', { message: 'As senhas não coincidem.' }, { shouldFocus: true });
   return;
  }
  try {
   const user = setup ? await bootstrap({ name, email, password, bootstrapToken }) : await login({ email, password });
   onSignedIn(user, setup);
  } catch (failure) {
   if (failure instanceof LocalApiError && failure.code === 'already_initialized') {
    onConflict();
    return;
   }
   setError(errorMessage(failure));
  }
 });

 if (setup && !started) return (
  <>
   <div className="field-label">CONFIGURAÇÃO INICIAL · ETAPA 1 DE 2</div>
   <div className="setup-progress"><span className="done"/><span/></div>
   <PageHeader title="Configurar OpsWatch" subtitle="A instalação está incompleta. Crie o primeiro administrador para ativar sua instância." />
   <p className="notice">Tenha em mãos o código de instalação definido no servidor. Fontes de dados e provedores poderão ser conectados depois.</p>
   <details className="panel panel-pad section">
    <summary>O que vou configurar depois?</summary>
    <p className="secondary">Você vai cadastrar um serviço, como uma API de checkout. Métricas mostram números ao longo do tempo, como a duração das requisições. Logs mostram mensagens que a aplicação registrou.</p>
    <p className="secondary">Depois de criar a conta, a visão geral explica como conectar o Prometheus, o Loki, o Alertmanager e uma IA para investigar um alerta de teste.</p>
   </details>
   <div className="head-actions mode-notice"><Button variant="primary" onClick={() => setStarted(true)}>Continuar</Button><a className="btn" href={demoUrl}>Abrir demonstração</a></div>
  </>
 );

 return (
  <>
   {setup && <><div className="field-label">CONFIGURAÇÃO INICIAL · ETAPA 2 DE 2</div><div className="setup-progress"><span className="done"/><span className="done"/></div></>}
   <PageHeader title={setup ? 'Administrador local' : 'Entrar no OpsWatch'} subtitle={setup ? 'Crie a conta que vai administrar esta instalação.' : 'Use sua conta local para acessar a instância.'} />
   <form onSubmit={submit} aria-busy={isSubmitting}>
    <fieldset className="form-grid access-fields" disabled={isSubmitting}>
     {setup && <label className="form-field full">Nome<input className="input" autoComplete="name" required maxLength={120} {...form.register('name')} /></label>}
     <label className="form-field full">E-mail<input className="input" type="email" autoComplete="username" required maxLength={254} {...form.register('email')} /></label>
     <label className={`form-field${setup ? '' : ' full'}`}>Senha<input className="input" type="password" autoComplete={setup ? 'new-password' : 'current-password'} required minLength={setup ? 12 : undefined} maxLength={512} {...form.register('password')} /></label>
     {setup && <>
      <label className="form-field">Confirmar senha<input className="input" type="password" autoComplete="new-password" required {...form.register('confirm')} />
       {errors.confirm && <span role="alert">{errors.confirm.message}</span>}
      </label>
      <label className="form-field full">Código de instalação<input className="input" type="password" autoComplete="off" required {...form.register('bootstrapToken')} /></label>
     </>}
    </fieldset>
    {error && <p className="notice" role="alert">{error}</p>}
    <div className="head-actions mode-notice">
     <Button type="submit" variant="primary" disabled={isSubmitting}>{isSubmitting ? 'Aguarde…' : setup ? 'Criar administrador' : 'Entrar'}</Button>
     {setup && <Button type="button" onClick={() => setStarted(false)} disabled={isSubmitting}>Voltar</Button>}
     <a className="btn" href={demoUrl}>Abrir demonstração</a>
    </div>
   </form>
  </>
 );
}

export default function LocalApp() {
 const queryClient = useQueryClient();
 const state = useQuery({ queryKey: installationKey, queryFn: getInstallation, refetchOnWindowFocus: true });
 const [message, setMessage] = useState('');
 const [logoutError, setLogoutError] = useState('');
 const [leaving, setLeaving] = useState(false);

 function signedIn(user: LocalUser, created: boolean) {
  void queryClient.cancelQueries({ queryKey: installationKey });
  queryClient.removeQueries({ queryKey: ['catalog'] });
  queryClient.removeQueries({ queryKey: ['operations'] });
  queryClient.removeQueries({ queryKey: ['investigator'] });
  queryClient.removeQueries({ queryKey: ['ai'] });
  queryClient.removeQueries({ queryKey: ['accounts'] });
  setMessage(created ? 'Instalação concluída. O administrador foi criado.' : '');
  setLogoutError('');
  queryClient.setQueryData<Installation>(installationKey, { initialized: true, user });
 }

 function sessionEnded(notice: string) {
  void queryClient.cancelQueries();
  queryClient.removeQueries({ predicate: query => query.queryKey[0] !== installationKey[0] });
  setMessage(notice);
  queryClient.setQueryData<Installation>(installationKey, { initialized: true, user: null });
 }

 async function signOut() {
  setLeaving(true);
  setLogoutError('');
  try {
   await logout();
   sessionEnded('Sessão encerrada.');
  } catch (error) {
   setLogoutError(errorMessage(error));
  } finally {
   setLeaving(false);
  }
 }

 if (state.isPending) return <SetupLayout><p role="status">Verificando a instalação…</p></SetupLayout>;
 if (state.isError) return <SetupLayout>
  <PageHeader title="Instalação indisponível" subtitle="Verifique se a API e o banco de dados estão em execução." />
  <p role="alert" className="notice">{errorMessage(state.error)}</p>
  <div className="head-actions"><Button onClick={() => void state.refetch()} disabled={state.isFetching}>Tentar novamente</Button><a className="btn" href={demoUrl}>Abrir demonstração</a></div>
 </SetupLayout>;

 const { initialized, user } = state.data;
 if (!user) {
  const route = initialized ? '/login' : '/setup';
  return <Routes>
   <Route path={route} element={<SetupLayout>
    {message && <p className="notice" role="status">{message}</p>}
    <AccessForm key={route} setup={!initialized} onSignedIn={signedIn} onConflict={() => {
     setMessage('A instância já foi configurada. Entre com sua conta.');
     void state.refetch();
    }} />
   </SetupLayout>} />
   <Route path="*" element={<Navigate to={route} replace/>}/>
  </Routes>;
 }

 return <Suspense fallback={<SetupLayout><p role="status">Abrindo instalação…</p></SetupLayout>}>
  <RealWorkspace user={user} message={message} logoutError={logoutError} leaving={leaving} onSignOut={signOut} onSessionEnded={sessionEnded}/>
 </Suspense>;
}

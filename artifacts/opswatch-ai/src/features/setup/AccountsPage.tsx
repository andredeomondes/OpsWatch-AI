import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, PageHeader } from '../../components/shared/Primitives';
import { accountSchema, request, roleSchema, type Account, type LocalUser } from './local-api';

const accountsKey = ['accounts'];
const roleLabels = { Administrator: 'Administrador', Member: 'Membro', Viewer: 'Leitor' };
type Role = LocalUser['role'];
type Change = { role?: Role; enabled?: boolean; password?: string; revokeSessions?: boolean };

function write(path: string, method: 'POST' | 'PATCH', body: object) {
 return request(path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
}

function errorText(error: unknown) {
 return error instanceof Error ? error.message : 'Não foi possível concluir a solicitação.';
}

function RoleField({ value, setValue }: { value: Role; setValue: (role: Role) => void }) {
 return <label className="form-field">Papel
  <select className="select" value={value} onChange={event => setValue(roleSchema.parse(event.target.value))}>
   {roleSchema.options.map(role => <option key={role} value={role}>{roleLabels[role]}</option>)}
  </select>
 </label>;
}

export function AccountsPage({ current, onSessionEnded }: { current: LocalUser; onSessionEnded: (message: string) => void }) {
 if (current.role !== 'Administrator') return <PageHeader title="Acesso restrito" subtitle="Apenas administradores gerenciam contas." />;
 return <AccountDirectory current={current} onSessionEnded={onSessionEnded}/>;
}

function AccountDirectory({ current, onSessionEnded }: { current: LocalUser; onSessionEnded: (message: string) => void }) {
 const client = useQueryClient();
 const accounts = useQuery({ queryKey: accountsKey, queryFn: async ({ signal }) => accountSchema.array().parse(await request('admin/users', { signal })) });
 const [name, setName] = useState('');
 const [email, setEmail] = useState('');
 const [password, setPassword] = useState('');
 const [role, setRole] = useState<Role>('Viewer');
 const create = useMutation({
  mutationFn: () => write('admin/users', 'POST', { name, email, password, role }),
  onSuccess: async () => {
   setName(''); setEmail(''); setPassword(''); setRole('Viewer');
   await client.invalidateQueries({ queryKey: accountsKey });
  },
  onSettled: () => setPassword(''),
 });
 function submit(event: FormEvent) {
  event.preventDefault();
  create.mutate();
 }
 return <>
  <PageHeader title="Usuários" subtitle="Controle quem pode entrar e o que cada conta pode fazer nesta instalação."/>
  <section className="section panel panel-pad">
   <h2 className="section-title">Criar usuário</h2>
   <p className="secondary">Compartilhe a senha inicial por um canal seguro. A pessoa pode trocá-la em Minha senha.</p>
   <form onSubmit={submit}>
    <fieldset className="access-fields form-grid" disabled={create.isPending}>
     <label className="form-field">Nome<input className="input" autoComplete="off" value={name} onChange={event => setName(event.target.value)} maxLength={120} required/></label>
     <label className="form-field">E-mail<input className="input" type="email" autoComplete="off" value={email} onChange={event => setEmail(event.target.value)} maxLength={254} required/></label>
     <RoleField value={role} setValue={setRole}/>
     <label className="form-field">Senha inicial<input className="input" type="password" autoComplete="new-password" value={password} onChange={event => setPassword(event.target.value)} minLength={12} maxLength={512} required/></label>
     <div className="head-actions"><Button type="submit" variant="primary">Criar usuário</Button></div>
    </fieldset>
   </form>
   {create.isError && <p className="notice" role="alert">{errorText(create.error)}</p>}
   {create.isSuccess && <p className="notice" role="status">Usuário criado.</p>}
  </section>
  <section className="section">
   <h2 className="section-title">Contas da instalação</h2>
   {accounts.isPending && <p role="status">Carregando contas…</p>}
   {accounts.isError && <p className="notice" role="alert">{errorText(accounts.error)} <Button onClick={() => void accounts.refetch()}>Tentar novamente</Button></p>}
   {accounts.data?.map(account => <AccountEditor key={account.id} account={account} current={current} onSessionEnded={onSessionEnded}/>)}
  </section>
 </>;
}

function AccountEditor({ account, current, onSessionEnded }: { account: Account; current: LocalUser; onSessionEnded: (message: string) => void }) {
 const client = useQueryClient();
 const [role, setRole] = useState<Role | undefined>();
 const [enabled, setEnabled] = useState<boolean | undefined>();
 const [password, setPassword] = useState('');
 const own = account.id === current.id;
 const edit = useMutation({
  mutationFn: async (change: Change) => accountSchema.parse(await write(`admin/users/${account.id}`, 'PATCH', change)),
  onSuccess: async (updated, change) => {
   setRole(undefined); setEnabled(undefined); setPassword('');
   if (own && (updated.role !== current.role || !updated.enabled || change.revokeSessions)) {
    onSessionEnded('Sua sessão foi encerrada. Entre novamente para continuar.');
    return;
   }
   await client.invalidateQueries({ queryKey: accountsKey });
  },
  onSettled: () => setPassword(''),
 });
 function submit(event: FormEvent) {
  event.preventDefault();
  const change: Change = {};
  if (role !== undefined && role !== account.role) change.role = role;
  if (enabled !== undefined && enabled !== account.enabled) change.enabled = enabled;
  if (password) change.password = password;
  if (Object.keys(change).length) edit.mutate(change);
 }
 const changed = (role !== undefined && role !== account.role) || (enabled !== undefined && enabled !== account.enabled) || Boolean(password);
 return <details className="panel panel-pad section">
  <summary>{account.name} · {roleLabels[account.role]} · {account.enabled ? 'Ativa' : 'Desativada'}{own ? ' · Você' : ''}</summary>
  <p className="secondary">{account.email}</p>
  <form onSubmit={submit}>
   <fieldset className="access-fields form-grid" disabled={edit.isPending}>
    <RoleField value={role ?? account.role} setValue={setRole}/>
    <label className="form-field">Estado
     <select className="select" value={(enabled ?? account.enabled) ? 'active' : 'disabled'} onChange={event => setEnabled(event.target.value === 'active')}>
      <option value="active">Ativa</option><option value="disabled">Desativada</option>
     </select>
    </label>
    {!own && <label className="form-field">Nova senha opcional<input className="input" type="password" autoComplete="new-password" value={password} onChange={event => setPassword(event.target.value)} minLength={12} maxLength={512}/></label>}
    <div className="head-actions"><Button type="submit" variant="primary" disabled={!changed}>Salvar alterações</Button>
     <Button onClick={() => edit.mutate({ revokeSessions: true })}>Revogar sessões</Button></div>
   </fieldset>
  </form>
  {edit.isError && <p className="notice" role="alert">{errorText(edit.error)}</p>}
  {edit.isSuccess && <p className="notice" role="status">Alteração aplicada. Sessões anteriores revogadas.</p>}
 </details>;
}

export function PasswordPage({ onSessionEnded }: { onSessionEnded: (message: string) => void }) {
 const [current, setCurrent] = useState('');
 const [password, setPassword] = useState('');
 const change = useMutation({
  mutationFn: () => write('auth/password', 'POST', { currentPassword: current, newPassword: password }),
  onSuccess: () => onSessionEnded('Senha alterada. Entre novamente com a nova senha.'),
  onSettled: () => { setCurrent(''); setPassword(''); },
 });
 return <>
  <PageHeader title="Minha senha" subtitle="Ao trocar a senha, suas sessões serão encerradas em todos os dispositivos."/>
  <form className="panel panel-pad" onSubmit={event => { event.preventDefault(); change.mutate(); }}>
   <fieldset className="access-fields form-grid" disabled={change.isPending}>
    <label className="form-field">Senha atual<input className="input" type="password" autoComplete="current-password" value={current} onChange={event => setCurrent(event.target.value)} required maxLength={512}/></label>
    <label className="form-field">Nova senha<input className="input" type="password" autoComplete="new-password" value={password} onChange={event => setPassword(event.target.value)} minLength={12} maxLength={512} required/></label>
    <div className="head-actions"><Button type="submit" variant="primary">Alterar senha</Button></div>
   </fieldset>
   {change.isError && <p className="notice" role="alert">{errorText(change.error)}</p>}
  </form>
 </>;
}

import { ThemeToggle } from '../../app/theme';
import { BrandIcon, Wordmark } from '../../components/shared/Logo';
import { ThirdPartyLicensesFooter } from '../../components/ThirdPartyLicensesFooter';
import { useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { Ambient, useContentReveal } from '../../app/motion';
import { Link, NavLink, Navigate, Route, Routes } from 'react-router-dom';
import { Bell, Database, Inbox, KeyRound, LayoutDashboard, Menu, Server, Settings, ShieldAlert, Telescope, Users } from 'lucide-react';
import { Button, LinkButton, PageHeader } from '../../components/shared/Primitives';
import type { LocalUser } from '../setup/local-api';
import { SourcePage, SourcesPage } from './SourcePages';
import { ServiceEditPage, ServicePage, ServicesPage } from './ServicePages';
import { describeError, getSources, sourcesKey } from './catalog-api';
import { AlertPage, AlertsPage, IncidentPage, IncidentsPage } from '../incidents/IncidentPages';
import { AlertSettingsPage } from '../incidents/AlertSettingsPage';
import { NotificationsPage, RetentionPage } from '../operations/OperationsPages';
import { InvestigationPage, InvestigationsPage } from '../investigator/InvestigatorPages';
import { InvestigationPrivacyPage } from '../investigator/PrivacyPage';
import { AISettingsPage } from '../investigator/AISettingsPage';
import { AccountsPage, PasswordPage } from '../setup/AccountsPage';

const navigation = [
 {path:'/overview', label:'Visão geral', Icon:LayoutDashboard},
 {path:'/services', label:'Serviços', Icon:Server},
 {path:'/incidents', label:'Incidentes', Icon:ShieldAlert},
 {path:'/investigations', label:'Investigações', Icon:Telescope},
 {path:'/data-sources', label:'Fontes de dados', Icon:Database},
 {path:'/alerts', label:'Alertas', Icon:Bell},
 {path:'/notifications', label:'Notificações', Icon:Inbox},
];
const roleLabel = { Administrator: 'Administrador', Member: 'Membro', Viewer: 'Leitor' };

export default function RealWorkspace({ user, message, logoutError, leaving, onSignOut, onSessionEnded }: {
 user: LocalUser; message: string; logoutError: string; leaving: boolean; onSignOut: () => void; onSessionEnded: (message: string) => void;
}) {
 const [mobile, setMobile] = useState(false);
 const admin = user.role === 'Administrator';

 const mainRef = useRef<HTMLElement>(null);
 useContentReveal(mainRef);

 return <><Ambient/><div className="app-shell real-workspace">
  <aside className={`sidebar ${mobile ? 'mobile-open' : ''}`}>
   <Link className="brand" to="/overview" aria-label="OpsWatch AI, visão geral" onClick={() => setMobile(false)}>
    <Wordmark />
    <BrandIcon />
   </Link>
   <div className="instance-name">Instalação local</div>
   <nav className="nav-group" aria-label="Navegação principal">
    {[...navigation,...(admin?[{path:'/settings/retention',label:'Retenção',Icon:Settings},{path:'/settings/users',label:'Usuários',Icon:Users}]:[]),
     {path:'/settings/password',label:'Minha senha',Icon:KeyRound}].map(({path,label,Icon}) => <NavLink key={path} to={path} title={label} onClick={() => setMobile(false)}
     className={({isActive}) => `nav-item ${isActive ? 'active' : ''}`}>{({isActive}) => <>{isActive && <motion.span layoutId="nav-pill" className="nav-pill" transition={{type:'spring',stiffness:420,damping:36}}/>}<Icon aria-hidden="true"/><span>{label}</span></>}</NavLink>)}
   </nav>
  </aside>
  <div className="main-column">
   <header className="topbar">
    <div className="top-left">
     <button className="icon-button mobile-menu" aria-label={mobile ? 'Fechar navegação' : 'Abrir navegação'} aria-expanded={mobile} onClick={() => setMobile(open => !open)}><Menu/></button>
     <span className="breadcrumb">OpsWatch · Instalação local</span>
    </div>
    <div className="top-actions">
     <span className="connection"><i className="dot"/><span>{user.name} · {roleLabel[user.role]}</span></span>
     <ThemeToggle/>
     <Button onClick={onSignOut} disabled={leaving}>{leaving ? 'Saindo…' : 'Sair'}</Button>
    </div>
   </header>
   <main className="content" ref={mainRef}>
    {message && <p className="notice" role="status">{message}</p>}
    {logoutError && <p role="alert" className="notice">{logoutError}</p>}
    <Routes>
     {['/', '/login', '/setup'].map(path => <Route key={path} path={path} element={<Navigate to="/overview" replace/>}/>)}
     <Route path="/overview" element={<Overview admin={admin}/>}/>
     <Route path="/data-sources" element={<SourcesPage admin={admin}/>}/>
     <Route path="/data-sources/new" element={<SourcePage key="create" admin={admin} create/>}/>
     <Route path="/data-sources/:id" element={<SourcePage admin={admin}/>}/>
     <Route path="/services" element={<ServicesPage admin={admin}/>}/>
     <Route path="/services/new" element={<ServiceEditPage key="create" admin={admin} create/>}/>
     <Route path="/services/:id/edit" element={<ServiceEditPage admin={admin}/>}/>
     <Route path="/services/:id" element={<ServicePage admin={admin}/>}/>
     <Route path="/alerts" element={<AlertsPage admin={admin}/>}/>
     <Route path="/alerts/settings" element={<AlertSettingsPage admin={admin}/>}/>
     <Route path="/alerts/:id" element={<AlertPage admin={admin} canEdit={user.role!=='Viewer'}/>}/>
     <Route path="/incidents" element={<IncidentsPage/>}/>
     <Route path="/incidents/:id" element={<IncidentPage canEdit={user.role!=='Viewer'}/>}/>
     <Route path="/investigations" element={<InvestigationsPage admin={admin}/>}/>
     <Route path="/investigations/privacy" element={<InvestigationPrivacyPage admin={admin}/>}/>
     <Route path="/investigations/settings" element={<AISettingsPage admin={admin}/>}/>
     <Route path="/investigations/:id" element={<InvestigationPage canEdit={user.role!=='Viewer'}/>}/>
     <Route path="/notifications" element={<NotificationsPage/>}/>
     <Route path="/settings/retention" element={<RetentionPage admin={admin}/>}/>
     <Route path="/settings/users" element={<AccountsPage current={user} onSessionEnded={onSessionEnded}/>}/>
     <Route path="/settings/password" element={<PasswordPage onSessionEnded={onSessionEnded}/>}/>
     <Route path="*" element={<><PageHeader title="Recurso não encontrado" subtitle="Este endereço não corresponde a um recurso da instalação."/><LinkButton to="/overview">Voltar à visão geral</LinkButton></>}/>
    </Routes>
    <ThirdPartyLicensesFooter />
   </main>
  </div>
 </div></>;
}

function Overview({ admin }: {admin: boolean}) {
 const sources = useQuery({queryKey: sourcesKey, queryFn: ({signal}) => getSources(signal)});
 return <>
  <PageHeader title="Visão geral" subtitle="Acompanhe os serviços e as fontes desta instalação."/>
  <section className="panel panel-pad section" aria-labelledby="first-incident">
   <h2 id="first-incident" className="section-title">Seu primeiro incidente</h2>
   <p className="secondary">Comece com uma aplicação de teste. Um serviço é a parte do sistema que você quer acompanhar, como a API de checkout.</p>
   {!admin && <p className="secondary">Um administrador configura as conexões. Você pode acompanhar os recursos que já estiverem cadastrados.</p>}
   <ol className="catalog-steps">
    <li><strong>Conecte as fontes.</strong> Prometheus reúne números ao longo do tempo, como latência. Loki reúne mensagens de log, como erros de uma requisição. <Link to="/data-sources">Abrir fontes</Link></li>
    <li><strong>Vincule um serviço.</strong> Use os labels da fonte para encontrar só os dados da sua aplicação. <Link to="/services">Abrir serviços</Link></li>
    <li><strong>Receba um alerta.</strong> O Prometheus identifica uma condição e o Alertmanager entrega o alerta. Quando ele corresponde a um serviço, o OpsWatch abre um incidente. <Link to={admin ? '/alerts/settings' : '/alerts'}>{admin ? 'Conectar Alertmanager' : 'Abrir alertas'}</Link></li>
    <li><strong>Investigue.</strong> Em um incidente de teste, selecione Iniciar investigação. Use Ollama para manter os dados locais ou consulte a política antes de configurar um provedor externo. <Link to={admin ? '/investigations/settings' : '/investigations'}>{admin ? 'Configurar IA' : 'Abrir investigações'}</Link></li>
   </ol>
   <details className="section">
    <summary>Detalhes técnicos para a primeira configuração</summary>
    <p className="secondary">Na mesma rede Docker, use os endereços internos do Prometheus e do Loki. Na tela da fonte, teste a API e consulte a prévia. No serviço, combine o nome e o valor exatos do label, como <code>service=checkout</code>, com uma métrica que exista no Prometheus.</p>
    <p className="secondary">Configure no Alertmanager o webhook e o token do OpsWatch. Confira o mapeamento de serviço e ambiente. O teste interno do webhook não abre um incidente. Envie um alerta por um ambiente de teste para validar a entrega completa.</p>
    <p className="secondary">Na configuração de IA, descubra os modelos, selecione um modelo disponível e verifique a rota. Sem provedor elegível, o OpsWatch guarda as evidências e aguarda configuração.</p>
   </details>
  </section>
  <section className="panel panel-pad">
   {sources.isPending && <p role="status">Carregando fontes…</p>}
   {sources.isError && <p className="notice" role="alert">{describeError(sources.error)}</p>}
   {sources.data && <h2 className="section-title">{sources.data.length ? 'Fontes cadastradas' : 'Nenhuma fonte cadastrada'}</h2>}
   <p className="secondary">Conecte uma fonte, vincule-a a um serviço e consulte sua telemetria pelo período desejado.</p>
   <div className="head-actions mode-notice">
    <LinkButton to="/data-sources">Abrir fontes</LinkButton>
    {admin && <LinkButton to="/data-sources/new">Adicionar fonte</LinkButton>}
    <LinkButton to="/services">Abrir serviços</LinkButton>
   </div>
  </section>
  <div className="head-actions mode-notice"><a className="btn" href={import.meta.env.BASE_URL + 'demo/'}>Abrir demonstração</a></div>
 </>;
}

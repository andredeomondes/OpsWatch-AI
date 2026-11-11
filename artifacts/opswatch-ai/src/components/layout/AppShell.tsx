import { ThirdPartyLicensesFooter } from '../ThirdPartyLicensesFooter';
import { useRef, useState, type ReactNode } from 'react';
import { BrandIcon, Wordmark } from '../shared/Logo';
import { Link, NavLink, useLocation, useNavigate } from 'react-router-dom';
import { AnimatePresence, motion } from 'framer-motion';
import { Ambient, useContentReveal } from '../../app/motion';
import { ThemeToggle } from '../../app/theme';
import { Activity, Bell, ChevronLeft, ChevronRight, Database, Search, Settings, Server, ShieldAlert, Telescope, Menu, X, LayoutDashboard } from 'lucide-react';
import { useAppState } from '../../app/AppState';
import { alerts, investigations, services } from '../../mocks/data';

const sections = [
 { label:'Workspace', links:[['/overview','Visão geral',LayoutDashboard],['/services','Serviços',Server],['/incidents','Incidentes',ShieldAlert],['/investigations','Investigações',Telescope],['/activity','Atividade',Activity]] },
 { label:'Infraestrutura', links:[['/data-sources','Fontes de dados',Database],['/alerts','Alertas',Bell]] },
 { label:'Sistema', links:[['/settings/general','Configurações',Settings]] },
] as const;
export default function AppShell({ children }: { children: ReactNode }) {
 const [collapsed,setCollapsed]=useState(false);
 const [mobile,setMobile]=useState(false);
 const location=useLocation();
 const navigate=useNavigate();
 const mainRef=useRef<HTMLElement>(null);
 useContentReveal(mainRef);
 const { notice, notify, settings, users, incidents, sources } = useAppState();
 const currentUser=users.find(user=>user.enabled)?.name??'Marina Costa';
 const crumbLabels:Record<string,string>={overview:'Visão geral',services:'Serviços',incidents:'Incidentes',investigations:'Investigações',activity:'Atividade','data-sources':'Fontes de dados',alerts:'Alertas',settings:'Configurações',new:'Novo',general:'Geral',setup:'Configuração inicial'};
 const crumbs = location.pathname.split('/').filter(Boolean).map((x)=>crumbLabels[x]??services.find(item=>item.id===x)?.name??x.replaceAll('-',' '));
 const searchWorkspace = (query:string) => {
  const normalized=query.trim().toLowerCase();
  if(!normalized)return;
  const service=services.find(item=>`${item.name} ${item.environment}`.toLowerCase().includes(normalized));
  const incident=incidents.find(item=>`${item.id} ${item.title} ${item.service}`.toLowerCase().includes(normalized));
  const investigation=investigations.find(item=>`${item.id} ${item.title} ${item.service}`.toLowerCase().includes(normalized));
  const source=sources.find(item=>`${item.name} ${item.provider} ${item.endpoint}`.toLowerCase().includes(normalized));
  const alert=alerts.find(item=>`${item.id} ${item.name} ${item.service}`.toLowerCase().includes(normalized));
  if(service)navigate(`/services/${service.id}`);
  else if(incident)navigate(`/incidents/${incident.id}`);
  else if(investigation)navigate(`/investigations/${investigation.id}`);
  else if(source)navigate(`/data-sources/${source.id}`);
  else if(alert)navigate(`/alerts/${alert.id}`);
  else notify(`Nenhum resultado local encontrado para “${query}”.`);
 };
 return <><Ambient/><div className="app-shell">
  <aside className={`sidebar ${collapsed?'collapsed':''} ${mobile?'mobile-open':''}`}>
   <Link to="/overview" className="brand" aria-label="OpsWatch AI, visão geral">
    <Wordmark/>
    <BrandIcon/>
   </Link>
    <div className="instance-name">Instância · {settings.instanceName}</div>
   <nav aria-label="Navegação principal">{sections.map(section=><div className="nav-group" key={section.label}><div className="nav-label">{section.label}</div>{section.links.map(([to,label,Icon])=>{const active=location.pathname.startsWith(to==='/settings/general'?'/settings':to);return <NavLink key={to} to={to} className={`nav-item ${active?'active':''}`} onClick={()=>setMobile(false)} title={collapsed?label:undefined}>{active&&<motion.span layoutId="nav-pill" className="nav-pill" transition={{type:'spring',stiffness:420,damping:36}}/>}<Icon aria-hidden="true"/><span>{label}</span></NavLink>;})}</div>)}</nav>
    <div className="side-footer"><div className="user-line"><span className="avatar">{currentUser.split(' ').map(part=>part[0]).join('').slice(0,2)}</span><span className="footer-copy">{currentUser} · local</span></div><div className="system-row"><i className="dot"/><span className="footer-copy">MODO DEMONSTRAÇÃO · v0.1.0</span></div></div>
  </aside>
  <div className="main-column">
   <header className="topbar">
    <div className="top-left"><button className="icon-button mobile-menu" aria-label="Abrir navegação" onClick={()=>setMobile(!mobile)}><Menu/></button><button className="icon-button" aria-label={collapsed?'Expandir menu':'Recolher menu'} onClick={()=>setCollapsed(!collapsed)}>{collapsed?<ChevronRight/>:<ChevronLeft/>}</button><div className="breadcrumb">{crumbs.length?`OpsWatch  /  ${crumbs.join('  /  ')}`:'OpsWatch'}</div></div>
     <div className="top-actions"><label className="search-wrap"><Search/><input className="header-search" placeholder="Buscar..." aria-label="Busca global" onKeyDown={event=>{if(event.key==='Enter')searchWorkspace(event.currentTarget.value);}}/></label><div className="connection"><i className="dot"/><span>Local · simulado</span></div><ThemeToggle/><button className="icon-button" aria-label="Notificações" onClick={()=>notify('Você está em dia. Nenhuma notificação pendente.')}><Bell/></button><button className="icon-button" aria-label="Menu do usuário" onClick={()=>notify(`Usuário local: ${currentUser} · sessão simulada`)}><span className="avatar">{currentUser.split(' ').map(part=>part[0]).join('').slice(0,2)}</span></button></div>
   </header>
   <main className="content" ref={mainRef}>
    <div className="notice mode-notice">Modo demonstração · dados fictícios. <a href={import.meta.env.BASE_URL}>Abrir instalação real</a></div>
    {children}
    <ThirdPartyLicensesFooter />
   </main>
  </div>
  <AnimatePresence>{notice&&<motion.div key="toast" role="status" className="toast" initial={{opacity:0,y:18,scale:.96}} animate={{opacity:1,y:0,scale:1}} exit={{opacity:0,y:10,scale:.97}} transition={{type:'spring',stiffness:380,damping:30}}>{notice}<button className="icon-button" aria-label="Dispensar notificação" onClick={()=>notify('')}><X/></button></motion.div>}</AnimatePresence>
 </div></>;
}

import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter, Navigate, Route, Routes, Link } from 'react-router-dom';
import AppShell from './components/layout/AppShell';
import { AppStateProvider } from './app/AppState';
import SetupPage from './features/setup/SetupPage';
import SettingsPage from './features/settings/SettingsPage';
import {
 ActivityPage, AlertsPage, AlertDetailPage, DataSourcesPage, IncidentDetailPage, IncidentsPage,
 InvestigationDetailPage, InvestigationsPage, OverviewPage, ServiceDetailPage, ServicesPage,
 SourceAddPage, SourceDetailPage,
} from './features/workspace/WorkspacePages';
import { PageHeader } from './components/shared/Primitives';

const queryClient=new QueryClient({defaultOptions:{queries:{retry:false,refetchOnWindowFocus:false}}});
function NotFoundPage() {
 return <><PageHeader title="Página não encontrada" subtitle="Este endereço não corresponde a uma tela do OpsWatch."/><Link to="/overview" className="btn">Voltar à visão geral</Link></>;
}
function Shell() {
 return <AppShell><Routes>
  <Route path="/overview" element={<OverviewPage/>}/>
  <Route path="/services" element={<ServicesPage/>}/>
  <Route path="/services/:id" element={<ServiceDetailPage/>}/>
  <Route path="/incidents" element={<IncidentsPage/>}/>
  <Route path="/incidents/:id" element={<IncidentDetailPage/>}/>
  <Route path="/investigations" element={<InvestigationsPage/>}/>
  <Route path="/investigations/:id" element={<InvestigationDetailPage/>}/>
  <Route path="/data-sources" element={<DataSourcesPage/>}/>
  <Route path="/data-sources/new" element={<SourceAddPage/>}/>
  <Route path="/data-sources/:id" element={<SourceDetailPage/>}/>
  <Route path="/alerts" element={<AlertsPage/>}/>
  <Route path="/alerts/settings" element={<SettingsPage alertsSettings/>}/>
  <Route path="/alerts/:id" element={<AlertDetailPage/>}/>
  <Route path="/activity" element={<ActivityPage/>}/>
  <Route path="/settings" element={<Navigate to="/settings/general" replace/>}/>
  <Route path="/settings/:section" element={<SettingsPage/>}/>
  <Route path="*" element={<NotFoundPage/>}/>
 </Routes></AppShell>;
}
function App() {
 return <QueryClientProvider client={queryClient}><AppStateProvider><BrowserRouter><Routes><Route path="/setup" element={<SetupPage/>}/><Route path="/" element={<Navigate to="/setup" replace/>}/><Route path="/*" element={<Shell/>}/></Routes></BrowserRouter></AppStateProvider></QueryClientProvider>;
}
export default App;

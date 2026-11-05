import { createContext, useContext, useMemo, useState, type Dispatch, type ReactNode, type SetStateAction } from 'react';
import { dataSources, incidents as seedIncidents, services, type DataSource, type Incident } from '../mocks/data';

export type LocalUser = { name: string; email: string; role: string; enabled: boolean };
export type InstanceSettings = {
 instanceName: string;
 defaultEnvironment: string;
 timezone: string;
 language: string;
 aiProvider: string;
 aiModel: string;
 aiEndpoint: string;
 aiRequestLimit: string;
 aiTimeout: string;
 sessionHours: string;
 accessControls: boolean;
 auditEnabled: boolean;
 notificationInternal: boolean;
 notificationEmail: boolean;
 notificationCritical: boolean;
 notificationInvestigation: boolean;
 groupAlerts: boolean;
};
type AppState = {
 incidents: Incident[];
 sources: DataSource[];
 notice: string;
 users: LocalUser[];
 settings: InstanceSettings;
 selectedServices: string[];
 notify: (text: string) => void;
 updateIncident: (id: string, updates: Partial<Incident>) => void;
 updateSource: (source: DataSource) => void;
 removeSource: (id: string) => void;
 setUsers: Dispatch<SetStateAction<LocalUser[]>>;
 updateSettings: (updates: Partial<InstanceSettings>) => void;
 setSelectedServices: Dispatch<SetStateAction<string[]>>;
};
const Context = createContext<AppState | null>(null);
const initialUsers: LocalUser[] = [
 { name: 'Marina Costa', email: 'marina@local.test', role: 'Administradora', enabled: true },
 { name: 'Rafael Lima', email: 'rafael@local.test', role: 'Membro', enabled: true },
 { name: 'Ana Souza', email: 'ana@local.test', role: 'Leitora', enabled: true },
];
const initialSettings: InstanceSettings = {
 instanceName: 'OpsWatch local',
 defaultEnvironment: 'Produção',
 timezone: 'America/Sao_Paulo',
 language: 'Português (Brasil)',
 aiProvider: 'OpenAI',
 aiModel: 'modelo-local-de-exemplo',
 aiEndpoint: 'http://localhost:0000/v1',
 aiRequestLimit: '20',
 aiTimeout: '30',
 sessionHours: '8',
 accessControls: true,
 auditEnabled: true,
 notificationInternal: true,
 notificationEmail: false,
 notificationCritical: true,
 notificationInvestigation: true,
 groupAlerts: true,
};
export function AppStateProvider({ children }: { children: ReactNode }) {
 const [incidents, setIncidents] = useState(seedIncidents);
 const [sources, setSources] = useState(dataSources);
 const [notice, setNotice] = useState('');
 const [users, setUsers] = useState(initialUsers);
 const [settings, setSettings] = useState(initialSettings);
 const [selectedServices, setSelectedServices] = useState(services.map(service => service.name));
 const notify = (text: string) => { setNotice(text); window.setTimeout(() => setNotice(''), 3200); };
 const updateSettings = (updates: Partial<InstanceSettings>) => setSettings(previous => ({ ...previous, ...updates }));
 const value = useMemo(() => ({
   incidents, sources, notice, users, settings, selectedServices, notify,
   updateIncident: (id: string, updates: Partial<Incident>) => setIncidents((old) => old.map((item) => item.id === id ? { ...item, ...updates } : item)),
   updateSource: (source: DataSource) => setSources((old) => old.some((item) => item.id === source.id) ? old.map((item) => item.id === source.id ? source : item) : [...old, source]),
   removeSource: (id: string) => setSources((old) => old.filter((item) => item.id !== id)),
   setUsers, updateSettings, setSelectedServices,
 }), [incidents, sources, notice, users, settings, selectedServices]);
 return <Context.Provider value={value}>{children}</Context.Provider>;
}
export function useAppState() {
 const value = useContext(Context);
 if (!value) throw new Error('AppStateProvider ausente');
 return value;
}

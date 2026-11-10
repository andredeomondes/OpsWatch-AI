import { dataSources, incidents, investigations, services, type DataSource, type Incident } from '../mocks/data';

const delay = (ms = 420) => new Promise<void>((resolve) => setTimeout(resolve, ms));
export const mockService = {
 async load<T>(value: T): Promise<T> { await delay(); return structuredClone(value); },
 async testConnection(name: string) { await delay(900); return { ok:true, message:`Teste simulado concluído para ${name}. Nenhuma conexão externa foi realizada.` }; },
 async startInvestigation(id: string) {
   await delay(500);
   const investigation = investigations.find((item) => item.id === id);
   if (!investigation) throw new Error('Investigação não encontrada.');
   return investigation;
 },
 async updateIncident(id: string, updates: Partial<Incident>) {
   await delay(300);
   const item = incidents.find((incident) => incident.id === id);
   return { ...item, ...updates } as Incident;
 },
 async saveSource(source: DataSource) { await delay(400); return source; },
 sources: dataSources,
};

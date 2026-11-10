import { z } from 'zod';
import { request } from '../setup/local-api';

const status = z.enum(['Triggered','Investigating','Mitigated','Resolved','Closed']);
const alertSchema = z.object({
 id:z.number(), fingerprint:z.string(), name:z.string(), status:z.enum(['firing','resolved']),
 startsAt:z.string(), endsAt:z.string().nullable(), receivedAt:z.string(),
 labels:z.record(z.string(),z.string()), annotations:z.record(z.string(),z.string()), severity:z.number(),
 serviceId:z.number().nullable(), serviceName:z.string(), incidentId:z.number().nullable(), isTest:z.boolean(),
 associationReason:z.string(), link:z.object({actor:z.string(),method:z.enum(['manual','mapping']),createdAt:z.string()}).nullable(),
});
const incidentSchema = z.object({
 id:z.number(), serviceId:z.number(), serviceName:z.string(), title:z.string(), description:z.string(),
 severity:z.number(), status, assigneeId:z.number().nullable(), assigneeName:z.string(),
 activeAlerts:z.number(), createdAt:z.string(), updatedAt:z.string(),
});
const detailSchema = incidentSchema.extend({ allowedStatuses:z.array(status) });
const eventSchema = z.object({
 id:z.number(), kind:z.string(), detail:z.string(), actor:z.string(),
 alertId:z.number().nullable(), createdAt:z.string(),
});
const assigneesSchema = z.array(z.object({id:z.number(),name:z.string()}));
const settingsSchema = z.object({
 serviceLabel:z.string(), environmentLabel:z.string(), groupBy:z.array(z.string()),
 mappings:z.array(z.object({value:z.string(),environment:z.string(),serviceId:z.number()})),
 enabled:z.boolean(),url:z.string(),
});

export type Alert = z.infer<typeof alertSchema>;
export type Incident = z.infer<typeof detailSchema>;
export type AlertSettings = z.infer<typeof settingsSchema>;
export type Mapping = AlertSettings['mappings'][number];
export type IncidentStatus = z.infer<typeof status>;

export const operationsKey = ['operations'] as const;
export const incidentDetailKey = (id: string) => [...operationsKey,'incident',id] as const;
export const settingsKey = [...operationsKey,'settings'] as const;

export const statusName = {
 Triggered:'Disparado', Investigating:'Em investigação', Mitigated:'Mitigado', Resolved:'Resolvido', Closed:'Encerrado',
};
export const severityName = ['Não informada','Informativa','Atenção','Alta','Crítica'];
export const formatTime = (value:string) => new Date(value).toLocaleString('pt-BR');

async function paged<T>(schema: z.ZodType<T>, path: string, before?: number, signal?: AbortSignal, incidentId?: string, unlinked=false) {
 const params = new URLSearchParams();
 if (before !== undefined) params.set('before',String(before));
 if (incidentId !== undefined) params.set('incidentId',incidentId);
 if (unlinked) params.set('unlinked','true');
 return z.object({items:z.array(schema),nextBefore:z.number().nullable()})
  .parse(await request(`${path}?${params}`,{signal}));
}

function write(path:string,method:'PUT'|'POST',body?:object) {
 return request(path,{method,headers:body ? {'Content-Type':'application/json'} : undefined,body:body && JSON.stringify(body)});
}

const pathId = (id:string) => encodeURIComponent(id);
export const fetchAlerts = (before?:number,signal?:AbortSignal,incidentId?:string,unlinked=false) => paged(alertSchema,'alerts',before,signal,incidentId,unlinked);
export const fetchAlert = async (id:string,signal?:AbortSignal) => alertSchema.parse(await request(`alerts/${pathId(id)}`,{signal}));
export const fetchIncidents = (before?:number,signal?:AbortSignal) => paged(incidentSchema,'incidents',before,signal);
export const fetchIncident = async (id:string,signal?:AbortSignal) => detailSchema.parse(await request(`incidents/${pathId(id)}`,{signal}));
export const fetchTimeline = (id:string,before?:number,signal?:AbortSignal) => paged(eventSchema,`incidents/${pathId(id)}/history`,before,signal);
export const fetchAssignees = async (signal?:AbortSignal) => assigneesSchema.parse(await request('incidents/assignees',{signal}));
export const fetchSettings = async (signal?:AbortSignal) => settingsSchema.parse(await request('alerts/settings',{signal}));
export const saveSettings = (draft:Omit<AlertSettings,'enabled'|'url'>) => write('alerts/settings','PUT',draft);
export const testIngestion = async () => z.object({applied:z.literal(1),firstAlertId:z.number()}).parse(await write('alerts/test','POST'));
export const updateStatus = (id:number,value:IncidentStatus) => write(`incidents/${id}/status`,'PUT',{status:value});
export const assign = (id:number,assigneeId:number|null) => write(`incidents/${id}/assignee`,'PUT',{assigneeId});
export const addNote = (id:number,note:string) => write(`incidents/${id}/notes`,'POST',{note});
export const linkAlert = async (id:number,serviceId:number|null) => alertSchema.parse(await write(`alerts/${id}/association`,'PUT',{serviceId}));

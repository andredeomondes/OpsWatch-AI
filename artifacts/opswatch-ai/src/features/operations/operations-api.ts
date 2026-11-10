import { z } from 'zod';
import { request } from '../setup/local-api';

const policy = z.object({ enabled:z.boolean(),alertDays:z.number(),deliveryDays:z.number(),notificationDays:z.number() });
const cleanup = z.object({alerts:z.number(),deliveries:z.number(),notifications:z.number()});
const audit = z.object({
 id:z.number(),actor:z.string(),kind:z.enum(['policy_changed','completed','failed']),
 details:z.union([cleanup,z.object({before:policy,after:policy}),z.object({code:z.string()})]),createdAt:z.string(),
});
const notification = z.object({id:z.number(),kind:z.string(),message:z.string(),incidentId:z.number().nullable(),read:z.boolean(),createdAt:z.string()});
const diagnostics = z.object({
 lastDeliveryAt:z.string().nullable(),lastSuccessAt:z.string().nullable(),received:z.number(),applied:z.number(),
 ignored:z.number(),truncated:z.number(),unlinked:z.number(),errors:z.array(z.object({code:z.string(),count:z.number()})),
});

export type Policy=z.infer<typeof policy>;
export const retentionKey=['operations','retention'] as const;
export const notificationsKey=['operations','notifications'] as const;
export const diagnosticsKey=['operations','diagnostics'] as const;

async function loadPage<T>(schema:z.ZodType<T>,path:string,before?:number,signal?:AbortSignal) {
 const query=before===undefined?'':`?before=${before}`;
 return z.object({items:z.array(schema),nextBefore:z.number().nullable()}).parse(await request(path+query,{signal}));
}

export const fetchPolicy=async (signal?:AbortSignal)=>policy.parse(await request('settings/retention',{signal}));
export const savePolicy=async (draft:Policy)=>policy.parse(await request('settings/retention',{
 method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(draft),
}));
export const fetchAudit=(before?:number,signal?:AbortSignal)=>loadPage(audit,'settings/retention/audit',before,signal);
export const fetchNotifications=(before?:number,signal?:AbortSignal)=>loadPage(notification,'notifications',before,signal);
export const readNotification=(id:number)=>request(`notifications/${id}/read`,{method:'PUT'});
export const fetchDiagnostics=async (signal?:AbortSignal)=>diagnostics.parse(await request('alerts/diagnostics',{signal}));

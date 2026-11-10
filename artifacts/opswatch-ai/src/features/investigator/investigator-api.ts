import { z } from 'zod';
import { request } from '../setup/local-api';

const status=z.enum(['Queued','Running','Waiting for Provider','Rate Limited','Completed','Inconclusive','Failed','Cancelled']);
const investigation=z.object({
 id:z.number(),incidentId:z.number(),incidentTitle:z.string(),requestedBy:z.string(),status,step:z.number(),
 attempt:z.number(),totalAttempts:z.number(),errorCode:z.string(),nextRunAt:z.string(),createdAt:z.string(),updatedAt:z.string(),
});
const checkpoint=z.object({step:z.number(),schemaVersion:z.number(),summary:z.string(),createdAt:z.string()});
const evidence=z.object({
 id:z.number(),kind:z.enum(['alert','metric','log']),alertId:z.number().nullable(),sourceId:z.number().nullable(),
 sourceName:z.string(),start:z.string(),end:z.string(),metadata:z.unknown(),snapshot:z.unknown(),capturedAt:z.string(),
});
const event=z.object({id:z.number(),step:z.number(),kind:z.string(),code:z.string(),actor:z.string(),createdAt:z.string()});
const privacy=z.object({localOnly:z.boolean(),allowExternal:z.boolean()});
const decision=privacy.extend({id:z.number(),investigationId:z.number().nullable(),actor:z.string(),decision:z.string(),createdAt:z.string()});

export const investigatorKey=['investigator'] as const;
export const stages=['Inicializar contexto','Identificar serviços','Identificar fontes','Coletar métricas','Coletar logs','Normalizar evidências','Preparar contexto para análise','Analisar evidências'];
export const statusName:Record<z.infer<typeof status>,string>={
 Queued:'Na fila',Running:'Em execução','Waiting for Provider':'Aguardando provedor','Rate Limited':'Limite do provedor atingido',
 Completed:'Concluída',Inconclusive:'Inconclusiva',Failed:'Falhou',Cancelled:'Cancelada',
};
export type Investigation=z.infer<typeof investigation>;
export type Privacy=z.infer<typeof privacy>;

async function page<T>(schema:z.ZodType<T>,path:string,before?:number,signal?:AbortSignal,incidentId?:string){
 const params=new URLSearchParams();
 if(before!==undefined)params.set('before',String(before));
 if(incidentId!==undefined)params.set('incidentId',incidentId);
 return z.object({items:z.array(schema),nextBefore:z.number().nullable()}).parse(await request(`${path}?${params}`,{signal}));
}
const path=(id:string)=>`investigations/${encodeURIComponent(id)}`;
export const fetchInvestigations=(before?:number,signal?:AbortSignal,incidentId?:string)=>page(investigation,'investigations',before,signal,incidentId);
export const fetchInvestigation=async (id:string,signal?:AbortSignal)=>investigation.parse(await request(path(id),{signal}));
export const fetchProgress=async (id:string,signal?:AbortSignal)=>checkpoint.array().parse(await request(path(id)+'/progress',{signal}));
export const fetchEvidence=async (id:string,signal?:AbortSignal)=>evidence.array().parse(await request(path(id)+'/evidence',{signal}));
export const fetchEvents=(id:string,before?:number,signal?:AbortSignal)=>page(event,path(id)+'/events',before,signal);
export const startInvestigation=async (incidentId:number)=>z.object({id:z.number()}).parse(await request('investigations',{
 method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({incidentId}),
}));
export const changeInvestigation=(id:string,action:'cancel'|'resume')=>request(path(id)+'/'+action,{method:'POST'});
export const fetchPrivacy=async (signal?:AbortSignal)=>privacy.parse(await request('investigations/privacy',{signal}));
export const savePrivacy=async (policy:Privacy)=>privacy.parse(await request('investigations/privacy',{
 method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(policy),
}));
export const fetchPrivacyAudit=(before?:number,signal?:AbortSignal)=>page(decision,'investigations/privacy/audit',before,signal);

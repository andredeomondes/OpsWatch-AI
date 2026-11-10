import { z } from 'zod';
import { request } from '../setup/local-api';

export const providerKind=z.enum(['openrouter','gemini','ollama','compatible']);
export type Kind=z.infer<typeof providerKind>;
export const kindName:Record<Kind,string>={openrouter:'OpenRouter',gemini:'Google Gemini',ollama:'Ollama',compatible:'OpenAI-compatible'};
const provider=z.object({
 id:z.number(),name:z.string(),kind:providerKind,endpoint:z.string(),model:z.string(),enabled:z.boolean(),priority:z.number(),
 jsonConfirmed:z.boolean(),freeConfirmed:z.boolean(),inputPrice:z.number(),outputPrice:z.number(),
 verifiedAt:z.string().nullable(),verifiedFree:z.boolean(),version:z.number(),hasKey:z.boolean(),
});
const model=z.object({id:z.string(),structured:z.boolean(),free:z.boolean(),priceKnown:z.boolean(),inputPrice:z.number(),outputPrice:z.number()});
export const strategySchema=z.enum(['manual','free_first','local_first','custom_priority']);
const settings=z.object({
 strategy:strategySchema,manualProviderId:z.number().nullable(),allowPaid:z.boolean(),allowPaidFallback:z.boolean(),
 maxTokens:z.number(),maxOutputTokens:z.number(),maxAttempts:z.number(),maxConcurrent:z.number(),maxSpendMicros:z.number(),dailyRequests:z.number(),
});
const refs=z.array(z.number());
const report=z.object({
 version:z.literal(1),inconclusive:z.boolean(),summary:z.string(),affectedServices:z.array(z.string()),
 facts:z.array(z.object({text:z.string(),evidenceIds:refs})),
 hypotheses:z.array(z.object({text:z.string(),supporting:refs,contrary:refs,missing:z.array(z.string())})),
 recommendations:z.array(z.object({text:z.string(),risk:z.string(),evidenceIds:refs})),
 missingEvidence:z.array(z.string()),risks:z.array(z.string()),limitations:z.array(z.string()),
});
const attempt=z.object({
 id:z.number(),providerName:z.string(),kind:providerKind,model:z.string(),actualModel:z.string(),external:z.boolean(),fallback:z.boolean(),
 reservedTokens:z.number(),reservedNanos:z.number(),inputTokens:z.number().nullable(),outputTokens:z.number().nullable(),
 estimatedNanos:z.number().nullable(),outcome:z.string(),cooldownUntil:z.string().nullable(),createdAt:z.string(),
});
const analysis=z.object({report:report.nullable(),attempts:z.array(attempt)});
export type Provider=z.infer<typeof provider>;
export type ProviderDraft=Omit<Provider,'id'|'verifiedAt'|'verifiedFree'|'hasKey'>&{apiKey:string};
export type AISettings=z.infer<typeof settings>;
export type AIReport=z.infer<typeof report>;
export type Attempt=z.infer<typeof attempt>;
export const aiKey=['ai'] as const;

function write(path:string,method:'POST'|'PUT',body?:object){
 return request(path,{method,headers:body?{'Content-Type':'application/json'}:undefined,body:body&&JSON.stringify(body)});
}
export const fetchProviders=async (signal?:AbortSignal)=>provider.array().parse(await request('ai/providers',{signal}));
export const saveProvider=async (draft:ProviderDraft,id?:number)=>provider.parse(await (id?write(`ai/providers/${id}`,'PUT',draft):write('ai/providers','POST',draft)));
export const fetchModels=async (id:number)=>model.array().parse(await write(`ai/providers/${id}/models`,'POST'));
export const testProvider=async (id:number)=>provider.parse(await write(`ai/providers/${id}/test`,'POST'));
export const fetchAISettings=async (signal?:AbortSignal)=>settings.parse(await request('ai/settings',{signal}));
export const saveAISettings=async (item:AISettings)=>settings.parse(await write('ai/settings','PUT',item));
export const fetchAttempts=async (before?:number,signal?:AbortSignal)=>z.object({items:attempt.array(),nextBefore:z.number().nullable()})
 .parse(await request(`ai/attempts${before===undefined?'':`?before=${before}`}`,{signal}));
export const fetchAnalysis=async (id:string,signal?:AbortSignal)=>analysis.parse(await request(`investigations/${encodeURIComponent(id)}/analysis`,{signal}));

export const outcomeName:Record<string,string>={
 reserved:'Em execução ou sem confirmação',interrupted:'Interrompida',completed:'Relatório validado',rate_limited:'Limite ou cota',
 timeout:'Tempo limite',network:'Falha de rede',upstream_unavailable:'Provedor indisponível',invalid_key:'Credencial recusada',
 incompatible:'Modelo incompatível',model_unavailable:'Modelo indisponível',invalid_output:'Resposta inválida',
 safety_refusal:'Recusa de segurança',billing_limit_reported:'Uso acima da reserva',endpoint_blocked:'Destino bloqueado',
};
export function usd(nanos:number){return 'US$ '+(nanos/1e9).toLocaleString('pt-BR',{maximumFractionDigits:8});}

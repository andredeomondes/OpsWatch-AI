import { z } from 'zod';
import { request } from '../setup/local-api';

export const kindSchema = z.enum(['prometheus', 'loki']);
export type Kind = z.infer<typeof kindSchema>;
export const kindName = { prometheus: 'Prometheus', loki: 'Loki' };

const sourceSchema = z.object({
 id: z.number(), name: z.string(), kind: kindSchema, endpoint: z.string(),
 timeoutSeconds: z.number(), enabled: z.boolean(),
});
const bindingSchema = z.object({
 sourceId: z.number(), kind: kindSchema, labelName: z.string(), labelValue: z.string(), metricName: z.string(),
});
const serviceSchema = z.object({
 id: z.number(), name: z.string(), environment: z.string(), description: z.string(),
 archived: z.boolean(), bindings: z.array(bindingSchema),
});
const diagnosisSchema = z.object({ status: z.literal('connected'), durationMs: z.number() });
const metricsSchema = z.object({ metric: z.string(), points: z.array(z.object({ time: z.number(), value: z.number() })) });
const logsSchema = z.object({ limitReached: z.boolean(), logs: z.array(z.object({ time: z.string(), line: z.string() })) });
const previewSchema = logsSchema.pick({ logs: true }).extend({ names: z.array(z.string()) });

export type Source = z.infer<typeof sourceSchema>;
export type Service = z.infer<typeof serviceSchema>;
export type Binding = z.infer<typeof bindingSchema>;
export type SourceDraft = Omit<Source, 'id'>;
export type ServiceDraft = Omit<Service, 'id' | 'archived'>;

export const sourcesKey = ['catalog', 'sources'] as const;
export const servicesKey = ['catalog', 'services'] as const;
export const sourceKey = (id: string) => [...sourcesKey, id] as const;
export const serviceKey = (id: string) => [...servicesKey, id] as const;

function write(path: string, method: 'POST' | 'PUT', body?: object) {
 return request(path, { method, headers: body ? { 'Content-Type': 'application/json' } : undefined, body: body && JSON.stringify(body) });
}

function save(path: string, body: object, id?: number) {
 return id === undefined ? write(path, 'POST', body) : write(`${path}/${id}`, 'PUT', body);
}

export const getSources = async (signal?: AbortSignal) => sourceSchema.array().parse(await request('sources', { signal }));
export const getSource = async (id: string, signal?: AbortSignal) => sourceSchema.parse(await request(`sources/${encodeURIComponent(id)}`, { signal }));
export const saveSource = async (draft: SourceDraft, id?: number) => sourceSchema.parse(await save('sources', draft, id));
export const testSource = async (id: number) => diagnosisSchema.parse(await write(`sources/${id}/test`, 'POST'));
export const previewSource = async (id: number, filter?: { labelName: string; labelValue: string }) =>
 previewSchema.parse(await write(`sources/${id}/preview`, 'POST', filter ?? {}));
export const getServices = async (signal?: AbortSignal) => serviceSchema.array().parse(await request('services', { signal }));
export const getService = async (id: string, signal?: AbortSignal) => serviceSchema.parse(await request(`services/${encodeURIComponent(id)}`, { signal }));
export const saveService = async (draft: ServiceDraft, id?: number) => serviceSchema.parse(await save('services', draft, id));
export const archiveService = (id: number, archived: boolean) => write(`services/${id}/archive`, 'PUT', { archived });
export const getMetrics = async (id: string, range: string, signal?: AbortSignal) =>
 metricsSchema.parse(await request(`services/${encodeURIComponent(id)}/telemetry?kind=prometheus&range=${range}`, { signal }));
export const getLogs = async (id: string, range: string, signal?: AbortSignal) =>
 logsSchema.parse(await request(`services/${encodeURIComponent(id)}/telemetry?kind=loki&range=${range}`, { signal }));

export function describeError(error: unknown) {
 return error instanceof Error && error.name !== 'ZodError' ? error.message : 'O servidor retornou uma resposta inesperada.';
}

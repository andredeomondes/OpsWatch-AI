import { z } from 'zod';

export const roleSchema = z.enum(['Administrator', 'Member', 'Viewer']);
const userSchema = z.object({
 id: z.number(),
 name: z.string(),
 email: z.string(),
 role: roleSchema,
});
export const accountSchema = userSchema.extend({ enabled: z.boolean() });
export type Account = z.infer<typeof accountSchema>;
const statusSchema = z.object({ initialized: z.boolean() });

export type LocalUser = z.infer<typeof userSchema>;

export class LocalApiError extends Error {
 constructor(readonly status: number, readonly code: string, message: string) {
  super(message);
 }
}

export async function request(path: string, init?: RequestInit) {
 let response: Response;
 try {
  response = await fetch(`${import.meta.env.BASE_URL}api/${path}`, {
   ...init,
   headers: { Accept: 'application/json', ...init?.headers },
   credentials: 'same-origin',
  });
 } catch (error) {
  if (init?.signal?.aborted) throw error;
  throw new Error('Não foi possível conectar ao servidor OpsWatch.');
 }
 if (response.status === 204) return null;
 const data = await response.json().catch(() => null);
 if (!response.ok) {
  const error = data?.error;
  throw new LocalApiError(response.status, error?.code ?? 'request_failed', error?.message ?? 'O servidor não conseguiu concluir a solicitação.');
 }
 return data;
}

function post(path: string, body?: object) {
 return request(path, {
  method: 'POST',
  headers: body ? { 'Content-Type': 'application/json' } : undefined,
  body: body ? JSON.stringify(body) : undefined,
 });
}

export type Installation = { initialized: boolean; user: LocalUser | null };

export async function getInstallation(): Promise<Installation> {
 const { initialized } = statusSchema.parse(await request('setup/status'));
 if (!initialized) return { initialized, user: null };
 try {
  return { initialized, user: userSchema.parse(await request('auth/session')) };
 } catch (error) {
  if (error instanceof LocalApiError && error.status === 401) return { initialized, user: null };
  throw error;
 }
}

type LoginInput = { email: string; password: string };
type BootstrapInput = LoginInput & { name: string; bootstrapToken: string };

export const bootstrap = async (input: BootstrapInput) => userSchema.parse(await post('setup/bootstrap', input));
export const login = async (input: LoginInput) => userSchema.parse(await post('auth/login', input));
export const logout = () => post('auth/logout');

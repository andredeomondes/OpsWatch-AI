# Padrões de interface

### Entrada, login e configuração inicial

Arquivos: `artifacts/opswatch-ai/src/features/setup/SetupLayout.tsx` e `src/index.css`.
Atualizado em: 2026-11-18.

| Propriedade | Padrão |
| --- | --- |
| Fundo | `Ambient`, com orbes e tokens `--orb-a`, `--orb-b`, `--orb-c` |
| Superfície | `--glass`, `--blur` e relevo interno `--glass-hi` |
| Borda | `1px solid var(--line)` |
| Raio | `--radius` na superfície; `--radius-sm` nos controles |
| Texto | `--text` nos títulos; `--muted` no apoio |
| Espaçamento | 32px na superfície; 24px em telas pequenas; 12px entre ações |
| Campos e ações | 44px de altura mínima; senha e e-mail ocupam a largura no login |
| Foco | Tokens `--accent` e `--accent-soft` dos controles compartilhados |
| Movimento | `useContentReveal` e `Ambient` existentes, respeitando movimento reduzido |

A entrada compartilha a identidade da área autenticada. As contas, o bootstrap,
a demonstração e os avisos de terceiros continuam usando seus fluxos existentes.

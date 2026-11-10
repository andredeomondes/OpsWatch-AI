# Arquitetura

O frontend em `artifacts/opswatch-ai` usa React 19, TypeScript, Vite, React Router 6, TanStack Query, Tailwind 4, primitivas Radix/shadcn, Lucide, Recharts, React Hook Form e Zod. `App.tsx` compõe as rotas e `AppShell` concentra a navegação. As telas da instalação real usam APIs Go com sessão. `AppState` e as fixtures abastecem as telas de `/demo`.

O servidor Express de `artifacts/api-server` expõe apenas `/api/healthz`. A especificação Orval e os clientes gerados só cobrem essa rota. O pacote Drizzle tem schema vazio. `artifacts/mockup-sandbox` é um sandbox independente.

## Monólito modular em produção local

O monólito Go separa transporte HTTP, autenticação, persistência, adaptadores e workers. PostgreSQL guarda estado operacional e referências à evidência. Métricas e logs brutos continuam nos provedores. O Compose serve a aplicação React compilada e a API Go na mesma origem, com PostgreSQL em rede interna. O frontend carrega as telas e fixtures originais somente em `/demo`.

| Módulo Go | Responsabilidade |
| --- | --- |
| `cmd/opswatch` | Valida ambiente, monta clientes e store, executa migrations e controla servidor e workers. |
| `httpapi` | Métodos HTTP, autenticação e papéis, origem, validação de JSON, prazos e tradução de erros de domínio. |
| `database` | SQL e transações de autenticação, telemetria, ingestão, retenção, notificações, fila e IA. |
| `auth`, `incidents`, `operations` | Tipos, validações e invariantes de domínio. |
| `telemetry` e `ai` | Contratos e clientes HTTP. A IA reaproveita o dialer restrito de telemetria. |
| `investigator` | Coleta, preparação, checkpoints, execução por lease, decisão de rota e análise. |

O transporte consome interfaces específicas, agregadas na composição de `httpapi`. A persistência implementa essas operações com tipos do domínio e sem depender do transporte. O React consome a API, e o Postgres preserva os invariantes que precisam sobreviver a concorrência e reinício.

A inicialização usa um segredo do operador. A restrição de singleton no PostgreSQL serializa a criação do administrador, o registro de conclusão e a primeira sessão. A autenticação usa Argon2id com salt individual e sessões de oito horas com token opaco. O backend valida a origem das escritas, resolve papéis e status da conta a cada acesso protegido e revoga a sessão no logout. [Armazenamento de senhas segundo a OWASP](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)

## Operação e evidências

O webhook autentica o remetente por token. Ingestão e reprocessamento usam o mesmo agrupamento e a mesma trava transacional do PostgreSQL. A reatribuição de um alerta antes sem vínculo conserva labels, annotations, fingerprint e timestamps e grava o ator, o método e o vínculo. Incidentes, transições, notas e associações são histórico de auditoria.

A entrega do webhook registra o resultado e contadores cumulativos na transação que aplica os alertas. Falhas autenticadas registráveis geram diagnóstico, e erros relevantes do webhook e das fontes geram notificações internas deduplicadas por hora. Notificações de criação e estado são compartilhadas, enquanto atribuições são endereçadas ao responsável. A leitura é registrada separadamente para cada conta.

O worker de retenção roda dentro do Go. Uma checagem ao iniciar e a cada minuto consulta o agendamento persistido. Uma execução elegível por hora confirma exclusões, contagens e auditoria em uma única transação. Só dados operacionais entram na política. Alertas ativos, vinculados, referenciados pela timeline ou marcados como protegidos ficam fora da seleção. A tabela de incidentes e o histórico de auditoria não são alvos do job.

O Investigator usa identidade local, catálogo de serviços, conectores limitados e incidentes persistentes. Um worker Go processa a fila PostgreSQL por etapas, com leases, versão de estado e checkpoints transacionais. O catálogo armazena referências e amostras redigidas. A retenção preserva as referências a alertas e o job de retenção tem agendamento próprio.

A camada de análise é a oitava etapa da mesma fila. O roteador consulta privacidade, capacidades, cooldown e orçamento antes de reservar uma tentativa. O adaptador Go transmite o contexto limitado. O PostgreSQL mantém credenciais cifradas, tentativas e relatórios em tabelas próprias. O commit do relatório, checkpoint e novo estado exige o lease vigente e é atômico. O frontend lê resultados validados e o histórico de tentativas pela API autenticada. [Ciclo de investigação](INVESTIGATION_LIFECYCLE.md) · [Contrato de provedores](AI_ROUTING.md)

## Diagnóstico interno

As respostas da API recebem `X-Request-ID`. Os logs estruturados associam o ID, template de rota, status e duração. O Compose limita o crescimento do log da aplicação com rotação. O resumo periódico registra contagens de jobs, leases expirados, idade do job pronto mais antigo, falhas, rate limits de provedores e duração média dos resultados recentes. A frequência é de um minuto por processo. O histórico do Investigator registra códigos de falha de coleta e de provedor. Os diagnósticos operacionais registram problemas conhecidos das fontes e da entrega do webhook. [Auditoria](QUALITY_AUDIT.md)

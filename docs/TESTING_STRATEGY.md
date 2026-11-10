# Estratégia de testes

A cobertura é orientada pelas invariantes que, se quebradas, comprometem disponibilidade, isolamento, orçamento ou evidências.

| Camada | Cobertura atual e teste esperado |
| --- | --- |
| Unidade Go | Argon2id, regras de agrupamento e transição, filtros de destino, redação, roteamento, 429 e Retry-After, respostas incompletas e IDs de evidência inexistentes. Adicione tabela de casos para novas regras e limites. |
| Handlers | httptest para liveness/readiness, origem e tamanho, credencial do webhook, isolamento de buckets, RBAC e sanitização de logs. Rotas novas devem testar permissões negativas e formato de erro. |
| Integração HTTP | Prometheus, Loki e os quatro adaptadores de IA com servidores HTTP controlados. Verifique o contrato no fio, ausência de envio proibido, credenciais, timeout e erros. |
| PostgreSQL | Banco descartável e vazio. Migrações, bootstrap concorrente, sessão e RBAC, deduplicação, associação, retenção, jobs interrompidos, fencing, evidência, orçamento, fallback pago e local-only. Verifique rollback e persistência além da resposta HTTP. |
| Concorrência | Execute a suíte PostgreSQL com race detector no Linux. O detector encontra disputas na memória Go. As asserções no PostgreSQL verificam disputas entre transações, leases e unicidade. |
| Playwright | Scripts em `tests/e2e` cobrem instalação, telemetria, operação, coleta e análise. O laboratório do primeiro incidente usa a API de exemplo, Prometheus, Loki, Alertmanager e PostgreSQL reais. A inferência usa uma fixture na CI e permite Ollama local por configuração explícita. [Reprodução](FIRST_INCIDENT.md#teste-automatizado-e-encerramento) |
| Regressão operacional | Exercite restart durante análise, relatório único e restauração lógica do banco de teste. Após alterações de infraestrutura, valide o build Linux e a composição. |

## Execução

```sh
cd backend
go test ./...
go vet ./...
# Em Linux com CGO e um PostgreSQL 17 dedicado, informe OPSWATCH_TEST_DATABASE_URL.
go test -race -count=1 ./...
```

Cada execução PostgreSQL usa um banco novo. O teste de migration exige base vazia. O teste de integração da API cria schemas na base informada. Nunca aponte essa variável para uma instância com dados reais. Consulte [verificação E2E](AI_ROUTING.md) e [recuperação](SELF_HOSTED_RECOVERY.md).

O CI valida gofmt, vet, Go com race e PostgreSQL, govulncheck, typecheck, lint focado em defeitos, build Linux, Playwright e restore. A varredura npm analisa o workspace inteiro e bloqueia vulnerabilidades altas ou críticas no grafo usado pelo OpsWatch. A saída também registra advisories de outros artefatos. Valide a execução hospedada quando a branch estiver publicada.

## Lacunas prioritárias

- Adicionar fixtures de atualização com dados anteriores a cada migration que altere semântica ou restrições. Hoje a suite cobre banco limpo e reexecução idempotente.
- Exercitar múltiplos processos concorrentes sob carga e medir espera pelos advisory locks. Os testes atuais cobrem concorrência de transações e a recuperação por restart.
- Repetir o laboratório de IA com contas externas autorizadas, material sintético e orçamento explícito. As rotas locais já passaram por inferência direta e E2E. Preservar mocks na CI. [Matriz de validação](AI_PROVIDER_VALIDATION.md)
- Aumentar os negativos de RBAC das rotas administrativas de IA e automatizar verificação de paridade OpenAPI à medida que o contrato crescer.

## Regressões self-hosted

A suíte PostgreSQL cobre revogação concorrente, versão de login obsoleta, último administrador, RBAC, CSRF, expiração, uso único e auditoria da recuperação. O teste HTTP do proxy verifica isolamento de buckets, spoofing por peer não confiável e rejeição de cadeias. O E2E de contas usa a instalação criada no E2E de IA e testa o CLI real. O ensaio de backup amplia a fixture para 1.000 novos incidentes e investigações e verifica decriptação após restauração com a chave original. [Roteiro](SELF_HOSTED_RECOVERY.md)

O CI valida a sintaxe OpenAPI e compara os métodos e caminhos prioritários com o registro Go. Os testes HTTP cobrem o comportamento dos endpoints. A checagem de contrato automatizada cobre registro e sintaxe. A paridade completa de todos os schemas e payloads continua em evolução.

# Auditoria técnica e prioridades

Revisão de 10 de novembro de 2026. P0 indica comprometimento crítico, P1 risco alto que precisa de correção antes de exposição externa, P2 risco delimitado e P3 melhoria.

## Arquitetura e invariantes

- `go list ./...` compila o grafo sem ciclos. `cmd/opswatch` é a raiz de composição, `httpapi` conhece interfaces de consumo e `database` implementa SQL e transações. `Store` agrega os módulos e permite testes de handler com substitutos. O uso de clientes concretos nos workers está coberto por fixtures HTTP.
- O dialer de IA reaproveita a política de rede em `telemetry`. É um acoplamento pequeno e útil. Se surgir um terceiro consumidor, considere um pacote interno pequeno para a política de egress.
- Bootstrap e sessões usam restrições e transações. Ingestão, retenção e reprocessamento usam advisory lock compartilhado e chaves únicas. Reserva de IA serializa orçamento e verifica o lease. Checkpoints preservam ordem, dono e versão. Relatórios e avanço final entram na mesma transação.
- Handlers, conectores e workers propagam contexto com prazos definidos. A limpeza do lease usa contexto próprio curto. Shutdown aguarda investigador e manutenção. A limpeza do banco usa rollback independente para liberar transações canceladas.

| ID | Prioridade | Resultado |
| --- | --- | --- |
| Q01 | P1 | Corrigidos o bloqueio de autenticação entre peers, o teto de preço ausente no OpenRouter e o piso do toolchain. [Revisão de segurança](SECURITY_REVIEW.md) |
| Q02 | P1 | GitHub Actions adicionado com PostgreSQL, race detector, lint, vet, scans, build, Playwright e restore. Falta confirmar a primeira execução hospedada. |
| Q03 | P2 | Diagnóstico interno agora inclui request ID, template, status, duração e resumo de fila por minuto. A migration 0008 acrescenta índices para o resumo e para a retomada por rate limit. |
| Q04 | P2 | A trava compartilhada de ingestão e retenção serializa escritas. O benefício de dividir o lock depende de perfis sob volume real. Medir contenção, p95 e custo de manutenção dos índices. |
| Q05 | P2 | O contrato Markdown cobre o Go. O OpenAPI gerado no legado só cobre health. Evoluir por rotas e automatizar paridade quando houver especificação Go suficiente. |
| Q06 | P2 | Os testes verificam migração limpa e upgrade de uma investigação pré-0007. Faltam testes com instância maior, restauração de chaves cifradas e implantação atrás de HTTPS representativo. |
| Q07 | P1 | O MVP tem bootstrap de administrador e papéis aplicados, mas o ciclo operacional de provisionamento, recuperação e revogação de contas precisa de um procedimento suportado antes de usuários externos. |
| Q08 | P2 | Os provedores reais ainda exigem ensaio controlado. Mocks verificam o protocolo e falhas, sem medir comportamento de conta, tarifa ou qualidade do modelo. |

## Verificação executada

Passaram Go com race detector e PostgreSQL 17 real, upgrade de uma investigação de schema 0006, vet, formatação, actionlint, lint TypeScript, typecheck e build Linux. Passaram cinco regressões Playwright de telemetria, incidentes, operações, coleta e análise. O ensaio restaurou a base e uma nova instância validou login e leitura de relatório. [Estratégia de testes](TESTING_STRATEGY.md) · [Recuperação](SELF_HOSTED_RECOVERY.md)

## Provedores de IA

| Provedor | Aderência conferida | Validação pendente em serviço real |
| --- | --- | --- |
| OpenRouter | Bearer, catálogo, chat completions, parâmetros de JSON, `max_tokens`, classificação e teto por requisição. | Aceitação de `max_price` com zero e com tarifa positiva, escolha efetiva do endpoint, cotas, 429 com Retry-After, cobrança retornada e disponibilidade real de rotas gratuitas. [Catálogo](https://openrouter.ai/docs/api/api-reference/models/list-all-models-and-their-properties) · [Roteamento](https://openrouter.ai/docs/guides/routing/provider-selection) |
| Gemini | Header de chave, catálogo paginado, seleção por `generateContent`, MIME JSON, saída, bloqueios e contagem de reasoning. | Modelo que aceite JSON com a configuração usada, cota específica da conta, erros de quota e safety, accounting de pensamento e tarifa por modelo e conta. [Geração](https://ai.google.dev/api/generate-content) · [Modelos](https://ai.google.dev/api/models) |
| Ollama | `/api/tags`, `/api/show` e `/api/chat`, saída JSON e tokens reportados, filtros de metadados remotos. | Versão suportada, modelo instalado de execução local, carga fria, contexto e qualidade com hardware real. Conferir ausência de egress. [API Chat](https://docs.ollama.com/api/chat) · [Modo local](https://docs.ollama.com/faq) |
| OpenAI-compatible | Chat completions, catálogo, Bearer opcional, validação de JSON e `max_tokens`. | Teste por servidor e modelo. Algumas implementações exigem `max_completion_tokens` ou suportam somente subconjuntos de JSON. O adaptador atual exige o contrato que declara. [Referência de Chat](https://developers.openai.com/api/reference/resources/chat) |

## Skills

O inventário local usa os diretórios de skills configurados e `.agents/skills` do projeto. Guias de outros domínios e plugins externos não entram no fluxo padrão do produto.

| Tarefa | Guia |
| --- | --- |
| Go, PostgreSQL, migrations e Compose | `opswatch-go-foundation` e [operação self-hosted](SELF_HOSTED_RECOVERY.md). Use `architect` quando uma mudança justificar decisão arquitetural. |
| Autenticação, autorização, CSRF e sessão | `opswatch-auth-security` com [contrato](API_CONTRACT.md) e [segurança](SECURITY_REVIEW.md). |
| Checkpoints, cancelamento, custo e roteamento | `opswatch-durable-investigations`, ampliada com verificação da política por tentativa, preço no fio e testes de fallback. |
| Prometheus, Loki e Alertmanager | `opswatch-go-foundation` para persistência e [guia de observabilidade](OBSERVABILITY.md) para protocolos, allowlist, timeouts e fixtures. A skill de aerodesign com o mesmo nome não se aplica ao coletor. |
| React, TypeScript e design | Regras do [AGENTS.md](../AGENTS.md) e componentes existentes. Use `frontend-design` ou `impeccable` quando o recorte incluir evolução visual. |
| Testes e revisão | `e2e-testing` para navegador e `review` para conferir contrato, arquitetura e efeitos de regressão. Use [estratégia de testes](TESTING_STRATEGY.md) para seleção de suítes. |
| Documentação | Atualize os guias de cada subsistema, contrato e status conforme [AGENTS.md](../AGENTS.md). As instruções atuais cobrem esse fluxo sem criar uma skill genérica. |

Foram reutilizadas as três skills locais e as skills Review e E2E Testing. A lacuna de roteamento foi incorporada à skill durável existente.

## Preparação self-hosted

A gestão de contas, recuperação local e validação de 49 operações OpenAPI fecham as lacunas de provisionamento e cobertura inicial do contrato. A revisão da CI inclui build congelado em Node 24, Go 1.26.10, PostgreSQL 17, race detector, lint, OpenAPI, dois E2E, restore e scanner Trivy da imagem de runtime. O workflow continua aguardando a primeira execução hospedada.

| Avisos npm investigados | Cadeia e risco |
| --- | --- |
| GHSA-mrhx-c7xc-m3w5 | Zod 3.25.76 é direto em `lib/api-zod` e `lib/db`, chega ao Express legado e é dependência de desenvolvimento do sandbox. O frontend distribuído usa Zod 4.6.7 e o resolver compatível. [Advisory](https://github.com/advisories/GHSA-mrhx-c7xc-m3w5) |
| GHSA-27r3-jxmh-p828 | `body-parser` 2.3.0 chega via Express no servidor legado. O middleware afeta disponibilidade se esse servidor for exposto a corpos comprimidos. O binário Go e a imagem self-hosted não iniciam Express. [Advisory](https://github.com/advisories/GHSA-27r3-jxmh-p828) |
| GHSA-xjj6-f33q-929c, GHSA-4w7w-5xrc-9h26, GHSA-2m5v-pch6-74hx e GHSA-qrxm-fqhp-jwvm | `undici` 7.29.1 vem de `@scalar/json-magic` na cadeia de ferramentas Orval do OpenAPI legado. Os avisos abrangem descompressão, cache, TLS e renegociação. O runtime Go usa seu cliente HTTP. O risco permanece ao executar a geração legada com entradas ou destinos não confiáveis. [Advisories do Undici](https://github.com/nodejs/undici/security/advisories) |

O gate filtra os avisos por grafo do produto e conserva o relatório do workspace. A ausência no grafo selecionado não mede risco de ferramentas e artefatos adjacentes. Atualize e teste esses consumidores separadamente antes de distribuí-los. [Segurança](SECURITY_REVIEW.md)

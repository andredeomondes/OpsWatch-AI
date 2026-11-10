# Contrato HTTP

A API Go usa JSON. A especificação OpenAPI para os fluxos principais inclui papéis, cookies, campos de escrita e respostas. [OpenAPI do Go](openapi.yaml)

| Método e rota | Resposta |
| --- | --- |
| GET /api/healthz | 200 com `{"status":"ok"}` quando o processo responde. |
| GET /api/readyz | 200 com `{"status":"ok"}` após migração e com PostgreSQL acessível. 503 com código `database_unavailable` em falha. |
| GET /api/setup/status | 200 com `{"initialized":false}` antes do bootstrap e `true` quando persistido. 503 se a leitura falhar. |
| POST /api/setup/bootstrap | JSON `{name,email,password,bootstrapToken}`. 201 com a identidade e cookie. 403 por código inválido ou ausente no servidor. 409 se a instalação já foi concluída. |
| POST /api/auth/login | JSON `{email,password}`. 200 com identidade e um novo cookie. 401 por credenciais inválidas ou conta desativada. |
| GET /api/auth/session | 200 com `{id,name,email,role}` para Administrator, Member e Viewer. 401 por sessão ausente, revogada, expirada ou conta desativada. |
| POST /api/auth/logout | 204 sem corpo. Revoga a sessão apresentada e expira o cookie. Pode ser repetido. |
| GET /api/admin/users | Administrator. 200 com `[{id,name,email,role,enabled}]`. |
| POST /api/admin/users | Administrator. JSON `{name,email,role,password}`. 201 com a conta. 409 `email_in_use`. |
| PATCH /api/admin/users/{id} | Administrator. JSON com pelo menos um campo entre `role`, `enabled`, `password` e `revokeSessions:true`. 200 com conta atualizada. 409 `last_administrator`. A senha da própria conta usa a rota abaixo. |
| POST /api/auth/password | Qualquer papel autenticado. JSON `{currentPassword,newPassword}`. 204, invalida todas as sessões da conta e expira o cookie. 403 `invalid_credentials` para senha atual incorreta. |

As falhas operacionais usam `{"error":{"code":"...","message":"..."}}`. Respostas JSON usam `Cache-Control: no-store` e a API inclui `X-Request-ID`. Mutações do navegador exigem `Origin` igual a `OPSWATCH_ORIGIN`. As rotas de contas aceitam JSON de até 4 KiB. Bootstrap, login e troca da própria senha permitem oito tentativas iniciais por rota e cliente, com uma nova a cada seis segundos. O IP encaminhado é aceito apenas de peers configurados. O processo também limita operações Argon2id simultâneas. O limite responde 429 com `Retry-After`. O webhook autentica por Bearer.

O bootstrap exige senha de pelo menos 12 caracteres e cria a conta, o registro de instalação e a sessão na mesma transação. O cookie tem validade de oito horas e usa HttpOnly e SameSite Strict. Em HTTPS ele também usa Secure e prefixo `__Host-`. Só o digest do token é persistido. Mudanças de papel, estado, senha e revogação explícita invalidam sessões e tokens de recuperação. A API responde 401 sem sessão e 403 sem papel autorizado. Recuperação administrativa é uma operação do CLI. [Procedimento](SELF_HOSTED_RECOVERY.md)

## Observabilidade

| Método e rota | Contrato |
| --- | --- |
| GET /api/sources, GET /api/sources/{id} | Lista ou retorna fonte com `id,name,kind,endpoint,timeoutSeconds,enabled`. |
| POST /api/sources, PUT /api/sources/{id} | Cria ou edita fonte. O tipo `prometheus` ou `loki` é fixo após cadastro. |
| POST /api/sources/{id}/test | Consulta a API upstream. 200 com `{status:"connected",durationMs}` quando validada. |
| POST /api/sources/{id}/preview | Administrator e Origin obrigatório. Para uma fonte ativa, envie `{}` para obter até 20 nomes de métricas Prometheus ou labels Loki recentes. No Loki, envie `{labelName,labelValue}` para obter até cinco linhas com igualdade exata. Resposta 200 com `{names,logs}`; as duas listas podem estar vazias. A janela é de 15 minutos e as amostras não são persistidas. |
| GET /api/services, GET /api/services/{id} | Lista ou retorna serviço com `id,name,environment,description,archived,bindings`. |
| POST /api/services, PUT /api/services/{id} | Persiste serviço e vínculos transacionalmente. Cada vínculo usa `sourceId,kind,labelName,labelValue,metricName`. Para Loki, `metricName` é vazio. |
| PUT /api/services/{id}/archive | Recebe `{archived:boolean}` e retorna 204. |
| GET /api/services/{id}/telemetry | Recebe `kind=prometheus\|loki` e `range=15m\|1h\|6h\|24h`. Retorna `{metric,points:[{time,value}]}` com epoch em milissegundos ou `{logs:[{time,line}],limitReached}` com horário RFC3339. |

As leituras exigem sessão. Alterações e testes de conexão exigem Administrator e a origem configurada. A API distingue recurso ausente (404), fonte desativada ou serviço arquivado (409), destino recusado (422), falha upstream (502), concorrência excedida (503) e timeout (504). [Configuração e limites](OBSERVABILITY.md)

## Alertmanager e incidentes

| Método e rota | Contrato |
| --- | --- |
| POST /api/webhooks/alertmanager | Notificação Alertmanager v4 com `Authorization: Bearer`. 200 com `{applied,ignored,truncated,firstAlertId?}` após commit. 401 sem credencial válida, 400 por payload inválido, 413 acima de 256 KiB, 415 por tipo incorreto e 503 quando desativado, ocupado ou indisponível. |
| GET /api/alerts, GET /api/alerts/{id} | Lista ou detalhe de ocorrências normalizadas. A lista aceita `incidentId` para mostrar os alertas associados. |
| GET /api/alerts/settings, PUT /api/alerts/settings | Administração de `{serviceLabel,environmentLabel,groupBy,mappings}`. Cada mapping recebe `{value,environment,serviceId}`. GET inclui `enabled` e `url`. PUT retorna 204. |
| POST /api/alerts/test | Administrator. 200 com o ID da ocorrência de teste persistida, sem incidente associado. |
| GET /api/incidents, GET /api/incidents/{id} | Lista ou detalhe persistido. O detalhe inclui `allowedStatuses`. |
| GET /api/incidents/{id}/history | Histórico com ator, tipo, descrição, horário e referência ao alerta quando aplicável. |
| GET /api/incidents/assignees | Lista de membros e administradores ativos para atribuição. |
| PUT /api/incidents/{id}/status | Recebe `{status}`. 204 se aceito ou se já estava no estado solicitado. 409 para transição inválida ou grupo ocupado. |
| PUT /api/incidents/{id}/assignee | Recebe `{assigneeId:number\|null}`. 204 se aceito. |
| POST /api/incidents/{id}/notes | Recebe `{note}` com texto de até 4000 bytes. 204 se aceito. |

Listas de alertas, incidentes e histórico retornam `{items,nextBefore}`, com até 50 itens e cursor opcional `before`. Alertas e incidentes exigem sessão para leitura. Administrator e Member podem gerenciar incidentes. Somente Administrator configura ou testa ingestão. Mutações por sessão exigem a origem configurada. O webhook usa credencial de máquina independente da sessão.

## Confiabilidade operacional

| Método e rota | Contrato |
| --- | --- |
| GET /api/alerts?unlinked=true | Lista ocorrências sem serviço, excluindo testes. Alertas incluem `associationReason` e `link`, preenchido com ator, método e horário do vínculo reprocessado. |
| PUT /api/alerts/{id}/association | Administrator ou Member. Recebe `{serviceId:number\|null}`. Use null para os mapeamentos atuais. 200 com alerta atualizado ou motivo remanescente. Repetir o mesmo vínculo é idempotente. Um destino diferente em alerta já vinculado retorna 409. |
| GET /api/alerts/diagnostics | Administrator. Retorna último envio autenticado e aceito, totais cumulativos desde a migração, contagem atual sem vínculo e falhas registradas em 24 horas. |
| GET /api/settings/retention, PUT /api/settings/retention | Administrator. Política `{enabled,alertDays,deliveryDays,notificationDays}`. Prazos aceitam 0 para preservar ou 7–3650 dias. PUT exige todos os campos e retorna a política salva. |
| GET /api/settings/retention/audit | Administrator. Histórico paginado com ator, horário, mudança de política, contagens por lote ou falha. |
| GET /api/notifications | Sessão. Lista paginada de notificações compartilhadas ou endereçadas à conta, com estado de leitura individual. |
| PUT /api/notifications/{id}/read | Sessão. 204 para notificação visível, inclusive em repetição. 404 para ID ausente ou privado de outra conta. |

O reprocessamento só abre ou atualiza incidente se o alerta ainda estiver ativo. A associação de ocorrência resolvida registra o serviço e a auditoria. Quando um alerta foi removido pela retenção, o webhook ignora ocorrências desconhecidas cujo início seja anterior ou igual ao maior início expurgado. Ocorrências ainda armazenadas continuam sendo processadas normalmente.

## Investigações

| Método e rota | Contrato |
| --- | --- |
| POST /api/investigations | Recebe `{incidentId}`. Administrator ou Member. 201 com `{id}` quando criada e 200 com o ID ativo para repetição. |
| GET /api/investigations | Lista paginada. Aceita `incidentId` e `before`. |
| GET /api/investigations/{id} | Estado, etapa atual com índice zero, solicitante, tentativas, código de erro e timestamps. |
| GET /api/investigations/{id}/progress | Checkpoints confirmados com etapa, versão do esquema, resumo e horário. |
| GET /api/investigations/{id}/events | Histórico paginado, com etapa, evento, ator e horário. |
| GET /api/investigations/{id}/evidence | Catálogo de referências e amostras redigidas, com fonte e janela. |
| GET /api/investigations/{id}/analysis | `{report,attempts}`. O relatório v1 é nulo até a gravação. Tentativas registram rota, modelo solicitado e efetivo, reservas, tokens reportados, estimativa, resultado, cooldown e indicação de fallback ou envio externo. |
| POST /api/investigations/{id}/cancel ou /resume | Administrator ou Member. 204 se aceito e 409 para transição inválida. |
| GET e PUT /api/investigations/privacy | Administrator. Política `{localOnly,allowExternal}` com opções mutuamente exclusivas quando local-only está ativo. |
| GET /api/investigations/privacy/audit | Administrator. Histórico paginado de mudanças, decisões de preparação e autorizações de tentativas externas. |

## Configuração da IA

Estas rotas exigem Administrator e sessão válida. Operações POST e PUT passam pela proteção de origem da aplicação. Chaves são campos de escrita e o retorno contém somente `hasKey`.

| Endpoint | Contrato |
| --- | --- |
| GET /api/ai/providers | Provedores cadastrados, modelo, prioridade, ativação, compatibilidade verificada, preço e versão. |
| POST /api/ai/providers | Cria a rota com `name,kind,endpoint,model,enabled,priority,jsonConfirmed,freeConfirmed,inputPrice,outputPrice` e `apiKey` quando aplicável. Retorna 201. |
| PUT /api/ai/providers/{id} | Atualiza com a mesma estrutura e a `version` lida. Uma chave vazia mantém a anterior quando o destino e o tipo continuam iguais. Retorna 409 em caso de edição concorrente. |
| POST /api/ai/providers/{id}/models | Consulta catálogo real. |
| POST /api/ai/providers/{id}/test | Verifica conexão e compatibilidade do modelo selecionado e retorna a configuração atualizada. |
| GET e PUT /api/ai/settings | Estratégia, seleção manual, permissões de custo e limites. O campo `maxSpendMicros` usa micros de dólar. |
| GET /api/ai/attempts | Histórico paginado entre investigações com cursor `before`. |

O catálogo e a verificação externa retornam 403 quando a política bloqueia o destino. Falhas de provedor usam códigos sanitizados como `rate_limited`, `invalid_key`, `incompatible`, `network` e `timeout`. [Configuração e preços](AI_ROUTING.md)

As leituras exigem sessão e as mutações validam a origem. O estado `Waiting for Provider` significa que a coleta terminou com evidências prontas. [Estados, checkpoints e limites](INVESTIGATION_LIFECYCLE.md)

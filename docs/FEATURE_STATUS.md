# Auditoria funcional

| Área | Estado encontrado | Integração necessária |
| --- | --- | --- |
| `/`, `/setup` | Redireciona sempre ao wizard. Zod valida dados do admin no navegador. Avançar não cria conta. Fontes e IA usam teste simulado. | Bootstrap transacional, configuração persistida, etapas opcionais e diagnósticos reais. |
| `/overview`, `/services`, `/services/:id` | Catálogo, charts e eventos vêm de fixtures. Filtros são locais. Detalhe inválido pode mostrar o primeiro serviço. | Serviços persistidos, telemetria real e 404 por ID. |
| `/incidents`, `/incidents/:id` | Atribuição e status se perdem ao recarregar. Detalhes cruzam estado local e fixtures. IDs inválidos podem abrir outro incidente. | CRUD autorizado, histórico e transições. |
| `/investigations`, `/investigations/:id` | Relatório e evidências pré-carregados. Progresso e follow-up simulados; nenhuma fila ou checkpoint. | Execução durável, evidência validada e atualização de estágios. |
| `/data-sources`, `/data-sources/new`, `/data-sources/:id` | Criação, edição, remoção e diagnósticos em memória. | CRUD, credenciais cifradas e adapters com validação. |
| `/alerts`, `/alerts/:id`, `/alerts/settings`, `/activity` | Alertas e atividade são fixtures. Preferências são locais. IDs de alerta inválidos podem abrir outro alerta. | Webhook, deduplicação, trilha de auditoria e preferências persistidas. |
| `/settings/:section` | Usuários, papéis, segurança, notificações, IA e ações de diagnóstico são locais ou exibem avisos. | Sessão, autorização, configurações, provedores e auditoria. |
| Navegação global e rota desconhecida | Busca local, usuário exemplificado, notificações por toast e tela 404 geral. Acesso direto ao workspace dispensa sessão. | Busca sobre dados reais, identidade da sessão e proteção de rotas. |

O baseline passou no typecheck do frontend. O build nativo Windows esbarrou no binário opcional Rollup ausente no lockfile. Não foram encontrados scripts de lint ou suítes de teste versionadas. O Compose está instalado, mas o daemon local não estava ativo durante a auditoria.

## Estado após o primeiro recorte

O frontend preserva as telas de demonstração e exibe a marca monocromática aprovada. Typecheck e build passaram em Linux com o lockfile congelado. O build emitiu aviso de tamanho do bundle.

O Compose local iniciou a API Go e o PostgreSQL. Liveness, readiness e estado de setup responderam pela porta local. A API voltou a ler o estado após reiniciar. O teste com PostgreSQL confirmou que duas execuções concorrentes da migração são seguras e que uma reaplicação preserva o estado de instalação. Os testes HTTP e o go vet passaram.

## Estado após autenticação e onboarding

| Área | Estado atual |
| --- | --- |
| Instalação real | O wizard em `/setup` consulta o estado real, informa quando a instalação está incompleta e cria o primeiro administrador via API. A criação da conta, a instalação e a primeira sessão são atômicas. A interface mostra espera, erros da API e confirmação. |
| Sessão | Login e logout reais. Sessões com validade de oito horas persistem no PostgreSQL e são revogadas no logout. A interface encaminha para login quando o servidor não encontra uma sessão válida. |
| Permissões | O backend permite consultar a própria sessão aos três papéis e limita `/api/admin/users` a Administrator. Criação e administração de contas adicionais e recuperação de senha ainda estão pendentes. |
| Navegação | A visão geral real mostra a identidade autenticada e a ausência de fontes. O bundle de demonstração é carregado somente em `/demo`, com indicação visível e sem fallback automático. IDs inválidos de serviço, incidente, investigação, fonte e alerta mostram um estado de recurso não encontrado na demonstração. |
| Operação | O Docker Compose serve React e API Go na mesma origem. Conectores, cadastro real de serviços, incidentes, alertas e investigações continuam pendentes. |

O typecheck e o build Linux passaram, assim como `go vet` e os testes Go com PostgreSQL real. A suíte cobriu bootstrap concorrente, código de instalação, origem, limite de tentativas, permissões, expiração e revogação. O smoke test no navegador cobriu indisponibilidade da API, recuperação, criação do administrador, cookie HttpOnly, sessão após reinício, logout, login, isolamento da demonstração e os cinco tipos de ID inválido.

## Estado após observabilidade

| Área | Estado atual |
| --- | --- |
| Fontes de dados | Cadastro persistente, edição, desativação e teste de conexão real de Prometheus e Loki. Destinos e credenciais são configurados pelo operador. |
| Serviços | Cadastro, edição, listagem, arquivamento e reativação no PostgreSQL. Um vínculo por provedor, com seletor por label e métrica configurável para Prometheus. |
| Detalhe do serviço | Gráfico Prometheus e logs Loki consultados pelo Go. Períodos de 15 min a 24 h, atualização manual, estados independentes de erro e ausência de dados. |
| Autorização | Administrator configura e testa fontes. Todos os papéis autenticados podem ler o catálogo e a telemetria. A demonstração permanece em `/demo`. |
| Pendente | Descoberta automática de labels e métricas, consultas avançadas, paginação de logs, alertas, incidentes e investigações. |

Validação concluída com testes Go de autenticação, migrações e catálogo em PostgreSQL real, testes dos adapters em servidores HTTP simulados, `go vet`, typecheck, build Linux e Playwright com Prometheus e Loki reais. O Compose foi testado com um volume novo após ajustar o health check do PostgreSQL para TCP. [Guia de observabilidade e testes](OBSERVABILITY.md)

## Estado após integração de alertas e incidentes

| Área | Estado atual |
| --- | --- |
| Ingestão | Webhook Alertmanager v4 protegido por bearer token. Alertas firing e resolved persistidos com deduplicação por fingerprint e início. Lotes inválidos não são aplicados. |
| Configuração | Tela guiada para URL, autenticação, mappings e agrupamento. O diagnóstico grava um alerta marcado como teste, sem abrir incidente. |
| Incidentes | Abertura e agrupamento transacionais por serviço. A última resolução leva o grupo a Resolved. Status, atribuição, notas, fechamento e reabertura têm regras no servidor e histórico auditável. |
| Interface | Listas, detalhes e timeline consultam a API real. A demonstração permanece em `/demo`. |
| Pendente | Retenção de alertas, múltiplas credenciais de ingestão, notificações e investigações. |

Passaram a suíte Go com PostgreSQL real, `go vet`, typecheck, build Linux e os E2E. O cenário de incidentes enviou dois alertas a um Alertmanager real e verificou o webhook, agrupamento, resolução parcial e final, atualização de status, responsável, notas e persistência após reiniciar Go e PostgreSQL. O cenário anterior de Prometheus e Loki também passou. [Configuração e troubleshooting](OBSERVABILITY.md#conectar-alertmanager)

## Estado após confiabilidade operacional

| Área | Estado atual |
| --- | --- |
| Retenção | Configuração por tipo, pausada por padrão, com job periódico e auditoria de configuração e execução. Exclui até 250 registros por tipo por rodada. Incidentes, histórico e alertas ativos, associados ou protegidos são preservados. |
| Alertas sem serviço | Filtro e motivos de diagnóstico. Administrator e Member podem vincular a um serviço ou aplicar os mapeamentos atuais. Administrator pode cadastrar o serviço no fluxo. Associação auditável e idempotente. |
| Diagnóstico | Última entrega autenticada e aceita, contadores cumulativos, estoque sem vínculo e falhas registradas nas últimas 24 horas. |
| Notificações | Criação, atribuição, alterações de status e falhas de integração. Leitura por conta. Slack, Discord e e-mail seguem pendentes. |
| Investigator | Identidade, serviços, conectores limitados, incidentes, timeline e proteção de alertas estão disponíveis. Fila durável, checkpoints, catálogo de evidências e política de redação e envio ainda estão pendentes. |

Passaram `go test` com PostgreSQL real, `go vet`, typecheck e build Linux. O E2E usou Alertmanager real para diagnosticar e associar alertas, verificar a caixa interna e confirmar que o job, ao reiniciar, expurgou os registros de teste elegíveis e preservou evidências e vínculos.

## Estado do AI Investigator

| Área | Estado atual |
| --- | --- |
| Investigação | Criação persistente e idempotente por incidente ativo. Lista, detalhe, progresso, histórico, evidências, cancelamento e retomada na API e no frontend. |
| Fila | Um ou dois leases ativos por banco, controle de versão, recuperação, backoff e reserva transacional de tentativas de análise. |
| Evidência | Sete checkpoints de coleta preservados e um oitavo checkpoint para relatório. Janela estável, amostras redigidas e proteção de alertas contra retenção. |
| Privacidade | Local-only por padrão, destinos autorizados, credenciais cifradas, autorização administrativa e registro de tentativas externas. |
| Provedores | OpenRouter, Gemini, Ollama e OpenAI-compatible. Configuração real, catálogo, verificação, estratégias Manual, Free First, Local First e Custom Priority, limites e fallback. |
| Relatório | Resumo, fatos, hipóteses, riscos, recomendações, limitações e links para evidências. Validação v1 no Go. Histórico mostra modelo, cooldown, fallback e custo estimado. |
| Limites atuais | Chamadas HTTP testadas com mocks de todos os adaptadores. Custos estimados e geração sem streaming. A validação do modelo depende da implementação do provedor e dos dados disponíveis. |

Passaram `go test` com PostgreSQL real, `go vet`, typecheck e build Linux. No E2E de análise, o Alertmanager abriu um incidente, o Go persistiu as evidências, um endpoint de teste retornou 429 e o fallback produziu o relatório após reinício durante a análise. Um segundo reinício preservou o resultado e o histórico exibido no navegador. [Ciclo](INVESTIGATION_LIFECYCLE.md) · [E2E reproduzível](AI_ROUTING.md)

## Auditoria de engenharia

| Área | Estado |
| --- | --- |
| Segurança | Limites de autenticação isolados por peer e rota, teto OpenRouter por requisição, Go 1.26.10 e Zod corrigido no app. |
| Diagnóstico | Request ID, log estruturado de rotas e resumo periódico da fila, falhas e latência das investigações. |
| Qualidade | Pipeline GitHub Actions definido para integração PostgreSQL, race detector, lint, vet, dependências, build, E2E e restore. A execução hospedada depende da publicação da branch. |
| Self-hosted | Container Go restrito, desligamento coordenado e roteiro de HTTPS e atualização. Backup e restore passaram em PostgreSQL isolado, com login e leitura de relatório na base restaurada. |
| Pendências para externos | Ciclo suportado de contas, HTTPS e carga em ambiente representativo, OpenAPI do Go e validação com contas externas de IA. |

[Auditoria técnica](QUALITY_AUDIT.md) · [Revisão de segurança](SECURITY_REVIEW.md) · [Estratégia de testes](TESTING_STRATEGY.md) · [Operação self-hosted](SELF_HOSTED_RECOVERY.md)

## Preparação self-hosted

- O administrador gerencia contas, papéis, estados, senhas e revogação. A conta autenticada troca a própria senha. O PostgreSQL protege o último administrador.
- A recuperação administrativa usa o CLI local com token temporário de uso único e auditoria.
- A configuração opcional de HTTPS inclui referência Nginx, confiança explícita por IP do proxy, proteção de cabeçalhos encaminhados e guia de VPS.
- A especificação Go cobre 49 operações prioritárias. O workflow inclui registro e sintaxe, E2E de IA e contas, restore e scanner de imagem.
- O ensaio isolado validou 100 jobs pendentes, 1.008 checkpoints, restauração de credencial cifrada e login HTTPS na base restaurada.
- Permanecem a primeira execução hospedada, o piloto em VPS com certificado real, a validação das APIs externas de IA e o ajuste de operação para volumes maiores.

[Recuperação](SELF_HOSTED_RECOVERY.md) · [OpenAPI](openapi.yaml) · [Auditoria](QUALITY_AUDIT.md)

## Compatibilidade e laboratório de IA

- Configuração de IA inclui seleção de modelos descobertos, orientação de fallback por prioridade, distinção de custo e roteiro para incidentes sintéticos.
- OpenRouter distingue schema nativo de modo objeto JSON. Gemini considera a espera estruturada do provedor. Ollama usa schema com referências limitadas às evidências enviadas. A validação Go continua obrigatória.
- Os mocks exercitam 429, timeout, recuperação, relatório único e esgotamento após modelo indisponível e JSON inválido.
- Inferência real validada diretamente e no E2E, do Alertmanager ao navegador, no Ollama 0.40.16 e na API compatível do mesmo servidor via TLS local. As APIs externas OpenRouter e Gemini aguardam credenciais de teste e autorização de tráfego.

[Matriz e reprodução do laboratório](AI_PROVIDER_VALIDATION.md)

## Primeiro incidente e configuração guiada

- O Compose opcional inclui API sintética, Prometheus, Loki e Alertmanager. Os cenários de latência, HTTP 500 e dependência retornam à operação normal após 90 segundos. Somente o OpsWatch publica uma porta, em loopback.
- A visão geral orienta a configuração inicial. As fontes oferecem teste real, prévia com limites e diagnóstico. No relatório, referências abrem as evidências e os detalhes de checkpoints e provedores ficam expansíveis.
- O E2E passou no Docker Desktop para Windows com containers Linux amd64. Verificou os quatro cenários HTTP, as prévias, o alerta real, a associação ao serviço, o relatório gerado com IA simulada, a resolução do incidente e a preservação do relatório, das evidências e dos oito checkpoints após reiniciar o PostgreSQL e o OpsWatch. O workflow da CI inclui esse cenário.
- A variante do E2E com Ollama 0.40.16 em CPU descobriu `qwen2.5:0.5b` e coletou alerta, métricas e logs reais. A inferência atingiu o timeout e o relatório permaneceu pendente.

[Guia de primeira utilização](FIRST_INCIDENT.md) · [Observabilidade](OBSERVABILITY.md)

## Candidata self-hosted 0.1.0-rc.1

- Perfil CPU medido com Ollama 0.40.16, Qwen 0.5B e SmolLM2 135M. A geração explica o timeout histórico. O E2E completo com Qwen e limite de 768 tokens respondeu em 28,9 s, mas atingiu o teto e foi rejeitado. O E2E com IA simulada passou.
- Rajadas locais com quatro clientes registraram zero erros em 66 chamadas. Seis investigações produziram um relatório cada após reinício. A falha induzida por timeout manteve sete checkpoints, e o aviso foi verificado em Chromium.
- O ensaio de recuperação restaurou 1.002 investigações, 1.015 checkpoints e um relatório. A suíte Linux com PostgreSQL verificou recuperação da credencial cifrada. O Compose de piloto e a sintaxe do Nginx foram verificados localmente.
- A primeira CI hospedada passou no SHA `b5007de30b743e8cc2198995061b69d3f2ae5abe`. O piloto com certificado público, o ensaio com dados representativos de produção e a confirmação dos termos de distribuição permanecem pendentes.

[Perfil local](LOCAL_AI_PROFILE.md) · [Carga e recuperação](RC_LOAD.md) · [Notas e checklist](RELEASE_CANDIDATE.md)

## Piloto de recuperação

O ensaio local em dois projetos e volumes independentes restaurou 1.003 incidentes e investigações e 1.022 checkpoints. Login pelo proxy TLS de teste, leitura dos registros e retomada de um job produziram um relatório único, preservando os checkpoints anteriores. O RTO local medido até uso foi 29,468 s, com imagens e certificado de teste disponíveis. HTTPS público, firewall da VPS e upgrade/rollback entre versões seguem sem ensaio adequado. [Matriz e reprodução](PILOT_VALIDATION.md)

A consolidação acrescentou verificação do volume e PostgreSQL da origem, recusa de volumes preexistentes no destino, conferência das imagens dos containers e parada automática das fixtures. O E2E passou novamente, com 29,547 s até uso. A revisão de licenças identificou titularidade ainda não confirmada e três plugins Replit sem licença identificada nos pacotes instalados. [Licenciamento](LICENSING_REVIEW.md)

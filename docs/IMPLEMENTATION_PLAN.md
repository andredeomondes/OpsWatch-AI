# Plano de implementação

Fonte de requisitos: OpsWatch AI Full-Stack Engineering Master Prompt v2.

1. **Fundação real.** 1A concluiu servidor Go, liveness, readiness, estado persistido, migração e Compose local. 1B concluiu bootstrap transacional com segredo do operador, Argon2id, login, logout, sessões, autorização e limite de tentativas. 1C conectou o layout do wizard à API, isolou a demonstração em `/demo` e passou a servir o React compilado pelo Go. A instalação fica pronta para login após criar o administrador. Cadastro de outras contas, recuperação de senha, configuração adicional da instância e etapas de integração real ainda estão pendentes.
2. **Observabilidade.** Entregues fontes Prometheus e Loki, diagnóstico de conexão, prévia de métricas, labels e logs, gestão de serviços e consultas limitadas. Vinculação automática de serviços, paginação de logs, Grafana e CloudWatch permanecem pendentes.
3. **Incidentes e confiabilidade operacional.** Entregues webhook autenticado do Alertmanager, deduplicação, associação e agrupamento transacionais, timeline e gestão de incidentes. O recorte operacional acrescenta retenção opt-in por tipo, reprocessamento de alertas sem serviço, diagnóstico de entregas e notificações internas. Múltiplas credenciais e canais externos ficam pendentes.
4. **Provedores de IA.** Entregues OpenRouter, Gemini, Ollama e OpenAI-compatible, descoberta, credenciais cifradas, verificação e configuração de privacidade.
5. **Investigações.** Entregues fila PostgreSQL, leases, recuperação, evidências limitadas e relatório estruturado com oito etapas. A análise reserva orçamento e usa quatro estratégias de roteamento, fallback autorizado e auditoria de privacidade.
6. **Experiência guiada.** Entregues percurso inicial na visão geral, exemplos copiáveis, prévia de fontes e Investigator com fatos, hipóteses e detalhes expansíveis. O laboratório opcional exercita métricas, logs, Alertmanager e relatório. Preferência por usuário e mapas de dependências ficam pendentes. [Guia do primeiro incidente](FIRST_INCIDENT.md)
7. **Validação do produto.** E2E do bootstrap ao relatório, com fallback após 429 e reinício durante a análise. Esgotamento, privacidade e orçamento cobertos na suíte Go. O recorte de qualidade acrescenta CI, diagnóstico interno, atualização de dependências, migração com fixture histórica e ensaio isolado de backup e recuperação.
8. **Preparação para usuários externos.** Priorize onboarding de contas com recuperação e revogação, validação de HTTPS e limites no proxy, restauração com base representativa e teste de cada provedor real com telemetria sintética e orçamento aprovado. Complete cobertura OpenAPI conforme os contratos evoluírem. [Auditoria e riscos](QUALITY_AUDIT.md)

O aceite de cada recorte inclui testes do backend, typecheck e build quando há impacto no React, além de verificar a transição do fluxo pela API e UI quando ambas estiverem conectadas.

## Skills

E2E Testing apoia os fluxos no navegador. Os guias locais de fundação Go, segurança e investigações duráveis ficam em `.agents/skills`. O guia existente de investigações duráveis continua sendo a referência para leases, checkpoints e recuperação. [Roteamento e provedores](AI_ROUTING.md)

## Antes do piloto externo

Gestão de contas, recuperação CLI, confiança explícita em proxies, backup com credenciais cifradas e cobertura OpenAPI inicial integram o recorte self-hosted. Antes do piloto, rode a CI hospedada, exercite certificados e firewall no VPS alvo, defina janelas de backup e restauração e valide provedores com tráfego sintético autorizado. Mantenha local-only no piloto que dispensar endpoints externos. [Roteiro de instalação e restore](SELF_HOSTED_RECOVERY.md)

A revisão dos contratos de IA corrigiu a seleção de formato no OpenRouter e o backoff do Gemini. O laboratório confirmou descoberta e geração com relatório v1 no Ollama e na API compatível do mesmo servidor local. O próximo recorte de validação usa contas isoladas autorizadas para confirmar a descoberta e as cotas reais do OpenRouter e do Gemini, com orçamento zero e evidências sintéticas. [Validação dos provedores](AI_PROVIDER_VALIDATION.md)

Antes da primeira release pública, execute o laboratório e a CI em um runner limpo, valide o piloto HTTPS com firewall e limites sob carga e confirme restauração e atualização com dados representativos. Para oferecer o laboratório com inferência real como caminho de referência, confirme um perfil de modelo e hardware que conclua a investigação com alerta, métricas e logs. As chamadas de OpenRouter e Gemini continuam pendentes para uma release que anuncie suporte validado a esses provedores.

## Candidata local

A versão `0.1.0-rc.1` tem roteiro de VPS, backup e rollback, perfil de inferência CPU e ensaio de carga e recuperação. Os testes locais sustentam revisão da candidata. A próxima etapa depende de aprovação para executar a CI no GitHub e realizar o piloto no VPS. [Notas da candidata](RELEASE_CANDIDATE.md) · [Roteiro VPS](PILOT_VPS.md) · [Carga local](RC_LOAD.md)

A primeira CI hospedada passou e o PR #1 permanece em draft. O piloto local confirmou restauração em volume separado e retomada do job atrás do Nginx com certificado de teste. O próximo marco depende de uma VPS e domínio autorizados e de versões apropriadas para ensaiar upgrade e rollback. [Matriz de aprovação](PILOT_VALIDATION.md)

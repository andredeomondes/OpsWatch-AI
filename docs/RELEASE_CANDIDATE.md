# OpsWatch AI 0.1.0-rc.1

Candidata de revisão self-hosted. A versão de referência fica em [VERSION](../VERSION). O escopo inclui instalação local, observabilidade, incidentes, Investigator, laboratório e recuperação. [Changelog](../CHANGELOG.md) · [Instalação local](LOCAL_DEVELOPMENT.md) · [Piloto VPS](PILOT_VPS.md)

## Primeira execução hospedada

1. Em `dev/opswatch-foundation`, confira `git status --short --branch` e revise os arquivos novos e modificados. Inclua deliberadamente código, documentação, assets e testes necessários. Exclua segredos, arquivos temporários, dumps e logs locais. Crie o commit candidato e anote seu SHA.
2. Depois da aprovação explícita de publicação da branch, o operador executa `git push -u origin dev/opswatch-foundation` e abre um pull request em modo rascunho para a branch padrão. O evento `pull_request` executa o workflow **Quality**. Se o GitHub solicitar aprovação para o run, um mantenedor deve revisá-lo. Essa é a primeira rota quando o workflow ainda está ausente da branch padrão.
3. Quando o workflow já estiver na branch padrão, um mantenedor pode executar `gh workflow run quality.yml --ref dev/opswatch-foundation`. Em ambos os casos, use `gh run list --workflow quality.yml --branch dev/opswatch-foundation` e `gh run watch RUN_ID --exit-status`. Confirme o SHA exibido e revise os jobs e o artefato de auditoria. [Execução manual do GitHub Actions](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow)

A primeira execução hospedada passou nos jobs backend e frontend para o SHA `b5007de30b743e8cc2198995061b69d3f2ae5abe`. O [PR #1](https://github.com/andredeomondes/OpsWatch-AI/pull/1) está em draft. [CI validada](https://github.com/andredeomondes/OpsWatch-AI/actions/runs/42911192078)

Os ensaios posteriores do piloto são locais e usam a mesma candidata em duas instalações isoladas. [Reprodução e limites](PILOT_VALIDATION.md)

A consolidação revisou o isolamento dos volumes, a recusa de projetos reutilizados, a comparação das imagens em execução e a parada automática dos containers de fixture em sucesso ou falha. Os volumes e dumps sintéticos são preservados para revisão. O E2E do piloto passou, e sua repetição com os mesmos projetos foi recusada sem alterar os recursos.

O commit técnico de consolidação é `5aef18990c478fec951785bc195b157a9121e877`. Sua matriz registra testes Go e vet, race detector com PostgreSQL, typecheck, lint, build Linux, Compose, Nginx e E2E local do piloto aprovados. HTTPS público, upgrade entre versões e inferência local não foram repetidos neste recorte por falta de ambiente apropriado ou por estarem fora das alterações. O SHA publicado no topo do PR e o resultado hospedado ficam nos [checks do PR #1](https://github.com/andredeomondes/OpsWatch-AI/pull/1/checks).

## Verificação local

Go, race detector Linux com PostgreSQL, vet, lint, typecheck, build Linux, Compose e os E2E com IA simulada passaram. A recuperação restaurou 1.002 investigações, 1.015 checkpoints, 100 jobs pendentes e um relatório. A suíte confirmou a recuperação da credencial cifrada com a chave original. O ensaio de carga e a validação do Nginx foram locais. [Carga e recuperação](RC_LOAD.md)

## Limitações e aceite

- A inferência local depende de modelo, memória, contexto e latência. O caminho padrão de E2E usa IA simulada. O ensaio histórico de Qwen2.5:0.5b em CPU excedeu o timeout com geração longa. Consulte as medições do [perfil local](LOCAL_AI_PROFILE.md).
- A validação de contas reais OpenRouter e Gemini segue pendente. O escopo de piloto local-only independe dessas contas.
- O ensaio de carga é limitado e local. Execute um piloto autorizado com HTTPS real e dados representativos antes de ampliar a exposição.
- O campo MIT no manifest é histórico. A adoção de licença aberta foi adiada. O proprietário declarou a criação da marca e os avisos do frontend foram conferidos. A origem de eventuais trechos externos e do favicon SVG legado permanece inconclusiva. [Revisão de licenciamento](LICENSING_REVIEW.md)

## Consolidação para o beta

O [PR #1](https://github.com/andredeomondes/OpsWatch-AI/pull/1) recebeu por avanço normal os commits atômicos desde `991c55c`. O [README](../README.md) registra o início local em Bash e PowerShell e mostra capturas reais do laboratório com dados sintéticos. A investigação das capturas usa IA simulada.

- Go e vet passaram no host e em Linux com PostgreSQL isolado. Typecheck, lint, sintaxe dos E2E, rotas OpenAPI e build Docker Linux passaram. A imagem manteve o HTML dos 35 avisos do frontend.
- Passaram os E2E do primeiro incidente, de contas e do Investigator com IA simulada, incluindo persistência após reinício. Na fixture de IA, o restore recuperou 1.002 incidentes e investigações, 1.015 checkpoints, 100 jobs pendentes e um relatório. A credencial cifrada restaurada passou na suíte Go. O ensaio foi refeito com a fixture correta e entrada LF depois de uma tentativa local usar a fixture do laboratório e outra encontrar quebras CRLF.
- A allowlist ativada recusou rotas privadas com 403, manteve ACME em HTTP e permitiu login, sessão HTTPS, demo, assets e avisos após incluir o IP de teste. Um listener IPv6 isolado também recusou um cliente fora da lista com cabeçalho encaminhado informando um IPv4 permitido. O perfil não usa esses cabeçalhos como identidade. O proxy sobrescreve o encaminhamento ao Go, que mantém sua configuração explícita de peers confiáveis.
- A primeira execução hospedada apontou GO-2026-6859 em Go 1.26.10. O commit `67b71f2` alinhou o módulo, o Dockerfile e o teste de restore a Go 1.26.11. O build corrigido manteve os hashes do frontend. Os arquivos LICENSE e PATENTS do Go coincidiram com os textos já coletados. Go, vet, govulncheck e o E2E privado foram repetidos com a versão corrigida. [Primeira execução](https://github.com/andredeomondes/OpsWatch-AI/actions/runs/42991387837)
- O Compose padrão permanece igual. O Compose base e os sete overrides resolveram com portas publicadas em loopback. O PostgreSQL de teste do job `backend` também passou a usar loopback. A varredura Gitleaks do lote enviado não encontrou segredos.

A execução hospedada [Quality 42992288625](https://github.com/andredeomondes/OpsWatch-AI/actions/runs/42992288625) passou no SHA `67b71f26c5786211b839a84ef92f0fad97d15314`.

| Job | Resultado | Cobertura |
| --- | --- | --- |
| backend | Aprovado em 2m34s | Workflow, formatação, vet, PostgreSQL, migrations, race detector e govulncheck |
| frontend | Aprovado em 5m16s | Instalação congelada, typecheck, lint, auditoria, build Linux, navegador, restauração, laboratório e scanner da imagem |

O SHA acima identifica a candidata técnica. O commit documental que registra a execução conserva a mesma árvore de código e workflow. Os checks do topo da branch ficam no [PR #1](https://github.com/andredeomondes/OpsWatch-AI/pull/1/checks).

## Checklist do beta fechado

O proprietário opera a instância privada e os convidados usam o navegador. O piloto não entrega o repositório ou imagens Docker e não envolve cobrança, SaaS ou multitenancy. [Procedência do piloto](PROVENANCE_REVIEW.md)

### Atendidos no artefato e nos ensaios locais

- [x] Remover dependências Replit legadas e preservar a arquitetura self-hosted.
- [x] Disponibilizar os 35 avisos do JS/CSS e a referência Inter em `/third-party-licenses.html`. A imagem local corresponde ao HTML validado por HTTP no E2E anterior. [Validação](PROVENANCE_REVIEW.md#entrega-verificada-dos-avisos-do-frontend)
- [x] Conferir os seis PNGs entregues contra os blobs de `e803655` e registrar a declaração do proprietário separadamente.
- [x] Resolver os perfis Compose base, laboratório, piloto e overrides E2E de incidentes, observabilidade, recuperação e IA local. As portas publicadas usam loopback. PostgreSQL, Prometheus e Loki do laboratório ficam sem publicação de portas.
- [x] Verificar o lote de preparação, de `959d2a6` a `67b71f2`. Gitleaks não reportou segredos nos commits enviados. O único alerta em todo o histórico local aponta para a chave determinística de cifragem da fixture da CI, conferida como valor de teste. A busca por nomes sensíveis nas alterações não encontrou .env, chaves, dumps ou bancos versionados no lote.

### Pendências técnicas na instância alvo

- [ ] Ativar a allowlist HTTPS do perfil opcional e verificar HTTPS público, firewall, upstream e restrição a convidados no host autorizado. A proteção de todas as rotas, ACME, login, sessão e avisos passaram com certificado local. Verificar a configuração do VPS com um convidado e uma origem fora da lista. [Configuração do acesso privado](PILOT_VPS.md#acesso-privado-no-nginx)
- [ ] Usar a imagem Go com frontend estático no piloto. Os servidores Vite avulsos do produto e do sandbox escutam em `0.0.0.0` e aceitam qualquer host na configuração atual. A verificação Compose não cobre essa execução avulsa.
- [ ] No host autorizado, conferir o digest em uso, os avisos por HTTP, login, sessão e recuperação antes dos convites. Os ensaios de Compose e Nginx são locais. O resultado hospedado acima identifica o SHA avaliado.
- [ ] Confirmar o fluxo de backup e restauração e o escopo de IA local no ambiente do piloto. Os resultados de fixture não medem a infraestrutura alvo.

### Confirmações humanas

- [ ] O proprietário autoriza a instância, a modalidade de acesso e a primeira lista de convidados. Registrar o aceite para servir a marca declarada e o conteúdo do demo.
- [ ] Confirmar que os dados de demonstração são sintéticos ou autorizados. Registrar condições de eventuais insumos externos conhecidos e manter a origem de `main.tsx`, do boundary e do SVG legado como pendência residual enquanto não surgir evidência específica.
- [x] Autorizar e enviar o lote atômico à branch de desenvolvimento para validar no PR #1 em draft.

## Questões para distribuição futura

- [ ] Se houver entrega de cópias da imagem, completar avisos Alpine e fontes GPL/MPL vinculados ao digest e inventariar imagens de terceiros que forem entregues.
- [ ] Se houver entrega do repositório, conferir a procedência e as permissões dos componentes copiados, gerados, sandbox e anexos que entrarem no pacote.

## Decisões adiadas para eventual publicação open source

- [ ] Confirmar titulares, anos e autoridade para conceder MIT sobre o escopo escolhido. Preparar o LICENSE definitivo e os avisos aplicáveis quando houver autorização.
- [ ] Definir o escopo de publicação, incluindo repositório, marca, tag, imagem e release. Executar uma publicação apenas após decisão explícita.

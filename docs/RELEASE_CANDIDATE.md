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

- A inferência local depende de modelo, memória, contexto e latência. O caminho padrão de E2E usa IA simulada. Consulte as medições do [perfil local](LOCAL_AI_PROFILE.md).
- A validação de contas reais OpenRouter e Gemini segue pendente. O escopo de piloto local-only independe dessas contas.
- O ensaio de carga é limitado e local. Execute um piloto autorizado com HTTPS real e dados representativos antes de ampliar a exposição.
- O `package.json` raiz declara MIT. O titular e o alcance da concessão ainda precisam de confirmação, assim como os direitos sobre a base e os avisos dos componentes distribuídos. Os plugins e o SDK Replit legados foram removidos. A procedência dos componentes copiados e dos assets e os avisos e fontes da imagem permanecem pendentes. [Revisão de licenciamento](LICENSING_REVIEW.md)

A revisão local de dependências em `a231956` retirou os plugins Replit do frontend. Instalação congelada, typecheck, lint, Docker Linux, smoke de desenvolvimento/demo e E2E do laboratório com persistência passaram. Essas alterações ainda não foram enviadas nem validadas na CI hospedada; o histórico verde anterior não certifica esse commit. [Escopo e bloqueios de licença](LICENSING_REVIEW.md)

## Checklist do beta fechado

O escopo inicial é acesso controlado. A concessão MIT e a publicação pública foram adiadas. Os itens já registrados sobre o PR e os checks descrevem validações anteriores. [Procedência e condições por formato de entrega](PROVENANCE_REVIEW.md)

- [x] Revisar arquivos e publicar a branch autorizada no PR draft #1.
- [x] Confirmar **Quality** verde no SHA candidato e revisar resultados de segurança e dependências.
- [ ] Ensaiar HTTPS, firewall, atualização e rollback no VPS autorizado.
- [ ] Ensaiar restore com volume representativo, medir tempo e confirmar recuperação de credenciais.
- [ ] Confirmar escopo da inferência local e registrar quais provedores externos foram exercitados.
- [x] Retirar os três plugins Replit do frontend do produto sem mudar as versões mantidas no lockfile.
- [x] Remover os consumidores legados dos plugins e SDK Replit e inventariar o workspace instalado.
- [x] Inventariar o frontend, o binário e os pacotes Alpine da imagem candidata local e reunir os textos verificados. [Avisos de terceiros](../THIRD_PARTY_NOTICES.md)
- [ ] Definir participantes, modalidade de acesso e artefatos que serão entregues.
- [ ] Confirmar direitos de uso e entrega da base incorporada, das contribuições e dos assets. Conferir também componentes copiados e gerados quando fizerem parte do pacote.
- [x] Disponibilizar os avisos do bundle atual pelo frontend. A página e o acesso pelo navegador foram validados na imagem local. [Validação](PROVENANCE_REVIEW.md#entrega-verificada-dos-avisos-do-frontend)
- [ ] Se participantes receberem uma cópia da imagem, completar os avisos Alpine e disponibilizar as fontes correspondentes GPL/MPL vinculadas ao digest entregue.
- [ ] Inventariar separadamente as imagens de terceiros se a distribuição também incluir cópias delas.
## Decisões adiadas para eventual publicação open source

- [ ] Confirmar titulares, anos e autoridade para conceder MIT sobre o escopo escolhido. Preparar o LICENSE definitivo e os avisos aplicáveis quando houver autorização.
- [ ] Definir o escopo de publicação, incluindo repositório, marca, tag, imagem e release. Executar uma publicação apenas após decisão explícita.

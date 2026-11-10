# OpsWatch AI 0.1.0-rc.1

Candidata de revisão self-hosted. A versão de referência fica em [VERSION](../VERSION). O escopo inclui instalação local, observabilidade, incidentes, Investigator, laboratório e recuperação. [Changelog](../CHANGELOG.md) · [Instalação local](LOCAL_DEVELOPMENT.md) · [Piloto VPS](PILOT_VPS.md)

## Primeira execução hospedada

1. Em `dev/opswatch-foundation`, confira `git status --short --branch` e revise os arquivos novos e modificados. Inclua deliberadamente código, documentação, assets e testes necessários. Exclua segredos, arquivos temporários, dumps e logs locais. Crie o commit candidato e anote seu SHA.
2. Depois da aprovação explícita de publicação da branch, o operador executa `git push -u origin dev/opswatch-foundation` e abre um pull request em modo rascunho para a branch padrão. O evento `pull_request` executa o workflow **Quality**. Se o GitHub solicitar aprovação para o run, um mantenedor deve revisá-lo. Essa é a primeira rota quando o workflow ainda está ausente da branch padrão.
3. Quando o workflow já estiver na branch padrão, um mantenedor pode executar `gh workflow run quality.yml --ref dev/opswatch-foundation`. Em ambos os casos, use `gh run list --workflow quality.yml --branch dev/opswatch-foundation` e `gh run watch RUN_ID --exit-status`. Confirme o SHA exibido e revise os jobs e o artefato de auditoria. [Execução manual do GitHub Actions](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow)

Os ensaios desta etapa rodam no workspace local. O estado da CI hospedada é **pendente**.

## Verificação local

Go, race detector Linux com PostgreSQL, vet, lint, typecheck, build Linux, Compose e os E2E com IA simulada passaram. A recuperação restaurou 1.002 investigações, 1.015 checkpoints, 100 jobs pendentes e um relatório. A suíte confirmou a recuperação da credencial cifrada com a chave original. O ensaio de carga e a validação do Nginx foram locais. [Carga e recuperação](RC_LOAD.md)

## Limitações e aceite

- A inferência local depende de modelo, memória, contexto e latência. O caminho padrão de E2E usa IA simulada. Consulte as medições do [perfil local](LOCAL_AI_PROFILE.md).
- A validação de contas reais OpenRouter e Gemini segue pendente. O escopo de piloto local-only independe dessas contas.
- O ensaio de carga é limitado e local. Execute um piloto autorizado com HTTPS real e dados representativos antes de ampliar a exposição.
- O `package.json` raiz declara MIT. O checkout ainda não tem um arquivo `LICENSE` com o aviso de direitos autorais. Confirme com o responsável o alcance da declaração e o aviso que deve acompanhar a distribuição. Dependências mantêm suas próprias licenças.

## Checklist de publicação

- [ ] Revisar arquivos e obter aprovação explícita para publicar a branch.
- [ ] Confirmar **Quality** verde no SHA candidato e revisar resultados de segurança e dependências.
- [ ] Ensaiar HTTPS, firewall, atualização e rollback no VPS autorizado.
- [ ] Ensaiar restore com volume representativo, medir tempo e confirmar recuperação de credenciais.
- [ ] Confirmar escopo da inferência local e registrar quais provedores externos foram exercitados.
- [ ] Confirmar a aplicação da licença declarada, o aviso de direitos autorais e os artefatos.
- [ ] Com autorização, criar a tag `v0.1.0-rc.1` no SHA aprovado e publicar como pré-release.

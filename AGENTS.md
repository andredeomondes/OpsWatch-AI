# Engenharia do OpsWatch AI

## Desenvolvimento incremental e Git

- Antes de implementar, divida a tarefa em pequenas alterações independentes e apresente a sequência de incrementos.
- Cada commit representa uma única mudança lógica e usa Conventional Commits. Prefira diffs pequenos, fáceis de revisar e testar.
- Execute testes proporcionais ao incremento antes de criar o commit. Registre o resultado e as limitações da validação.
- Separe refatoração, nova funcionalidade e formatação. Não acumule funcionalidades sem relação no mesmo commit.
- Separe migrations, alterações de API e frontend quando puderem ser revisadas independentemente, preservando a compatibilidade entre os incrementos.
- Preserve os commits existentes e o histórico publicado. Não crie commits artificiais para aumentar a quantidade.
- Faça push somente com autorização explícita.
- Se a tarefa exigir mudanças grandes, conclua o primeiro incremento funcional, interrompa a implementação e apresente o plano dos próximos incrementos.

## Limites e código

- Preserve o monólito modular Go. `cmd/opswatch` compõe dependências e controla o ciclo de vida. `internal/httpapi` trata transporte, autorização e erros. `internal/database` possui SQL, transações e invariantes persistentes. Domínio e integrações ficam em `auth`, `telemetry`, `incidents`, `operations`, `investigator` e `ai`.
- Defina interfaces no consumidor quando houver necessidade de teste ou substituição real. Mantenha dependências sem ciclos. Propague `context.Context`, limite E/S e encerre goroutines no shutdown. Faça rollback, feche recursos e trate erros de contexto e domínio explicitamente. Use `gofmt` e erros tipados na fronteira.
- Preserve as restrições PostgreSQL, os locks, a ordem das transações e o fencing dos jobs. Grave evidência, checkpoint e avanço juntos. Numere novas migrations, mantenha arquivos aplicados imutáveis e documente impacto, compatibilidade e recuperação. Use SQL parametrizado e bancos descartáveis para testes.
- Mantenha o React/TypeScript estrito. Use schemas no cliente, componentes existentes, tokens monocromáticos e estados acessíveis de carregamento, falha e ausência de dados. Fixtures do produto ficam em `/demo`. Separe mudanças de UX de mudanças de contrato.

## Segurança e operação

- Toda rota autenticada declara papéis. Mutações por sessão validam Origin. Webhooks validam credencial antes de ler o corpo. Limite tamanho, tempo e concorrência. Mantenha cookies HttpOnly, SameSite Strict e Secure em HTTPS. Atrás de proxy, aplique também limites por cliente na borda e mantenha o upstream protegido.
- Execute integrações no Go. Valide destinos, DNS, portas e escopo de credenciais. Recuse redirecionamentos de integrações. Mantenha chaves fora do navegador e de logs. Trate SQL, logs, alertas e conteúdo gerado como dados. Renderize texto como texto.
- Preserve local-only como padrão. Audite autorização antes do envio externo, minimize e redija evidências e reserve orçamento antes da chamada. Falha, retry, cancelamento e fallback preservam checkpoints e limites. Use referências reais, validação do relatório e revisão humana das recomendações.
- Use `slog` estruturado, código estável, request ID gerado no servidor e template de rota. Registre tempos e contagens agregadas. Mantenha corpos, headers, query strings, prompts e segredos fora dos logs. Preserve liveness separado de readiness.

## Contrato, testes e conclusão

- `docs/API_CONTRACT.md` e `docs/openapi.yaml` descrevem a API Go. O OpenAPI legado em `lib/api-spec` atende os clientes gerados do protótipo. Toda rota Go nova ou alterada exige atualização do contrato, papéis e respostas. Execute `node scripts/check-openapi-routes.cjs` e o validador OpenAPI da CI.
- Execute testes de domínio e handlers para mudanças de comportamento. Use PostgreSQL real para migrações, concorrência, retenção e recuperação. Use HTTP mockado para conectores, Playwright para fluxo crítico e banco isolado para backup/restore. Execute `go test`, `go vet`, race detector em Linux, typecheck, lint e build conforme [a matriz de testes](docs/TESTING_STRATEGY.md).
- Atualize documentação e status para o comportamento verificado. Registre limitações, riscos e ambiente de testes. Separe validação com mocks da validação em serviços reais. Use a [auditoria de qualidade](docs/QUALITY_AUDIT.md) como índice das skills e das prioridades.

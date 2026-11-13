# Validação independente do OpsWatch AI

Ensaio de 13 de novembro de 2026 sobre o SHA local `dd88b38df59cfbc1ebe81fa0d67bccf10ccfa423`. A árvore foi exportada com `git archive HEAD` e extraída no sistema de arquivos do Debian, sem copiar dependências, credenciais ou arquivos ignorados do checkout Windows.

| Classificação | Resultado |
| --- | --- |
| VALIDADO EM VPS REAL | Nenhum ensaio. Não havia VPS ou servidor remoto autorizado identificado. |
| VALIDADO EM AMBIENTE LINUX ISOLADO | Debian 13.6 em WSL2, kernel 6.18.33.2, 16 CPUs lógicas e 7,73 GiB de RAM disponíveis ao daemon. Docker Engine 29.6.1 e Compose 5.3.1. PostgreSQL 17 em container descartável e binário Go Linux executado diretamente no Debian. |
| NÃO VALIDADO | Instalação completa por Compose, imagem final, login pelo navegador, laboratório e Investigator, recuperação de jobs e credenciais cifradas, Nginx, TLS, cookies Secure, allowlist, spoofing, firewall externo e Ollama. |

## Instalação e recuperação executadas

1. `docker version`, `docker compose version` e `docker info` confirmaram o daemon do Debian. O Docker Desktop não disponibilizou seu socket.
2. `docker compose -p opswatch-independent-lab -f compose.yaml -f lab/compose.yaml -f tests/e2e/ai.compose.yaml up -d --build --wait --wait-timeout 120` falhou na transferência de camadas. Tentativas individuais de `docker pull node:24-bookworm-slim` também retornaram `tls: bad record MAC`. A falha ocorreu antes da aplicação iniciar. O procedimento documentado por Compose continua sem aprovação neste ambiente.
3. Em alternativa, compilei no Windows com Go 1.26.11, `GOOS=linux CGO_ENABLED=0 go build -trimpath -o <binário> ./cmd/opswatch`, e executei o binário no Debian. Usei a imagem `postgres:17-alpine` já disponível, com volume novo, senha aleatória e publicação exclusiva em `127.0.0.1:18622`. O Go escutou em `127.0.0.1:18621`. O bootstrap também usou token e senha sintéticos.
4. `GET /api/healthz` e `GET /api/readyz` retornaram `{"status":"ok"}`. A consulta a `schema_migrations` retornou 9 linhas. `POST /api/setup/bootstrap` retornou 201 e `POST /api/auth/login` retornou 200, com cookies HttpOnly e SameSite Strict por HTTP de loopback.
5. Executei `pg_dump -Fc`, `createdb opswatch_restored` e `pg_restore -d opswatch_restored` no PostgreSQL do ensaio. A base restaurada preservou as 9 migrations. Reiniciei o PostgreSQL, apontei o Go para a base restaurada e confirmei readiness e `initialized: true`. O processo Go e o container de teste foram parados, com volume e dump preservados.
6. `go test ./...` passou no Windows com os resultados em cache. As suítes que dependem do laboratório não fizeram parte dessa execução.

## Medições

O readiness inicial e o da base restaurada foram observados cerca de 1 s após iniciar o Go, com checagem em intervalos de 1 s e PostgreSQL já pronto. Isso não mede o tempo total de instalação ou recuperação.

Uma carga local de 100 requisições GET a `/api/readyz` com quatro clientes concorrentes registrou zero erros, p50 de 1,73 ms e p95 de 4,02 ms. A amostra após a carga mostrou 0,73% de CPU e 43,52 MiB no PostgreSQL e 3,0% de CPU e RSS de 15.864 KiB no processo Go. Esses números são do endpoint de readiness em loopback. Não medem ingestão, telemetria nem inferência.

## Veredito

Aprovados a execução do backend em Linux, o bootstrap e login pela API, as migrations e o retorno da instalação após restaurar um backup sintético. A imagem de produção, o frontend e a operação via proxy continuam pendentes neste ensaio. Nenhuma correção de código foi aplicada porque a falha observada ocorreu no download de imagens, antes do build.

Para repetir a instalação documentada, o Linux precisa obter as imagens base e dependências do build. Depois disso, ficam pendentes o E2E do primeiro incidente com IA simulada, a recuperação com jobs e credenciais cifradas e os testes do proxy. Para validar em VPS pública, também são necessários host autorizado, domínio, certificado público e uma origem externa autorizada para verificar o firewall e a allowlist.

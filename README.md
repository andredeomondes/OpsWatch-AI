# OpsWatch AI

Workspace auto-hospedado para acompanhar serviços, receber alertas, gerenciar incidentes e investigar falhas com evidências. O backend Go serve a interface React e usa PostgreSQL para persistir a instalação, as sessões, os incidentes e as investigações.

O projeto está em preparação para um beta fechado. Os avisos de terceiros podem ser consultados pelo rodapé da aplicação. [Escopo e checklist do beta](docs/RELEASE_CANDIDATE.md#checklist-do-beta-fechado)

## A aplicação

Capturas da aplicação executada localmente com os dados sintéticos do laboratório. A telemetria e o alerta são gerados pelos containers de teste. O relatório usa o adaptador de IA simulado do E2E.

**Visão geral da instalação**

![Visão geral da instalação local do OpsWatch AI](docs/screenshots/overview.png)

**Incidente recebido pelo Alertmanager**

![Detalhe de um incidente do laboratório com serviço vinculado e histórico](docs/screenshots/incident.png)

**Evidências do Investigator**

![Evidências da investigação do laboratório com alerta, métrica e log](docs/screenshots/investigation.png)

## Inicie em desenvolvimento

Você precisa de acesso ao repositório, Git e Docker com Compose v2. No Windows, use Docker Desktop em modo Linux. No Linux, use Docker Engine com o plugin Compose. Os comandos abaixo rodam na raiz do checkout.

```bash
git clone --branch dev/opswatch-foundation https://github.com/andredeomondes/OpsWatch-AI.git
cd OpsWatch-AI
docker compose version
```

Em Bash, gere os segredos da instalação local e suba os serviços:

```bash
export OPSWATCH_DB_PASSWORD="$(openssl rand -hex 32)"
export OPSWATCH_BOOTSTRAP_TOKEN="$(openssl rand -hex 32)"
docker compose up -d --build --wait
```

No PowerShell 7:

```powershell
$env:OPSWATCH_DB_PASSWORD = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
$env:OPSWATCH_BOOTSTRAP_TOKEN = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
docker compose up -d --build --wait
```

1. Abra [http://127.0.0.1:8080](http://127.0.0.1:8080), avance na configuração e crie o administrador com o valor de `OPSWATCH_BOOTSTRAP_TOKEN`.
2. Confira o estado em [readiness](http://127.0.0.1:8080/api/readyz). O endereço [`/demo/`](http://127.0.0.1:8080/demo/) abre a demonstração independente com dados fictícios.
3. Para acompanhar um alerta real do início ao relatório, use o [laboratório do primeiro incidente](docs/FIRST_INCIDENT.md). Ele configura Prometheus, Loki e Alertmanager em uma rede Docker própria.

Use `docker compose ps` e `docker compose logs --tail 100 opswatch` para diagnosticar a inicialização. Para encerrar e preservar os dados, use `docker compose stop`. Guarde a senha do banco em local privado para reutilizá-la com o mesmo volume. Para usar outra porta, configure `OPSWATCH_PORT` e acesse a origem correspondente. [Desenvolvimento local](docs/LOCAL_DEVELOPMENT.md)

## Estrutura e validação

| Caminho | Conteúdo |
| --- | --- |
| `backend/` | API Go, migrations, conectores e Investigator |
| `artifacts/opswatch-ai/` | Interface React e build Vite |
| `lab/` | API de exemplo e configuração de telemetria e alertas |
| `tests/e2e/` | Testes Playwright, recuperação e acesso privado |
| `docs/` | Contratos, operação, segurança e preparação do beta |

Para verificar código localmente, use Go na versão de [`backend/go.mod`](backend/go.mod), Node 24 e pnpm 10.34.9.

```bash
(cd backend && go test ./... && go vet ./...)
npm install --global pnpm@10.34.9
pnpm --filter '@workspace/opswatch-ai...' install --frozen-lockfile
pnpm --filter '@workspace/opswatch-ai' run typecheck
node scripts/check-openapi-routes.cjs
docker build -f backend/Dockerfile -t opswatch-local:dev .
```

O Dockerfile executa o build Linux do frontend e do backend. Os testes com PostgreSQL, Playwright e IA simulada estão descritos na [estratégia de testes](docs/TESTING_STRATEGY.md) e no [workflow Quality](.github/workflows/quality.yml).

## Guias de operação

- [Contrato da API](docs/API_CONTRACT.md)
- [Prometheus, Loki e Alertmanager](docs/OBSERVABILITY.md)
- [Perfil de inferência local](docs/LOCAL_AI_PROFILE.md)
- [Piloto privado com HTTPS e allowlist](docs/PILOT_VPS.md)
- [Backup, restauração e recuperação](docs/SELF_HOSTED_RECOVERY.md)
- [Avisos de terceiros](THIRD_PARTY_NOTICES.md)

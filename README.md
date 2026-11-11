# OpsWatch AI

Workspace auto-hospedado para acompanhar serviços, receber alertas, gerenciar incidentes e investigar falhas com evidências. O backend Go serve a interface React e usa PostgreSQL para persistir a instalação, as sessões, os incidentes e as investigações.

O projeto está em preparação para um beta fechado. Os avisos de terceiros podem ser consultados pelo rodapé da aplicação. [Escopo e checklist do beta](docs/RELEASE_CANDIDATE.md#checklist-do-beta-fechado)

[Instalação local](#inicie-em-desenvolvimento) · [Tour visual](#tour-visual) · [Primeiro incidente](#reproduza-o-primeiro-incidente) · [Validação](#estrutura-e-validação)

![Visão geral do OpsWatch AI no modo demonstração](docs/screenshots/demo-overview.png)

## A aplicação

Escolha o modo conforme o que quer fazer:

| Modo | Quando usar |
| --- | --- |
| **Demonstração** | Abra `/demo/` para conhecer a interface com dados fictícios, sem conectar fontes nem criar uma conta. |
| **Instalação local** | Abra a raiz da aplicação para criar o administrador, cadastrar serviços e conectar suas fontes. |
| **Laboratório** | Execute uma API de checkout isolada para gerar telemetria, disparar um alerta e acompanhar a investigação. |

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

## Tour visual

Estas capturas mostram a aplicação rodando no modo demonstração. Para reproduzir o mesmo fluxo com telemetria coletada, siga o laboratório abaixo.

### Configuração inicial

O assistente apresenta as etapas. Na instalação real, use o token de bootstrap gerado no terminal para criar a primeira conta de administrador.

![Tela inicial do assistente de configuração em modo demonstração](docs/screenshots/demo-setup.png)

### Fontes de dados

Conecte **Prometheus** para consultar métricas e **Loki** para consultar logs. Na instalação real, use **Testar conexão** antes de cadastrar o serviço. O endereço precisa estar acessível ao backend Go. Dentro do container, `localhost` aponta para o próprio container.

![Catálogo de fontes de dados em modo demonstração](docs/screenshots/demo-data-sources.png)

### Serviços

Cadastre a aplicação que quer acompanhar. Vincule as fontes e informe os labels usados para identificar aquele serviço. No laboratório, o par é `service=checkout-lab`. Em outros ambientes, confira os nomes e valores que suas fontes realmente coletam.

![Catálogo de serviços em modo demonstração](docs/screenshots/demo-services.png)

### Alertas e incidentes

O Alertmanager entrega os alertas ao OpsWatch. Abra **Alertas** para acompanhar o que chegou e conferir o vínculo com o serviço. Em **Incidentes**, abra o registro para ver o histórico, acompanhar o status e iniciar uma investigação.

![Lista de alertas em modo demonstração](docs/screenshots/demo-alerts.png)

![Lista de incidentes em modo demonstração](docs/screenshots/demo-incidents.png)

### Investigator

Selecione **Iniciar investigação** no incidente. Na lista de investigações, acompanhe o andamento e abra o resultado. Leia os fatos observados, abra as evidências citadas pelas hipóteses e confira as limitações antes de aplicar uma recomendação.

![Lista de investigações em modo demonstração](docs/screenshots/demo-investigations.png)

## Reproduza o primeiro incidente

O [guia do laboratório](docs/FIRST_INCIDENT.md) traz os comandos para Windows e Linux. Ele usa um projeto Compose separado para executar a API de checkout, Prometheus, Loki e Alertmanager. O OpsWatch fica acessível em [127.0.0.1:18096](http://127.0.0.1:18096).

1. Crie o administrador e cadastre Prometheus em `http://prometheus:9090` e Loki em `http://loki:3100`. Teste as duas conexões.
2. Cadastre o serviço `checkout-lab` no ambiente `laboratorio`. Vincule as fontes com `service=checkout-lab` e selecione a métrica `opswatch_lab_checkout_last_duration_seconds`.
3. Configure o webhook e o mapeamento no OpsWatch conforme o guia. Em seguida, provoque um HTTP 500 somente na API do laboratório:

   ```bash
   docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml exec -T example-api node /lab/scenario.cjs errors
   ```

4. Aguarde o alerta chegar, abra o incidente do checkout e inicie a investigação. Para inferência real, configure um provedor elegível seguindo o [perfil de IA local](docs/LOCAL_AI_PROFILE.md). O E2E reproduzível usa um adaptador simulado.

As três capturas abaixo são de uma execução do laboratório. Os containers geraram métricas, logs e alertas para a API sintética. O adaptador simulado produziu o relatório de teste.

![Visão geral do laboratório com fontes cadastradas](docs/screenshots/overview.png)

![Incidente do laboratório com serviço vinculado e histórico](docs/screenshots/incident.png)

![Evidências de alerta, métrica e log na investigação do laboratório](docs/screenshots/investigation.png)

Para voltar o checkout ao normal e encerrar o laboratório preservando os volumes:

```bash
docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml exec -T example-api node /lab/scenario.cjs normal
docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml stop
```

Se algo falhar, comece pelo ponto em que o fluxo parou:

| Sintoma | Onde conferir |
| --- | --- |
| A interface não abre | Rode `docker compose ps` no projeto correspondente e verifique a porta configurada. |
| A fonte conecta, mas o gráfico está vazio | Confira o período, a métrica e o par de nome e valor do label. |
| O alerta chegou, mas não aparece no serviço | Confira o mapeamento de serviço e ambiente no diagnóstico do Alertmanager. |
| A investigação aguarda um provedor | Em configurações de IA, teste a conexão e confira se há um modelo elegível para a política da instalação. |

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

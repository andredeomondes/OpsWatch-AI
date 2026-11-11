# Desenvolvimento local

O Compose compila o React e o serve junto à API Go na mesma origem. PostgreSQL permanece na rede interna com volume persistente.

Defina `OPSWATCH_DB_PASSWORD` e `OPSWATCH_BOOTSTRAP_TOKEN` no ambiente do terminal com valores aleatórios distintos. Para o código de instalação, use pelo menos 32 caracteres gerados por fonte criptográfica. Execute `docker compose up --build` na raiz e abra `http://127.0.0.1:8080`. Use o código na etapa de criação do administrador. Após o bootstrap, é possível remover o código da configuração e recriar somente o container da aplicação.

O Compose expõe a aplicação em loopback. `OPSWATCH_PORT` muda a porta no host. Use exatamente a URL configurada em `OPSWATCH_ORIGIN` ao entrar ou configurar a instância. Quando houver um proxy reverso HTTPS, configure essa variável com a origem externa completa, sem barra final. HTTP é aceito somente para origens de loopback.

- `/api/healthz` verifica se o processo responde.
- `/api/readyz` verifica a conexão ao banco.
- `/api/setup/status` lê a inicialização no banco.
- `/demo/` abre explicitamente a demonstração independente, com dados fictícios e sem conta real.

Para autorizar as origens e configurar Prometheus, Loki e serviços, siga [Configurar Prometheus e Loki](OBSERVABILITY.md).

Para testar com uma API isolada que gera métricas, logs e alertas, siga [Seu primeiro incidente com OpsWatch AI](FIRST_INCIDENT.md). O override `lab/compose.yaml` é opcional e roda com um nome de projeto próprio.

Para uma instalação candidata em VPS, use o [roteiro de piloto self-hosted](PILOT_VPS.md), com proxy HTTPS, imagem versionada, backup e rollback.

Use `docker compose stop` para parar o ambiente preservando o volume. Rode `go test ./...` e `go vet ./...` no diretório `backend`. Para habilitar as suítes de integração, defina `OPSWATCH_TEST_DATABASE_URL` com uma base PostgreSQL descartável e vazia. As suítes criam tabelas e um schema de teste nessa base.

O frontend usa a base visual da cópia local OpsWatch-AI-ui. O botão de tema está na instalação, na área autenticada e no demo, e a preferência é salva no navegador. Neste incremento foram conferidos typecheck, build Vite em Linux, lint Biome e alternância de tema com recarregamento no demo.

O demo e a área autenticada usam o fundo e as transições da interface de referência, com GSAP e Framer Motion. O fundo e a entrada de conteúdo respeitam a preferência por movimento reduzido. A área autenticada mantém as rotas e permissões existentes, incluindo contas, senha e retenção. O build Linux e a imagem Docker foram verificados, e o backend serviu a página de licenças com os novos avisos.

O E2E do primeiro incidente passou no laboratório isolado com PostgreSQL, Prometheus, Loki e Alertmanager. Validou o fluxo autenticado, as licenças e a persistência do relatório e dos checkpoints após reinício. A investigação usou o adaptador de IA simulado.

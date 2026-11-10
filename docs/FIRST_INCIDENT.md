# Seu primeiro incidente com OpsWatch AI

Você vai acompanhar uma API de checkout fictícia, provocar uma falha nela e abrir o relatório da investigação. O laboratório gera requisições HTTP, métricas, logs e alertas reais em containers isolados. Os nomes, as mensagens e as falhas são de exemplo.

## 1. Inicie o laboratório

Use a raiz do repositório. O Compose padrão sobe apenas o OpsWatch e o PostgreSQL. O arquivo `lab/compose.yaml` acrescenta a API de exemplo, Prometheus, Loki e Alertmanager. O único endereço publicado é o OpsWatch em `127.0.0.1:18096`.

No **Windows**, abra o Docker Desktop com o backend WSL 2 e containers Linux. Execute no PowerShell, com o repositório em um caminho que o Docker Desktop consiga montar. Os arquivos YAML e a API são montados somente para leitura. Os dados do PostgreSQL e do Prometheus ficam em volumes Docker gerenciados pela VM, separados do diretório do código.

```powershell
$env:OPSWATCH_PORT = '18096'
$env:OPSWATCH_DB_PASSWORD = [guid]::NewGuid().ToString('N')
$env:OPSWATCH_BOOTSTRAP_TOKEN = [guid]::NewGuid().ToString('N')
$env:OPSWATCH_ALERTMANAGER_TOKEN = [guid]::NewGuid().ToString('N')
docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml up -d --build --wait
```

No **Linux**, use Docker Engine com o plugin Compose v2. Execute em Bash, na máquina que executa o daemon e que tem acesso ao clone. A rede bridge é criada pelo Engine, e os volumes nomeados ficam sob gestão do daemon. Em distribuições com SELinux, siga a política local de rotulagem para permitir que o daemon leia os arquivos montados.

```bash
export OPSWATCH_PORT=18096
export OPSWATCH_DB_PASSWORD="$(openssl rand -hex 24)"
export OPSWATCH_BOOTSTRAP_TOKEN="$(openssl rand -hex 32)"
export OPSWATCH_ALERTMANAGER_TOKEN="$(openssl rand -hex 32)"
docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml up -d --build --wait
```

Guarde os valores do laboratório em um local privado para reutilizá-los ao subir o mesmo projeto. O PostgreSQL conserva a senha inicial no volume. Para inspecionar a inicialização, rode `docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml ps`. A saúde da API de exemplo confirma que o Loki está pronto e aceitou um log. Prometheus, Alertmanager, PostgreSQL e OpsWatch têm checagens próprias. [Docker Desktop para Windows](https://docs.docker.com/desktop/setup/install/windows-install/) · [Redes do Compose](https://docs.docker.com/compose/how-tos/networking/) · [Volumes Docker](https://docs.docker.com/engine/storage/volumes/)

## 2. Conecte os dados e cadastre o checkout

1. Abra `http://127.0.0.1:18096` e crie o administrador com o valor de `OPSWATCH_BOOTSTRAP_TOKEN`.
2. Em **Fontes de dados**, adicione Prometheus com URL `http://prometheus:9090` e Loki com `http://loki:3100`. Salve e use **Testar conexão** em cada fonte. As URLs são acessadas pelo container Go. Em Windows e Linux, use os nomes dos serviços Docker. Dentro do container, `localhost` identifica aquele próprio container.
3. Na prévia Prometheus, localize `opswatch_lab_checkout_last_duration_seconds`. Na prévia Loki, liste os labels. Para ver uma amostra, informe nome `service` e valor `checkout-lab`.
4. Em **Serviços**, cadastre `checkout-lab` com ambiente `laboratorio`. Vincule as duas fontes com o label `service` e valor `checkout-lab`. Para Prometheus, use a métrica de duração acima. Abra o serviço e confira o gráfico e os logs de requisições concluídas.
5. Em **Alertas → Conectar Alertmanager**, confirme os labels padrão `service` e `environment`. O laboratório já configurou o webhook interno `http://opswatch:8080/api/webhooks/alertmanager` e usa o mesmo segredo nos dois lados. O nome e o ambiente exatos vinculam o alerta ao serviço, sem mapping adicional.

> Uma métrica é uma medição ao longo do tempo. Um log descreve o que aconteceu em uma requisição. Um label é uma etiqueta adicionada na coleta. Os nomes de métricas e labels acima pertencem ao checkout deste laboratório.

## 3. Escolha um provedor para o relatório

O laboratório funciona até a coleta de evidências sem IA. Para gerar um relatório com inferência real, use Ollama local com cloud desativada. O exemplo abaixo cria um container separado, sem porta publicada, na rede do laboratório. O modelo usa espaço em disco e memória local.

```text
docker run -d --name opswatch-lab-ollama --network opswatch-lab_default -e OLLAMA_NO_CLOUD=1 -v opswatch_lab_ollama:/root/.ollama ollama/ollama:0.40.16
docker exec opswatch-lab-ollama ollama pull qwen2.5:0.5b
```

Autorize o endpoint interno e reaplique o Compose para atualizar a configuração do OpsWatch.

```powershell
$env:OPSWATCH_AI_TARGETS = '["http://opswatch-lab-ollama:11434"]'
docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml up -d --wait
```

```bash
export OPSWATCH_AI_TARGETS='["http://opswatch-lab-ollama:11434"]'
docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml up -d --wait
```

Em **Investigações → Configurações de IA**, adicione o Ollama em `http://opswatch-lab-ollama:11434`. Descubra, escolha e salve o modelo `qwen2.5:0.5b`, ative a rota e teste a conexão. Mantenha **Somente rede local** na política de privacidade. Se uma investigação já estiver aguardando provedor, volte a ela e use **Retomar investigação**. [Compatibilidade e reprodução dos testes de IA](AI_PROVIDER_VALIDATION.md)

A verificação da rota confirma o modelo instalado. A investigação completa tem mais evidências e depende do desempenho do modelo e da máquina. No ensaio em CPU com `qwen2.5:0.5b`, a geração padrão excedeu 45 segundos. Uma segunda tentativa com teto de 768 tokens respondeu em 28,9 segundos, mas a saída atingiu o teto e foi rejeitada. Os checkpoints de alerta, métricas e logs permaneceram disponíveis. [Perfil de execução e medições](LOCAL_AI_PROFILE.md)

## 4. Provoque uma falha apenas no checkout

```text
docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml exec -T example-api node /lab/scenario.cjs errors
```

O cenário muda as respostas HTTP da própria API do laboratório. Ele dura 90 segundos e volta para normal. No mesmo comando, use `latency` para respostas lentas, `dependency` para HTTP 503 por dependência sintética, ou `normal` para voltar à operação normal imediatamente. O controle só aceita chamadas originadas no loopback do container de exemplo.

Atualize o gráfico e os logs do serviço. O Prometheus verifica a regra a cada três segundos e exige nove segundos de degradação antes de disparar. O Alertmanager então envia o webhook e o OpsWatch abre **CheckoutLaboratorioDegradado**. Normalizar o cenário faz o alerta resolver na próxima avaliação e entrega.

## 5. Abra o relatório

Em **Incidentes**, abra o alerta associado ao checkout e clique em **Iniciar investigação**. O OpsWatch coleta o alerta, as métricas e os logs vinculados. No relatório, confira os fatos, abra as hipóteses e siga os links para suas evidências. Leia as limitações antes de aplicar uma recomendação. Um resultado inconclusivo indica que os dados ainda não sustentam uma causa.

Expanda **Etapas e checkpoints** para ver o que foi preservado. **Provedores, trocas e uso** mostra o modelo efetivo e as tentativas. Sem provedor elegível, a investigação fica aguardando com as evidências preservadas.

Se o alerta não abrir incidente, confira se o checkout está cadastrado com o ambiente correto, se a regra está ativa e se o Alertmanager entrega o webhook. A tela **Conectar Alertmanager** mostra o diagnóstico do lado do OpsWatch. Se a fonte está conectada e a prévia está vazia, verifique se houve coleta recente e confirme o label. [Diagnóstico de observabilidade](OBSERVABILITY.md)

## Teste automatizado e encerramento

Para o E2E, use um projeto Compose novo, porta 18096 e segredos exclusivos. O override abaixo adiciona uma fixture de IA explícita. Os dados, a regra do Prometheus, o Alertmanager, o webhook e o PostgreSQL continuam reais.

```text
docker compose -p opswatch-first-incident-e2e -f compose.yaml -f lab/compose.yaml -f tests/e2e/ai.compose.yaml up -d --build --wait
npm install --prefix tmp/opswatch-browser --no-audit --no-fund playwright@1.65.0
npm exec --prefix tmp/opswatch-browser -- playwright install chromium
```

```powershell
$env:NODE_PATH = (Resolve-Path tmp/opswatch-browser/node_modules).Path
node tests/e2e/first-incident.cjs
```

```bash
NODE_PATH="$PWD/tmp/opswatch-browser/node_modules" node tests/e2e/first-incident.cjs
```

Se mudar a porta ou o projeto, ajuste `OPSWATCH_E2E_URL` e `OPSWATCH_E2E_PROJECT`. Para testar um Ollama real, suba a instalação vazia sem o override de IA, configure o destino privado autorizado e defina `OPSWATCH_LAB_LIVE_URL` e `OPSWATCH_LAB_LIVE_MODEL`. Opcionalmente defina `OPSWATCH_LAB_LIVE_OUTPUT_TOKENS=768` para limitar a saída. Essa variante usa uma tentativa, política local-only e custo zero. Um Chromium já instalado pode ser informado por `OPSWATCH_E2E_CHROME`.

Para parar o laboratório manual, use `docker compose -p opswatch-lab -f compose.yaml -f lab/compose.yaml stop`. No E2E, use o nome e os arquivos do projeto usado no teste. Se subiu o Ollama separado, use `docker stop opswatch-lab-ollama`. O restart preserva as contas, os incidentes, os checkpoints e os relatórios no PostgreSQL. Os logs do Loki de exemplo ficam no armazenamento local do container. O laboratório foi dimensionado para sessões curtas.

# Configurar Prometheus e Loki

O OpsWatch consulta fontes existentes a partir do processo Go. O Compose padrão continua com apenas aplicação e PostgreSQL.

## Autorize os destinos no servidor

Configure `OPSWATCH_SOURCE_TARGETS` com um objeto JSON. Cada chave é uma origem exata, com esquema, host e porta quando usada. Para fontes sem autenticação na rede do container:

```json
{
  "http://prometheus:9090": {},
  "http://loki:3100": {}
}
```

Use os endereços alcançáveis **pelo Go**. Em containers, `localhost` identifica o próprio container. Uma fonte na mesma rede Docker pode usar seu nome de serviço. Para um provedor atrás de proxy, autorize a origem e informe o prefixo na URL base cadastrada na interface.

Cada entrada aceita `bearerToken` para endpoints HTTPS e `lokiTenant` para o cabeçalho `X-Scope-OrgID`. Configure esses valores no ambiente protegido do servidor. O PostgreSQL guarda o cadastro da fonte e a API retorna seus metadados, sem credenciais. A versão atual não fornece gestão de segredos pela interface ou Basic Auth. Evite colocar segredos na URL e nos labels.

A lista de origens é controlada pelo operador. O adaptador verifica os IPs resolvidos e conecta ao IP validado, mantendo a validação TLS do hostname. Rejeita metadados conhecidos, link-local e redirecionamentos. Não usa o proxy do ambiente. Autorize apenas fontes sob controle do operador. A política permite IPs privados de origens autorizadas.

## Cadastre e vincule

1. Entre como administrador e abra **Fontes de dados**. Adicione Prometheus ou Loki com a URL base. Salve e clique em **Testar conexão**. Um teste positivo confirma que a API respondeu. Consulte a **Prévia da fonte** para listar até 20 métricas ou labels recentes. No Loki, informe o nome e o valor exatos de um label para ver até cinco linhas.
2. Em **Serviços**, cadastre o nome e o ambiente. Selecione a fonte e informe um label e seu valor. Labels são etiquetas já presentes nos dados coletados. Para Prometheus, consulte a página de alvos do coletor e procure, por exemplo, o valor de `job`. Para Loki, consulte os labels do coletor de logs ou do explorador do Grafana, por exemplo `service_name`.
3. Para Prometheus, escolha uma métrica conhecida. `up` mede disponibilidade dos alvos selecionados. O gráfico mostra a média da métrica bruta entre as séries correspondentes. Para contadores ele mostra o valor acumulado.
4. Abra o serviço e selecione 15 min, 1 h, 6 h ou 24 h. A atualização consulta as fontes novamente. Métricas e logs têm estados independentes de carregamento, ausência de dados e erro.

Há um vínculo por provedor por serviço. O administrador pode editar ou desativar fontes e arquivar ou reativar serviços. Todos os papéis autenticados podem consultar a telemetria da instância. Logs são dados da fonte e podem conter informação sensível. O OpsWatch não grava corpos de resposta nos logs do servidor nem persiste a telemetria no PostgreSQL.

Cada consulta tem timeout configurável de 1 a 5 segundos, até 2 MiB de resposta e concorrência de oito requisições por processo. As métricas são limitadas a 240 pontos. Os logs são limitados a 100 linhas, com linhas longas truncadas. A prévia é restrita a administradores, usa uma janela de 15 minutos e pode retornar vazia mesmo com a API disponível. O vínculo continua manual. PromQL ou LogQL livres e paginação de logs permanecem pendentes.

Para exercitar a coleta sem tocar em serviços reais, use o [laboratório do primeiro incidente](FIRST_INCIDENT.md).

Referências dos provedores. [Prometheus HTTP API](https://prometheus.io/docs/prometheus/latest/querying/api/) · [Loki HTTP API](https://grafana.com/docs/loki/latest/reference/loki-http-api/) · [OWASP SSRF](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)

## Testes locais

Execute `go test ./...` e `go vet ./...` em `backend`. Para testar catálogo e autenticação com PostgreSQL real, forneça `OPSWATCH_TEST_DATABASE_URL` apontando para uma base descartável e vazia. Os testes HTTP de adapters usam servidores locais simulados.

Para o E2E, use um nome novo de projeto Compose e uma instalação vazia. Defina `OPSWATCH_DB_PASSWORD`, `OPSWATCH_BOOTSTRAP_TOKEN` e `OPSWATCH_PORT=18084`. O override de teste sobe Prometheus com coleta própria e Loki acessível só por loopback na porta 13100. Instale Playwright em um diretório ignorado e aponte `NODE_PATH` para seus módulos. Defina `OPSWATCH_E2E_CHROME` se usar um executável Chromium já instalado. Sem essa variável, use `playwright install chromium`.

```sh
docker compose -p opswatch-e2e -f compose.yaml -f tests/e2e/observability.compose.yaml up -d --build --wait
npm install --prefix tmp/opswatch-browser --no-audit --no-fund playwright
NODE_PATH="$PWD/tmp/opswatch-browser/node_modules" node tests/e2e/observability.cjs
docker compose -p opswatch-e2e -f compose.yaml -f tests/e2e/observability.compose.yaml stop
```

O E2E cria o administrador, configura as fontes, consulta telemetria real, testa um destino bloqueado, desativa a fonte, edita e arquiva o serviço e confirma a separação da demonstração. A execução grava um log sintético no Loki de teste para ter uma amostra identificável.

## Conectar Alertmanager

1. Configure `OPSWATCH_ALERTMANAGER_TOKEN` no ambiente do servidor com um segredo aleatório de 32 a 256 caracteres ASCII sem espaços. Guarde o mesmo valor num arquivo de credenciais legível pelo Alertmanager. O token fica no servidor e o webhook permanece desativado quando não há token.
2. Entre como Administrator e abra **Alertas → Conectar Alertmanager**. Use a URL do webhook acessível a partir do Alertmanager. Se ambos estiverem na mesma rede Docker, use o nome do serviço e a porta interna. Use HTTPS quando o tráfego sair de uma rede interna confiável.
3. Configure os labels que identificam serviço e ambiente. O mapeamento explícito por valor e ambiente tem prioridade. Um mapeamento com ambiente vazio corresponde a qualquer ambiente. Sem mapping explícito, o nome e o ambiente precisam identificar um serviço ativo. Se o alerta omitir o ambiente, o nome sozinho só é aceito quando identifica um único serviço ativo.
4. Configure o agrupamento. O padrão agrupa por serviço e `alertname`. Use outros labels para separar grupos, ou deixe em branco para agrupar por serviço. Alterações afetam novas ocorrências. Alertas sem serviço aparecem na lista e ficam sem incidente.
5. Use **Testar ingestão** para gravar um evento identificado como teste. O botão valida o processamento e a persistência. Envie também um alerta pela instância do Alertmanager para verificar conectividade e autenticação do remetente.

```yaml
route:
  receiver: opswatch
  group_by: [service, environment, alertname]

receivers:
  - name: opswatch
    webhook_configs:
      - url: https://opswatch.exemplo.net/api/webhooks/alertmanager
        send_resolved: true
        http_config:
          authorization:
            type: Bearer
            credentials_file: /run/secrets/opswatch_alertmanager_token
```

Um lote aceita até 100 alertas e 256 KiB. Ajuste os grupos no Alertmanager para respeitar os dois limites e evite truncamento. Se `truncatedAlerts` vier preenchido, a API processa os itens presentes e devolve a contagem de omitidos. Código 401 indica credencial incorreta. Código 503 indica token ausente, indisponibilidade ou concorrência excedida. Código 400 indica formato v4 ou campos inválidos. Para alertas sem incidente, verifique o serviço ativo e os valores exatos dos labels. [Configuração oficial do Alertmanager](https://prometheus.io/docs/alerting/latest/configuration/)

### Ciclo do incidente

- A ocorrência é identificada por fingerprint e `startsAt`. Uma resolução é terminal para aquele início. Reentregas idênticas ou atrasadas não reativam a ocorrência. Um início mais novo substitui uma ocorrência ativa anterior do mesmo fingerprint. Quando uma resolução inédita chega antes do firing, ela é gravada sem abrir incidente.
- A primeira ocorrência ativa mapeada abre um incidente em `Triggered`. Ocorrências relacionadas entram no mesmo grupo. A severidade registra o maior nível observado. O último alerta ativo resolvido leva o incidente a `Resolved`.
- Administrator e Member podem mover incidentes abertos entre `Investigating` e `Mitigated`, ou para `Resolved` quando não há alertas ativos. O encerramento manual parte de `Resolved`. Um incidente resolvido volta a `Triggered` ao receber uma nova ocorrência ativa. Depois de `Closed`, uma nova ocorrência abre outro incidente. A reabertura manual vai para `Investigating` se o grupo estiver livre.
- Atribuição, notas, alterações de estado e eventos dos alertas têm histórico persistente. Viewer pode ler. O recorte suporta um segredo de ingestão por instalação e ainda não aplica retenção automática.

### E2E de incidentes

Use um projeto Compose novo, `OPSWATCH_PORT=18085`, uma senha descartável de PostgreSQL e tokens de teste para bootstrap e webhook. Reutilize a instalação de Playwright descrita acima. O override expõe a API do Alertmanager apenas no loopback na porta 19093.

```sh
docker compose -p opswatch-incident-check -f compose.yaml -f tests/e2e/incidents.compose.yaml up -d --build --wait
NODE_PATH="$PWD/tmp/opswatch-browser/node_modules" node tests/e2e/incidents.cjs
docker compose -p opswatch-incident-check -f compose.yaml -f tests/e2e/incidents.compose.yaml stop
```

O teste cadastra um serviço e o mapeamento pelo navegador, envia ocorrências pela API do Alertmanager e confirma o incidente, a resolução parcial e final, alterações pela interface e persistência após reinício. Use `OPSWATCH_E2E_PROJECT` se alterar o nome do projeto de teste.

## Operação e retenção

- Em **Alertas**, filtre por alertas sem serviço. O detalhe explica se faltou o label, se o destino está indisponível ou se houve ambiguidade. Administrator e Member podem selecionar um serviço ativo ou reprocessar com os mapeamentos atuais. Administrator também pode cadastrar o serviço e retornar ao alerta. O vínculo de um alerta ativo usa o mesmo grupo de incidentes do webhook. Alertas resolvidos ganham o vínculo ao serviço e ficam como histórico, sem abrir incidente.
- Em **Alertas → Conectar Alertmanager**, acompanhe a última entrega autenticada e a última aceita, os totais e as falhas das últimas 24 horas. Contadores começam na migração desta fase. Rejeições sem token válido, testes internos e pedidos recusados pelo limite de concorrência ficam fora do diagnóstico persistido. Falhas de persistência podem aparecer só no log quando o banco está indisponível. Para 401, confira o token no remetente e no OpsWatch.
- Em **Notificações**, criação de incidente e mudanças de status aparecem para as contas autenticadas. Atribuições são direcionadas ao responsável. Falhas registráveis de integração são deduplicadas por código, fonte e hora. A leitura é individual. Canais externos seguem pendentes.
- Em **Retenção**, o administrador configura dias por tipo. A limpeza vem pausada. Os prazos iniciais são 180 dias para alertas resolvidos sem vínculo, 30 para entregas do webhook e 90 para notificações. Use 0 para preservar um tipo. Quando ativado, o worker verifica a agenda ao iniciar e a cada minuto. Um lote por hora remove até 250 registros por tipo. A auditoria mostra a política, a execução e as contagens.

A política preserva incidentes, histórico, vínculos, alertas ativos e evidências marcadas como protegidas. A limpeza de notificações inclui as não lidas e remove somente a notificação e os marcadores de leitura. Contadores cumulativos não diminuem com a limpeza de entregas. A marca de replay é monotônica para impedir que uma entrega antiga recrie um alerta expurgado. Reentregas de ocorrências ainda presentes continuam válidas.

Investigações reaproveitam Prometheus e Loki por meio dos vínculos já cadastrados e fixam a janela antes de consultar. O catálogo de evidências protege alertas referenciados contra o job de retenção. [Coleta e recuperação](INVESTIGATION_LIFECYCLE.md)

Para repetir o E2E de operações, use o override de incidentes em um projeto novo. A exclusão do cenário ocorre apenas sobre dados de teste criados por ele:

```sh
docker compose -p opswatch-operations-check -f compose.yaml -f tests/e2e/incidents.compose.yaml up -d --build --wait
NODE_PATH="$PWD/tmp/opswatch-browser/node_modules" node tests/e2e/operations.cjs
docker compose -p opswatch-operations-check -f compose.yaml -f tests/e2e/incidents.compose.yaml stop
```

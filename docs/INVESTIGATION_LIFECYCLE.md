# Ciclo de investigação

Abra um incidente real e escolha **Iniciar investigação**. Administrator e Member podem iniciar, cancelar e retomar. Viewer pode consultar. Pedidos simultâneos para o mesmo incidente retornam a investigação ativa existente. Cada investigação registra solicitante, estado, versão de execução, tentativas, próxima execução e histórico.

| Etapa | Saída persistida |
| --- | --- |
| Inicializar contexto | Janela imutável de até 30 min antes e 5 min depois da abertura, limitada ao momento da coleta, e até 10 alertas associados. |
| Identificar serviços | Referência do serviço do incidente. |
| Identificar fontes | Até uma fonte ativa de cada tipo e hash da configuração do vínculo. |
| Coletar métricas | Até 80 amostras distribuídas na janela, com fonte, métrica e seletor. |
| Coletar logs | Até 20 linhas, redigidas, com até 512 bytes de texto cada. |
| Normalizar evidências | IDs das evidências persistidas e validadas. |
| Preparar contexto | Referências validadas e decisão de privacidade. |
| Analisar evidências | Tentativas, uso e relatório estruturado v1. O checkpoint só é confirmado junto com o relatório. |

O PostgreSQL guarda até 12 evidências por investigação nesta sequência. Cada amostra tem limite de 16 KiB. Metadados têm limite de 4 KiB. O alerta original mantém seu ID e recebe marca de proteção contra retenção, além da chave estrangeira no catálogo. As consultas de leitura reutilizam os limites dos conectores de telemetria. Se a fonte estiver ausente no planejamento, a etapa registra a ausência. Se a configuração mudar depois do planejamento, a execução falha com `source_changed`. Restaure a configuração anterior para retomar ou inicie outra coleta.

## Fila, cancelamento e recuperação

A própria linha da investigação é o job persistente. A aquisição usa trava transacional, seleção com bloqueio de linha e concorrência configurável de um ou dois leases por banco. Na coleta, cada lease dura 30 segundos e a etapa tem orçamento de 12 segundos. Na análise, o lease dura 75 segundos e a chamada tem prazo total de 45 segundos. O commit tem orçamento próprio e exige o dono, a versão e o lease válido. Evidências, checkpoint e avanço são gravados juntos. O desligamento solicita liberação da etapa interrompida. Após uma parada abrupta, outro worker recupera o lease expirado.

Na coleta, falhas temporárias voltam para a fila com atrasos de 3 e 6 segundos, com até três tentativas por etapa. A análise tem seu próprio orçamento. Antes de enviar uma solicitação, o Go reserva a tentativa no PostgreSQL. Ao recuperar a execução, marca a reserva anterior como interrompida e reconstrói o contexto pelos checkpoints confirmados. A nova chamada gera uma resposta completa. O provedor ainda pode contabilizar uma chamada interrompida. Cancelar revoga o lease imediatamente e solicita o cancelamento da geração. Uma resposta tardia não pode gravar um relatório.

Investigações existentes com os sete checkpoints podem ser retomadas com um provedor verificado. `Waiting for Provider` indica que falta uma rota compatível ou orçamento. `Rate Limited` indica espera com horário de nova tentativa. `Completed` exige um relatório validado. `Inconclusive` indica coleta sem evidência ou relatório com evidência insuficiente. `Failed` e `Cancelled` refletem falha ou cancelamento. Retomar mantém o histórico e as reservas de orçamento da investigação. [Política, fallback e teste de análise](AI_ROUTING.md)

## Verificação local

Use um projeto isolado, os overrides de observabilidade e incidentes, `OPSWATCH_PORT=18086`, uma senha de banco descartável e os tokens de teste. Reutilize o Playwright do [guia de observabilidade](OBSERVABILITY.md). O teste pausa o Loki de teste depois de preparar os dados, verifica o checkpoint de métricas, reinicia o Go durante a etapa de logs e depois retoma o Loki.

```sh
docker compose -p opswatch-investigation-check -f compose.yaml -f tests/e2e/observability.compose.yaml -f tests/e2e/incidents.compose.yaml up -d --build --wait
NODE_PATH="$PWD/tmp/opswatch-browser/node_modules" node tests/e2e/investigator.cjs
docker compose -p opswatch-investigation-check -f compose.yaml -f tests/e2e/observability.compose.yaml -f tests/e2e/incidents.compose.yaml stop
```

Para a suíte Go com banco, use `OPSWATCH_TEST_DATABASE_URL` em uma base PostgreSQL descartável e vazia.

# Ensaio de carga da candidata

Execute em projeto vazio no próprio computador. A carga usa somente o webhook local autenticado, dados sintéticos, Prometheus do laboratório e IA simulada. Cada rajada tem quatro clientes. As fases executam 12 ingestões, 24 leituras de incidentes, 24 consultas de métricas e seis criações de investigação. O teste reinicia o OpsWatch durante uma tentativa reservada, confirma um relatório por job e repete com um timeout induzido. O PostgreSQL permanece ativo durante esse reinício. O E2E de primeiro incidente cobre também reinício do banco.

Defina as credenciais de laboratório conforme o [guia](FIRST_INCIDENT.md), use porta livre e configure as variáveis. Exemplo Bash:

```bash
export OPSWATCH_E2E_PROJECT=opswatch-rc-load-local OPSWATCH_PORT=18514
export OPSWATCH_E2E_URL=http://127.0.0.1:18514 OPSWATCH_RC_LOAD_ISOLATED=1
docker compose -p "$OPSWATCH_E2E_PROJECT" -f compose.yaml -f lab/compose.yaml -f tests/e2e/ai.compose.yaml up -d --build --wait
node tests/e2e/rc-load.cjs
docker compose -p "$OPSWATCH_E2E_PROJECT" -f compose.yaml -f lab/compose.yaml -f tests/e2e/ai.compose.yaml stop
```

Em PowerShell, use `$env:NOME='valor'` para as quatro variáveis e `$env:OPSWATCH_E2E_PROJECT` no argumento de projeto. O script verifica projeto dedicado, porta loopback, estado vazio e política local-only. Os resultados saem como JSON agregado, com amostras de CPU e memória de quatro containers. Use uma nova instância por rodada.

## Resultado local

Docker Desktop com containers Linux amd64. Rajadas curtas e independentes, medidas do cliente. As taxas descrevem somente essas rajadas.

| Operação | Chamadas | p50 | p95 | Sucessos/s | Erros |
| --- | ---: | ---: | ---: | ---: | ---: |
| Ingestão autenticada | 12 | 38,6 ms | 110,3 ms | 65,5 | 0 |
| Detalhe de incidente | 24 | 3,4 ms | 13,0 ms | 771,9 | 0 |
| Métricas Prometheus | 24 | 7,1 ms | 11,3 ms | 507,7 | 0 |
| Enfileiramento | 6 | 16,7 ms | 19,7 ms | 202,3 | 0 |

A reserva de análise interrompida foi observada 1,217 s após iniciar a submissão dos jobs, incluindo coleta e polling. O readiness voltou em 1,349 s após iniciar o restart. Os seis relatórios ficaram disponíveis em 5,528 s após a primeira submissão, a 1,09 relatórios/s nesse cenário simulado. A tentativa foi marcada como interrompida e os sete checkpoints anteriores foram preservados.

O teste de timeout deixou o job aguardando provedor, sem relatório e com os sete checkpoints intactos. Em 17 amostras por serviço, os maiores valores observados de CPU e memória de container foram 17,53% e 29,15 MiB no OpsWatch, 15,26% e 56,05 MiB no PostgreSQL, 2,59% e 27,32 MiB no Prometheus e 4,38% e 45,71 MiB no Loki. Os máximos de CPU e memória podem vir de amostras diferentes.

Essas medições não dimensionam capacidade de produção. As amostras de `docker stats` têm resolução de segundos e podem perder picos das rajadas, que duraram poucos milissegundos.

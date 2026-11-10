# Perfil de laboratório e diagnóstico do Ollama

## Perfis

| Perfil | Uso | Hardware |
| --- | --- | --- |
| Padrão reproduzível | Execute [o E2E do primeiro incidente](FIRST_INCIDENT.md#teste-automatizado-e-encerramento) com o override `tests/e2e/ai.compose.yaml`. Prometheus, Loki, Alertmanager e PostgreSQL são reais. A geração é simulada. | CPU e Docker com containers Linux. Para começar, reserve 2 vCPU e 4 GiB para Docker e navegador. É uma estimativa de planejamento. |
| Inferência opcional | Use Ollama com cloud desativada, endpoint privado autorizado e modelo instalado. Para o ensaio CPU, use uma tentativa e comece com 768 tokens de saída. A aplicação continua validando o relatório v1. | O perfil foi medido em Ryzen 7 5700X, 16 threads lógicas, 16 GiB de RAM e sem GPU para inferência. Reserve pelo menos 2 GiB livres além da stack como ponto de partida e prefira 4 GiB de folga. Não medimos o menor host suportado. |

O [guia de primeiro incidente](FIRST_INCIDENT.md) mostra a inicialização, os tokens do laboratório, o endpoint Ollama e o encerramento preservando os volumes. Para o E2E real, defina `OPSWATCH_LAB_LIVE_OUTPUT_TOKENS=768` junto com a URL e o modelo já configurados. Para repetir apenas a medição, use um servidor de teste novo no loopback, com cloud desativada, sem outros pedidos e com os dois modelos locais instalados. Em `backend`:

```powershell
$env:OPSWATCH_PROFILE_OLLAMA_URL = 'http://127.0.0.1:11445'
$env:OPSWATCH_PROFILE_OLLAMA_MODELS = 'qwen2.5:0.5b,smollm2:135m-instruct-q4_0'
go test -v -count=1 -timeout 7m -run '^TestOllamaLocalProfile$' ./internal/investigator
```

Em Bash, exporte as mesmas variáveis. A medição usa streaming somente no perfil para observar o primeiro fragmento de conteúdo. O worker usa resposta agregada. O teste usa prompt, schema, temperatura e opções equivalentes para evidências sintéticas. Não registra prompts ou respostas. A aprovação do teste indica que o servidor concluiu o protocolo. A validade do relatório aparece em `report_valid`. [Campos retornados pelo Ollama](https://docs.ollama.com/api/chat)

## Medições

Ollama 0.40.16 em CPU. Uma execução por combinação. Contexto é o valor solicitado de `num_ctx`, antes de arredondamentos do runner. Tokens são contadores retornados pelo Ollama. Os tempos são segundos.

| Modelo e amostra | Contexto | Entrada / saída | Carga | Primeiro conteúdo | Avaliação de entrada | Geração | Total | Relatório |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| Qwen 0.5B, completa fria | 3.700 | 1.061 / 131 | 1,071 | 4,187 | 3,108 | 4,547 | 8,734 | Válido |
| Qwen 0.5B, completa quente | 3.700 | 1.061 / 329 | 0,008 | 0,089 | 0,072 | 11,718 | 11,808 | Inválido |
| Qwen 0.5B, compacta | 2.947 | 709 / 161 | 0,847 | 3,019 | 2,163 | 5,322 | 8,342 | Válido |
| SmolLM2 135M, completa fria | 3.700 | 1.254 / 92 | 1,052 | 2,031 | 0,964 | 1,604 | 3,635 | Válido |
| SmolLM2 135M, completa quente | 3.700 | 1.254 / 768 | 0,011 | 0,041 | 0,021 | 10,927 | 10,967 | Truncado |
| SmolLM2 135M, compacta | 2.947 | 843 / 768 | 0,558 | 1,057 | 0,491 | 7,783 | 8,840 | Truncado |

A conexão HTTP local foi obtida em até 1,1 ms. Amostras de aproximadamente dois segundos registraram pico combinado de 759,5 MiB de memória residente de Ollama e runners. A maior taxa calculada em intervalos com os mesmos processos foi 50,1% da capacidade lógica do host, cerca de oito núcleos lógicos. Esse valor e os tempos são observações pontuais, sem extrapolação para outros hosts.

O timeout histórico do E2E ocorreu em um contexto de 1.302 tokens de entrada e saída que ainda não tinha terminado depois de cerca de 1.280 tokens gerados. Nessa execução o backend permitia até 2.048 tokens de saída. No perfil controlado, o Qwen gerou cerca de 28 a 30 tokens/s. Gerar 1.280 tokens nessa faixa consome cerca de 43 a 46 segundos só na decodificação. O carregamento frio medido ficou em torno de um segundo. A geração longa é a explicação sustentada para o timeout. Não há métricas por fase da chamada histórica cancelada.

Na nova tentativa E2E real com o checkout, o Qwen respondeu em 28,9 s com 1.025 tokens de entrada e 768 de saída. A saída atingiu o teto e foi registrada como `invalid_output`. O job ficou aguardando provedor no checkpoint 7. Essa configuração evita uma geração tão longa, mas a qualidade do relatório completo ainda não está validada para esse modelo.

A compactação experimental preservou os três IDs de evidência, as três condições HTTP e as amostras de métrica no início, pico e fim. A entrada Qwen caiu 33%. A técnica pode ser útil quando houver validação de qualidade com mais incidentes. Um perfil generalizável deve manter pontos extremos, linhas distintas e carimbos de tempo. As amostras originais e os checkpoints seguem no catálogo. A candidata mantém a seleção atual do worker.

## Limites, fila e recuperação

- Conexão TCP do adaptador até 2 s e handshake TLS, quando usado, até 4 s. O orçamento de cada tentativa no worker é de 45 s e inclui preparo no provedor, carregamento e geração. A etapa de análise tem até 60 s e lease de 75 s. A conexão, o carregamento e a geração são fases distintas da medição. O worker não recebe telemetria parcial da resposta agregada cancelada.
- A configuração de IA permite 256 a 4.096 tokens de saída, com padrão de 2.048 e limites adicionais por investigação e orçamento. O perfil de laboratório ajusta apenas o teto de saída e número de tentativas. Os timeouts do worker são fixos nesta candidata.
- O tempo em fila é medido separadamente no [ensaio de carga](RC_LOAD.md). Se o provedor atrasar, a tentativa é registrada como `timeout` e a política governa a espera ou nova rota. A tela explica a falha e aponta para as tentativas. O cenário controlado verifica que os sete checkpoints e as evidências de coleta permanecem disponíveis.

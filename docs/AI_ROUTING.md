# Roteamento de IA

## Configuração

Com uma conta Administrator, abra **Investigações → Configurações de IA**. Adicione um provedor, informe seu destino e credencial quando aplicável, salve, descubra os modelos e escolha um deles. Use **Testar conexão e verificar modelo** após salvar a escolha. O teste usa o catálogo e as capacidades disponíveis. A geração da primeira investigação valida o contrato de ponta a ponta. Prioridades menores têm precedência dentro da mesma classe de rota.

| Provedor | Como configurar | Verificação |
| --- | --- | --- |
| Ollama | Use a URL base de uma instância local alcançável pelo Go. Se o Go roda no Compose, `localhost` aponta para o contêiner do Go. | Lista modelos instalados, consulta capacidades e envia JSON Schema sem streaming. |
| OpenRouter | Informe uma API key e selecione um modelo anunciado no catálogo. | Verifica a chave, preço e capacidade, relê o catálogo por tentativa e envia o teto de preço. Usa JSON Schema para `structured_outputs` ou modo objeto JSON quando anunciado. Modelos `:free` e `openrouter/free` dependem de disponibilidade e preço verificado zero. |
| Google Gemini | Informe uma API key e escolha um modelo compatível com `generateContent`. | Usa resposta JSON nativa. Confirme a tarifa ou a gratuidade para a conta e o modelo selecionados. |
| OpenAI-compatible | Informe a base HTTPS, incluindo o prefixo da API, como `/v1`, e a chave se exigida pelo servidor. | Lista modelos por `/models`. Confirme suporte a `response_format: json_object`, `max_tokens` e preço ou gratuidade. A geração usa `/chat/completions`. |

O operador define `OPSWATCH_AI_TARGETS` com uma lista JSON de URLs base exatas para Ollama e OpenAI-compatible, por exemplo `["http://ollama:11434","https://provider.example/v1"]`. Ollama precisa resolver para endereços privados ou de loopback. O dialer bloqueia destinos especiais, valida o IP resolvido e impede redirecionamentos. OpenRouter e Gemini têm hosts fixos e precisam resolver para endereços públicos. O Go filtra identificadores e metadados de modelos remotos do Ollama e consulta o modelo novamente antes de enviar evidências. Para operação totalmente local, configure também `OLLAMA_NO_CLOUD=1` no servidor Ollama e controle sua saída de rede. [Modo local do Ollama](https://docs.ollama.com/faq)

Para salvar API keys, defina `OPSWATCH_AI_KEY` com 32 bytes aleatórios em Base64 padrão e guarde esse valor junto à estratégia de backup. A chave cifra as credenciais no PostgreSQL com AES-GCM e vincula o segredo ao tipo e ao destino. O navegador recebe apenas a indicação de que há chave configurada. Uma mudança na chave de cifragem exige recadastrar credenciais.

Referências das APIs. [OpenRouter](https://openrouter.ai/docs/api/api-reference/models/get-models) · [Gemini](https://ai.google.dev/api/generate-content) · [Ollama](https://docs.ollama.com/api/chat)

## Escolha, limites e privacidade

| Política | Comportamento |
| --- | --- |
| Manual | Tenta somente a rota selecionada. |
| Free First | Considera somente rotas verificadas como gratuitas. Cotas do provedor continuam valendo. |
| Local First | Prioriza Ollama. Pode recorrer a uma rota externa autorizada. |
| Custom Priority | Ordena as rotas elegíveis pela prioridade definida pelo administrador. |

Local-only começa ativo e exclui OpenRouter, Gemini e qualquer OpenAI-compatible. Para usar uma rota externa, o administrador precisa desativar local-only e habilitar explicitamente o compartilhamento em **Privacidade das investigações**. A lista de destinos aparece na configuração. O backend verifica a política por tentativa, inclusive fallback. Chamadas externas de descoberta e verificação também precisam de autorização.

O payload inclui o serviço e amostras selecionadas do catálogo persistido, com redação de padrões de segredo e limite agregado de 16 KiB. As evidências continuam sensíveis. O backend registra a autorização de cada tentativa externa e o hash do payload, preservando chaves, prompts e respostas brutas fora do histórico. No detalhe, o histórico informa destino, modelo, envio externo e troca de rota.

A configuração padrão reserva até 40.000 tokens por investigação, 2.048 de saída por tentativa, quatro tentativas, duas investigações simultâneas, 50 tentativas por dia UTC e gasto estimado zero. As opções de uso pago e fallback pago são separadas e começam desligadas. Tarifas de entrada e saída são em nanodólares por token. O teto da investigação usa micros de dólar. A reserva é transacional e conservadora. Tokens efetivamente reportados e estimativa calculada com a tarifa verificada ficam separados. O valor real faturado depende do fornecedor, sobretudo em contas cujo preço é declarado pelo operador ou quando a geração é interrompida após o envio.

## Recuperação

Falhas transitórias como 429, cota, timeout, 500/502/503/504 e falha de rede usam cooldown persistido por rota, backoff exponencial com jitter e `Retry-After` quando disponível. Quando Gemini retorna `RetryInfo`, o Go considera a maior espera anunciada. A execução pode escolher outra rota autorizada dentro dos limites. Uma credencial recusada, um modelo indisponível ou uma saída inválida esgota aquela rota para a investigação, até mudar a configuração. Uma recusa de segurança reconhecida encerra a análise com falha. Se as rotas elegíveis estão em cooldown ou o limite diário foi atingido, a investigação pode voltar à fila após o horário informado. Sem rota compatível, aguarda configuração e pode ser retomada pela interface.

O relatório v1 separa fatos, hipóteses, evidências favoráveis, contrárias e ausentes, riscos, recomendações e limitações. O Go valida o JSON completo e os IDs enviados ao modelo. Recomendações ficam disponíveis para revisão humana. A validação verifica o vínculo das referências. A interpretação continua sujeita à qualidade do modelo e das evidências.

## E2E local

Use um projeto Compose novo com senha descartável e tokens de bootstrap e Alertmanager de pelo menos 32 caracteres. Configure `OPSWATCH_PORT=18087` e reutilize o Playwright do [guia de observabilidade](OBSERVABILITY.md).

```sh
docker compose -p opswatch-ai-check -f compose.yaml -f tests/e2e/incidents.compose.yaml -f tests/e2e/ai.compose.yaml up -d --build --wait
NODE_PATH="$PWD/tmp/opswatch-browser/node_modules" node tests/e2e/ai.cjs
docker compose -p opswatch-ai-check -f compose.yaml -f tests/e2e/incidents.compose.yaml -f tests/e2e/ai.compose.yaml stop
```

O cenário usa Alertmanager e PostgreSQL reais e dois endpoints HTTP de teste no formato Ollama. O primeiro retorna 429. O segundo é interrompido por um reinício do Go durante a geração. O teste confirma fallback autorizado, sete checkpoints preservados, relatório único no oitavo checkpoint e histórico idêntico após novo reinício.

Para separar inferência real de mocks e reproduzir o laboratório com incidentes sintéticos, consulte a [matriz de validação](AI_PROVIDER_VALIDATION.md).

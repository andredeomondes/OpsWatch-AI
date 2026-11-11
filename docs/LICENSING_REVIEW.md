# Revisão do licenciamento da candidata

O `package.json` raiz declara MIT desde o commit inicial `133c0f1`. O pacote está marcado como privado. O checkout não contém um arquivo LICENSE ou um aviso de copyright do projeto. Os primeiros commits identificam Replit Agent como autor; os commits seguintes identificam André Deomondes. Esses metadados registram autoria de commits e não confirmam, por si, quem pode conceder a licença sobre todo o código, as contribuições e os assets.

Antes de criar o LICENSE, o responsável precisa confirmar o titular ou a entidade, os anos do aviso, o alcance da concessão sobre backend, frontend, documentação e marca e a autorização sobre a base gerada e contribuições recebidas. O texto MIT exige preservar o aviso de copyright e a permissão nas cópias abrangidas. [Texto MIT](https://opensource.org/license/mit)

## Decisão atual e escopo do beta

O projeto adotou um beta fechado com distribuição controlada e adiou a concessão MIT e a publicação pública de imagens e releases. O rascunho MIT e as verificações anteriores ficam como histórico. A decisão sobre MIT não determina as permissões para usar ou entregar a base, os assets e os componentes de terceiros no beta. A matriz atual identifica o conteúdo do bundle, os materiais presentes só na entrega do workspace e os bloqueios por formato de acesso. [Auditoria de procedência](PROVENANCE_REVIEW.md)

O proprietário declarou a criação dos logos e da identidade visual e informou que o desenvolvimento ocorreu sob sua direção, com uma parte inicial simples feita no Replit e assistência de ferramentas e IA. A origem de eventuais templates e trechos externos segue sem confirmação. O campo `license: MIT` no manifest é um registro histórico. A marca permanece separada de eventual licença do código. [Declarações e verificação dos assets](PROVENANCE_REVIEW.md#revisão-para-o-beta-fechado-em-11112026)

## Preparação MIT registrada antes da decisão do beta

O [inventário de avisos](../THIRD_PARTY_NOTICES.md) distingue o conteúdo da imagem final, as referências externas e as ferramentas de desenvolvimento. O [apêndice de textos](THIRD_PARTY_LICENSE_TEXTS.txt) reúne avisos das versões npm e Go incorporadas, a referência shadcn e os textos Alpine já conferidos.

A verificação usou o digest local da imagem amd64, os metadados de compilação do binário e o banco APK instalado. O build de auditoria registrou os módulos com bytes renderizados e reproduziu os hashes SHA-256 dos arquivos estáticos da imagem. Foram identificados 33 pacotes JavaScript, duas importações CSS, nove módulos Go externos e 16 pacotes APK. As dez receitas Alpine foram obtidas pelas revisões registradas no banco APK. A primeira tentativa de instrumentar o bundle falhou com identificadores virtuais do Rollup. Após normalizar os identificadores, a coleta passou e a saída foi comparada por hash.

O material coletado cobre os avisos npm e Go identificados. A imagem ainda exige os avisos restantes de Alpine e a preparação da fonte correspondente para os componentes GPL e MPL. O arquivo de OpenSSL do espelho consultado divergiu do checksum da receita. Foi anexado apenas o texto verificado na tag upstream. Antes da distribuição, conferir os avisos e as fontes exatas dos pacotes efetivamente publicados e verificar que o destinatário consegue obtê-los. [Obrigações da imagem](../THIRD_PARTY_NOTICES.md#pacotes-alpine-na-imagem-final)

A base do Replit, os componentes de origem provável shadcn, o cliente gerado e os arquivos de marca têm evidências de procedência parcial. As revisões copiadas, a autorização sobre as customizações e os direitos sobre a base, a especificação de entrada e os assets continuam pendentes. Os commits identificam quem adicionou os arquivos, sem comprovar titularidade. [Inventário de procedência](../THIRD_PARTY_NOTICES.md#assets-ícones-fontes-e-código-copiado)

O rascunho MIT permanece em `docs/LICENSE_MIT_DRAFT.txt`. Para finalizar, registrar as respostas do responsável:

1. Qual é o nome legal de cada titular e quais anos devem constar no aviso de copyright?
2. Quem tem autoridade para autorizar a distribuição sob MIT do backend, frontend, documentação e exemplos? A autorização abrange as contribuições e a base inicial gerada no Replit? Quais registros sustentam essa autorização?
3. Quais são os arquivos ou revisões de origem dos componentes copiados ou adaptados e da especificação que alimenta o Orval? Quais termos cobrem as adaptações e os arquivos gerados?
4. Quem produziu os PNGs e o favicon e sob quais termos? Existe autorização para redistribuir esses assets? A marca entra na concessão MIT ou terá condições próprias?

**Status:** a concessão MIT do código do projeto continua pendente. A distribuição da imagem também depende da conferência e inclusão dos avisos e fontes correspondentes ao digest publicado. Os componentes de terceiros continuam regidos pelos termos próprios.

## Origem e alcance da revisão (10/11/2026)

| Grupo | Evidência de origem | Situação dos direitos |
| --- | --- | --- |
| Backend Go, integrações, fluxos reais React, laboratório, testes e documentação do OpsWatch | Introduzidos principalmente em `b6f3b40`, `e803655` e `8a4b53e`; mudanças específicas do produto | Autoria dos commits não substitui confirmação do titular e autorização para distribuir contribuições |
| Estrutura inicial dos artifacts, sandbox e componentes do protótipo | Commits iniciais `133c0f1` e `c3e4537`, atribuídos a Replit Agent | Gerado por ferramenta; não há concessão global de direitos documentada no checkout |
| `lib/api-client-react/src/generated` e `lib/api-zod/src/generated` | Cabeçalhos identificam Orval v8.5.3 e especificação OpenAPI 0.1.0 | Conferir direitos da especificação de entrada e avisos eventualmente copiados; a licença do gerador não resolve sozinha a do resultado |
| `artifacts/*/src/components/ui` | `components.json`, estrutura shadcn/Radix e comentários de customização `@replit` | shadcn upstream publica MIT, copyright 2023 shadcn; a revisão exata copiada não está registrada. Preservar os avisos aplicáveis e confirmar procedência das customizações ([upstream](https://github.com/shadcn-ui/ui/blob/main/LICENSE.md)) |
| Logos e assets da marca | Arquivos presentes; a conversa registra geração com IA | Falta documentar procedência, condições de uso e escopo da concessão da marca; não inferir titular pela conta Git |
| Dependências npm e Go | Manifests, lockfile, metadados e textos distribuídos | Licenças próprias continuam aplicáveis; não se tornam MIT por causa da declaração da raiz |

Não foi criado um `LICENSE` definitivo. [Rascunho MIT](LICENSE_MIT_DRAFT.txt) contém campos explícitos para confirmar titular e anos. O responsável deve confirmar também direitos sobre a base gerada, contribuições e assets e decidir o alcance da marca. A declaração MIT existente no manifest não resolve essas pendências.

## Dependências examinadas

O inventário local usa `pnpm@10.34.9 --filter @workspace/opswatch-ai licenses list --json` e os arquivos de licença dos módulos Go usados por `cmd/opswatch`. Inclui ferramentas de build, pois o frontend declara suas dependências em devDependencies. O inventário de instalação não determina sozinho o que foi incorporado no bundle.

| Identificação pnpm | Pacotes instalados |
| --- | ---: |
| MIT | 197 |
| ISC | 19 |
| BSD-3-Clause | 4 |
| Apache-2.0 | 3 |
| MPL-2.0 | 1 |
| CC-BY-4.0 | 1 |
| 0BSD | 1 |
| MIT AND ISC | 1 |
| Unlicense | 1 |
| Unknown | 0 |

Entre os componentes usados estão React e Zod sob MIT, Lucide React sob ISC e bibliotecas de gráficos com avisos ISC/BSD. Os nove módulos externos no grafo do binário Go usam MIT, no grupo pgx, e BSD no grupo `golang.org/x`. Os respectivos arquivos LICENSE foram conferidos no cache local. A distribuição do binário também precisa considerar o aviso do Go e os avisos das bibliotecas incorporadas.

O inventário anterior tinha 232 pacotes, incluindo três Unknown. Após a retirada dos plugins do frontend, o inventário selecionado contém 228 pacotes e zero Unknown. Não houve atualização das versões mantidas no lockfile; saiu também a dependência transitiva exclusiva `modern-screenshot`. A presença física de pacotes no store não significa que continuem no grafo do frontend.

## Plugins Replit

A revisão inspecionou os arquivos instalados e consultou `npm view NOME@VERSÃO name version license repository --json` no registry oficial. Nos três casos, os campos license/repository estavam ausentes e não havia LICENSE, NOTICE ou COPYING no pacote instalado. Ausência de informação não equivale a permissão de redistribuição.

| Plugin/version | Utilização anterior no OpsWatch | Entra no build padrão? | Decisão |
| --- | --- | --- | --- |
| `@replit/vite-plugin-cartographer@0.5.21` | Inspetor/instrumentação visual; importado somente fora de produção com `REPL_ID` | Não nesse perfil | Removido do manifest e Vite do produto; permanece no sandbox, que ainda o importa |
| `@replit/vite-plugin-dev-banner@0.1.2` | Banner de preview Replit; mesma condição de ambiente, e transformação restrita a `serve` | Não | Removido do produto e do catálogo/lock, pois não há outro consumidor |
| `@replit/vite-plugin-runtime-error-modal@0.0.6` | Overlay de erros; chamada incondicional na configuração, mas `apply` limita a `serve` sem SSR | Não | Removido do produto; o tratamento nativo do Vite permanece. Sandbox mantém seu uso |

Referências dos pacotes: [cartographer](https://www.npmjs.com/package/@replit/vite-plugin-cartographer/v/0.5.21), [dev-banner](https://www.npmjs.com/package/@replit/vite-plugin-dev-banner/v/0.1.2), [runtime-error-modal](https://www.npmjs.com/package/@replit/vite-plugin-runtime-error-modal/v/0.0.6).

Esses recursos opcionais do editor Replit não são necessários ao desenvolvimento local ou à imagem self-hosted. Nenhuma biblioteca substituta foi adicionada. A comparação da saída de produção com a imagem local anterior `opswatch-local:pilot-consolidated` confirmou arquivos idênticos por SHA-256 e ausência dos marcadores específicos de injeção dos plugins nos HTML/JS, antes e depois. Isso comprova o perfil padrão inspecionado, não qualquer configuração customizada de build.

### Pendências fora do grafo do produto

Na auditoria anterior, o sandbox independente ainda usava cartographer e runtime-error-modal; remover os pacotes sem tratar esse consumidor quebraria sua configuração. Seus termos continuavam desconhecidos. A remoção posterior apenas do runtime-error-modal está registrada abaixo. A raiz também declara `@replit/connectors-sdk@0.4.3`, sem imports encontrados no código nem license/repository ou arquivo de licença na distribuição instalada. Ele não faz parte do grafo selecionado do frontend; sua remoção é um incremento separado de limpeza do workspace. Não distribuir o repositório completo como se todo conteúdo estivesse licenciado sob MIT.

A tentativa de inventário de todo o workspace falhou por índice ausente no store pnpm (`@types/cookie-parser`). Portanto, o inventário de 228 pacotes cobre o frontend selecionado, não certifica todos os pacotes legados do monorepo. Nenhuma ausência de licença foi convertida em aprovação.

## Configuração legada do Replit

Os manifests de preview, a configuração raiz, o guia de scaffold e o hook de pós-merge do Replit foram retirados do checkout. O histórico Git mantém esses arquivos como evidência para a auditoria abaixo.

## Auditoria dos consumidores legados do sandbox — 10/11/2026

Escopo documental sobre `4ceb8c9`, na branch `dev/opswatch-foundation`. Nenhum consumidor, dependência, configuração ou arquivo gerado foi removido ou alterado neste incremento.

### Pontos de utilização e finalidade

| Componente | Declarações e utilização efetiva | Finalidade e licença |
| --- | --- | --- |
| `@replit/vite-plugin-cartographer@0.5.21` | `artifacts/mockup-sandbox/package.json`; catálogo em `pnpm-workspace.yaml`; catálogo, importer do sandbox, resolução e snapshot em `pnpm-lock.yaml`. Único import executável encontrado: `artifacts/mockup-sandbox/vite.config.ts`, import dinâmico e chamada `cartographer({root: …})` | Instrumentação/inspeção visual Replit; ativado quando `NODE_ENV !== "production"` e `REPL_ID` está definido. Licença não identificada |
| `@replit/vite-plugin-runtime-error-modal@0.0.6` | Mesmo manifest, catálogo e seções de lockfile. Único import executável encontrado: `artifacts/mockup-sandbox/vite.config.ts`, import estático e chamada `runtimeErrorOverlay()` | Overlay de erros em desenvolvimento. O código instalado limita `apply` a `env.command === "serve" && !config.ssr`. Licença não identificada |
| `@workspace/mockup-sandbox@2.0.0` | Descoberto pelo glob `artifacts/*` do workspace. `artifacts/mockup-sandbox/.replit-artifact/artifact.toml` registra o canvas `/__mockup`, porta 8081 e `pnpm --filter @workspace/mockup-sandbox run dev` | Servidor independente de pré-visualização de componentes; privado no manifest, sem licença própria identificada. Isso não concede direitos de redistribuição |
| `mockupPreviewPlugin.ts` (código local) | Importado pelo Vite do sandbox; incluído no seu tsconfig. Usa `fast-glob` e `chokidar` para descobrir arquivos TSX, gerar `src/.generated/mockup-components.ts` e acompanhar adição/remoção de mockups | Sustenta a galeria e `/preview/<componente>` do `src/App.tsx`; independente dos dois plugins Replit e do SDK. Direitos de origem seguem a revisão da base gerada |
| `@replit/connectors-sdk@0.4.3` | Declarado apenas no `package.json` raiz e no importer/resolução/snapshot do lockfile; nenhum import encontrado nos fontes, testes ou scripts versionados | README o descreve como cliente de identidade, conexões e proxy OpenInt. Não é o mecanismo de preview. Sem licença identificada; permanece inalterado |

As demais ocorrências dos nomes dos plugins nos arquivos versionados são referências documentais nesta revisão; não há consumidor executável remanescente no frontend principal. O mapa gerado do sandbox está vazio e não há arquivos de mockup no diretório esperado `src/components/mockups` neste checkout. A galeria e o gerador continuam sendo funcionalidades existentes: não se deve confundir ausência de exemplos cadastrados com autorização para apagar o servidor.

### Dependências e necessidade para o OpsWatch

- Não foi encontrada dependência de pacote ou import entre sandbox e frontend principal, em qualquer direção, nem entre sandbox e SDK. O frontend depende de `@workspace/api-client-react`, que depende de React/TanStack; o sandbox declara bibliotecas diretamente. Ambos compartilham catálogo, lockfile e `tsconfig.base.json`, não componentes por import. O `/demo` pertence ao frontend principal e não depende do canvas.
- Os plugins não declaram o SDK como dependência e a busca nas distribuições instaladas não encontrou referência ao SDK. Cartographer declara Babel parser/traverse/types, `magic-string` e `modern-screenshot`; runtime-error-modal declara `@jridgewell/trace-mapping`. O SDK não declara dependências. Compartilhar o namespace Replit não cria uma ligação funcional entre esses componentes.
- Desenvolvimento do produto: o comando filtrado do frontend e o backend Go não iniciam o sandbox. O canvas Replit o inicia separadamente conforme seu artifact. Não há evidência de necessidade para desenvolver ou executar os fluxos do OpsWatch; seu uso manual fora do checkout não foi observado.
- Build/typecheck globais: `package.json` raiz executa build recursivo e typecheck com filtro `./artifacts/**`, portanto **inclui o sandbox**. Não afirmar que ele está desligado de todos os comandos de desenvolvimento. `tsconfig.json` raiz referencia apenas bibliotecas, mas o script complementar inclui os artifacts.
- Testes/CI: nenhum E2E ou fixture inspecionado referencia o canvas. `.github/workflows/quality.yml` instala e verifica `@workspace/opswatch-ai...` e constrói a imagem do produto; não executa o build do sandbox. A auditoria pnpm inicial consulta o workspace e depois filtra pelo grafo do produto, portanto alterações no lockfile ainda exigem conferir esse processo.
- `scripts/post-merge.sh`, referenciado pela configuração Replit, faz instalação global congelada e depois `pnpm --filter db push`. Não foi executado: o hook não é uma validação documental e pode alterar banco. Uma futura limpeza precisa considerar a instalação global, sem introduzir alterações de banco nesse recorte.

### Docker: contexto, estágio intermediário e imagem final

`backend/Dockerfile` copia manifests da raiz, do frontend e de `lib/api-client-react`; copia fontes apenas do frontend e dessa biblioteca. Não copia nem compila o sandbox. `.dockerignore` não exclui explicitamente seu diretório: ele pode integrar o contexto enviado ao builder, o que é diferente de entrar em uma camada da imagem.

Foram inspecionadas, sem rebuild, as imagens locais produzidas no incremento anterior:

| Artefato | Resultado observado |
| --- | --- |
| Estágio frontend `opswatch-local:licensing-frontend` | Sem diretório do sandbox ou pacotes dos dois plugins; **SDK da raiz presente** em `/src/node_modules/.pnpm/@replit+connectors-sdk@0.4.3`. A instalação filtrada não excluiu esse pacote da raiz |
| Imagem final `opswatch-local:licensing-review`, ID `sha256:aae94470686144b8391d2efbd2e614b2c3b5b92d6dd3c8105665eeb63094c2ba` | Dockerfile e inspeção de `/app` e `/usr/local` mostram binário Go e arquivos estáticos, sem diretórios de sandbox, SDK, plugins ou `node_modules` nesses caminhos. Busca nos HTML/JS não encontrou marcadores `mockup-preview`, `mockup-sandbox`, `@replit/connectors-sdk`, `runtime-error-plugin`, `data-replit-metadata` ou `REPLIT_APP_THEME_TOKENS` |

A ausência observada é específica dessas imagens e do Dockerfile atual. A busca de strings isolada não prova exclusão de código minificado; a conclusão combina o grafo de imports, os COPY multi-stage e a inspeção dos arquivos. Compartilhar cache/estágios de build ou distribuir o código completo requer avaliar os componentes ali presentes, mesmo que não entrem na imagem final.

### Metadados e permissões

Nesta auditoria foram repetidas consultas `npm view PACOTE@VERSÃO name version license repository --json` ao registry oficial para os dois plugins e o SDK. As três consultas retornaram nome e versão, sem license/repository. Os três manifests instalados também não trazem esses campos; a busca recursiva por LICENSE, NOTICE e COPYING em suas distribuições não encontrou textos. O README do SDK identifica a finalidade, sem conceder licença. Não foi presumida licença MIT a partir do namespace, de `private: true` ou do manifest raiz.

Referências das versões: [cartographer](https://www.npmjs.com/package/@replit/vite-plugin-cartographer/v/0.5.21), [runtime-error-modal](https://www.npmjs.com/package/@replit/vite-plugin-runtime-error-modal/v/0.0.6), [SDK](https://www.npmjs.com/package/@replit/connectors-sdk/v/0.4.3). Os direitos sobre o código local do sandbox também continuam dependentes da confirmação de origem já documentada. Não foram adicionadas autorizações presumidas.

### Alternativas e próximos incrementos atômicos

1. **Recomendado: retirar somente o consumidor de runtime-error-modal do sandbox.** Remover import/chamada e dependência direta, e então catálogo/resolução/snapshot se não houver outro consumidor. Manter o sandbox e seu `mockupPreviewPlugin`; não adicionar biblioteca substituta. Perde-se o overlay específico Replit, mantendo o diagnóstico nativo do Vite. Validar instalação congelada, typecheck/build do sandbox, galeria, preview de uma fixture temporária e HMR/erro de desenvolvimento. Commit sugerido: `build(sandbox): remove Replit runtime error overlay`.
2. **Retirar cartographer em outro incremento.** Remover apenas sua importação condicional, dependência e registros exclusivos. Perde-se a inspeção/instrumentação visual Replit; preservar geração e preview. Validar com e sem `REPL_ID`, galeria, preview/HMR e ausência de scripts injetados. Conferir o lockfile sem atualizar versões mantidas. Commit sugerido: `build(sandbox): remove Replit canvas instrumentation`.
3. **Decidir sobre o sandbox após preservar seu funcionamento sem plugins.** Manter como ferramenta opcional é viável. Removê-lo inteiro eliminaria o serviço canvas `/__mockup`, preview, watcher, componentes e descoberta global do pacote. Se seu abandono for confirmado, tratar diretório, artifact, catálogo/lock e referências como uma mudança lógica própria; validar scripts globais e frontend/Docker. Não apagar apenas os pacotes enquanto o Vite ainda os importa.
4. **SDK da raiz: incremento independente e posterior.** Confirmar novamente ausência de consumidores e remover manifest/lock sem misturar com a limpeza do sandbox. Validar instalação da raiz e Docker, inclusive ausência no estágio intermediário; manter os avisos de terceiros e demais versões.

A remoção integral do sandbox não é o menor passo necessário para eliminar os consumidores sem licença identificada. Substituir os dois plugins por outras bibliotecas também não é necessário para preservar o preview local; as integrações específicas do editor seriam explicitamente retiradas e documentadas.

### Verificação desta auditoria documental

Foram lidos manifests, catálogos, lockfile, configs Vite/TypeScript/Replit, gerador, App, scripts globais, CI, Dockerfile e testes; realizadas buscas nos arquivos versionados e inspeções das distribuições e das duas imagens locais. As consultas npm tiveram sucesso. Não foram executados build, Go tests, typecheck ou E2E novamente: nenhum código ou configuração foi alterado, e a auditoria não pretende validar antecipadamente as remoções propostas. Links locais e `git diff --check` são verificados antes do commit documental. Nenhum serviço persistente foi iniciado, volume alterado, hook executado ou recurso externo modificado.

## Remoção do runtime-error-modal no sandbox — 10/11/2026

Incremento sobre `80a6547`: removidos somente o import e a chamada `runtimeErrorOverlay()` de `artifacts/mockup-sandbox/vite.config.ts`, a dependência direta do manifest do sandbox e os registros exclusivos no catálogo e lockfile. A busca final não encontrou referências executáveis/configuráveis restantes a esse plugin no sandbox, catálogo ou lockfile. As referências históricas nesta documentação foram preservadas. O diff do lockfile contém somente exclusões do pacote; nenhuma versão mantida foi atualizada. `@jridgewell/trace-mapping` permanece necessário a outros consumidores.

O overlay adicional do Replit para erros de execução deixa de existir. Ele não participa da descoberta de componentes, do preview ou do HMR. Não foi adicionada biblioteca substituta. O teste do diagnóstico nativo do Vite cobre erro de compilação/sintaxe e recuperação, não promete reproduzir o antigo overlay de erros de execução.

Validação efetivamente executada em Docker Linux, Node 24 e pnpm 10.34.9:

| Verificação | Resultado |
| --- | --- |
| Instalação do sandbox com `pnpm --filter @workspace/mockup-sandbox... install --frozen-lockfile` | Aprovada, incluindo scripts de instalação, em imagem de teste baseada no estágio frontend local. Lockfile aceito sem nova resolução; nenhuma dependência substituta adicionada |
| `pnpm --filter @workspace/mockup-sandbox run typecheck` | Aprovado |
| `PORT=5173 BASE_PATH=/__mockup pnpm --filter @workspace/mockup-sandbox run build` | Aprovado |
| Servidor `pnpm --filter @workspace/mockup-sandbox run dev` | Inicializado e acessado via `127.0.0.1:18563`, com base `/__mockup` |
| Preview e geração | Playwright confirmou a galeria, a descoberta de uma fixture TSX criada após iniciar o servidor e sua renderização em `/__mockup/preview/RuntimeRemovalFixture` |
| HMR/Fast Refresh | Alteração do texto v1 → v2 apareceu sem navegação/reload; contador React continuou em 1 e marcador da página foi preservado |
| Diagnóstico nativo | Erro de sintaxe controlado exibiu `vite-error-overlay`; corrigir a fixture removeu o overlay e renderizou v3 |
| Frontend principal e imagem final | `docker build -f backend/Dockerfile -t opswatch-local:runtime-removal .` aprovado, com instalação congelada, typecheck e build do frontend principal; build Go reutilizou cache |
| Exclusão de legados na imagem final | Busca de diretórios e marcadores em `/app`, `/usr/local` e HTML/JS não encontrou sandbox, plugins, SDK ou `node_modules`. Todas as camadas RootFS são idênticas às da imagem anterior `opswatch-local:licensing-review` |
| Preservação do escopo | `git diff --exit-code 80a6547 -- artifacts/opswatch-ai package.json` sem diferenças; cartographer e SDK continuam instalados no ambiente de teste, e runtime-error-modal está ausente |

Dockerfile e script Playwright temporários ficaram em `tmp/`, ignorado pelo Git. A fixture e as alterações do mapa gerado ocorreram apenas no filesystem do container `opswatch-sandbox-runtime-check`, sem mount de fontes ou volumes do projeto. O servidor de teste foi parado ao concluir. Não foram alterados o frontend principal, cartographer, SDK, configurações de rede do repositório ou fontes geradas no checkout. Nenhum teste Go de domínio ou CI hospedada foi executado neste recorte de configuração frontend.

Próximo incremento mínimo: retirar somente cartographer do sandbox, com validação do preview/HMR e dos perfis com e sem `REPL_ID`. O SDK da raiz continua sendo uma pendência independente, presente no estágio intermediário de build; não na imagem final inspecionada. A situação desconhecida das licenças remanescentes e os demais bloqueios de publicação continuam válidos.

## Remoção do cartographer no sandbox

O `@replit/vite-plugin-cartographer@0.5.21` instrumentava componentes para a inspeção visual no canvas Replit. Seu import dinâmico era habilitado fora de produção com `REPL_ID` definido. A galeria, a descoberta de componentes e o preview local usam `mockupPreviewPlugin`, e o HMR usa Vite e React. A inspeção visual específica do Replit foi retirada. A integração com o editor hospedado não foi exercitada.

O incremento retirou o import condicional e sua configuração Vite, a dependência do manifest do sandbox e os registros correspondentes no catálogo e lockfile. O pnpm também retirou `modern-screenshot@4.7.0`, cujo único consumidor era o plugin. O diff do lockfile contém apenas exclusões. O SDK da raiz e o frontend principal foram conferidos contra o commit anterior e permanecem intactos.

- A instalação com `--frozen-lockfile`, o typecheck e o build do sandbox passaram em Docker Linux com pnpm 10.34.9.
- O Playwright validou a galeria, o preview de uma fixture descoberta depois da inicialização, o HMR com estado React preservado e a recuperação após erro de sintaxe. Os testes passaram com e sem `REPL_ID`. A primeira tentativa expirou esperando o evento `load`. A repetição verificou diretamente a renderização e a interação após a navegação.
- A busca nos manifests e no lockfile e o inventário recursivo `pnpm list -r --depth Infinity --json` no ambiente de teste confirmaram a ausência do plugin.
- O build do frontend principal passou via `backend/Dockerfile`. A imagem final contém o executável e o frontend estático, mantém as mesmas camadas RootFS da imagem anterior e passou na busca por diretórios e marcadores legados.

O próximo bloqueio de dependência é `@replit/connectors-sdk@0.4.3`, declarado na raiz e sem licença identificada. A confirmação de titularidade e os avisos de terceiros continuam pendentes para publicação.

## Remoção do SDK Replit da raiz

No commit-base `e908149`, as únicas referências fora da documentação estavam na dependência direta do `package.json` raiz e nas entradas de importer, resolução e snapshot do `pnpm-lock.yaml`. O snapshot do SDK era vazio. A busca por nome de pacote, export `ReplitConnectors` e alias `@openint` em fontes, scripts, testes e configurações versionados não encontrou consumidores. O README descreve um cliente de identidade, conexões e proxy OpenInt para Repls. O SDK era instalado por causa do manifest raiz, inclusive no estágio intermediário anterior, sem uso identificado no desenvolvimento, build, testes ou runtime do produto.

A consulta ao [registro oficial npm](https://www.npmjs.com/package/@replit/connectors-sdk/v/0.4.3) com `npm view` retornou nome e versão, sem campos de licença, repositório ou dependências. A distribuição instalada não continha LICENSE, COPYING ou NOTICE. A licença permanece desconhecida para essa versão histórica.

| Área | Resultado |
| --- | --- |
| Dependências removidas | SDK 0.4.3 da raiz e suas entradas exclusivas no lockfile. Os três plugins Replit já haviam saído em incrementos anteriores. Nenhuma versão mantida mudou |
| Licenças identificadas | `pnpm -r licenses list --json` em instalação limpa identificou MIT, ISC, BSD, Apache-2.0, Python-2.0, CC-BY-4.0, MPL-2.0, 0BSD, Unlicense e expressões compostas. O inventário Go anterior continua aplicável |
| Licenças desconhecidas | O inventário npm limpo não apresentou categoria Unknown. Isso registra metadados de pacotes instalados. A revisão da origem dos componentes copiados e das camadas da imagem continua pendente |
| Código próprio | Confirmar titular, anos e direitos de distribuição sobre contribuições e a base gerada antes de adotar a licença MIT definitiva |
| Assets e componentes de terceiros | Confirmar os direitos dos assets e dos componentes copiados e preparar os avisos exigidos no artefato efetivamente distribuído |

A instalação congelada dos nove projetos passou em Docker Linux com pnpm 10.34.9. O grafo instalado recursivo e a busca em `node_modules` nesse ambiente limpo confirmaram a ausência do SDK. A consulta inicial no host mostrou links residuais de uma instalação anterior como `unsavedDependencies`. A verificação foi repetida em ambiente limpo para separar esses resíduos do grafo resolvido. Passaram o lint Biome da CI, typecheck e builds do sandbox e frontend e build Docker de produção. A imagem final manteve as mesmas camadas RootFS da anterior, e a busca em `/app`, `/usr/local` e no frontend estático não encontrou o SDK.

O E2E `tests/e2e/first-incident.cjs` passou com a imagem recém-construída em um projeto Compose isolado. Validou telemetria, alerta e incidente reais, investigação com adaptador de IA simulado, resolução e persistência após reinício de PostgreSQL e aplicação. Na primeira tentativa, o bootstrap recusou o token sintético por ter menos de 32 caracteres. A repetição usou um token de teste válido. Os containers do laboratório foram parados após a execução.

## Validação do incremento anterior (remoção no frontend)

Commit técnico local: `a231956` (`build(frontend): remove legacy Replit development plugins`).

- Instalação filtrada com `--frozen-lockfile`, typecheck e lint Biome da CI: aprovados. O projeto usa `pnpm-lock.yaml` e protocolos `workspace:`/`catalog:`; npm foi usado para acionar `pnpm@10.34.9`, sem criar lockfile paralelo. Instalação Windows ignorou scripts; o build Linux executou a instalação completa com scripts.
- Build Linux completo `docker build -f backend/Dockerfile -t opswatch-local:licensing-review .`: aprovado, incluindo typecheck, bundle Vite e imagem final. Avisos de comentários `@__PURE__` de Zod não impediram o build.
- E2E `tests/e2e/first-incident.cjs`: aprovado com bootstrap, associação do serviço, telemetria, alerta, incidente, investigação, relatório e persistência após reinício de PostgreSQL/aplicação. IA simulada; Prometheus, Loki, Alertmanager e PostgreSQL reais, exclusivamente locais.
- Smoke Playwright de `/demo/overview` no bundle de produção e no Vite em desenvolvimento com `REPL_ID`: aprovados sem erros JavaScript de página.
- Ambiente dedicado `opswatch-license-lab`, porta loopback 18561 e rede 10.227.161.0/24; frontend de desenvolvimento temporário na porta loopback 18562. Containers de teste parados ao concluir; volumes sintéticos preservados, sem tocar volumes de desenvolvimento/produção.
- Nenhum teste Go de domínio foi repetido: não houve mudança Go, API ou migration. Nenhuma CI hospedada foi acionada e não houve push.

## Obrigações a conferir no artefato de distribuição

- Preservar os avisos e textos exigidos pelos componentes MIT, ISC e BSD incorporados. Consolidar esses textos a partir das versões efetivamente distribuídas.
- Para Apache-2.0, incluir a licença, manter os avisos aplicáveis e eventual NOTICE e indicar modificações em arquivos abrangidos. O inventário inclui `class-variance-authority@0.7.1` e ferramentas de build sob essa licença. [Apache-2.0](https://www.apache.org/licenses/LICENSE-2.0)
- `lightningcss@1.32.0` é uma ferramenta MPL-2.0. Se houver distribuição de código ou executável abrangido, conferir disponibilidade do código correspondente e preservação dos avisos. [MPL-2.0](https://www.mozilla.org/en-US/MPL/2.0/)
- `caniuse-lite@1.0.30001815` identifica os dados como CC-BY-4.0. Se forem redistribuídos, conferir atribuição, referência à licença e indicação de alterações. [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/)
- Confirmar a procedência e os direitos de uso dos assets da marca e dos componentes copiados para o código. O HTML solicita uma fonte do Google Fonts; essa referência também deve entrar na revisão do pacote final.
- Inventariar as licenças e avisos das imagens Docker por digest antes de redistribuir imagens completas. O levantamento pnpm/Go desta etapa não cobre as camadas de sistema.

A publicação sob MIT continua condicionada à confirmação do titular e dos direitos de origem e à preparação dos avisos do artefato. Os três plugins e o SDK legado foram removidos do grafo do workspace. As imagens e os demais pacotes do workspace não receberam certificação global nesta revisão.

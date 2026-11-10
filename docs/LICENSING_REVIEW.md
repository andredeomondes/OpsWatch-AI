# Revisão do licenciamento da candidata

O `package.json` raiz declara MIT desde o commit inicial `133c0f1`. O pacote está marcado como privado. O checkout não contém um arquivo LICENSE ou um aviso de copyright do projeto. Os primeiros commits identificam Replit Agent como autor; os commits seguintes identificam André Deomondes. Esses metadados registram autoria de commits e não confirmam, por si, quem pode conceder a licença sobre todo o código, as contribuições e os assets.

Antes de criar o LICENSE, o responsável precisa confirmar o titular ou a entidade, os anos do aviso, o alcance da concessão sobre backend, frontend, documentação e marca e a autorização sobre a base gerada e contribuições recebidas. O texto MIT exige preservar o aviso de copyright e a permissão nas cópias abrangidas. [Texto MIT](https://opensource.org/license/mit)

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

O sandbox independente ainda usa cartographer e runtime-error-modal; removê-los sem tratar esse consumidor quebraria sua configuração. Seus termos continuam desconhecidos. A raiz também declara `@replit/connectors-sdk@0.4.3`, sem imports encontrados no código nem license/repository ou arquivo de licença na distribuição instalada. Ele não faz parte do grafo selecionado do frontend; sua remoção é um incremento separado de limpeza do workspace. Não distribuir o repositório completo como se todo conteúdo estivesse licenciado sob MIT.

A tentativa de inventário de todo o workspace falhou por índice ausente no store pnpm (`@types/cookie-parser`). Portanto, o inventário de 228 pacotes cobre o frontend selecionado, não certifica todos os pacotes legados do monorepo. Nenhuma ausência de licença foi convertida em aprovação.

## Validação deste incremento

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

A publicação sob MIT continua condicionada à confirmação do titular e dos direitos de origem e à preparação dos avisos do artefato. O bloqueio dos três plugins foi eliminado do grafo do frontend do produto, mas não do repositório completo. As imagens e os demais pacotes do workspace não receberam certificação global nesta revisão.

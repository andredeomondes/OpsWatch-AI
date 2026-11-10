# Revisão do licenciamento da candidata

O `package.json` raiz declara MIT desde o commit inicial `133c0f1`. O pacote está marcado como privado. O checkout não contém um arquivo LICENSE ou um aviso de copyright do projeto. Os primeiros commits identificam Replit Agent como autor; os commits seguintes identificam André Deomondes. Esses metadados registram autoria de commits e não confirmam, por si, quem pode conceder a licença sobre todo o código, as contribuições e os assets.

Antes de criar o LICENSE, o responsável precisa confirmar o titular ou a entidade, os anos do aviso, o alcance da concessão sobre backend, frontend, documentação e marca e a autorização sobre a base gerada e contribuições recebidas. O texto MIT exige preservar o aviso de copyright e a permissão nas cópias abrangidas. [Texto MIT](https://opensource.org/license/mit)

## Dependências examinadas

O inventário local usa `pnpm@10.34.9 --filter @workspace/opswatch-ai licenses list --json` e os arquivos de licença dos módulos Go usados por `cmd/opswatch`. Inclui ferramentas de build, pois o frontend declara suas dependências em devDependencies. O inventário de instalação não determina sozinho o que foi incorporado no bundle.

| Identificação pnpm | Pacotes instalados |
| --- | ---: |
| MIT | 198 |
| ISC | 19 |
| BSD-3-Clause | 4 |
| Apache-2.0 | 3 |
| MPL-2.0 | 1 |
| CC-BY-4.0 | 1 |
| 0BSD | 1 |
| MIT AND ISC | 1 |
| Unlicense | 1 |
| Unknown | 3 |

Entre os componentes usados estão React e Zod sob MIT, Lucide React sob ISC e bibliotecas de gráficos com avisos ISC/BSD. Os nove módulos externos no grafo do binário Go usam MIT, no grupo pgx, e BSD no grupo `golang.org/x`. Os respectivos arquivos LICENSE foram conferidos no cache local. A distribuição do binário também precisa considerar o aviso do Go e os avisos das bibliotecas incorporadas.

Os três pacotes Unknown são `@replit/vite-plugin-cartographer@0.5.21`, `@replit/vite-plugin-dev-banner@0.1.2` e `@replit/vite-plugin-runtime-error-modal@0.0.6`. Não havia LICENSE, NOTICE ou COPYING nesses diretórios instalados. O plugin de runtime é chamado pela configuração Vite; os outros dois são condicionais ao ambiente Replit. Seus termos e eventual conteúdo incorporado precisam ser confirmados antes de distribuir os artefatos.

## Obrigações a conferir no artefato de distribuição

- Preservar os avisos e textos exigidos pelos componentes MIT, ISC e BSD incorporados. Consolidar esses textos a partir das versões efetivamente distribuídas.
- Para Apache-2.0, incluir a licença, manter os avisos aplicáveis e eventual NOTICE e indicar modificações em arquivos abrangidos. O inventário inclui `class-variance-authority@0.7.1` e ferramentas de build sob essa licença. [Apache-2.0](https://www.apache.org/licenses/LICENSE-2.0)
- `lightningcss@1.32.0` é uma ferramenta MPL-2.0. Se houver distribuição de código ou executável abrangido, conferir disponibilidade do código correspondente e preservação dos avisos. [MPL-2.0](https://www.mozilla.org/en-US/MPL/2.0/)
- `caniuse-lite@1.0.30001815` identifica os dados como CC-BY-4.0. Se forem redistribuídos, conferir atribuição, referência à licença e indicação de alterações. [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/)
- Confirmar a procedência e os direitos de uso dos assets da marca e dos componentes copiados para o código. O HTML solicita uma fonte do Google Fonts; essa referência também deve entrar na revisão do pacote final.
- Inventariar as licenças e avisos das imagens Docker por digest antes de redistribuir imagens completas. O levantamento pnpm/Go desta etapa não cobre as camadas de sistema.

A confirmação do titular, os termos dos três plugins e o conjunto de avisos do artefato permanecem pendências de publicação da candidata.

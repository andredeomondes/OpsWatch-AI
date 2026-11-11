# Avisos de terceiros do OpsWatch AI

Inventário e textos verificados para preparar a primeira distribuição. A imagem examinada é `opswatch-local:sdk-removal` para linux/amd64, digest local `sha256:89fb445e3eb25523f6d04074d448eb37a334aa4e4faab0accd9fc49dee222d58`. Os textos coletados acompanham este inventário. Os avisos Alpine ainda são parciais e o pacote de distribuição permanece pendente. [Textos coletados](docs/THIRD_PARTY_LICENSE_TEXTS.txt)

## Frontend incorporado

O inventário JavaScript usa os módulos npm com bytes renderizados nos chunks do Rollup. A reconstrução de auditoria produziu os mesmos arquivos e hashes SHA-256 do frontend na imagem. A tabela também inclui as duas importações CSS diretas. Preserve os textos integrais coletados com o artefato.

| Pacote | Versão | Licença declarada | Incorporação |
| --- | --- | --- | --- |
| `@hookform/resolvers` | `5.9.2` | MIT | JavaScript |
| `@remix-run/router` | `1.23.4` | MIT | JavaScript |
| `@tanstack/query-core` | `5.104.1` | MIT | JavaScript |
| `@tanstack/react-query` | `5.104.1` | MIT | JavaScript |
| `clsx` | `2.1.1` | MIT | JavaScript |
| `d3-array` | `3.2.4` | ISC | JavaScript |
| `d3-color` | `3.1.0` | ISC | JavaScript |
| `d3-format` | `3.1.2` | ISC | JavaScript |
| `d3-interpolate` | `3.0.1` | ISC | JavaScript |
| `d3-path` | `3.1.0` | ISC | JavaScript |
| `d3-scale` | `4.0.2` | ISC | JavaScript |
| `d3-shape` | `3.2.0` | ISC | JavaScript |
| `d3-time` | `3.1.0` | ISC | JavaScript |
| `d3-time-format` | `4.1.0` | ISC | JavaScript |
| `decimal.js-light` | `2.5.1` | MIT | JavaScript |
| `eventemitter3` | `4.0.7` | MIT | JavaScript |
| `fast-equals` | `5.4.4` | MIT | JavaScript |
| `framer-motion` | `12.43.0` | MIT | JavaScript |
| `gsap` | `3.12.5` | [Standard No Charge](https://gsap.com/standard-license/) | JavaScript |
| `motion-dom` | `12.43.0` | MIT | JavaScript |
| `motion-utils` | `12.39.0` | MIT | JavaScript |
| `internmap` | `2.0.3` | ISC | JavaScript |
| `lodash` | `4.18.1` | MIT | JavaScript |
| `lucide-react` | `0.545.0` | ISC | JavaScript |
| `prop-types` | `15.8.1` | MIT | JavaScript |
| `react` | `19.1.0` | MIT | JavaScript |
| `react-dom` | `19.1.0` | MIT | JavaScript |
| `react-hook-form` | `7.90.0` | MIT | JavaScript |
| `react-is` | `18.3.1` | MIT | JavaScript |
| `react-router` | `6.30.6` | MIT | JavaScript |
| `react-router-dom` | `6.30.6` | MIT | JavaScript |
| `react-smooth` | `4.0.4` | MIT | JavaScript |
| `recharts` | `2.15.4` | MIT | JavaScript |
| `recharts-scale` | `0.4.5` | MIT | JavaScript |
| `scheduler` | `0.26.0` | MIT | JavaScript |
| `tailwindcss` | `4.3.3` | MIT | CSS |
| `tiny-invariant` | `1.3.3` | MIT | JavaScript |
| `tw-animate-css` | `1.4.0` | MIT | CSS |
| `zod` | `4.6.7` | MIT | JavaScript |

## Binário Linux

As versões abaixo foram confirmadas com `go version -m` no executável da imagem. A distribuição deve preservar os avisos Go e dos módulos incorporados, incluindo os arquivos PATENTS coletados quando presentes.

| Componente | Versão | Licença identificada |
| --- | --- | --- |
| Go e biblioteca padrão | `1.26.10` | BSD-3-Clause |
| `github.com/jackc/pgpassfile` | `v1.0.0` | MIT |
| `github.com/jackc/pgservicefile` | `v0.0.0-20240606120523-5a60cdf6a761` | MIT |
| `github.com/jackc/pgx/v5` | `v5.12.0` | MIT |
| `github.com/jackc/puddle/v2` | `v2.2.3` | MIT |
| `golang.org/x/crypto` | `v0.58.0` | BSD-3-Clause |
| `golang.org/x/sync` | `v0.24.0` | BSD-3-Clause |
| `golang.org/x/sys` | `v0.49.0` | BSD-3-Clause |
| `golang.org/x/text` | `v0.43.0` | BSD-3-Clause |
| `golang.org/x/time` | `v0.16.0` | BSD-3-Clause |

## Pacotes Alpine na imagem final

A tabela usa os campos de nome, versão, licença, origem e commit do banco APK instalado. As dez receitas apontadas foram recuperadas pelo commit exato do pacote. Os subpacotes podem ter condições diferentes das do pacote de origem, como `musl-utils`.

| Pacote instalado | Versão | Licença declarada | Receita da origem |
| --- | --- | --- | --- |
| `alpine-baselayout` | `3.7.2-r0` | GPL-2.0-only | [alpine-baselayout](https://github.com/alpinelinux/aports/blob/15b3b78187b3808104f98f765e9632e0b09281a7/main/alpine-baselayout/APKBUILD) |
| `alpine-baselayout-data` | `3.7.2-r0` | GPL-2.0-only | [alpine-baselayout](https://github.com/alpinelinux/aports/blob/15b3b78187b3808104f98f765e9632e0b09281a7/main/alpine-baselayout/APKBUILD) |
| `alpine-keys` | `2.6-r0` | MIT | [alpine-keys](https://github.com/alpinelinux/aports/blob/b9f23becced4d7b3ccc0fa0f28530243ccd314a0/main/alpine-keys/APKBUILD) |
| `alpine-release` | `3.23.8-r0` | MIT | [alpine-base](https://github.com/alpinelinux/aports/blob/76ca532f19680bcc9b73d7efb1aa09da3d6624ed/main/alpine-base/APKBUILD) |
| `apk-tools` | `3.0.9-r0` | GPL-2.0-only | [apk-tools](https://github.com/alpinelinux/aports/blob/05ef6bb10e5601141779c430a88e98b2d9728e14/main/apk-tools/APKBUILD) |
| `busybox` | `1.37.0-r30` | GPL-2.0-only | [busybox](https://github.com/alpinelinux/aports/blob/1e823a60eb85606954b3a5af5f8e5bbd1ea680cf/main/busybox/APKBUILD) |
| `busybox-binsh` | `1.37.0-r30` | GPL-2.0-only | [busybox](https://github.com/alpinelinux/aports/blob/1e823a60eb85606954b3a5af5f8e5bbd1ea680cf/main/busybox/APKBUILD) |
| `ca-certificates-bundle` | `20261020-r0` | MPL-2.0 AND MIT | [ca-certificates](https://github.com/alpinelinux/aports/blob/ac857c298f6fd212498ce76bb87836d940cdba2d/main/ca-certificates/APKBUILD) |
| `libapk` | `3.0.9-r0` | GPL-2.0-only | [apk-tools](https://github.com/alpinelinux/aports/blob/05ef6bb10e5601141779c430a88e98b2d9728e14/main/apk-tools/APKBUILD) |
| `libcrypto3` | `3.5.9-r0` | Apache-2.0 | [openssl](https://github.com/alpinelinux/aports/blob/adcf4978067013c3c0917e54542f3b762d7bfc48/main/openssl/APKBUILD) |
| `libssl3` | `3.5.9-r0` | Apache-2.0 | [openssl](https://github.com/alpinelinux/aports/blob/adcf4978067013c3c0917e54542f3b762d7bfc48/main/openssl/APKBUILD) |
| `musl` | `1.2.5-r24` | MIT | [musl](https://github.com/alpinelinux/aports/blob/fd05fc094264bce4fb76efc6c7f61ba4abfcb609/main/musl/APKBUILD) |
| `musl-utils` | `1.2.5-r24` | MIT AND BSD-2-Clause AND GPL-2.0-or-later | [musl](https://github.com/alpinelinux/aports/blob/fd05fc094264bce4fb76efc6c7f61ba4abfcb609/main/musl/APKBUILD) |
| `scanelf` | `1.3.8-r2` | GPL-2.0-only | [pax-utils](https://github.com/alpinelinux/aports/blob/3912b4fa83437852312ad3c37a00229ff59fab1c/main/pax-utils/APKBUILD) |
| `ssl_client` | `1.37.0-r30` | GPL-2.0-only | [busybox](https://github.com/alpinelinux/aports/blob/1e823a60eb85606954b3a5af5f8e5bbd1ea680cf/main/busybox/APKBUILD) |
| `zlib` | `1.3.2-r1` | Zlib | [zlib](https://github.com/alpinelinux/aports/blob/b92621a82657b055485976b304462bddf9aa9183/main/zlib/APKBUILD) |

Textos coletados para a base Alpine:

- `apk-tools` inclui `LICENSE`. Coleta por tarball com SHA-512 igual ao da receita. [Origem](https://distfiles.alpinelinux.org/distfiles/v3.23/apk-tools-v3.0.9.tar.gz)
- `busybox` inclui `LICENSE`. Coleta por tarball com SHA-512 igual ao da receita. [Origem](https://distfiles.alpinelinux.org/distfiles/v3.23/busybox-1.37.0.tar.bz2)
- `musl` inclui `COPYRIGHT`. Coleta por tarball com SHA-512 igual ao da receita. [Origem](https://distfiles.alpinelinux.org/distfiles/v3.23/musl-1.2.5.tar.gz)
- `openssl` inclui `LICENSE.txt`. Coleta por texto da tag upstream. [Origem](https://raw.githubusercontent.com/openssl/openssl/openssl-3.5.9/LICENSE.txt)
- `pax-utils` inclui `COPYING`. Coleta por tarball com SHA-512 igual ao da receita. [Origem](https://distfiles.alpinelinux.org/distfiles/v3.23/pax-utils-1.3.8.tar.xz)
- `zlib` inclui `LICENSE`. Coleta por tarball com SHA-512 igual ao da receita. [Origem](https://distfiles.alpinelinux.org/distfiles/v3.23/zlib-1.3.2.tar.gz)

Para publicar a imagem:

- Preservar os avisos e textos das licenças permissivas, incluindo os direitos autorais, termos e eventual NOTICE aplicável a OpenSSL. Conferir os avisos restantes de alpine-base, alpine-keys, alpine-baselayout, musl-utils e ca-certificates-bundle contra os respectivos arquivos-fonte e subpacotes. O texto OpenSSL veio da tag 3.5.9 porque o arquivo obtido do espelho Alpine divergiu do SHA-512 da receita.
- Para os componentes GPL, disponibilizar a fonte correspondente pelos termos aplicáveis da seção 3 da GPLv2. Para a opção de fornecer a fonte junto ao binário, reunir o código das versões exatas, os patches, configurações e scripts de compilação e instalação e dar acesso equivalente junto ao download da imagem. As receitas acima identificam as origens, mas o conjunto de fontes e seus hashes ainda precisa ser montado e verificado. [GPLv2 §3](https://spdx.org/licenses/GPL-2.0-only.html)
- Para a parte MPL do bundle de certificados, preservar os avisos e identificar como obter a forma fonte correspondente ao distribuir o executável ou conteúdo coberto. O tarball da receita foi verificado, mas os textos e a associação aos arquivos redistribuídos ainda precisam de conferência. [MPL 2.0 §3](https://www.mozilla.org/en-US/MPL/2.0/)
- Incluir o texto Apache-2.0 e os avisos aplicáveis e manter indicações de modificações nos arquivos abrangidos, quando houver. [Apache-2.0 §4](https://www.apache.org/licenses/LICENSE-2.0)
- Associar o conjunto de avisos e a fonte correspondente ao digest efetivamente publicado e verificar sua disponibilidade a partir da distribuição. O Dockerfile atual copia o binário e o frontend, e a inclusão dos avisos no artefato ainda precisa ser definida e validada.

PostgreSQL, Prometheus, Loki e Alertmanager são imagens separadas referenciadas por Compose. Se forem espelhadas ou entregues junto com o produto, inventariar por digest e preparar os avisos e fontes pertinentes a cada uma. Os estágios Node e Go e a imagem Node da fixture também são escopos separados caso sejam redistribuídos.

## Assets, ícones, fontes e código copiado

| Elemento | Evidência de origem | Situação |
| --- | --- | --- |
| Logos, ícones e wordmarks PNG | Oito arquivos adicionados em `e803655`. Seis variantes estão na imagem inspecionada. As outras duas continuam no repositório | Uso como marca registrado, com confirmação pendente dos arquivos de origem, ferramenta e condições aplicáveis, titularidade ou autorização de redistribuição e escopo da marca |
| `favicon.svg` e `robots.txt` | Adicionados em `c3e4537` na base inicial do Replit e presentes na imagem | A autoria de commit não comprova direitos. Registrar a origem do SVG e a autorização para o conteúdo da base |
| Ícones React | `lucide-react` identificado no bundle. Seu arquivo LICENSE vem do pacote instalado e inclui as atribuições upstream nele registradas | Preservar o texto integral |
| Inter | O HTML referencia Google Fonts. A imagem inspecionada não contém arquivo de fonte local | O aviso upstream identifica The Inter Project Authors e SIL OFL 1.1. Incluir a licença e a atribuição se o arquivo de fonte passar a ser distribuído localmente. [Inter OFL](https://github.com/google/fonts/blob/main/ofl/inter/OFL.txt) |
| Componentes UI nos artifacts | `components.json`, padrões shadcn e comentários Replit sustentam a identificação de origem provável. A revisão exata e as customizações precisam de confirmação por arquivo | Referência MIT upstream copiada no apêndice. Isso preserva o aviso identificado, mas ainda é preciso confirmar o que veio do upstream e quem pode licenciar as alterações. [shadcn upstream](https://github.com/shadcn-ui/ui/blob/main/LICENSE.md) |
| Clientes e schemas gerados | Cabeçalhos Orval v8.5.3. A especificação de entrada está em `lib/api-spec`. O mapa de previews do sandbox é gerado por `mockupPreviewPlugin.ts` | Documentar direitos sobre a especificação, templates ou trechos copiados e a base do sandbox. A licença da ferramenta, isoladamente, não resolve a procedência do resultado |

## Desenvolvimento e ferramentas

A instalação do workspace é um inventário mais amplo que a imagem final. Vite, TypeScript, Orval, Rollup, os transformadores CSS, o sandbox e seus utilitários e os testes servem a desenvolvimento, geração, build ou validação. Os estágios de build e `node_modules` não são copiados para a imagem final. A classificação dos pacotes da tabela usa os bytes do bundle e as importações CSS. O campo `devDependencies` por si só não distingue o conteúdo redistribuído.

`lightningcss` (MPL-2.0) e `caniuse-lite` (CC-BY-4.0) foram identificados na instalação e usados como ferramenta ou dados de build. A tabela do bundle não os identifica como módulos JavaScript incorporados. Se o pacote, seus dados ou ferramentas forem entregues em outro artefato, revisar separadamente as condições aplicáveis. Antes de distribuir o workspace completo, revisar também o código copiado e gerado do sandbox e das bibliotecas. [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/)

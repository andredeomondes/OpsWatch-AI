# Validação do piloto da candidata

O ensaio usa Docker Desktop com containers Linux e duas instalações locais independentes. A origem gera dados sintéticos e a restauração usa outro projeto, outra rede e outro volume PostgreSQL. A imagem da aplicação é a mesma nas duas instalações. A referência inicial do código da aplicação é `b5007de30b743e8cc2198995061b69d3f2ae5abe`. A consolidação do teste e sua revisão estão registradas nas [notas da candidata](RELEASE_CANDIDATE.md).

## Reprodução local

Pré-requisitos incluem Docker com Compose v2, Node 24, Playwright com Chromium, OpenSSL e portas locais livres. O ensaio constrói a imagem de referência, cria duas instalações novas, executa os testes de IA simulada e contas e conserva a origem e o dump. A cópia representa mil incidentes adicionais, incluindo cem jobs agendados e um job interrompido na etapa de análise. Use nomes de projetos novos a cada execução.

Na raiz do repositório, em Bash:

```bash
export OPSWATCH_DB_PASSWORD="$(openssl rand -hex 24)"
export OPSWATCH_BOOTSTRAP_TOKEN="$(openssl rand -hex 32)"
export OPSWATCH_ALERTMANAGER_TOKEN="$(openssl rand -hex 32)"
export OPSWATCH_AI_KEY="$(openssl rand -base64 32)"
export OPSWATCH_IMAGE="opswatch-local:pilot-$(git rev-parse --short=12 HEAD)"
export OPSWATCH_E2E_PROJECT=opswatch-pilot-test-source
export OPSWATCH_PILOT_TARGET_PROJECT=opswatch-pilot-test-restored
export OPSWATCH_PORT=18520 OPSWATCH_E2E_URL=http://127.0.0.1:18520
export OPSWATCH_PILOT_HTTPS_PORT=18522 OPSWATCH_PILOT_TARGET_PORT=18523 OPSWATCH_PILOT_HTTP_PORT=18524
export OPSWATCH_PILOT_ISOLATED=1
export OPSWATCH_PILOT_TLS_DIR="$PWD/tmp/pilot-tls"
export OPSWATCH_PILOT_NGINX_FILE="$OPSWATCH_PILOT_TLS_DIR/nginx.conf"
mkdir -p "$OPSWATCH_PILOT_TLS_DIR/acme/.well-known/acme-challenge"
printf local-acme-path-fixture > "$OPSWATCH_PILOT_TLS_DIR/acme/.well-known/acme-challenge/pilot-fixture"
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj /CN=localhost +  -addext 'subjectAltName=IP:127.0.0.1,DNS:localhost' +  -keyout "$OPSWATCH_PILOT_TLS_DIR/key.pem" -out "$OPSWATCH_PILOT_TLS_DIR/cert.pem"
sed -e 's#/etc/letsencrypt/live/opswatch.example.com/fullchain.pem#/fixtures/cert.pem#g' +    -e 's#/etc/letsencrypt/live/opswatch.example.com/privkey.pem#/fixtures/key.pem#g' +    -e 's#http://127.0.0.1:8080#http://opswatch:8080#g' +    -e 's#opswatch.example.com#127.0.0.1#g' +    docs/opswatch-nginx.conf > "$OPSWATCH_PILOT_NGINX_FILE"
docker compose -p "$OPSWATCH_E2E_PROJECT" -f compose.yaml -f ops/compose.pilot.yaml +  -f tests/e2e/incidents.compose.yaml -f tests/e2e/ai.compose.yaml up -d --build --wait
NODE_PATH="$PWD/tmp/opswatch-browser/node_modules" node tests/e2e/pilot-recovery.cjs
```

Instale o Playwright conforme o [guia do laboratório](FIRST_INCIDENT.md). Em PowerShell, defina as mesmas variáveis com `$env:` e aponte `NODE_PATH` para a instalação local dos módulos. O script lê o shell de backup como bytes e normaliza CRLF antes de enviá-lo ao container. Se usar um Chromium existente, informe `OPSWATCH_E2E_CHROME`. `OPSWATCH_PILOT_TARGET_SUBNET` permite escolher uma sub-rede livre para o destino; o padrão exclusivo deste ensaio é `10.227.122.0/24`. Se houver conflito, escolha outra antes de iniciar.

O script verifica que o destino não tem containers ou volumes preexistentes nem tabelas antes de restaurar. Confere os labels e o nome do volume da origem, o PostgreSQL local e a ausência de dados de aplicação. A reexecução sobre projetos reutilizados é recusada antes de gravar. Use um novo par de projetos por rodada.

Antes de abrir a aplicação copiada, o teste expira somente as sessões e tokens copiados. A imagem é comparada nos containers em execução. A chamada HTTPS verifica hostname e certificado usando a CA de teste explícita. O Chromium usa uma exceção para o certificado local. A regra ACME e o redirecionamento HTTP são exercitados localmente.

Para verificar a credencial cifrada com a chave original, execute o teste abaixo na rede do destino. Ele também testa chave ausente e incorreta. Substitua o nome da rede se mudar o projeto.

```bash
export OPSWATCH_TEST_RESTORED_DATABASE_URL="postgres://opswatch:$OPSWATCH_DB_PASSWORD@postgres:5432/opswatch?sslmode=disable"
docker run --rm --network opswatch-pilot-test-restored_default +  --mount "type=bind,source=$PWD/backend,target=/src,readonly" +  --env OPSWATCH_TEST_RESTORED_DATABASE_URL --env OPSWATCH_AI_KEY +  -w /src golang:1.26.10-alpine go test -count=1 -run '^TestRestoredProviderCredential$' ./internal/ai
```

Ao terminar ou falhar após os pré-requisitos, o script para somente os containers dos projetos de teste que validou e assumiu. Volumes e o diretório `tmp/pilot-recovery-*` são preservados para revisão. O diretório contém o dump sintético e as métricas. Uma recusa nos pré-requisitos deixa os recursos preexistentes intactos. Trate backups de uma instalação real como material sensível.

## Limites de aprovação

Não existe no histórico revisado uma versão self-hosted anterior publicada para comparar migrations. O commit da branch principal é o protótipo. Assim, a recuperação da mesma candidata valida o caminho de restore e retomada, enquanto upgrade e rollback entre versões dependem de um par de versões e de um ambiente apropriado.

O certificado é privado e local. DNS público, ACME com autoridade pública, renovação real, firewall do VPS e regras do provedor exigem um host e domínio autorizados. O [roteiro de VPS](PILOT_VPS.md) descreve a execução externa. Os checks de cada revisão ficam no [PR #1](https://github.com/andredeomondes/OpsWatch-AI/pull/1/checks). O E2E específico do piloto foi executado localmente; a CI inclui a verificação de sintaxe desse script e os demais E2E do workflow.

## Resultado observado

O ensaio final restaurou 1.003 incidentes, 1.003 investigações, 1.022 checkpoints, três evidências, três provedores com uma credencial cifrada e um relatório existente. Antes de iniciar o destino, contagens e fingerprints dos 17 conjuntos de dados coincidiram com a origem parada. A retomada da investigação interrompida preservou os sete checkpoints e gerou somente um novo relatório no oitavo. Os cem jobs agendados da fixture permaneceram no banco.

| Medida | Resultado local |
| --- | --- |
| Dump custom | 113.714 bytes, 251 ms |
| Restore em volume novo | 341 ms |
| RTO até readiness TLS | 22,545 s |
| RTO até login, leitura e conclusão do job | 29,468 s |
| Idade do snapshot ao concluir recuperação | 29,843 s |
| Perda de registros anteriores ao snapshot | 0 |
| Nota criada na origem após o snapshot | 1 ausente na cópia, conforme esperado |

O RTO começa na criação dos containers de destino, com imagens disponíveis, e termina nos marcos acima. Provisionamento de VPS, download de imagens, emissão de certificado público, transferência de backup e análise de emergência ficam fora desse tempo. O certificado de teste estava pronto antes da medição.

O RPO operacional depende da periodicidade e da cópia externa dos backups. O teste confirmou o limite do snapshot, com perda esperada de uma nota sintética posterior. Os 29,843 segundos são a janela observada neste ensaio, sem compromisso de RPO para produção. O dump possui SHA-256 no arquivo de métricas. Teste esse volume e meça a transferência no VPS antes de definir objetivos operacionais.

Na repetição de consolidação, o dump de 113.677 bytes levou 271 ms, o restore 380 ms, o readiness 23,446 s e o marco de uso 29,547 s. As contagens e a retomada se mantiveram. A reexecução com os mesmos projetos foi recusada antes de alterações; os containers ficaram parados e os volumes foram preservados. Os testes Go e vet passaram, assim como a suíte com PostgreSQL e race detector Linux, incluindo a decriptação da credencial restaurada. Typecheck, lint, build Linux, Compose e `nginx -t` também passaram.

## Matriz de aprovação

| Critério | Estado | Evidência ou condição |
| --- | --- | --- |
| Instalação limpa e migrations | Aprovado localmente | Volume PostgreSQL novo e nove migrations. |
| Variáveis, imagem e health checks | Aprovado localmente | Mesma imagem identificada por digest nas duas instalações; readiness no destino. |
| Persistência e restauração | Aprovado localmente | Fingerprints antes do startup e retomada sem duplicação de relatório. |
| Credencial cifrada | Aprovado localmente | Teste Go com chave original, ausente e incorreta na cópia restaurada. |
| Login e autorização | Aprovado localmente | Login pelo Nginx, cookie Secure, HttpOnly e SameSite Strict; credenciais copiadas expiradas antes do startup. |
| TLS e reverse proxy | Aprovado com certificado de teste | Verificação de hostname com CA privada explícita e HSTS. |
| HTTP e webroot ACME | Aprovado localmente | Challenge de fixture retorna 200 e demais caminhos redirecionam com 308. |
| Portas publicadas | Aprovado localmente | Aplicação e proxy em loopback; PostgreSQL e fixture de IA sem publicação. |
| HTTPS público e renovação | Bloqueado por infraestrutura | Requer domínio, certificado público, host e autorização. |
| Firewall e administração da VPS | Bloqueado por infraestrutura | Requer SSH/console autorizado e sondagem externa ao VPS. |
| Upgrade e rollback entre versões | Pendente de versões adequadas | Há somente esta candidata self-hosted; recuperação da mesma imagem foi testada. |
| Ajustes do piloto na CI | Vinculado ao SHA do PR | Conferir os checks da revisão publicada. O ensaio completo do piloto tem execução local registrada acima. |
| Backup representativo de produção | Pendente do piloto | Fixture sintética pequena; definir RPO, RTO, retenção e armazenamento externo. |
| Distribuição e inferência local | Pendente | Confirmar aviso de licença e perfil de modelo/hardware conforme as notas da candidata. |

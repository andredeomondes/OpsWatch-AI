# Operação self-hosted e recuperação

O Compose mantém a porta do Go em loopback e o PostgreSQL sem porta publicada. A aplicação serve React e API na mesma origem. Use um proxy reverso HTTPS para acesso externo e defina `OPSWATCH_ORIGIN` com a origem pública exata. Restrinja acesso ao upstream, aplique limites por cliente para bootstrap e login e mantenha os logs do proxy sem cabeçalhos de autenticação e query strings sensíveis. Use TLS também no PostgreSQL se ele estiver fora da rede interna confiável.

O serviço Go roda com UID 65534, filesystem somente leitura, capabilities removidas e no-new-privileges. O PostgreSQL grava no volume `opswatch_db`. Preserve o nome do projeto Compose para montar o mesmo volume. Mantenha backup de configuração e de credenciais do operador, em especial `OPSWATCH_AI_KEY`, separado e protegido. A restauração do banco sozinha preserva as chaves de IA cifradas, cuja leitura depende dessa chave.

## Atualização

1. Consulte as migrations da versão de destino e faça backup. Teste restauração e inicialização da nova imagem em uma cópia isolada.
2. Pare os escritores durante a troca se houver alteração de contrato do banco. O startup usa um advisory lock e grava o histórico de migrations na mesma transação.
3. Confirme readiness, sessão, entrega do Alertmanager e retomada de investigação. Preserve a imagem anterior e o backup pré-atualização.
4. Para rollback de esquema incompatível, restaure o backup anterior em outro banco e troque a conexão. Preserve a base pós-atualização para análise. Considere a diferença de dados gravados após o backup.

O Go cancela e aguarda os workers no desligamento, libera leases quando possível e permite recuperação de leases expirados após interrupção abrupta. Compose concede 20 segundos para desligamento. Uma análise em trânsito pode ser contabilizada externamente antes do cancelamento. Liveness verifica o servidor, readiness verifica conexão ao PostgreSQL.

## Backup e restore

Use `pg_dump --format=custom --no-owner --no-acl` com cliente compatível com a versão do banco, proteja o arquivo e valide periodicamente com `pg_restore --exit-on-error --single-transaction` em um banco **novo**, criado de `template0`. Guarde artefatos fora do volume de origem, com retenção, criptografia e permissões restritas. Inclua as configurações externas e o material de cifragem no plano de recuperação. O dump lógico não fornece recuperação point-in-time. Defina a janela tolerável de perda e a frequência de backup a partir do uso real.

O ensaio local usa o projeto isolado dos E2E. Depois de `tests/e2e/ai.cjs` e `tests/e2e/accounts.cjs`, execute dentro do contêiner PostgreSQL descartável.

```sh
docker compose -p opswatch-ai-check -f compose.yaml -f tests/e2e/incidents.compose.yaml -f tests/e2e/ai.compose.yaml exec -T postgres sh -s < tests/e2e/backup-restore.sh
```

O script exige usuário e relatório da fixture, gera um dump temporário, restaura em outro banco e compara migrações, usuários, incidentes, evidências, checkpoints, relatórios, tentativas e política de privacidade. Preserva os bancos de origem e destino. O ensaio verifica integridade lógica com a fixture. Para o ambiente externo, cronometre a recuperação com volume representativo e valide o acesso por HTTPS e as chaves cifradas.

O ensaio ampliado restaurou 9 migrations, 1.001 incidentes, 1.001 investigações, 100 jobs pendentes, 1.008 checkpoints, 2 usuários, 2 sessões, 3 provedores, 1 relatório e 3 tentativas. A verificação recuperou a credencial rotacionada com a chave original e confirmou falha com chave ausente ou incorreta. Uma segunda instância Go leu as contas restauradas atrás do Nginx com certificado de teste, cookie Secure, HSTS e limitação sob headers forjados.

O ensaio posterior da candidata usou outro projeto e volume PostgreSQL e recuperou uma investigação interrompida com sete checkpoints. O RTO local até login e conclusão do job foi 29,468 s. O dump tinha 113.714 bytes. [Medições, RPO e matriz de aprovação](PILOT_VALIDATION.md)

## Recuperar um administrador no servidor

A prova de controle é executar o binário com acesso autorizado ao contêiner e às credenciais do PostgreSQL. O comando opera sobre um administrador ativo identificado pelo e-mail. O token expira em 15 minutos. Emitir outro invalida o anterior. O banco guarda apenas SHA-256 do token. A redenção, a atualização da senha, a revogação de sessões e o evento de segurança formam uma única transação.

Execute no host da instalação, em um Bash privado e sem gravação de terminal. O token fica em memória da sessão do shell e a nova senha entra sem eco.

```bash
set +x
email='admin@example.com'
token=$(docker compose exec -T opswatch opswatch recover issue "$email") || exit 1
IFS= read -r -s -p 'Nova senha (mínimo de 12 caracteres): ' password
printf '\n'
printf '%s\n%s\n' "$token" "$password" | docker compose exec -T opswatch opswatch recover reset "$email"
unset token password
```

O acesso ao Docker e às credenciais do banco equivale a controle privilegiado da instalação. Restrinja esses acessos e use um terminal confiável. Emita outro token se houver suspeita de exposição. Eventos em `account_security_events` registram conta, tipo e horário, com ator nulo para o operador local. Se a restauração vier de um snapshot antigo, trate sessões e tokens de recuperação como históricos. Antes de abrir a instância restaurada, invalide-os no banco restaurado com um operador autorizado, em janela de manutenção e com o Go parado. Isso evita reativar acessos revogados depois do backup.

## VPS e HTTPS

1. Configure DNS, certificados e renovação. Restrinja SSH a uma rede administrativa. Abra somente 80/443 para a borda pública. Mantenha 8080 no loopback e 5432 sem publicação. Use origens dedicadas para webhooks e fontes.
2. Defina `OPSWATCH_ORIGIN=https://seu-dominio` sem barra. O Go configura o cookie HTTPS por essa origem. Use o proxy de sua preferência. A configuração de [referência Nginx](opswatch-nginx.conf) fica no contexto `http` e requer domínio, certificados e porta de upstream da instalação. Execute `nginx -t` antes de ativar.
3. Se quiser que o Go aplique o rate limit ao IP original, defina `OPSWATCH_TRUSTED_PROXIES` com os IPs **exatos**, separados por vírgula, dos peers TCP que sobrescrevem `X-Forwarded-For`. No Docker, o endereço observado pelo Go pode ser o gateway. Confirme o caminho de rede e confie nele apenas se todo acesso ao upstream passar pelo proxy controlado. Redes e cabeçalhos com listas não são aceitos. Sem configuração, o Go limita pelo peer TCP.
4. Na borda, sobrescreva o cabeçalho com um único IP verificado. Se houver CDN ou outro hop, confie somente nos peers oficialmente publicados e normalize na última borda. Configure limites por cliente, timeouts, limites de corpo e HSTS após confirmar HTTPS. Valide com duas origens de teste e um cabeçalho forjado. [Rate limiting Nginx](https://nginx.org/en/docs/http/ngx_http_limit_req_module.html) · [Proxies confiáveis](https://nginx.org/en/docs/http/ngx_http_realip_module.html)

## Segredos e ensaio ampliado

Preserve `OPSWATCH_AI_KEY` separada do dump e da imagem, junto com o procedimento seguro para recuperar a senha PostgreSQL, os tokens Alertmanager, as credenciais e allowlists das fontes, a origem e os certificados. O bootstrap é descartável depois da instalação. Sem a chave de IA original, a instalação pode iniciar, mas a leitura de credenciais cifradas falha. Uma chave diferente também falha. Restaure a chave original para recuperar acesso ou reconfigure cada credencial a partir de sua fonte. A rotação do segredo de cada provedor acontece pela interface administrativa. Para trocar a chave mestra, planeje a reinserção das credenciais e pause as análises durante a troca.

No ensaio, execute `tests/e2e/ai.cjs` e depois `tests/e2e/accounts.cjs` no mesmo projeto descartável, com a chave sintética da CI. O script de backup acrescenta 1.000 incidentes e investigações sintéticos, incluindo 100 jobs pendentes, e compara sessões, histórico, checkpoints, configurações e credenciais cifradas em outra base. Use o nome `RESTORED_DB` retornado em `OPSWATCH_TEST_RESTORED_DATABASE_URL` e execute `go test -count=1 -run '^TestRestoredProviderCredential$' ./internal/ai` no backend com a chave original da fixture. O teste verifica perda, substituição e recuperação sem rede de provedores.

## Emergências

Os comandos com `pilot` usam o helper e o arquivo de ambiente definidos no [roteiro de VPS](PILOT_VPS.md).

- Se readiness falhar após atualização, pare os escritores com `pilot stop opswatch`, preserve o banco e a imagem e examine `pilot logs --tail 100 opswatch`. Confira as migrations aplicadas e o backup anterior. Restaure em outro banco ou volume antes de selecionar uma imagem anterior. O ensaio da mesma candidata não comprova compatibilidade de uma versão futura.
- Se a chave de IA estiver ausente, recupere a chave original do armazenamento protegido e confirme a decriptação na cópia. Evite substituir a chave mestra por um valor novo durante uma recuperação.
- Se o backup estiver incompleto ou seu SHA-256 divergir, conserve o arquivo e use outra cópia verificada. Faça o restore em uma instalação vazia e mantenha o acesso externo fechado até os testes de login, dados e fila passarem.
- Se faltar espaço, pause a aplicação e amplie a capacidade antes de retomar. Preserve os dados e os logs necessários para diagnóstico. Inclua o espaço do dump, da cópia restaurada e da imagem anterior no planejamento.
- Se TLS ou DNS falhar, preserve a aplicação no loopback e use a console administrativa para conferir certificado, horário, registros A/AAAA e `nginx -t`. Reabra a borda depois de validar a cadeia pública e a renovação.

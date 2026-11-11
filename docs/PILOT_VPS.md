# Piloto self-hosted em VPS

Este roteiro usa Ubuntu LTS, Docker Engine com Compose v2 e Nginx no host. Use um VPS dedicado e um commit de candidato revisado. Reserve inicialmente 2 vCPU, 4 GiB de RAM e espaço suficiente para o banco, imagens e backups. Essa é uma alocação inicial de piloto sem inferência no VPS. Ajuste pelo ensaio de carga no host alvo. [Docker Engine no Ubuntu](https://docs.docker.com/engine/install/ubuntu/)

## Rede e certificados

1. Configure um registro A e, se usar IPv6, AAAA para o domínio do piloto. Confirme que ambos apontam para o host. Publique AAAA apenas se os listeners IPv6 do Nginx e as regras do firewall estiverem configurados para o mesmo perfil.
2. No firewall do VPS e do provedor, permita TCP 443 ao público do piloto, TCP 80 para emissão e renovação ACME e SSH apenas da rede administrativa. Mantenha 8080 em `127.0.0.1`. Não publique 5432, 9090, 3100 ou 11434. Restrinja acesso administrativo ao daemon Docker. Valide as portas por uma segunda máquina autorizada. A publicação de portas Docker tem regras próprias. [Docker e firewall](https://docs.docker.com/engine/network/packet-filtering-firewalls/)
3. Instale Nginx e Certbot. Antes de carregar o bloco TLS, crie um vhost temporário em HTTP com `server_name` do domínio e `location ^~ /.well-known/acme-challenge/ { root /var/www/opswatch-acme; try_files $uri =404; }` e `location / { return 404; }`. Prepare esse diretório, rode `sudo nginx -t` e recarregue Nginx. Emita o certificado com `sudo certbot certonly --webroot -w /var/www/opswatch-acme -d SEU_DOMINIO`.
4. Adapte [opswatch-nginx.conf](opswatch-nginx.conf) para o domínio real e caminhos do certificado. O template preserva o webroot ACME e redireciona os outros caminhos para HTTPS. Ative o perfil de acesso privado antes de colocar o vhost TLS em serviço no piloto. Valide com `sudo nginx -t` e recarregue. Configure no Certbot o hook `--deploy-hook 'nginx -t && systemctl reload nginx'` e execute `sudo certbot renew --dry-run`. [Certbot webroot e renovação](https://eff-certbot.readthedocs.io/en/stable/using.html#webroot)
5. Valide HTTPS e cookies Secure. O proxy sobrescreve cabeçalhos de origem do IP. Use `OPSWATCH_TRUSTED_PROXIES` apenas após identificar o IP TCP exato visto pelo Go, limitar acesso ao upstream e confirmar que o proxy substitui o cabeçalho. Sem isso, mantenha vazio e use os limites por cliente na borda.

No host autorizado, registre `sudo ss -ltnp`, `docker compose -p opswatch-pilot -f compose.yaml -f ops/compose.pilot.yaml ps` com o arquivo de ambiente da instalação e o estado do firewall. Confirme que a política do provedor permite 22 somente da rede administrativa e 80/443 conforme o piloto. A partir de outra máquina autorizada, teste `curl -I https://SEU_DOMINIO` e tente conectar às portas 8080 e 5432 do IP público; essas duas conexões devem falhar. Faça a mesma verificação em IPv6 se houver AAAA. Teste uma segunda sessão SSH e o acesso à console antes de alterar regras administrativas.

Depois de ativar o webroot ACME, confira um arquivo de teste em `http://SEU_DOMINIO/.well-known/acme-challenge/` e remova somente esse arquivo de teste após a verificação. Antes de abrir o acesso ao público do piloto, confirme login, cookie Secure, 401 ao consultar administração sem sessão e 403 para mutação com Origin divergente.

## Acesso privado no Nginx

O perfil opcional usa a allowlist de IPs do Nginx. Para o beta, habilite o include no escopo do servidor HTTPS antes de habilitar o vhost. As regras são herdadas pela rota que encaminha a aplicação inteira, incluindo login, instalação, API, demo, assets e avisos. O arquivo inicial recusa todos os clientes. O HTTP serve o webroot ACME e redireciona as demais rotas para HTTPS.

Na primeira ativação, instale o arquivo fora do checkout e do diretório `conf.d`:

```bash
sudo install -d -m 0750 /etc/nginx/opswatch
sudo test ! -e /etc/nginx/opswatch/pilot-access.conf &&
  sudo install -m 0640 ops/nginx/pilot-access.conf /etc/nginx/opswatch/pilot-access.conf
sudoedit /etc/nginx/opswatch/pilot-access.conf
```

Adicione uma linha `allow IP_DO_CONVIDADO;` para cada IP de saída verificado, incluindo o do operador. Substitua o marcador pelo endereço IPv4 ou IPv6 real e mantenha `deny all;` no final. Prefira IPs individuais ou uma rede VPN administrativa com saída conhecida. Um IP compartilhado autoriza a passagem no proxy de todos os clientes que saem por ele. Cada convidado precisa de uma conta própria no OpsWatch para usar os fluxos autenticados. Se um IP mudar ou sair da lista, edite o arquivo e recarregue a configuração.

Descomente `include /etc/nginx/opswatch/pilot-access.conf;` em [opswatch-nginx.conf](opswatch-nginx.conf) no bloco HTTPS adaptado. Aplique a alteração com `sudo nginx -t && sudo systemctl reload nginx`. Confirme 403 em HTTPS a partir de um cliente fora da lista e acesso a partir de um cliente incluído. Repita nos endereços IPv4 e IPv6 atendidos. Confira a renovação ACME em HTTP. O include depende do endereço do cliente visto pelo Nginx, com conexão direta ao proxy. Se houver outro proxy ou CDN na frente, confirme a topologia e a origem confiável antes de usar o perfil. Um cabeçalho encaminhado pelo cliente não deve virar sua identidade na allowlist. Preserve a sobrescrita dos cabeçalhos e a configuração explícita de trusted proxies no Go.

O perfil usa IPs, sem senha adicional no proxy. As credenciais das contas da aplicação permanecem na instalação. O usuário mantém o login e a sessão HTTPS do OpsWatch após passar pela allowlist. Se Alertmanager precisar enviar ao webhook pelo mesmo vhost, inclua sua origem verificada e preserve a credencial Bearer do webhook.

Na VPS, sirva o frontend estático pelo Go em loopback atrás do Nginx. Os servidores Vite avulsos do app e do sandbox configuram `0.0.0.0` e `allowedHosts: true`. Use esses servidores apenas no ambiente de desenvolvimento isolado. As portas internas de PostgreSQL, Prometheus, Loki e Ollama ficam sem publicação pública. A checagem do firewall e do provedor deve ocorrer no host autorizado.

### Ensaio local de acesso

O teste `tests/e2e/pilot-access.cjs` usa uma instalação descartável e as duas fases `denied` e `allowed`. Use o Compose base, `ops/compose.pilot.yaml` e `tests/e2e/pilot.compose.yaml` com projeto e volumes novos. Renderize o template com certificado de teste para `127.0.0.1`, upstream `http://opswatch:8080`, URL HTTPS com a porta publicada de teste e o include em `/fixtures/pilot-access.conf`. Coloque no webroot de teste `.well-known/acme-challenge/pilot-fixture` com o conteúdo `local-acme-path-fixture`. Use somente portas publicadas em loopback.

Configure `OPSWATCH_PILOT_ACCESS_URL`, `OPSWATCH_PILOT_ACCESS_HTTP_URL`, `OPSWATCH_PILOT_ACCESS_CA`, `OPSWATCH_BOOTSTRAP_TOKEN` e o Playwright conforme o laboratório. Execute `node tests/e2e/pilot-access.cjs denied` com a regra `deny all;`. Em seguida adicione acima dela o IP do cliente de teste observado pelo Nginx, valide e recarregue o Nginx da fixture e execute `node tests/e2e/pilot-access.cjs allowed`. A fase autorizada cria uma conta descartável com senha aleatória para testar o login e a sessão.

Passaram localmente `nginx -t` com as duas versões da allowlist, as recusas de todas as rotas protegidas, HTTP com redirecionamento e ACME, HTTPS com a CA de teste, login com cookie `__Host-` seguro, sessão, demo, assets e avisos. O Node validou a CA e o nome no certificado. A exceção do Playwright ficou restrita à fixture de loopback. A configuração resolvida e as portas publicadas dos containers confirmaram loopback no app e no proxy e ausência de publicação do PostgreSQL. A validação de certificado público e de acesso pela rede externa permanece para o VPS autorizado.

## Instalação

Em um terminal privado, a partir do checkout revisado, crie um arquivo de ambiente fora do checkout. As credenciais abaixo são geradas para uma instalação nova. Proteja o arquivo e mantenha a chave de IA separada do backup lógico.

```bash
umask 077
env_file="$HOME/.config/opswatch/pilot.env"
mkdir -p "$(dirname "$env_file")"
test ! -e "$env_file" || { echo 'Use a configuração existente'; exit 1; }
{
  printf 'OPSWATCH_ORIGIN=https://SEU_DOMINIO\nOPSWATCH_PORT=8080\n'
  printf 'OPSWATCH_DB_PASSWORD=%s\n' "$(openssl rand -hex 32)"
  printf 'OPSWATCH_BOOTSTRAP_TOKEN=%s\n' "$(openssl rand -hex 32)"
  printf 'OPSWATCH_ALERTMANAGER_TOKEN=%s\n' "$(openssl rand -hex 32)"
  printf 'OPSWATCH_AI_KEY=%s\n' "$(openssl rand -base64 32)"
} > "$env_file"
# Edite SEU_DOMINIO antes de iniciar.
export OPSWATCH_IMAGE="opswatch-local:$(cat VERSION)-$(git rev-parse --short=12 HEAD)"
pilot() { docker compose --env-file "$env_file" -p opswatch-pilot -f compose.yaml -f ops/compose.pilot.yaml "$@"; }
pilot config --quiet
pilot build opswatch
pilot up -d --no-build --wait
```

Verifique `pilot ps`, `curl -fsS http://127.0.0.1:8080/api/healthz`, `curl -fsS http://127.0.0.1:8080/api/readyz` e `curl -fsS https://SEU_DOMINIO/api/readyz`. Entre pela origem pública configurada. Depois do bootstrap, remova o código do arquivo e execute `pilot up -d --no-build --wait opswatch`. Preserve o mesmo nome de projeto e o volume `opswatch-pilot_opswatch_db`. Informe o segredo de webhook ao Alertmanager por arquivo protegido. Configure allowlists de fontes e IA no arquivo de ambiente somente conforme necessário. Preserve local-only. [Observabilidade](OBSERVABILITY.md) · [Recuperação](SELF_HOSTED_RECOVERY.md)

## Backup, atualização e rollback

Use o mesmo helper e um caminho privado fora do volume. Mantenha uma cópia criptografada fora do VPS. Registre versão, commit, imagem e horário da cópia.

```bash
umask 077
backup="$HOME/opswatch-backup-$(date -u +%Y%m%dT%H%M%SZ).dump"
pilot exec -T postgres pg_dump -U opswatch -d opswatch -Fc --no-owner --no-acl > "$backup"
test -s "$backup"
sha256sum "$backup"
restore_db="opswatch_restore_$(date -u +%Y%m%d%H%M%S)"
pilot exec -T postgres createdb -U opswatch -T template0 "$restore_db"
pilot exec -T postgres pg_restore -U opswatch -d "$restore_db" --exit-on-error --single-transaction --no-owner --no-acl < "$backup"
```

Teste a base restaurada em uma instância isolada com a chave original. Em uma recuperação real, invalide sessões e tokens históricos antes de reabrir o acesso. Guarde a imagem anterior. Antes de atualizar, ensaie com uma cópia, pare o OpsWatch e outros escritores, faça um backup final, construa a nova imagem com novo tag e suba com `pilot up -d --no-build --wait`. Confira versão da imagem, readiness, login, webhook e retomada de investigação. O banco aplica migrations no startup.

Se o esquema for comprovadamente compatível, volte o valor de `OPSWATCH_IMAGE` ao tag anterior e suba a imagem anterior com o mesmo helper. Se o esquema mudou de forma incompatível, restaure o backup anterior em um banco novo. Aponte o Go para esse banco usando um override Compose revisado em `services.opswatch.environment.PGDATABASE` antes de subir a imagem anterior. Preserve a base pós-atualização e registre os dados que terão de ser reconciliados. O dump lógico não fornece recuperação point-in-time. [Operação e recuperação de conta](SELF_HOSTED_RECOVERY.md)

Preencha o registro do piloto com host, domínio, IP administrativo, SHA, digest da imagem, versão PostgreSQL, SHA-256 do dump, idade do backup, tempo de transferência, tempo de restore e tempo até login e recuperação dos jobs. No ensaio local, o RTO foi 29,468 s para uma cópia sintética pequena. Estabeleça objetivos de RPO e RTO somente após medir no host real. [Resultados locais e matriz](PILOT_VALIDATION.md)

# Piloto self-hosted em VPS

Este roteiro usa Ubuntu LTS, Docker Engine com Compose v2 e Nginx no host. Use um VPS dedicado e um commit de candidato revisado. Reserve inicialmente 2 vCPU, 4 GiB de RAM e espaço suficiente para o banco, imagens e backups. Essa é uma alocação inicial de piloto sem inferência no VPS. Ajuste pelo ensaio de carga no host alvo. [Docker Engine no Ubuntu](https://docs.docker.com/engine/install/ubuntu/)

## Rede e certificados

1. Configure um registro A e, se usar IPv6, AAAA para o domínio do piloto. Confirme que ambos apontam para o host.
2. No firewall do VPS e do provedor, permita TCP 443 ao público do piloto, TCP 80 para emissão e renovação ACME e SSH apenas da rede administrativa. Mantenha 8080 em `127.0.0.1`. Não publique 5432, 9090, 3100 ou 11434. Restrinja acesso administrativo ao daemon Docker. Valide as portas por uma segunda máquina autorizada. A publicação de portas Docker tem regras próprias. [Docker e firewall](https://docs.docker.com/engine/network/packet-filtering-firewalls/)
3. Instale Nginx e Certbot. Antes de carregar o bloco TLS, crie um vhost temporário em HTTP com `server_name` do domínio e `location /.well-known/acme-challenge/ { root /var/www/opswatch-acme; }`. Prepare esse diretório, rode `sudo nginx -t` e recarregue Nginx. Emita o certificado com `sudo certbot certonly --webroot -w /var/www/opswatch-acme -d SEU_DOMINIO`.
4. Adapte [opswatch-nginx.conf](opswatch-nginx.conf) para o domínio real e caminhos do certificado. O template preserva o webroot ACME e redireciona os outros caminhos para HTTPS. Valide com `sudo nginx -t` e recarregue. Configure no Certbot o hook `--deploy-hook 'nginx -t && systemctl reload nginx'` e execute `sudo certbot renew --dry-run`. [Certbot webroot e renovação](https://eff-certbot.readthedocs.io/en/stable/using.html#webroot)
5. Valide HTTPS e cookies Secure. O proxy sobrescreve cabeçalhos de origem do IP. Use `OPSWATCH_TRUSTED_PROXIES` apenas após identificar o IP TCP exato visto pelo Go, limitar acesso ao upstream e confirmar que o proxy substitui o cabeçalho. Sem isso, mantenha vazio e use os limites por cliente na borda.

No host autorizado, registre `sudo ss -ltnp`, `docker compose -p opswatch-pilot -f compose.yaml -f ops/compose.pilot.yaml ps` com o arquivo de ambiente da instalação e o estado do firewall. Confirme que a política do provedor permite 22 somente da rede administrativa e 80/443 conforme o piloto. A partir de outra máquina autorizada, teste `curl -I https://SEU_DOMINIO` e tente conectar às portas 8080 e 5432 do IP público; essas duas conexões devem falhar. Faça a mesma verificação em IPv6 se houver AAAA. Teste uma segunda sessão SSH e o acesso à console antes de alterar regras administrativas.

Depois de ativar o webroot ACME, confira um arquivo de teste em `http://SEU_DOMINIO/.well-known/acme-challenge/` e remova somente esse arquivo de teste após a verificação. Antes de abrir o acesso ao público do piloto, confirme login, cookie Secure, 401 ao consultar administração sem sessão e 403 para mutação com Origin divergente.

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

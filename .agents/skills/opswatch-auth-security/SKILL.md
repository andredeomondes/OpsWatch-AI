---
name: opswatch-auth-security
description: Protege bootstrap, login, cookies, sessões e autorização da instalação real do OpsWatch AI. Use ao alterar autenticação local ou adicionar uma rota protegida.
---

Leia docs/API_CONTRACT.md e docs/LOCAL_DEVELOPMENT.md. Preserve a transação do bootstrap e o segredo fornecido pelo operador. Nunca coloque o segredo no bundle, em parâmetros de URL ou em logs.

Rotas de escrita por sessão devem passar pela validação da origem configurada. Declare explicitamente os papéis aceitos em cada rota protegida. Releia o papel e o status da conta no PostgreSQL ao resolver a sessão. HTTPS usa cookie __Host, Secure, HttpOnly e SameSite Strict. O cookie HTTP é reservado ao loopback.

Teste com PostgreSQL descartável quando modificar bootstrap ou sessão. Cubra disputa entre requisições, rejeição sem segredo ou com origem incorreta, revogação, expiração e acesso de cada papel. A navegação real deve continuar independente das fixtures de /demo.

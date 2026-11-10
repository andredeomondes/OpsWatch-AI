---
name: opswatch-go-foundation
description: Evolui a API Go, o bootstrap, a persistência e o Compose do OpsWatch AI. Use quando alterar rotas de fundação, migrações, autenticação local ou inicialização.
---

Leia docs/ARCHITECTURE.md e docs/API_CONTRACT.md. Separe liveness de readiness. Propague o contexto e imponha limites de tempo. Valide o ambiente e mantenha segredos fora dos logs.

Acrescente migrações numeradas e preserve as já aplicadas. Serialização de migrações e do primeiro administrador deve ocorrer no PostgreSQL para proteger múltiplas instâncias. Teste a inicialização concorrente em banco dedicado antes de conectar o wizard.

Mantenha PostgreSQL em rede interna do Compose. Rode go test, go vet e docker compose config. Quando o daemon estiver disponível, verifique também inicialização e reinício com o mesmo volume local.

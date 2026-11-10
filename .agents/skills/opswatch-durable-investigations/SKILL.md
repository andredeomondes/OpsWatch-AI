---
name: opswatch-durable-investigations
description: Evolui os jobs PostgreSQL, checkpoints, evidências e recuperação do AI Investigator do OpsWatch AI. Use ao adicionar etapas, alterar tentativas ou integrar um provedor ao worker.
---

Leia docs/INVESTIGATION_LIFECYCLE.md e docs/AI_ROUTING.md. Mantenha a janela e o plano de fontes estáveis após o checkpoint. Antes de consultar novamente, confirme que a etapa ainda não foi confirmada e que a fonte continua autorizada.

A transação de checkpoint deve conferir a versão, o dono e a validade do lease, persistir as evidências e avançar a etapa juntas. Dados coletados e redigidos ficam no catálogo. Preserve as referências e o vínculo de retenção. Antes de cada chamada, inclusive fallback, confira política e orçamento, reserve a tentativa e audite a decisão sem gravar segredos. Quando o provedor expõe um limite de preço no fio, vincule-o à tarifa reservada e teste a unidade. Verifique 429, Retry-After e recusa de segurança. Informe se a validação foi com mock ou endpoint real.

Teste a expiração de lease, o commit tardio, o cancelamento concorrente e a retomada em PostgreSQL real. Confirme pelo navegador que a etapa concluída e as evidências sobrevivem ao reinício.

export type ServiceStatus = 'Saudável' | 'Degradado' | 'Indisponível';
export type Service = { id: string; name: string; environment: string; source: string; status: ServiceStatus; errorRate: string; latency: string; requestRate: string; updated: string; type: string; region: string; events: string[] };
export type Incident = { id: string; title: string; service: string; severity: 'Crítica' | 'Alta' | 'Média'; status: 'Investigando' | 'Aberto' | 'Resolvido'; started: string; assignee: string; investigation: string; impact: string };
export type DataSource = { id: string; name: string; provider: string; endpoint: string; status: string; telemetry: string[]; checked: string; auth: string; enabled: boolean };
export type Alert = { id: string; source: string; name: string; service: string; severity: string; state: string; triggered: string; updated: string; rule: string };
export type Investigation = { id: string; incidentId: string; service: string; title: string; status: string; started: string; sources: string[]; summary: string; hypothesis: string; evidence: string[]; conflictingEvidence: string[]; missing: string; action: string; risk: string };

export const services: Service[] = [
  { id:'svc-api', name:'api-gateway', environment:'Produção', source:'Prometheus Local', status:'Saudável', errorRate:'0,18%', latency:'84 ms', requestRate:'312 req/s', updated:'há 1 min', type:'HTTP / Go', region:'sa-east-1', events:['Deploy v2.18.4 concluído','Latência p95 normalizada'] },
  { id:'svc-checkout', name:'checkout-service', environment:'Produção', source:'Prometheus Local', status:'Degradado', errorRate:'4,82%', latency:'612 ms', requestRate:'84 req/s', updated:'há 2 min', type:'HTTP / Go', region:'sa-east-1', events:['Aumento de respostas HTTP 5xx','Deploy v2.18.3 às 14:32'] },
  { id:'svc-payments', name:'payments-service', environment:'Produção', source:'Prometheus Local', status:'Degradado', errorRate:'1,24%', latency:'1.240 ms', requestRate:'61 req/s', updated:'há 3 min', type:'HTTP / Go', region:'sa-east-1', events:['p95 acima do limite por 18 min','Pool de conexões sob carga'] },
  { id:'svc-auth', name:'auth-service', environment:'Produção', source:'Prometheus Local', status:'Saudável', errorRate:'0,06%', latency:'43 ms', requestRate:'142 req/s', updated:'há 1 min', type:'HTTP / Go', region:'sa-east-1', events:['Sem eventos recentes'] },
  { id:'svc-postgres', name:'postgres-primary', environment:'Produção', source:'AWS CloudWatch', status:'Degradado', errorRate:'—', latency:'—', requestRate:'—', updated:'há 4 min', type:'PostgreSQL 15', region:'sa-east-1', events:['Pool de conexões em 92%','Aviso de conexões próximas do limite'] },
  { id:'svc-catalog', name:'catalog-worker', environment:'Staging', source:'Prometheus Local', status:'Saudável', errorRate:'0,00%', latency:'128 ms', requestRate:'23 jobs/s', updated:'há 6 min', type:'Worker / Go', region:'sa-east-1', events:['Fila processada normalmente'] },
];
export const dataSources: DataSource[] = [
 { id:'src-prom',name:'Prometheus Local',provider:'Prometheus',endpoint:'http://prometheus.local:9090',status:'Conectado (simulado)',telemetry:['Métricas'],checked:'há 2 min',auth:'Sem autenticação',enabled:true },
 { id:'src-loki',name:'Loki Production',provider:'Loki',endpoint:'http://loki.internal:3100',status:'Conectado (simulado)',telemetry:['Logs'],checked:'há 4 min',auth:'Basic Auth',enabled:true },
 { id:'src-cloud',name:'AWS CloudWatch',provider:'AWS CloudWatch',endpoint:'sa-east-1 · opswatch-prod',status:'Atenção (simulado)',telemetry:['Métricas','Eventos'],checked:'há 8 min',auth:'Perfil local (mock)',enabled:true },
];
export const incidents: Incident[] = [
 { id:'INC-2025-041',title:'Aumento de erros HTTP 5xx em checkout-service',service:'checkout-service',severity:'Crítica',status:'Investigando',started:'Hoje, 14:38',assignee:'Marina Costa',investigation:'INV-2025-018',impact:'Falhas intermitentes no fluxo de finalização de compra; 4,82% das requisições com erro.' },
 { id:'INC-2025-039',title:'Saturação de conexões PostgreSQL',service:'postgres-primary',severity:'Alta',status:'Aberto',started:'Hoje, 13:52',assignee:'Rafael Lima',investigation:'INV-2025-016',impact:'Pool de conexões em 92%; pode afetar checkout e pagamentos.' },
 { id:'INC-2025-036',title:'Aumento de latência p95 em payments-service',service:'payments-service',severity:'Média',status:'Investigando',started:'Hoje, 12:17',assignee:'Não atribuído',investigation:'INV-2025-014',impact:'Latência p95 em 1.240 ms, acima do limite de 800 ms.' },
];
export const investigations: Investigation[] = [
  { id:'INV-2025-018',incidentId:'INC-2025-041',service:'checkout-service',title:'Erros 5xx no checkout',status:'Em andamento',started:'Hoje, 14:41',sources:['Prometheus Local','Loki Production'],summary:'O aumento de erros começou três minutos após o deploy v2.18.3. Os registros mostram falhas de aquisição de conexão durante a confirmação do pedido. A relação temporal é consistente, mas ainda não confirma causalidade.',hypothesis:'O novo caminho de confirmação pode estar mantendo conexões abertas por mais tempo, pressionando o pool compartilhado do PostgreSQL.',evidence:['HTTP 5xx aumentaram para 4,82% às 14:38','Log: timeout ao adquirir conexão no checkout','Deploy v2.18.3 concluído às 14:32','postgres-primary atingiu 92% do pool'],conflictingEvidence:['A taxa de erro do api-gateway permanece em 0,18%, sem falha generalizada na borda.'],missing:'Comparação do pool de conexões antes/depois do deploy e revisão do diff de v2.18.3.',action:'Revisar o ciclo de vida das conexões no caminho de confirmação; considerar rollback apenas após revisão do responsável.',risk:'Rollback pode interromper pedidos em andamento. Requer aprovação humana.' },
  { id:'INV-2025-016',incidentId:'INC-2025-039',service:'postgres-primary',title:'Saturação do pool PostgreSQL',status:'Concluída',started:'Hoje, 13:55',sources:['AWS CloudWatch','Loki Production'],summary:'O uso de conexões cresceu com o aumento de chamadas de checkout. Evidência aponta pressão compartilhada, sem confirmação de vazamento.',hypothesis:'Pico de concorrência combinado com conexões longas nos serviços consumidores.',evidence:['Pool em 92% às 13:52','Avisos de espera por conexão nos logs'],conflictingEvidence:['CPU do banco permaneceu dentro da faixa observada no período anterior.'],missing:'Histórico detalhado por consumidor.',action:'Revisar limites do pool por serviço e acompanhar conexões ativas.',risk:'Aumentar limite sem validar capacidade pode elevar a pressão de memória.' },
  { id:'INV-2025-014',incidentId:'INC-2025-036',service:'payments-service',title:'Latência elevada em pagamentos',status:'Em andamento',started:'Hoje, 12:20',sources:['Prometheus Local'],summary:'A latência subiu durante aumento da espera por conexões. Dados disponíveis não distinguem dependência externa de pressão no banco.',hypothesis:'A espera no pool pode estar contribuindo para o p95 elevado.',evidence:['p95 de 1.240 ms por 18 min','Aumento de conexões ativas'],conflictingEvidence:['O erro HTTP em payments-service permanece em 1,24%, sem aumento proporcional à latência.'],missing:'Trace distribuído da chamada ao provedor de pagamentos.',action:'Coletar traces e comparar o tempo de espera no pool.',risk:'Nenhuma alteração automática sugerida.' },
];
export const alerts: Alert[] = [
 { id:'ALT-8821',source:'Prometheus Local',name:'CheckoutHttp5xxRateHigh',service:'checkout-service',severity:'Crítica',state:'Disparado',triggered:'Hoje, 14:38',updated:'há 2 min',rule:'taxa HTTP 5xx > 2% por 5 min' },
 { id:'ALT-8814',source:'AWS CloudWatch',name:'PostgresConnectionPoolNearLimit',service:'postgres-primary',severity:'Alta',state:'Disparado',triggered:'Hoje, 13:52',updated:'há 4 min',rule:'conexões utilizadas > 85% por 3 min' },
 { id:'ALT-8790',source:'Prometheus Local',name:'PaymentsLatencyP95High',service:'payments-service',severity:'Média',state:'Disparado',triggered:'Hoje, 12:17',updated:'há 3 min',rule:'p95 > 800 ms por 10 min' },
 { id:'ALT-8756',source:'Loki Production',name:'AuthTokenRefreshErrors',service:'auth-service',severity:'Baixa',state:'Resolvido',triggered:'Ontem, 18:12',updated:'Ontem, 18:27',rule:'5 erros de renovação em 2 min' },
];
const localDate = (offset = 0) => {
 const date = new Date();
 date.setDate(date.getDate() - offset);
 return `${date.getFullYear()}-${String(date.getMonth()+1).padStart(2,'0')}-${String(date.getDate()).padStart(2,'0')}`;
};
export const activity = [
  { date:localDate(),time:'Hoje, 14:41:12',event:'Investigação iniciada',detail:'INV-2025-018 · checkout-service',user:'Marina Costa',service:'checkout-service',type:'Investigação' },
  { date:localDate(),time:'Hoje, 14:38:04',event:'Incidente criado',detail:'INC-2025-041 · alerta ALT-8821',user:'Sistema local (simulado)',service:'checkout-service',type:'Incidente' },
  { date:localDate(),time:'Hoje, 14:32:20',event:'Deploy observado',detail:'checkout-service · v2.18.3',user:'Sistema local (simulado)',service:'checkout-service',type:'Evento' },
  { date:localDate(),time:'Hoje, 13:55:08',event:'Investigação concluída',detail:'INV-2025-016 · postgres-primary',user:'Rafael Lima',service:'postgres-primary',type:'Investigação' },
  { date:localDate(),time:'Hoje, 13:52:41',event:'Incidente criado',detail:'INC-2025-039 · conexões PostgreSQL',user:'Sistema local (simulado)',service:'postgres-primary',type:'Incidente' },
  { date:localDate(1),time:'Ontem, 11:09:16',event:'Fonte testada',detail:'Prometheus Local · teste simulado',user:'Marina Costa',service:'—',type:'Configuração' },
];
export const serviceSeries = [34,32,36,38,33,35,39,37,43,42,47,44,48,52,56,61,58,64,68,66,72,75,71,78,81,83,79,74,72,68,62,58,55,51,48,44,42,39,38,34,32,30,31,29,27,26,25,24];
export const logLines = [
 '14:38:09.281 ERROR checkout.confirmation — timeout ao adquirir conexão',
 '14:38:09.282 WARN  db.pool — wait duration=3000ms active=46 idle=2',
 '14:38:11.904 ERROR checkout.http — POST /v1/checkout/confirm status=500',
 '14:39:02.115 WARN  db.pool — conexão disponível após espera de 2841ms',
 '14:40:17.777 ERROR checkout.confirmation — contexto expirado durante persistência',
];

const scenario = process.argv[2];
if (!['normal', 'latency', 'errors', 'dependency'].includes(scenario)) {
 console.error('Escolha: normal, latency, errors ou dependency.');
 process.exit(1);
}
fetch('http://127.0.0.1:8080/scenario/' + scenario, { method: 'POST', signal: AbortSignal.timeout(4000) })
 .then(async response => {
  if (!response.ok) throw new Error('HTTP ' + response.status);
  const result = await response.json();
  console.log(result.expiresAt
   ? `Cenário ${result.scenario} ativo por 90 segundos.`
   : 'Operação normal restaurada.');
 })
 .catch(error => { console.error(error.message); process.exitCode = 1; });

const fs = require('node:fs');

const [auditPath, graphPath, auditStatus] = process.argv.slice(2);
const read = path => JSON.parse(fs.readFileSync(path, 'utf8').replace(/^\uFEFF/, ''));
const audit = read(auditPath);
const graph = read(graphPath);

if (!audit.metadata?.vulnerabilities || !audit.advisories || !['0', '1'].includes(auditStatus)) {
  throw new Error('pnpm audit did not return a complete advisory report.');
}
if (!graph.some(project => project.name === '@workspace/opswatch-ai')) {
  throw new Error('Missing OpsWatch dependency graph.');
}

const packages = new Map();
function collect(node) {
  for (const scope of ['dependencies', 'devDependencies', 'optionalDependencies']) {
    for (const [alias, dependency] of Object.entries(node[scope] ?? {})) {
      const name = dependency.from ?? alias;
      if (!packages.has(name)) packages.set(name, new Set());
      packages.get(name).add(dependency.version);
      collect(dependency);
    }
  }
}
graph.forEach(collect);

const high = Object.values(audit.advisories).filter(item => ['high', 'critical'].includes(item.severity));
if (auditStatus === '1' && high.length === 0) {
  throw new Error('Audit failed without listing a high or critical advisory.');
}
for (const item of high) {
  const versions = packages.get(item.module_name);
  const applies = versions && (!item.findings?.length || item.findings.some(finding => versions.has(finding.version)));
  console.log(`${applies ? 'OpsWatch' : 'Outside OpsWatch graph'} ${item.severity} ${item.module_name} ${item.github_advisory_id}`);
  if (applies) process.exitCode = 1;
}
console.log(`Reviewed ${packages.size} package names in the OpsWatch graph.`);

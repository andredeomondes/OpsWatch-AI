const fs = require('node:fs');
const path = require('node:path');

const root = path.resolve(__dirname, '..');
const read = file => fs.readFileSync(path.join(root, file), 'utf8');
const registered = new Set();
for (const file of ['handler', 'auth', 'catalog', 'incidents', 'investigations', 'ai']) {
  for (const match of read('backend/internal/httpapi/' + file + '.go').matchAll(/"(GET|POST|PUT|PATCH) \/api(\/[^"]*)"/g)) {
    if (match[2] !== '/') registered.add(match[1] + ' ' + match[2]);
  }
}

let route = '';
const documented = new Set();
for (const line of read('docs/openapi.yaml').split(/\r?\n/)) {
  const definition = /^  (\/[^:]+):$/.exec(line);
  if (definition) route = definition[1];
  const method = /^    (get|post|put|patch):$/.exec(line);
  if (method && route) documented.add(method[1].toUpperCase() + ' ' + route);
}

const priority = / (\/(auth|admin|setup|sources|services|incidents|investigations|ai)(\/|$))/;
for (const operation of documented) {
  if (!registered.has(operation)) throw new Error('Documented operation is not registered: ' + operation);
}
for (const operation of registered) {
  if (priority.test(operation) && !documented.has(operation)) throw new Error('Priority operation missing from OpenAPI: ' + operation);
}
console.log(`OpenAPI describes ${documented.size} registered Go operations.`);

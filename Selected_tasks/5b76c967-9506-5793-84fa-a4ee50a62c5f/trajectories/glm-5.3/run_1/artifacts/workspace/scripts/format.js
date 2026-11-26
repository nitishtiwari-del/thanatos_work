// The format gate: checks, without rewriting, every `.js`, `.mjs` and `.json`
// file under `bin/`, `src/`, `test/` and `scripts/`, and `package.json`, for:
// carriage returns, tabs, trailing white space, lines longer than 120
// characters, and files that do not end with exactly one newline.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const FORMAT_DIRS = ['bin', 'src', 'test', 'scripts'];

const MAX_LINE = 120;

export function formatProblems(source) {
  const problems = [];
  if (source.includes('\r')) {
    problems.push('carriage return');
  }
  const lines = source.split('\n');
  lines.forEach((line, i) => {
    if (line.includes('\t')) {
      problems.push(`tab at line ${i + 1}`);
    }
    if (line !== line.trimEnd()) {
      problems.push(`trailing white space at line ${i + 1}`);
    }
    if (line.length > MAX_LINE) {
      problems.push(`line ${i + 1} longer than ${MAX_LINE} characters`);
    }
  });
  // The file must end with exactly one newline: neither more nor fewer.
  if (!source.endsWith('\n')) {
    problems.push('file does not end with a newline');
  } else if (source.endsWith('\n\n')) {
    problems.push('file ends with more than one newline');
  }
  return problems;
}

function collectFiles() {
  const files = [path.join(root, 'package.json')];
  const walk = (dir) => {
    let entries;
    try {
      entries = fs.readdirSync(dir, { withFileTypes: true });
    } catch {
      return;
    }
    for (const entry of entries) {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) {
        walk(full);
      } else if (/\.(js|mjs|json)$/.test(entry.name)) {
        files.push(full);
      }
    }
  };
  for (const dir of FORMAT_DIRS) {
    walk(path.join(root, dir));
  }
  return files.sort();
}

export function main() {
  let failed = false;
  for (const file of collectFiles()) {
    const source = fs.readFileSync(file, 'utf8');
    const problems = formatProblems(source);
    if (problems.length > 0) {
      failed = true;
      console.error(`${path.relative(root, file)}:`);
      for (const problem of problems) {
        console.error(`  ${problem}`);
      }
    }
  }
  if (failed) {
    process.exitCode = 1;
  }
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  main();
}

// Checks the formatting of the repository's sources without rewriting them.

import fs from 'node:fs';
import path from 'node:path';

import { ROOT, sourceFiles } from './tree.js';

const MAX_LINE_LENGTH = 120;

function checkFile(file) {
  const problems = [];
  const text = fs.readFileSync(file, 'utf8');
  const report = (line, message) => problems.push({ line, message });

  if (text.includes('\r')) report(0, 'carriage return');

  const lines = text.split('\n');
  for (const [i, line] of lines.entries()) {
    if (i === lines.length - 1) break;
    if (line.includes('\t')) report(i + 1, 'tab');
    if (/[ \t]$/.test(line)) report(i + 1, 'trailing white space');
    if ([...line].length > MAX_LINE_LENGTH) {
      report(i + 1, `line longer than ${MAX_LINE_LENGTH} characters`);
    }
  }

  if (text.length === 0 || !text.endsWith('\n') || text.endsWith('\n\n')) {
    report(lines.length, 'file does not end with exactly one newline');
  }

  return problems;
}

const files = [...sourceFiles(['.js', '.mjs', '.json']), path.join(ROOT, 'package.json')];
let failed = false;

for (const file of files) {
  for (const problem of checkFile(file)) {
    failed = true;
    const where = path.relative(ROOT, file);
    console.error(`${where}:${problem.line}: ${problem.message}`);
  }
}

if (failed) {
  console.error('format: found badly formatted files');
  process.exitCode = 1;
} else {
  console.log(`format: ${files.length} files are formatted correctly`);
}

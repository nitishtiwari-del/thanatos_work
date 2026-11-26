// Formatting gate: carriage returns, tabs, trailing white space, long lines and the final
// newline.  Checks only; nothing is rewritten.

import fs from 'node:fs';

import { relative, sourceFiles } from './sources.mjs';

const MAX_LINE_LENGTH = 120;

function checkFile(file) {
  const problems = [];
  const contents = fs.readFileSync(file, 'utf8');

  if (contents.length === 0 || !contents.endsWith('\n') || contents.endsWith('\n\n')) {
    problems.push({ line: null, message: 'file does not end with exactly one newline' });
  }

  const lines = contents.split('\n');
  if (contents.endsWith('\n')) {
    lines.pop();
  }

  lines.forEach((line, position) => {
    const number = position + 1;
    if (line.includes('\r')) {
      problems.push({ line: number, message: 'carriage return' });
    }
    if (line.includes('\t')) {
      problems.push({ line: number, message: 'tab' });
    }
    if (/[ \t\r]$/.test(line)) {
      problems.push({ line: number, message: 'trailing white space' });
    }
    const length = [...line.replace(/\r$/, '')].length;
    if (length > MAX_LINE_LENGTH) {
      problems.push({ line: number, message: `line is ${length} characters long` });
    }
  });

  return problems;
}

const files = sourceFiles(['.js', '.mjs', '.json'], ['package.json']);
let failed = false;

for (const file of files) {
  for (const problem of checkFile(file)) {
    failed = true;
    const where = problem.line === null ? relative(file) : `${relative(file)}:${problem.line}`;
    process.stdout.write(`${where}: ${problem.message}\n`);
  }
}

process.stdout.write(`checked ${files.length} files\n`);
if (failed) {
  process.exitCode = 1;
}

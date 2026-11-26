#!/usr/bin/env node
/* The format gate: every JavaScript file is checked for carriage returns, tab
 * characters, trailing white space and exactly one final newline. Nothing is
 * rewritten. */

import fs from 'node:fs';
import path from 'node:path';

const DIRECTORIES = ['bin', 'src', 'test', 'tools'];

function sourceFiles() {
  const files = [];
  for (const directory of DIRECTORIES) {
    if (!fs.existsSync(directory)) {
      continue;
    }
    for (const entry of fs.readdirSync(directory, { recursive: true })) {
      if (entry.endsWith('.js')) {
        files.push(path.join(directory, entry));
      }
    }
  }
  return files.sort();
}

function problemsOf(source) {
  const problems = [];
  if (source.includes('\r')) {
    problems.push('contains a carriage return');
  }
  if (source.includes('\t')) {
    problems.push('contains a tab character');
  }
  source.split('\n').forEach((line, index) => {
    if (/[ \t]$/.test(line)) {
      problems.push(`${index + 1}: trailing white space`);
    }
  });
  if (source.length > 0 && !source.endsWith('\n')) {
    problems.push('does not end in a newline');
  }
  if (source.endsWith('\n\n')) {
    problems.push('ends in more than one newline');
  }
  return problems;
}

let failures = 0;
for (const file of sourceFiles()) {
  for (const problem of problemsOf(fs.readFileSync(file, 'utf8'))) {
    process.stdout.write(`${file}:${problem}\n`);
    failures += 1;
  }
}

if (failures > 0) {
  process.stdout.write(`format found ${failures} problem(s)\n`);
  process.exitCode = 1;
} else {
  process.stdout.write('format: all files are formatted\n');
}

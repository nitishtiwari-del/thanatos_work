#!/usr/bin/env node
/* The format gate of eva's CI, in rustfmt's place: it checks the JavaScript
 * under `src/` and changes nothing, refusing a file with a carriage return, a
 * tab, white space at the end of a line, or one that does not end in exactly a
 * single newline.
 */

import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';

const SOURCE = 'src';
const problems = [];

/// Every `.js` file under a directory, in a stable order.
function sourceFiles(directory) {
  const files = [];
  for (const entry of readdirSync(directory).sort()) {
    const path = join(directory, entry);
    if (statSync(path).isDirectory()) {
      files.push(...sourceFiles(path));
    } else if (entry.endsWith('.js')) {
      files.push(path);
    }
  }
  return files;
}

for (const file of sourceFiles(SOURCE)) {
  const name = relative('.', file);
  const text = readFileSync(file, 'utf8');

  if (text.includes('\r')) {
    const line = text.slice(0, text.indexOf('\r')).split('\n').length;
    problems.push(`${name}: a carriage return at line ${line}`);
  }
  if (text.includes('\t')) {
    const line = text.slice(0, text.indexOf('\t')).split('\n').length;
    problems.push(`${name}: a tab at line ${line}`);
  }
  for (const [index, line] of text.split('\n').entries()) {
    if (/[ \t]+$/.test(line)) {
      problems.push(`${name}: white space at the end of line ${index + 1}`);
    }
  }
  if (text !== '' && !text.endsWith('\n')) {
    problems.push(`${name}: the file does not end in a newline`);
  }
  if (text.endsWith('\n\n')) {
    problems.push(`${name}: the file ends in more than one newline`);
  }
}

for (const problem of problems) {
  process.stdout.write(`error: ${problem}\n`);
}
process.exitCode = problems.length > 0 ? 1 : 0;

#!/usr/bin/env node
/* The lint gate: every JavaScript file must parse, must not declare a name it
 * neither uses nor exports, and must not use a name nothing declares. */

import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';

import { lineOf, tokenize } from './tokenize.js';

const DIRECTORIES = ['bin', 'src', 'test', 'tools'];

const KEYWORDS = new Set([
  'as', 'async', 'await', 'break', 'case', 'catch', 'class', 'const', 'continue', 'debugger',
  'default', 'delete', 'do', 'else', 'export', 'extends', 'false', 'finally', 'for', 'from',
  'function', 'get', 'if', 'import', 'in', 'instanceof', 'let', 'new', 'null', 'of', 'return',
  'set', 'static', 'super', 'switch', 'this', 'throw', 'true', 'try', 'typeof', 'var', 'void',
  'while', 'with', 'yield',
]);

const STATEMENT_START = new Set([
  'break', 'class', 'const', 'continue', 'do', 'export', 'for', 'function', 'if', 'import', 'let',
  'return', 'switch', 'throw', 'try', 'var', 'while',
]);

/* Parentheses after these belong to a statement, not to a parameter list. */
const NOT_PARAMETERS = new Set([
  'await', 'case', 'delete', 'do', 'else', 'for', 'if', 'import', 'in', 'instanceof', 'new',
  'of', 'return', 'super', 'switch', 'throw', 'typeof', 'void', 'while', 'yield',
]);

const OBJECT_AFTER = new Set(['return', 'typeof', 'case', 'of', 'in', 'default', 'delete']);

const GLOBALS = new Set([
  ...Object.getOwnPropertyNames(globalThis),
  'arguments',
  'globalThis',
  'undefined',
]);

function isPunct(token, value) {
  return token !== undefined && token.type === 'punct' && token.value === value;
}

function isName(token, value) {
  return token !== undefined && token.type === 'name' && token.value === value;
}

/** Match every opening bracket with its closing one. */
function matchBrackets(tokens) {
  const open = [];
  const match = new Map();
  tokens.forEach((token, index) => {
    if (token.type !== 'punct') {
      return;
    }
    if ('([{'.includes(token.value)) {
      open.push(index);
    } else if (')]}'.includes(token.value)) {
      const start = open.pop();
      if (start !== undefined) {
        match.set(start, index);
      }
    }
  });
  return match;
}

class Analyzer {
  constructor(source) {
    this.source = source;
    this.tokens = tokenize(source);
    this.match = matchBrackets(this.tokens);
    this.bindings = new Set();
    this.checked = new Map();
    this.exported = new Set();
    this.declarations = new Set();
    this.classBodies = new Set();
    this.reexported = new Set();
    this.problems = [];
  }

  at(index) {
    return this.tokens[index];
  }

  declare(index, { checked = false, exported = false } = {}) {
    const token = this.at(index);
    if (token === undefined || token.type !== 'name' || KEYWORDS.has(token.value)) {
      return;
    }
    this.declarations.add(index);
    this.bindings.add(token.value);
    if (checked) {
      this.checked.set(token.value, index);
    }
    if (exported) {
      this.exported.add(token.value);
    }
  }

  /** Where the statement starting at `index` ends. */
  endOfStatement(index) {
    let depth = 0;
    for (let scan = index; scan < this.tokens.length; scan++) {
      const token = this.at(scan);
      if (token.type === 'punct') {
        if ('([{'.includes(token.value)) {
          depth += 1;
        } else if (')]}'.includes(token.value)) {
          if (depth === 0) {
            return scan;
          }
          depth -= 1;
        } else if (token.value === ';' && depth === 0) {
          return scan;
        }
      } else if (
        depth === 0 &&
        token.type === 'name' &&
        token.newlineBefore &&
        STATEMENT_START.has(token.value)
      ) {
        return scan;
      }
    }
    return this.tokens.length;
  }

  /** Skip an initializer, up to a comma at the top level or to `stop`. */
  skipInitializer(index, stop) {
    let depth = 0;
    for (let scan = index; scan < stop; scan++) {
      const token = this.at(scan);
      if (token.type !== 'punct') {
        continue;
      }
      if ('([{'.includes(token.value)) {
        depth += 1;
      } else if (')]}'.includes(token.value)) {
        depth -= 1;
      } else if (token.value === ',' && depth === 0) {
        return scan;
      }
    }
    return stop;
  }

  /** Declare the names bound by one target, a pattern included. */
  parseTarget(index, stop, options) {
    let scan = index;
    if (isPunct(this.at(scan), '...')) {
      scan += 1;
    }
    const token = this.at(scan);
    if (token === undefined || scan >= stop) {
      return stop;
    }
    if (token.type === 'name') {
      this.declare(scan, options);
      return scan + 1;
    }
    if (isPunct(token, '{') || isPunct(token, '[')) {
      const close = this.match.get(scan) ?? stop;
      this.parsePattern(scan + 1, close, isPunct(token, '{'), options);
      return close + 1;
    }
    return scan + 1;
  }

  parsePattern(start, stop, isObject, options) {
    let scan = start;
    while (scan < stop) {
      const token = this.at(scan);
      if (isPunct(token, ',')) {
        scan += 1;
        continue;
      }
      if (isPunct(token, '[') && isObject) {
        /* A computed key: its names are uses, the target follows the colon. */
        const close = this.match.get(scan) ?? stop;
        scan = isPunct(this.at(close + 1), ':') ? close + 2 : close + 1;
        continue;
      }
      if (
        isObject &&
        (token.type === 'name' || token.type === 'string' || token.type === 'number') &&
        isPunct(this.at(scan + 1), ':')
      ) {
        scan = this.parseTarget(scan + 2, stop, options);
        continue;
      }
      scan = this.parseTarget(scan, stop, options);
      if (isPunct(this.at(scan), '=')) {
        scan = this.skipInitializer(scan + 1, stop);
      }
    }
    return stop;
  }

  /** Declare the names of a `const`, `let` or `var` statement. */
  parseBindingList(index, exported) {
    const stop = this.endOfStatement(index);
    let scan = index;
    while (scan < stop) {
      scan = this.parseTarget(scan, stop, { checked: true, exported });
      if (isPunct(this.at(scan), '=')) {
        scan = this.skipInitializer(scan + 1, stop);
      }
      if (isPunct(this.at(scan), ',')) {
        scan += 1;
      } else {
        break;
      }
    }
  }

  parseImport(index) {
    const stop = this.endOfStatement(index);
    for (let scan = index; scan < stop; scan++) {
      const token = this.at(scan);
      if (token.type !== 'name' || KEYWORDS.has(token.value)) {
        continue;
      }
      if (isName(this.at(scan + 1), 'as')) {
        continue;
      }
      this.declare(scan, { checked: true });
    }
  }

  parseParameters(open) {
    const close = this.match.get(open);
    if (close === undefined) {
      return;
    }
    this.parsePattern(open + 1, close, false, {});
  }

  /** Find every declaration in the file. */
  collectDeclarations() {
    this.tokens.forEach((token, index) => {
      if (token.type === 'punct') {
        if (token.value === '(') {
          const close = this.match.get(index);
          const before = this.at(index - 1);
          const after = close === undefined ? undefined : this.at(close + 1);
          const isBody = isPunct(after, '{') || isPunct(after, '=>');
          const statement = before !== undefined && before.type === 'name' && NOT_PARAMETERS.has(before.value);
          if ((isBody && !statement) || isName(before, 'catch')) {
            this.parseParameters(index);
          }
        }
        return;
      }
      if (token.type !== 'name') {
        return;
      }
      const exported = isName(this.at(index - 1), 'export') || isName(this.at(index - 2), 'export');
      if (token.value === 'export' && isPunct(this.at(index + 1), '{')) {
        this.collectReexports(index + 1);
      } else if (
        token.value === 'import' &&
        !isPunct(this.at(index + 1), '(') &&
        !isPunct(this.at(index + 1), '.')
      ) {
        this.parseImport(index + 1);
      } else if (['const', 'let', 'var'].includes(token.value)) {
        this.parseBindingList(index + 1, exported);
      } else if (token.value === 'function') {
        const name = isPunct(this.at(index + 1), '*') ? index + 2 : index + 1;
        if (this.at(name) !== undefined && this.at(name).type === 'name') {
          this.declare(name, { checked: true, exported });
        }
      } else if (token.value === 'class') {
        this.declare(index + 1, { checked: true, exported });
        const body = this.tokens.findIndex(
          (candidate, position) => position > index && isPunct(candidate, '{'),
        );
        if (body !== -1) {
          this.classBodies.add(body);
        }
      } else if (!KEYWORDS.has(token.value) && isPunct(this.at(index + 1), '=>')) {
        this.declare(index, {});
      }
    });
  }

  /** Names of an `export ... from` list name another module's exports. */
  collectReexports(brace) {
    const close = this.match.get(brace);
    if (close === undefined || !isName(this.at(close + 1), 'from')) {
      return;
    }
    for (let scan = brace + 1; scan < close; scan++) {
      this.reexported.add(scan);
    }
  }

  braceKind(index) {
    if (this.classBodies.has(index)) {
      return 'class';
    }
    const before = this.at(index - 1);
    if (before === undefined) {
      return 'block';
    }
    if (before.type === 'punct') {
      return ['=>', ')', '{', '}', ';'].includes(before.value) ? 'block' : 'object';
    }
    if (before.type === 'name') {
      return OBJECT_AFTER.has(before.value) ? 'object' : 'block';
    }
    return 'object';
  }

  /** Every name that is read somewhere in the file. */
  collectUses() {
    const uses = new Set();
    const contexts = [{ type: 'block', ternary: 0 }];
    this.tokens.forEach((token, index) => {
      const context = contexts[contexts.length - 1];
      if (token.type === 'punct') {
        if (token.value === '{') {
          contexts.push({ type: this.braceKind(index), ternary: 0 });
        } else if ('(['.includes(token.value)) {
          contexts.push({ type: 'paren', ternary: 0 });
        } else if (')]}'.includes(token.value)) {
          if (contexts.length > 1) {
            contexts.pop();
          }
        } else if (token.value === '?') {
          context.ternary += 1;
        } else if (token.value === ':' && context.ternary > 0) {
          context.ternary -= 1;
        }
        return;
      }
      if (
        token.type !== 'name' ||
        KEYWORDS.has(token.value) ||
        this.declarations.has(index) ||
        this.reexported.has(index)
      ) {
        return;
      }
      const before = this.at(index - 1);
      if (isPunct(before, '.') || isPunct(before, '?.') || isPunct(before, '#')) {
        return;
      }
      const after = this.at(index + 1);
      if (context.type === 'class') {
        return;
      }
      const keyPosition = isPunct(before, '{') || isPunct(before, ',');
      if (
        context.type === 'object' &&
        context.ternary === 0 &&
        keyPosition &&
        (isPunct(after, ':') || isPunct(after, '('))
      ) {
        return;
      }
      if (isPunct(after, ':') && context.ternary === 0) {
        return;
      }
      uses.add(token.value);
    });
    return uses;
  }

  analyze() {
    this.collectDeclarations();
    const uses = this.collectUses();
    for (const [name, index] of this.checked) {
      if (!uses.has(name) && !this.exported.has(name)) {
        this.problems.push(
          `${lineOf(this.source, this.at(index).start)}: '${name}' is declared but never used`,
        );
      }
    }
    for (const name of uses) {
      if (!this.bindings.has(name) && !GLOBALS.has(name)) {
        this.problems.push(`'${name}' is not defined`);
      }
    }
    return this.problems;
  }
}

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

let failures = 0;
for (const file of sourceFiles()) {
  try {
    execFileSync(process.execPath, ['--check', file], { stdio: 'pipe' });
  } catch (error) {
    process.stdout.write(`${file}: ${error.stderr.toString().trim().split('\n')[0]}\n`);
    failures += 1;
    continue;
  }
  const source = fs.readFileSync(file, 'utf8');
  for (const problem of new Analyzer(source).analyze()) {
    process.stdout.write(`${file}:${problem}\n`);
    failures += 1;
  }
}

if (failures > 0) {
  process.stdout.write(`lint found ${failures} problem(s)\n`);
  process.exitCode = 1;
} else {
  process.stdout.write('lint: no problems found\n');
}

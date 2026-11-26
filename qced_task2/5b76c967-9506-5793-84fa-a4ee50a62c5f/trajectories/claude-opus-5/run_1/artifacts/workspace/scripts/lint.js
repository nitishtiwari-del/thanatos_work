// Checks the repository's JavaScript sources for syntax errors, bindings that
// are never used and identifiers that nothing declares.

import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';

import { tokenize } from './tokenize.js';
import { ROOT, sourceFiles } from './tree.js';

const KEYWORDS = new Set([
  'as',
  'async',
  'await',
  'break',
  'case',
  'catch',
  'class',
  'const',
  'continue',
  'debugger',
  'default',
  'delete',
  'do',
  'else',
  'export',
  'extends',
  'false',
  'finally',
  'for',
  'from',
  'function',
  'get',
  'if',
  'import',
  'in',
  'instanceof',
  'let',
  'new',
  'null',
  'of',
  'return',
  'set',
  'static',
  'super',
  'switch',
  'this',
  'throw',
  'true',
  'try',
  'typeof',
  'var',
  'void',
  'while',
  'with',
  'yield',
]);

const GLOBALS = new Set([
  'AbortController',
  'AbortSignal',
  'AggregateError',
  'Array',
  'ArrayBuffer',
  'Atomics',
  'BigInt',
  'BigInt64Array',
  'BigUint64Array',
  'Blob',
  'Boolean',
  'Buffer',
  'DataView',
  'Date',
  'Error',
  'EvalError',
  'Event',
  'EventTarget',
  'FinalizationRegistry',
  'Float32Array',
  'Float64Array',
  'Function',
  'Infinity',
  'Int16Array',
  'Int32Array',
  'Int8Array',
  'Intl',
  'JSON',
  'Map',
  'Math',
  'NaN',
  'Number',
  'Object',
  'Promise',
  'Proxy',
  'RangeError',
  'ReferenceError',
  'Reflect',
  'RegExp',
  'Set',
  'SharedArrayBuffer',
  'String',
  'Symbol',
  'SyntaxError',
  'TextDecoder',
  'TextEncoder',
  'TypeError',
  'URIError',
  'URL',
  'URLSearchParams',
  'Uint16Array',
  'Uint32Array',
  'Uint8Array',
  'Uint8ClampedArray',
  'WeakMap',
  'WeakRef',
  'WeakSet',
  'WebAssembly',
  'clearImmediate',
  'clearInterval',
  'clearTimeout',
  'console',
  'decodeURI',
  'decodeURIComponent',
  'encodeURI',
  'encodeURIComponent',
  'escape',
  'eval',
  'fetch',
  'global',
  'globalThis',
  'isFinite',
  'isNaN',
  'parseFloat',
  'parseInt',
  'performance',
  'process',
  'queueMicrotask',
  'require',
  'setImmediate',
  'setInterval',
  'setTimeout',
  'structuredClone',
  'undefined',
  'unescape',
]);

const OPENING = new Set(['(', '[', '{']);
const CLOSING = new Set([')', ']', '}']);

const isWord = (token, value) => token !== undefined && token.type === 'word' && token.value === value;
const isPunct = (token, ...values) =>
  token !== undefined && token.type === 'punct' && values.includes(token.value);

/** Collects the names a declaration or a parameter list binds. */
function collectPatternBindings(tokens, start, bindings) {
  let depth = 0;
  let i = start;

  while (i < tokens.length) {
    const token = tokens[i];
    if (isPunct(token, ...OPENING)) {
      depth += 1;
    } else if (isPunct(token, ...CLOSING)) {
      depth -= 1;
      if (depth < 0) return i;
    } else if (isPunct(token, ';') && depth === 0) {
      return i;
    } else if (isPunct(token, '=')) {
      i = skipInitializer(tokens, i + 1, depth);
      continue;
    } else if (token.type === 'word') {
      if (depth === 0 && (isWord(token, 'of') || isWord(token, 'in'))) return i;
      const next = tokens[i + 1];
      const previous = tokens[i - 1];
      if (!KEYWORDS.has(token.value) && !isPunct(next, ':') && !isPunct(previous, '.')) {
        bindings.push(token);
      }
    }
    i += 1;
  }
  return i;
}

/** Skips the initializer of a declaration, which holds uses, not bindings. */
function skipInitializer(tokens, start, patternDepth) {
  let depth = 0;
  let i = start;
  while (i < tokens.length) {
    const token = tokens[i];
    if (isPunct(token, ...OPENING)) depth += 1;
    else if (isPunct(token, ...CLOSING)) {
      if (depth === 0) return i;
      depth -= 1;
    } else if (depth === 0 && isPunct(token, ',')) return i;
    else if (depth === 0 && patternDepth === 0 && isPunct(token, ';')) return i;
    i += 1;
  }
  return i;
}

function matchingBracket(tokens, start) {
  let depth = 0;
  for (let i = start; i < tokens.length; i += 1) {
    if (isPunct(tokens[i], ...OPENING)) depth += 1;
    else if (isPunct(tokens[i], ...CLOSING)) {
      depth -= 1;
      if (depth === 0) return i;
    }
  }
  return -1;
}

function collectImportBindings(tokens, start, bindings) {
  const words = [];
  let i = start;
  for (; i < tokens.length; i += 1) {
    if (isWord(tokens[i], 'from') || isPunct(tokens[i], ';')) break;
    if (tokens[i].type === 'word') words.push(tokens[i]);
  }
  for (const [k, word] of words.entries()) {
    if (word.value === 'import' || word.value === 'as') continue;
    if (isWord(words[k + 1], 'as')) continue;
    bindings.push(word);
  }
  return i;
}

/** The bindings and the identifier uses of a source file. */
function analyze(tokens) {
  const declarations = [];
  const otherBindings = [];
  const classBodyDepths = new Set();
  let braceDepth = 0;
  let pendingClassBody = false;

  for (let i = 0; i < tokens.length; i += 1) {
    const token = tokens[i];

    if (isPunct(token, '{')) {
      braceDepth += 1;
      if (pendingClassBody) {
        classBodyDepths.add(braceDepth);
        pendingClassBody = false;
      }
      continue;
    }
    if (isPunct(token, '}')) {
      classBodyDepths.delete(braceDepth);
      braceDepth -= 1;
      continue;
    }
    if (isPunct(token, '(')) {
      const end = matchingBracket(tokens, i);
      const before = tokens[i - 1];
      const after = tokens[end + 1];
      const isControl = ['if', 'while', 'for', 'switch'].some((word) => isWord(before, word));
      if (!isControl && (isWord(before, 'catch') || isPunct(after, '{', '=>'))) {
        collectPatternBindings(tokens, i + 1, otherBindings);
      }
      continue;
    }
    if (token.type !== 'word' || isPunct(tokens[i - 1], '.', '?.')) continue;

    if (token.value === 'import' && !isPunct(tokens[i + 1], '.', '(')) {
      i = collectImportBindings(tokens, i + 1, declarations);
    } else if (['const', 'let', 'var'].includes(token.value)) {
      collectPatternBindings(tokens, i + 1, declarations);
    } else if (token.value === 'function' || token.value === 'class') {
      if (token.value === 'class') pendingClassBody = true;
      const name = isPunct(tokens[i + 1], '*') ? tokens[i + 2] : tokens[i + 1];
      if (name !== undefined && name.type === 'word' && !KEYWORDS.has(name.value)) {
        declarations.push(name);
      }
    } else if (!KEYWORDS.has(token.value) && isPunct(tokens[i + 1], '=>')) {
      otherBindings.push(token);
    }
  }

  const uses = collectUses(tokens, new Set([...declarations, ...otherBindings]));
  return { declarations, otherBindings, uses };
}

/** Whether a name is a key of an object literal, a label, or the use of a label. */
function isLabel(tokens, i) {
  const previous = tokens[i - 1];
  if (isWord(previous, 'break') || isWord(previous, 'continue')) return true;
  if (!isPunct(tokens[i + 1], ':')) return false;
  return previous === undefined || isPunct(previous, '{', ',', ';', '}');
}

/** Whether a name defines a method of an object literal, rather than using it. */
function isMethodName(tokens, i) {
  if (!isPunct(tokens[i - 1], '{', ',') || !isPunct(tokens[i + 1], '(')) return false;
  const end = matchingBracket(tokens, i + 1);
  return end >= 0 && isPunct(tokens[end + 1], '{');
}

function collectUses(tokens, bindingTokens) {
  const uses = [];
  const classBodyDepths = new Set();
  let braceDepth = 0;
  let pendingClassBody = false;

  for (let i = 0; i < tokens.length; i += 1) {
    const token = tokens[i];
    if (isPunct(token, '{')) {
      braceDepth += 1;
      if (pendingClassBody) {
        classBodyDepths.add(braceDepth);
        pendingClassBody = false;
      }
      continue;
    }
    if (isPunct(token, '}')) {
      classBodyDepths.delete(braceDepth);
      braceDepth -= 1;
      continue;
    }
    if (isWord(token, 'class')) pendingClassBody = true;
    if (token.type !== 'word' || KEYWORDS.has(token.value)) continue;

    if (isPunct(tokens[i - 1], '.', '?.')) continue;
    if (isLabel(tokens, i)) continue;
    if (bindingTokens.has(token)) continue;
    if (classBodyDepths.has(braceDepth)) continue;
    if (isMethodName(tokens, i)) continue;

    uses.push(token);
  }
  return uses;
}

function exportedNames(tokens) {
  const exported = new Set();
  for (let i = 0; i < tokens.length; i += 1) {
    if (!isWord(tokens[i], 'export')) continue;
    const next = tokens[i + 1];
    if (next === undefined) continue;
    if (isPunct(next, '{')) {
      const end = matchingBracket(tokens, i + 1);
      for (let k = i + 2; k < end; k += 1) {
        if (tokens[k].type === 'word') exported.add(tokens[k].value);
      }
      continue;
    }
    for (let k = i + 1; k < tokens.length; k += 1) {
      if (tokens[k].type !== 'word') break;
      if (!KEYWORDS.has(tokens[k].value)) {
        exported.add(tokens[k].value);
        break;
      }
    }
  }
  return exported;
}

function checkFile(file) {
  const problems = [];
  const source = fs.readFileSync(file, 'utf8');

  let tokens;
  try {
    tokens = tokenize(source);
  } catch (error) {
    return [{ line: 0, message: `cannot read the file: ${error.message}` }];
  }

  const { declarations, otherBindings, uses } = analyze(tokens);
  const exported = exportedNames(tokens);
  const declaredNames = new Set([...declarations, ...otherBindings].map((token) => token.value));

  const usesByName = new Map();
  for (const use of uses) usesByName.set(use.value, (usesByName.get(use.value) ?? 0) + 1);

  const reported = new Set();
  for (const declaration of declarations) {
    if (exported.has(declaration.value)) continue;
    if ((usesByName.get(declaration.value) ?? 0) > 0) continue;
    if (reported.has(declaration.value)) continue;
    reported.add(declaration.value);
    problems.push({ line: declaration.line, message: `'${declaration.value}' is never used` });
  }

  for (const use of uses) {
    if (declaredNames.has(use.value) || GLOBALS.has(use.value)) continue;
    if (reported.has(`use:${use.value}`)) continue;
    reported.add(`use:${use.value}`);
    problems.push({ line: use.line, message: `'${use.value}' is not declared` });
  }

  return problems;
}

/** Lets Node parse the file, which reports syntax errors without running it. */
function checkSyntax(file) {
  const result = spawnSync(process.execPath, ['--check', file], { encoding: 'utf8' });
  if (result.status === 0) return [];
  const message = (result.stderr ?? '').split('\n').find((line) => /Error/u.test(line));
  return [{ line: 0, message: `syntax error: ${message ?? 'cannot parse the file'}` }];
}

const files = sourceFiles(['.js', '.mjs']);
let failed = false;

for (const file of files) {
  const problems = [...checkSyntax(file), ...checkFile(file)];
  for (const problem of problems) {
    failed = true;
    console.error(`${path.relative(ROOT, file)}:${problem.line}: ${problem.message}`);
  }
}

if (failed) {
  console.error('lint: found problems');
  process.exitCode = 1;
} else {
  console.log(`lint: ${files.length} files are clean`);
}

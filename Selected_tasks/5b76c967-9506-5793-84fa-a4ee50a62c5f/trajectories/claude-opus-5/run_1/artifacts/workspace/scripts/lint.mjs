// Lint gate: syntax errors, bindings that are never used and identifiers that nothing declares.
//
// The checks work on a token stream rather than a syntax tree, which is enough for the three
// rules and keeps the gate free of dependencies.

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';

import { relative, sourceFiles } from './sources.mjs';

const KEYWORDS = new Set([
  'await', 'break', 'case', 'catch', 'class', 'const', 'continue', 'debugger', 'default', 'delete',
  'do', 'else', 'enum', 'export', 'extends', 'false', 'finally', 'for', 'function', 'if', 'import',
  'in', 'instanceof', 'new', 'null', 'return', 'super', 'switch', 'this', 'throw', 'true', 'try',
  'typeof', 'var', 'void', 'while', 'with', 'yield', 'let', 'static', 'as', 'from', 'of', 'get',
  'set', 'async', 'arguments',
]);

const GLOBALS = new Set([
  'globalThis', 'undefined', 'NaN', 'Infinity', 'Object', 'Function', 'Boolean', 'Symbol', 'Error',
  'EvalError', 'RangeError', 'ReferenceError', 'SyntaxError', 'TypeError', 'URIError',
  'AggregateError', 'Number', 'BigInt', 'Math', 'Date', 'String', 'RegExp', 'Array', 'Int8Array',
  'Uint8Array', 'Uint8ClampedArray', 'Int16Array', 'Uint16Array', 'Int32Array', 'Uint32Array',
  'Float16Array', 'Float32Array', 'Float64Array', 'BigInt64Array', 'BigUint64Array', 'Map', 'Set',
  'WeakMap', 'WeakSet', 'WeakRef', 'FinalizationRegistry', 'ArrayBuffer', 'SharedArrayBuffer',
  'DataView', 'Atomics', 'JSON', 'Promise', 'Reflect', 'Proxy', 'Intl', 'eval', 'isFinite',
  'isNaN', 'parseFloat', 'parseInt', 'decodeURI', 'decodeURIComponent', 'encodeURI',
  'encodeURIComponent', 'escape', 'unescape',
  'process', 'console', 'Buffer', 'URL', 'URLSearchParams', 'TextEncoder', 'TextDecoder',
  'setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'setImmediate', 'clearImmediate',
  'queueMicrotask', 'structuredClone', 'fetch', 'Request', 'Response', 'Headers', 'FormData',
  'Blob', 'File', 'AbortController', 'AbortSignal', 'Event', 'EventTarget', 'MessageChannel',
  'MessagePort', 'MessageEvent', 'BroadcastChannel', 'performance', 'crypto', 'atob', 'btoa',
  'global', 'navigator', 'WebAssembly', 'ReadableStream', 'WritableStream', 'TransformStream',
  'CompressionStream', 'DecompressionStream', 'Worker', 'DOMException', 'require', 'module',
  'exports', '__dirname', '__filename',
]);

const PUNCTUATORS = [
  '>>>=', '...', '===', '!==', '**=', '<<=', '>>=', '>>>', '&&=', '||=', '??=',
  '=>', '==', '!=', '<=', '>=', '&&', '||', '??', '?.', '++', '--', '+=', '-=', '*=', '/=', '%=',
  '&=', '|=', '^=', '**', '<<', '>>',
  '{', '}', '(', ')', '[', ']', ';', ',', '<', '>', '+', '-', '*', '/', '%', '&', '|', '^', '!',
  '~', '?', ':', '=', '.', '#', '@',
];

function isIdentifierStart(character) {
  return /[A-Za-z_$]/.test(character) || character.codePointAt(0) > 0x7f;
}

function isIdentifierPart(character) {
  return /[A-Za-z0-9_$]/.test(character) || character.codePointAt(0) > 0x7f;
}

function regexAllowed(previous) {
  if (previous === null) {
    return true;
  }
  if (previous.type === 'identifier') {
    return KEYWORDS.has(previous.value) && previous.value !== 'this' && previous.value !== 'super';
  }
  if (previous.type === 'string' || previous.type === 'number' || previous.type === 'template') {
    return false;
  }
  return ![')', ']', '}', '++', '--'].includes(previous.value);
}

// A token stream without comments and without the text of literals.  Substitutions of template
// literals are tokenized like ordinary code.
function tokenize(source) {
  const tokens = [];
  const templateStack = [];
  const braceStack = [];
  let index = 0;
  let line = 1;

  const previous = () => (tokens.length === 0 ? null : tokens[tokens.length - 1]);
  const push = (type, value) => tokens.push({ type, value, line });

  const readString = (quote) => {
    index += 1;
    while (index < source.length && source[index] !== quote) {
      if (source[index] === '\\') {
        index += 1;
      }
      if (source[index] === '\n') {
        line += 1;
      }
      index += 1;
    }
    index += 1;
  };

  const readTemplate = () => {
    // Stops at the end of the literal or at a substitution.
    while (index < source.length) {
      const character = source[index];
      if (character === '\\') {
        index += 2;
        continue;
      }
      if (character === '`') {
        index += 1;
        return 'end';
      }
      if (character === '$' && source[index + 1] === '{') {
        index += 2;
        return 'substitution';
      }
      if (character === '\n') {
        line += 1;
      }
      index += 1;
    }
    return 'end';
  };

  while (index < source.length) {
    const character = source[index];

    if (character === '\n') {
      line += 1;
      index += 1;
      continue;
    }
    if (/\s/.test(character)) {
      index += 1;
      continue;
    }
    if (character === '/' && source[index + 1] === '/') {
      while (index < source.length && source[index] !== '\n') {
        index += 1;
      }
      continue;
    }
    if (character === '/' && source[index + 1] === '*') {
      index += 2;
      while (index < source.length && !(source[index] === '*' && source[index + 1] === '/')) {
        if (source[index] === '\n') {
          line += 1;
        }
        index += 1;
      }
      index += 2;
      continue;
    }
    if (character === '"' || character === "'") {
      readString(character);
      push('string', '');
      continue;
    }
    if (character === '`') {
      index += 1;
      const stop = readTemplate();
      push('template', '');
      if (stop === 'substitution') {
        templateStack.push(braceStack.length);
        braceStack.push('template');
      }
      continue;
    }
    if (character === '/' && regexAllowed(previous())) {
      index += 1;
      let inClass = false;
      while (index < source.length) {
        const current = source[index];
        if (current === '\\') {
          index += 2;
          continue;
        }
        if (current === '[') {
          inClass = true;
        } else if (current === ']') {
          inClass = false;
        } else if (current === '/' && !inClass) {
          index += 1;
          break;
        } else if (current === '\n') {
          break;
        }
        index += 1;
      }
      while (index < source.length && /[a-z]/.test(source[index])) {
        index += 1;
      }
      push('regex', '');
      continue;
    }
    if (/[0-9]/.test(character) || (character === '.' && /[0-9]/.test(source[index + 1] ?? ''))) {
      while (index < source.length && /[0-9a-zA-Z_.]/.test(source[index])) {
        index += 1;
      }
      push('number', '');
      continue;
    }
    if (isIdentifierStart(character)) {
      const start = index;
      while (index < source.length && isIdentifierPart(source[index])) {
        index += 1;
      }
      push('identifier', source.slice(start, index));
      continue;
    }

    const punctuator = PUNCTUATORS.find((candidate) => source.startsWith(candidate, index));
    if (punctuator === undefined) {
      index += 1;
      continue;
    }
    index += punctuator.length;
    if (punctuator === '{') {
      braceStack.push('other');
    } else if (punctuator === '}') {
      const context = braceStack.pop();
      if (context === 'template' && templateStack.length !== 0) {
        templateStack.pop();
        const stop = readTemplate();
        if (stop === 'substitution') {
          templateStack.push(braceStack.length);
          braceStack.push('template');
        }
        push('template', '');
        continue;
      }
    }
    push('punctuator', punctuator);
  }

  return tokens;
}

function isPunctuator(token, value) {
  return token !== undefined && token !== null && token.type === 'punctuator' && token.value === value;
}

function isIdentifier(token) {
  return token !== undefined && token !== null && token.type === 'identifier';
}

function matchingClose(tokens, open, openValue, closeValue) {
  let depth = 0;
  for (let i = open; i < tokens.length; i += 1) {
    if (isPunctuator(tokens[i], openValue)) {
      depth += 1;
    } else if (isPunctuator(tokens[i], closeValue)) {
      depth -= 1;
      if (depth === 0) {
        return i;
      }
    }
  }
  return tokens.length - 1;
}


const CONTROL_FLOW = ['if', 'while', 'for', 'switch', 'with'];

// The token indices that bind a parameter: of a function, of a method or of an arrow function.
function parameterBindings(tokens) {
  const bindings = new Set();

  const collect = (start, end) => {
    for (let i = start + 1; i < end; i += 1) {
      const token = tokens[i];
      if (!isIdentifier(token) || KEYWORDS.has(token.value)) {
        continue;
      }
      if (isPunctuator(tokens[i + 1], ':')) {
        continue; // The key of a destructuring pattern.
      }
      const before = tokens[i - 1];
      if (isPunctuator(before, '(') || isPunctuator(before, ',') || isPunctuator(before, '{') ||
        isPunctuator(before, '[') || isPunctuator(before, '...') || isPunctuator(before, ':')) {
        bindings.add(i);
      }
    }
  };

  tokens.forEach((token, i) => {
    if (isPunctuator(token, '=>')) {
      if (isIdentifier(tokens[i - 1])) {
        bindings.add(i - 1);
      }
      return;
    }
    if (!isPunctuator(token, '(')) {
      return;
    }
    const close = matchingClose(tokens, i, '(', ')');
    const before = tokens[i - 1];
    const after = tokens[close + 1];
    const named = isIdentifier(before) && !CONTROL_FLOW.includes(before.value);
    if (isPunctuator(after, '=>') || (isPunctuator(after, '{') && named)) {
      collect(i, close);
    }
  });

  return bindings;
}

// The names bound by a declaration, with the token index where they are bound.
function declarations(tokens) {
  const bound = [];
  const exported = new Set();
  const declarationTokens = new Set();

  const bind = (index, kind) => {
    bound.push({ name: tokens[index].value, kind, index, line: tokens[index].line });
    declarationTokens.add(index);
  };

  const bindPattern = (start, kind) => {
    // A binding target: a name, or a destructuring pattern.
    if (isIdentifier(tokens[start])) {
      bind(start, kind);
      return start + 1;
    }
    const openValue = isPunctuator(tokens[start], '{') ? '{' : '[';
    const closeValue = openValue === '{' ? '}' : ']';
    const end = matchingClose(tokens, start, openValue, closeValue);
    let depth = 0;
    for (let i = start; i <= end; i += 1) {
      const token = tokens[i];
      if (isPunctuator(token, '{') || isPunctuator(token, '[')) {
        depth += 1;
        continue;
      }
      if (isPunctuator(token, '}') || isPunctuator(token, ']')) {
        depth -= 1;
        continue;
      }
      if (!isIdentifier(token) || depth === 0) {
        continue;
      }
      const after = tokens[i + 1];
      const before = tokens[i - 1];
      if (isPunctuator(after, ':')) {
        continue; // The key of a renamed property.
      }
      if (isPunctuator(before, '{') || isPunctuator(before, '[') || isPunctuator(before, ',') ||
        isPunctuator(before, ':') || isPunctuator(before, '...')) {
        bind(i, kind);
      }
    }
    return end + 1;
  };

  for (let i = 0; i < tokens.length; i += 1) {
    const token = tokens[i];
    if (!isIdentifier(token)) {
      continue;
    }

    if (token.value === 'import' && !isPunctuator(tokens[i + 1], '(') && !isPunctuator(tokens[i + 1], '.')) {
      let j = i + 1;
      while (j < tokens.length && !isPunctuator(tokens[j], ';') && tokens[j].type !== 'string') {
        const current = tokens[j];
        if (isIdentifier(current) && current.value === 'from') {
          break;
        }
        if (isIdentifier(current) && !KEYWORDS.has(current.value)) {
          declarationTokens.add(j); // Imported names never count as uses.
          if (isIdentifier(tokens[j + 1]) && tokens[j + 1].value === 'as') {
            j += 2;
            continue;
          }
          bind(j, 'import');
        }
        j += 1;
      }
      i = j;
      continue;
    }

    if (token.value === 'export') {
      const next = tokens[i + 1];
      if (isPunctuator(next, '{')) {
        const end = matchingClose(tokens, i + 1, '{', '}');
        for (let j = i + 2; j < end; j += 1) {
          if (isIdentifier(tokens[j]) && !KEYWORDS.has(tokens[j].value)) {
            exported.add(tokens[j].value);
            declarationTokens.add(j); // Exported names are mentioned, not used.
          }
        }
        i = end;
        continue;
      }
      if (isIdentifier(next) && next.value === 'default') {
        continue;
      }
      if (isIdentifier(next) && ['const', 'let', 'var', 'function', 'class', 'async'].includes(next.value)) {
        let j = i + 2;
        if (next.value === 'async' || next.value === 'function') {
          while (j < tokens.length && !isIdentifier(tokens[j])) {
            j += 1;
          }
        }
        if (isIdentifier(tokens[j])) {
          exported.add(tokens[j].value);
        } else if (isPunctuator(tokens[j], '{') || isPunctuator(tokens[j], '[')) {
          const end = matchingClose(tokens, j, isPunctuator(tokens[j], '{') ? '{' : '[',
            isPunctuator(tokens[j], '{') ? '}' : ']');
          for (let k = j; k <= end; k += 1) {
            if (isIdentifier(tokens[k])) {
              exported.add(tokens[k].value);
            }
          }
        }
      }
      continue;
    }

    if (['const', 'let', 'var'].includes(token.value)) {
      let j = i + 1;
      for (;;) {
        if (j >= tokens.length || !(isIdentifier(tokens[j]) || isPunctuator(tokens[j], '{') ||
          isPunctuator(tokens[j], '['))) {
          break;
        }
        j = bindPattern(j, token.value);
        // Skip the initializer, up to the next declarator or the end of the statement.
        let depth = 0;
        while (j < tokens.length) {
          const current = tokens[j];
          if (isPunctuator(current, '(') || isPunctuator(current, '[') || isPunctuator(current, '{')) {
            depth += 1;
          } else if (isPunctuator(current, ')') || isPunctuator(current, ']') || isPunctuator(current, '}')) {
            if (depth === 0) {
              break;
            }
            depth -= 1;
          } else if (depth === 0 && (isPunctuator(current, ';') || isPunctuator(current, ','))) {
            break;
          }
          j += 1;
        }
        if (isPunctuator(tokens[j], ',')) {
          j += 1;
          continue;
        }
        break;
      }
      continue; // Keep scanning the initializers: they may hold declarations of their own.
    }

    if (token.value === 'function' || token.value === 'class') {
      const next = tokens[i + 1];
      if (isIdentifier(next) && !KEYWORDS.has(next.value)) {
        bind(i + 1, token.value);
      }
    }
  }

  return { bound, exported, declarationTokens };
}

// The identifiers that are read, with the ones that only name something left out.
function usages(tokens, parameters, declarationTokens) {
  const found = [];
  let parenDepth = 0;
  let bracketDepth = 0;
  const braceStack = [];
  let expectClassBody = false;

  for (let i = 0; i < tokens.length; i += 1) {
    const token = tokens[i];
    if (token.type === 'punctuator') {
      if (token.value === '(') {
        parenDepth += 1;
      } else if (token.value === ')') {
        parenDepth -= 1;
      } else if (token.value === '[') {
        bracketDepth += 1;
      } else if (token.value === ']') {
        bracketDepth -= 1;
      } else if (token.value === '{') {
        braceStack.push(expectClassBody ? { kind: 'class', parenDepth, bracketDepth } : { kind: 'other' });
        expectClassBody = false;
      } else if (token.value === '}') {
        braceStack.pop();
      }
      continue;
    }
    if (!isIdentifier(token)) {
      continue;
    }
    if (token.value === 'class') {
      expectClassBody = true;
      continue;
    }

    const context = braceStack[braceStack.length - 1];
    const inClassBody = context !== undefined && context.kind === 'class' &&
      context.parenDepth === parenDepth && context.bracketDepth === bracketDepth;

    if (KEYWORDS.has(token.value)) {
      continue;
    }
    if (declarationTokens.has(i) || parameters.has(i)) {
      continue;
    }
    if (isPunctuator(tokens[i - 1], '.') || isPunctuator(tokens[i - 1], '?.') ||
      isPunctuator(tokens[i - 1], '#')) {
      continue; // A property.
    }
    if (inClassBody) {
      continue; // The name of a member.
    }
    if (isPunctuator(tokens[i + 1], ':')) {
      const before = tokens[i - 1];
      const isKey = isPunctuator(before, '{') || isPunctuator(before, ',');
      const isLabel = before === undefined || isPunctuator(before, ';') || isPunctuator(before, '}') ||
        isPunctuator(before, '{');
      if (isKey || isLabel) {
        continue; // The key of an object literal, or a label.
      }
    }
    if (isIdentifier(tokens[i - 1]) && ['break', 'continue'].includes(tokens[i - 1].value)) {
      continue; // The target of a jump.
    }
    if (isPunctuator(tokens[i + 1], '(') && isPunctuator(tokens[i - 1], ',')) {
      // A method of an object literal keeps its name to itself.
      const next = matchingClose(tokens, i + 1, '(', ')');
      if (isPunctuator(tokens[next + 1], '{')) {
        continue;
      }
    }

    found.push({ name: token.value, line: token.line, index: i });
  }

  return found;
}

function checkFile(file) {
  const problems = [];

  try {
    execFileSync(process.execPath, ['--check', file], { stdio: 'pipe' });
  } catch (error) {
    const message = error.stderr === undefined ? String(error.message) : error.stderr.toString();
    problems.push({ line: null, message: `syntax error: ${message.trim().split('\n')[0]}` });
    return problems;
  }

  const tokens = tokenize(fs.readFileSync(file, 'utf8'));
  const parameters = parameterBindings(tokens);
  const { bound, exported, declarationTokens } = declarations(tokens);
  const found = usages(tokens, parameters, declarationTokens);

  const used = new Set(found.map((usage) => usage.name));
  const declared = new Set(bound.map((binding) => binding.name));
  for (const index of parameters) {
    declared.add(tokens[index].value);
  }

  for (const binding of bound) {
    if (!used.has(binding.name) && !exported.has(binding.name)) {
      problems.push({ line: binding.line, message: `'${binding.name}' is declared but never used` });
    }
  }

  const reported = new Set();
  for (const usage of found) {
    if (declared.has(usage.name) || GLOBALS.has(usage.name) || reported.has(usage.name)) {
      continue;
    }
    reported.add(usage.name);
    problems.push({ line: usage.line, message: `'${usage.name}' is not declared` });
  }

  return problems;
}

const files = sourceFiles(['.js', '.mjs']);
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

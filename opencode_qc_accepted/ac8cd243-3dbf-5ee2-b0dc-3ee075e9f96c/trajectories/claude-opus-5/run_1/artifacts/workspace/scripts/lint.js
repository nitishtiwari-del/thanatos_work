#!/usr/bin/env node
/**
 * The lint step of this package, in place of the `cargo clippy` step of the
 * crate it comes from.
 *
 * Every JavaScript file under `src/`, `test/`, `examples/` and `scripts/` is
 * checked for syntax errors, for declarations that are never used and for names
 * that are neither declared in the file nor a global of Node.js.
 */

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const DIRECTORIES = ['src', 'test', 'examples', 'scripts'];

const KEYWORDS = new Set([
  'await', 'break', 'case', 'catch', 'class', 'const', 'continue', 'debugger', 'default',
  'delete', 'do', 'else', 'enum', 'export', 'extends', 'false', 'finally', 'for', 'function',
  'if', 'import', 'in', 'instanceof', 'let', 'new', 'null', 'of', 'return', 'static', 'super',
  'switch', 'this', 'throw', 'true', 'try', 'typeof', 'undefined', 'var', 'void', 'while',
  'with', 'yield', 'as', 'from', 'get', 'set', 'async',
]);

const GLOBALS = new Set([...Object.getOwnPropertyNames(globalThis), 'globalThis', 'arguments']);

function javascriptFiles() {
  const files = [];
  for (const directory of DIRECTORIES) {
    const full = path.join(ROOT, directory);
    if (!fs.existsSync(full)) {
      continue;
    }
    for (const entry of fs.readdirSync(full, { recursive: true, withFileTypes: true })) {
      if (entry.isFile() && entry.name.endsWith('.js')) {
        files.push(path.join(entry.parentPath ?? entry.path, entry.name));
      }
    }
  }
  return files.sort();
}

const PUNCTUATION = [
  '>>>=', '...', '===', '!==', '**=', '<<=', '>>=', '>>>', '&&=', '||=', '??=',
  '=>', '==', '!=', '<=', '>=', '&&', '||', '??', '?.', '++', '--', '+=', '-=', '*=', '/=',
  '%=', '&=', '|=', '^=', '**', '<<', '>>',
  '{', '}', '(', ')', '[', ']', ';', ',', '<', '>', '+', '-', '*', '/', '%', '&', '|', '^',
  '!', '~', '?', ':', '=', '.', '#', '@', '`',
];

const REGEX_ALLOWED_BEFORE = new Set([
  '(', ',', '=', ':', '[', '!', '&', '|', '?', '{', '}', ';', '+', '-', '*', '/', '%', '<',
  '>', '===', '!==', '==', '!=', '=>', '&&', '||', '??', 'return', 'typeof', 'instanceof',
  'in', 'of', 'new', 'case', 'do', 'else', 'yield', 'await', 'void', 'delete',
]);

/** Split a source file into the tokens the checks below work on. */
function tokenize(source) {
  const tokens = [];
  // A file may start with a shebang line, which is not JavaScript.
  let index = source.startsWith('#!') ? source.indexOf('\n') + 1 : 0;
  const previousToken = () => tokens[tokens.length - 1];

  while (index < source.length) {
    const char = source[index];
    if (char === ' ' || char === '\t' || char === '\n' || char === '\r') {
      index += 1;
      continue;
    }
    if (char === '/' && source[index + 1] === '/') {
      while (index < source.length && source[index] !== '\n') {
        index += 1;
      }
      continue;
    }
    if (char === '/' && source[index + 1] === '*') {
      const end = source.indexOf('*/', index + 2);
      index = end === -1 ? source.length : end + 2;
      continue;
    }
    if (char === '"' || char === "'") {
      index = skipString(source, index, char);
      tokens.push({ type: 'string', value: '' });
      continue;
    }
    if (char === '`') {
      index = skipTemplate(source, index, tokens);
      continue;
    }
    if (char === '/') {
      const previous = previousToken();
      const allowed =
        previous === undefined ||
        (previous.type === 'punctuation' && REGEX_ALLOWED_BEFORE.has(previous.value)) ||
        (previous.type === 'name' && REGEX_ALLOWED_BEFORE.has(previous.value));
      if (allowed) {
        index = skipRegex(source, index);
        tokens.push({ type: 'regex', value: '' });
        continue;
      }
    }
    if (/[0-9]/.test(char) || (char === '.' && /[0-9]/.test(source[index + 1] ?? ''))) {
      const match = /^(?:0[xXbBoO][0-9a-fA-F_]+|[0-9][0-9_]*(?:\.[0-9_]*)?(?:[eE][+-]?[0-9]+)?|\.[0-9_]+(?:[eE][+-]?[0-9]+)?)n?/.exec(
        source.slice(index),
      );
      index += match[0].length;
      tokens.push({ type: 'number', value: match[0] });
      continue;
    }
    const nameMatch = /^[\p{ID_Start}_$][\p{ID_Continue}$]*/u.exec(source.slice(index));
    if (nameMatch !== null) {
      index += nameMatch[0].length;
      tokens.push({ type: 'name', value: nameMatch[0], at: index - nameMatch[0].length });
      continue;
    }
    const punctuation = PUNCTUATION.find((text) => source.startsWith(text, index));
    if (punctuation !== undefined) {
      index += punctuation.length;
      tokens.push({ type: 'punctuation', value: punctuation });
      continue;
    }
    index += 1;
  }
  return tokens;
}

function skipString(source, start, quote) {
  let index = start + 1;
  while (index < source.length) {
    if (source[index] === '\\') {
      index += 2;
      continue;
    }
    if (source[index] === quote) {
      return index + 1;
    }
    index += 1;
  }
  return index;
}

function skipTemplate(source, start, tokens) {
  let index = start + 1;
  while (index < source.length) {
    if (source[index] === '\\') {
      index += 2;
      continue;
    }
    if (source[index] === '`') {
      tokens.push({ type: 'string', value: '' });
      return index + 1;
    }
    if (source[index] === '$' && source[index + 1] === '{') {
      let depth = 1;
      let end = index + 2;
      while (end < source.length && depth > 0) {
        if (source[end] === '{') {
          depth += 1;
        } else if (source[end] === '}') {
          depth -= 1;
          if (depth === 0) {
            break;
          }
        } else if (source[end] === '"' || source[end] === "'") {
          end = skipString(source, end, source[end]) - 1;
        } else if (source[end] === '`') {
          end = skipTemplate(source, end, tokens) - 1;
        }
        end += 1;
      }
      const inner = source.slice(index + 2, end);
      for (const token of tokenize(inner)) {
        tokens.push(token);
      }
      index = end + 1;
      continue;
    }
    index += 1;
  }
  tokens.push({ type: 'string', value: '' });
  return index;
}

function skipRegex(source, start) {
  let index = start + 1;
  let inClass = false;
  while (index < source.length) {
    const char = source[index];
    if (char === '\\') {
      index += 2;
      continue;
    }
    if (char === '[') {
      inClass = true;
    } else if (char === ']') {
      inClass = false;
    } else if (char === '/' && !inClass) {
      index += 1;
      while (index < source.length && /[a-z]/.test(source[index])) {
        index += 1;
      }
      return index;
    } else if (char === '\n') {
      return index;
    }
    index += 1;
  }
  return index;
}

function isName(token) {
  return token !== undefined && token.type === 'name';
}

function isPunctuation(token, value) {
  return token !== undefined && token.type === 'punctuation' && token.value === value;
}

function matchingBracket(tokens, start) {
  const opening = tokens[start].value;
  const closing = { '(': ')', '[': ']', '{': '}' }[opening];
  let depth = 0;
  for (let index = start; index < tokens.length; index += 1) {
    const token = tokens[index];
    if (token.type !== 'punctuation') {
      continue;
    }
    if (token.value === opening) {
      depth += 1;
    } else if (token.value === closing) {
      depth -= 1;
      if (depth === 0) {
        return index;
      }
    }
  }
  return tokens.length - 1;
}

/**
 * Walk a file once and sort every name into a declaration, a use or neither.
 *
 * The walk keeps track of bracket depth, of class bodies and of the binding
 * lists of `const`, `let` and `var`, which is enough to tell the three apart in
 * the JavaScript this package is written in.
 */
function walk(tokens) {
  const declarations = new Map();
  const uses = new Map();
  const bindings = [];
  const classBodies = [];
  let depth = 0;
  let braceDepth = 0;

  const declare = (token, options = {}) => {
    if (!isName(token)) {
      return;
    }
    const existing = declarations.get(token.value);
    if (existing === undefined) {
      declarations.set(token.value, {
        exported: options.exported === true,
        reportable: options.reportable !== false,
      });
    } else if (options.exported) {
      existing.exported = true;
    }
  };

  const use = (token) => {
    uses.set(token.value, (uses.get(token.value) ?? 0) + 1);
  };

  const declareParameters = (open, close) => {
    for (let index = open + 1; index < close; index += 1) {
      const token = tokens[index];
      if (!isName(token) || KEYWORDS.has(token.value)) {
        continue;
      }
      if (isPunctuation(tokens[index - 1], '.') || isPunctuation(tokens[index + 1], ':')) {
        continue;
      }
      if (isPunctuation(tokens[index - 1], '=')) {
        continue;
      }
      declare(token, { reportable: false, exported: true });
    }
  };

  const binding = () => (bindings.length === 0 ? undefined : bindings[bindings.length - 1]);

  for (let index = 0; index < tokens.length; index += 1) {
    const token = tokens[index];
    const previous = tokens[index - 1];
    const next = tokens[index + 1];

    if (token.type === 'punctuation') {
      if ('([{'.includes(token.value)) {
        if (token.value === '(') {
          const close = matchingBracket(tokens, index);
          if (isPunctuation(tokens[close + 1], '=>')) {
            declareParameters(index, close);
          }
        }
        depth += 1;
        if (token.value === '{') {
          braceDepth += 1;
        }
      } else if (')]}'.includes(token.value)) {
        if (token.value === '}') {
          if (classBodies[classBodies.length - 1] === braceDepth) {
            classBodies.pop();
          }
          braceDepth -= 1;
        }
        depth -= 1;
        if (binding() !== undefined && depth < binding().depth) {
          bindings.pop();
        }
      } else if (token.value === ';') {
        if (binding() !== undefined && depth === binding().depth) {
          bindings.pop();
        }
      } else if (token.value === '=') {
        if (binding() !== undefined && depth === binding().depth) {
          binding().naming = false;
        }
      } else if (token.value === ',') {
        if (binding() !== undefined && depth === binding().depth) {
          binding().naming = true;
        }
      }
      continue;
    }

    if (token.type !== 'name') {
      continue;
    }

    if (KEYWORDS.has(token.value)) {
      if (
        (token.value === 'of' || token.value === 'in') &&
        binding() !== undefined &&
        depth === binding().depth
      ) {
        binding().naming = false;
      }
      if (token.value === 'import' && isPunctuation(next, '(')) {
        continue;
      }
      if (token.value === 'import' && !isPunctuation(next, '.')) {
        let cursor = index + 1;
        while (cursor < tokens.length && tokens[cursor].type !== 'string') {
          const inner = tokens[cursor];
          if (isName(inner) && inner.value !== 'from' && inner.value !== 'as') {
            if (!isName(tokens[cursor + 1]) || tokens[cursor + 1].value !== 'as') {
              declare(inner);
            }
          }
          cursor += 1;
        }
        index = cursor;
        continue;
      }
      if (token.value === 'export' && isPunctuation(next, '{')) {
        const close = matchingBracket(tokens, index + 1);
        const after = tokens[close + 1];
        const reExport = isName(after) && after.value === 'from';
        if (!reExport) {
          for (let cursor = index + 2; cursor < close; cursor += 1) {
            const inner = tokens[cursor];
            if (isName(inner) && inner.value !== 'as') {
              if (!isName(tokens[cursor - 1]) || tokens[cursor - 1].value !== 'as') {
                use(inner);
              }
            }
          }
        }
        index = reExport ? close + 2 : close;
        continue;
      }
      if (token.value === 'function' || token.value === 'class') {
        const exported =
          (isName(previous) && previous.value === 'export') ||
          (isName(tokens[index - 2]) && tokens[index - 2].value === 'export');
        if (isName(next) && !KEYWORDS.has(next.value)) {
          declare(next, { exported });
          index += 1;
        }
        if (token.value === 'function') {
          const open = isPunctuation(tokens[index + 1], '(') ? index + 1 : undefined;
          if (open !== undefined) {
            declareParameters(open, matchingBracket(tokens, open));
          }
        }
        if (token.value === 'class') {
          classBodies.push(braceDepth + 1);
        }
        continue;
      }
      if (token.value === 'const' || token.value === 'let' || token.value === 'var') {
        const exported = isName(previous) && previous.value === 'export';
        bindings.push({ depth, naming: true, exported });
        continue;
      }
      if (token.value === 'catch' && isPunctuation(next, '(')) {
        declareParameters(index + 1, matchingBracket(tokens, index + 1));
        continue;
      }
      continue;
    }

    if (isPunctuation(previous, '.') || isPunctuation(previous, '?.') || isPunctuation(previous, '#')) {
      continue;
    }

    if (isPunctuation(next, '(')) {
      const close = matchingBracket(tokens, index + 1);
      const inClassBody = classBodies[classBodies.length - 1] === braceDepth;
      const definition =
        isPunctuation(tokens[close + 1], '{') &&
        (inClassBody ||
          isPunctuation(previous, '{') ||
          isPunctuation(previous, ',') ||
          isPunctuation(previous, '}') ||
          isPunctuation(previous, ';'));
      if (definition) {
        declareParameters(index + 1, close);
        continue;
      }
    }

    if (isPunctuation(next, '=>')) {
      declare(token, { reportable: false, exported: true });
      continue;
    }

    if (binding() !== undefined && binding().naming) {
      if (isPunctuation(next, ':') && depth > binding().depth) {
        // The key of a destructuring pattern.
        continue;
      }
      declare(token, { exported: binding().exported });
      continue;
    }

    if (
      isPunctuation(next, ':') &&
      (isPunctuation(previous, '{') || isPunctuation(previous, ','))
    ) {
      // A property name in an object literal.
      continue;
    }

    if (
      classBodies[classBodies.length - 1] === braceDepth &&
      (isPunctuation(next, '=') || isPunctuation(next, ';'))
    ) {
      // A class field.
      continue;
    }

    use(token);
  }

  return { declarations, uses };
}

function checkSyntax(file) {
  try {
    execFileSync(process.execPath, ['--check', file], { stdio: 'pipe' });
    return undefined;
  } catch (error) {
    const text = error.stderr?.toString() ?? error.message;
    return text.trim().split('\n').slice(0, 3).join(' ');
  }
}

function checkFile(file) {
  const problems = [];
  const syntax = checkSyntax(file);
  if (syntax !== undefined) {
    problems.push(`syntax error: ${syntax}`);
    return problems;
  }
  const source = fs.readFileSync(file, 'utf8');
  const { declarations, uses } = walk(tokenize(source));

  for (const [name, declaration] of declarations) {
    if (!declaration.reportable || declaration.exported) {
      continue;
    }
    if ((uses.get(name) ?? 0) === 0) {
      problems.push(`\`${name}\` is declared but never used`);
    }
  }
  for (const name of uses.keys()) {
    if (declarations.has(name) || GLOBALS.has(name) || KEYWORDS.has(name)) {
      continue;
    }
    problems.push(`\`${name}\` is not declared in this file and is not a global`);
  }
  return problems;
}

let failed = false;
for (const file of javascriptFiles()) {
  const problems = checkFile(file);
  for (const problem of problems) {
    failed = true;
    process.stdout.write(`${path.relative(ROOT, file)}: ${problem}\n`);
  }
}

if (failed) {
  process.stdout.write('lint found problems\n');
  process.exit(1);
}
process.stdout.write('lint found no problems\n');

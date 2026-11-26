// The lint gate: checks every `.js` and `.mjs` file under `bin/`, `src/`,
// `test/` and `scripts/` for syntax errors, unused bindings and identifiers
// that are never declared (and are not Node.js globals).
//
// The file is read as real JavaScript: comments, strings, template literals
// (with nested `${}` substitutions) and regular expressions are tokenised,
// not pattern-matched.

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const LINT_DIRS = ['bin', 'src', 'test', 'scripts'];

// ---------------------------------------------------------------------------
// Lexer
// ---------------------------------------------------------------------------

const PUNCTUATION = [
  '...', '===', '!==', '**=', '<<=', '>>=', '>>>=', '&&=', '||=', '??=', '=>',
  '==', '!=', '<=', '>=', '&&', '||', '??', '?.', '++', '--', '+=', '-=', '*=',
  '/=', '%=', '&=', '|=', '^=', '**', '<<', '>>', '>>>', '{', '}', '(', ')',
  '[', ']', ';', ',', '<', '>', '+', '-', '*', '/', '%', '&', '|', '^', '!',
  '~', '?', ':', '=', '.',
];

// The identifiers that are Node.js (or JavaScript) globals; using them
// without a declaration is not a fault.
const GLOBALS = new Set([
  'globalThis', 'global', 'process', 'console', 'Buffer', 'require', 'module',
  'exports', '__dirname', '__filename', 'arguments', 'undefined', 'NaN',
  'Infinity', 'setTimeout', 'clearTimeout', 'setInterval', 'clearInterval',
  'setImmediate', 'clearImmediate', 'queueMicrotask', 'structuredClone',
  'fetch', 'performance', 'navigator', 'crypto', 'atob', 'btoa', 'AbortController',
  'AbortSignal', 'Blob', 'ByteLengthQueuingStrategy', 'CountQueuingStrategy',
  'Crypto', 'CryptoKey', 'DOMException', 'Event', 'EventTarget', 'File',
  'FormData', 'Headers', 'InputStream', 'MessageChannel', 'MessageEvent',
  'MessagePort', 'ReadableStream', 'Request', 'Response', 'TextDecoder',
  'TextEncoder', 'TransformStream', 'URL', 'URLSearchParams', 'WebAssembly',
  'WritableStream', 'Intl', 'AggregateError', 'Array', 'ArrayBuffer',
  'Atomics', 'BigInt', 'BigInt64Array', 'BigUint64Array', 'Boolean', 'DataView',
  'Date', 'Error', 'EvalError', 'FinalizationRegistry', 'Float16Array',
  'Float32Array', 'Float64Array', 'Function', 'Int8Array', 'Int16Array',
  'Int32Array', 'Iterator', 'Map', 'Math', 'Number', 'Object', 'Promise',
  'Proxy', 'RangeError', 'ReferenceError', 'Reflect', 'RegExp', 'Set',
  'SharedArrayBuffer', 'String', 'Symbol', 'SyntaxError', 'TypeError',
  'URIError', 'Uint8Array', 'Uint8ClampedArray', 'Uint16Array', 'Uint32Array',
  'Uint8Array', 'WeakMap', 'WeakRef', 'WeakSet', 'JSON', 'decodeURI',
  'decodeURIComponent', 'encodeURI', 'encodeURIComponent', 'escape', 'isFinite',
  'isNaN', 'parseFloat', 'parseInt', 'unescape', 'eval', 'WeakSet',
]);

const KEYWORDS = new Set([
  'await', 'break', 'case', 'catch', 'class', 'const', 'continue', 'debugger',
  'default', 'delete', 'do', 'else', 'enum', 'export', 'extends', 'false',
  'finally', 'for', 'from', 'function', 'get', 'if', 'implements', 'import',
  'in', 'instanceof', 'interface', 'let', 'new', 'null', 'of', 'package',
  'private', 'protected', 'public', 'return', 'set', 'static', 'super', 'switch',
  'this', 'throw', 'true', 'try', 'typeof', 'var', 'void', 'while', 'with',
  'yield', 'as', 'async', 'of', 'from', 'asserts', 'keyof', 'readonly',
]);

function isIdentStart(ch) {
  return /[A-Za-z_$]/.test(ch) || ch.codePointAt(0) > 127;
}

function isIdentPart(ch) {
  return /[A-Za-z0-9_$]/.test(ch) || ch.codePointAt(0) > 127;
}

// Tokenise `source`, skipping comments, strings, template literal text and
// regular expressions. Returns an array of `{ type, value, index }` tokens.
export function lex(source) {
  const tokens = [];
  let i = 0;
  const n = source.length;

  // Whether a `/` at the current position starts a regular expression.
  const regexAllowed = () => {
    const prev = tokens.length > 0 ? tokens[tokens.length - 1] : null;
    if (prev === null) {
      return true;
    }
    if (prev.type === 'number' || prev.type === 'string' || prev.type === 'template' ||
      prev.type === 'regex') {
      return false;
    }
    if (prev.type === 'identifier') {
      // `foo /` divides, except after keywords like `return`, `typeof`, ...
      return KEYWORDS.has(prev.value) && !['this', 'super', 'true', 'false', 'null', 'undefined']
        .includes(prev.value);
    }
    if (prev.value === ')') {
      // `(a + b) / c` divides; `if (x) /re/` is a regex (rare) - accept the
      // division reading, which is the common one.
      return false;
    }
    if (prev.value === ']') {
      return false;
    }
    if (prev.value === '++' || prev.value === '--') {
      return false;
    }
    return true;
  };

  while (i < n) {
    const ch = source[i];

    // Whitespace.
    if (/\s/.test(ch)) {
      i += 1;
      continue;
    }

    // Comments.
    if (ch === '/' && source[i + 1] === '/') {
      while (i < n && source[i] !== '\n') {
        i += 1;
      }
      continue;
    }
    if (ch === '/' && source[i + 1] === '*') {
      i += 2;
      while (i < n && !(source[i] === '*' && source[i + 1] === '/')) {
        i += 1;
      }
      i += 2;
      continue;
    }

    // Hashbang.
    if (ch === '#' && i === 0 && source[1] === '!') {
      while (i < n && source[i] !== '\n') {
        i += 1;
      }
      continue;
    }

    // Private names: `#field`.
    if (ch === '#' && isIdentStart(source[i + 1] ?? '')) {
      i += 1;
      continue;
    }

    // Strings.
    if (ch === '"' || ch === "'") {
      const quote = ch;
      i += 1;
      while (i < n) {
        if (source[i] === '\\') {
          i += 2;
          continue;
        }
        if (source[i] === quote) {
          i += 1;
          break;
        }
        i += 1;
      }
      tokens.push({ type: 'string', value: '', index: 0 });
      continue;
    }

    // Template literals (with nested `${}` code, itself possibly nested
    // templates).
    if (ch === '`') {
      i = lexTemplate(source, i, tokens);
      continue;
    }

    // Numbers: decimal, hex, octal, binary, with separators and BigInt `n`.
    if (/[0-9]/.test(ch) || (ch === '.' && /[0-9]/.test(source[i + 1] ?? ''))) {
      if (ch === '0' && /[xXoObB]/.test(source[i + 1] ?? '')) {
        i += 2;
        while (i < n && /[0-9a-fA-F_]/.test(source[i])) {
          i += 1;
        }
      } else {
        i += 1;
        while (i < n && /[0-9_]/.test(source[i])) {
          i += 1;
        }
        if (i < n && source[i] === '.') {
          i += 1;
          while (i < n && /[0-9_]/.test(source[i])) {
            i += 1;
          }
        }
        if (i < n && /[eE]/.test(source[i])) {
          i += 1;
          if (i < n && /[+-]/.test(source[i])) {
            i += 1;
          }
          while (i < n && /[0-9]/.test(source[i])) {
            i += 1;
          }
        }
      }
      if (i < n && source[i] === 'n') {
        i += 1;
      }
      tokens.push({ type: 'number', value: '', index: 0 });
      continue;
    }

    // Identifiers and keywords.
    if (isIdentStart(ch)) {
      let start = i;
      while (i < n && isIdentPart(source[i])) {
        i += 1;
      }
      tokens.push({ type: 'identifier', value: source.slice(start, i), index: start });
      continue;
    }

    // Regular expressions.
    if (ch === '/' && regexAllowed()) {
      i += 1;
      let inClass = false;
      while (i < n) {
        const c = source[i];
        if (c === '\\') {
          i += 2;
          continue;
        }
        if (c === '[') {
          inClass = true;
        } else if (c === ']') {
          inClass = false;
        } else if (c === '/' && !inClass) {
          i += 1;
          break;
        } else if (c === '\n') {
          // Not a regex after all (an unterminated one is a syntax error);
          // treat it as division and let the syntax check report it.
          break;
        }
        i += 1;
      }
      // Flags.
      while (i < n && isIdentPart(source[i])) {
        i += 1;
      }
      tokens.push({ type: 'regex', value: '', index: 0 });
      continue;
    }

    // Punctuation.
    let matched = null;
    for (const p of PUNCTUATION) {
      if (source.startsWith(p, i)) {
        matched = p;
        break;
      }
    }
    if (matched !== null) {
      i += matched.length;
      tokens.push({ type: 'punct', value: matched, index: i - matched.length });
      continue;
    }

    // Unknown character: the syntax check will report it.
    i += 1;
  }

  return tokens;
}

// Skip a template literal, pushing its `${}` code as tokens.
function lexTemplate(source, i, tokens) {
  const n = source.length;
  i += 1; // opening backtick
  for (;;) {
    if (i >= n) {
      return i;
    }
    const ch = source[i];
    if (ch === '\\') {
      i += 2;
      continue;
    }
    if (ch === '`') {
      i += 1;
      return i;
    }
    if (ch === '$' && source[i + 1] === '{') {
      // Substitute: tokenise the code inside, tracking nesting.
      i += 2;
      let depth = 1;
      let expr = '';
      while (i < n && depth > 0) {
        const c = source[i];
        if (c === '{') {
          depth += 1;
        } else if (c === '}') {
          depth -= 1;
          if (depth === 0) {
            i += 1;
            break;
          }
        } else if (c === '"' || c === "'" || c === '`') {
          // Skip a nested string or template.
          const quote = c;
          i += 1;
          while (i < n && source[i] !== quote) {
            if (source[i] === '\\') {
              i += 1;
            }
            i += 1;
          }
        }
        expr += c;
        i += 1;
      }
      const inner = lex(expr);
      // The substitute's code is a use of the names it mentions.
      tokens.push({ type: 'punct', value: '(', index: 0 });
      for (const t of inner) {
        tokens.push(t);
      }
      tokens.push({ type: 'punct', value: ')', index: 0 });
      continue;
    }
    i += 1;
  }
}

// ---------------------------------------------------------------------------
// Analysis
// ---------------------------------------------------------------------------

// Walk the token stream once, recording declaration sites, uses, exports and
// parameter names. Comments, strings, template text and regular expressions
// never reach this stage, so only real identifiers are considered.
export function analyze(source) {
  const tokens = lex(source);

  const ctx = {
    tokens,
    source,
    strongDeclarations: new Set(), // import/const/let/var/function/class
    weakDeclarations: new Set(), // parameters and catch bindings
    uses: new Map(), // name -> line of first use
    exported: new Set(),
    braceStack: [], // kinds of the open brace groups
    classBodies: new Set(), // indexes of the `{` that open a class body
  };

  const at = (idx) => (idx >= 0 && idx < tokens.length ? tokens[idx] : null);

  // Whether the identifier at `idx` sits at a position where it names a
  // property or a method rather than using a variable.
  const isMemberOrKey = (idx) => isMemberOrKeyIn(ctx, idx, ctx.braceStack);

  let idx = 0;
  while (idx < tokens.length) {
    const tok = tokens[idx];
    const next = at(idx + 1);
    const p1 = at(idx - 1);

    if (tok.type === 'punct') {
      if (tok.value === '{') {
        const kind = ctx.classBodies.has(idx) ? 'class'
          : isObjectStart(p1) ? 'object' : 'block';
        ctx.braceStack.push(kind);
        idx += 1;
        continue;
      }
      if (tok.value === '}') {
        ctx.braceStack.pop();
        idx += 1;
        continue;
      }
      if (tok.value === '(') {
        const braceKind = ctx.braceStack.length > 0
          ? ctx.braceStack[ctx.braceStack.length - 1] : null;
        if (paramListKind(tokens, idx, braceKind)) {
          idx = collectParams(ctx, idx);
          continue;
        }
        idx += 1;
        continue;
      }
      idx += 1;
      continue;
    }

    if (tok.type !== 'identifier') {
      idx += 1;
      continue;
    }

    const value = tok.value;

    // `import` and `export` clauses.
    if (value === 'import' && isStatementStart(tokens, idx)) {
      idx = collectImportNames(ctx, idx);
      continue;
    }
    if (value === 'export' && isStatementStart(tokens, idx)) {
      idx = collectExportNames(ctx, idx);
      continue;
    }

    // Declarations.
    if (['const', 'let', 'var'].includes(value)) {
      idx = collectDeclarators(ctx, idx + 1);
      continue;
    }
    if (value === 'class') {
      // The class body's `{` (the first `{` after the heritage clause) is a
      // class body, whatever stands between.
      if (next !== null && next.type === 'identifier' && !KEYWORDS.has(next.value)) {
        ctx.strongDeclarations.add(next.value);
      }
      let j = idx + 1;
      while (j < tokens.length && !(tokens[j].type === 'punct' &&
        tokens[j].value === '{')) {
        j += 1;
      }
      if (j < tokens.length) {
        ctx.classBodies.add(j);
      }
      idx += 1;
      continue;
    }
    if (value === 'function') {
      // `function name` or `function* name`.
      let j = idx + 1;
      if (j < tokens.length && tokens[j].value === '*') {
        j += 1;
      }
      if (j < tokens.length && tokens[j].type === 'identifier' &&
        !KEYWORDS.has(tokens[j].value)) {
        ctx.strongDeclarations.add(tokens[j].value);
        idx = j + 1;
        continue;
      }
      idx += 1;
      continue;
    }
    if (value === 'catch' && next !== null && next.value === '(') {
      const after = at(idx + 2);
      if (after !== null && after.type === 'identifier') {
        ctx.weakDeclarations.add(after.value);
      }
      idx += 1;
      continue;
    }
    // An arrow function's single parameter: `x => ...`.
    if (next !== null && next.type === 'punct' && next.value === '=>' &&
      !KEYWORDS.has(value)) {
      ctx.weakDeclarations.add(value);
      idx += 2;
      continue;
    }

    if (!KEYWORDS.has(value) && !isMemberOrKey(idx)) {
      const line = lineOf(source, tok.index);
      if (!ctx.uses.has(value)) {
        ctx.uses.set(value, line);
      }
    }
    idx += 1;
  }

  return {
    strongDeclarations: ctx.strongDeclarations,
    weakDeclarations: ctx.weakDeclarations,
    uses: ctx.uses,
    exported: ctx.exported,
  };
}

function isObjectStart(prevTok) {
  if (prevTok === null) {
    return false;
  }
  if (prevTok.type === 'punct') {
    return ['=', '(', ',', '[', ':', '&&', '||', '??', '?', '!', '+', '-',
      '*', '/', '%', '>', '<', '>=', '<=', '==', '!=', '===', '!==', '&', '|',
      '^', '~', '...', '+=', '-=', '*=', '/=', 'return'].includes(prevTok.value);
  }
  if (prevTok.type === 'identifier') {
    // `do { ... }` and `else { ... }` open blocks, not object literals.
    return ['return', 'typeof', 'case', 'await', 'yield', 'void', 'in', 'of',
      'new', 'delete', 'satisfies', 'default']
      .includes(prevTok.value);
  }
  return false;
}

// Whether the group opened at `openIdx` is a parameter list. `braceKind` is
// the kind of the innermost open brace group.
function paramListKind(tokens, openIdx, braceKind = null) {
  // A group whose matching `)` is followed by `=>` is an arrow function's
  // parameter list, wherever it appears.
  let depth = 0;
  for (let j = openIdx; j < tokens.length; j += 1) {
    const t = tokens[j];
    if (t.type !== 'punct') {
      continue;
    }
    if (t.value === '(') {
      depth += 1;
    } else if (t.value === ')') {
      depth -= 1;
      if (depth === 0) {
        const after = j + 1 < tokens.length ? tokens[j + 1] : null;
        if (after !== null && after.value === '=>') {
          return true;
        }
        break;
      }
    }
  }
  let i = openIdx - 1;
  if (i >= 0 && tokens[i].type === 'identifier' &&
    ['get', 'set', 'async', 'static'].includes(tokens[i].value)) {
    i -= 1;
  }
  if (i < 0) {
    return false;
  }
  if (tokens[i].value === '=>') {
    // `=> (k) => ...`: an arrow function's parenthesised parameter list.
    return true;
  }
  if (tokens[i].type === 'identifier') {
    if (tokens[i].value === 'function') {
      // An anonymous function expression.
      return true;
    }
    if (KEYWORDS.has(tokens[i].value)) {
      return false;
    }
    // A named function or a method: `name(...)` in a class body or an object
    // literal. In a block the same shape is a call.
    let before = i - 1 >= 0 ? tokens[i - 1] : null;
    if (before !== null && before.value === '*' && i - 2 >= 0 &&
      tokens[i - 2].type === 'identifier' && tokens[i - 2].value === 'function') {
      return true;
    }
    if (before !== null && before.type === 'identifier' &&
      before.value === 'function') {
      return true;
    }
    let modifier = i - 2 >= 0 ? tokens[i - 2] : null;
    if (before !== null && before.type === 'punct' && before.value === '*') {
      // A generator method: `*name(...)`.
      modifier = i - 3 >= 0 ? tokens[i - 3] : null;
      return braceKind !== null && ['class', 'object'].includes(braceKind);
    }
    if (before !== null && ((before.type === 'punct' &&
      ['{', ',', ';', '}'].includes(before.value)) ||
      (before.type === 'identifier' &&
        ['get', 'set', 'static', 'async'].includes(before.value))) &&
      braceKind !== null && ['class', 'object'].includes(braceKind) &&
      !(modifier !== null && modifier.value === 'return')) {
      return true;
    }
  }
  return false;
}

function isStatementStart(tokens, idx) {
  if (idx === 0) {
    return true;
  }
  const p = tokens[idx - 1];
  return p.type === 'punct' && [';', '{', '}'].includes(p.value);
}

// Collect the names bound by `import ...`. Returns the index after the clause.
function collectImportNames(ctx, startIdx) {
  const { tokens } = ctx;
  let i = startIdx + 1;
  while (i < tokens.length) {
    const t = tokens[i];
    if (t.type === 'string') {
      break;
    }
    if (t.type === 'identifier' && !KEYWORDS.has(t.value)) {
      ctx.strongDeclarations.add(t.value);
    }
    i += 1;
  }
  return i;
}

// Collect the names used or bound by `export ...`.
function collectExportNames(ctx, startIdx) {
  const { tokens } = ctx;
  let i = startIdx + 1;
  const t = tokens[i];
  if (t === undefined) {
    return i;
  }
  if (t.type === 'identifier' &&
    ['default', 'const', 'let', 'var', 'function', 'class', 'async']
      .includes(t.value)) {
    // The declaration that follows is exported.
    let j = i;
    while (j < tokens.length) {
      const u = tokens[j];
      if (u.type === 'string') {
        return j;
      }
      if (u.type === 'identifier' && ['const', 'let', 'var'].includes(u.value)) {
        j = collectDeclarators(ctx, j + 1, ctx.exported);
        continue;
      }
      if (u.type === 'identifier' && (u.value === 'function' || u.value === 'class')) {
        // `function name`, `function* name` or `class name`.
        let k = j + 1;
        if (k < tokens.length && tokens[k].value === '*') {
          k += 1;
        }
        const name = tokens[k];
        if (name !== undefined && name.type === 'identifier' &&
          !KEYWORDS.has(name.value)) {
          ctx.strongDeclarations.add(name.value);
          ctx.exported.add(name.value);
        }
        // Continue after the name; the class body's `{` is found below.
        if (u.value === 'class') {
          // The class body's `{` follows the name and the heritage clause.
          let bodySearch = k;
          while (bodySearch < tokens.length &&
            !(tokens[bodySearch].type === 'punct' &&
              tokens[bodySearch].value === '{')) {
            bodySearch += 1;
          }
          if (bodySearch < tokens.length) {
            ctx.classBodies.add(bodySearch);
            // Resume at the `{`, so the main loop classifies it.
            return bodySearch;
          }
        }
        return k + 1;
      }
      if (u.type === 'punct' && u.value === ';') {
        return j;
      }
      j += 1;
    }
    return j;
  }
  if (t.value === '{') {
    // `export { a, b as c }`
    let j = i + 1;
    while (j < tokens.length && tokens[j].value !== '}') {
      const u = tokens[j];
      if (u.type === 'identifier' && !KEYWORDS.has(u.value)) {
        const after = tokens[j + 1];
        if (after !== undefined && after.type === 'identifier' &&
          after.value === 'as') {
          ctx.exported.add(tokens[j + 2].value);
          ctx.exported.add(u.value);
        } else {
          ctx.exported.add(u.value);
        }
      }
      j += 1;
    }
    return j + 1;
  }
  // `export default <expression>`: an anonymous value.
  return i;
}

// Collect declarator names after `const`/`let`/`var`, including destructuring
// patterns, recording uses inside initialisers. Returns the index of the last
// token consumed.
function collectDeclarators(ctx, i, exported = null) {
  const { tokens } = ctx;
  let idx = i;
  while (idx < tokens.length) {
    const t = tokens[idx];
    if (t.type === 'punct' && t.value === ';') {
      return idx;
    }
    if (t.type === 'punct' && t.value === ',') {
      idx += 1;
      continue;
    }
    if (t.type === 'punct' && t.value === '=') {
      idx = skipInitialiser(ctx, idx + 1);
      continue;
    }
    if (t.type === 'punct' && (t.value === '{' || t.value === '[')) {
      idx = collectPatternNames(ctx, idx, exported);
      continue;
    }
    if (t.type === 'identifier' && (t.value === 'of' || t.value === 'in')) {
      // The loop's iterable follows; the declarators end here.
      return idx;
    }
    if (t.type === 'identifier' && !KEYWORDS.has(t.value)) {
      ctx.strongDeclarations.add(t.value);
      if (exported !== null) {
        exported.add(t.value);
      }
      idx += 1;
      continue;
    }
    // Anything else (e.g. the start of the next statement): let the caller
    // see this token again.
    return idx;
  }
  return idx;
}

// Skip an initialiser, recording the identifiers it uses as uses. Nested
// declarations, method names and parameter lists inside the initialiser are
// collected, too.
function skipInitialiser(ctx, i) {
  const { tokens } = ctx;
  let depth = 0;
  let idx = i;
  // The kinds of the braces opened inside the initialiser, on top of the ones
  // that are already open.
  const kinds = [...ctx.braceStack];
  while (idx < tokens.length) {
    const t = tokens[idx];
    if (t.type === 'identifier' &&
      ['const', 'let', 'var'].includes(t.value) && depth > 0) {
      idx = collectDeclarators(ctx, idx + 1);
      continue;
    }
    if (t.type === 'identifier' && t.value === 'class' && depth > 0) {
      const name = tokens[idx + 1];
      if (name !== undefined && name.type === 'identifier' &&
        !KEYWORDS.has(name.value)) {
        ctx.strongDeclarations.add(name.value);
      }
      let j = idx + 1;
      while (j < tokens.length && !(tokens[j].type === 'punct' &&
        tokens[j].value === '{')) {
        j += 1;
      }
      if (j < tokens.length) {
        ctx.classBodies.add(j);
      }
      idx += 1;
      continue;
    }
    if (t.type === 'identifier' && t.value === 'function' && depth > 0) {
      let j = idx + 1;
      if (j < tokens.length && tokens[j].value === '*') {
        j += 1;
      }
      const name = tokens[j];
      if (name !== undefined && name.type === 'identifier' &&
        !KEYWORDS.has(name.value)) {
        ctx.strongDeclarations.add(name.value);
      }
      idx = j;
      continue;
    }
    if (t.type === 'punct' && t.value === '(') {
      // A parameter list inside the initialiser (an arrow function or a
      // method of an object literal).
      const braceKind = kinds.length > 0 ? kinds[kinds.length - 1] : null;
      if (paramListKind(tokens, idx, braceKind)) {
        idx = collectParams(ctx, idx);
        continue;
      }
      depth += 1;
      idx += 1;
      continue;
    }
    if (t.type === 'identifier' && !KEYWORDS.has(t.value)) {
      if (!isMemberOrKeyIn(ctx, idx, kinds)) {
        recordUseIn(ctx, idx);
      }
    }
    if (t.type === 'punct') {
      if (t.value === '{') {
        const prev = idx - 1 >= 0 ? tokens[idx - 1] : null;
        kinds.push(ctx.classBodies.has(idx) ? 'class'
          : isObjectStart(prev) ? 'object' : 'block');
        depth += 1;
      } else if (t.value === '(' || t.value === '[') {
        depth += 1;
      } else if (t.value === '}' || t.value === ')' || t.value === ']') {
        if (depth === 0) {
          return idx;
        }
        if (t.value === '}') {
          kinds.pop();
        }
        depth -= 1;
      } else if ((t.value === ',' || t.value === ';') && depth === 0) {
        return idx;
      }
    }
    idx += 1;
  }
  return idx;
}

// `isMemberOrKey` for a given stack of brace kinds.
function isMemberOrKeyIn(ctx, idx, kinds) {
  const { tokens } = ctx;
  const tok = tokens[idx];
  const p1 = idx - 1 >= 0 ? tokens[idx - 1] : null;
  const next = idx + 1 < tokens.length ? tokens[idx + 1] : null;
  if (p1 !== null && p1.type === 'punct' && ['.', '?.'].includes(p1.value)) {
    return true; // a property after `.` or `?.`
  }
  if (p1 !== null && p1.type === 'punct' && ['{', ','].includes(p1.value) &&
    next !== null && next.type === 'punct' && next.value === ':') {
    return true; // an object key
  }
  const braceKind = kinds.length > 0 ? kinds[kinds.length - 1] : null;
  const inClassOrObject = braceKind !== null &&
    ['class', 'object'].includes(braceKind);
  const prevIsModifier = p1 !== null && p1.type === 'identifier' &&
    ['get', 'set', 'static', 'async'].includes(p1.value);
  const prevIsGeneratorStar = p1 !== null && p1.type === 'punct' &&
    p1.value === '*';
  const beforeStar = prevIsGeneratorStar && idx - 2 >= 0 ? tokens[idx - 2] : null;
  if (next !== null && next.type === 'punct' && next.value === '(' &&
    p1 !== null && ((p1.type === 'punct' && ['{', ',', ';', '}'].includes(p1.value)) ||
      prevIsModifier ||
      (prevIsGeneratorStar && inClassOrObject && beforeStar !== null)) &&
    inClassOrObject) {
    return true; // a method name
  }
  if (next !== null && next.type === 'punct' && next.value === '=' &&
    ((p1 !== null && p1.type === 'punct' && ['{', ','].includes(p1.value)) ||
      braceKind === 'class')) {
    return true; // a class field or object member
  }
  if (next !== null && next.type === 'identifier' &&
    ['get', 'set', 'async', 'static'].includes(tok.value)) {
    return true; // an accessor modifier
  }
  if (p1 !== null && p1.type === 'identifier' &&
    ['break', 'continue'].includes(p1.value)) {
    return true; // a label
  }
  if (next !== null && next.type === 'punct' && next.value === ':' &&
    p1 !== null && p1.type === 'punct' && [';', '{', '}'].includes(p1.value)) {
    return true; // a statement label
  }
  return false;
}

function recordUseIn(ctx, idx) {
  const t = ctx.tokens[idx];
  if (t.type === 'identifier' && !KEYWORDS.has(t.value) && !ctx.uses.has(t.value)) {
    ctx.uses.set(t.value, lineOf(ctx.source, t.index));
  }
}

// Collect binding names inside a destructuring pattern, recording uses in
// computed keys and defaults.
function collectPatternNames(ctx, i, exported) {
  const { tokens } = ctx;
  let depth = 0;
  let idx = i;
  while (idx < tokens.length) {
    const t = tokens[idx];
    if (t.type === 'punct') {
      if (['{', '(', '['].includes(t.value)) {
        depth += 1;
      } else if (['}', ')', ']'].includes(t.value)) {
        depth -= 1;
        if (depth === 0) {
          // The pattern's own closing brace: skip it in the caller, which
          // never saw the opening one.
          return idx + 1;
        }
      } else if (t.value === '=' && depth >= 1) {
        // A default value: skip it, recording uses.
        idx = skipInitialiser(ctx, idx + 1);
        continue;
      }
    }
    if (t.type === 'identifier' && !KEYWORDS.has(t.value) && depth >= 1) {
      const p = tokens[idx - 1];
      const after = tokens[idx + 1];
      const isKey = p !== undefined && ['{', ','].includes(p.value) &&
        after !== undefined && after.value === ':';
      const isMember = p !== undefined && p.value === '.';
      if (!isKey && !isMember) {
        ctx.strongDeclarations.add(t.value);
        if (exported !== null) {
          exported.add(t.value);
        }
      }
    }
    idx += 1;
  }
  return idx;
}

// Collect parameter names inside a parameter list (the group opened at
// `openIdx`), recording uses in default values.
function collectParams(ctx, openIdx) {
  const { tokens } = ctx;
  let idx = openIdx + 1;
  let depth = 1;
  while (idx < tokens.length && depth > 0) {
    const t = tokens[idx];
    if (t.type === 'punct' && (t.value === '{' || t.value === '[')) {
      // A destructuring parameter: collect its binding names.
      idx = collectParamPattern(ctx, idx);
      continue;
    }
    if (t.type === 'punct' && ['(', '[', '{'].includes(t.value)) {
      depth += 1;
    } else if (t.type === 'punct' && [')', ']', '}'].includes(t.value)) {
      depth -= 1;
      if (depth === 0) {
        return idx;
      }
    }
    if (t.type === 'identifier' && !KEYWORDS.has(t.value)) {
      const p = tokens[idx - 1];
      const after = tokens[idx + 1];
      const isParam = p !== undefined && p.type === 'punct' &&
        ['(', ',', '...'].includes(p.value);
      const isMember = p !== undefined && p.type === 'punct' &&
        ['.', '?.'].includes(p.value);
      const isKey = p !== undefined && p.type === 'punct' &&
        ['{', ','].includes(p.value) && after !== undefined &&
        after.type === 'punct' && after.value === ':';
      if (isParam && !isMember && !isKey) {
        ctx.weakDeclarations.add(t.value);
      } else if (!isMember && !isKey) {
        recordUseIn(ctx, idx);
      }
    }
    idx += 1;
  }
  return idx;
}

// Collect the binding names of a destructuring parameter, recording uses in
// defaults and computed keys.
function collectParamPattern(ctx, i) {
  const { tokens } = ctx;
  let depth = 0;
  let idx = i;
  while (idx < tokens.length) {
    const t = tokens[idx];
    if (t.type === 'punct') {
      if (['{', '(', '['].includes(t.value)) {
        depth += 1;
      } else if (['}', ')', ']'].includes(t.value)) {
        depth -= 1;
        if (depth === 0) {
          return idx + 1;
        }
      } else if (t.value === '=' && depth >= 1) {
        idx = skipInitialiser(ctx, idx + 1);
        continue;
      }
    }
    if (t.type === 'identifier' && !KEYWORDS.has(t.value) && depth >= 1) {
      const p = tokens[idx - 1];
      const after = tokens[idx + 1];
      const isKey = p !== undefined && ['{', ','].includes(p.value) &&
        after !== undefined && after.value === ':';
      const isMember = p !== undefined && p.value === '.';
      const isRest = p !== undefined && p.value === '...';
      if (!isKey && !isMember) {
        ctx.weakDeclarations.add(t.value);
        if (isRest) {
          // nothing more
        }
      }
    }
    idx += 1;
  }
  return idx;
}

// ---------------------------------------------------------------------------
// The gate
// ---------------------------------------------------------------------------

// The 1-based line of a byte offset.
function lineOf(source, index) {
  let line = 1;
  for (let i = 0; i < index && i < source.length; i += 1) {
    if (source[i] === '\n') {
      line += 1;
    }
  }
  return line;
}

export function lintFile(file) {
  const problems = [];
  const source = fs.readFileSync(file, 'utf8');

  // Syntax check with Node's own parser.
  try {
    execFileSync(process.execPath, ['--check', file], { stdio: 'pipe' });
  } catch (err) {
    const message = String(err.stderr).split('\n')
      .find((l) => l.includes('Error:')) ?? 'syntax error';
    problems.push(message.trim());
    return problems;
  }

  const { strongDeclarations, weakDeclarations, uses, exported } = analyze(source);

  for (const name of strongDeclarations) {
    if (!uses.has(name) && !exported.has(name)) {
      problems.push(`unused binding: '${name}' is never used`);
    }
  }

  for (const [name, line] of uses) {
    if (!strongDeclarations.has(name) && !weakDeclarations.has(name) &&
      !exported.has(name) && !GLOBALS.has(name)) {
      problems.push(`undeclared identifier: '${name}' at line ${line}`);
    }
  }

  return problems;
}

function collectFiles(dir) {
  const out = [];
  const walk = (d) => {
    let entries;
    try {
      entries = fs.readdirSync(d, { withFileTypes: true });
    } catch {
      return;
    }
    for (const entry of entries) {
      const full = path.join(d, entry.name);
      if (entry.isDirectory()) {
        walk(full);
      } else if (/\.(js|mjs)$/.test(entry.name)) {
        out.push(full);
      }
    }
  };
  for (const d of LINT_DIRS) {
    walk(path.join(root, d));
  }
  return out.sort();
}

export function main() {
  const files = collectFiles();
  let failed = false;
  for (const file of files) {
    const problems = lintFile(file);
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

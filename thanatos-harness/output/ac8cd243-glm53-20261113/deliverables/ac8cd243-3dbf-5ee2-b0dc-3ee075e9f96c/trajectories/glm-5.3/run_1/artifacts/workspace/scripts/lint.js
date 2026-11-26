/**
 * The lint of the confy package: it checks every JavaScript file under
 * `src/`, `test/`, `examples/` and `scripts/` for syntax errors, declarations
 * that are never used and names that are neither declared in the file nor a
 * global of Node.js.
 * @module lint
 */

import fs from 'node:fs';
import path from 'node:path';
import process from 'node:process';
import { spawnSync } from 'node:child_process';
import { builtinModules } from 'node:module';

/**
 * The directories the lint covers.
 */
const ROOTS = ['src', 'test', 'examples', 'scripts'];

/**
 * The keywords and reserved words of JavaScript, never counted as uses.
 */
const KEYWORDS = new Set([
  'await', 'break', 'case', 'catch', 'class', 'const', 'continue', 'debugger',
  'default', 'delete', 'do', 'else', 'enum', 'export', 'extends', 'finally',
  'for', 'function', 'if', 'import', 'in', 'instanceof', 'let', 'new', 'of',
  'return', 'super', 'switch', 'this', 'throw', 'try', 'typeof', 'var', 'void',
  'while', 'with', 'yield', 'as', 'from', 'get', 'set', 'static', 'async',
  'true', 'false', 'null', 'undefined', 'arguments',
]);

/**
 * The keywords whose brace opens a block, never an object literal.
 */
const BLOCK_KEYWORDS = new Set([
  'do', 'else', 'try', 'finally', 'case', 'default', 'switch',
]);

/**
 * The globals of this Node process and the builtin module names.
 * @returns {Set<string>} The names a file may use without declaring them.
 */
function globalNames() {
  const names = new Set(Object.getOwnPropertyNames(globalThis));
  for (const name of builtinModules) {
    names.add(name);
    names.add(`node:${name}`);
  }
  return names;
}

/**
 * The tokens the analyser needs.
 * @typedef {{kind: string, text: string, offset: number}} Token
 */

/**
 * Whether a character can start an identifier.
 * @param {string} c - The character.
 * @returns {boolean} True when the character can start an identifier.
 */
function isIdentStart(c) {
  return /[A-Za-z_$\u00a1\u00aa\u00b5\u00ba\u00c0-\u00d6\u00d8-\u00f6\u00f8-\u02ff]/.test(c)
    || c.charCodeAt(0) > 0x370;
}

/**
 * Whether a character can continue an identifier.
 * @param {string} c - The character.
 * @returns {boolean} True when the character can continue an identifier.
 */
function isIdentPart(c) {
  return isIdentStart(c) || /[0-9\u00b7\u02c2-\u02c5\u0300-\u036f]/.test(c);
}

/**
 * Split a source into the tokens the analyser needs.
 *
 * The regular expressions and template literals are told apart from operators
 * by the token before them.
 * @param {string} source - The source of a file.
 * @returns {Token[] | {error: string}} The tokens, or the first problem found.
 */
export function tokenize(source) {
  const tokens = [];
  const length = source.length;
  let i = 0;
  let previous = { kind: 'punct', text: ';', offset: 0 };
  while (i < length) {
    const c = source[i];
    if (/\s/.test(c)) {
      i += 1;
      continue;
    }
    if (c === '/' && source[i + 1] === '/') {
      const end = source.indexOf('\n', i);
      i = end === -1 ? length : end;
      continue;
    }
    if (c === '/' && source[i + 1] === '*') {
      const end = source.indexOf('*/', i + 2);
      if (end === -1) {
        return { error: 'unterminated comment' };
      }
      i = end + 2;
      continue;
    }
    if (c === '"' || c === "'") {
      let j = i + 1;
      while (j < length && source[j] !== c) {
        j += source[j] === '\\' ? 2 : 1;
      }
      if (j >= length) {
        return { error: 'unterminated string' };
      }
      tokens.push({ kind: 'str', text: source.slice(i, j + 1), offset: i });
      previous = tokens[tokens.length - 1];
      i = j + 1;
      continue;
    }
    if (c === '`') {
      let j = i + 1;
      while (j < length && source[j] !== '`') {
        if (source[j] === '\\') {
          j += 2;
          continue;
        }
        if (source[j] === '$' && source[j + 1] === '{') {
          let depth = 1;
          let k = j + 2;
          while (k < length && depth > 0) {
            const e = source[k];
            if (e === '{' || e === '(' || e === '[') depth += 1;
            else if (e === '}' || e === ')' || e === ']') depth -= 1;
            else if (e === '"' || e === "'" || e === '`') {
              k += 1;
              while (k < length && source[k] !== e) {
                k += source[k] === '\\' ? 2 : 1;
              }
            }
            k += 1;
          }
          const inner = source.slice(j + 2, k - 1);
          const innerTokens = tokenize(inner);
          if (!Array.isArray(innerTokens)) {
            return innerTokens;
          }
          for (const token of innerTokens) {
            tokens.push({ ...token, offset: token.offset + j + 2 });
          }
          j = k;
          continue;
        }
        j += 1;
      }
      if (j >= length) {
        return { error: 'unterminated template literal' };
      }
      tokens.push({ kind: 'template', text: source.slice(i, j + 1), offset: i });
      previous = tokens[tokens.length - 1];
      i = j + 1;
      continue;
    }
    if (c === '/' && canStartRegex(previous)) {
      let j = i + 1;
      let inClass = false;
      while (j < length) {
        const d = source[j];
        if (d === '\\') {
          j += 2;
          continue;
        }
        if (d === '[') inClass = true;
        else if (d === ']') inClass = false;
        else if (d === '/' && !inClass) {
          tokens.push({ kind: 'regex', text: source.slice(i, j + 1), offset: i });
          previous = tokens[tokens.length - 1];
          i = j + 1;
          break;
        }
        j += 1;
      }
      if (previous.kind === 'regex') {
        i += 1;
        while (/[a-z]/.test(source[i] ?? '')) {
          i += 1;
        }
        continue;
      }
    }
    if (/[0-9]/.test(c) || (c === '.' && /[0-9]/.test(source[i + 1] ?? ''))) {
      let j = i + 1;
      while (j < length && /[0-9a-fA-FxXoObBnN._]/.test(source[j])) {
        if ((source[j] === '+' || source[j] === '-') && !/[eE]/.test(source[j - 1])) {
          break;
        }
        j += 1;
      }
      tokens.push({ kind: 'num', text: source.slice(i, j), offset: i });
      previous = tokens[tokens.length - 1];
      i = j;
      continue;
    }
    if (isIdentStart(c)) {
      let j = i + 1;
      while (j < length && isIdentPart(source[j])) {
        j += 1;
      }
      const text = source.slice(i, j);
      tokens.push({ kind: 'id', text, offset: i });
      previous = tokens[tokens.length - 1];
      i = j;
      continue;
    }
    if (c === '.' && source[i + 1] === '.' && source[i + 2] === '.') {
      tokens.push({ kind: 'punct', text: '...', offset: i });
      previous = tokens[tokens.length - 1];
      i += 3;
      continue;
    }
    if (c === '?' && source[i + 1] === '.' && source[i + 2] !== undefined && /[0-9]/.test(source[i + 2])) {
      tokens.push({ kind: 'punct', text: '?.', offset: i });
      previous = tokens[tokens.length - 1];
      i += 2;
      continue;
    }
    let matched = false;
    for (const pair of ['**', '&&', '||', '??', '?.', '=>', '==', '!=', '<=', '>=', '<<', '>>', '+=', '-=', '*=', '/=', '%=', '&=', '|=', '^=']) {
      if (source.startsWith(pair, i)) {
        tokens.push({ kind: 'punct', text: pair, offset: i });
        previous = tokens[tokens.length - 1];
        i += pair.length;
        matched = true;
        break;
      }
    }
    if (matched) {
      continue;
    }
    if ('(){}[];,.:=+-*/%<>!&|^~?#'.includes(c)) {
      tokens.push({ kind: 'punct', text: c, offset: i });
      previous = tokens[tokens.length - 1];
      i += 1;
      continue;
    }
    return { error: `unexpected character '${c}' at offset ${i}` };
  }
  return tokens;
}

/**
 * The keywords after which a `/` starts a regular expression.
 */
const REGEX_KEYWORDS = new Set([
  'return', 'typeof', 'case', 'in', 'of', 'new', 'delete', 'void',
  'instanceof', 'do', 'else', 'yield', 'await', 'throw',
]);

/**
 * Whether a regular expression can start after a token.
 *
 * A `/` follows a value — an identifier, a literal or a closing bracket —
 * as a division; after anything else it starts a regular expression.
 * @param {Token} previous - The previous token.
 * @returns {boolean} True when a `/` here starts a regular expression.
 */
function canStartRegex(previous) {
  if (previous.kind === 'id' || previous.kind === 'num' || previous.kind === 'str'
    || previous.kind === 'template' || previous.kind === 'regex') {
    if (previous.kind === 'id' && REGEX_KEYWORDS.has(previous.text)) {
      return true;
    }
    return false;
  }
  return previous.text !== ')' && previous.text !== ']' && previous.text !== '}';
}

/**
 * The declaration kinds the lint reports when they are never used.
 */
const REPORTED = new Set(['const', 'let', 'var', 'function', 'class', 'import']);

/**
 * The declarations and uses of one file.
 * @typedef {Object} Analysis
 * @property {Map<string, {offset: number, kind: string}[]>} declarations
 * @property {Set<string>} uses
 */

/**
 * Collect the declarations and uses of a file's tokens.
 *
 * The braces are tracked so that object keys, class members and labels are not
 * mistaken for uses.
 * @param {Token[]} tokens - The tokens of the file.
 * @returns {Analysis} The declarations and the uses.
 */
export function analyse(tokens) {
  const declarations = new Map();
  const uses = new Set();
  /**
   * Record a declaration.
   * @param {string} name - The declared name.
   * @param {number} offset - The offset of the declaration.
   * @param {string} kind - The kind of the declaration.
   * @returns {void}
   */
  function declare(name, offset, kind) {
    const list = declarations.get(name) ?? [];
    list.push({ offset, kind });
    declarations.set(name, list);
  }

  // The contexts of the braces and brackets, to tell keys from uses.
  const contexts = [];
  let pendingClass = false;
  let pendingCase = false;
  let caseColon = false;
  let exported = false;

  /**
   * Read a binding pattern, declaring every name it binds.
   * @param {number} start - The index of the pattern's first token.
   * @param {string} kind - The kind of the declaration.
   * @returns {number} The index after the pattern.
   */
  function readPattern(start, kind) {
    let index = start;
    const depth = [];
    while (index < tokens.length) {
      const token = tokens[index];
      if (token.kind === 'id') {
        if (KEYWORDS.has(token.text)) {
          break;
        }
        const next = tokens[index + 1];
        if (next !== undefined && next.text === ':' && depth[depth.length - 1] === '{') {
          index += 2;
          continue;
        }
        declare(token.text, token.offset, kind);
        index += 1;
        continue;
      }
      if (token.text === '{' || token.text === '[') {
        depth.push(token.text);
        index += 1;
        continue;
      }
      if (token.text === '}' || token.text === ']') {
        depth.pop();
        index += 1;
        if (depth.length === 0) {
          break;
        }
        continue;
      }
      if (token.text === ',' && depth.length === 0) {
        break;
      }
      if (token.text === '=' && depth.length === 0) {
        break;
      }
      index += 1;
    }
    return index;
  }

  /**
   * Read a parameter list, declaring every parameter.
   * @param {number} open - The index of the list's opening parenthesis.
   * @returns {void}
   */
  function readParams(open) {
    let depth = 0;
    let index = open + 1;
    while (index < tokens.length) {
      const token = tokens[index];
      if (token.text === '(') {
        depth += 1;
      } else if (token.text === ')') {
        if (depth === 0) {
          return;
        }
        depth -= 1;
      } else if (token.kind === 'id' && !KEYWORDS.has(token.text)) {
        const next = tokens[index + 1];
        const withinBrace = contexts[contexts.length - 1];
        if (!(next !== undefined && next.text === ':' && withinBrace === '{')) {
          declare(token.text, token.offset, 'param');
        }
      }
      index += 1;
    }
  }

  for (let index = 0; index < tokens.length; index += 1) {
    const token = tokens[index];
    const previous = index > 0 ? tokens[index - 1] : undefined;
    const next = tokens[index + 1];
    const afterCaseColon = caseColon;
    caseColon = false;
    if (token.text === 'class' && token.kind === 'id') {
      pendingClass = true;
      const name = next;
      if (name !== undefined && name.kind === 'id' && !KEYWORDS.has(name.text)) {
        declare(name.text, name.offset, exported ? 'export' : 'class');
        // The name is a declaration, not a use.
        index += 1;
      }
      exported = false;
      continue;
    }
    if (token.text === 'function' && token.kind === 'id') {
      const name = next;
      if (name !== undefined && name.kind === 'id' && !KEYWORDS.has(name.text)) {
        declare(name.text, name.offset, exported ? 'export' : 'function');
        // The name is a declaration, not a use.
        index += 1;
      }
      exported = false;
      continue;
    }
    if (token.text === 'import' && token.kind === 'id'
      && (previous === undefined || (previous.kind === 'punct' && previous.text !== '.'))) {
      index = readImport(tokens, index, declare);
      continue;
    }
    if (token.text === 'export' && token.kind === 'id'
      && (previous === undefined || (previous.kind === 'punct' && previous.text !== '.'))) {
      const result = readExport(tokens, index, declare);
      exported = result.exports;
      index = result.index;
      continue;
    }
    if ((token.text === 'const' || token.text === 'let' || token.text === 'var')
      && token.kind === 'id') {
      const patternStart = index + 1;
      index = readPattern(patternStart, exported ? 'export' : token.text) - 1;
      exported = false;
      continue;
    }
    if (token.text === 'catch' && token.kind === 'id') {
      const open = tokens.findIndex((candidate, at) => at > index && candidate.text === '(');
      if (open !== -1) {
        readParams(open);
      }
      continue;
    }

    if (token.text === '{') {
      if (pendingClass) {
        contexts.push('class');
        pendingClass = false;
      } else if (afterCaseColon) {
        contexts.push('block');
      } else if (opensObject(previous)) {
        contexts.push('object');
      } else {
        contexts.push('block');
      }
      continue;
    }
    if (token.text === 'case' && token.kind === 'id'
      && contexts[contexts.length - 1] !== 'object') {
      pendingCase = true;
      continue;
    }
    if (token.text === 'default' && token.kind === 'id'
      && contexts[contexts.length - 1] !== 'object') {
      pendingCase = true;
      continue;
    }
    if (token.text === ':' && !contexts.includes('object')) {
      // The colon of a case label: a brace right after it opens a block.
      if (pendingCase) {
        caseColon = true;
        pendingCase = false;
      }
      continue;
    }
    if (token.text === '}') {
      contexts.pop();
      pendingCase = false;
      continue;
    }
    if (token.text === ';') {
      pendingCase = false;
      continue;
    }
    if (token.text === '(') {
      // A name before the parenthesis, followed by a brace, names a function
      // or method whose parameters follow.
      const before = previous;
      const after = matchingClose(tokens, index);
      if (after !== -1 && tokens[after + 1] !== undefined && tokens[after + 1].text === '{'
        && before !== undefined && before.kind === 'id' && !KEYWORDS.has(before.text)) {
        readParams(index);
      }
      // An arrow function's parameters.
      if (after !== -1 && tokens[after + 1] !== undefined && tokens[after + 1].text === '=>') {
        readParams(index);
      }
      continue;
    }
    if (token.text === '=>') {
      if (previous !== undefined && previous.kind === 'id' && !KEYWORDS.has(previous.text)) {
        // A single parameter without parentheses.
        declare(previous.text, previous.offset, 'param');
      }
      continue;
    }
    if (token.kind !== 'id' || KEYWORDS.has(token.text)) {
      continue;
    }
    if (previous !== undefined && (previous.text === '.' || previous.text === '?.' || previous.text === '#')) {
      continue;
    }
    const context = contexts[contexts.length - 1];
    if (context === 'object' && next !== undefined && next.text === ':') {
      continue;
    }
    if (context === 'object' && next !== undefined && next.text === '('
      && (previous.text === '{' || previous.text === ',' || previous.text === 'get'
        || previous.text === 'set' || previous.text === 'async' || previous.text === '*')) {
      continue;
    }
    if (context === 'class' && next !== undefined
      && (next.text === ':' || next.text === '(' || next.text === '=' || next.text === ';' || next.text === '}')) {
      continue;
    }
    if (next !== undefined && next.text === ':'
      && (previous === undefined || previous.text === '{' || previous.text === ';')) {
      continue;
    }
    if (previous !== undefined && (previous.text === 'break' || previous.text === 'continue')) {
      continue;
    }
    uses.add(token.text);
  }
  return { declarations, uses };
}

/**
 * Read the bindings of an import statement.
 * @param {Token[]} tokens - The tokens of the file.
 * @param {number} index - The index of the `import` keyword.
 * @param {(name: string, offset: number, kind: string) => void} declare - The
 * declaration recorder.
 * @returns {number} The index after the statement.
 */
function readImport(tokens, index, declare) {
  let cursor = index + 1;
  while (cursor < tokens.length) {
    const token = tokens[cursor];
    if (token.text === '{') {
      cursor += 1;
      while (cursor < tokens.length && tokens[cursor].text !== '}') {
        const entry = tokens[cursor];
        if (entry.kind === 'id' && !KEYWORDS.has(entry.text)) {
          if (entry.text === 'as') {
            cursor += 1;
            const alias = tokens[cursor];
            if (alias !== undefined && alias.kind === 'id') {
              declare(alias.text, alias.offset, 'import');
            }
          } else if (tokens[cursor + 1] !== undefined && tokens[cursor + 1].text === 'as') {
            // Only the alias is a binding.
          } else {
            declare(entry.text, entry.offset, 'import');
          }
        }
        cursor += 1;
      }
      cursor += 1;
      continue;
    }
    if (token.kind === 'str' || token.text === ';') {
      return cursor;
    }
    if (token.text === '*' || token.text === ',') {
      cursor += 1;
      continue;
    }
    if (token.text === 'as') {
      cursor += 1;
      const alias = tokens[cursor];
      if (alias !== undefined && alias.kind === 'id' && !KEYWORDS.has(alias.text)) {
        declare(alias.text, alias.offset, 'import');
      }
      cursor += 1;
      continue;
    }
    if (token.kind === 'id' && (tokens[cursor - 1] === undefined
      || tokens[cursor - 1].text === 'import' || tokens[cursor - 1].text === ',' || tokens[cursor - 1].text === '*')) {
      declare(token.text, token.offset, 'import');
    }
    cursor += 1;
  }
  return cursor;
}

/**
 * Read the bindings or uses of an export statement.
 *
 * `export { a } from '...'` binds its names the way an import does;
 * `export { a }` and `export const a = ...` use the names the file declares.
 * @param {Token[]} tokens - The tokens of the file.
 * @param {number} index - The index of the `export` keyword.
 * @param {(name: string, offset: number, kind: string) => void} declare - The
 * declaration recorder.
 * @returns {number} The index of the last token handled.
 */
function readExport(tokens, index, declare) {
  let cursor = index + 1;
  let hasFrom = false;
  let exports = false;
  let end = cursor;
  while (end < tokens.length && tokens[end].text !== ';') {
    if (tokens[end].text === 'from') {
      hasFrom = true;
    }
    if (tokens[end].kind === 'str') {
      break;
    }
    end += 1;
  }
  const next = tokens[cursor];
  if (next === undefined) {
    return { index: cursor - 1, exports: false };
  }
  if (next.text !== '{' && next.text !== 'default' && next.text !== '*') {
    // `export const ...`, `export function ...` or `export class ...`.
    exports = true;
  }
  if (next !== undefined && next.text === '{') {
    const close = matchingClose(tokens, cursor);
    if (close !== -1) {
      if (hasFrom) {
        for (let at = cursor + 1; at < close; at += 1) {
          const entry = tokens[at];
          if (entry.kind === 'id' && !KEYWORDS.has(entry.text)) {
            if (entry.text === 'as') {
              at += 1;
              const alias = tokens[at + 1];
              if (alias !== undefined && alias.kind === 'id') {
                declare(alias.text, alias.offset, 'import');
              }
              continue;
            }
            if (tokens[at + 1] !== undefined && tokens[at + 1].text === 'as') {
              const alias = tokens[at + 2];
              if (alias !== undefined && alias.kind === 'id') {
                declare(alias.text, alias.offset, 'export');
              }
              at += 1;
              continue;
            }
            declare(entry.text, entry.offset, 'export');
          }
        }
      }
      return { index: close, exports: false };
    }
  }
  return { index: cursor - 1, exports };
}

/**
 * Whether a `{` after a token opens an object literal, not a block.
 * @param {Token | undefined} previous - The token before the brace.
 * @returns {boolean} True when the brace opens an object literal.
 */
function opensObject(previous) {
  if (previous === undefined) {
    return false;
  }
  if (previous.text === '=>') {
    return false;
  }
  if (previous.kind === 'punct' && KEYWORDS.has(previous.text)) {
    return BLOCK_KEYWORDS.has(previous.text) ? false : true;
  }
  if (previous.text === ')' || previous.text === '}' || previous.text === ']') {
    return false;
  }
  if (previous.kind === 'id' || previous.kind === 'num') {
    return previous.text === 'return' || previous.kind === 'num';
  }
  return previous.kind === 'punct' || previous.kind === 'str' || previous.kind === 'template';
}

/**
 * Find the index of the token closing a group.
 * @param {Token[]} tokens - The tokens of the file.
 * @param {number} open - The index of the opening token.
 * @returns {number} The index of the closing token, or -1.
 */
function matchingClose(tokens, open) {
  const openers = { '(': ')', '[': ']', '{': '}' };
  const wanted = openers[/** @type {*} */ (tokens[open].text)];
  let depth = 0;
  for (let index = open; index < tokens.length; index += 1) {
    const text = tokens[index].text;
    if (text === tokens[open].text) {
      depth += 1;
    } else if (text === wanted) {
      depth -= 1;
      if (depth === 0) {
        return index;
      }
    }
  }
  return -1;
}

/**
 * Check one file.
 * @param {string} file - The path of the file.
 * @param {Set<string>} globals - The names a file may use undeclared.
 * @returns {string[]} The problems of the file.
 */
function checkFile(file, globals) {
  const problems = [];
  const syntax = spawnSync(process.execPath, ['--check', file], { encoding: 'utf8' });
  if (syntax.status !== 0) {
    const line = `${syntax.stderr}`.split('\n')[0];
    problems.push(`${file}: syntax error: ${line}`);
    return problems;
  }
  const source = fs.readFileSync(file, 'utf8');
  const tokens = tokenize(source);
  if (!Array.isArray(tokens)) {
    problems.push(`${file}: syntax error: ${tokens.error}`);
    return problems;
  }
  const { declarations, uses } = analyse(tokens);
  const lineOf = (offset) => source.slice(0, offset).split('\n').length;
  for (const [name, entries] of declarations) {
    if (entries.some((entry) => REPORTED.has(entry.kind)) && !uses.has(name)) {
      const entry = entries.find((candidate) => REPORTED.has(candidate.kind));
      problems.push(`${file}:${lineOf(entry.offset)}: '${name}' is declared but never used`);
    }
  }
  for (const name of uses) {
    if (!declarations.has(name) && !globals.has(name)) {
      problems.push(`${file}: '${name}' is used but neither declared nor a Node.js global`);
    }
  }
  return problems;
}

/**
 * Walk a directory tree, returning every `.js` file.
 * @param {string} directory - The directory to walk.
 * @returns {string[]} The JavaScript files.
 */
function javascriptFiles(directory) {
  if (!fs.existsSync(directory)) {
    return [];
  }
  const out = [];
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const entryPath = path.join(directory, entry.name);
    if (entry.isDirectory()) {
      out.push(...javascriptFiles(entryPath));
    } else if (entry.isFile() && entry.name.endsWith('.js')) {
      out.push(entryPath);
    }
  }
  return out.sort();
}

const root = process.cwd();
const globals = globalNames();
const files = ROOTS.flatMap((dir) => javascriptFiles(path.join(root, dir)));
const problems = files.flatMap((file) => checkFile(file, globals));
for (const problem of problems) {
  process.stderr.write(`${problem}\n`);
}
process.exitCode = problems.length === 0 ? 0 : 1;

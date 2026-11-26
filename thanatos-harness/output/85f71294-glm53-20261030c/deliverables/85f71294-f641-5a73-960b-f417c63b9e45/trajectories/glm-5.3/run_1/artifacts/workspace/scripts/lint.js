#!/usr/bin/env node
/* The lint gate of eva's CI, in clippy's place: it reads the JavaScript under
 * `src/`, refuses a file whose syntax is wrong, a name a file declares and
 * never uses and does not export, and an identifier nothing in the file
 * declares that is not a global of Node.js.
 */

import { spawnSync } from 'node:child_process';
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

/// Read every file, reporting what is wrong with it.
function main() {
  for (const file of sourceFiles(SOURCE)) {
    const name = relative('.', file);
    const check = spawnSync(process.execPath, ['--check', file], { encoding: 'utf8' });
    if (check.status !== 0) {
      const lines = check.stderr.split('\n').filter((line) => line.trim() !== '');
      const message = lines.find((line) => line.startsWith('SyntaxError:')) ?? lines[0] ?? '';
      // Node's report starts with the place it found the error at.
      const place = Number(lines[0].split(':').at(-1));
      const where = Number.isInteger(place) ? ` at line ${place}` : '';
      problems.push(`${name}: ${message}${where}`);
      continue;
    }
    analyse(name, readFileSync(file, 'utf8'));
  }
  for (const problem of problems) {
    process.stdout.write(`error: ${problem}\n`);
  }
  process.exitCode = problems.length > 0 ? 1 : 0;
}

/* ------------------------------------------------------------------------ */
/* The tokens of a file.                                                     */

const PUNCTUATION = [
  '>>>=', '...', '===', '!==', '**=', '<<=', '>>=', '>>>', '&&=', '||=', '??=',
  '=>', '?.', '++', '--', '+=', '-=', '*=', '/=', '%=', '&=', '|=', '^=', '==',
  '!=', '<=', '>=', '&&', '||', '??', '<<', '>>', '{', '}', '(', ')', '[', ']',
  ';', ',', '<', '>', '+', '-', '*', '/', '%', '&', '|', '^', '!', '~', '?',
  ':', '=', '.', '#',
];

const KEYWORDS = new Set([
  'await', 'break', 'case', 'catch', 'class', 'const', 'continue', 'debugger',
  'default', 'delete', 'do', 'else', 'export', 'extends', 'finally', 'for',
  'from', 'function', 'if', 'import', 'in', 'instanceof', 'let', 'new', 'of',
  'return', 'static', 'super', 'switch', 'this', 'throw', 'try', 'typeof',
  'var', 'void', 'while', 'with', 'yield',
]);

const CONTEXT = new Set(['async', 'get', 'set', 'accessor']);

const LITERALS = new Set(['true', 'false', 'null']);

/// Read a file as its tokens, with the line each one starts on. Comments and
/// the contents of strings are left out.
function tokenize(text) {
  const tokens = [];
  let index = 0;
  let line = 1;
  while (index < text.length) {
    const char = text[index];
    if (char === '\n') {
      line++;
      index++;
      continue;
    }
    if (char === ' ' || char === '\t' || char === '\r') {
      index++;
      continue;
    }
    if (char === '/' && text[index + 1] === '/') {
      while (index < text.length && text[index] !== '\n') {
        index++;
      }
      continue;
    }
    if (char === '/' && text[index + 1] === '*') {
      index += 2;
      while (index < text.length && !(text[index] === '*' && text[index + 1] === '/')) {
        if (text[index] === '\n') {
          line++;
        }
        index++;
      }
      index += 2;
      continue;
    }
    if (char === '"' || char === "'") {
      const quoted = readQuoted(text, index, char);
      tokens.push({ type: 'string', line });
      line += quoted.lines;
      index = quoted.end;
      continue;
    }
    if (char === '`') {
      const [tokensOfTemplate, lines, end] = readTemplate(text, index, line);
      tokens.push(...tokensOfTemplate);
      line += lines;
      index = end;
      continue;
    }
    if (char === '/' && regexStartsHere(tokens)) {
      let cursor = index + 1;
      let inClass = false;
      let done = false;
      while (cursor < text.length && !done) {
        const current = text[cursor];
        if (current === '\\') {
          cursor += 2;
          continue;
        }
        if (current === '[') {
          inClass = true;
        } else if (current === ']') {
          inClass = false;
        } else if (current === '/' && !inClass) {
          cursor++;
          while (cursor < text.length && /[dgimsuvy]/.test(text[cursor])) {
            cursor++;
          }
          tokens.push({ type: 'regex', line });
          index = cursor;
          done = true;
        }
        if (!done) {
          if (text[cursor] === '\n') {
            line++;
          }
          cursor++;
        }
      }
      continue;
    }
    if (/[0-9]/.test(char) || (char === '.' && /[0-9]/.test(text[index + 1] ?? ''))) {
      let cursor = index;
      while (cursor < text.length && /[0-9a-zA-Z._]/.test(text[cursor])) {
        if (text[cursor] === 'e' || text[cursor] === 'E') {
          cursor++;
          if (text[cursor] === '+' || text[cursor] === '-') {
            cursor++;
          }
          continue;
        }
        cursor++;
      }
      tokens.push({ type: 'number', line });
      index = cursor;
      continue;
    }
    if (/[A-Za-z_$]/.test(char)) {
      let cursor = index;
      while (cursor < text.length && /[A-Za-z0-9_$]/.test(text[cursor])) {
        cursor++;
      }
      const name = text.slice(index, cursor);
      tokens.push({
        type: KEYWORDS.has(name)
          ? 'keyword'
          : CONTEXT.has(name)
            ? 'context'
            : LITERALS.has(name)
              ? 'literal'
              : 'ident',
        name,
        line,
      });
      index = cursor;
      continue;
    }
    const mark = PUNCTUATION.find((candidate) => text.startsWith(candidate, index));
    if (mark === undefined) {
      throw new Error(`cannot read the character '${char}' at line ${line}`);
    }
    tokens.push({ type: 'punct', name: mark, line });
    index += mark.length;
  }
  return tokens;
}

/// Read a quoted string, with the lines it spans.
function readQuoted(text, start, quote) {
  let cursor = start + 1;
  let lines = 0;
  while (cursor < text.length) {
    const char = text[cursor];
    if (char === '\\') {
      cursor += 2;
      continue;
    }
    if (char === quote) {
      return { end: cursor + 1, lines };
    }
    if (char === '\n') {
      lines++;
    }
    cursor++;
  }
  throw new Error('a string is not closed');
}

/// Read a template literal, as a token for each of its parts and the tokens of
/// each `${ ... }` substitution in between.
function readTemplate(text, start, line) {
  const tokens = [];
  let lines = 0;
  let cursor = start + 1;
  let part = cursor;
  while (cursor < text.length) {
    const char = text[cursor];
    if (char === '\\') {
      cursor += 2;
      continue;
    }
    if (char === '`') {
      if (cursor > part) {
        tokens.push({ type: 'string', line: line + lines });
        lines += linesOf(text.slice(part, cursor));
      }
      return [tokens, lines, cursor + 1];
    }
    if (char === '$' && text[cursor + 1] === '{') {
      if (cursor > part) {
        tokens.push({ type: 'string', line: line + lines });
        lines += linesOf(text.slice(part, cursor));
      }
      // Read the substitution, with the templates and the braces nested in it.
      let depth = 1;
      let inner = cursor + 2;
      let innerStart = inner;
      while (inner < text.length && depth > 0) {
        const current = text[inner];
        if (current === '\\') {
          inner += 2;
          continue;
        }
        if (current === '`') {
          const [nested, nestedLines, nestedEnd] = readTemplate(text, inner, line + lines);
          tokens.push(...nested);
          lines += nestedLines;
          inner = nestedEnd;
          innerStart = inner;
          continue;
        }
        if (current === '{') {
          depth++;
        } else if (current === '}') {
          depth--;
          if (depth === 0) {
            const [innerTokens, innerLines] = tokensOf(text.slice(innerStart, inner), line + lines);
            tokens.push(...innerTokens);
            lines += innerLines;
            break;
          }
        }
        inner++;
      }
      if (depth !== 0) {
        throw new Error('a template literal is not closed');
      }
      part = inner + 1;
      cursor = inner + 1;
      continue;
    }
    if (char === '\n') {
      lines++;
    }
    cursor++;
  }
  throw new Error('a template literal is not closed');
}

/// Read a piece of JavaScript between two parts of a template literal.
function tokensOf(code, line) {
  const tokens = tokenize(code);
  for (const token of tokens) {
    token.line += line - 1;
  }
  return [tokens, linesOf(code)];
}

/// The lines a piece of text spans.
function linesOf(text) {
  return [...text].filter((char) => char === '\n').length;
}

/// Whether a `/` begins a regular expression: it does whenever the token
/// before it cannot end a value.
function regexStartsHere(tokens) {
  for (let index = tokens.length - 1; index >= 0; index--) {
    const token = tokens[index];
    if (
      token.type === 'ident' ||
      token.type === 'number' ||
      token.type === 'string' ||
      token.type === 'literal'
    ) {
      return false;
    }
    if (token.type === 'keyword') {
      return !['this', 'super'].includes(token.name);
    }
    if (token.type === 'punct') {
      return ![')', ']', '}', '++', '--'].includes(token.name);
    }
    return false;
  }
  return true;
}

/* ------------------------------------------------------------------------ */
/* What the file declares and what it reads.                                 */

/// The globals of Node.js 22.
const GLOBALS = new Set([
  ...Object.getOwnPropertyNames(globalThis),
  'require',
  'module',
  'exports',
  '__dirname',
  '__filename',
  'arguments',
]);

/// Read one file, reporting the names it declares without using and the
/// identifiers it reads without declaring.
function analyse(file, text) {
  let tokens;
  try {
    tokens = tokenize(text);
  } catch (error) {
    problems.push(`${file}: ${error.message}`);
    return;
  }
  // A function and a class are there before the line they are declared on, so
  // the file is read once to collect its declarations and once to read it.
  const declaring = new Reader(file, tokens);
  declaring.program();
  const reader = new Reader(file, tokens);
  for (const [name, declaration] of declaring.scope.declared) {
    reader.scope.declare(name, declaration.exported, declaration.line);
  }
  reader.program();
  reader.report();
}

class Scope {
  constructor(parent) {
    this.parent = parent;
    this.declared = new Map();
    this.children = [];
    if (parent !== null) {
      parent.children.push(this);
    }
  }

  declare(name, exported, line, checked = true) {
    if (!this.declared.has(name)) {
      this.declared.set(name, { exported, used: false, line, checked });
    }
  }

  /// Mark the declaration a name refers to, from this scope outwards.
  use(name) {
    for (let scope = this; scope !== null; scope = scope.parent) {
      const declaration = scope.declared.get(name);
      if (declaration !== undefined) {
        declaration.used = true;
        return;
      }
    }
  }

  has(name) {
    for (let scope = this; scope !== null; scope = scope.parent) {
      if (scope.declared.has(name)) {
        return true;
      }
    }
    return false;
  }
}

class Reader {
  constructor(file, tokens) {
    this.file = file;
    this.tokens = tokens;
    this.index = 0;
    this.scope = new Scope(null);
    this.reads = [];
  }

  get token() {
    return this.tokens[this.index];
  }

  previous() {
    return this.tokens[this.index - 1];
  }

  at(type, name) {
    const token = this.token;
    if (token === undefined || token.type !== type) {
      return false;
    }
    return name === undefined || token.name === name;
  }

  peek(offset, type, name) {
    const token = this.tokens[this.index + offset];
    if (token === undefined || token.type !== type) {
      return false;
    }
    return name === undefined || token.name === name;
  }

  enter() {
    const scope = new Scope(this.scope);
    this.scope = scope;
    return scope;
  }

  leave(scope) {
    this.scope = scope.parent;
  }

  /// Read the whole file.
  program() {
    while (this.index < this.tokens.length) {
      this.guardedStatement();
    }
  }

  /// Read one statement, stepping over a token the reader cannot make sense of,
  /// so that it never stops making progress.
  guardedStatement() {
    const before = this.index;
    this.statement();
    if (this.index === before) {
      this.index++;
    }
  }

  /// Read one statement, which is exported when `exported` says so.
  statement(exported) {
    if (this.at('punct', ';')) {
      this.index++;
      return;
    }
    if (this.at('punct', '{')) {
      this.block();
      return;
    }
    if (this.at('context', 'async') && this.peek(1, 'keyword', 'function')) {
      this.index++;
      this.functionDeclaration(exported === true);
      return;
    }
    if (this.at('keyword')) {
      switch (this.token.name) {
        case 'import':
          this.importStatement();
          return;
        case 'export':
          this.exportStatement();
          return;
        case 'const':
        case 'let':
        case 'var':
          this.variableDeclaration(exported === true);
          return;
        case 'function':
          this.functionDeclaration(exported === true);
          return;
        case 'class':
          this.classDeclaration(exported === true);
          return;
        case 'if':
          this.index++;
          this.parenthesised();
          this.statement();
          if (this.at('keyword', 'else')) {
            this.index++;
            this.statement();
          }
          return;
        case 'while':
          this.index++;
          this.parenthesised();
          this.statement();
          return;
        case 'do':
          this.index++;
          this.statement();
          while (!this.at('keyword', 'while') && this.index < this.tokens.length) {
            this.index++;
          }
          if (this.at('keyword', 'while')) {
            this.index++;
            this.parenthesised();
          }
          return;
        case 'for':
          this.forStatement();
          return;
        case 'switch':
          this.index++;
          this.parenthesised();
          this.switchBody();
          return;
        case 'try':
          this.index++;
          this.block();
          if (this.at('keyword', 'catch')) {
            this.catchClause();
          }
          if (this.at('keyword', 'finally')) {
            this.index++;
            this.block();
          }
          return;
        case 'return':
        case 'throw':
        case 'case':
        case 'typeof':
        case 'void':
        case 'delete':
        case 'await':
        case 'new':
        case 'yield':
        case 'this':
        case 'super':
        case 'in':
        case 'of':
        case 'instanceof':
          this.index++;
          this.expression();
          return;
        default:
          // A keyword that starts an expression, or one the reader does not
          // know: read it as one.
          this.expression();
          return;
      }
    }
    // A label, or an expression.
    if (this.at('ident') && this.peek(1, 'punct', ':') && !this.peek(2, 'punct', ':')) {
      this.index += 2;
      this.statement();
      return;
    }
    this.expression();
  }

  /// A `{ ... }` block of statements.
  block() {
    this.index++;
    const scope = this.enter();
    while (this.index < this.tokens.length && !this.at('punct', '}')) {
      this.guardedStatement();
    }
    this.index++;
    this.leave(scope);
  }

  /// Read the parenthesised expressions at the cursor, if there are any.
  parenthesised() {
    if (!this.at('punct', '(')) {
      this.expression();
      return;
    }
    this.index++;
    while (this.index < this.tokens.length && !this.at('punct', ')')) {
      if (this.at('punct', ',')) {
        this.index++;
        continue;
      }
      this.expression();
    }
    this.index++;
  }

  take() {
    const token = this.token;
    this.index++;
    return token;
  }

  importStatement() {
    this.index++;
    if (this.at('punct', '(') || this.at('punct', '.')) {
      this.index++;
      this.expression();
      return;
    }
    while (this.index < this.tokens.length && !this.at('string')) {
      if (this.at('punct', '{')) {
        this.importedNames();
        continue;
      }
      if (this.at('punct', '*')) {
        const name = this.tokens[this.index + 2];
        if (this.peek(1, 'keyword', 'as') && name?.type === 'ident') {
          this.scope.declare(name.name, false, name.line);
          this.index += 3;
          continue;
        }
        this.index++;
        continue;
      }
      if (this.at('ident')) {
        const name = this.token;
        this.index++;
        if (this.at('keyword', 'from') || this.at('punct', ',') || this.at('punct', '{')) {
          this.scope.declare(name.name, false, name.line);
          continue;
        }
        this.scope.declare(name.name, false, name.line);
        continue;
      }
      this.index++;
    }
  }

  /// The names inside `{ a, b as c }` of an import.
  importedNames() {
    this.index++;
    while (this.index < this.tokens.length && !this.at('punct', '}')) {
      if (this.at('ident')) {
        const name = this.token;
        this.index++;
        if (this.at('keyword', 'as')) {
          this.index++;
          if (this.at('ident')) {
            this.scope.declare(this.token.name, false, this.token.line);
            this.index++;
          }
        } else {
          this.scope.declare(name.name, false, name.line);
        }
        continue;
      }
      this.index++;
    }
    this.index++;
  }

  exportStatement() {
    this.index++;
    if (this.at('punct', '{')) {
      this.index++;
      while (this.index < this.tokens.length && !this.at('punct', '}')) {
        if (this.at('ident')) {
          this.scope.use(this.token.name);
        }
        this.index++;
      }
      this.index++;
      return;
    }
    if (this.at('punct', '*')) {
      while (this.index < this.tokens.length && !this.at('string')) {
        this.index++;
      }
      this.index++;
      return;
    }
    if (this.at('keyword', 'default')) {
      this.index++;
      this.statement(true);
      return;
    }
    this.statement(true);
  }

  /// `const name = value`, with a pattern in place of the name.
  variableDeclaration(exported) {
    this.index++;
    while (this.index < this.tokens.length) {
      this.pattern(exported);
      if (this.at('punct', '=')) {
        this.index++;
        this.expression();
      }
      if (this.at('punct', ',')) {
        this.index++;
        continue;
      }
      return;
    }
  }

  /// A binding pattern: a name, or a destructuring of one. A binding that is
  /// not checked is a parameter or a catch variable, which the file is not
  /// asked about.
  pattern(exported, checked = true) {
    if (this.at('punct', '{')) {
      this.objectPattern(exported, checked);
      return;
    }
    if (this.at('punct', '[')) {
      this.arrayPattern(exported, checked);
      return;
    }
    if (this.at('punct', '...')) {
      this.index++;
      this.pattern(exported, checked);
      return;
    }
    if (this.at('ident')) {
      this.scope.declare(this.token.name, exported, this.token.line, checked);
      this.index++;
      return;
    }
    this.index++;
  }

  objectPattern(exported, checked = true) {
    this.index++;
    while (this.index < this.tokens.length && !this.at('punct', '}')) {
      if (this.at('punct', ',') || this.at('punct', '...')) {
        this.index++;
        continue;
      }
      if (this.at('ident') && this.peek(1, 'punct', ':')) {
        this.index += 2;
        this.pattern(exported, checked);
        continue;
      }
      this.pattern(exported, checked);
      if (this.at('punct', '=')) {
        this.index++;
        this.expression();
      }
    }
    this.index++;
  }

  arrayPattern(exported, checked = true) {
    this.index++;
    while (this.index < this.tokens.length && !this.at('punct', ']')) {
      if (this.at('punct', ',')) {
        this.index++;
        continue;
      }
      this.pattern(exported, checked);
      if (this.at('punct', '=')) {
        this.index++;
        this.expression();
      }
    }
    this.index++;
  }

  functionDeclaration(exported) {
    this.index++;
    if (this.at('ident')) {
      this.scope.declare(this.token.name, exported, this.token.line);
      this.index++;
    }
    const parameters = this.parameters();
    this.body(parameters);
  }

  classDeclaration(exported) {
    this.index++;
    if (this.at('ident')) {
      this.scope.declare(this.token.name, exported, this.token.line);
      this.index++;
    }
    if (this.at('keyword', 'extends')) {
      this.index++;
      this.expression(true);
    }
    this.classBody();
  }

  classBody() {
    if (!this.at('punct', '{')) {
      return;
    }
    this.index++;
    while (this.index < this.tokens.length && !this.at('punct', '}')) {
      if (this.at('punct', ';') || this.at('punct', ',')) {
        this.index++;
        continue;
      }
      if (this.at('context') || this.at('keyword', 'static')) {
        this.index++;
        continue;
      }
      // The name of the member, then its parameters and body.
      while (this.index < this.tokens.length && !this.at('punct', '(') && !this.at('punct', '}')) {
        this.index++;
      }
      if (this.at('punct', '(')) {
        const parameters = this.parameters();
        this.body(parameters);
      }
    }
    this.index++;
  }

  /// The parameters of a function, which its body sees.
  parameters() {
    if (!this.at('punct', '(')) {
      return null;
    }
    this.index++;
    const scope = this.enter();
    while (this.index < this.tokens.length && !this.at('punct', ')')) {
      if (this.at('punct', ',') || this.at('punct', '...')) {
        this.index++;
        continue;
      }
      this.pattern(false, false);
      if (this.at('punct', '=')) {
        this.index++;
        this.expression();
      }
    }
    this.index++;
    return scope;
  }

  body(parameters) {
    if (!this.at('punct', '{')) {
      this.expression();
      return;
    }
    this.index++;
    const scope = parameters ?? this.enter();
    this.scope = scope;
    while (this.index < this.tokens.length && !this.at('punct', '}')) {
      this.guardedStatement();
    }
    this.index++;
    this.leave(scope);
  }

  forStatement() {
    this.index++;
    if (!this.at('punct', '(')) {
      return;
    }
    this.index++;
    const scope = this.enter();
    if (this.at('keyword', 'const') || this.at('keyword', 'let') || this.at('keyword', 'var')) {
      this.variableDeclaration(false);
    } else if (!this.at('punct', ';')) {
      this.expression();
    }
    while (this.index < this.tokens.length && !this.at('punct', ')')) {
      if (this.at('keyword', 'of') || this.at('keyword', 'in')) {
        this.index++;
        continue;
      }
      this.guardedStatement();
    }
    this.index++;
    this.statement();
    this.leave(scope);
  }

  switchBody() {
    if (!this.at('punct', '{')) {
      return;
    }
    this.index++;
    const scope = this.enter();
    while (this.index < this.tokens.length && !this.at('punct', '}')) {
      this.guardedStatement();
    }
    this.index++;
    this.leave(scope);
  }

  catchClause() {
    this.index++;
    const scope = this.enter();
    if (this.at('punct', '(')) {
      this.index++;
      this.pattern(false, false);
      if (this.at('punct', ')')) {
        this.index++;
      }
    }
    this.block();
    this.leave(scope);
  }

  /* -- expressions ------------------------------------------------------- */

  /// Read an expression, noting the identifiers it reads. The expression ends
  /// at a token that cannot continue it, counted only outside the brackets it
  /// opens on the way.
  expression(stopAtBrace = false) {
    let depth = 0;
    while (this.index < this.tokens.length) {
      const token = this.token;
      const preceding = this.previous();
      if (token.type === 'ident') {
        this.index++;
        if (this.at('punct', '=>')) {
          this.index++;
          const scope = this.enter();
          this.scope.declare(token.name, false, token.line, false);
          this.arrowBody(scope);
          return;
        }
        this.read(token, preceding);
        continue;
      }
      if (
        token.type === 'string' ||
        token.type === 'number' ||
        token.type === 'regex' ||
        token.type === 'literal'
      ) {
        this.index++;
        continue;
      }
      if (token.type === 'context') {
        this.index++;
        continue;
      }
      if (token.type === 'keyword') {
        if (token.name === 'function') {
          this.index++;
          const parameters = this.parameters();
          if (this.previous()?.type === 'ident' && parameters !== null) {
            // A function expression binds its own name inside itself.
            parameters.declare(this.previous().name, false, this.previous().line);
          }
          this.body(parameters);
          continue;
        }
        if (token.name === 'class') {
          this.classDeclaration(false);
          continue;
        }
        this.index++;
        continue;
      }
      if (token.type === 'punct') {
        switch (token.name) {
          case '(':
            if (this.arrowParameters()) {
              continue;
            }
            depth++;
            this.index++;
            continue;
          case '[':
            depth++;
            this.index++;
            continue;
          case '{':
            if (stopAtBrace && depth === 0) {
              return;
            }
            this.objectLiteral();
            continue;
          case ')':
          case ']':
            if (depth === 0) {
              return;
            }
            depth--;
            this.index++;
            continue;
          case '}':
            return;
          case ';':
            return;
          case ',':
          case ':':
            if (depth === 0) {
              return;
            }
            this.index++;
            continue;
          case '=>':
            this.index++;
            this.arrowBody(this.enter());
            return;
          case '?':
            this.index++;
            this.expression();
            if (this.at('punct', ':')) {
              this.index++;
              this.expression();
            }
            continue;
          default:
            this.index++;
            continue;
        }
      }
      this.index++;
    }
  }

  /// Whether the parentheses at the cursor are the parameters of an arrow
  /// function; when they are, its body is read and `true` returned.
  arrowParameters() {
    let depth = 0;
    let cursor = this.index;
    while (cursor < this.tokens.length) {
      const token = this.tokens[cursor];
      if (token.type === 'punct' && (token.name === '(' || token.name === '[' || token.name === '{')) {
        depth++;
      } else if (token.type === 'punct' && (token.name === ')' || token.name === ']' || token.name === '}')) {
        depth--;
        if (depth === 0) {
          break;
        }
      }
      cursor++;
    }
    if (depth !== 0 || this.tokens[cursor + 1]?.name !== '=>') {
      return false;
    }
    const scope = this.enter();
    this.index++;
    while (this.index < this.tokens.length && !this.at('punct', ')')) {
      if (this.at('punct', ',') || this.at('punct', '...')) {
        this.index++;
        continue;
      }
      this.pattern(false, false);
      if (this.at('punct', '=')) {
        this.index++;
        this.expression();
      }
    }
    this.index++;
    this.index++;
    this.arrowBody(scope);
    return true;
  }

  arrowBody(scope) {
    if (this.at('punct', '{')) {
      this.index++;
      while (this.index < this.tokens.length && !this.at('punct', '}')) {
        this.statement();
      }
      this.index++;
    } else {
      this.expression();
    }
    this.leave(scope);
  }

  /// Read an object literal at the cursor, which it only is when an expression
  /// may follow what came before it: after the parameters of a function or an
  /// arrow, a `{` is a block instead.
  objectLiteral() {
    const previous = this.previous();
    if (previous !== undefined && previous.type === 'punct' && ['=>', ')'].includes(previous.name)) {
      this.index++;
      return false;
    }
    this.index++;
    const scope = this.enter();
    while (this.index < this.tokens.length && !this.at('punct', '}')) {
      if (this.at('punct', ',')) {
        this.index++;
        continue;
      }
      const token = this.token;
      if (this.at('punct', '[')) {
        // A computed key.
        this.index++;
        this.expression();
        if (this.at('punct', ':')) {
          this.index++;
          this.expression();
        }
        continue;
      }
      if (this.at('punct', '...')) {
        // A spread property.
        this.index++;
        this.expression();
        continue;
      }
      if (this.at('context') && this.peek(2, 'punct', '(')) {
        // A getter, a setter or an async method: its name is no name.
        this.index += 2;
        this.body(this.parameters());
        continue;
      }
      if (this.peek(1, 'punct', ':')) {
        // A key with its value: the key names no name.
        this.index += 2;
        this.expression();
        continue;
      }
      if (this.peek(1, 'punct', '(')) {
        // A method.
        this.index++;
        this.body(this.parameters());
        continue;
      }
      if (this.at('ident')) {
        // A shorthand property reads the name.
        this.index++;
        this.read(token, this.tokens[this.index - 2]);
        continue;
      }
      this.expression();
    }
    this.index++;
    this.leave(scope);
    return true;
  }

  /// Note that a name is read, unless it is a property after `.` or `?.`,
  /// which `preceding` tells.
  read(token, preceding) {
    if (
      preceding !== undefined &&
      preceding.type === 'punct' &&
      (preceding.name === '.' || preceding.name === '?.')
    ) {
      return;
    }
    this.scope.use(token.name);
    this.reads.push({ name: token.name, scope: this.scope, line: token.line });
  }

  /// Report what the file declares without using and reads without declaring.
  report() {
    for (const read of this.reads) {
      if (!read.scope.has(read.name) && !GLOBALS.has(read.name)) {
        problems.push(`${this.file}: nothing declares '${read.name}', read at line ${read.line}`);
      }
    }
    for (const scope of descendants(this.scope)) {
      for (const [name, declaration] of scope.declared) {
        if (!declaration.used && !declaration.exported && declaration.checked) {
          problems.push(
            `${this.file}: '${name}' is declared at line ${declaration.line} and never used`,
          );
        }
      }
    }
  }
}

function descendants(scope) {
  return [scope, ...scope.children.flatMap((child) => descendants(child))];
}

main();

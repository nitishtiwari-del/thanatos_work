// A small tokenizer for JavaScript sources, enough for the lint checks.

const PUNCTUATORS = [
  '>>>=',
  '...',
  '===',
  '!==',
  '**=',
  '<<=',
  '>>=',
  '&&=',
  '||=',
  '??=',
  '>>>',
  '=>',
  '==',
  '!=',
  '<=',
  '>=',
  '&&',
  '||',
  '??',
  '?.',
  '++',
  '--',
  '+=',
  '-=',
  '*=',
  '/=',
  '%=',
  '&=',
  '|=',
  '^=',
  '**',
  '<<',
  '>>',
];

const REGEX_ALLOWED_AFTER_WORDS = new Set([
  'return',
  'typeof',
  'instanceof',
  'in',
  'of',
  'new',
  'delete',
  'void',
  'throw',
  'case',
  'do',
  'else',
  'yield',
  'await',
]);

const isIdentifierStart = (ch) => /[\p{ID_Start}$_]/u.test(ch);
const isIdentifierPart = (ch) => /[\p{ID_Continue}$_\u200c\u200d]/u.test(ch);

function regexAllowed(previous) {
  if (previous === undefined) return true;
  if (previous.type === 'word') return REGEX_ALLOWED_AFTER_WORDS.has(previous.value);
  if (previous.type === 'punct') return ![')', ']', '}', '++', '--'].includes(previous.value);
  return false;
}

/**
 * The words, punctuation, strings and numbers of a source text. Comments and
 * regular expressions are dropped, the text of strings and numbers is not
 * read, but the expressions inside template literals are kept.
 *
 * Throws a `SyntaxError` for input it cannot read.
 */
export function tokenize(source) {
  const tokens = [];
  const templateStack = [];
  let braceDepth = 0;
  let i = 0;

  const previous = () => tokens[tokens.length - 1];
  const push = (type, value, start) => tokens.push({ type, value, start, line: lineOf(source, start) });

  if (source.startsWith('#!')) {
    const end = source.indexOf('\n');
    i = end < 0 ? source.length : end;
  }

  while (i < source.length) {
    const ch = source[i];

    if (ch === '\\' && source[i + 1] === 'u') {
      throw new SyntaxError(`escaped identifier at offset ${i}`);
    }
    if (/\s/u.test(ch)) {
      i += 1;
    } else if (ch === '/' && source[i + 1] === '/') {
      while (i < source.length && source[i] !== '\n') i += 1;
    } else if (ch === '/' && source[i + 1] === '*') {
      const end = source.indexOf('*/', i + 2);
      if (end < 0) throw new SyntaxError(`unterminated comment at offset ${i}`);
      i = end + 2;
    } else if (ch === '"' || ch === "'") {
      push('string', ch, i);
      i = skipString(source, i, ch);
    } else if (ch === '`') {
      push('string', ch, i);
      i = skipTemplate(source, i + 1, templateStack, braceDepth);
    } else if (
      ch === '}' &&
      templateStack.length > 0 &&
      templateStack[templateStack.length - 1] === braceDepth
    ) {
      templateStack.pop();
      i = skipTemplate(source, i + 1, templateStack, braceDepth);
    } else if (ch === '/' && regexAllowed(previous())) {
      i = skipRegex(source, i);
    } else if (/[0-9]/u.test(ch) || (ch === '.' && /[0-9]/u.test(source[i + 1] ?? ''))) {
      push('number', source.slice(i, skipNumber(source, i)), i);
      i = skipNumber(source, i);
    } else if (ch === '#' || isIdentifierStart(ch)) {
      const start = i;
      i += 1;
      while (i < source.length && isIdentifierPart(source[i])) i += 1;
      push(ch === '#' ? 'private' : 'word', source.slice(start, i), start);
    } else {
      const operator = PUNCTUATORS.find((candidate) => source.startsWith(candidate, i)) ?? ch;
      if (operator === '{') braceDepth += 1;
      if (operator === '}') braceDepth -= 1;
      push('punct', operator, i);
      i += operator.length;
    }
  }

  return tokens;
}

function lineOf(source, index) {
  let line = 1;
  for (let i = 0; i < index; i += 1) {
    if (source[i] === '\n') line += 1;
  }
  return line;
}

function skipString(source, start, quote) {
  let i = start + 1;
  while (i < source.length) {
    if (source[i] === '\\') i += 2;
    else if (source[i] === quote) return i + 1;
    else i += 1;
  }
  throw new SyntaxError(`unterminated string at offset ${start}`);
}

/** Skips template text, stopping after `${` or after the closing backtick. */
function skipTemplate(source, start, templateStack, braceDepth) {
  let i = start;
  while (i < source.length) {
    if (source[i] === '\\') {
      i += 2;
    } else if (source[i] === '`') {
      return i + 1;
    } else if (source[i] === '$' && source[i + 1] === '{') {
      templateStack.push(braceDepth);
      return i + 2;
    } else {
      i += 1;
    }
  }
  throw new SyntaxError(`unterminated template literal at offset ${start}`);
}

function skipRegex(source, start) {
  let i = start + 1;
  let inClass = false;
  while (i < source.length) {
    const ch = source[i];
    if (ch === '\\') i += 2;
    else if (ch === '\n') throw new SyntaxError(`unterminated regular expression at offset ${start}`);
    else if (ch === '[') {
      inClass = true;
      i += 1;
    } else if (ch === ']') {
      inClass = false;
      i += 1;
    } else if (ch === '/' && !inClass) {
      i += 1;
      while (i < source.length && isIdentifierPart(source[i])) i += 1;
      return i;
    } else {
      i += 1;
    }
  }
  throw new SyntaxError(`unterminated regular expression at offset ${start}`);
}

function skipNumber(source, start) {
  const isHexadecimal = /^0[xXbBoO]/u.test(source.slice(start, start + 2));
  let i = start;
  while (i < source.length && /[0-9a-zA-Z_.$]/u.test(source[i])) {
    const isExponent = !isHexadecimal && /[eE]/u.test(source[i]);
    i += 1;
    if (isExponent && /[+-]/u.test(source[i] ?? '')) i += 1;
  }
  return i;
}

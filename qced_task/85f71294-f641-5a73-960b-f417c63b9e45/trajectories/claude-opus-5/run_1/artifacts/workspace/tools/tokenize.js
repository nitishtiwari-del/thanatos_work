/* A small JavaScript tokenizer, enough for the checks `tools/lint.js` makes. */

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
  '{',
  '}',
  '(',
  ')',
  '[',
  ']',
  ';',
  ',',
  '<',
  '>',
  '+',
  '-',
  '*',
  '/',
  '%',
  '&',
  '|',
  '^',
  '!',
  '~',
  '?',
  ':',
  '=',
  '.',
  '#',
];

const NAME_START = /[\p{L}_$]/u;
const NAME_PART = /[\p{L}\p{N}_$]/u;

/* After these a slash starts a regular expression, not a division. */
const REGEX_BEFORE = new Set([
  'return',
  'typeof',
  'instanceof',
  'in',
  'of',
  'new',
  'delete',
  'void',
  'case',
  'do',
  'else',
  'yield',
  'await',
  'throw',
]);

function regexAllowed(previous) {
  if (previous === undefined) {
    return true;
  }
  if (previous.type === 'name') {
    return REGEX_BEFORE.has(previous.value);
  }
  if (previous.type === 'punct') {
    return !([')', ']', '++', '--'].includes(previous.value));
  }
  return false;
}

function readString(source, start) {
  const quote = source[start];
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

function readRegex(source, start) {
  let index = start + 1;
  let inClass = false;
  while (index < source.length) {
    const letter = source[index];
    if (letter === '\\') {
      index += 2;
      continue;
    }
    if (letter === '[') {
      inClass = true;
    } else if (letter === ']') {
      inClass = false;
    } else if (letter === '/' && !inClass) {
      index += 1;
      while (index < source.length && NAME_PART.test(source[index])) {
        index += 1;
      }
      return index;
    } else if (letter === '\n') {
      return index;
    }
    index += 1;
  }
  return index;
}

/**
 * Split `source` into tokens.
 *
 * Template literals are returned as a string token per text part and ordinary
 * tokens for everything inside `${...}`, so names used there are seen.
 */
export function tokenize(source) {
  const tokens = [];
  const templates = [];
  let index = source.startsWith('#!') ? source.indexOf('\n') + 1 : 0;
  let newlineBefore = true;
  const push = (type, value, start) => {
    tokens.push({ type, value, start, newlineBefore });
    newlineBefore = false;
  };
  while (index < source.length) {
    const letter = source[index];
    if (letter === '\n') {
      newlineBefore = true;
      index += 1;
      continue;
    }
    if (/\s/.test(letter)) {
      index += 1;
      continue;
    }
    if (letter === '/' && source[index + 1] === '/') {
      const end = source.indexOf('\n', index);
      index = end === -1 ? source.length : end;
      continue;
    }
    if (letter === '/' && source[index + 1] === '*') {
      const end = source.indexOf('*/', index);
      const stop = end === -1 ? source.length : end + 2;
      if (source.slice(index, stop).includes('\n')) {
        newlineBefore = true;
      }
      index = stop;
      continue;
    }
    if (letter === '"' || letter === "'") {
      const end = readString(source, index);
      push('string', source.slice(index, end), index);
      index = end;
      continue;
    }
    if (letter === '`' || (letter === '}' && templates.length > 0 && templates[templates.length - 1] === 0)) {
      if (letter === '}') {
        templates.pop();
      }
      let scan = index + 1;
      for (;;) {
        if (scan >= source.length) {
          break;
        }
        if (source[scan] === '\\') {
          scan += 2;
          continue;
        }
        if (source[scan] === '`') {
          scan += 1;
          break;
        }
        if (source[scan] === '$' && source[scan + 1] === '{') {
          templates.push(0);
          scan += 2;
          break;
        }
        scan += 1;
      }
      push('string', source.slice(index, scan), index);
      index = scan;
      continue;
    }
    if (letter === '/' && regexAllowed(tokens[tokens.length - 1])) {
      const end = readRegex(source, index);
      push('regex', source.slice(index, end), index);
      index = end;
      continue;
    }
    if (/[0-9]/.test(letter)) {
      let end = index;
      while (end < source.length && /[0-9a-fA-FxXoObBnN._+-]/.test(source[end])) {
        if ('+-'.includes(source[end]) && !'eE'.includes(source[end - 1])) {
          break;
        }
        end += 1;
      }
      push('number', source.slice(index, end), index);
      index = end;
      continue;
    }
    if (NAME_START.test(letter)) {
      let end = index;
      while (end < source.length && NAME_PART.test(source[end])) {
        end += 1;
      }
      push('name', source.slice(index, end), index);
      index = end;
      continue;
    }
    const punctuator = PUNCTUATORS.find((candidate) => source.startsWith(candidate, index));
    if (punctuator === undefined) {
      index += 1;
      continue;
    }
    if (templates.length > 0) {
      if (punctuator === '{') {
        templates[templates.length - 1] += 1;
      } else if (punctuator === '}') {
        templates[templates.length - 1] -= 1;
      }
    }
    push('punct', punctuator, index);
    index += punctuator.length;
  }
  return tokens;
}

/** The line `offset` falls on, counting from one. */
export function lineOf(source, offset) {
  return source.slice(0, offset).split('\n').length;
}

/**
 * `java.lang.String.replaceAll` for a literal pattern. The replacement string
 * is not literal in Java: `\` escapes and `$` group references are expanded,
 * and malformed ones raise the exceptions reproduced here.
 */

import { IllegalArgumentException, IndexOutOfBoundsException } from './exceptions.js';

const isAsciiAlphanumeric = (c) => /^[0-9A-Za-z]$/.test(c);

/** `Matcher.appendReplacement` for a pattern with no capturing groups. */
function expandReplacement(replacement, matched) {
  let result = '';
  let cursor = 0;
  while (cursor < replacement.length) {
    const c = replacement.charAt(cursor);
    if (c === '\\') {
      cursor++;
      if (cursor === replacement.length) {
        throw new IllegalArgumentException('character to be escaped is missing');
      }
      result += replacement.charAt(cursor++);
    } else if (c === '$') {
      cursor++;
      if (cursor === replacement.length) {
        throw new IllegalArgumentException('Illegal group reference: group index is missing');
      }
      let nextChar = replacement.charAt(cursor);
      if (nextChar === '{') {
        cursor++;
        let name = '';
        while (cursor < replacement.length) {
          nextChar = replacement.charAt(cursor);
          if (!isAsciiAlphanumeric(nextChar)) break;
          name += nextChar;
          cursor++;
        }
        if (name.length === 0) {
          throw new IllegalArgumentException('named capturing group has 0 length name');
        }
        if (nextChar !== '}') {
          throw new IllegalArgumentException("named capturing group is missing trailing '}'");
        }
        if (/^[0-9]$/.test(name.charAt(0))) {
          throw new IllegalArgumentException(
            `capturing group name {${name}} starts with digit character`,
          );
        }
        throw new IllegalArgumentException(`No group with name {${name}}`);
      }
      const refNum = nextChar.charCodeAt(0) - 0x30;
      if (refNum < 0 || refNum > 9) throw new IllegalArgumentException('Illegal group reference');
      cursor++;
      if (refNum > 0) throw new IndexOutOfBoundsException(`No group ${refNum}`);
      result += matched;
    } else {
      result += c;
      cursor++;
    }
  }
  return result;
}

/** `text.replaceAll(literalPattern, replacement)`. */
function replaceAllLiteralPattern(text, literalPattern, replacement) {
  let result = '';
  let index = 0;
  for (;;) {
    const found = text.indexOf(literalPattern, index);
    if (found < 0) break;
    result += text.substring(index, found) + expandReplacement(replacement, literalPattern);
    index = found + literalPattern.length;
  }
  return result + text.substring(index);
}

export { replaceAllLiteralPattern, expandReplacement };

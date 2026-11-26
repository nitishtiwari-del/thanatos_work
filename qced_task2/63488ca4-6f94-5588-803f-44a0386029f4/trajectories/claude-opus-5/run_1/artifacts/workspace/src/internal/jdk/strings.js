/**
 * Java `String` operations and `Character` predicates, on UTF-16 code units.
 */

import { StringIndexOutOfBoundsException, NumberFormatException } from "./exceptions.js";

/** Java's `String.trim()`: drops leading and trailing code units <= U+0020. */
export function trim(s) {
  let start = 0;
  let end = s.length;
  while (start < end && s.charCodeAt(start) <= 0x20) {
    start++;
  }
  while (start < end && s.charCodeAt(end - 1) <= 0x20) {
    end--;
  }
  return start > 0 || end < s.length ? s.slice(start, end) : s;
}

/** Java's `String.substring(begin, end)`, including its bounds check. */
export function substring(s, begin, end = s.length) {
  if (begin < 0 || begin > end || end > s.length) {
    throw new StringIndexOutOfBoundsException(
      `begin ${begin}, end ${end}, length ${s.length}`,
    );
  }
  return s.slice(begin, end);
}

/** Java's `Character.isWhitespace(char)`, which `\p{javaWhitespace}` matches. */
export function isWhitespace(code) {
  return (
    (code >= 0x09 && code <= 0x0d) ||
    (code >= 0x1c && code <= 0x1f) ||
    code === 0x20 ||
    code === 0x1680 ||
    (code >= 0x2000 && code <= 0x2006) ||
    (code >= 0x2008 && code <= 0x200a) ||
    code === 0x2028 ||
    code === 0x2029 ||
    code === 0x205f ||
    code === 0x3000
  );
}

/** Java's `Character.isSpaceChar(char)`: the Zs, Zl and Zp categories. */
export function isSpaceChar(code) {
  return (
    code === 0x20 ||
    code === 0xa0 ||
    code === 0x1680 ||
    (code >= 0x2000 && code <= 0x200a) ||
    code === 0x2028 ||
    code === 0x2029 ||
    code === 0x202f ||
    code === 0x205f ||
    code === 0x3000
  );
}

/** Java's `Character.isISOControl(char)`. */
export function isISOControl(code) {
  return code <= 0x1f || (code >= 0x7f && code <= 0x9f);
}

/** Java's `Character.isSurrogate(char)`. */
export function isSurrogate(code) {
  return code >= 0xd800 && code <= 0xdfff;
}

/**
 * Whether Java's `$` (without MULTILINE) matches at index `i` of `s`: at the end
 * of the input, or just before a line terminator that ends the input.
 */
export function matchesDollar(s, i) {
  const end = s.length;
  if (i === end) {
    return true;
  }
  if (i === end - 2) {
    return s.charCodeAt(i) === 0x0d && s.charCodeAt(i + 1) === 0x0a;
  }
  if (i !== end - 1) {
    return false;
  }
  const c = s.charCodeAt(i);
  if (c === 0x0a) {
    return i === 0 || s.charCodeAt(i - 1) !== 0x0d;
  }
  return c === 0x0d || c === 0x85 || c === 0x2028 || c === 0x2029;
}

/** Java's `replaceFirst` for the regex `<literal>$`, with an empty replacement. */
export function removeFirstBeforeEnd(s, literal) {
  for (let i = 0; i + literal.length <= s.length; i++) {
    if (s.startsWith(literal, i) && matchesDollar(s, i + literal.length)) {
      return s.slice(0, i) + s.slice(i + literal.length);
    }
  }
  return s;
}

/** Java's `replaceFirst` for the regex `^<prefix>`. */
export function replaceFirstPrefix(s, prefix, replacement) {
  return s.startsWith(prefix) ? replacement + s.slice(prefix.length) : s;
}

/** Java's `String.replaceAll` for a literal target and replacement. */
export function replaceAllLiteral(s, target, replacement) {
  return s.split(target).join(replacement);
}

/** Java's `Integer.parseInt(CharSequence, begin, end, 10)`. */
export function parseInt10(s, begin, end) {
  if (begin >= end) {
    throw new NumberFormatException("");
  }
  const limit = -2147483647;
  const multmin = Math.trunc(limit / 10);
  let result = 0;
  let i = begin;
  while (i < end) {
    const digit = digitOf(s.charCodeAt(i));
    if (digit < 0 || result < multmin) {
      throw NumberFormatException.forCharSequence(s, begin, end, i);
    }
    result *= 10;
    if (result < limit + digit) {
      throw NumberFormatException.forCharSequence(s, begin, end, i);
    }
    i++;
    result -= digit;
  }
  return -result;
}

function digitOf(code) {
  return code >= 0x30 && code <= 0x39 ? code - 0x30 : -1;
}

/** Whether the string holds an unpaired UTF-16 surrogate. */
export function hasUnpairedSurrogate(s) {
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c >= 0xd800 && c <= 0xdbff) {
      const next = i + 1 < s.length ? s.charCodeAt(i + 1) : 0;
      if (next < 0xdc00 || next > 0xdfff) {
        return true;
      }
      i++;
    } else if (c >= 0xdc00 && c <= 0xdfff) {
      return true;
    }
  }
  return false;
}

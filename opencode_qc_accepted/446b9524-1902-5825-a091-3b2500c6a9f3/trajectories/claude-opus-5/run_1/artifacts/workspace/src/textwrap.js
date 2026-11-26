'use strict';

const { PyError } = require('./pyerror');

const WHITESPACE = ' \t\n\v\f\r';

/**
 * textwrap.TextWrapper._split(): whitespace runs and (possibly hyphenated)
 * words, in the order they appear.
 */
function split(text) {
  const chunks = [];
  let index = 0;
  while (index < text.length) {
    const start = index;
    const isSpace = WHITESPACE.includes(text[index]);
    while (index < text.length && WHITESPACE.includes(text[index]) === isSpace) {
      index += 1;
    }
    if (isSpace) {
      chunks.push(text.slice(start, index));
    } else {
      chunks.push(...splitWord(text.slice(start, index)));
    }
  }
  return chunks;
}

const LETTER = /[^\d\W]/u;

/** Split a whitespace free run on its hyphens, as break_on_hyphens does. */
function splitWord(word) {
  const parts = [];
  let start = 0;
  for (let i = 1; i < word.length - 1; i += 1) {
    if (word[i] !== '-') continue;
    // "...xx-" followed by "x-?x", where x is a letter
    const left = word.slice(start, i);
    if (left.length < 2) continue;
    if (!LETTER.test(left[left.length - 1]) || !LETTER.test(left[left.length - 2])) {
      continue;
    }
    const tail = word.slice(i + 1);
    if (!/^[^\d\W]-?[^\d\W]/u.test(tail)) continue;
    parts.push(word.slice(start, i + 1));
    start = i + 1;
  }
  parts.push(word.slice(start));
  return parts.filter((part) => part !== '');
}

function handleLongWord(reversedChunks, curLine, curLen, width) {
  const spaceLeft = width < 1 ? 1 : width - curLen;
  const chunk = reversedChunks[reversedChunks.length - 1];
  let end = spaceLeft;
  if (chunk.length > spaceLeft) {
    const hyphen = chunk.lastIndexOf('-', spaceLeft - 1);
    if (hyphen > 0 && [...chunk.slice(0, hyphen)].some((c) => c !== '-')) {
      end = hyphen + 1;
    }
  }
  curLine.push(chunk.slice(0, end));
  reversedChunks[reversedChunks.length - 1] = chunk.slice(end);
}

/** textwrap.wrap() with the default options. */
function wrap(text, width) {
  if (width <= 0) {
    throw new PyError('ValueError', `invalid width ${width} (must be > 0)`);
  }
  const chunks = split(text).reverse();
  const lines = [];
  while (chunks.length) {
    const curLine = [];
    let curLen = 0;
    if (chunks[chunks.length - 1].trim() === '' && lines.length) chunks.pop();
    while (chunks.length) {
      const length = chunks[chunks.length - 1].length;
      if (curLen + length <= width) {
        curLine.push(chunks.pop());
        curLen += length;
      } else break;
    }
    if (chunks.length && chunks[chunks.length - 1].length > width) {
      handleLongWord(chunks, curLine, curLen, width);
      curLen = curLine.reduce((total, part) => total + part.length, 0);
    }
    if (curLine.length && curLine[curLine.length - 1].trim() === '') {
      curLen -= curLine[curLine.length - 1].length;
      curLine.pop();
    }
    if (curLine.length) lines.push(curLine.join(''));
  }
  return lines;
}

module.exports = { wrap };

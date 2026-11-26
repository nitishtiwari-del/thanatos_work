/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

/** Segmenter splitting a text into its extended grapheme clusters. */
const SEGMENTER = new Intl.Segmenter('en', { granularity: 'grapheme' });

/**
 * The extended grapheme clusters of a text.
 *
 * @param {string} text
 * @returns {string[]}
 */
export function graphemes(text) {
  return [...SEGMENTER.segment(text)].map((cluster) => cluster.segment);
}

/**
 * Characters Rust's `char::is_whitespace` reports, the Unicode White_Space set.
 */
export const WHITE_SPACE = new Set([
  '\u0009',
  '\u000a',
  '\u000b',
  '\u000c',
  '\u000d',
  '\u0020',
  '\u0085',
  '\u00a0',
  '\u1680',
  '\u2000',
  '\u2001',
  '\u2002',
  '\u2003',
  '\u2004',
  '\u2005',
  '\u2006',
  '\u2007',
  '\u2008',
  '\u2009',
  '\u200a',
  '\u2028',
  '\u2029',
  '\u202f',
  '\u205f',
  '\u3000',
]);

/**
 * Whether a character is white space, the way Rust's `char::is_whitespace`
 * reports it.
 *
 * @param {string} char
 * @returns {boolean}
 */
export function isWhitespace(char) {
  return WHITE_SPACE.has(char);
}

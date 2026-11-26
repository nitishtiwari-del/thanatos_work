/* Unicode helpers shared by the evaluator, the history and the line editor. */

/* The Unicode White_Space characters, the set Rust's `str::trim` strips and
 * `char::is_whitespace` reports. */
const WHITE_SPACE = new Set([
  '\u0009', '\u000a', '\u000b', '\u000c', '\u000d', '\u0020', '\u0085', '\u00a0',
  '\u1680', '\u2000', '\u2001', '\u2002', '\u2003', '\u2004', '\u2005', '\u2006',
  '\u2007', '\u2008', '\u2009', '\u200a', '\u2028', '\u2029', '\u202f', '\u205f',
  '\u3000',
]);

/** Is `letter` a Unicode White_Space character? */
export function isWhiteSpace(letter) {
  return WHITE_SPACE.has(letter);
}

const SEGMENTER = new Intl.Segmenter('en', { granularity: 'grapheme' });

/** Split `text` into extended grapheme clusters. */
export function graphemes(text) {
  return [...SEGMENTER.segment(text)].map((segment) => segment.segment);
}

/** The number of terminal columns a single grapheme cluster occupies. */
export function clusterWidth(cluster) {
  const code = cluster.codePointAt(0);
  if (code < 0x20 || (code >= 0x7f && code < 0xa0)) {
    return 0;
  }
  return isWide(code) ? 2 : 1;
}

/* East Asian Wide and Fullwidth ranges, enough for the characters eva shows. */
const WIDE_RANGES = [
  [0x1100, 0x115f],
  [0x2e80, 0x303e],
  [0x3041, 0x33ff],
  [0x3400, 0x4dbf],
  [0x4e00, 0x9fff],
  [0xa000, 0xa4cf],
  [0xac00, 0xd7a3],
  [0xf900, 0xfaff],
  [0xfe30, 0xfe6f],
  [0xff01, 0xff60],
  [0xffe0, 0xffe6],
  [0x1f300, 0x1f64f],
  [0x1f900, 0x1f9ff],
  [0x20000, 0x2fffd],
  [0x30000, 0x3fffd],
];

function isWide(code) {
  return WIDE_RANGES.some(([low, high]) => code >= low && code <= high);
}

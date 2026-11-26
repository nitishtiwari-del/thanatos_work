/* The syntax highlighting of the line editor, as eva's readline helper does
 * it: operators magenta, constants yellow, functions blue, a failing line red
 * and the history hint grey. */

import fs from 'node:fs';

import { CalcError } from './error.js';
import { CONSTANTS, FUNCTIONS } from './lex.js';
import { evalExpr } from './index.js';

const MAGENTA = '\u001b[35m';
const YELLOW = '\u001b[33m';
const BLUE = '\u001b[34m';
const CYAN = '\u001b[36m';
const RED = '\u001b[31m';
const GREY = '\u001b[90m';
const RESET = '\u001b[0m';

/* The original's character class is a range from `+` to `/`, so it also
 * covers commas and full stops. */
const OPERATOR = /[+,\-./*%^!]/g;
const TRAILER = '(?:(?:\\x1b\\[35m)?(?:[+,\\-./*%^! ]|$))';

const RUST_FLOAT = /^[+-]?(?:inf|infinity|nan|(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][+-]?[0-9]+)?)$/;

/** Rust `str::parse::<f64>()` of a whole string, `null` when it is no float. */
function parseFloatOrNull(text) {
  return RUST_FLOAT.test(text) ? Number(text) : null;
}

/** The previous answer the highlighter finds in `path`, or `null`. */
export function previousAnswerOf(path) {
  let text;
  try {
    text = fs.readFileSync(path, 'utf8');
  } catch (error) {
    if (error.errno === undefined) {
      throw error;
    }
    /* The helper creates the file when it is missing. */
    return null;
  }
  const lines = text.split('\n');
  if (lines[lines.length - 1] === '') {
    lines.pop();
  }
  return lines.length === 0 ? null : parseFloatOrNull(lines[lines.length - 1]);
}

/** Colour `line` the way the original's highlighter does. */
export function highlight(line, { ctx, fix, prevAns }) {
  try {
    evalExpr(ctx, fix, line, prevAns);
  } catch (error) {
    if (!(error instanceof CalcError)) {
      throw error;
    }
    if (error.kind === 'Help') {
      return line.replaceAll('help', `${CYAN}help${RESET}`);
    }
    return `${RED}${line}${RESET}`;
  }
  let coloured = line.replace(OPERATOR, (match) => `${MAGENTA}${match}${RESET}`);
  for (const constant of CONSTANTS.keys()) {
    coloured = coloured.replace(
      new RegExp(`(${constant})(${TRAILER})`, 'g'),
      `${YELLOW}$1${RESET}$2`,
    );
  }
  for (const name of FUNCTIONS.keys()) {
    coloured = coloured.replace(new RegExp(`(${name})((?:\\(|$))`, 'g'), `${BLUE}$1${RESET}$2`);
  }
  return coloured;
}

/** Colour the history hint shown after the cursor. */
export function highlightHint(hint) {
  return `${GREY}${hint}${RESET}`;
}

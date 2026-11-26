// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The styling of help and error output.
 *
 * The command-line library decides whether to emit ANSI escape sequences from
 * the environment: `NO_COLOR` disables them, `CLICOLOR_FORCE` enables them even
 * for a pipe, `CLICOLOR=0` disables them, and otherwise they are only used for
 * a terminal that is not `TERM=dumb`.
 */

const RESET = '\x1b[0m';
const BOLD = '\x1b[1m';
const UNDERLINE = '\x1b[4m';
const RED = '\x1b[31m';
const GREEN = '\x1b[32m';
const YELLOW = '\x1b[33m';

/**
 * @param {string|undefined} value
 * @returns {boolean}
 */
function nonEmpty(value) {
  return value !== undefined && value !== '';
}

/**
 * Whether help and error output should carry ANSI escape sequences.
 *
 * @param {Record<string, string|undefined>} env
 * @param {boolean} isTerminal
 * @returns {boolean}
 */
export function useColor(env, isTerminal) {
  if (nonEmpty(env.NO_COLOR)) {
    return false;
  }
  if (nonEmpty(env.CLICOLOR_FORCE)) {
    return true;
  }
  if (env.CLICOLOR === '0') {
    return false;
  }
  return isTerminal && env.TERM !== 'dumb';
}

/** The set of styles used when laying out help and error messages. */
export class Styles {
  /**
   * @param {boolean} colored
   */
  constructor(colored) {
    /** @type {boolean} */
    this.colored = colored;
  }

  /**
   * @param {Record<string, string|undefined>} env
   * @param {boolean} isTerminal
   * @returns {Styles}
   */
  static forStream(env, isTerminal) {
    return new Styles(useColor(env, isTerminal));
  }

  /** @returns {Styles} styles that never emit escape sequences */
  static plain() {
    return new Styles(false);
  }

  /**
   * @param {string} prefix
   * @param {string} text
   * @returns {string}
   */
  wrap(prefix, text) {
    return this.colored ? `${prefix}${text}${RESET}` : text;
  }

  /**
   * @param {string} text
   * @returns {string} a section heading
   */
  header(text) {
    return this.wrap(BOLD + UNDERLINE, text);
  }

  /**
   * @param {string} text
   * @returns {string} something to type verbatim
   */
  literal(text) {
    return this.wrap(BOLD, text);
  }

  /**
   * @param {string} text
   * @returns {string} a placeholder for a value
   */
  placeholder(text) {
    return text;
  }

  /**
   * @param {string} text
   * @returns {string} an accepted value
   */
  valid(text) {
    return this.wrap(GREEN, text);
  }

  /**
   * @param {string} text
   * @returns {string} a rejected value
   */
  invalid(text) {
    return this.wrap(YELLOW, text);
  }

  /**
   * @param {string} text
   * @returns {string} the `error:` marker
   */
  error(text) {
    return this.wrap(BOLD + RED, text);
  }
}

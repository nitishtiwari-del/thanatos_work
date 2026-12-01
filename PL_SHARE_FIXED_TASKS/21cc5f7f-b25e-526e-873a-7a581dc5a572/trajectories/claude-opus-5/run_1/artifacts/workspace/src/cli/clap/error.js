// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The errors the command-line library reports, and their rendering.
 *
 * Every message follows the same shape: the error itself, an optional block of
 * context lines indented by two spaces, any number of tips separated by blank
 * lines, the usage string and the closing hint.
 */

/** The kinds of outcome that stop argument parsing. */
export const ErrorKind = Object.freeze({
  InvalidValue: 'InvalidValue',
  UnknownArgument: 'UnknownArgument',
  InvalidSubcommand: 'InvalidSubcommand',
  TooManyValues: 'TooManyValues',
  MissingRequiredArgument: 'MissingRequiredArgument',
  MissingSubcommand: 'MissingSubcommand',
  ArgumentConflict: 'ArgumentConflict',
  DisplayHelp: 'DisplayHelp',
  DisplayHelpOnMissingArgumentOrSubcommand: 'DisplayHelpOnMissingArgumentOrSubcommand',
  DisplayVersion: 'DisplayVersion',
});

/** @typedef {((styles: import('./styles.js').Styles) => string)|null} UsageSource */

/**
 * @typedef {object} ErrorBody
 * @property {string} message the first line, after the `error:` marker
 * @property {string[]} [contextLines] lines indented by two spaces
 * @property {string[]} [tips] hints, each preceded by a blank line
 * @property {UsageSource} [usage] a renderer for the usage string
 */

/** An error raised while parsing the command line. */
export class ClapError extends Error {
  /**
   * @param {string} kind one of the {@link ErrorKind} values
   * @param {(styles: import('./styles.js').Styles) => string} renderWith
   */
  constructor(kind, renderWith) {
    super(kind);
    this.name = 'ClapError';
    /** @type {string} */
    this.kind = kind;
    /** @type {(styles: import('./styles.js').Styles) => string} */
    this.renderWith = renderWith;
  }

  /** @returns {number} the process exit code */
  exitCode() {
    return this.kind === ErrorKind.DisplayHelp || this.kind === ErrorKind.DisplayVersion ? 0 : 2;
  }

  /** @returns {boolean} whether the message belongs on standard error */
  useStderr() {
    return this.exitCode() !== 0;
  }

  /**
   * @param {import('./styles.js').Styles} styles
   * @returns {string} the rendered message, including its trailing newline
   */
  render(styles) {
    return this.renderWith(styles);
  }
}

/**
 * Lay out an error message.
 *
 * @param {import('./styles.js').Styles} styles
 * @param {ErrorBody} body
 * @returns {string}
 */
function formatError(styles, body) {
  let out = `${styles.error('error:')} ${body.message}\n`;
  for (const line of body.contextLines ?? []) {
    out += `  ${line}\n`;
  }
  for (const tip of body.tips ?? []) {
    out += `\n  ${styles.valid('tip:')} ${tip}\n`;
  }
  if (body.usage !== undefined && body.usage !== null) {
    out += `\n${styles.header('Usage:')} ${body.usage(styles)}\n`;
  }
  out += `\nFor more information, try '${styles.literal('--help')}'.\n`;
  return out;
}

/**
 * @param {string[]|null} possibleValues
 * @param {import('./styles.js').Styles} styles
 * @returns {string[]} the context lines describing the accepted values
 */
function possibleValuesContext(possibleValues, styles) {
  if (possibleValues === null) {
    return [];
  }
  const values = possibleValues.map((value) => styles.valid(value)).join(', ');
  return [`[possible values: ${values}]`];
}

/**
 * `error: invalid value '…' for '…'`
 *
 * @param {string} badValue
 * @param {import('./arg.js').Arg} arg
 * @param {string[]} suggestions ordered from least to most similar
 * @returns {ClapError}
 */
export function invalidValue(badValue, arg, suggestions) {
  const best = suggestions[suggestions.length - 1];
  return new ClapError(ErrorKind.InvalidValue, (styles) =>
    formatError(styles, {
      message:
        `invalid value '${styles.invalid(badValue)}' for ` +
        `'${styles.literal(arg.stylized())}'`,
      contextLines: possibleValuesContext(arg.possibleValues, styles),
      tips: best === undefined ? [] : [`a similar value exists: '${styles.valid(best)}'`],
    }),
  );
}

/**
 * `error: a value is required for '…' but none was supplied`
 *
 * @param {import('./arg.js').Arg} arg
 * @returns {ClapError}
 */
export function emptyValue(arg) {
  return new ClapError(ErrorKind.InvalidValue, (styles) =>
    formatError(styles, {
      message: `a value is required for '${styles.invalid(arg.stylized())}' but none was supplied`,
      contextLines: possibleValuesContext(arg.possibleValues, styles),
    }),
  );
}

/**
 * `error: unexpected argument '…' found`
 *
 * @param {string} badArg
 * @param {{escapedSubcommand?: string, subcommandFlag?: string, suggestedArg?: string, trailingArg?: boolean, usage?: UsageSource}} details
 * @returns {ClapError}
 */
export function unknownArgument(badArg, details) {
  return new ClapError(ErrorKind.UnknownArgument, (styles) => {
    /** @type {string[]} */
    const tips = [];
    if (details.escapedSubcommand !== undefined) {
      tips.push(
        `subcommand '${styles.valid(details.escapedSubcommand)}' exists; to use it, ` +
          `remove the '${styles.invalid('--')}' before it`,
      );
    } else if (details.subcommandFlag !== undefined) {
      tips.push(`'${styles.valid(details.subcommandFlag)}' exists`);
    } else if (details.suggestedArg !== undefined) {
      tips.push(`a similar argument exists: '${styles.valid(details.suggestedArg)}'`);
    } else if (details.trailingArg) {
      tips.push(
        `to pass '${styles.invalid(badArg)}' as a value, use '${styles.valid(`-- ${badArg}`)}'`,
      );
    }
    return formatError(styles, {
      message: `unexpected argument '${styles.invalid(badArg)}' found`,
      tips,
      usage: details.usage,
    });
  });
}

/**
 * `error: unexpected value '…' for '…' found; no more were expected`
 *
 * @param {string} badValue
 * @param {import('./arg.js').Arg} arg
 * @param {UsageSource} usage
 * @returns {ClapError}
 */
export function tooManyValues(badValue, arg, usage) {
  return new ClapError(ErrorKind.TooManyValues, (styles) =>
    formatError(styles, {
      message:
        `unexpected value '${styles.invalid(badValue)}' for ` +
        `'${styles.literal(arg.stylized())}' found; no more were expected`,
      usage,
    }),
  );
}

/**
 * `error: the argument '…' cannot be used multiple times`
 *
 * @param {import('./arg.js').Arg} arg
 * @param {UsageSource} usage
 * @returns {ClapError}
 */
export function unexpectedMultipleUsage(arg, usage) {
  return new ClapError(ErrorKind.ArgumentConflict, (styles) =>
    formatError(styles, {
      message: `the argument '${styles.invalid(arg.stylized())}' cannot be used multiple times`,
      usage,
    }),
  );
}

/**
 * `error: unrecognized subcommand '…'`
 *
 * @param {string} subcommand
 * @param {string[]} suggestions ordered from least to most similar
 * @param {UsageSource} usage
 * @returns {ClapError}
 */
export function invalidSubcommand(subcommand, suggestions, usage) {
  return new ClapError(ErrorKind.InvalidSubcommand, (styles) => {
    /** @type {string[]} */
    const tips = [];
    if (suggestions.length === 1) {
      tips.push(`a similar subcommand exists: '${styles.valid(suggestions[0])}'`);
    } else if (suggestions.length > 1) {
      const names = suggestions.map((name) => `'${styles.valid(name)}'`).join(', ');
      tips.push(`some similar subcommands exist: ${names}`);
    }
    return formatError(styles, {
      message: `unrecognized subcommand '${styles.invalid(subcommand)}'`,
      tips,
      usage,
    });
  });
}

/**
 * `error: the following required arguments were not provided:`
 *
 * @param {string[]} missing the rendered arguments that are missing
 * @param {UsageSource} usage
 * @returns {ClapError}
 */
export function missingRequiredArgument(missing, usage) {
  return new ClapError(ErrorKind.MissingRequiredArgument, (styles) =>
    formatError(styles, {
      message: 'the following required arguments were not provided:',
      contextLines: missing.map((arg) => styles.valid(arg)),
      usage,
    }),
  );
}

/**
 * `error: '…' requires a subcommand but one was not provided`
 *
 * @param {string} name
 * @param {string[]} subcommands
 * @param {UsageSource} usage
 * @returns {ClapError}
 */
export function missingSubcommand(name, subcommands, usage) {
  return new ClapError(ErrorKind.MissingSubcommand, (styles) =>
    formatError(styles, {
      message: `'${styles.invalid(name)}' requires a subcommand but one was not provided`,
      contextLines: [
        `[subcommands: ${subcommands.map((sub) => styles.valid(sub)).join(', ')}]`,
      ],
      usage,
    }),
  );
}

/**
 * The help page, printed because it was asked for.
 *
 * @param {(styles: import('./styles.js').Styles) => string} help
 * @returns {ClapError}
 */
export function displayHelp(help) {
  return new ClapError(ErrorKind.DisplayHelp, help);
}

/**
 * The help page, printed because the command was called without arguments.
 *
 * @param {(styles: import('./styles.js').Styles) => string} help
 * @returns {ClapError}
 */
export function displayHelpError(help) {
  return new ClapError(ErrorKind.DisplayHelpOnMissingArgumentOrSubcommand, help);
}

/**
 * The version string.
 *
 * @param {string} version
 * @returns {ClapError}
 */
export function displayVersion(version) {
  return new ClapError(ErrorKind.DisplayVersion, () => version);
}

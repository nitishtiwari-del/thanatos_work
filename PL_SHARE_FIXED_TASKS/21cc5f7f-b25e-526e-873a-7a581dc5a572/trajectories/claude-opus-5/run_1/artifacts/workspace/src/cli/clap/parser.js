// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The command-line parser: it turns `process.argv` into {@link ArgMatches} and
 * raises the same {@link ClapError}s as the library the original uses.
 *
 * Values are collected into a pending slot and only checked against the
 * accepted values once the next argument starts or the command line ends. That
 * laziness is observable: an argument that is attached with `=` is rejected
 * right away, while a detached one is forgotten when a later token turns out to
 * be an unknown argument.
 */

import { ArgAction } from './arg.js';
import * as errors from './error.js';
import { renderHelp } from './help.js';
import { didYouMean } from './suggestions.js';
import { helpUsage, smartUsage } from './usage.js';

/** The values collected for a command and its subcommand. */
export class ArgMatches {
  constructor() {
    /** @type {Map<string, string[]>} */
    this.values = new Map();
    /** @type {Set<string>} */
    this.flags = new Set();
    /** The ids the user supplied, in the order they appeared. @type {Set<string>} */
    this.fromCommandLine = new Set();
    /** @type {string|null} */
    this.subcommandName = null;
    /** @type {ArgMatches|null} */
    this.subcommandMatches = null;
  }

  /**
   * @param {string} id
   * @returns {string|undefined} the single value of an argument
   */
  getOne(id) {
    return this.values.get(id)?.[0];
  }

  /**
   * @param {string} id
   * @returns {string[]|undefined} every value of an argument
   */
  getMany(id) {
    return this.values.get(id);
  }

  /**
   * @param {string} id
   * @returns {boolean} whether a flag was set
   */
  getFlag(id) {
    return this.flags.has(id);
  }

  /** @returns {boolean} whether the user supplied any argument */
  hasUserValues() {
    return this.fromCommandLine.size > 0;
  }
}

/**
 * @param {string} token
 * @returns {boolean}
 */
function isLongToken(token) {
  return token.startsWith('--') && token.length > 2;
}

/**
 * @param {string} token
 * @returns {boolean}
 */
function isShortToken(token) {
  return token.startsWith('-') && token.length > 1 && !token.startsWith('--');
}

/** Parses the arguments of a single command, recursing into its subcommands. */
class CommandParser {
  /**
   * @param {import('./command.js').Command} cmd
   * @param {Record<string, string|undefined>} env
   */
  constructor(cmd, env) {
    this.cmd = cmd;
    this.env = env;
    this.matches = new ArgMatches();
    /**
     * The argument whose values have been collected but not checked yet.
     *
     * @type {{arg: import('./arg.js').Arg, values: string[]}|null}
     */
    this.pending = null;
    /**
     * The option that still expects a value in a following token.
     *
     * @type {import('./arg.js').Arg|null}
     */
    this.expectingValue = null;
    this.trailingValues = false;
    this.positionalCounter = 1;
  }

  /**
   * @param {string[]} tokens
   * @param {number} start
   * @returns {ArgMatches}
   */
  parse(tokens, start) {
    let index = start;
    /** @type {{subcommand: import('./command.js').Command, at: number}|null} */
    let found = null;

    while (index < tokens.length) {
      const token = tokens[index];
      index += 1;

      if (this.cmd.collectsAllArgs) {
        this.addPositional(token);
        continue;
      }

      if (!this.trailingValues) {
        if (token === '--') {
          this.trailingValues = true;
          continue;
        }
        if (isLongToken(token)) {
          this.parseLong(token, tokens.slice(index));
          continue;
        }
        if (isShortToken(token)) {
          this.parseShort(token);
          continue;
        }
      }

      if (this.expectingValue !== null && this.pending !== null) {
        // Every option of pastel takes exactly one value, so the option is
        // satisfied by this token.
        this.expectingValue = null;
        this.pending.values.push(token);
        continue;
      }

      if (!this.trailingValues) {
        const subcommand = this.cmd.findSubcommand(token);
        if (subcommand !== null) {
          found = { subcommand, at: index };
          break;
        }
      }

      this.addPositional(token);
    }

    // The subcommand is parsed before this command is finished, so an error in
    // the subcommand is reported first.
    if (found !== null) {
      this.matches.subcommandName = found.subcommand.name;
      this.matches.subcommandMatches = new CommandParser(found.subcommand, this.env).parse(
        tokens,
        found.at,
      );
      if (found.subcommand.name === 'help' && !this.cmd.helpSubcommandDisabled) {
        throw this.helpSubcommandError(
          this.matches.subcommandMatches.getMany('subcommand') ?? [],
        );
      }
    }

    this.resolvePending();
    this.addDefaults();
    this.validate();

    return this.matches;
  }

  /**
   * Complete an argument: reject a missing or repeated value, record that the
   * argument was supplied and store its values.
   *
   * @param {import('./arg.js').Arg} arg
   * @param {string[]} values
   */
  resolveArg(arg, values) {
    if (arg.takesValue() && values.length === 0) {
      throw errors.emptyValue(arg);
    }
    if (arg.actionKind !== ArgAction.Append && this.matches.fromCommandLine.has(arg.id)) {
      throw errors.unexpectedMultipleUsage(arg, (styles) => helpUsage(this.cmd, styles));
    }
    this.matches.fromCommandLine.add(arg.id);

    if (arg.actionKind === ArgAction.SetTrue) {
      this.matches.flags.add(arg.id);
      return;
    }
    for (const value of values) {
      this.storeValue(arg, value);
    }
  }

  /**
   * Store a value, checking it against the accepted values.
   *
   * @param {import('./arg.js').Arg} arg
   * @param {string} value
   */
  storeValue(arg, value) {
    if (arg.possibleValues !== null) {
      const matched = arg.possibleValues.some((candidate) =>
        arg.ignoresCase ? candidate.toLowerCase() === value.toLowerCase() : candidate === value,
      );
      if (!matched) {
        throw errors.invalidValue(value, arg, didYouMean(value, arg.possibleValues));
      }
    }

    const existing = this.matches.values.get(arg.id);
    if (existing === undefined || arg.actionKind !== ArgAction.Append) {
      this.matches.values.set(arg.id, [value]);
    } else {
      existing.push(value);
    }
  }

  /** Check and store the values that were collected for the pending argument. */
  resolvePending() {
    const pending = this.pending;
    if (pending === null) {
      return;
    }
    this.pending = null;
    this.expectingValue = null;
    this.resolveArg(pending.arg, pending.values);
  }

  /**
   * Resolve the pending argument but drop its error: an unknown argument is
   * reported instead of whatever was wrong with the argument before it.
   */
  resolvePendingQuietly() {
    try {
      this.resolvePending();
    } catch (error) {
      if (!(error instanceof errors.ClapError)) {
        throw error;
      }
    }
  }

  /**
   * React to an argument that was found on the command line.
   *
   * @param {import('./arg.js').Arg} arg
   * @param {string|null} attachedValue
   * @param {boolean} isLong
   */
  react(arg, attachedValue, isLong) {
    this.resolvePending();

    switch (arg.actionKind) {
      case ArgAction.Help:
        throw errors.displayHelp((styles) =>
          renderHelp(this.cmd, isLong && this.cmd.longHelpExists, this.env, styles),
        );
      case ArgAction.Version:
        throw errors.displayVersion(`${this.cmd.name} ${this.cmd.versionText}\n`);
      case ArgAction.SetTrue:
        this.resolveArg(arg, []);
        break;
      default:
        if (attachedValue !== null) {
          this.resolveArg(arg, [attachedValue]);
        } else {
          this.pending = { arg, values: [] };
          this.expectingValue = arg;
        }
        break;
    }
  }

  /**
   * @param {string} token
   * @param {string[]} remainingArgs
   */
  parseLong(token, remainingArgs) {
    const equals = token.indexOf('=');
    const name = equals === -1 ? token.slice(2) : token.slice(2, equals);
    const value = equals === -1 ? null : token.slice(equals + 1);

    const arg = this.cmd.findLong(name);
    if (arg === null) {
      this.resolvePendingQuietly();
      throw this.didYouMeanError(name, remainingArgs);
    }

    if (value !== null && !arg.takesValue()) {
      throw errors.tooManyValues(value, arg, this.contextUsage(arg));
    }

    this.react(arg, value, true);
  }

  /**
   * @param {string} token
   */
  parseShort(token) {
    for (let position = 1; position < token.length; position += 1) {
      const character = token[position];
      const arg = this.cmd.findShort(character);
      if (arg === null) {
        this.resolvePendingQuietly();
        throw errors.unknownArgument(`-${character}`, {
          trailingArg: !this.trailingValues && this.cmd.positionals().length > 0,
          usage: (styles) => helpUsage(this.cmd, styles),
        });
      }

      if (!arg.takesValue()) {
        this.react(arg, null, false);
        continue;
      }

      let rest = token.slice(position + 1);
      if (rest.startsWith('=')) {
        rest = rest.slice(1);
      }
      this.react(arg, rest === '' ? null : rest, false);
      return;
    }
  }

  /**
   * @param {string} token
   */
  addPositional(token) {
    const positional = this.cmd
      .positionals()
      .find((arg) => arg.index === this.positionalCounter);

    if (positional === undefined) {
      throw this.unexpectedPositional(token);
    }

    if (this.pending !== null && this.pending.arg === positional) {
      this.pending.values.push(token);
    } else {
      this.resolvePending();
      this.pending = { arg: positional, values: [token] };
    }

    if (!positional.isMultiple()) {
      this.positionalCounter += 1;
    }
  }

  /**
   * The error for a value that no positional argument can take: for a command
   * with subcommands it is an unrecognized subcommand instead.
   *
   * @param {string} token
   * @returns {errors.ClapError}
   */
  unexpectedPositional(token) {
    this.resolvePendingQuietly();
    const usage = (/** @type {import('./styles.js').Styles} */ styles) =>
      helpUsage(this.cmd, styles);

    if (!this.cmd.hasVisibleSubcommands()) {
      return errors.unknownArgument(token, { usage });
    }
    if (this.trailingValues && this.cmd.findSubcommand(token) !== null) {
      return errors.unknownArgument(token, { escapedSubcommand: token, usage });
    }
    return errors.invalidSubcommand(
      token,
      didYouMean(token, this.cmd.allSubcommandNames()),
      usage,
    );
  }

  /**
   * The arguments the user supplied, in the order they appeared, which is how
   * usage strings list them.
   *
   * @param {import('./arg.js').Arg} [extra] an argument to include as well
   * @returns {string[]}
   */
  usedArgIds(extra) {
    const ids = [...this.matches.fromCommandLine].filter(
      (id) => !(this.cmd.findArg(id)?.isHidden ?? false),
    );
    if (extra !== undefined && !extra.isHidden && !ids.includes(extra.id)) {
      ids.push(extra.id);
    }
    return ids;
  }

  /**
   * The usage string shown with errors that happen in the middle of parsing:
   * once the user has supplied an argument, the usage lists what was given
   * instead of the generic form.
   *
   * @param {import('./arg.js').Arg} [extra] an argument to include as well
   * @returns {(styles: import('./styles.js').Styles) => string}
   */
  contextUsage(extra) {
    const used = this.usedArgIds(extra);
    if (used.length === 0) {
      return (styles) => helpUsage(this.cmd, styles);
    }
    return (styles) => smartUsage(this.cmd, used, styles);
  }

  /**
   * Build the error for an unknown long flag, suggesting a similar one from
   * this command or from a subcommand that appears later on the command line.
   *
   * @param {string} name
   * @param {string[]} remainingArgs
   * @returns {errors.ClapError}
   */
  didYouMeanError(name, remainingArgs) {
    const own = didYouMean(name, this.cmd.longFlagNames());
    if (own.length > 0) {
      const suggested = own[own.length - 1];
      const arg = /** @type {import('./arg.js').Arg} */ (this.cmd.findLong(suggested));
      return errors.unknownArgument(`--${name}`, {
        suggestedArg: `--${suggested}`,
        usage: this.contextUsage(arg),
      });
    }

    /** @type {{position: number, candidate: string, subcommand: string}[]} */
    const fromSubcommands = [];
    for (const subcommand of this.cmd.subcommands) {
      const candidates = didYouMean(name, subcommand.longFlagNames());
      if (candidates.length === 0) {
        continue;
      }
      const position = remainingArgs.indexOf(subcommand.name);
      if (position === -1) {
        continue;
      }
      fromSubcommands.push({
        position,
        candidate: candidates[candidates.length - 1],
        subcommand: subcommand.name,
      });
    }
    fromSubcommands.sort((a, b) => a.position - b.position);

    if (fromSubcommands.length > 0) {
      const { candidate, subcommand } = fromSubcommands[0];
      return errors.unknownArgument(`--${name}`, {
        subcommandFlag: `${subcommand} --${candidate}`,
        usage: this.contextUsage(),
      });
    }

    return errors.unknownArgument(`--${name}`, {
      trailingArg: !this.trailingValues && this.cmd.positionals().length > 0,
      usage: this.contextUsage(),
    });
  }

  /**
   * The outcome of the generated `help` subcommand: the help page of the named
   * command, or an error when one of the names is unknown.
   *
   * @param {string[]} names
   * @returns {errors.ClapError}
   */
  helpSubcommandError(names) {
    let target = this.cmd;
    for (const name of names) {
      const subcommand = target.findSubcommand(name);
      if (subcommand === null) {
        const failed = target;
        return errors.invalidSubcommand(name, [], (styles) => helpUsage(failed, styles));
      }
      target = subcommand;
    }
    const resolved = target;
    return errors.displayHelp((styles) =>
      renderHelp(resolved, resolved.longHelpExists, this.env, styles),
    );
  }

  /** Fill in the declared default values of arguments the user left out. */
  addDefaults() {
    for (const arg of this.cmd.args) {
      if (arg.defaultValueText !== null && !this.matches.values.has(arg.id)) {
        this.matches.values.set(arg.id, [arg.defaultValueText]);
      }
    }
  }

  /** Check that everything the command requires is present. */
  validate() {
    const missing = this.cmd
      .requiredArgs()
      .filter((arg) => !this.matches.values.has(arg.id) && !this.matches.flags.has(arg.id))
      .map((arg) => arg.stylized());

    if (missing.length > 0) {
      throw errors.missingRequiredArgument(missing, (styles) =>
        smartUsage(this.cmd, this.usedArgIds(), styles),
      );
    }

    if (this.matches.subcommandName !== null) {
      return;
    }

    if (this.cmd.isArgRequiredElseHelp && !this.matches.hasUserValues()) {
      throw errors.displayHelpError((styles) => renderHelp(this.cmd, false, this.env, styles));
    }

    if (this.cmd.isSubcommandRequired) {
      throw errors.missingSubcommand(this.cmd.name, this.cmd.allSubcommandNames(), (styles) =>
        helpUsage(this.cmd, styles),
      );
    }
  }
}

/**
 * Parse a command line.
 *
 * @param {import('./command.js').Command} cmd the built root command
 * @param {string[]} argv the arguments, without the program name
 * @param {Record<string, string|undefined>} env
 * @returns {ArgMatches}
 */
export function parseCommandLine(cmd, argv, env) {
  return new CommandParser(cmd, env).parse(argv, 0);
}

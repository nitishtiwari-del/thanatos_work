/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { AngleUnit } from './lex.js';

/** Version the `--version` option prints. */
export const VERSION = '0.3.1';
/** Name clap prints in its usage lines. */
const BIN_NAME = 'eva';
/** About line of the help text, the description of the crate. */
const ABOUT = 'Calculator REPL similar to bc(1)';
/** Indentation of every entry of the help text. */
const TAB = '  ';
/** Width of that indentation. */
const TAB_WIDTH = TAB.length;
/** Width the short switch of an option adds to the longest entry. */
const SHORT_SIZE = 4;
/** Largest integer a value of a range option may hold. */
const U64_MAX = 18446744073709551615n;
/** Values the `--angle_unit` option accepts, with the angle units they name. */
const ANGLE_UNITS = [
  ['degree', AngleUnit.Degree],
  ['radian', AngleUnit.Radian],
  ['gradian', AngleUnit.Gradian],
];
/** Every argument of the command, in the order they were declared in. */
const ARGS = [
  {
    id: 'input',
    positional: true,
    index: 1,
    valueName: 'INPUT',
    help: 'Optional expression string to run eva in command mode',
  },
  {
    id: 'fix',
    short: 'f',
    long: 'fix',
    valueName: 'FIX',
    help: 'Number of decimal places in output (1 - 64)',
    default: '10',
    range: [1, 64],
  },
  {
    id: 'base',
    short: 'b',
    long: 'base',
    valueName: 'RADIX',
    help: 'Radix of calculation output (1 - 36)',
    default: '10',
    range: [1, 36],
  },
  {
    id: 'angle_unit',
    short: 'a',
    long: 'angle_unit',
    help: 'Angle unit',
    default: 'degree',
    possibleValues: ANGLE_UNITS,
  },
  {
    id: 'help',
    short: 'h',
    long: 'help',
    help: 'Print help',
  },
  {
    id: 'version',
    short: 'V',
    long: 'version',
    help: 'Print version',
  },
];

const BY_ID = new Map(ARGS.map((arg) => [arg.id, arg]));
const BY_LONG = new Map(ARGS.filter((arg) => arg.long).map((arg) => [arg.long, arg]));
const BY_SHORT = new Map(ARGS.filter((arg) => arg.short).map((arg) => [arg.short, arg]));
const POSITIONALS = ARGS.filter((arg) => arg.positional);
const LONGS = ARGS.filter((arg) => arg.long).map((arg) => arg.long);

/** A usage error, printed to stderr with exit code 2. */
export class UsageError extends Error {
  /**
   * @param {string} message full stderr text
   */
  constructor(message) {
    super(message);
    this.name = 'UsageError';
    this.exitCode = 2;
  }
}

/** Help or version, printed to stdout with exit code 0. */
export class EarlyExit extends Error {
  /**
   * @param {string} output full stdout text
   */
  constructor(output) {
    super(output);
    this.name = 'EarlyExit';
    this.output = output;
    this.exitCode = 0;
  }
}

/** @returns {boolean} whether the argument takes a value */
function takesValue(arg) {
  return Boolean(arg.positional || arg.range || arg.possibleValues);
}

/**
 * The values an argument accepts, in the order clap lists them.
 *
 * @param {object} arg
 * @returns {string[]}
 */
function possibleValues(arg) {
  return arg.possibleValues === undefined ? [] : arg.possibleValues.map(([value]) => value);
}

/**
 * How clap names an argument in its messages, preferring its long switch.
 *
 * @param {object} arg
 * @returns {string}
 */
function argName(arg) {
  if (arg.positional) {
    return `[${arg.valueName}]`;
  }
  const head = arg.long ? `--${arg.long}` : `-${arg.short}`;
  return takesValue(arg) ? `${head} <${arg.valueName ?? arg.id}>` : head;
}

/**
 * How clap lists an argument in a usage line, marking the required ones.
 *
 * @param {object} arg
 * @param {boolean} required
 * @returns {string}
 */
function usageName(arg, required) {
  if (arg.positional) {
    return required ? `<${arg.valueName}>` : `[${arg.valueName}]`;
  }
  return argName(arg);
}

/**
 * The usage line of an error, with the arguments clap knows about by then.
 *
 * @param {string[]} used ids of the arguments that were given
 * @returns {string}
 */
function usage(used) {
  let out = `${BIN_NAME} `;
  if (used.length === 0) {
    out += '[OPTIONS] ';
  }
  for (const id of used) {
    const arg = BY_ID.get(id);
    if (!arg.positional) {
      out += `${usageName(arg, true)} `;
    }
  }
  for (const arg of POSITIONALS) {
    out += `${usageName(arg, used.includes(arg.id))} `;
  }
  return `Usage: ${out.trimEnd()}`;
}

/**
 * The extra information clap writes after the description of an argument.
 *
 * @param {object} arg
 * @returns {string}
 */
function specValues(arg) {
  const parts = [];
  if (takesValue(arg) && arg.default !== undefined) {
    parts.push(`[default: ${arg.default}]`);
  }
  const values = possibleValues(arg);
  if (values.length > 0) {
    parts.push(`[possible values: ${values.join(', ')}]`);
  }
  return parts.join(' ');
}

/**
 * The part of an entry of the help text after its switches.
 *
 * @param {object} arg
 * @returns {string}
 */
function valueSuffix(arg) {
  if (arg.positional) {
    return usageName(arg, false);
  }
  return takesValue(arg) ? ` <${arg.valueName ?? arg.id}>` : '';
}

/**
 * The line of one entry of the help text.
 *
 * @param {object} arg
 * @param {number} longest width of the widest entry of the section
 * @returns {string}
 */
function helpLine(arg, longest) {
  let out = TAB;
  if (arg.short) {
    out += `-${arg.short}`;
    if (arg.long) {
      out += ', ';
    }
  } else if (arg.long) {
    out += '    ';
  }
  if (arg.long) {
    out += `--${arg.long}`;
  }
  out += valueSuffix(arg);
  const width = argName(arg).length + (arg.positional ? 0 : SHORT_SIZE);
  const padding = arg.positional ? TAB_WIDTH : arg.long ? TAB_WIDTH : TAB_WIDTH + SHORT_SIZE;
  out += ' '.repeat(Math.max(0, longest + padding - width));
  const spec = specValues(arg);
  return `${out}${arg.help}${spec ? ` ${spec}` : ''}`;
}

/** @returns {string} the whole help text clap prints */
function buildHelp() {
  const sections = [
    [POSITIONALS, 'Arguments'],
    [ARGS.filter((arg) => !arg.positional), 'Options'],
  ];
  let out = `${ABOUT}\n\n${usage([])}\n\n`;
  for (const [args, heading] of sections) {
    let longest = 2;
    for (const arg of args) {
      const width = argName(arg).length + (arg.positional ? 0 : SHORT_SIZE);
      longest = Math.max(longest, width);
    }
    out += `${heading}:\n${args.map((arg) => helpLine(arg, longest)).join('\n')}\n\n`;
  }
  return `${out.trimEnd()}\n`;
}

/** The help text of the command, printed by `-h` and `--help`. */
export const HELP = buildHelp();

/**
 * Parse the arguments of the command line, the way clap does.
 *
 * @param {string[]} argv arguments after the program name
 * @returns {{angleUnit: string, fix: number, base: number, input: string}}
 */
export function parseArguments(argv) {
  const matcher = new Matcher();
  let waiting = false;
  let trailingValues = false;
  let posCounter = 1;

  /**
   * Take the value of an option, either attached to it or the next argument.
   *
   * @param {string|undefined} value
   * @param {object} arg
   * @returns {boolean} whether the next argument is the value
   */
  const optionValue = (value, arg) => {
    if (value !== undefined) {
      react(arg, [value], matcher);
      return false;
    }
    matcher.resolvePending();
    matcher.pending = { id: arg.id, values: [] };
    return true;
  };

  for (let i = 0; i < argv.length; i++) {
    const current = argv[i];
    if (!trailingValues) {
      if (current === '--') {
        trailingValues = true;
        continue;
      }
      if (current.startsWith('--')) {
        const equals = current.indexOf('=');
        const name = equals === -1 ? current.slice(2) : current.slice(2, equals);
        const value = equals === -1 ? undefined : current.slice(equals + 1);
        const arg = BY_LONG.get(name);
        if (arg === undefined) {
          matcher.resolvePending();
          throw unknownArgument(`--${name}`, matcher, name);
        }
        if (takesValue(arg)) {
          waiting = optionValue(value, arg);
          continue;
        }
        if (value !== undefined) {
          const used = [...matcher.values.keys(), arg.id];
          matcher.resolvePending();
          throw new UsageError(
            `error: unexpected value '${value}' for '${argName(arg)}' found; no more were expected` +
              `\n\n${usage(used)}\n\nFor more information, try '--help'.\n`,
          );
        }
        matcher.resolvePending();
        react(arg, [], matcher);
        continue;
      }
      if (current.startsWith('-') && current !== '-') {
        const flags = current.slice(1);
        for (let j = 0; j < flags.length; j++) {
          const flag = flags[j];
          const arg = BY_SHORT.get(flag);
          if (arg === undefined) {
            matcher.resolvePending();
            throw unknownArgument(`-${flag}`, matcher, null);
          }
          if (!takesValue(arg)) {
            matcher.resolvePending();
            react(arg, [], matcher);
            continue;
          }
          let attached = flags.slice(j + 1);
          const hasEquals = attached.startsWith('=');
          if (hasEquals) {
            attached = attached.slice(1);
          }
          waiting = optionValue(
            attached === '' && !hasEquals ? undefined : attached,
            arg,
          );
          break;
        }
        continue;
      }
      if (waiting) {
        matcher.pending.values.push(current);
        waiting = false;
        continue;
      }
    }

    const arg = POSITIONALS.find((candidate) => candidate.index === posCounter);
    if (arg === undefined) {
      matcher.resolvePending();
      throw new UsageError(
        `error: unexpected argument '${current}' found\n\n${usage([])}` +
          `\n\nFor more information, try '--help'.\n`,
      );
    }
    matcher.resolvePending();
    matcher.pending = { id: arg.id, values: [current] };
    posCounter += 1;
  }
  matcher.resolvePending();

  const values = matcher.values;
  return {
    angleUnit: values.has('angle_unit') ? values.get('angle_unit') : AngleUnit.Degree,
    fix: values.has('fix') ? values.get('fix') : 10,
    base: values.has('base') ? values.get('base') : 10,
    input: values.has('input') ? values.get('input') : '',
  };
}

/** The values the parser has accepted so far, and the value it waits for. */
class Matcher {
  constructor() {
    /** @type {Map<string, string|number>} */
    this.values = new Map();
    /** @type {{id: string, values: string[]}|null} */
    this.pending = null;
  }

  /** Apply the value the parser waited for. */
  resolvePending() {
    if (this.pending === null) {
      return;
    }
    const pending = this.pending;
    this.pending = null;
    react(BY_ID.get(pending.id), pending.values, this);
  }
}

/**
 * Apply an argument the command line gave, checking it the way clap does.
 *
 * @param {object} arg
 * @param {string[]} values
 * @param {Matcher} matcher
 */
function react(arg, values, matcher) {
  if (values.length === 0) {
    if (takesValue(arg)) {
      throw new UsageError(missingValue(arg));
    }
    if (arg.id === 'help') {
      throw new EarlyExit(HELP);
    }
    throw new EarlyExit(`${BIN_NAME} ${VERSION}\n`);
  }
  if (matcher.values.has(arg.id)) {
    throw new UsageError(
      `error: the argument '${argName(arg)}' cannot be used multiple times` +
        `\n\n${usage([])}\n\nFor more information, try '--help'.\n`,
    );
  }
  matcher.values.set(arg.id, parseValue(arg, values[values.length - 1]));
}

/** @returns {string} the message of a value that is missing */
function missingValue(arg) {
  let out = `error: a value is required for '${argName(arg)}' but none was supplied\n`;
  const values = possibleValues(arg);
  if (values.length > 0) {
    out += `  [possible values: ${values.join(', ')}]\n`;
  }
  return `${out}\nFor more information, try '--help'.\n`;
}

/**
 * Turn a value of an argument into the value the program works with.
 *
 * @param {object} arg
 * @param {string} value
 * @returns {string|number}
 */
function parseValue(arg, value) {
  const values = possibleValues(arg);
  if (values.length > 0) {
    const match = arg.possibleValues.find(([name]) => name === value);
    if (match !== undefined) {
      return match[1];
    }
    let out = `error: invalid value '${value}' for '${argName(arg)}'\n`;
    out += `  [possible values: ${values.join(', ')}]\n`;
    const suggestion = didYouMean(value, values);
    if (suggestion !== undefined) {
      out += `\n  tip: a similar value exists: '${suggestion}'\n`;
    }
    throw new UsageError(`${out}\nFor more information, try '--help'.\n`);
  }
  if (!arg.range) {
    return value;
  }
  const parsed = parseU64(value);
  if (typeof parsed !== 'number') {
    throw new UsageError(invalidValue(value, arg, parsed));
  }
  const [low, high] = arg.range;
  if (parsed < low || parsed > high) {
    throw new UsageError(invalidValue(value, arg, `${parsed} is not in ${low}..=${high}`));
  }
  return parsed;
}

/** @returns {string} the message of a value the parser or its range rejects */
function invalidValue(value, arg, reason) {
  return (
    `error: invalid value '${value}' for '${argName(arg)}': ${reason}` +
    `\n\nFor more information, try '--help'.\n`
  );
}

/**
 * Parse a string the way Rust's `u64::from_str` does.
 *
 * @param {string} value
 * @returns {number|string} the number, or the reason it was rejected
 */
function parseU64(value) {
  if (value === '') {
    return 'cannot parse integer from empty string';
  }
  const digits = value.startsWith('+') ? value.slice(1) : value;
  if (digits === '' || !/^\d+$/.test(digits)) {
    return 'invalid digit found in string';
  }
  if (BigInt(digits) > U64_MAX) {
    return 'number too large to fit in target type';
  }
  return Number(digits);
}

/**
 * The error clap reports for an argument it does not know.
 *
 * @param {string} argument text of the argument
 * @param {Matcher} matcher
 * @param {string|null} name name of a long argument, for a suggestion
 * @returns {UsageError}
 */
function unknownArgument(argument, matcher, name) {
  let suggestion = null;
  if (name !== null) {
    suggestion = didYouMean(name, LONGS) ?? null;
  }
  let out = `error: unexpected argument '${argument}' found\n\n`;
  if (suggestion !== null) {
    out += `  tip: a similar argument exists: '--${suggestion}'\n`;
    matcher.values.set(suggestion, undefined);
  } else {
    out += `  tip: to pass '${argument}' as a value, use '-- ${argument}'\n`;
  }
  const used = [...matcher.values.keys()];
  return new UsageError(`${out}\n${usage(used)}\n\nFor more information, try '--help'.\n`);
}

/**
 * The entry of `candidates` most similar to `name`, if there is one close
 * enough, the way clap's suggestions pick it.
 *
 * @param {string} name
 * @param {string[]} candidates
 * @returns {string|undefined}
 */
function didYouMean(name, candidates) {
  const matches = [];
  for (const candidate of candidates) {
    const confidence = jaro(name, candidate);
    if (confidence > 0.7) {
      let at = 0;
      while (at < matches.length && matches[at].confidence <= confidence) {
        at += 1;
      }
      matches.splice(at, 0, { confidence, candidate });
    }
  }
  return matches[matches.length - 1]?.candidate;
}

/**
 * The Jaro similarity of two strings, over their characters.
 *
 * @param {string} left
 * @param {string} right
 * @returns {number}
 */
function jaro(left, right) {
  const a = Array.from(left);
  const b = Array.from(right);
  const aLength = a.length;
  const bLength = b.length;
  if (aLength === 0 && bLength === 0) {
    return 1;
  }
  const searchRange = Math.max(0, Math.floor(Math.max(aLength, bLength) / 2) - 1);
  const aFlags = new Array(aLength).fill(false);
  const bFlags = new Array(bLength).fill(false);
  let matches = 0;
  for (let i = 0; i < aLength; i++) {
    const low = Math.max(0, i - searchRange);
    const high = Math.min(bLength, i + searchRange + 1);
    for (let j = low; j < high; j++) {
      if (a[i] === b[j] && !bFlags[j]) {
        aFlags[i] = true;
        bFlags[j] = true;
        matches += 1;
        break;
      }
    }
  }
  let transpositions = 0;
  if (matches !== 0) {
    let j = 0;
    for (let i = 0; i < aLength; i++) {
      if (aFlags[i]) {
        while (!bFlags[j]) {
          j += 1;
        }
        if (a[i] !== b[j]) {
          transpositions += 1;
        }
        j += 1;
      }
    }
  }
  transpositions = Math.floor(transpositions / 2);
  if (matches === 0) {
    return 0;
  }
  return (
    (matches / aLength + matches / bLength + (matches - transpositions) / matches) / 3
  );
}

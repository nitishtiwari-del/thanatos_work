/* The command line of eva: options, their values and the errors and help texts
 * printed for them. */

import { AngleUnit } from './lex.js';
import { bestSuggestion } from './suggest.js';

const NAME = 'eva';
const ABOUT = 'Calculator REPL similar to bc(1)';
const U64_MAX = 18446744073709551615n;
const TAB = '  ';

export const VERSION = '0.3.1';

/** A usage error: the text goes to stderr and eva exits with code two. */
export class UsageError extends Error {
  constructor(message) {
    super(message);
    this.name = 'UsageError';
    this.exitCode = 2;
  }
}

/** Help and version: the text goes to stdout and eva exits with code zero. */
export class EarlyExit extends Error {
  constructor(output) {
    super('early exit');
    this.name = 'EarlyExit';
    this.output = output;
    this.exitCode = 0;
  }
}

/** Rust `u64::from_str`: an optional plus sign followed by ASCII digits. */
function parseUnsigned(text) {
  if (text.length === 0) {
    return { reason: 'cannot parse integer from empty string' };
  }
  const digits = text.startsWith('+') ? text.slice(1) : text;
  if (!/^[0-9]+$/.test(digits)) {
    return { reason: 'invalid digit found in string' };
  }
  const value = BigInt(digits);
  if (value > U64_MAX) {
    return { reason: 'number too large to fit in target type' };
  }
  return { value };
}

/** A value parser for an integer in `min..=max`. */
function rangedParser(min, max) {
  return (text) => {
    const parsed = parseUnsigned(text);
    if (parsed.reason !== undefined) {
      return parsed;
    }
    if (parsed.value < BigInt(min) || parsed.value > BigInt(max)) {
      return { reason: `${parsed.value} is not in ${min}..=${max}` };
    }
    return { value: Number(parsed.value) };
  };
}

const ANGLE_UNITS = new Map([
  ['degree', AngleUnit.Degree],
  ['radian', AngleUnit.Radian],
  ['gradian', AngleUnit.Gradian],
]);

/** A value parser accepting one of `ANGLE_UNITS` exactly. */
function angleUnitParser(text) {
  if (!ANGLE_UNITS.has(text)) {
    return { invalidValue: true };
  }
  return { value: ANGLE_UNITS.get(text) };
}

const INPUT = {
  id: 'input',
  valueName: 'INPUT',
  help: 'Optional expression string to run eva in command mode',
  positional: true,
  takesValue: true,
  parse: (text) => ({ value: text }),
};

const OPTIONS = [
  {
    id: 'fix',
    short: 'f',
    long: 'fix',
    valueName: 'FIX',
    help: 'Number of decimal places in output (1 - 64)',
    defaultValue: '10',
    takesValue: true,
    parse: rangedParser(1, 64),
  },
  {
    id: 'base',
    short: 'b',
    long: 'base',
    valueName: 'RADIX',
    help: 'Radix of calculation output (1 - 36)',
    defaultValue: '10',
    takesValue: true,
    parse: rangedParser(1, 36),
  },
  {
    id: 'angle_unit',
    short: 'a',
    long: 'angle_unit',
    valueName: 'angle_unit',
    help: 'Angle unit',
    defaultValue: 'degree',
    possibleValues: [...ANGLE_UNITS.keys()],
    takesValue: true,
    parse: angleUnitParser,
  },
  {
    id: 'help',
    short: 'h',
    long: 'help',
    help: 'Print help',
    takesValue: false,
    action: 'help',
  },
  {
    id: 'version',
    short: 'V',
    long: 'version',
    help: 'Print version',
    takesValue: false,
    action: 'version',
  },
];

const ARGUMENTS = [INPUT, ...OPTIONS];

/** How an argument is named in error messages, `--fix <FIX>` and friends. */
function display(arg) {
  if (arg.positional) {
    return `[${arg.valueName}]`;
  }
  return arg.takesValue ? `--${arg.long} <${arg.valueName}>` : `--${arg.long}`;
}

/** How an argument is named in a usage line that mentions it. */
function displayRequired(arg) {
  if (arg.positional) {
    return `<${arg.valueName}>`;
  }
  return display(arg);
}

/** How an argument is listed in the help text. */
function displayHelp(arg) {
  if (arg.positional) {
    return `[${arg.valueName}]`;
  }
  const value = arg.takesValue ? ` <${arg.valueName}>` : '';
  return `-${arg.short}, --${arg.long}${value}`;
}

/** The usage line, naming the arguments in `used` when there are any. */
function usageLine(used) {
  const mentioned = used.map((id) => ARGUMENTS.find((arg) => arg.id === id));
  const options = mentioned.filter((arg) => !arg.positional).map(displayRequired);
  const positional = mentioned.includes(INPUT) ? displayRequired(INPUT) : display(INPUT);
  const parts = used.length === 0 ? ['[OPTIONS]', display(INPUT)] : [...options, positional];
  return `Usage: ${NAME} ${parts.join(' ')}`;
}

function possibleValuesList(arg) {
  if (arg.possibleValues === undefined) {
    return '';
  }
  return `\n${TAB}[possible values: ${arg.possibleValues.join(', ')}]`;
}

/** clap reports an empty value as a value that was not supplied at all. */
function missingValue(arg) {
  return usageError(
    `a value is required for '${display(arg)}' but none was supplied${possibleValuesList(arg)}`,
  );
}

function usageError(message, { tip = null, usage = null } = {}) {
  let text = `error: ${message}`;
  if (tip !== null) {
    text += `\n\n${TAB}tip: ${tip}`;
  }
  if (usage !== null) {
    text += `\n\n${usage}`;
  }
  return new UsageError(`${text}\n\nFor more information, try '--help'.\n`);
}

/** The help text of `eva --help`. */
function buildHelp() {
  const sections = [
    ['Arguments', [INPUT]],
    ['Options', OPTIONS],
  ];
  let text = `${ABOUT}\n\n${usageLine([])}\n`;
  for (const [title, args] of sections) {
    const width = Math.max(...args.map((arg) => displayHelp(arg).length));
    text += `\n${title}:\n`;
    for (const arg of args) {
      const defaultText = arg.defaultValue === undefined ? '' : ` [default: ${arg.defaultValue}]`;
      const values =
        arg.possibleValues === undefined
          ? ''
          : ` [possible values: ${arg.possibleValues.join(', ')}]`;
      text += `${TAB}${displayHelp(arg).padEnd(width)}${TAB}${arg.help}${defaultText}${values}\n`;
    }
  }
  return text;
}

export const HELP = buildHelp();

/** Parse `argv`, the arguments after the program name. */
export function parseArguments(argv) {
  const parser = new Parser();
  parser.parse(argv);
  return parser.configuration();
}

class Parser {
  constructor() {
    this.present = [];
    this.values = new Map();
    this.pending = null;
    this.awaitingValue = false;
    this.trailingValues = false;
    this.positionalCount = 0;
  }

  parse(argv) {
    for (let index = 0; index < argv.length; index++) {
      const item = argv[index];
      if (!this.trailingValues) {
        if (item === '--') {
          this.trailingValues = true;
          continue;
        }
        if (item.startsWith('--')) {
          this.parseLong(item.slice(2));
          continue;
        }
        if (item.startsWith('-') && item !== '-') {
          this.parseShort(item.slice(1));
          continue;
        }
        if (this.awaitingValue) {
          this.pending.rawValues.push(item);
          this.awaitingValue = false;
          continue;
        }
      }
      this.parsePositional(item);
    }
    this.resolvePending();
    this.addDefaults();
  }

  parseLong(text) {
    const equals = text.indexOf('=');
    const name = equals === -1 ? text : text.slice(0, equals);
    const attached = equals === -1 ? undefined : text.slice(equals + 1);
    const arg = OPTIONS.find((option) => option.long === name);
    if (arg === undefined) {
      throw this.unknownLong(name);
    }
    if (arg.takesValue) {
      this.parseOptValue(arg, attached);
      return;
    }
    if (attached !== undefined) {
      /* clap names the arguments seen so far, a still pending value excluded. */
      const used = this.present.includes(arg.id) ? this.present : [...this.present, arg.id];
      throw usageError(
        `unexpected value '${attached}' for '${display(arg)}' found; no more were expected`,
        { usage: usageLine(used) },
      );
    }
    this.react(arg, []);
  }

  parseShort(text) {
    const letters = [...text];
    for (let index = 0; index < letters.length; index++) {
      const letter = letters[index];
      const arg = OPTIONS.find((option) => option.short === letter);
      if (arg === undefined) {
        throw usageError(`unexpected argument '-${letter}' found`, {
          tip: `to pass '-${letter}' as a value, use '-- -${letter}'`,
          usage: usageLine([]),
        });
      }
      if (!arg.takesValue) {
        this.react(arg, []);
        continue;
      }
      const rest = letters.slice(index + 1).join('');
      const attached = rest.startsWith('=') ? rest.slice(1) : rest === '' ? undefined : rest;
      this.parseOptValue(arg, attached);
      return;
    }
  }

  parseOptValue(arg, attached) {
    if (attached !== undefined) {
      this.react(arg, [attached]);
      return;
    }
    this.resolvePending();
    this.pending = { arg, rawValues: [] };
    this.awaitingValue = true;
  }

  parsePositional(item) {
    if (this.positionalCount === 0) {
      this.resolvePending();
      this.react(INPUT, [item]);
      this.positionalCount = 1;
      return;
    }
    /* clap reports the stray argument even when an option value is still
     * pending, and its usage line names no argument. */
    throw usageError(`unexpected argument '${item}' found`, { usage: usageLine([]) });
  }

  resolvePending() {
    const pending = this.pending;
    if (pending === null) {
      return;
    }
    this.pending = null;
    this.awaitingValue = false;
    this.react(pending.arg, pending.rawValues);
  }

  /** Resolve a pending value for its effect on the usage line only. */
  markPending() {
    try {
      this.resolvePending();
    } catch (error) {
      if (!(error instanceof UsageError)) {
        throw error;
      }
      /* clap discards this error in favour of the one about to be raised. */
    }
  }

  start(arg) {
    if (!this.present.includes(arg.id)) {
      this.present.push(arg.id);
    }
  }

  react(arg, rawValues) {
    if (arg.takesValue && rawValues.length === 0) {
      throw missingValue(arg);
    }
    if (arg.action === 'help') {
      throw new EarlyExit(HELP);
    }
    if (arg.action === 'version') {
      throw new EarlyExit(`${NAME} ${VERSION}\n`);
    }
    if (this.present.includes(arg.id)) {
      throw usageError(`the argument '${display(arg)}' cannot be used multiple times`, {
        usage: usageLine([]),
      });
    }
    this.start(arg);
    this.values.set(arg.id, this.parseValue(arg, rawValues[0]));
  }

  parseValue(arg, text) {
    const parsed = arg.parse(text);
    if (parsed.invalidValue === true) {
      if (text === '') {
        throw missingValue(arg);
      }
      const suggestion = bestSuggestion(text, arg.possibleValues);
      throw usageError(
        `invalid value '${text}' for '${display(arg)}'${possibleValuesList(arg)}`,
        { tip: suggestion === null ? null : `a similar value exists: '${suggestion}'` },
      );
    }
    if (parsed.reason !== undefined) {
      throw usageError(`invalid value '${text}' for '${display(arg)}': ${parsed.reason}`);
    }
    return parsed.value;
  }

  unknownLong(name) {
    const suggestion = bestSuggestion(
      name,
      OPTIONS.map((option) => option.long),
    );
    this.markPending();
    if (suggestion !== null) {
      this.start(OPTIONS.find((option) => option.long === suggestion));
    }
    const tip =
      suggestion === null
        ? `to pass '--${name}' as a value, use '-- --${name}'`
        : `a similar argument exists: '--${suggestion}'`;
    return usageError(`unexpected argument '--${name}' found`, {
      tip,
      usage: usageLine(this.present),
    });
  }

  addDefaults() {
    for (const arg of ARGUMENTS) {
      if (arg.defaultValue !== undefined && !this.values.has(arg.id)) {
        this.values.set(arg.id, this.parseValue(arg, arg.defaultValue));
      }
    }
  }

  configuration() {
    return {
      angleUnit: this.values.get('angle_unit'),
      fix: this.values.get('fix'),
      base: this.values.get('base'),
      input: this.values.get('input') ?? '',
    };
  }
}

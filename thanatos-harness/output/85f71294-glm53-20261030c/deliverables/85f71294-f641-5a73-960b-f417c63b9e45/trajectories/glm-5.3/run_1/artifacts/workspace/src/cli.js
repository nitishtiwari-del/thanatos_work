/* The command line of eva, as clap 4.5.39 parses it for the command eva's
 * src/main.rs builds: one optional positional expression, three options that
 * take a value, and the built-in help and version flags.
 * */

import { AngleUnit } from './lex.js';
import { didYouMean } from './suggest.js';

export const VERSION = '0.3.1';

/// The program name clap prints.
export const PROGRAM = 'eva';
const ABOUT = 'Calculator REPL similar to bc(1)';
const TAB = '  ';
const TAB_WIDTH = TAB.length;
const SHORT_SIZE = 4;
const U64_MAX = '18446744073709551615';

export class UsageError extends Error {
  constructor(message) {
    super(message);
    this.exitCode = 2;
  }
}

export class EarlyExit extends Error {
  constructor(output) {
    super(output);
    this.output = output;
    this.exitCode = 0;
  }
}

/// The arguments of the command, in the order eva declares them. Their
/// `displayOrder` is clap's auto-incremented order; the built-in help and
/// version flags come last.
const ARGS = [
  {
    id: 'input',
    positional: true,
    index: 1,
    takesValue: true,
    valueName: 'INPUT',
    help: 'Optional expression string to run eva in command mode',
  },
  {
    id: 'fix',
    short: 'f',
    long: 'fix',
    takesValue: true,
    valueName: 'FIX',
    help: 'Number of decimal places in output (1 - 64)',
    default: '10',
    range: [1, 64],
    displayOrder: 0,
  },
  {
    id: 'base',
    short: 'b',
    long: 'base',
    takesValue: true,
    valueName: 'RADIX',
    help: 'Radix of calculation output (1 - 36)',
    default: '10',
    range: [1, 36],
    displayOrder: 1,
  },
  {
    id: 'angle_unit',
    short: 'a',
    long: 'angle_unit',
    takesValue: true,
    valueName: 'angle_unit',
    help: 'Angle unit',
    default: 'degree',
    possibleValues: ['degree', 'radian', 'gradian'],
    displayOrder: 2,
  },
  { id: 'help', short: 'h', long: 'help', help: 'Print help', action: 'help' },
  { id: 'version', short: 'V', long: 'version', help: 'Print version', action: 'version' },
];

const byId = (id) => ARGS.find((arg) => arg.id === id);
const LONGS = new Map(ARGS.filter((arg) => arg.long).map((arg) => [arg.long, arg]));
const SHORTS = new Map(ARGS.filter((arg) => arg.short).map((arg) => [arg.short, arg]));
const POSITIONALS = ARGS.filter((arg) => arg.positional);
const OPTIONS = ARGS.filter((arg) => !arg.positional);

/// The arg as clap writes it in a message or a usage line: `--fix <FIX>`,
/// `--help` or `[INPUT]`.
function argUsage(arg, required) {
  let text = '';
  if (arg.long) {
    text += `--${arg.long}`;
  } else if (arg.short) {
    text += `-${arg.short}`;
  }
  if (arg.takesValue) {
    if (!arg.positional) {
      text += ' ';
    }
    text += arg.positional && !required ? `[${arg.valueName}]` : `<${arg.valueName}>`;
  }
  return text;
}

/// The usage string without its `Usage: ` title.
function usageText(used) {
  let text = PROGRAM;
  if (used.length === 0 && needsOptionsTag()) {
    text += ' [OPTIONS]';
  }
  let positional = null;
  const options = [];
  for (const id of used) {
    const arg = byId(id);
    if (arg.positional) {
      positional = argUsage(arg, true);
    } else {
      options.push(argUsage(arg, true));
    }
  }
  for (const arg of POSITIONALS) {
    if (!used.includes(arg.id)) {
      positional = argUsage(arg, false);
    }
  }
  for (const option of options) {
    text += ` ${option}`;
  }
  if (positional !== null) {
    text += ` ${positional}`;
  }
  return text;
}

const usageLine = (used) => `Usage: ${usageText(used)}`;

/// clap prints `[OPTIONS]` as long as the command has an option besides the
/// built-in help and version flags.
function needsOptionsTag() {
  return OPTIONS.some((arg) => arg.action === undefined);
}

/// The words clap appends to an arg's help text.
function specVals(arg) {
  const notes = [];
  if (arg.takesValue && arg.default !== undefined) {
    notes.push(`[default: ${arg.default}]`);
  }
  if (arg.possibleValues) {
    notes.push(`[possible values: ${arg.possibleValues.join(', ')}]`);
  }
  return notes;
}

/// The order clap lists options in: by display order, then by short flag.
function optionSortKey(arg) {
  if (arg.short) {
    return `${arg.short.toLowerCase()}${arg.short === arg.short.toLowerCase() ? '0' : '1'}`;
  }
  return arg.long ?? `{${arg.id}`;
}

function helpSection(heading, args) {
  const longest = Math.max(
    2,
    ...args
      .filter((arg) => arg.takesValue || arg.long || !arg.short)
      .map((arg) => argUsage(arg, false).length + (arg.positional ? 0 : SHORT_SIZE)),
  );
  let text = `${heading}:\n`;
  args.forEach((arg, index) => {
    if (index > 0) {
      text += '\n';
    }
    text += TAB;
    if (arg.short) {
      text += `-${arg.short}`;
    } else if (arg.long) {
      text += ' '.repeat(SHORT_SIZE);
    }
    if (arg.long) {
      text += arg.short ? ', ' : '';
      text += `--${arg.long}`;
    }
    if (arg.takesValue) {
      text += arg.positional ? `[${arg.valueName}]` : ` <${arg.valueName}>`;
    }
    const selfLength = argUsage(arg, false).length + (arg.positional ? 0 : SHORT_SIZE);
    const padding = arg.positional || arg.long ? TAB_WIDTH : TAB_WIDTH + SHORT_SIZE;
    text += ' '.repeat(longest + padding - selfLength);
    const notes = specVals(arg).join(' ');
    text += notes === '' ? arg.help : arg.help === '' ? notes : `${arg.help} ${notes}`;
  });
  return text;
}

function helpText() {
  const options = OPTIONS.slice().sort((a, b) => {
    if (a.displayOrder !== b.displayOrder) {
      return a.displayOrder - b.displayOrder;
    }
    return optionSortKey(a) < optionSortKey(b) ? -1 : 1;
  });
  let text = `${ABOUT}\n\nUsage: ${usageText([])}\n\n${helpSection('Arguments', POSITIONALS)}`;
  text += `\n\n${helpSection('Options', options)}`;
  return `${text}\n`;
}

export const HELP = helpText();

export const VERSION_TEXT = `${PROGRAM} ${VERSION}\n`;

/// The whole stderr text of a usage error.
function usageError(message, { suggestedArg, tips, usage: usageFor } = {}) {
  let text = `error: ${message}`;
  let hadSuggestion = false;
  if (suggestedArg) {
    if (!hadSuggestion) {
      text += `\n`;
    }
    hadSuggestion = true;
    text += `\n${TAB}tip: a similar argument exists: '--${suggestedArg}'`;
  }
  if (tips && tips.length > 0) {
    if (!hadSuggestion) {
      text += `\n`;
    }
    for (const tip of tips) {
      text += `\n${TAB}tip: ${tip}`;
    }
  }
  if (usageFor) {
    text += `\n\n${usageLine(usageFor)}`;
  }
  return new UsageError(`${text}\n\nFor more information, try '--help'.\n`);
}

/// An invalid value for an option, or a missing one.
function invalidValue(arg, value) {
  let text =
    value === ''
      ? `error: a value is required for '${argUsage(arg, false)}' but none was supplied`
      : `error: invalid value '${value}' for '${argUsage(arg, false)}'`;
  if (arg.possibleValues) {
    text += `\n${TAB}[possible values: ${arg.possibleValues.join(', ')}]`;
  }
  const [suggestion] = value === '' ? [] : didYouMean(value, arg.possibleValues ?? []).slice(-1);
  if (suggestion) {
    text += `\n\n${TAB}tip: a similar value exists: '${suggestion}'`;
  }
  return new UsageError(`${text}\n\nFor more information, try '--help'.\n`);
}

/// Rust's `u64::from_str`.
function parseU64(text) {
  let digits = text.startsWith('+') ? text.slice(1) : text;
  if (digits === '') {
    return { error: 'cannot parse integer from empty string' };
  }
  if (!/^[0-9]+$/.test(digits)) {
    return { error: 'invalid digit found in string' };
  }
  if (digits.length > U64_MAX.length || (digits.length === U64_MAX.length && digits > U64_MAX)) {
    return { error: 'number too large to fit in target type' };
  }
  return { value: Number(digits) };
}

function parseValue(arg, value) {
  if (arg.range) {
    const parsed = parseU64(value);
    if (parsed.error !== undefined) {
      throw new UsageError(
        `error: invalid value '${value}' for '${argUsage(arg, false)}': ${parsed.error}\n\n` +
          `For more information, try '--help'.\n`,
      );
    }
    const [start, end] = arg.range;
    if (parsed.value < start || parsed.value > end) {
      throw new UsageError(
        `error: invalid value '${value}' for '${argUsage(arg, false)}': ` +
          `${parsed.value} is not in ${start}..=${end}\n\nFor more information, try '--help'.\n`,
      );
    }
    return parsed.value;
  }
  if (arg.possibleValues && !arg.possibleValues.includes(value)) {
    throw invalidValue(arg, value);
  }
  return value;
}

/// The arguments the user gave on the command line, in order.
class Parser {
  constructor() {
    this.matched = new Map();
    this.pending = null;
  }

  /// The ids of the args the user gave, in order.
  used() {
    return [...this.matched.keys()].filter((id) => this.matched.get(id).source === 'commandLine');
  }

  start(arg, source) {
    this.matched.set(arg.id, { source, values: [] });
  }

  /// Record the arg's values, complaining about a second use or a bad value.
  react(arg, rawValues, source) {
    this.resolvePending();
    if (source === 'commandLine' && rawValues.length === 0 && arg.takesValue) {
      throw invalidValue(arg, '');
    }
    if (arg.action === 'help') {
      throw new EarlyExit(HELP);
    }
    if (arg.action === 'version') {
      throw new EarlyExit(VERSION_TEXT);
    }
    if (source === 'commandLine' && this.matched.has(arg.id)) {
      throw usageError(`the argument '${argUsage(arg, false)}' cannot be used multiple times`, {
        usage: [],
      });
    }
    if (!this.matched.has(arg.id)) {
      this.start(arg, source);
    }
    const entry = this.matched.get(arg.id);
    for (const value of rawValues) {
      entry.values.push(parseValue(arg, value));
    }
  }

  pendingValues(id) {
    if (this.pending === null) {
      this.pending = { id, rawValues: [] };
    }
    return this.pending.rawValues;
  }

  resolvePending() {
    const pending = this.pending;
    this.pending = null;
    if (pending !== null) {
      this.react(byId(pending.id), pending.rawValues, 'commandLine');
    }
  }

  addDefaults() {
    for (const arg of ARGS) {
      if (arg.default !== undefined && !this.matched.has(arg.id)) {
        this.start(arg, 'defaultValue');
        this.matched.get(arg.id).values.push(parseValue(arg, arg.default));
      }
    }
  }
}

/// Parse the arguments of the command line.
export function parseArguments(argv) {
  const parser = new Parser();
  let pendingOption = null;
  let posCounter = 1;
  let trailingValues = false;

  for (const arg of argv) {
    if (!trailingValues) {
      if (arg === '--') {
        trailingValues = true;
        continue;
      }
      if (arg.startsWith('--')) {
        pendingOption = parseLongArg(parser, arg.slice(2));
        continue;
      }
      if (arg.startsWith('-') && arg !== '-') {
        const parsed = parseShortArg(parser, arg.slice(1));
        if (parsed.option !== undefined) {
          pendingOption = parsed.option;
          continue;
        }
        if (parsed.noArg) {
          // A single `-` is a value: fall through to the positionals.
        } else {
          continue;
        }
      } else if (pendingOption !== null) {
        // This argument is the value of the option before it.
        parser.pendingValues(pendingOption).push(arg);
        pendingOption = null;
        continue;
      }
    }
    const positional = POSITIONALS.find((candidate) => candidate.index === posCounter);
    if (positional === undefined) {
      parser.resolvePending();
      throw matchArgError(arg, trailingValues);
    }
    parser.resolvePending();
    parser.pendingValues(positional.id).push(arg);
    posCounter++;
  }
  parser.resolvePending();
  parser.addDefaults();
  return configuration(parser);
}

/// `--name` or `--name=value`.
function parseLongArg(parser, text) {
  const eq = text.indexOf('=');
  const name = eq === -1 ? text : text.slice(0, eq);
  const value = eq === -1 ? null : text.slice(eq + 1);
  const arg = LONGS.get(name);
  if (arg === undefined) {
    throw didYouMeanError(parser, name);
  }
  if (arg.takesValue) {
    return parseOptValue(parser, arg, value);
  }
  if (value !== null) {
    parser.resolvePending();
    throw usageError(
      `unexpected value '${value}' for '${argUsage(arg, false)}' found; no more were expected`,
      { usage: [...parser.used(), arg.id] },
    );
  }
  parser.react(arg, [], 'commandLine');
  return null;
}

/// A cluster of short flags, the last of which may take its value from what
/// follows it in the same argument.
function parseShortArg(parser, text) {
  for (let offset = 0; offset < text.length; offset++) {
    const flag = text[offset];
    const arg = SHORTS.get(flag);
    if (arg === undefined) {
      parser.resolvePending();
      throw unknownArgument(`-${flag}`);
    }
    if (!arg.takesValue) {
      parser.react(arg, [], 'commandLine');
      continue;
    }
    const rest = text.slice(offset + 1);
    const value = rest === '' ? null : rest.replace(/^=/, '');
    const parsed = parseOptValue(parser, arg, value);
    return { option: parsed };
  }
  return { noArg: true };
}

/// An option that has its value attached, or expects one in the next argument.
function parseOptValue(parser, arg, value) {
  if (value !== null) {
    parser.react(arg, [value], 'commandLine');
    return null;
  }
  parser.resolvePending();
  parser.pendingValues(arg.id);
  return arg.id;
}

/// An unknown long argument, with a suggestion if a known one looks like it.
function didYouMeanError(parser, name) {
  const suggestion = didYouMean(name, [...LONGS.keys()]).pop();
  if (suggestion !== undefined) {
    parser.start(LONGS.get(suggestion), 'commandLine');
  }
  const unknown = `--${name}`;
  throw usageError(`unexpected argument '${unknown}' found`, {
    suggestedArg: suggestion,
    tips: suggestion === undefined ? [`to pass '${unknown}' as a value, use '-- ${unknown}'`] : [],
    usage: parser.used(),
  });
}

function unknownArgument(arg) {
  return usageError(`unexpected argument '${arg}' found`, {
    tips: [`to pass '${arg}' as a value, use '-- ${arg}'`],
    usage: [],
  });
}

/// A positional argument the command has no place for.
function matchArgError(arg, trailingValues) {
  const looksLikeFlag = !trailingValues && arg.startsWith('-') && arg !== '-';
  return usageError(`unexpected argument '${arg}' found`, {
    tips: looksLikeFlag ? [`to pass '${arg}' as a value, use '-- ${arg}'`] : [],
    usage: [],
  });
}

function configuration(parser) {
  const value = (id) => parser.matched.get(id)?.values[0];
  const angleUnit = value('angle_unit');
  return {
    angleUnit:
      angleUnit === 'radian'
        ? AngleUnit.Radian
        : angleUnit === 'gradian'
          ? AngleUnit.Gradian
          : AngleUnit.Degree,
    fix: value('fix'),
    base: value('base'),
    input: value('input') ?? '',
  };
}

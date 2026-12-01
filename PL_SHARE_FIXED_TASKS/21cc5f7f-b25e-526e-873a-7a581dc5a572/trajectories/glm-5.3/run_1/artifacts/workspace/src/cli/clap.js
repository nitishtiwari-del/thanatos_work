// A port of the parts of the `clap` command-line argument library (v4.5.56)
// that the original `pastel` uses: argument definitions, parsing, help
// rendering and error messages, including clap's ANSI colouring of its output.
//
// Copyright (c) The `clap` developers; the original `pastel` that this file
// ports is Copyright (c) David Peter and contributors, licensed under
// `MIT OR Apache-2.0`.

/** Default width used to wrap help output. */
const DEFAULT_TERM_WIDTH = 100;

/** Indentation of the two-column help layout. */
const TAB = '  ';

/** Indentation of help text printed on its own line. */
const NEXT_LINE_INDENT = '          ';

/** Width added to the longest label to get the help column. */
const TAB_WIDTH = 2;

/** The display order that the automatically sorted options share. */
const AUTO_DISPLAY_ORDER = 999;

/**
 * The sort key of an option: the lowercased short flag, so that `-h` is shown
 * before `-V`, followed by the long name.
 *
 * @param {Arg} arg
 * @returns {string}
 */
function optionSortKey(arg) {
  const short = arg.shortName === null ? '' : arg.shortName.toLowerCase();
  return `${short}${arg.longName ?? arg.id}`;
}

/** ANSI styles used by clap. */
const STYLE = {
  header: ['\x1b[1m\x1b[4m', '\x1b[0m'],
  literal: ['\x1b[1m', '\x1b[0m'],
  error: ['\x1b[1m\x1b[31m', '\x1b[0m'],
  invalid: ['\x1b[33m', '\x1b[0m'],
  valid: ['\x1b[32m', '\x1b[0m'],
  plain: ['', ''],
};

/**
 * Whether ANSI colours should be used, following the rules of the `anstream`
 * crate that clap uses: `NO_COLOR` disables colours, `CLICOLOR_FORCE` enables
 * them, and otherwise colours are used only on a terminal.
 *
 * @param {NodeJS.WriteStream} stream
 * @returns {boolean}
 */
export function useColor(stream) {
  if (nonEmpty(process.env.NO_COLOR)) {
    return false;
  }
  if (nonEmpty(process.env.CLICOLOR_FORCE)) {
    return true;
  }
  if (process.env.CLICOLOR === '0') {
    return false;
  }
  return stream.isTTY === true;
}

/**
 * @param {string | undefined} value
 * @returns {boolean}
 */
function nonEmpty(value) {
  return value !== undefined && value !== '';
}

/** The argument actions used by pastel. */
export const ArgAction = {
  Set: 'Set',
  SetTrue: 'SetTrue',
  Append: 'Append',
  Help: 'Help',
  Version: 'Version',
};

/**
 * A command-line argument: an option or a positional.
 */
export class Arg {
  /**
   * @param {string} id
   */
  constructor(id) {
    this.id = id;
    /** @type {string | null} */ this.longName = null;
    /** @type {string | null} */ this.shortName = null;
    /** @type {string | null} */ this.valueName = null;
    /** @type {string | null} */ this.help = null;
    /** @type {string | null} */ this.longHelp = null;
    /** @type {string} */ this.action = ArgAction.Set;
    /** @type {string | null} */ this.defaultValue = null;
    /** @type {string[] | null} */ this.possibleValues = null;
    this.ignoreCase = false;
    this.required = false;
    this.multiple = false;
    this.hide = false;
    this.hideDefaultValue = false;
    this.hidePossibleValues = false;
    this.positional = false;
    /** @type {boolean} */ this.isAuto = false;
    this.displayOrder = 999;
  }

  /** @param {string} long @returns {Arg} */
  long(long) {
    this.longName = long;
    return this;
  }

  /** @param {string} short @returns {Arg} */
  short(short) {
    this.shortName = short;
    return this;
  }

  /** @param {string} valueName @returns {Arg} */
  value_name(valueName) {
    this.valueName = valueName;
    return this;
  }

  /** @param {string} help @returns {Arg} */
  helpText(help) {
    this.help = help;
    return this;
  }

  /** @param {string} help @returns {Arg} */
  longHelpText(help) {
    this.longHelp = help;
    return this;
  }

  /** @param {string} action @returns {Arg} */
  actionIs(action) {
    this.action = action;
    return this;
  }

  /** @param {string} value @returns {Arg} */
  default(value) {
    this.defaultValue = value;
    return this;
  }

  /** @param {string[]} values @returns {Arg} */
  possible(values) {
    this.possibleValues = values;
    return this;
  }

  /** @returns {Arg} */
  ignore_case() {
    this.ignoreCase = true;
    return this;
  }

  /** @returns {Arg} */
  isRequired() {
    this.required = true;
    return this;
  }

  /** @returns {Arg} */
  isMultiple() {
    this.multiple = true;
    return this;
  }

  /** @returns {Arg} */
  isHidden() {
    this.hide = true;
    return this;
  }

  /** @returns {Arg} */
  hideDefault() {
    this.hideDefaultValue = true;
    return this;
  }

  /** @returns {Arg} */
  hidePossible() {
    this.hidePossibleValues = true;
    return this;
  }

  /**
   * Whether this argument takes a value.
   *
   * @returns {boolean}
   */
  takesValue() {
    return this.action === ArgAction.Set || this.action === ArgAction.Append;
  }

  /**
   * @returns {string}
   */
  getValueName() {
    return this.valueName ?? this.id;
  }

  /**
   * The label used in help output, like `-s, --colorspace <name>` or
   * `[color]...`.
   *
   * @returns {string}
   */
  label() {
    if (this.positional) {
      const open = this.required ? '<' : '[';
      const close = this.required ? '>' : ']';
      return `${open}${this.getValueName()}${close}${this.multiple ? '...' : ''}`;
    }
    let label = '';
    if (this.shortName !== null) {
      label += `-${this.shortName}`;
    } else {
      label += '    ';
    }
    if (this.longName !== null) {
      label += `${this.shortName !== null ? ', ' : ''}--${this.longName}`;
    }
    if (this.takesValue()) {
      label += ` <${this.getValueName()}>`;
    }
    return label;
  }

  /**
   * The name of the argument used in error messages, like `--colorspace <name>`
   * or `[type]`.
   *
   * @returns {string}
   */
  errorName() {
    if (this.positional) {
      return this.label();
    }
    let name = `--${this.longName ?? this.id}`;
    if (this.takesValue()) {
      name += ` <${this.getValueName()}>`;
    }
    return name;
  }
}

/**
 * A command: the program itself or one of its subcommands.
 */
export class Command {
  /**
   * @param {string} name
   */
  constructor(name) {
    this.name = name;
    /** @type {string[]} */ this.aliases = [];
    /** @type {string | null} */ this.about = null;
    /** @type {string | null} */ this.longAbout = null;
    /** @type {Arg[]} */ this.args = [];
    /** @type {Command[]} */ this.subcommands = [];
    this.subcommandRequired = false;
    this.allowNegativeNumbers = false;
    this.isHelpCommand = false;
    /** @type {Command | null} */ this.parent = null;
    /** @type {string | null} */ this.binName = null;
    /** @type {number} */ this.positionalIndex = 0;
    /** @type {number} */ this.optionIndex = 0;
    this.autoDisplayOrder = true;
  }

  /**
   * Disable the automatic display order of the options, like clap's
   * `next_display_order(None)`: they are then sorted by their name.
   *
   * @returns {Command}
   */
  nextDisplayOrderNone() {
    this.autoDisplayOrder = false;
    return this;
  }

  /** @param {string} alias @returns {Command} */
  alias(alias) {
    this.aliases.push(alias);
    return this;
  }

  /** @param {string} about @returns {Command} */
  aboutText(about) {
    this.about = about;
    return this;
  }

  /** @param {string} about @returns {Command} */
  longAboutText(about) {
    this.longAbout = about;
    return this;
  }

  /**
   * Declare an argument.
   *
   * @param {Arg} arg
   * @returns {Command}
   */
  arg(arg) {
    arg.positional = arg.longName === null && arg.shortName === null;
    if (arg.positional) {
      this.positionalIndex += 1;
      arg.displayOrder = this.positionalIndex;
    } else if (this.autoDisplayOrder) {
      arg.displayOrder = this.optionIndex;
      this.optionIndex += 1;
    } else {
      // All options share a display order and are sorted by their name.
      arg.displayOrder = AUTO_DISPLAY_ORDER;
    }
    this.args.push(arg);
    return this;
  }

  /** @param {Command} subcommand @returns {Command} */
  subcommand(subcommand) {
    subcommand.parent = this;
    this.subcommands.push(subcommand);
    return this;
  }

  /** @returns {Command} */
  requiresSubcommand() {
    this.subcommandRequired = true;
    return this;
  }

  /** @returns {Command} */
  allowNegativeNumbersSet() {
    this.allowNegativeNumbers = true;
    return this;
  }

  /**
   * Add the automatic help (and version) arguments, mirroring what clap does
   * when a command is built.
   *
   * @returns {Command}
   */
  buildHelpArgs() {
    if (this.isHelpCommand) {
      return this;
    }
    const longContent = this.useLongHelp();
    const help = new Arg('help')
      .short('h')
      .long('help')
      .actionIs(ArgAction.Help)
      .helpText(longContent ? "Print help (see more with '--help')" : 'Print help');
    if (longContent) {
      help.longHelp = "Print help (see a summary with '-h')";
    }
    help.isAuto = true;
    help.displayOrder = AUTO_DISPLAY_ORDER;
    this.args.push(help);

    if (this.name === 'pastel') {
      const version = new Arg('version')
        .short('V')
        .long('version')
        .actionIs(ArgAction.Version)
        .helpText('Print version');
      version.isAuto = true;
      version.displayOrder = AUTO_DISPLAY_ORDER;
      this.args.push(version);
    }
    return this;
  }

  /**
   * @param {number} index 1-based positional index
   * @returns {Arg | undefined}
   */
  positionalAt(index) {
    return this.args.find((arg) => arg.positional && arg.displayOrder === index);
  }

  /**
   * @param {string} long
   * @returns {Arg | undefined}
   */
  findLong(long) {
    return this.args.find((arg) => !arg.positional && arg.longName === long);
  }

  /**
   * @param {string} short
   * @returns {Arg | undefined}
   */
  findShort(short) {
    return this.args.find((arg) => !arg.positional && arg.shortName === short);
  }

  /**
   * @param {string} name
   * @returns {Command | undefined}
   */
  findSubcommand(name) {
    return this.subcommands.find(
      (sub) => sub.name === name || sub.aliases.includes(name),
    );
  }

  /**
   * All subcommand names and aliases, in declaration order.
   *
   * @returns {string[]}
   */
  /**
   * The argument with the given id, if this command has it.
   *
   * @param {string} id
   * @returns {Arg | undefined}
   */
  findArg(id) {
    return this.args.find((arg) => arg.id === id);
  }

  allSubcommandNames() {
    /** @type {string[]} */
    const names = [];
    for (const sub of this.subcommands) {
      names.push(sub.name, ...sub.aliases);
    }
    return names;
  }

  /**
   * The full name of this command, like `pastel mix`. The name of the program
   * itself is the name of the executable, like the original's `bin_name`,
   * which its command line library takes from `argv[0]`.
   *
   * @returns {string}
   */
  usageName() {
    if (this.parent === null) {
      return this.binName ?? this.name;
    }
    return `${this.parent.usageName()} ${this.name}`;
  }

  /**
   * Whether the long help format is used for `--help`.
   *
   * @returns {boolean}
   */
  useLongHelp() {
    return this.longAbout !== null || this.args.some((arg) => arg.longHelp !== null);
  }

  /**
   * The visible positional arguments, in declaration order.
   *
   * @returns {Arg[]}
   */
  positionals() {
    return this.args.filter((arg) => arg.positional && !arg.hide);
  }

  /**
   * The visible options, sorted as clap sorts them.
   *
   * @returns {Arg[]}
   */
  options() {
    return this.args
      .filter((arg) => !arg.positional && !arg.hide)
      .sort((a, b) => {
        if (a.displayOrder !== b.displayOrder) {
          return a.displayOrder - b.displayOrder;
        }
        const aKey = optionSortKey(a);
        const bKey = optionSortKey(b);
        return aKey < bKey ? -1 : aKey > bKey ? 1 : 0;
      });
  }

  /**
   * Whether the command has any visible option besides the automatic help and
   * version arguments.
   *
   * @returns {boolean}
   */
  hasRealOptions() {
    return this.options().some((arg) => !arg.isAuto);
  }
}

/**
 * Wraps text in the ANSI styles used by clap.
 */
class Painter {
  /**
   * @param {boolean} color
   */
  constructor(color) {
    this.color = color;
  }

  /**
   * @param {string} style
   * @param {string} text
   * @returns {string}
   */
  paint(style, text) {
    if (!this.color) {
      return text;
    }
    const [start, end] = STYLE[style] ?? STYLE.plain;
    return `${start}${text}${end}`;
  }
}

/**
 * Display width of a string: one column per character, two for East Asian wide
 * characters, and zero for control characters.
 *
 * @param {string} text
 * @returns {number}
 */
export function displayWidth(text) {
  let width = 0;
  for (const char of text) {
    const codePoint = /** @type {number} */ (char.codePointAt(0));
    if (codePoint < 0x20 || codePoint === 0x7f) {
      continue;
    }
    if (
      (codePoint >= 0x1100 && codePoint <= 0x115f) ||
      (codePoint >= 0x2e80 && codePoint <= 0xa4cf) ||
      (codePoint >= 0xac00 && codePoint <= 0xd7a3) ||
      (codePoint >= 0xf900 && codePoint <= 0xfaff) ||
      (codePoint >= 0xfe30 && codePoint <= 0xfe6f) ||
      (codePoint >= 0xff00 && codePoint <= 0xff60) ||
      (codePoint >= 0xffe0 && codePoint <= 0xffe6) ||
      (codePoint >= 0x20000 && codePoint <= 0x3fffd)
    ) {
      width += 2;
    } else {
      width += 1;
    }
  }
  return width;
}

/**
 * The width available for help output: from `COLUMNS`, capped at 100.
 *
 * @returns {number}
 */
export function termWidth() {
  const columns = process.env.COLUMNS;
  if (columns !== undefined && /^\+?[0-9]+$/.test(columns)) {
    return Math.min(Number.parseInt(columns, 10), DEFAULT_TERM_WIDTH);
  }
  return DEFAULT_TERM_WIDTH;
}

/**
 * Split a line of text into its leading whitespace and its words, where every
 * word is followed by the run of spaces after it.
 *
 * A line that consists only of spaces has no words and produces no output.
 *
 * @param {string} line
 * @returns {{ prefix: string, words: { text: string, width: number, whitespace: string, whitespaceWidth: number }[] } | null}
 */
/**
 * A word of a help line: its text without the trailing spaces, the display
 * width of that text, and the spaces that follow it.
 *
 * @typedef {object} Word
 * @property {string} text
 * @property {number} width
 * @property {string} whitespace
 * @property {number} whitespaceWidth
 */

/**
 * Split a line into the spaces that lead it and its words, like the ASCII
 * space word separator of the `textwrap` library.
 *
 * @param {string} line - the line, without its trailing newline
 * @returns {{ lead: string, words: Word[] } | null} null for a line that is
 *     only spaces
 */
function parseSegment(line) {
  let i = 0;
  while (i < line.length && line[i] === ' ') {
    i += 1;
  }
  if (i > 0 && i === line.length) {
    return null;
  }
  const lead = line.slice(0, i);
  /** @type {Word[]} */
  const words = [];
  while (i < line.length) {
    const start = i;
    while (i < line.length && line[i] !== ' ') {
      i += 1;
    }
    const text = line.slice(start, i);
    const whitespaceStart = i;
    while (i < line.length && line[i] === ' ') {
      i += 1;
    }
    words.push({
      text,
      width: displayWidth(text),
      whitespace: line.slice(whitespaceStart, i),
      whitespaceWidth: i - whitespaceStart,
    });
  }
  return { lead, words };
}


/**
 * Split a string into segments, each keeping its trailing newline.
 *
 * @param {string} text
 * @returns {string[]}
 */
function splitKeepNewlines(text) {
  /** @type {string[]} */
  const segments = [];
  let start = 0;
  for (let i = 0; i < text.length; i += 1) {
    if (text[i] === '\n') {
      segments.push(text.slice(start, i + 1));
      start = i + 1;
    }
  }
  if (start < text.length || text.length === 0) {
    segments.push(text.slice(start));
  }
  return segments;
}

/**
 * Wrap text at the given width, keeping the original line structure.
 *
 * This mirrors clap's vendored textwrap: the text is split into lines (each
 * keeping its trailing newline), every line is wrapped on its own with a greedy
 * first-fit algorithm, and the given indent is prepended to every wrapped line
 * but the first, unless `indentFirstLine` is set. Trailing spaces are kept at
 * the end of a line, but dropped where the text is broken.
 *
 * @param {string} text
 * @param {number} width
 * @param {string} indent
 * @param {boolean} [indentFirstLine]
 * @returns {string}
 */
export function wrapText(text, width, indent = '', indentFirstLine = false) {
  const output = [];
  let firstLine = true;
  for (const segment of splitKeepNewlines(text)) {
    const hasNewline = segment.endsWith('\n');
    const line = hasNewline ? segment.slice(0, -1) : segment;
    const parsed = parseSegment(line);
    if (parsed === null) {
      // A line of only spaces wraps to nothing.
      continue;
    }
    const { lead, words } = parsed;

    // Wrap the words of the line, with the line's own leading spaces as the
    // indent of every wrapped line. Spaces are dropped where the text breaks,
    // but kept at the end of a line.
    const contentWidth = width - displayWidth(lead);
    const wrapped = [];
    let current = '';
    let currentWidth = 0;
    let hasWord = false;
    /** The whitespace of the last word added to the current line. */
    let trailingWhitespaceWidth = 0;
    for (const word of words) {
      if (hasWord && currentWidth + word.width > contentWidth) {
        wrapped.push(trimRight(current));
        current = '';
        currentWidth = 0;
      }
      current += `${word.text}${word.whitespace}`;
      currentWidth += word.width + word.whitespaceWidth;
      trailingWhitespaceWidth = word.whitespaceWidth;
      hasWord = true;
    }
    // The trailing whitespace of the last word counts towards the width of
    // the line: when it does not fit, it is moved to a line of its own (which
    // renders as an empty line).
    if (hasWord && trailingWhitespaceWidth > 0 && currentWidth > contentWidth) {
      wrapped.push(trimRight(current));
      wrapped.push('');
    } else {
      wrapped.push(current);
    }

    for (const [index, wrappedLine] of wrapped.entries()) {
      const lineIndent = firstLine && !indentFirstLine ? '' : indent;
      const newline =
        index === wrapped.length - 1 && hasNewline
          ? '\n'
          : index < wrapped.length - 1
            ? '\n'
            : '';
      output.push(`${lineIndent}${lead}${wrappedLine}${newline}`);
      firstLine = false;
    }
  }
  return output.join('');
}

function trimRight(text) {
  let end = text.length;
  while (end > 0 && text[end - 1] === ' ') {
    end -= 1;
  }
  return text.slice(0, end);
}

/**
 * Remove trailing spaces and newlines.
 *
 * @param {string} text
 * @returns {string}
 */
function trimWhitespace(text) {
  let end = text.length;
  while (end > 0 && (text[end - 1] === ' ' || text[end - 1] === '\n')) {
    end -= 1;
  }
  return text.slice(0, end);
}

/**
 * Render a `Usage:` line.
 *
 * @param {Command} cmd
 * @param {Painter} painter
 * @param {string[]} usedIds arguments given explicitly, in the order given
 * @returns {string}
 */
function renderUsage(cmd, painter, usedIds = []) {
  if (usedIds.length === 0) {
    return helpUsage(cmd, painter);
  }
  return smartUsage(cmd, painter, usedIds);
}

/**
 * The usage line shown in help output and in generic errors.
 *
 * @param {Command} cmd
 * @param {Painter} painter
 * @returns {string}
 */
function helpUsage(cmd, painter) {
  const parts = [painter.paint('literal', cmd.usageName())];
  if (cmd.hasRealOptions()) {
    parts.push('[OPTIONS]');
  }
  for (const arg of cmd.positionals()) {
    parts.push(arg.label());
  }
  if (cmd.subcommands.length > 0) {
    parts.push(cmd.subcommandRequired ? '<COMMAND>' : '[COMMAND]');
  }
  return parts.join(' ');
}

/**
 * The usage line shown once arguments have been given: options that were used
 * are listed, and positional arguments are shown as required if they were used
 * or are required anyway.
 *
 * @param {Command} cmd
 * @param {Painter} painter
 * @param {string[]} usedIds
 * @returns {string}
 */
function smartUsage(cmd, painter, usedIds) {
  const parts = [painter.paint('literal', cmd.usageName())];

  // The options that were used, in the order in which they were given.
  for (const id of usedIds) {
    const arg = cmd.findArg(id);
    if (arg !== undefined && !arg.positional) {
      parts.push(argUsage(arg, painter));
    }
  }

  // The positional arguments, required ones and used ones in angle brackets.
  for (const arg of cmd.positionals()) {
    parts.push(arg.required || usedIds.includes(arg.id) ? argUsageName(arg) : arg.label());
  }

  if (cmd.subcommands.length > 0) {
    parts.push(cmd.subcommandRequired ? '<COMMAND>' : '[COMMAND]');
  }
  return parts.join(' ');
}

/**
 * An option as it appears in a usage line: the flag is styled as a literal.
 *
 * @param {Arg} arg
 * @param {Painter} painter
 * @returns {string}
 */
function argUsage(arg, painter) {
  if (arg.positional) {
    return arg.label();
  }
  let usage = painter.paint('literal', `--${arg.longName ?? arg.id}`);
  if (arg.takesValue()) {
    usage += ` <${arg.getValueName()}>`;
  }
  return usage;
}

/**
 * The name of a positional argument in a usage line, like `<color>...`.
 *
 * @param {Arg} arg
 * @returns {string}
 */
function argUsageName(arg) {
  return `<${arg.getValueName()}>${arg.multiple ? '...' : ''}`;
}

/**
 * The `[default: …] [possible values: …]` additions to an argument's help.
 *
 * @param {Arg} arg
 * @param {boolean} useLong
 * @param {Painter} painter
 * @returns {string}
 */
function specValues(arg, useLong) {
  const specs = [];
  if (arg.takesValue() && !arg.hideDefaultValue && arg.defaultValue !== null) {
    specs.push(`[default: ${arg.defaultValue}]`);
  }
  if (!arg.hidePossibleValues && arg.possibleValues !== null) {
    specs.push(`[possible values: ${arg.possibleValues.join(', ')}]`);
  }
  return useLong ? specs.join('\n') : specs.join(' ');
}

/**
 * Whether an argument's help goes onto its own line, following clap's
 * heuristic.
 *
 * @param {Arg} arg
 * @param {number} longest
 * @param {number} width
 * @returns {boolean}
 */
function needsNextLineHelp(arg, longest, width) {
  const spec = specValues(arg, false);
  const helpWidth = displayWidth(arg.help ?? '') + displayWidth(spec);
  const taken = longest + TAB_WIDTH * 2;
  return width >= taken && taken / width > 0.4 && helpWidth > width - taken;
}

/**
 * Render a section of arguments.
 *
 * @param {Arg[]} args
 * @param {string} header
 * @param {boolean} useLong
 * @param {number} width
 * @param {Painter} painter
 * @param {boolean} longContent whether the command has any long help content
 * @returns {string}
 */
function renderArgs(args, header, useLong, width, painter, longContent) {
  const longest = Math.max(2, ...args.map((arg) => displayWidth(arg.label())));
  const nextLineHelp = useLong || args.some((arg) => needsNextLineHelp(arg, longest, width));

  const entries = [];
  for (const [index, arg] of args.entries()) {
    if (index !== 0 && useLong) {
      entries.push('\n');
    }
    entries.push(renderArg(arg, nextLineHelp, longest, useLong, width, painter, longContent));
  }
  return `${painter.paint('header', header)}\n${entries.join('')}`;
}

/**
 * Render a single argument's help entry.
 *
 * @param {Arg} arg
 * @param {boolean} nextLineHelp
 * @param {number} longest
 * @param {boolean} useLong
 * @param {number} width
 * @param {Painter} painter
 * @param {boolean} longContent
 * @returns {string}
 */
function renderArg(arg, nextLineHelp, longest, useLong, width, painter, longContent) {
  const help = helpTextFor(arg, useLong, longContent);
  const spec = specValues(arg, useLong);
  let text = help;
  if (spec !== '') {
    if (text !== '') {
      text += useLong ? '\n\n' : ' ';
    }
    text += spec;
  }

  const label = argLabel(arg, painter);
  let rendered;
  if (nextLineHelp) {
    const wrapped = wrapText(text, width - NEXT_LINE_INDENT.length, NEXT_LINE_INDENT, true);
    rendered = `${TAB}${label}\n${wrapped}`;
  } else {
    const indentWidth = TAB.length + longest + TAB_WIDTH;
    const indent = ' '.repeat(indentWidth);
    const padding = ' '.repeat(Math.max(0, longest - displayWidth(argLabel(arg, new Painter(false))) + TAB_WIDTH));
    const wrapped = wrapText(text, width - indentWidth, indent);
    rendered = `${TAB}${label}${padding}${wrapped}`;
  }
  return `${trimWhitespace(rendered)}\n`;
}

/**
 * The styled label of an argument.
 *
 * @param {Arg} arg
 * @param {Painter} painter
 * @returns {string}
 */
function argLabel(arg, painter) {
  if (arg.positional) {
    return arg.label();
  }
  let label = '';
  if (arg.shortName !== null) {
    label += painter.paint('literal', `-${arg.shortName}`);
  } else {
    label += '    ';
  }
  if (arg.longName !== null) {
    label += `${arg.shortName !== null ? ', ' : ''}${painter.paint('literal', `--${arg.longName}`)}`;
  }
  if (arg.takesValue()) {
    label += ` <${arg.getValueName()}>`;
  }
  return label;
}

/**
 * The help text of an argument, with clap's adjustments for the help argument.
 *
 * @param {Arg} arg
 * @param {boolean} useLong
 * @param {boolean} longContent whether the command has any long help content
 * @returns {string}
 */
function helpTextFor(arg, useLong, longContent) {
  void longContent;
  if (useLong) {
    return arg.longHelp ?? arg.help ?? '';
  }
  return arg.help ?? '';
}

/**
 * Render the subcommand list of a command.
 *
 * @param {Command} cmd
 * @param {number} width
 * @param {Painter} painter
 * @returns {string}
 */
function renderSubcommands(cmd, width, painter) {
  const subs = [...cmd.subcommands].sort((a, b) =>
    a.name < b.name ? -1 : a.name > b.name ? 1 : 0,
  );
  const longest = Math.max(2, ...subs.map((sub) => displayWidth(sub.name)));
  const nextLineHelp = subs.some(
    (sub) =>
      width >= longest + TAB_WIDTH * 2 &&
      (longest + TAB_WIDTH * 2) / width > 0.4 &&
      displayWidth(sub.about ?? '') > width - (longest + TAB_WIDTH * 2),
  );

  const entries = [];
  for (const [index, sub] of subs.entries()) {
    const label = painter.paint('literal', sub.name);
    const about = sub.about ?? '';
    if (nextLineHelp) {
      entries.push(
        `${TAB}${label}\n${wrapText(about, width - NEXT_LINE_INDENT.length, NEXT_LINE_INDENT, true)}`,
      );
    } else {
      const indentWidth = TAB.length + longest + TAB_WIDTH;
      const indent = ' '.repeat(indentWidth);
      const padding = ' '.repeat(Math.max(0, longest - displayWidth(sub.name) + TAB_WIDTH));
      entries.push(
        `${TAB}${label}${padding}${wrapText(about, width - indentWidth, indent)}`,
      );
    }
    if (index !== subs.length - 1) {
      entries.push('\n');
    }
  }
  return `${painter.paint('header', 'Commands:')}\n${entries.join('')}\n`;
}

/**
 * Render a command's help.
 *
 * @param {Command} cmd
 * @param {boolean} useLong
 * @param {boolean} color
 * @returns {string}
 */
export function renderHelp(cmd, useLong, color) {
  const painter = new Painter(color);
  const width = termWidth();
  const output = [];

  const about = useLong ? cmd.longAbout ?? cmd.about : cmd.about;
  if (about !== null && about !== '') {
    output.push(`${wrapText(about, width)}\n`);
  }
  output.push('\n');
  output.push(`${painter.paint('header', 'Usage:')} ${renderUsage(cmd, painter)}\n`);
  output.push('\n');

  const sections = [];
  if (cmd.subcommands.length > 0) {
    sections.push(renderSubcommands(cmd, width, painter));
  }
  if (cmd.positionals().length > 0) {
    sections.push(
      renderArgs(cmd.positionals(), 'Arguments:', useLong, width, painter, cmd.useLongHelp()),
    );
  }
  if (cmd.options().length > 0) {
    sections.push(
      renderArgs(cmd.options(), 'Options:', useLong, width, painter, cmd.useLongHelp()),
    );
  }
  if (sections.length > 0) {
    output.push(sections.join('\n'));
  }
  return output.join('');
}

/**
 * The similarity threshold above which clap suggests alternatives.
 */
const SUGGESTION_THRESHOLD = 0.7;

/**
 * The Jaro similarity of two strings, as implemented by the `strsim` crate that
 * clap uses.
 *
 * @param {string} a
 * @param {string} b
 * @returns {number}
 */
export function jaro(a, b) {
  if (a === b) {
    return 1;
  }
  const aChars = [...a];
  const bChars = [...b];
  if (aChars.length === 0 || bChars.length === 0) {
    return 0;
  }
  const searchRange = Math.max(
    0,
    Math.trunc(Math.max(aChars.length, bChars.length) / 2) - 1,
  );
  const consumed = new Array(bChars.length).fill(false);
  /** @type {[number, number][]} */
  const matchedPairs = [];
  for (let i = 0; i < aChars.length; i += 1) {
    const minBound = i > searchRange ? i - searchRange : 0;
    const maxBound = Math.min(bChars.length - 1, i + searchRange);
    if (minBound > maxBound) {
      continue;
    }
    for (let j = 0; j < bChars.length; j += 1) {
      if (minBound <= j && j <= maxBound && aChars[i] === bChars[j] && !consumed[j]) {
        consumed[j] = true;
        matchedPairs.push([i, j]);
        break;
      }
    }
  }
  const m = matchedPairs.length;
  if (m === 0) {
    return 0;
  }
  // The matched characters of both strings are compared in the order in which
  // they appear; half of the positions that differ are transpositions.
  const bOrder = matchedPairs.map(([, j]) => j).sort((x, y) => x - y);
  let mismatches = 0;
  for (let k = 0; k < m; k += 1) {
    if (aChars[matchedPairs[k][0]] !== bChars[bOrder[k]]) {
      mismatches += 1;
    }
  }
  const transpositions = Math.trunc(mismatches / 2);
  return (m / aChars.length + m / bChars.length + (m - transpositions) / m) / 3;
}

/**
 * Suggest similar values, ordered like clap orders them: by increasing
 * confidence, keeping the original order for equal confidence.
 *
 * @param {string} value
 * @param {string[]} candidates
 * @returns {string[]}
 */
export function didYouMean(value, candidates) {
  return candidates
    .map((candidate, index) => ({ candidate, index, score: jaro(value, candidate) }))
    .filter((entry) => entry.score > SUGGESTION_THRESHOLD)
    .sort((a, b) => a.score - b.score || a.index - b.index)
    .map((entry) => entry.candidate);
}

/**
 * An error or message from the argument parser, rendered like clap renders it.
 */
export class ClapError extends Error {
  /**
   * @param {object} options
   * @param {string} options.kind
   * @param {Command} [options.command]
   * @param {Arg} [options.arg]
   * @param {string} [options.value]
   * @param {string[]} [options.suggestions]
   * @param {string} [options.usage]
   * @param {string} [options.tip]
   * @param {boolean} [options.showPossibleValues]
   * @param {string} [options.text]
   * @param {string} [options.stream]
   * @param {number} [options.exitCode]
   */
  constructor(options) {
    super(options.kind);
    this.kind = options.kind;
    this.command = options.command ?? null;
    this.subcommands = options.subcommands ?? null;
    this.arg = options.arg ?? null;
    this.value = options.value ?? null;
    this.suggestions = options.suggestions ?? [];
    this.usage = options.usage ?? null;
    this.tip = options.tip ?? null;
    this.showPossibleValues = options.showPossibleValues ?? false;
    this.text = options.text ?? null;
    this.stream = options.stream ?? 'stderr';
    this.exitCode = options.exitCode ?? 2;
  }

  /**
   * Render the full text of the message, with colours if requested.
   *
   * @param {boolean} color
   * @returns {string}
   */
  render(color) {
    const painter = new Painter(color);
    if (
      this.kind === 'display-help' ||
      this.kind === 'display-version' ||
      this.kind === 'arg-required-else-help'
    ) {
      return /** @type {string} */ (this.text);
    }
    const lines = [this.errorLine(painter)];
    if (this.kind === 'missing-subcommand' && this.subcommands !== null) {
      const names = this.subcommands.map((name) => painter.paint('valid', name)).join(', ');
      lines.push(`  [subcommands: ${names}]`);
    }
    if (this.showPossibleValues && this.arg !== null) {
      lines.push(possibleValuesLine(this.arg, painter));
    }
    const parts = [lines.join('\n')];
    if (this.tip !== null) {
      parts.push(`  ${painter.paint('valid', 'tip:')} ${this.tip(painter)}`);
    }
    if (this.usage !== null) {
      parts.push(`${painter.paint('header', 'Usage:')} ${this.usage}`);
    }
    parts.push(`For more information, try '${painter.paint('literal', '--help')}'.`);
    return `${parts.join('\n\n')}\n`;
  }

  /**
   * The `error: …` line of the message.
   *
   * @param {Painter} painter
   * @returns {string}
   */
  errorLine(painter) {
    switch (this.kind) {
      case 'missing-subcommand':
        return `${painter.paint('error', 'error:')} '${painter.paint('invalid', this.command.name)}' requires a subcommand but one was not provided`;
      case 'missing-required':
        return `${painter.paint('error', 'error:')} the following required arguments were not provided:\n${this.suggestions
          .map((name) => `  ${painter.paint('valid', name)}`)
          .join('\n')}`;
      case 'unrecognized-subcommand':
        return `${painter.paint('error', 'error:')} unrecognized subcommand '${painter.paint('invalid', this.value)}'`;
      case 'unknown-argument':
      case 'subcommand-exists':
        return `${painter.paint('error', 'error:')} unexpected argument '${painter.paint('invalid', this.value)}' found`;
      case 'invalid-value':
        return `${painter.paint('error', 'error:')} invalid value '${painter.paint('invalid', this.value)}' for '${painter.paint('literal', this.arg.errorName())}'`;
      case 'empty-value':
        return `${painter.paint('error', 'error:')} a value is required for '${painter.paint('invalid', this.arg.errorName())}' but none was supplied`;
      case 'too-many-values':
        return `${painter.paint('error', 'error:')} unexpected value '${painter.paint('invalid', this.value)}' for '${painter.paint('literal', this.arg.errorName())}' found; no more were expected`;
      case 'argument-conflict':
        return `${painter.paint('error', 'error:')} the argument '${painter.paint('invalid', this.arg.errorName())}' cannot be used multiple times`;
      default:
        return `${painter.paint('error', 'error:')} ${this.value}`;
    }
  }
}

/**
 * The line listing the possible values of an argument, shown in some errors.
 *
 * @param {Arg} arg
 * @param {Painter} painter
 * @returns {string}
 */
function possibleValuesLine(arg, painter) {
  const values = (arg.possibleValues ?? [])
    .map((value) => painter.paint('valid', value))
    .join(', ');
  return `  [possible values: ${values}]`;
}

/**
 * The parsed arguments of a command.
 */
export class Matches {
  constructor() {
    /** @type {Map<string, { values: string[], source: string, count: number }>} */
    this.values = new Map();
    /** @type {string[]} ids of arguments given explicitly, in order */
    this.used = [];
  }

  /**
   * @param {string} id
   * @param {string} value
   */
  add(id, value) {
    const entry = this.values.get(id) ?? { values: [], source: 'commandline', count: 0 };
    entry.values.push(value);
    entry.count += 1;
    this.values.set(id, entry);
    if (!this.used.includes(id)) {
      this.used.push(id);
    }
  }

  /**
   * @param {string} id
   * @param {string} value
   */
  setDefault(id, value) {
    if (!this.values.has(id)) {
      this.values.set(id, { values: [value], source: 'default', count: 0 });
    }
  }

  /**
   * The single value of an argument, or its default.
   *
   * @param {Arg} arg
   * @returns {string | null}
   */
  valueOf(arg) {
    const entry = this.values.get(arg.id);
    if (entry === undefined) {
      return arg.defaultValue;
    }
    return entry.values[entry.values.length - 1] ?? null;
  }

  /**
   * All values of an argument.
   *
   * @param {Arg} arg
   * @returns {string[]}
   */
  valuesOf(arg) {
    const entry = this.values.get(arg.id);
    return entry === undefined ? [] : [...entry.values];
  }

  /**
   * Whether an argument was given explicitly.
   *
   * @param {string} id
   * @returns {boolean}
   */
  has(id) {
    const entry = this.values.get(id);
    return entry !== undefined && entry.source === 'commandline';
  }

  /**
   * The number of times an argument was given explicitly.
   *
   * @param {string} id
   * @returns {number}
   */
  countOf(id) {
    const entry = this.values.get(id);
    return entry === undefined ? 0 : entry.count;
  }

  /**
   * The value of an argument, looked up by the id used to declare it.
   *
   * @param {string} id
   * @returns {string}
   */
  valueOfArg(id) {
    const entry = this.values.get(id);
    if (entry === undefined || entry.values.length === 0) {
      throw new Error(`missing argument: ${id}`);
    }
    return entry.values[entry.values.length - 1];
  }

  /**
   * All values of an argument, looked up by the id used to declare it.
   *
   * @param {string} id
   * @returns {string[]}
   */
  valuesOfArg(id) {
    const entry = this.values.get(id);
    return entry === undefined ? [] : [...entry.values];
  }

  /**
   * Whether a flag argument was given.
   *
   * @param {string} id
   * @returns {boolean}
   */
  flagOf(id) {
    return this.has(id);
  }
}

/**
 * The result of parsing a command line.
 */
export class ParseResult {
  /**
   * @param {Command} command the deepest command that was selected
   * @param {Matches} matches its arguments
   * @param {Matches} rootMatches the arguments of the program itself
   */
  constructor(command, matches, rootMatches) {
    this.command = command;
    this.matches = matches;
    this.rootMatches = rootMatches;
  }
}

/**
 * Whether a token looks like a negative number.
 *
 * @param {string} token
 * @returns {boolean}
 */
function isNumber(token) {
  return /^[-+]?(\d+(\.\d*)?|\.\d+)([eE][-+]?\d+)?$/.test(token);
}

/**
 * The `help` subcommand: print the help of the given subcommands.
 *
 * @param {Command} root
 * @param {string[]} names
 * @param {boolean} color
 * @returns {ClapError}
 */
function helpSubcommand(root, names, color) {
  let cmd = root;
  for (const name of names) {
    const sub = cmd.findSubcommand(name);
    if (sub === undefined) {
      return new ClapError({
        kind: 'unrecognized-subcommand',
        command: cmd,
        value: name,
        usage: helpUsage(cmd, new Painter(color)),
      });
    }
    cmd = sub;
  }
  return new ClapError({
    kind: 'display-help',
    text: renderHelp(cmd, cmd.useLongHelp(), color),
    stream: 'stdout',
    exitCode: 0,
  });
}

/**
 * Parse a command line, following the semantics of the `clap` parser.
 *
 * Values given separately from their option, and positional values, are
 * validated only once the next known argument is parsed or the command line
 * ends; values attached to their option with `=` or directly after a short
 * flag are validated right away.
 *
 * @param {Command} root
 * @param {string[]} argv
 * @returns {ParseResult}
 * @throws {ClapError} for errors, help and version output
 */
export function parse(root, argv) {
  const color = useColor(process.stdout);
  /** @type {Command} */
  let cmd = root;
  const rootMatches = new Matches();
  /** @type {Matches} */
  let matches = rootMatches;
  /** @type {{ arg: Arg, values: string[] } | null} */
  let pending = null;
  let trailing = false;
  let posCounter = 1;
  let longHelpRequested = false;

  /**
   * Validate and store the values that are still outstanding.
   *
   * @returns {void}
   */
  const resolvePending = () => {
    if (pending === null) {
      return;
    }
    const { arg, values } = pending;
    pending = null;
    react(arg, values);
  };

  /**
   * Remember that an argument was given, so that it shows up in usage lines.
   *
   * @param {Arg} arg
   * @returns {void}
   */
  const markUsed = (arg) => {
    if (!matches.used.includes(arg.id)) {
      matches.used.push(arg.id);
    }
  };

  /**
   * Store values for an argument, checking for duplicates and validating the
   * values, like clap's `react`.
   *
   * @param {Arg} arg
   * @param {string[]} values
   * @returns {void}
   */
  const react = (arg, values) => {
    resolvePending();
    if (arg.action === ArgAction.Help) {
      throw new ClapError({
        kind: 'display-help',
        text: renderHelp(cmd, cmd.useLongHelp() && longHelpRequested, color),
        stream: 'stdout',
        exitCode: 0,
        command: cmd,
      });
    }
    if (arg.action === ArgAction.Version) {
      throw new ClapError({
        kind: 'display-version',
        text: 'pastel 0.12.0\n',
        stream: 'stdout',
        exitCode: 0,
      });
    }
    if (arg.action === ArgAction.Set || arg.action === ArgAction.SetTrue) {
      if (matches.values.has(arg.id)) {
        throw new ClapError({
          kind: 'argument-conflict',
          command: cmd,
          arg,
          usage: helpUsage(cmd, new Painter(color)),
        });
      }
    }
    if (arg.takesValue()) {
      validateValues(arg, values);
    }
    if (arg.action === ArgAction.SetTrue) {
      matches.add(arg.id, '');
      return;
    }
    for (const value of values) {
      matches.add(arg.id, value);
    }
  };

  /**
   * Validate values against the possible values of the argument.
   *
   * @param {Arg} arg
   * @param {string[]} values
   * @returns {void}
   */
  const validateValues = (arg, values) => {
    const error = () =>
      new ClapError({
        kind: 'empty-value',
        command: cmd,
        arg,
        showPossibleValues: arg.possibleValues !== null,
      });
    if (values.length === 0) {
      throw error();
    }
    const value = values[values.length - 1];
    if (arg.possibleValues !== null) {
      if (value === '') {
        throw error();
      }
      const matchesValue = arg.possibleValues.some(
        (possible) =>
          possible === value ||
          (arg.ignoreCase && possible.toLowerCase() === value.toLowerCase()),
      );
      if (!matchesValue) {
        const suggestion = didYouMean(value, arg.possibleValues).pop();
        throw new ClapError({
          kind: 'invalid-value',
          command: cmd,
          arg,
          value,
          showPossibleValues: true,
          tip:
            suggestion !== undefined
              ? (painter) => `a similar value exists: '${painter.paint('valid', suggestion)}'`
              : null,
        });
      }
    }
  };

  /**
   * Report an unknown long option.
   *
   * @param {string} name the long option without dashes
   * @param {string[]} remaining args after the current one
   * @returns {ClapError}
   */
  const unknownLong = (name, remaining) => {
    const longs = cmd.options().map((arg) => arg.longName ?? arg.id);
    const suggestion = didYouMean(name, longs).pop();
    /** @type {string | null} */
    let subcommandSuggestion = null;
    const usedForUsage = [...matches.used];
    if (suggestion !== undefined) {
      const suggestedArg = cmd
        .options()
        .find((arg) => (arg.longName ?? arg.id) === suggestion);
      if (suggestedArg !== undefined && !usedForUsage.includes(suggestedArg.id)) {
        usedForUsage.push(suggestedArg.id);
      }
    } else {
      let best = null;
      for (const sub of cmd.subcommands) {
        const position = remaining.indexOf(sub.name);
        if (position === -1) {
          continue;
        }
        const candidate = didYouMean(
          name,
          sub.options().map((arg) => arg.longName ?? arg.id),
        ).pop();
        if (candidate !== undefined && (best === null || position < best.position)) {
          best = { position, candidate, name: sub.name };
        }
      }
      if (best !== null) {
        subcommandSuggestion = `${best.name} --${best.candidate}`;
      }
    }
    /** @type {((painter: Painter) => string) | null} */
    let tip = null;
    if (suggestion !== undefined) {
      tip = (painter) =>
        `a similar argument exists: '${painter.paint('valid', `--${suggestion}`)}'`;
    } else if (subcommandSuggestion !== null) {
      tip = (painter) => `'${painter.paint('valid', subcommandSuggestion)}' exists`;
    } else if (cmd.positionals().length > 0) {
      tip = (painter) =>
        `to pass '${painter.paint('invalid', `--${name}`)}' as a value, use '${painter.paint('valid', `-- --${name}`)}'`;
    }
    return new ClapError({
      kind: 'unknown-argument',
      command: cmd,
      value: `--${name}`,
      tip,
      usage: renderUsage(cmd, new Painter(color), usedForUsage),
    });
  };

  /**
   * Report an unknown short option.
   *
   * @param {string} name the short option, with its dash
   * @returns {ClapError}
   */
  const unknownShort = (name) => {
    /** @type {((painter: Painter) => string) | null} */
    let tip = null;
    if (cmd.positionals().length > 0) {
      tip = (painter) =>
        `to pass '${painter.paint('invalid', name)}' as a value, use '${painter.paint('valid', `-- ${name}`)}'`;
    }
    return new ClapError({
      kind: 'unknown-argument',
      command: cmd,
      value: name,
      tip,
      usage: helpUsage(cmd, new Painter(color)),
    });
  };

  let index = 0;
  while (index < argv.length) {
    const token = argv[index];
    index += 1;

    // The token is a value for the option that is still waiting for one. A
    // token that looks like an option is only used as a value if the command
    // accepts negative numbers.
    if (
      !trailing &&
      pending !== null &&
      !pending.arg.positional &&
      pending.values.length === 0 &&
      (!token.startsWith('-') || token === '-' || (cmd.allowNegativeNumbers && isNumber(token)))
    ) {
      pending.values.push(token);
      markUsed(pending.arg);
      continue;
    }

    if (!trailing) {
      // A subcommand is looked for before anything else, but only for tokens
      // that cannot be options.
      if (cmd.subcommands.length > 0 && (token === '-' || !token.startsWith('-'))) {
        const sub = cmd.findSubcommand(token);
        if (sub !== undefined) {
          resolvePending();
          if (sub.isHelpCommand) {
            throw helpSubcommand(root, argv.slice(index), color);
          }
          cmd = sub;
          matches = new Matches();
          trailing = false;
          posCounter = 1;
          continue;
        }
      }

      if (token === '--') {
        // The `--` ends the options, but an option that is still waiting for
        // its value stays outstanding: the value is validated when the
        // pending argument is resolved, like the original does.
        trailing = true;
        continue;
      }

      if (token.startsWith('--')) {
        const body = token.slice(2);
        const eq = body.indexOf('=');
        const name = eq === -1 ? body : body.slice(0, eq);
        const attached = eq === -1 ? null : body.slice(eq + 1);
        if (name === 'help') {
          longHelpRequested = true;
        }
        const arg = cmd.findLong(name);
        if (arg === undefined) {
          throw unknownLong(name, argv.slice(index));
        }
        if (arg.takesValue()) {
          if (attached !== null) {
            react(arg, [attached]);
          } else {
            resolvePending();
            pending = { arg, values: [] };
          }
        } else if (attached !== null) {
          throw new ClapError({
            kind: 'too-many-values',
            command: cmd,
            arg,
            value: attached,
            // The argument that is still waiting for its value has not been
            // given yet: it does not appear in the usage line.
            usage: renderUsage(
              cmd,
              new Painter(color),
              [
                ...matches.used.filter((id) => pending === null || id !== pending.arg.id),
                arg.id,
              ].filter((id, index, all) => all.indexOf(id) === index),
            ),
          });
        } else {
          react(arg, []);
        }
        continue;
      }

      if (token.startsWith('-') && token !== '-') {
        const rest = token.slice(1);
        let position = 0;
        while (position < rest.length) {
          const char = rest[position];
          const arg = cmd.findShort(char);
          if (arg === undefined) {
            throw unknownShort(`-${char}`);
          }
          if (arg.takesValue()) {
            let value = rest.slice(position + 1);
            let hasValue = value !== '';
            if (value.startsWith('=')) {
              value = value.slice(1);
              hasValue = true;
            }
            if (hasValue) {
              react(arg, [value]);
            } else {
              resolvePending();
              pending = { arg, values: [] };
            }
            break;
          }
          react(arg, []);
          position += 1;
        }
        continue;
      }
    }

    const positional = cmd.positionalAt(posCounter);
    if (positional !== undefined) {
      resolvePending();
      pending = { arg: positional, values: [token] };
      // A positional argument counts as given for usage lines as soon as its
      // token is seen, even though its value is validated later.
      markUsed(positional);
      if (!positional.multiple) {
        posCounter += 1;
      }
      continue;
    }

    // The token does not fit any positional slot.
    if (cmd.subcommands.length > 0 && cmd.findSubcommand(token) !== undefined) {
      throw new ClapError({
        kind: 'subcommand-exists',
        command: cmd,
        value: token,
        tip: (painter) =>
          `subcommand '${painter.paint('valid', token)}' exists; to use it, remove the '--' before it`,
        usage: helpUsage(cmd, new Painter(color)),
      });
    }
    if (cmd.subcommands.length > 0) {
      const suggestions = didYouMean(token, cmd.allSubcommandNames());
      throw new ClapError({
        kind: 'unrecognized-subcommand',
        command: cmd,
        value: token,
        tip:
          suggestions.length === 0
            ? null
            : suggestions.length === 1
              ? (painter) =>
                  `a similar subcommand exists: '${painter.paint('valid', suggestions[0])}'`
              : (painter) =>
                  `some similar subcommands exist: ${suggestions
                    .map((name) => `'${painter.paint('valid', name)}'`)
                    .join(', ')}`,
        usage: helpUsage(cmd, new Painter(color)),
      });
    }
    throw new ClapError({
      kind: 'unknown-argument',
      command: cmd,
      value: token,
      usage: helpUsage(cmd, new Painter(color)),
    });
  }

  resolvePending();

  // A subcommand is required for the program itself.
  if (cmd === root && cmd.subcommandRequired) {
    if (rootMatches.values.size === 0) {
      throw new ClapError({
        kind: 'arg-required-else-help',
        text: renderHelp(root, false, color),
        stream: 'stderr',
        exitCode: 2,
      });
    }
    throw new ClapError({
      kind: 'missing-subcommand',
      command: root,
      subcommands: root.allSubcommandNames(),
      usage: helpUsage(root, new Painter(color)),
    });
  }

  const missing = cmd.positionals().filter(
    (arg) => arg.required && !matches.values.has(arg.id),
  );
  if (missing.length > 0) {
    const used = [...matches.used, ...missing.map((arg) => arg.id)];
    throw new ClapError({
      kind: 'missing-required',
      command: cmd,
      suggestions: missing.map((arg) => argUsageName(arg)),
      usage: renderUsage(cmd, new Painter(color), used),
    });
  }

  // Apply default values.
  for (const arg of cmd.args) {
    if (arg.defaultValue !== null && !matches.values.has(arg.id)) {
      matches.setDefault(arg.id, arg.defaultValue);
    }
  }
  for (const arg of root.args) {
    if (arg.defaultValue !== null && !rootMatches.values.has(arg.id)) {
      rootMatches.setDefault(arg.id, arg.defaultValue);
    }
  }

  return new ParseResult(cmd, matches, rootMatches);
}



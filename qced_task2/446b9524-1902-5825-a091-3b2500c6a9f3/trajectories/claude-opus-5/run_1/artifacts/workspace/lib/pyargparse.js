'use strict';

/**
 * The slice of Python 3.9's `argparse` the command line of this tool needs:
 * optional arguments with `store` and `store_true` actions, abbreviations,
 * `int` conversion and, most importantly, the exact help and error layout
 * CPython 3.9 produces for a given terminal width.
 */

const pyre = require('./pyre');
const { repr } = require('./pystr');

// textwrap's own chunk splitter, used verbatim so that help text is wrapped
// the way Python wraps it.
const WORDSEP_PATTERN = String.raw`
    ( # any whitespace
      [\t\n\x0b\x0c\r ]+
    | # em-dash between words
      (?<=[\w!"'&.,?]) -{2,} (?=\w)
    | # word, possibly hyphenated
      [^\t\n\x0b\x0c\r ]+? (?:
        # hyphenated word
          -(?: (?<=[^\d\W]{2}-) | (?<=[^\d\W]-[^\d\W]-))
          (?= [^\d\W] -? [^\d\W])
        | # end of word
          (?=[\t\n\x0b\x0c\r ]|\Z)
        | # em-dash
          (?<=[\w!"'&.,?]) (?=-{2,}\w)
        )
    )`;

const WHITESPACE_RUN = /[ \t\n\r\f\v]+/g;

// argparse reads arguments like "-5" as values rather than options
const NEGATIVE_NUMBER = /^-\d+$|^-\d*\.\d+$/;

function width(text) {
  return Array.from(text).length;
}

function spaces(count) {
  return ' '.repeat(Math.max(count, 0));
}

/** Python's int() for the strings a command line can carry. */
function pyInt(text) {
  const stripped = text.replace(/^[\s\uFEFF]+|[\s\uFEFF]+$/gu, '');
  if (!/^[+-]?[0-9](?:_?[0-9])*$/.test(stripped)) {
    throw new ValueError();
  }
  return parseInt(stripped.replace(/_/g, ''), 10);
}
pyInt.typeName = 'int';

class ValueError extends Error {}

class ArgumentError extends Error {
  constructor(action, message) {
    super(`argument ${actionName(action)}: ${message}`);
  }
}

class ExitError extends Error {
  constructor(status, message) {
    super(message ?? '');
    this.status = status;
    this.output = message;
  }
}

function actionName(action) {
  return action.optionStrings.join('/');
}

/** HelpFormatter.format_help(): collapse blank runs, end with one newline. */
function finalize(text) {
  return text.replace(/\n\n\n+/g, '\n\n').replace(/^\n+|\n+$/g, '') + '\n';
}

/** Split text into the chunks textwrap would wrap, honouring hyphenation. */
function splitChunks(text) {
  const wordsep = pyre.compile(WORDSEP_PATTERN, pyre.FLAG.VERBOSE);
  const chunks = [];
  let rest = text;
  for (;;) {
    const match = wordsep.exec(rest);
    if (match === null) {
      break;
    }
    const before = rest.slice(0, match.index);
    if (before) {
      chunks.push(before);
    }
    if (match[1]) {
      chunks.push(match[1]);
    }
    rest = rest.slice(match.index + match[0].length);
    if (match[0].length === 0) {
      break;
    }
  }
  if (rest) {
    chunks.push(rest);
  }
  return chunks;
}

/** textwrap.wrap() with argparse's options (greedy, breaking long words). */
function wrapText(text, lineWidth) {
  const chunks = splitChunks(text).reverse();
  const lines = [];
  while (chunks.length) {
    const line = [];
    let lineLen = 0;
    if (lines.length && chunks[chunks.length - 1].trim() === '') {
      chunks.pop();
    }
    while (chunks.length) {
      const length = width(chunks[chunks.length - 1]);
      if (lineLen + length > lineWidth) {
        break;
      }
      line.push(chunks.pop());
      lineLen += length;
    }
    if (chunks.length && width(chunks[chunks.length - 1]) > lineWidth) {
      // break the long word so that something fits on this line
      const spaceLeft = lineWidth < 1 ? 1 : lineWidth - lineLen;
      const chunk = Array.from(chunks[chunks.length - 1]);
      let end = spaceLeft;
      const hyphen = chunk.slice(0, spaceLeft).lastIndexOf('-');
      if (hyphen > 0 && chunk.slice(0, hyphen).some((c) => c !== '-')) {
        end = hyphen + 1;
      }
      line.push(chunk.slice(0, end).join(''));
      chunks[chunks.length - 1] = chunk.slice(end).join('');
    }
    if (line.length && line[line.length - 1].trim() === '') {
      line.pop();
    }
    if (line.length) {
      lines.push(line.join(''));
    }
  }
  return lines;
}

class HelpFormatter {
  constructor(prog, terminalWidth) {
    this.prog = prog;
    this.indentIncrement = 2;
    this.width = terminalWidth - 2;
    this.maxHelpPosition = Math.min(24, Math.max(this.width - 20, this.indentIncrement * 2));
    this.currentIndent = 0;
  }

  formatArgs(action) {
    const metavar = action.metavar ?? action.dest.toUpperCase();
    return action.nargs === 0 ? '' : metavar;
  }

  formatActionInvocation(action) {
    if (action.nargs === 0) {
      return action.optionStrings.join(', ');
    }
    const args = this.formatArgs(action);
    return action.optionStrings.map((option) => `${option} ${args}`).join(', ');
  }

  formatActionsUsage(actions) {
    const parts = [];
    for (const action of actions) {
      const option = action.optionStrings[0];
      let part = action.nargs === 0 ? option : `${option} ${this.formatArgs(action)}`;
      if (!action.required) {
        part = `[${part}]`;
      }
      parts.push(part);
    }
    let text = parts.join(' ');
    text = text.replace(/([[(]) /g, '$1');
    text = text.replace(/ ([\])])/g, '$1');
    text = text.replace(/[[(] *[\])]/g, '');
    text = text.replace(/\(([^|]*)\)/g, '$1');
    return text.trim();
  }

  formatUsage(actions, prefix = 'usage: ') {
    const prog = this.prog;
    let usage = [prog, this.formatActionsUsage(actions)].filter((s) => s).join(' ');

    const textWidth = this.width - this.currentIndent;
    if (width(prefix) + width(usage) > textWidth) {
      // break usage into wrappable parts
      const partRegexp = /\(.*?\)+(?=\s|$)|\[.*?\]+(?=\s|$)|\S+/g;
      const optUsage = this.formatActionsUsage(actions);
      const optParts = optUsage.match(partRegexp) ?? [];

      const getLines = (parts, indent, linePrefix = null) => {
        const lines = [];
        let line = [];
        let lineLen = width(linePrefix === null ? indent : linePrefix) - 1;
        for (const part of parts) {
          if (lineLen + 1 + width(part) > textWidth && line.length) {
            lines.push(indent + line.join(' '));
            line = [];
            lineLen = width(indent) - 1;
          }
          line.push(part);
          lineLen += width(part) + 1;
        }
        if (line.length) {
          lines.push(indent + line.join(' '));
        }
        if (linePrefix !== null) {
          lines[0] = lines[0].slice(indent.length);
        }
        return lines;
      };

      let lines;
      if (width(prefix) + width(prog) <= 0.75 * textWidth) {
        // if prog is short, follow it with the optionals
        const indent = spaces(width(prefix) + width(prog) + 1);
        lines = optParts.length ? getLines([prog, ...optParts], indent, prefix) : [prog];
      } else {
        // if prog is long, put it on its own line
        const indent = spaces(width(prefix));
        lines = [prog, ...getLines(optParts, indent)];
      }
      usage = lines.join('\n');
    }

    return `${prefix}${usage}\n\n`;
  }

  /** The maximum invocation length, which decides the help column. */
  actionMaxLength(actions) {
    let max = 0;
    for (const action of actions) {
      max = Math.max(max, width(this.formatActionInvocation(action)) + this.indentIncrement);
    }
    return max;
  }

  formatAction(action, actionMaxLength) {
    const indent = this.indentIncrement;
    const helpPosition = Math.min(actionMaxLength + 2, this.maxHelpPosition);
    const helpWidth = Math.max(this.width - helpPosition, 11);
    const actionWidth = helpPosition - indent - 2;
    const header = this.formatActionInvocation(action);

    let actionHeader;
    let indentFirst = 0;
    if (!action.help) {
      actionHeader = `${spaces(indent)}${header}\n`;
    } else if (width(header) <= actionWidth) {
      actionHeader = `${spaces(indent)}${header}${spaces(actionWidth - width(header))}  `;
      indentFirst = 0;
    } else {
      actionHeader = `${spaces(indent)}${header}\n`;
      indentFirst = helpPosition;
    }

    const parts = [actionHeader];
    if (action.help && action.help.trim()) {
      const helpText = action.help.replace(WHITESPACE_RUN, ' ').trim();
      const helpLines = wrapText(helpText, helpWidth);
      parts.push(`${spaces(indentFirst)}${helpLines[0]}\n`);
      for (const line of helpLines.slice(1)) {
        parts.push(`${spaces(helpPosition)}${line}\n`);
      }
    } else if (!actionHeader.endsWith('\n')) {
      parts.push('\n');
    }
    return parts.join('');
  }
}

class ArgumentParser {
  constructor({ prog, terminalWidth } = {}) {
    this.prog = prog;
    this.terminalWidth = terminalWidth;
    this.actions = [];
    this.optionStringActions = new Map();
    this.addArgument(['-h', '--help'], {
      action: 'help',
      help: 'show this help message and exit',
    });
  }

  addArgument(optionStrings, options = {}) {
    const dest =
      options.dest ??
      (optionStrings.find((option) => option.startsWith('--')) ?? optionStrings[0])
        .replace(/^-+/, '')
        .replace(/-/g, '_');
    const storeTrue = options.action === 'store_true';
    const action = {
      optionStrings,
      dest,
      nargs: storeTrue || options.action === 'help' ? 0 : null,
      action: options.action ?? 'store',
      help: options.help,
      metavar: options.metavar ?? null,
      default: storeTrue ? false : options.default ?? null,
      required: Boolean(options.required),
      type: options.type ?? null,
    };
    this.actions.push(action);
    for (const option of optionStrings) {
      this.optionStringActions.set(option, action);
    }
    return action;
  }

  formatter() {
    return new HelpFormatter(this.prog, this.terminalWidth);
  }

  formatUsage() {
    return finalize(this.formatter().formatUsage(this.actions));
  }

  formatHelp() {
    const formatter = this.formatter();
    const actionMaxLength = formatter.actionMaxLength(this.actions);
    const entries = this.actions
      .map((action) => formatter.formatAction(action, actionMaxLength))
      .join('');
    return finalize(`${formatter.formatUsage(this.actions)}optional arguments:\n${entries}`);
  }

  error(message) {
    throw new ExitError(2, `${this.formatUsage()}${this.prog}: error: ${message}\n`);
  }

  /** Does `argString` look like an option, and which action does it select? */
  parseOptional(argString) {
    if (!argString || argString[0] !== '-') {
      return null;
    }
    if (NEGATIVE_NUMBER.test(argString)) {
      return null;
    }
    if (this.optionStringActions.has(argString)) {
      return [this.optionStringActions.get(argString), argString, null];
    }
    if (argString.length === 1) {
      return null;
    }
    if (argString.includes('=')) {
      const index = argString.indexOf('=');
      const optionString = argString.slice(0, index);
      if (this.optionStringActions.has(optionString)) {
        return [this.optionStringActions.get(optionString), optionString, argString.slice(index + 1)];
      }
    }
    const tuples = this.optionTuples(argString);
    if (tuples.length > 1) {
      const options = tuples.map(([, optionString]) => optionString).join(', ');
      this.error(`ambiguous option: ${argString} could match ${options}`);
    }
    if (tuples.length === 1) {
      return tuples[0];
    }
    if (argString.includes(' ')) {
      return null;
    }
    return [null, argString, null];
  }

  optionTuples(optionString) {
    const result = [];
    if (optionString.startsWith('--')) {
      const index = optionString.indexOf('=');
      const prefix = index === -1 ? optionString : optionString.slice(0, index);
      const explicitArg = index === -1 ? null : optionString.slice(index + 1);
      for (const [option, action] of this.optionStringActions) {
        if (option.startsWith(prefix)) {
          result.push([action, option, explicitArg]);
        }
      }
    } else {
      const shortOption = optionString.slice(0, 2);
      const shortExplicitArg = optionString.slice(2);
      for (const [option, action] of this.optionStringActions) {
        if (option === shortOption) {
          result.push([action, option, shortExplicitArg]);
        } else if (option.startsWith(optionString)) {
          result.push([action, option, null]);
        }
      }
    }
    return result;
  }

  takeAction(action, argStrings, namespace) {
    if (action.action === 'help') {
      throw new ExitError(0, this.formatHelp());
    }
    if (action.action === 'store_true') {
      namespace[action.dest] = true;
      return;
    }
    const value = argStrings[0];
    if (action.type !== null) {
      try {
        namespace[action.dest] = action.type(value);
      } catch (err) {
        if (err instanceof ValueError) {
          throw new ArgumentError(
            action,
            `invalid ${action.type.typeName} value: ${repr(value)}`
          );
        }
        throw err;
      }
      return;
    }
    namespace[action.dest] = value;
  }

  parseArgs(argv) {
    const namespace = {};
    for (const action of this.actions) {
      if (action.action !== 'help') {
        namespace[action.dest] = action.default;
      }
    }

    const extras = [];
    const seen = new Set();
    try {
      this.consumeArgs(argv, namespace, extras, seen);
    } catch (err) {
      if (err instanceof ArgumentError) {
        this.error(err.message);
      }
      throw err;
    }

    const required = this.actions
      .filter((action) => action.required && !seen.has(action))
      .map(actionName);
    if (required.length) {
      this.error(`the following arguments are required: ${required.join(', ')}`);
    }
    if (extras.length) {
      this.error(`unrecognized arguments: ${extras.join(' ')}`);
    }
    return namespace;
  }

  consumeArgs(argv, namespace, extras, seen) {
    let index = 0;
    while (index < argv.length) {
      if (argv[index] === '--') {
        // everything after a lone -- is read as a positional argument
        extras.push(...argv.slice(index));
        return;
      }
      const optionTuple = this.parseOptional(argv[index]);
      if (optionTuple === null) {
        extras.push(argv[index]);
        index += 1;
        continue;
      }

      let [action, optionString, explicitArg] = optionTuple;
      const pending = [];
      let stop = index + 1;
      for (;;) {
        if (action === null) {
          extras.push(argv[index]);
          stop = index + 1;
          break;
        }
        if (explicitArg !== null) {
          if (action.nargs === 0 && optionString[1] !== '-' && explicitArg !== '') {
            // -xyz is the same as -x -y -z for options without arguments
            pending.push([action, []]);
            optionString = optionString[0] + explicitArg[0];
            const nextExplicit = explicitArg.slice(1) || null;
            if (this.optionStringActions.has(optionString)) {
              action = this.optionStringActions.get(optionString);
              explicitArg = nextExplicit;
              continue;
            }
            throw new ArgumentError(action, `ignored explicit argument ${repr(explicitArg)}`);
          }
          if (action.nargs === 0) {
            throw new ArgumentError(action, `ignored explicit argument ${repr(explicitArg)}`);
          }
          pending.push([action, [explicitArg]]);
          stop = index + 1;
          break;
        }
        const next = argv[index + 1];
        if (action.nargs !== 0) {
          if (next === undefined || this.parseOptional(next) !== null) {
            throw new ArgumentError(action, 'expected one argument');
          }
          pending.push([action, [next]]);
          stop = index + 2;
        } else {
          pending.push([action, []]);
          stop = index + 1;
        }
        break;
      }

      for (const [pendingAction, args] of pending) {
        seen.add(pendingAction);
        this.takeAction(pendingAction, args, namespace);
      }
      index = stop;
    }
  }
}

module.exports = { ArgumentParser, ExitError, pyInt };

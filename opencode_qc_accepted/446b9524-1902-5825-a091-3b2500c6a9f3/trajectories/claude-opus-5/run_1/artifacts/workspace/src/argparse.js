'use strict';

/**
 * A port of the parts of CPython 3.9's argparse that LinkFinder relies on:
 * store/store_true options, int conversion, the help layout and the error
 * messages, all formatted exactly like CPython does.
 */

const { PyError } = require('./pyerror');
const { pyRepr, pyInt } = require('./pyutil');
const textwrap = require('./textwrap');

/** Raised instead of argparse.ArgumentError. */
class ArgumentError extends Error {
  constructor(action, message) {
    super(message);
    this.action = action;
    this.argumentName = getActionName(action);
  }

  toString() {
    if (this.argumentName === null) return this.message;
    return `argument ${this.argumentName}: ${this.message}`;
  }
}

function getActionName(action) {
  if (!action) return null;
  if (action.optionStrings.length) return action.optionStrings.join('/');
  if (action.metavar !== null && action.metavar !== undefined) return action.metavar;
  if (action.dest) return action.dest;
  return null;
}

function spaces(count) {
  return count > 0 ? ' '.repeat(count) : '';
}

/** shutil.get_terminal_size().columns */
function terminalColumns() {
  let columns = 0;
  if (process.env.COLUMNS !== undefined) {
    const parsed = pyInt(process.env.COLUMNS);
    if (parsed !== null) columns = Number(parsed);
  }
  if (columns <= 0) {
    columns = process.stdout.columns > 0 ? process.stdout.columns : 80;
  }
  return columns;
}

class HelpFormatter {
  constructor(prog, indentIncrement = 2, maxHelpPosition = 24, width = null) {
    if (width === null) width = terminalColumns() - 2;
    this.prog = prog;
    this.indentIncrement = indentIncrement;
    this.maxHelpPosition = Math.min(
      maxHelpPosition,
      Math.max(width - 20, indentIncrement * 2)
    );
    this.width = width;
    this.currentIndent = 0;
    this.actionMaxLength = 0;
    this.rootSection = { heading: null, items: [], parent: null };
    this.currentSection = this.rootSection;
  }

  indent() {
    this.currentIndent += this.indentIncrement;
  }

  dedent() {
    this.currentIndent -= this.indentIncrement;
  }

  addItem(func) {
    this.currentSection.items.push(func);
  }

  startSection(heading) {
    this.indent();
    const section = { heading, items: [], parent: this.currentSection };
    const formatter = this;
    this.addItem(() => formatter.formatSection(section));
    this.currentSection = section;
  }

  endSection() {
    this.currentSection = this.currentSection.parent;
    this.dedent();
  }

  formatSection(section) {
    if (section.parent !== null) this.indent();
    const itemHelp = joinParts(section.items.map((func) => func()));
    if (section.parent !== null) this.dedent();
    if (!itemHelp) return '';
    let heading = '';
    if (section.heading !== null && section.heading !== undefined) {
      heading = `${spaces(this.currentIndent)}${section.heading}:\n`;
    }
    return joinParts(['\n', heading, itemHelp, '\n']);
  }

  addText(text) {
    if (text !== null && text !== undefined) {
      this.addItem(() => this.formatText(text));
    }
  }

  addUsage(usage, actions, prefix) {
    this.addItem(() => this.formatUsage(usage, actions, prefix));
  }

  addArgument(action) {
    if (action.help === SUPPRESS) return;
    const invocationLength = this.formatActionInvocation(action).length;
    const actionLength = invocationLength + this.currentIndent;
    this.actionMaxLength = Math.max(this.actionMaxLength, actionLength);
    this.addItem(() => this.formatAction(action));
  }

  addArguments(actions) {
    for (const action of actions) this.addArgument(action);
  }

  formatHelp() {
    let help = this.formatSection(this.rootSection);
    if (help) {
      help = help.replace(/\n\n\n+/g, '\n\n');
      help = help.replace(/^\n+/, '').replace(/\n+$/, '') + '\n';
    }
    return help;
  }

  formatText(text) {
    const textWidth = Math.max(this.width - this.currentIndent, 11);
    const indent = spaces(this.currentIndent);
    const collapsed = text.replace(/\s+/g, ' ').replace(/^ | $/g, '');
    const lines = textwrap.wrap(collapsed, textWidth - indent.length);
    return lines.map((line) => indent + line).join('\n') + '\n\n';
  }

  formatUsage(usage, actions, prefix) {
    if (prefix === null || prefix === undefined) prefix = 'usage: ';

    if (usage !== null && usage !== undefined) {
      usage = usage.replace(/%\(prog\)s/g, this.prog);
    } else if (!actions.length) {
      usage = this.prog;
    } else {
      const prog = this.prog;
      const optionals = actions.filter((action) => action.optionStrings.length);
      const positionals = actions.filter((action) => !action.optionStrings.length);

      const actionUsage = this.formatActionsUsage(optionals.concat(positionals));
      usage = [prog, actionUsage].filter((part) => part).join(' ');

      const textWidth = this.width - this.currentIndent;
      if (prefix.length + usage.length > textWidth) {
        const partRegexp = /\(.*?\)+(?=\s|$)|\[.*?\]+(?=\s|$)|\S+/g;
        const optUsage = this.formatActionsUsage(optionals);
        const posUsage = this.formatActionsUsage(positionals);
        const optParts = optUsage.match(partRegexp) || [];
        const posParts = posUsage.match(partRegexp) || [];

        const getLines = (parts, indent, linePrefix) => {
          const lines = [];
          let line = [];
          let lineLen =
            linePrefix !== undefined ? linePrefix.length - 1 : indent.length - 1;
          for (const part of parts) {
            if (lineLen + 1 + part.length > textWidth && line.length) {
              lines.push(indent + line.join(' '));
              line = [];
              lineLen = indent.length - 1;
            }
            line.push(part);
            lineLen += part.length + 1;
          }
          if (line.length) lines.push(indent + line.join(' '));
          if (linePrefix !== undefined) lines[0] = lines[0].slice(indent.length);
          return lines;
        };

        let lines;
        if (prefix.length + prog.length <= 0.75 * textWidth) {
          const indent = spaces(prefix.length + prog.length + 1);
          if (optParts.length) {
            lines = getLines([prog].concat(optParts), indent, prefix);
            lines.push(...getLines(posParts, indent));
          } else if (posParts.length) {
            lines = getLines([prog].concat(posParts), indent, prefix);
          } else {
            lines = [prog];
          }
        } else {
          const indent = spaces(prefix.length);
          const parts = optParts.concat(posParts);
          lines = getLines(parts, indent);
          if (lines.length > 1) {
            lines = [];
            lines.push(...getLines(optParts, indent));
            lines.push(...getLines(posParts, indent));
          }
          lines = [prog].concat(lines);
        }
        usage = lines.join('\n');
      }
    }

    return `${prefix}${usage}\n\n`;
  }

  formatActionsUsage(actions) {
    const parts = [];
    for (const action of actions) {
      if (action.help === SUPPRESS) {
        parts.push(null);
      } else if (!action.optionStrings.length) {
        parts.push(this.formatArgs(action, action.dest));
      } else {
        const optionString = action.optionStrings[0];
        let part;
        if (action.nargs === 0) {
          part = optionString;
        } else {
          const argsString = this.formatArgs(action, action.dest.toUpperCase());
          part = `${optionString} ${argsString}`;
        }
        if (!action.required) part = `[${part}]`;
        parts.push(part);
      }
    }
    let text = parts.filter((part) => part !== null).join(' ');
    text = text.replace(/([[(]) /g, '$1');
    text = text.replace(/ ([\])])/g, '$1');
    text = text.replace(/[[(] *[\])]/g, '');
    text = text.replace(/\(([^|]*)\)/g, '$1');
    return text.trim();
  }

  formatAction(action) {
    const helpPosition = Math.min(this.actionMaxLength + 2, this.maxHelpPosition);
    const helpWidth = Math.max(this.width - helpPosition, 11);
    const actionWidth = helpPosition - this.currentIndent - 2;
    let actionHeader = this.formatActionInvocation(action);
    let indentFirst = 0;

    if (!action.help) {
      actionHeader = `${spaces(this.currentIndent)}${actionHeader}\n`;
    } else if (actionHeader.length <= actionWidth) {
      actionHeader = `${spaces(this.currentIndent)}${actionHeader.padEnd(actionWidth)}  `;
      indentFirst = 0;
    } else {
      actionHeader = `${spaces(this.currentIndent)}${actionHeader}\n`;
      indentFirst = helpPosition;
    }

    const parts = [actionHeader];

    if (action.help && action.help.trim()) {
      const helpText = this.expandHelp(action);
      if (helpText) {
        const helpLines = textwrap.wrap(helpText.replace(/\s+/g, ' ').replace(/^ | $/g, ''), helpWidth);
        parts.push(`${spaces(indentFirst)}${helpLines[0]}\n`);
        for (const line of helpLines.slice(1)) {
          parts.push(`${spaces(helpPosition)}${line}\n`);
        }
      }
    } else if (!actionHeader.endsWith('\n')) {
      parts.push('\n');
    }

    return joinParts(parts);
  }

  formatActionInvocation(action) {
    if (!action.optionStrings.length) return this.formatArgs(action, action.dest);
    if (action.nargs === 0) return action.optionStrings.join(', ');
    const argsString = this.formatArgs(action, action.dest.toUpperCase());
    return action.optionStrings.map((option) => `${option} ${argsString}`).join(', ');
  }

  formatArgs(action, defaultMetavar) {
    const metavar = action.metavar !== null && action.metavar !== undefined
      ? action.metavar
      : defaultMetavar;
    if (action.nargs === null || action.nargs === undefined) return `${metavar}`;
    if (action.nargs === '?') return `[${metavar}]`;
    if (action.nargs === '*') return `[${metavar} ...]`;
    if (action.nargs === '+') return `${metavar} [${metavar} ...]`;
    return new Array(action.nargs).fill(metavar).join(' ');
  }

  expandHelp(action) {
    return action.help.replace(/%\(prog\)s/g, this.prog).replace(/%\(default\)s/g, String(action.default));
  }
}

function joinParts(partStrings) {
  return partStrings.filter((part) => part && part !== SUPPRESS).join('');
}

const SUPPRESS = '==SUPPRESS==';

class Action {
  constructor(options) {
    this.optionStrings = options.optionStrings || [];
    this.dest = options.dest;
    this.nargs = options.nargs === undefined ? null : options.nargs;
    this.constValue = options.constValue;
    this.default = options.default === undefined ? null : options.default;
    this.type = options.type || null;
    this.required = Boolean(options.required);
    this.help = options.help === undefined ? null : options.help;
    this.metavar = options.metavar === undefined ? null : options.metavar;
    this.action = options.action || 'store';
  }

  call(namespace, values) {
    if (this.action === 'store_true') namespace[this.dest] = true;
    else if (this.action === 'help') throw new HelpRequested();
    else namespace[this.dest] = values;
  }
}

class HelpRequested extends Error {}

class ArgumentParser {
  constructor(prog) {
    this.prog = prog;
    this.usage = null;
    this.prefixChars = '-';
    this.actions = [];
    this.optionStringActions = new Map();
    this.groups = [
      { title: 'positional arguments', actions: [] },
      { title: 'optional arguments', actions: [] },
    ];
    this.addArgument(['-h', '--help'], {
      action: 'help',
      default: SUPPRESS,
      help: 'show this help message and exit',
    });
  }

  addArgument(flags, options = {}) {
    const optionStrings = flags.filter((flag) => flag.startsWith('-'));
    const longOption = optionStrings.find((flag) => flag.startsWith('--'));
    const dest = options.dest || (longOption || optionStrings[0]).replace(/^-+/, '').replace(/-/g, '_');
    const action = new Action({
      ...options,
      optionStrings,
      dest,
      nargs: options.action === 'store_true' || options.action === 'help' ? 0 : options.nargs,
      default: options.action === 'store_true' ? false : options.default,
    });
    this.actions.push(action);
    this.groups[1].actions.push(action);
    for (const optionString of optionStrings) {
      this.optionStringActions.set(optionString, action);
    }
    return action;
  }

  getFormatter() {
    return new HelpFormatter(this.prog);
  }

  formatUsage() {
    const formatter = this.getFormatter();
    formatter.addUsage(this.usage, this.actions);
    return formatter.formatHelp();
  }

  formatHelp() {
    const formatter = this.getFormatter();
    formatter.addUsage(this.usage, this.actions);
    for (const group of this.groups) {
      formatter.startSection(group.title);
      formatter.addArguments(group.actions);
      formatter.endSection();
    }
    return formatter.formatHelp();
  }

  printUsage(write) {
    write(this.formatUsage());
  }

  error(message) {
    throw new ParserError(`${this.formatUsage()}${this.prog}: error: ${message}\n`);
  }

  parseArgs(args) {
    const [namespace, argv] = this.parseKnownArgs(args);
    if (argv.length) this.error(`unrecognized arguments: ${argv.join(' ')}`);
    return namespace;
  }

  parseKnownArgs(args) {
    const namespace = {};
    for (const action of this.actions) {
      if (action.dest !== SUPPRESS && action.default !== SUPPRESS) {
        namespace[action.dest] = action.default;
      }
    }
    try {
      return this.parseKnownArgsInner(args, namespace);
    } catch (err) {
      if (err instanceof ArgumentError) this.error(err.toString());
      throw err;
    }
  }

  parseKnownArgsInner(argStrings, namespace) {
    const optionStringIndices = new Map();
    const patternParts = [];
    for (let i = 0; i < argStrings.length; i += 1) {
      const argString = argStrings[i];
      if (argString === '--') {
        patternParts.push('-');
        for (i += 1; i < argStrings.length; i += 1) patternParts.push('A');
        break;
      }
      const optionTuple = this.parseOptional(argString);
      if (optionTuple === null) {
        patternParts.push('A');
      } else {
        optionStringIndices.set(i, optionTuple);
        patternParts.push('O');
      }
    }
    const argStringsPattern = patternParts.join('');

    const seenActions = new Set();
    const extras = [];

    const takeAction = (action, argumentStrings, optionString) => {
      seenActions.add(action);
      const argumentValues = this.getValues(action, argumentStrings);
      if (argumentValues !== SUPPRESS) action.call(namespace, argumentValues, optionString);
    };

    const consumeOptional = (startIndex) => {
      let [action, optionString, explicitArg] = optionStringIndices.get(startIndex);
      const actionTuples = [];
      let stop;
      for (;;) {
        if (action === null) {
          extras.push(argStrings[startIndex]);
          return startIndex + 1;
        }
        if (explicitArg !== null && explicitArg !== undefined) {
          const argCount = this.matchArgument(action, 'A');
          if (argCount === 0 && !this.prefixChars.includes(optionString[1]) && explicitArg !== '') {
            actionTuples.push([action, [], optionString]);
            const char = optionString[0];
            optionString = char + explicitArg[0];
            const newExplicitArg = explicitArg.slice(1) || null;
            if (this.optionStringActions.has(optionString)) {
              action = this.optionStringActions.get(optionString);
              explicitArg = newExplicitArg;
            } else {
              throw new ArgumentError(action, `ignored explicit argument ${pyRepr(explicitArg)}`);
            }
          } else if (argCount === 1) {
            stop = startIndex + 1;
            actionTuples.push([action, [explicitArg], optionString]);
            break;
          } else {
            throw new ArgumentError(action, `ignored explicit argument ${pyRepr(explicitArg)}`);
          }
        } else {
          const start = startIndex + 1;
          const selectedPatterns = argStringsPattern.slice(start);
          const argCount = this.matchArgument(action, selectedPatterns);
          stop = start + argCount;
          actionTuples.push([action, argStrings.slice(start, stop), optionString]);
          break;
        }
      }
      for (const [tupleAction, tupleArgs, tupleOption] of actionTuples) {
        takeAction(tupleAction, tupleArgs, tupleOption);
      }
      return stop;
    };

    let startIndex = 0;
    const indices = [...optionStringIndices.keys()];
    const maxOptionStringIndex = indices.length ? Math.max(...indices) : -1;
    while (startIndex <= maxOptionStringIndex) {
      const nextOptionStringIndex = Math.min(
        ...indices.filter((index) => index >= startIndex)
      );
      if (startIndex !== nextOptionStringIndex) {
        extras.push(...argStrings.slice(startIndex, nextOptionStringIndex));
        startIndex = nextOptionStringIndex;
      }
      startIndex = consumeOptional(startIndex);
    }
    extras.push(...argStrings.slice(startIndex));

    const requiredActions = [];
    for (const action of this.actions) {
      if (!seenActions.has(action)) {
        if (action.required) requiredActions.push(getActionName(action));
        else if (
          action.default !== null &&
          typeof action.default === 'string' &&
          namespace[action.dest] === action.default
        ) {
          namespace[action.dest] = this.getValue(action, action.default);
        }
      }
    }
    if (requiredActions.length) {
      this.error(`the following arguments are required: ${requiredActions.join(', ')}`);
    }

    return [namespace, extras];
  }

  matchArgument(action, argStringsPattern) {
    const nargsPattern = this.getNargsPattern(action);
    const match = new RegExp('^' + nargsPattern).exec(argStringsPattern);
    if (match === null) {
      const errors = {
        null: 'expected one argument',
        '?': 'expected at most one argument',
        '+': 'expected at least one argument',
      };
      const key = action.nargs === null ? 'null' : action.nargs;
      const msg = errors[key] !== undefined
        ? errors[key]
        : `expected ${action.nargs} argument${action.nargs === 1 ? '' : 's'}`;
      throw new ArgumentError(action, msg);
    }
    return match[1].length;
  }

  getNargsPattern(action) {
    const nargs = action.nargs;
    let pattern;
    if (nargs === null || nargs === undefined) pattern = '(-*A-*)';
    else if (nargs === '?') pattern = '(-*A?-*)';
    else if (nargs === '*') pattern = '(-*[A-]*)';
    else if (nargs === '+') pattern = '(-*A[A-]*)';
    else pattern = `(-*${'A'.repeat(nargs).split('').join('-*')}-*)`;
    if (action.optionStrings.length) {
      pattern = pattern.split('-*').join('').split('-').join('');
    }
    return pattern;
  }

  parseOptional(argString) {
    if (!argString) return null;
    if (!this.prefixChars.includes(argString[0])) return null;
    if (this.optionStringActions.has(argString)) {
      return [this.optionStringActions.get(argString), argString, null];
    }
    if (argString.length === 1) return null;
    if (argString.includes('=')) {
      const index = argString.indexOf('=');
      const optionString = argString.slice(0, index);
      const explicitArg = argString.slice(index + 1);
      if (this.optionStringActions.has(optionString)) {
        return [this.optionStringActions.get(optionString), optionString, explicitArg];
      }
    }
    const optionTuples = this.getOptionTuples(argString);
    if (optionTuples.length > 1) {
      const options = optionTuples.map(([, optionString]) => optionString).join(', ');
      this.error(`ambiguous option: ${argString} could match ${options}`);
    } else if (optionTuples.length === 1) {
      return optionTuples[0];
    }
    if (/^-\d+$|^-\d*\.\d+$/.test(argString)) return null;
    if (argString.includes(' ')) return null;
    return [null, argString, null];
  }

  getOptionTuples(optionString) {
    const result = [];
    const chars = this.prefixChars;
    if (chars.includes(optionString[0]) && chars.includes(optionString[1])) {
      let optionPrefix = optionString;
      let explicitArg = null;
      if (optionString.includes('=')) {
        const index = optionString.indexOf('=');
        optionPrefix = optionString.slice(0, index);
        explicitArg = optionString.slice(index + 1);
      }
      for (const [candidate, action] of this.optionStringActions) {
        if (candidate.startsWith(optionPrefix)) result.push([action, candidate, explicitArg]);
      }
    } else if (chars.includes(optionString[0]) && !chars.includes(optionString[1])) {
      const optionPrefix = optionString;
      const shortOptionPrefix = optionString.slice(0, 2);
      const shortExplicitArg = optionString.slice(2);
      for (const [candidate, action] of this.optionStringActions) {
        if (candidate === shortOptionPrefix) result.push([action, candidate, shortExplicitArg]);
        else if (candidate.startsWith(optionPrefix)) result.push([action, candidate, null]);
      }
    } else {
      this.error(`unexpected option string: ${optionString}`);
    }
    return result;
  }

  getValues(action, argStrings) {
    if (argStrings.length === 1 && (action.nargs === null || action.nargs === '?')) {
      return this.getValue(action, argStrings[0]);
    }
    if (action.nargs === 0) return action.constValue;
    return argStrings.map((value) => this.getValue(action, value));
  }

  getValue(action, argString) {
    if (action.type === null) return argString;
    if (action.type === 'int') {
      const value = pyInt(argString);
      if (value === null) {
        throw new ArgumentError(action, `invalid int value: ${pyRepr(argString)}`);
      }
      return value;
    }
    throw new ArgumentError(action, `${pyRepr(action.type)} is not callable`);
  }
}

/** Raised by ArgumentParser.error(); carries the full text to print. */
class ParserError extends Error {
  constructor(text) {
    super(text);
    this.text = text;
  }
}

module.exports = { ArgumentParser, HelpRequested, ParserError };

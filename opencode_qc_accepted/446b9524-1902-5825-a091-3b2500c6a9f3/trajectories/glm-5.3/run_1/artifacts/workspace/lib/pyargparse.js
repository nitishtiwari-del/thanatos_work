'use strict';
/*
 * A port of the parts of CPython 3.9's argparse that LinkFinder uses:
 * an ArgumentParser with optional arguments (store, store_true, help, type
 * conversion, metavar, defaults, prefix matching and combined short options)
 * and its exact usage, help and error formatting.
 */

const path = require('path');
const textwrap = require('./pytextwrap');
const { pyRepr, pyInt, writeSync } = require('./pycompat');

const SUPPRESS = '==SUPPRESS==';

/** shutil.get_terminal_size().columns, which drives the help layout. */
function terminalColumns() {
  let columns = 0;
  let lines = 0;
  if (process.env.COLUMNS !== undefined) {
    try {
      columns = Number(pyInt(process.env.COLUMNS));
    } catch (e) {
      columns = 0;
    }
  }
  if (process.env.LINES !== undefined) {
    try {
      lines = Number(pyInt(process.env.LINES));
    } catch (e) {
      lines = 0;
    }
  }
  if (columns <= 0 || lines <= 0) {
    let size = { columns: 80, lines: 24 };
    if (process.stdout.isTTY) {
      size = { columns: process.stdout.columns, lines: process.stdout.rows };
    }
    if (columns <= 0) columns = size.columns;
    if (lines <= 0) lines = size.lines;
  }
  return columns;
}

// ---------------------------------------------------------------------------
// Actions
// ---------------------------------------------------------------------------

class Action {
  constructor(optionStrings, dest, kwargs) {
    this.optionStrings = optionStrings;
    this.dest = dest;
    this.nargs = kwargs.nargs !== undefined ? kwargs.nargs : null;
    this.const = kwargs.const;
    this.default = kwargs.default !== undefined ? kwargs.default : null;
    this.type = kwargs.type !== undefined ? kwargs.type : null;
    this.choices = kwargs.choices;
    this.required = kwargs.required !== undefined ? kwargs.required : false;
    this.help = kwargs.help;
    this.metavar = kwargs.metavar;
  }

  formatUsage() {
    return this.optionStrings[0];
  }
}

class StoreAction extends Action {
  call(parser, namespace, values) {
    namespace[this.dest] = values;
  }
}

class StoreTrueAction extends Action {
  constructor(optionStrings, dest, kwargs) {
    super(optionStrings, dest,
      Object.assign({ nargs: 0, const: true, default: false }, kwargs));
  }
  call(parser, namespace) {
    namespace[this.dest] = true;
  }
}

class HelpAction extends Action {
  constructor(optionStrings, dest, kwargs) {
    super(optionStrings, dest,
      Object.assign({ nargs: 0, const: null, default: SUPPRESS }, kwargs));
  }
  call(parser) {
    parser.printHelp();
    parser.exit(0);
  }
}

/** The name argparse uses for an action in error messages. */
function getActionName(action) {
  if (action === null) return null;
  if (action.optionStrings.length > 0) {
    return action.optionStrings.join('/');
  }
  if (action.metavar !== null && action.metavar !== undefined) {
    return action.metavar;
  }
  return action.dest;
}

class ArgumentError extends Error {
  constructor(action, message) {
    super(message);
    this.action = action;
    this.message = message;
  }
  toString() {
    const name = getActionName(this.action);
    if (name === null) return this.message;
    return 'argument ' + name + ': ' + this.message;
  }
}

// ---------------------------------------------------------------------------
// Help formatter (CPython's argparse.HelpFormatter)
// ---------------------------------------------------------------------------

class Section {
  constructor(formatter, parent, heading) {
    this.formatter = formatter;
    this.parent = parent;
    this.heading = heading;
    this.items = [];
  }

  formatHelp() {
    if (this.parent !== null) this.formatter.indent();
    const itemHelp = this.formatter.joinParts(
      this.items.map((item) => item.func.apply(null, item.args)));
    if (this.parent !== null) this.formatter.dedent();

    if (itemHelp === '') return '';

    let heading = '';
    if (this.heading !== SUPPRESS && this.heading !== null && this.heading !== undefined) {
      const currentIndent = this.formatter.currentIndent;
      heading = ' '.repeat(currentIndent) + this.heading + ':\n';
    }
    return this.formatter.joinParts(['\n', heading, itemHelp, '\n']);
  }
}

class HelpFormatter {
  constructor(prog, indentIncrement, maxHelpPosition, width) {
    indentIncrement = indentIncrement === undefined ? 2 : indentIncrement;
    maxHelpPosition = maxHelpPosition === undefined ? 24 : maxHelpPosition;
    if (width === undefined || width === null) {
      width = terminalColumns() - 2;
    }
    this.prog = prog;
    this.indentIncrement = indentIncrement;
    this.maxHelpPosition = Math.min(maxHelpPosition,
      Math.max(width - 20, indentIncrement * 2));
    this.width = width;
    this.currentIndent = 0;
    this.level = 0;
    this.actionMaxLength = 0;
    this.rootSection = new Section(this, null);
    this.currentSection = this.rootSection;
    this.whitespaceMatcher = /[ \t\n\r\f\x0b]+/g;
    this.longBreakMatcher = /\n\n\n+/g;
  }

  indent() {
    this.currentIndent += this.indentIncrement;
    this.level += 1;
  }

  dedent() {
    this.currentIndent -= this.indentIncrement;
    this.level -= 1;
  }

  addItem(func, args) {
    this.currentSection.items.push({ func, args });
  }

  startSection(heading) {
    this.indent();
    const section = new Section(this, this.currentSection, heading);
    this.addItem(section.formatHelp.bind(section), []);
    this.currentSection = section;
  }

  endSection() {
    this.currentSection = this.currentSection.parent;
    this.dedent();
  }

  addText(text) {
    if (text !== SUPPRESS && text !== null && text !== undefined) {
      this.addItem(this.formatText.bind(this), [text]);
    }
  }

  addUsage(usage, actions, groups, prefix) {
    if (usage !== SUPPRESS) {
      this.addItem(this.formatUsage.bind(this), [usage, actions, groups, prefix]);
    }
  }

  addArgument(action) {
    if (action.help === SUPPRESS) return;
    const invocations = [this.formatActionInvocation(action)];
    const invocationLength = Math.max(...invocations.map((s) => s.length));
    const actionLength = invocationLength + this.currentIndent;
    this.actionMaxLength = Math.max(this.actionMaxLength, actionLength);
    this.addItem(this.formatAction.bind(this), [action]);
  }

  addArguments(actions) {
    for (const action of actions) this.addArgument(action);
  }

  formatHelp() {
    let help = this.rootSection.formatHelp();
    if (help !== '') {
      help = help.replace(this.longBreakMatcher, '\n\n');
      help = help.replace(/^\n+|\n+$/g, '') + '\n';
    }
    return help;
  }

  joinParts(partStrings) {
    return partStrings.filter((part) => part && part !== SUPPRESS).join('');
  }

  formatUsage(usage, actions, groups, prefix) {
    if (prefix === undefined || prefix === null) prefix = 'usage: ';
    let usageText;
    if (usage !== null && usage !== undefined) {
      usageText = usage.replace(/%(prog)s/g, this.prog);
    } else if (actions.length === 0) {
      usageText = this.prog;
    } else {
      const prog = this.prog;
      const optionals = actions.filter((a) => a.optionStrings.length > 0);
      const positionals = actions.filter((a) => a.optionStrings.length === 0);
      const actionUsage = this.formatActionsUsage(optionals.concat(positionals), groups);
      usageText = [prog, actionUsage].filter((s) => s).join(' ');

      const textWidth = this.width - this.currentIndent;
      if (prefix.length + usageText.length > textWidth) {
        const partRegexp = /\(.*?\)+(?=\s|$)|\[.*?\]+(?=\s|$)|\S+/g;
        const optUsage = this.formatActionsUsage(optionals, groups);
        const posUsage = this.formatActionsUsage(positionals, groups);
        const optParts = optUsage.match(partRegexp) || [];
        const posParts = posUsage.match(partRegexp) || [];

        const getLines = (parts, indent, prefixText) => {
          const lines = [];
          let line = [];
          let lineLen = prefixText !== undefined && prefixText !== null
            ? prefixText.length - 1 : indent.length - 1;
          for (const part of parts) {
            if (lineLen + 1 + part.length > textWidth && line.length > 0) {
              lines.push(indent + line.join(' '));
              line = [];
              lineLen = indent.length - 1;
            }
            line.push(part);
            lineLen += part.length + 1;
          }
          if (line.length > 0) {
            lines.push(indent + line.join(' '));
          }
          if (prefixText !== undefined && prefixText !== null) {
            lines[0] = lines[0].slice(indent.length);
          }
          return lines;
        };

        let lines;
        if (prefix.length + prog.length <= 0.75 * textWidth) {
          const indent = ' '.repeat(prefix.length + prog.length + 1);
          if (optParts.length > 0) {
            lines = getLines([prog].concat(optParts), indent, prefix);
            lines = lines.concat(getLines(posParts, indent));
          } else if (posParts.length > 0) {
            lines = getLines([prog].concat(posParts), indent, prefix);
          } else {
            lines = [prog];
          }
        } else {
          const indent = ' '.repeat(prefix.length);
          const parts = optParts.concat(posParts);
          lines = getLines(parts, indent);
          if (lines.length > 1) {
            lines = [];
            lines = lines.concat(getLines(optParts, indent));
            lines = lines.concat(getLines(posParts, indent));
          }
          lines = [prog].concat(lines);
        }
        usageText = lines.join('\n');
      }
    }
    return prefix + usageText + '\n\n';
  }

  formatActionsUsage(actions, groups) {
    const groupActions = new Set();
    const inserts = new Map();
    for (const group of groups) {
      if (group.actions.length === 0) {
        throw new Error('empty group ' + group);
      }
      const start = actions.indexOf(group.actions[0]);
      if (start === -1) continue;
      const end = start + group.actions.length;
      let matches = true;
      for (let i = 0; i < group.actions.length; i++) {
        if (actions[start + i] !== group.actions[i]) { matches = false; break; }
      }
      if (!matches) continue;
      for (const action of group.actions) groupActions.add(action);
      if (!group.required) {
        inserts.set(start, (inserts.get(start) || '') + ' [');
        inserts.set(end, (inserts.get(end) || '') + ']');
      } else {
        inserts.set(start, (inserts.get(start) || '') + ' (');
        inserts.set(end, (inserts.get(end) || '') + ')');
      }
      for (let i = start + 1; i < end; i++) inserts.set(i, '|');
    }

    const parts = [];
    actions.forEach((action, i) => {
      if (action.help === SUPPRESS) {
        parts.push(null);
        if (inserts.get(i) === '|') inserts.delete(i);
        else if (inserts.get(i + 1) === '|') inserts.delete(i + 1);
        return;
      }
      if (action.optionStrings.length === 0) {
        const def = this.getDefaultMetavarForPositional(action);
        let part = this.formatArgs(action, def);
        if (groupActions.has(action) && part.charAt(0) === '[' && part.slice(-1) === ']') {
          part = part.slice(1, -1);
        }
        parts.push(part);
        return;
      }
      const optionString = action.optionStrings[0];
      let part;
      if (action.nargs === 0) {
        part = action.formatUsage();
      } else {
        const def = this.getDefaultMetavarForOptional(action);
        const argsString = this.formatArgs(action, def);
        part = optionString + ' ' + argsString;
      }
      if (!action.required && !groupActions.has(action)) {
        part = '[' + part + ']';
      }
      parts.push(part);
    });

    for (const i of [...inserts.keys()].sort((a, b) => b - a)) {
      parts.splice(i, 0, inserts.get(i));
    }

    let text = parts.filter((item) => item !== null).join(' ');
    text = text.replace(/([\[(]) /g, '$1');
    text = text.replace(/ ([\])])/g, '$1');
    text = text.replace(/[\[(] *[\])]/g, '');
    text = text.replace(/\(([^|]*)\)/g, '$1');
    return text.trim();
  }

  formatText(text) {
    if (text.indexOf('%(prog)') !== -1) {
      text = text.replace(/%(prog)s/g, this.prog);
    }
    const textWidth = Math.max(this.width - this.currentIndent, 11);
    const indent = ' '.repeat(this.currentIndent);
    return textwrap.fill(text, textWidth, indent, indent) + '\n\n';
  }

  formatAction(action) {
    const helpPosition = Math.min(this.actionMaxLength + 2, this.maxHelpPosition);
    const helpWidth = Math.max(this.width - helpPosition, 11);
    const actionWidth = helpPosition - this.currentIndent - 2;
    let actionHeader = this.formatActionInvocation(action);

    let indentFirst;
    if (!action.help) {
      actionHeader = ' '.repeat(this.currentIndent) + actionHeader + '\n';
      indentFirst = 0;
    } else if (actionHeader.length <= actionWidth) {
      actionHeader = ' '.repeat(this.currentIndent) +
        actionHeader.padEnd(actionWidth) + '  ';
      indentFirst = 0;
    } else {
      actionHeader = ' '.repeat(this.currentIndent) + actionHeader + '\n';
      indentFirst = helpPosition;
    }

    const parts = [actionHeader];

    if (action.help && action.help.trim()) {
      const helpText = this.expandHelp(action);
      if (helpText) {
        const helpLines = this.splitLines(helpText, helpWidth);
        parts.push(' '.repeat(indentFirst) + helpLines[0] + '\n');
        for (const line of helpLines.slice(1)) {
          parts.push(' '.repeat(helpPosition) + line + '\n');
        }
      }
    } else if (!actionHeader.endsWith('\n')) {
      parts.push('\n');
    }

    return this.joinParts(parts);
  }

  formatActionInvocation(action) {
    if (action.optionStrings.length === 0) {
      const def = this.getDefaultMetavarForPositional(action);
      return this.metavarFormatter(action, def)(1)[0];
    }
    const parts = [];
    if (action.nargs === 0) {
      parts.push(...action.optionStrings);
    } else {
      const def = this.getDefaultMetavarForOptional(action);
      const argsString = this.formatArgs(action, def);
      for (const optionString of action.optionStrings) {
        parts.push(optionString + ' ' + argsString);
      }
    }
    return parts.join(', ');
  }

  metavarFormatter(action, defaultMetavar) {
    let result;
    if (action.metavar !== null && action.metavar !== undefined) {
      result = action.metavar;
    } else if (action.choices !== null && action.choices !== undefined) {
      result = '{' + action.choices.map(String).join(',') + '}';
    } else {
      result = defaultMetavar;
    }
    return (tupleSize) => {
      if (Array.isArray(result)) return result;
      return new Array(tupleSize).fill(result);
    };
  }

  formatArgs(action, defaultMetavar) {
    const getMetavar = this.metavarFormatter(action, defaultMetavar);
    if (action.nargs === null) {
      return String(getMetavar(1)[0]);
    }
    if (action.nargs === '?') return '[' + getMetavar(1)[0] + ']';
    if (action.nargs === '*') {
      const metavar = getMetavar(1);
      if (metavar.length === 2) return '[' + metavar[0] + ' [' + metavar[1] + ' ...]]';
      return '[' + metavar[0] + ' ...]';
    }
    if (action.nargs === '+') {
      const m = getMetavar(2);
      return m[0] + ' [' + m[1] + ' ...]';
    }
    if (action.nargs === '...') return '...';
    if (action.nargs === 'A...') return getMetavar(1)[0] + ' ...';
    return new Array(action.nargs).fill('%s').join(' ');
  }

  expandHelp(action) {
    return action.help.replace(/%\(prog\)s/g, this.prog);
  }

  splitLines(text, width) {
    const collapsed = text.replace(this.whitespaceMatcher, ' ').trim();
    return textwrap.wrap(collapsed, width);
  }

  getDefaultMetavarForOptional(action) {
    return action.dest.toUpperCase();
  }

  getDefaultMetavarForPositional(action) {
    return action.dest;
  }
}

// ---------------------------------------------------------------------------
// Argument parser (the subset of CPython's ArgumentParser the tool needs)
// ---------------------------------------------------------------------------

class ArgumentParser {
  constructor(kwargs) {
    kwargs = kwargs || {};
    this.prog = kwargs.prog !== undefined ? kwargs.prog
      : path.basename(process.argv[1] || '');
    this.usage = kwargs.usage;
    this.description = kwargs.description;
    this.epilog = kwargs.epilog;
    this.prefixChars = kwargs.prefixChars || '-';
    this.allowAbbrev = kwargs.allowAbbrev !== undefined ? kwargs.allowAbbrev : true;
    this.addHelp = kwargs.addHelp !== undefined ? kwargs.addHelp : true;
    this.formatterClass = kwargs.formatterClass || HelpFormatter;

    this.optionStringActions = new Map();
    this.actions = [];
    this.actionGroups = [];
    this.mutuallyExclusiveGroups = [];
    // None is registered as the identity conversion.
    this.typeRegistry = new Map([[null, (value) => value]]);

    this.positionalsGroup = { title: 'positional arguments', description: null, actions: [] };
    this.optionalsGroup = { title: 'options', description: null, actions: [] };
    this.actionGroups.push(this.positionalsGroup);
    this.actionGroups.push(this.optionalsGroup);

    if (this.addHelp) {
      this.addArgument(['-h', '--help'], {
        action: 'help',
        default: SUPPRESS,
        help: 'show this help message and exit',
      });
    }
  }

  addArgument(args, kwargs) {
    kwargs = kwargs || {};
    if (typeof args === 'string') args = [args];
    const optionStrings = args.filter((arg) => this.prefixChars.indexOf(arg[0]) !== -1);
    let dest;
    if (optionStrings.length === 0) {
      dest = args[0];
    } else {
      dest = null;
      for (const optionString of optionStrings) {
        if (optionString.length > 2 && optionString.slice(0, 2) === '--') {
          dest = optionString.slice(2);
        }
      }
      if (dest === null) {
        for (const optionString of optionStrings) {
          if (optionString.length > 1) dest = optionString.slice(1);
        }
      }
      if (dest === null) dest = optionStrings[0];
      dest = dest.replace(/-/g, '_');
    }
    if (kwargs.dest !== undefined) dest = kwargs.dest;
    const action = this.buildAction(optionStrings, dest, kwargs);
    for (const optionString of optionStrings) {
      if (this.optionStringActions.has(optionString)) {
        throw new Error('conflicting option string: ' + optionString);
      }
      this.optionStringActions.set(optionString, action);
    }
    this.actions.push(action);
    (optionStrings.length === 0 ? this.positionalsGroup : this.optionalsGroup)
      .actions.push(action);
    return action;
  }

  buildAction(optionStrings, dest, kwargs) {
    const actionType = kwargs.action !== undefined ? kwargs.action : 'store';
    if (actionType === 'store') {
      return new StoreAction(optionStrings, dest, kwargs);
    }
    if (actionType === 'store_true') {
      return new StoreTrueAction(optionStrings, dest, kwargs);
    }
    if (actionType === 'help') {
      return new HelpAction(optionStrings, dest, kwargs);
    }
    throw new Error("unknown action '" + actionType + "'");
  }

  // -- Parsing ------------------------------------------------------------

  parseArgs(args) {
    const [namespace, extras] = this.parseKnownArgs(args);
    if (extras.length > 0) {
      this.error('unrecognized arguments: ' + extras.join(' '));
    }
    return namespace;
  }

  parseKnownArgs(args) {
    const namespace = {};
    for (const action of this.actions) {
      if (namespace[action.dest] === undefined && action.default !== SUPPRESS) {
        namespace[action.dest] = action.default;
      }
    }
    try {
      return this.parseKnownArgsInner(args || [], namespace);
    } catch (e) {
      if (e instanceof ArgumentError) {
        this.error(String(e));
      }
      throw e;
    }
  }

  parseKnownArgsInner(argStrings, namespace) {
    const optionStringIndices = new Map();
    const patternParts = [];
    for (let i = 0; i < argStrings.length; i++) {
      const argString = argStrings[i];
      if (argString === '--') {
        patternParts.push('-');
        for (let j = i + 1; j < argStrings.length; j++) patternParts.push('A');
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
    const self = this;

    function takeAction(action, argumentStrings, optionString) {
      seenActions.add(action);
      const argumentValues = self.getValues(action, argumentStrings);
      if (argumentValues !== SUPPRESS) {
        action.call(self, namespace, argumentValues, optionString);
      }
    }

    const extras = [];

    function consumeOptional(startIndex) {
      const optionTuple = optionStringIndices.get(startIndex);
      let [action, optionString, explicitArg] = optionTuple;
      const actionTuples = [];
      let stop;
      for (;;) {
        if (action === null) {
          extras.push(argStrings[startIndex]);
          return startIndex + 1;
        }
        if (explicitArg !== null && explicitArg !== undefined) {
          const argCount = self.matchArgument(action, 'A');
          if (argCount === 0 && optionString[1] !== self.prefixChars[0] && explicitArg !== '') {
            actionTuples.push([action, [], optionString]);
            const char = optionString[0];
            optionString = char + explicitArg[0];
            const newExplicitArg = explicitArg.slice(1) || null;
            if (self.optionStringActions.has(optionString)) {
              action = self.optionStringActions.get(optionString);
              explicitArg = newExplicitArg;
            } else {
              throw new ArgumentError(action,
                'ignored explicit argument ' + pyRepr(explicitArg));
            }
          } else if (argCount === 1) {
            stop = startIndex + 1;
            actionTuples.push([action, [explicitArg], optionString]);
            break;
          } else {
            throw new ArgumentError(action, 'ignored explicit argument ' + pyRepr(explicitArg));
          }
        } else {
          const start = startIndex + 1;
          const selectedPatterns = argStringsPattern.slice(start);
          const argCount = self.matchArgument(action, selectedPatterns);
          stop = start + argCount;
          actionTuples.push([action, argStrings.slice(start, stop), optionString]);
          break;
        }
      }
      for (const [act, actArgs, opt] of actionTuples) {
        takeAction(act, actArgs, opt);
      }
      return stop;
    }

    const positionals = this.actions.filter((a) => a.optionStrings.length === 0);

    function consumePositionals(startIndex) {
      const selectedPattern = argStringsPattern.slice(startIndex);
      const argCounts = self.matchArgumentsPartial(positionals, selectedPattern);
      for (let i = 0; i < argCounts.length; i++) {
        takeAction(positionals[i], argStrings.slice(startIndex, startIndex + argCounts[i]), null);
        startIndex += argCounts[i];
      }
      positionals.splice(0, argCounts.length);
      return startIndex;
    }

    let startIndex = 0;
    const maxOptionStringIndex = optionStringIndices.size > 0
      ? Math.max(...optionStringIndices.keys()) : -1;

    while (startIndex <= maxOptionStringIndex) {
      const nextOptionStringIndex = Math.min(
        ...[...optionStringIndices.keys()].filter((i) => i >= startIndex));
      if (startIndex !== nextOptionStringIndex) {
        const positionalsEndIndex = consumePositionals(startIndex);
        if (positionalsEndIndex > startIndex) {
          startIndex = positionalsEndIndex;
          continue;
        }
        startIndex = positionalsEndIndex;
      }
      if (!optionStringIndices.has(startIndex)) {
        extras.push(...argStrings.slice(startIndex, nextOptionStringIndex));
        startIndex = nextOptionStringIndex;
      }
      startIndex = consumeOptional(startIndex);
    }
    startIndex = consumePositionals(startIndex);
    extras.push(...argStrings.slice(startIndex));

    const requiredActions = [];
    for (const action of this.actions) {
      if (!seenActions.has(action)) {
        if (action.required) {
          requiredActions.push(getActionName(action));
        } else if (action.default !== null && typeof action.default === 'string' &&
                   namespace[action.dest] === action.default) {
          namespace[action.dest] = this.getValue(action, action.default);
        }
      }
    }
    if (requiredActions.length > 0) {
      this.error('the following arguments are required: ' + requiredActions.join(', '));
    }
    return [namespace, extras];
  }

  getNargsPattern(action) {
    let nargsPattern;
    const nargs = action.nargs;
    if (nargs === null) {
      nargsPattern = '(-*A-*)';
    } else if (nargs === '?') {
      nargsPattern = '(-*A?-*)';
    } else if (nargs === '*') {
      nargsPattern = '(-*[A-]*)';
    } else if (nargs === '+') {
      nargsPattern = '(-*A[A-]*)';
    } else if (nargs === '...') {
      nargsPattern = '([-AO]*)';
    } else if (nargs === 'A...') {
      nargsPattern = '(-*A[-AO]*)';
    } else if (nargs === SUPPRESS) {
      nargsPattern = '(-*-*)';
    } else {
      nargsPattern = '(-*' + new Array(nargs).fill('A').join('-*') + '-*)';
    }
    if (action.optionStrings.length > 0) {
      nargsPattern = nargsPattern.replace(/-\*/g, '').replace(/-/g, '');
    }
    return nargsPattern;
  }

  matchArgument(action, argStringsPattern) {
    const nargsPattern = this.getNargsPattern(action);
    const match = new RegExp('^' + nargsPattern).exec(argStringsPattern);
    if (match === null) {
      let msg;
      if (action.nargs === null) msg = 'expected one argument';
      else if (action.nargs === '?') msg = 'expected at most one argument';
      else if (action.nargs === '+') msg = 'expected at least one argument';
      else msg = 'expected ' + action.nargs + ' argument' + (action.nargs === 1 ? '' : 's');
      throw new ArgumentError(action, msg);
    }
    return match[1].length;
  }

  matchArgumentsPartial(actions, argStringsPattern) {
    const result = [];
    for (let i = actions.length; i > 0; i--) {
      const actionsSlice = actions.slice(0, i);
      const pattern = actionsSlice.map((a) => this.getNargsPattern(a)).join('');
      const match = new RegExp('^' + pattern).exec(argStringsPattern);
      if (match !== null) {
        for (let g = 1; g < match.length; g++) result.push(match[g].length);
        break;
      }
    }
    return result;
  }

  parseOptional(argString) {
    if (argString === '') return null;
    if (this.prefixChars.indexOf(argString[0]) === -1) return null;
    if (this.optionStringActions.has(argString)) {
      return [this.optionStringActions.get(argString), argString, null];
    }
    if (argString.length === 1) return null;
    if (argString.indexOf('=') !== -1) {
      const [optionString, explicitArg] = splitOnce(argString, '=');
      if (this.optionStringActions.has(optionString)) {
        return [this.optionStringActions.get(optionString), optionString, explicitArg];
      }
    }
    const optionTuples = this.getOptionTuples(argString);
    if (optionTuples.length > 1) {
      const options = optionTuples.map((t) => t[1]).join(', ');
      this.error('ambiguous option: ' + argString + ' could match ' + options);
    } else if (optionTuples.length === 1) {
      return optionTuples[0];
    }
    if (/^-\d+$|^-\d*\.\d+$/.test(argString)) {
      if (!this.hasNegativeNumberOptionals()) return null;
    }
    if (argString.indexOf(' ') !== -1) return null;
    return [null, argString, null];
  }

  hasNegativeNumberOptionals() {
    for (const optionString of this.optionStringActions.keys()) {
      if (/^-\d+$|^-\d*\.\d+$/.test(optionString)) return true;
    }
    return false;
  }

  getOptionTuples(optionString) {
    const result = [];
    const chars = this.prefixChars;
    if (chars.indexOf(optionString[0]) !== -1 && chars.indexOf(optionString[1]) !== -1) {
      // A long option: only abbreviations, split at the '='.
      if (this.allowAbbrev) {
        let optionPrefix = optionString;
        let explicitArg = null;
        if (optionString.indexOf('=') !== -1) {
          const parts = splitOnce(optionString, '=');
          optionPrefix = parts[0];
          explicitArg = parts[1];
        }
        for (const [key, action] of this.optionStringActions) {
          if (key.indexOf(optionPrefix) === 0) {
            result.push([action, key, explicitArg]);
          }
        }
      }
    } else if (chars.indexOf(optionString[0]) !== -1 && chars.indexOf(optionString[1]) === -1) {
      // A short option: it can carry its argument in the same string.
      const optionPrefix = optionString;
      const explicitArg = null;
      const shortOptionPrefix = optionString.slice(0, 2);
      const shortExplicitArg = optionString.slice(2);
      for (const [key, action] of this.optionStringActions) {
        if (key === shortOptionPrefix) {
          result.push([action, key, shortExplicitArg]);
        } else if (key.indexOf(optionPrefix) === 0) {
          result.push([action, key, explicitArg]);
        }
      }
    } else {
      this.error('unexpected option string: ' + optionString);
    }
    return result;
  }

  getValues(action, argStrings) {
    const strings = argStrings.slice();
    const dashIndex = strings.indexOf('--');
    if (dashIndex !== -1) strings.splice(dashIndex, 1);
    if (strings.length === 0 && action.nargs === '?') {
      const value = action.optionStrings.length > 0 ? action.const : action.default;
      if (typeof value === 'string') {
        const converted = this.getValue(action, value);
        this.checkValue(action, converted);
        return converted;
      }
      return value;
    }
    if (strings.length === 1 && (action.nargs === null || action.nargs === '?')) {
      const value = this.getValue(action, strings[0]);
      this.checkValue(action, value);
      return value;
    }
    const value = strings.map((s) => this.getValue(action, s));
    for (const v of value) this.checkValue(action, v);
    return value;
  }

  getValue(action, argString) {
    const typeFunc = this.typeRegistry.has(action.type)
      ? this.typeRegistry.get(action.type) : action.type;
    try {
      return typeFunc(argString);
    } catch (e) {
      const name = typeof action.type === 'function'
        ? (action.type.pyName || action.type.name)
        : (action.type === null || action.type === undefined ? 'None' : String(action.type));
      throw new ArgumentError(action, 'invalid ' + name + ' value: ' + pyRepr(argString));
    }
  }

  checkValue(action, value) {
    if (action.choices === null || action.choices === undefined) return;
    if (action.choices.indexOf(value) === -1) {
      const choices = action.choices.map((c) => pyRepr(c)).join(', ');
      this.error('invalid choice: ' + pyRepr(value) + ' (choose from ' + choices + ')');
    }
  }

  // -- Help and errors ------------------------------------------------------

  formatUsage() {
    const formatter = this.getFormatter();
    formatter.addUsage(this.usage, this.actions, this.mutuallyExclusiveGroups);
    return formatter.formatHelp();
  }

  formatHelp() {
    const formatter = this.getFormatter();
    formatter.addUsage(this.usage, this.actions, this.mutuallyExclusiveGroups);
    formatter.addText(this.description);
    for (const actionGroup of this.actionGroups) {
      formatter.startSection(actionGroup.title);
      formatter.addText(actionGroup.description);
      formatter.addArguments(actionGroup.actions);
      formatter.endSection();
    }
    formatter.addText(this.epilog);
    return formatter.formatHelp();
  }

  getFormatter() {
    return new this.formatterClass(this.prog);
  }

  printUsage(fd) {
    const text = this.formatUsage();
    if (text) writeSync(fd === undefined ? 1 : fd, text);
  }

  printHelp(fd) {
    const text = this.formatHelp();
    if (text) writeSync(fd === undefined ? 1 : fd, text);
  }

  error(message) {
    this.printUsage(2);
    this.exit(2, this.prog + ': error: ' + message + '\n');
  }

  exit(status, message) {
    if (message) writeSync(2, message);
    process.exit(status);
  }
}

function splitOnce(text, sep) {
  const index = text.indexOf(sep);
  return [text.slice(0, index), text.slice(index + sep.length)];
}

module.exports = { ArgumentParser, HelpFormatter, ArgumentError, SUPPRESS, terminalColumns };

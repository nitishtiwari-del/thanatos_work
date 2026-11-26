'use strict';
// A port of CPython's argparse, limited to the features csvkit uses but
// reproducing its help layout, abbreviations and error messages exactly.

const textwrap = require('./textwrap.js');
const { percentFormat } = require('./format.js');
const { pyRepr } = require('./errors.js');

const OPTIONAL = '?';
const ZERO_OR_MORE = '*';
const ONE_OR_MORE = '+';

class ArgumentError extends Error {
    constructor(action, message) {
        super(message);
        this.argumentName = getActionName(action);
        this.pyMessage = message;
    }

    toString() {
        if (this.argumentName === null) return this.pyMessage;
        return `argument ${this.argumentName}: ${this.pyMessage}`;
    }
}

// Raised instead of calling sys.exit().
class SystemExit extends Error {
    constructor(code) {
        super(`exit ${code}`);
        this.code = code;
    }
}

function getActionName(action) {
    if (!action) return null;
    if (action.optionStrings.length) return action.optionStrings.join('/');
    if (action.metavar !== null && action.metavar !== undefined) return action.metavar;
    if (action.dest !== null && action.dest !== undefined) return action.dest;
    if (action.choices) return '{' + action.choices.join(',') + '}';
    return null;
}

// Python's int()
function pyInt(text) {
    const { isDecimalDigit, digitValue } = require('./unicodedata.js');
    const { isSpace } = require('./unicodedata.js');
    let s = '';
    for (const ch of text) {
        const cp = ch.codePointAt(0);
        if (isSpace(cp)) {
            s += ' ';
        } else if (cp < 128) {
            s += ch;
        } else if (isDecimalDigit(cp)) {
            s += String(digitValue(cp));
        } else {
            s += '\u0000';
        }
    }
    s = s.trim();
    const body = s.replace(/^[-+]/, '');
    if (!/^\d(?:_?\d)*$/.test(body)) {
        throw new Error(`invalid literal for int() with base 10: ${pyRepr(text)}`);
    }
    const digits = body.replace(/_/g, '');
    const value = Number(digits);
    return s.startsWith('-') ? -value : value;
}
pyInt.typeName = 'int';

class Action {
    constructor(options) {
        this.optionStrings = options.optionStrings || [];
        this.dest = options.dest;
        this.nargs = options.nargs === undefined ? null : options.nargs;
        this.constValue = options.const;
        this.default = options.default;
        this.type = options.type || null;
        this.choices = options.choices || null;
        this.required = options.required || false;
        this.help = options.help === undefined ? null : options.help;
        this.metavar = options.metavar === undefined ? null : options.metavar;
        this.actionType = options.action || 'store';
        this.version = options.version;
        if (this.actionType === 'store_true') {
            this.nargs = 0;
            this.constValue = true;
            if (this.default === undefined) this.default = false;
        } else if (this.actionType === 'store_false') {
            this.nargs = 0;
            this.constValue = false;
            if (this.default === undefined) this.default = true;
        } else if (this.actionType === 'store_const') {
            this.nargs = 0;
        } else if (this.actionType === 'version' || this.actionType === 'help') {
            this.nargs = 0;
            this.default = undefined;
        }
        if (this.default === undefined) this.default = null;
    }

    formatUsage() {
        return this.optionStrings[0];
    }

    call(parser, namespace, values, optionString) {
        switch (this.actionType) {
            case 'store':
                namespace[this.dest] = values;
                break;
            case 'store_true':
            case 'store_false':
            case 'store_const':
                namespace[this.dest] = this.constValue;
                break;
            case 'append': {
                const items = namespace[this.dest] === null ? [] : (namespace[this.dest] || []).slice();
                items.push(values);
                namespace[this.dest] = items;
                break;
            }
            case 'count':
                namespace[this.dest] = (namespace[this.dest] || 0) + 1;
                break;
            case 'help':
                parser.printHelp();
                parser.exit();
                break;
            case 'version': {
                const version = this.version === undefined || this.version === null ? parser.version : this.version;
                parser.io.stdout(percentFormat(version, { prog: parser.prog }) + '\n');
                parser.exit();
                break;
            }
            default:
                throw new Error('unsupported action ' + this.actionType);
        }
    }
}

class HelpFormatter {
    constructor(prog, { indentIncrement = 2, maxHelpPosition = 24, width = null } = {}) {
        if (width === null) width = terminalWidth() - 2;
        this.prog = prog;
        this.indentIncrement = indentIncrement;
        this.maxHelpPosition = Math.min(maxHelpPosition, Math.max(width - 20, indentIncrement * 2));
        this.width = width;
        this.currentIndent = 0;
        this.level = 0;
        this.actionMaxLength = 0;
        this.rootSection = { parent: null, heading: null, items: [] };
        this.currentSection = this.rootSection;
    }

    indent() {
        this.currentIndent += this.indentIncrement;
        this.level += 1;
    }

    dedent() {
        this.currentIndent -= this.indentIncrement;
        this.level -= 1;
    }

    addItem(fn) {
        this.currentSection.items.push(fn);
    }

    startSection(heading) {
        this.indent();
        const section = { parent: this.currentSection, heading, items: [] };
        this.addItem(() => this.formatSection(section));
        this.currentSection = section;
    }

    endSection() {
        this.currentSection = this.currentSection.parent;
        this.dedent();
    }

    formatSection(section) {
        if (section.parent !== null) this.indent();
        const itemHelp = joinParts(section.items.map((fn) => fn()));
        if (section.parent !== null) this.dedent();
        if (!itemHelp) return '';
        let heading = '';
        if (section.heading !== null && section.heading !== undefined) {
            heading = ' '.repeat(this.currentIndent) + section.heading + ':\n';
        }
        return joinParts(['\n', heading, itemHelp, '\n']);
    }

    addText(text) {
        if (text !== null && text !== undefined) this.addItem(() => this.formatText(text));
    }

    addUsage(usage, actions, groups, prefix = null) {
        this.addItem(() => this.formatUsage(usage, actions, groups, prefix));
    }

    addArgument(action) {
        if (action.help === '==SUPPRESS==') return;
        const invocation = this.formatActionInvocation(action);
        const actionLength = invocation.length + this.currentIndent;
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

    formatHelpText(text) {
        return text + '\n';
    }

    formatUsage(usage, actions, groups, prefix) {
        if (prefix === null || prefix === undefined) prefix = 'usage: ';

        if (usage !== null && usage !== undefined) {
            usage = percentFormat(usage, { prog: this.prog });
        } else if (actions.length === 0) {
            usage = this.prog;
        } else {
            const prog = this.prog;
            const optionals = actions.filter((a) => a.optionStrings.length);
            const positionals = actions.filter((a) => !a.optionStrings.length);

            const actionUsage = this.formatActionsUsage(optionals.concat(positionals), groups);
            usage = [prog, actionUsage].filter((s) => s).join(' ');

            const textWidth = this.width - this.currentIndent;
            if (prefix.length + usage.length > textWidth) {
                const partRegexp = /\(.*?\)+(?=\s|$)|\[.*?\]+(?=\s|$)|\S+/g;
                const optUsage = this.formatActionsUsage(optionals, groups);
                const posUsage = this.formatActionsUsage(positionals, groups);
                const optParts = optUsage.match(partRegexp) || [];
                const posParts = posUsage.match(partRegexp) || [];

                const getLines = (parts, indent, linePrefix = null) => {
                    const lines = [];
                    let line = [];
                    let lineLen = (linePrefix !== null ? linePrefix.length : indent.length) - 1;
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
                    if (linePrefix !== null && lines.length) lines[0] = lines[0].slice(indent.length);
                    return lines;
                };

                let lines;
                if (prefix.length + prog.length <= 0.75 * textWidth) {
                    const indent = ' '.repeat(prefix.length + prog.length + 1);
                    if (optParts.length) {
                        lines = getLines([prog].concat(optParts), indent, prefix);
                        lines = lines.concat(getLines(posParts, indent));
                    } else if (posParts.length) {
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

                usage = lines.join('\n');
            }
        }

        return `${prefix}${usage}\n\n`;
    }

    formatActionsUsage(actions, groups) {
        const parts = [];
        for (const action of actions) {
            if (action.help === '==SUPPRESS==') {
                parts.push(null);
                continue;
            }
            if (!action.optionStrings.length) {
                const def = this.getDefaultMetavarForPositional(action);
                parts.push(this.formatArgs(action, def));
            } else {
                const optionString = action.optionStrings[0];
                let part;
                if (action.nargs === 0) {
                    part = action.formatUsage();
                } else {
                    const def = this.getDefaultMetavarForOptional(action);
                    const argsString = this.formatArgs(action, def);
                    part = `${optionString} ${argsString}`;
                }
                if (!action.required) part = `[${part}]`;
                parts.push(part);
            }
        }

        let text = parts.filter((p) => p !== null).join(' ');
        text = text.replace(/([\[(]) /g, '$1');
        text = text.replace(/ ([\])])/g, '$1');
        text = text.replace(/[[(] *[\])]/g, '');
        text = text.replace(/\(([^|]*)\)/g, '$1');
        return text.trim();
    }

    formatText(text) {
        if (text.includes('%(prog)')) text = percentFormat(text, { prog: this.prog });
        const textWidth = Math.max(this.width - this.currentIndent, 11);
        const indent = ' '.repeat(this.currentIndent);
        return this.fillText(text, textWidth, indent) + '\n\n';
    }

    formatAction(action) {
        const helpPosition = Math.min(this.actionMaxLength + 2, this.maxHelpPosition);
        const helpWidth = Math.max(this.width - helpPosition, 11);
        const actionWidth = helpPosition - this.currentIndent - 2;
        let actionHeader = this.formatActionInvocation(action);
        let indentFirst = 0;

        if (!action.help) {
            actionHeader = ' '.repeat(this.currentIndent) + actionHeader + '\n';
        } else if (actionHeader.length <= actionWidth) {
            actionHeader = ' '.repeat(this.currentIndent) + actionHeader.padEnd(actionWidth) + '  ';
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

        return joinParts(parts);
    }

    formatActionInvocation(action) {
        if (!action.optionStrings.length) {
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
                parts.push(`${optionString} ${argsString}`);
            }
        }
        return parts.join(', ');
    }

    metavarFormatter(action, defaultMetavar) {
        let result;
        if (action.metavar !== null && action.metavar !== undefined) result = action.metavar;
        else if (action.choices !== null) result = '{' + action.choices.map(String).join(',') + '}';
        else result = defaultMetavar;

        return (tupleSize) => {
            if (Array.isArray(result)) return result;
            return new Array(tupleSize).fill(result);
        };
    }

    formatArgs(action, defaultMetavar) {
        const getMetavar = this.metavarFormatter(action, defaultMetavar);
        const nargs = action.nargs;
        if (nargs === null) return getMetavar(1)[0];
        if (nargs === OPTIONAL) return `[${getMetavar(1)[0]}]`;
        if (nargs === ZERO_OR_MORE) {
            const metavar = getMetavar(1);
            if (metavar.length === 2) return `[${metavar[0]} [${metavar[1]} ...]]`;
            return `[${metavar[0]} ...]`;
        }
        if (nargs === ONE_OR_MORE) {
            const metavar = getMetavar(2);
            return `${metavar[0]} [${metavar[1]} ...]`;
        }
        return getMetavar(nargs).join(' ');
    }

    expandHelp(action) {
        const params = { prog: this.prog, ...action };
        if (action.choices !== null && action.choices !== undefined) {
            params.choices = action.choices.map(String).join(', ');
        }
        return percentFormat(action.help, params);
    }

    splitLines(text, width) {
        text = text.replace(/[ \t\n\r\f\v]+/g, ' ').trim();
        return textwrap.wrap(text, width);
    }

    fillText(text, width, indent) {
        text = text.replace(/[ \t\n\r\f\v]+/g, ' ').trim();
        return textwrap.fill(text, width, { initialIndent: indent, subsequentIndent: indent });
    }

    getDefaultMetavarForOptional(action) {
        return action.dest.toUpperCase();
    }

    getDefaultMetavarForPositional(action) {
        return action.dest;
    }
}

function joinParts(partStrings) {
    return partStrings.filter((p) => p && p !== '==SUPPRESS==').join('');
}

function terminalWidth() {
    const columns = process.env.COLUMNS;
    if (columns !== undefined && columns !== '') {
        const value = parseInt(columns, 10);
        if (!Number.isNaN(value)) return value;
    }
    if (process.stdout && process.stdout.columns) return process.stdout.columns;
    return 80;
}

class ArgumentParser {
    constructor({ prog = 'prog', description = '', epilog = '', addHelp = true, io = null } = {}) {
        this.prog = prog;
        this.description = description;
        this.epilog = epilog;
        this.actions = [];
        this.optionStringActions = {};
        this.defaults = {};
        this.prefixChars = '-';
        this.version = null;
        this.io = io || {
            stdout: (s) => process.stdout.write(s),
            stderr: (s) => process.stderr.write(s),
        };

        if (addHelp) {
            this.addArgument(['-h', '--help'], { action: 'help', help: 'show this help message and exit' });
        }
    }

    _formatter() {
        return new HelpFormatter(this.prog);
    }

    addArgument(names, options = {}) {
        const optionStrings = [];
        let dest = options.dest;

        if (typeof names === 'string') names = [names];
        if (!names || names.length === 0 || !String(names[0]).startsWith('-')) {
            // Positional
            if (names && names.length && !String(names[0]).startsWith('-')) dest = dest || names[0];
            const action = new Action({ ...options, optionStrings: [], dest });
            if (action.required === false && options.required === undefined) {
                action.required = !(action.nargs === OPTIONAL || action.nargs === ZERO_OR_MORE);
            }
            this.actions.push(action);
            return action;
        }

        for (const name of names) optionStrings.push(name);

        if (!dest) {
            let longOption = optionStrings.find((s) => s.startsWith('--'));
            const base = longOption || optionStrings[0];
            dest = base.replace(/^-+/, '').replace(/-/g, '_');
        }

        const action = new Action({ ...options, optionStrings, dest });
        this.actions.push(action);
        for (const optionString of optionStrings) {
            this.optionStringActions[optionString] = action;
        }
        return action;
    }

    setDefaults(values) {
        Object.assign(this.defaults, values);
        for (const action of this.actions) {
            if (Object.prototype.hasOwnProperty.call(values, action.dest)) {
                action.default = values[action.dest];
            }
        }
    }

    getPositionalActions() {
        return this.actions.filter((a) => !a.optionStrings.length);
    }

    getOptionalActions() {
        return this.actions.filter((a) => a.optionStrings.length);
    }

    formatUsage() {
        const formatter = this._formatter();
        formatter.addUsage(null, this.actions, []);
        return formatter.formatHelp();
    }

    formatHelp() {
        const formatter = this._formatter();
        formatter.addUsage(null, this.actions, []);
        formatter.addText(this.description);

        formatter.startSection('positional arguments');
        formatter.addArguments(this.getPositionalActions());
        formatter.endSection();

        formatter.startSection('options');
        formatter.addArguments(this.getOptionalActions());
        formatter.endSection();

        formatter.addText(this.epilog);
        return formatter.formatHelp();
    }

    printHelp() {
        this.io.stdout(this.formatHelp());
    }

    printUsage(write) {
        write(this.formatUsage());
    }

    error(message) {
        this.io.stderr(this.formatUsage());
        this.io.stderr(`${this.prog}: error: ${message}\n`);
        throw new SystemExit(2);
    }

    exit(code = 0) {
        throw new SystemExit(code);
    }

    parseArgs(args) {
        const [namespace, argv] = this.parseKnownArgs(args);
        if (argv.length) {
            this.error(`unrecognized arguments: ${argv.join(' ')}`);
        }
        return namespace;
    }

    parseKnownArgs(args) {
        args = args.slice();
        const namespace = {};

        for (const action of this.actions) {
            if (action.dest !== undefined && !(action.dest in namespace)) {
                if (action.actionType !== 'help' && action.actionType !== 'version') {
                    namespace[action.dest] = action.default;
                }
            }
        }
        for (const dest of Object.keys(this.defaults)) {
            if (!(dest in namespace)) namespace[dest] = this.defaults[dest];
        }

        try {
            return this._parseKnownArgs(args, namespace);
        } catch (err) {
            if (err instanceof ArgumentError) this.error(err.toString());
            throw err;
        }
    }

    _parseOptional(argString) {
        if (!argString) return null;
        if (!this.prefixChars.includes(argString[0])) return null;
        if (argString in this.optionStringActions) {
            return [this.optionStringActions[argString], argString, null];
        }
        if (argString.length === 1) return null;
        if (argString.includes('=')) {
            const idx = argString.indexOf('=');
            const optionString = argString.slice(0, idx);
            const explicitArg = argString.slice(idx + 1);
            if (optionString in this.optionStringActions) {
                return [this.optionStringActions[optionString], optionString, explicitArg];
            }
        }

        const optionTuples = this._getOptionTuples(argString);
        if (optionTuples.length > 1) {
            const options = optionTuples.map((t) => t[1]).join(', ');
            this.error(`ambiguous option: ${argString} could match ${options}`);
        } else if (optionTuples.length === 1) {
            return optionTuples[0];
        }

        if (/^-\d+$|^-\d*\.\d+$/.test(argString)) {
            if (!this._hasNegativeNumberOptionals()) return null;
        }

        if (argString.includes(' ')) return null;

        return [null, argString, null];
    }

    _hasNegativeNumberOptionals() {
        return this.actions.some((a) => a.optionStrings.some((s) => /^-\d+$|^-\d*\.\d+$/.test(s)));
    }

    _getOptionTuples(optionString) {
        const result = [];
        const chars = this.prefixChars;
        if (chars.includes(optionString[0]) && chars.includes(optionString[1])) {
            let optionPrefix = optionString;
            let explicitArg = null;
            if (optionString.includes('=')) {
                const idx = optionString.indexOf('=');
                optionPrefix = optionString.slice(0, idx);
                explicitArg = optionString.slice(idx + 1);
            }
            for (const candidate of Object.keys(this.optionStringActions)) {
                if (candidate.startsWith(optionPrefix)) {
                    result.push([this.optionStringActions[candidate], candidate, explicitArg]);
                }
            }
        } else if (chars.includes(optionString[0]) && !chars.includes(optionString[1])) {
            const optionPrefix = optionString;
            const shortOptionPrefix = optionString.slice(0, 2);
            const shortExplicitArg = optionString.slice(2);
            for (const candidate of Object.keys(this.optionStringActions)) {
                if (candidate === shortOptionPrefix) {
                    result.push([this.optionStringActions[candidate], candidate, shortExplicitArg]);
                } else if (candidate.startsWith(optionPrefix)) {
                    result.push([this.optionStringActions[candidate], candidate, null]);
                }
            }
        } else {
            this.error(`unexpected option string: ${optionString}`);
        }
        return result;
    }

    _getNargsPattern(action) {
        const nargs = action.nargs;
        let pattern;
        if (nargs === null) pattern = '(-*A-*)';
        else if (nargs === OPTIONAL) pattern = '(-*A?-*)';
        else if (nargs === ZERO_OR_MORE) pattern = '(-*[A-]*)';
        else if (nargs === ONE_OR_MORE) pattern = '(-*A[A-]*)';
        else pattern = '(-*' + new Array(nargs).fill('A').join('-*') + '-*)';

        if (action.optionStrings.length) {
            pattern = pattern.split('-*').join('').split('-').join('');
        }
        return pattern;
    }

    _matchArgument(action, argStringsPattern) {
        const nargsPattern = this._getNargsPattern(action);
        const match = new RegExp('^' + nargsPattern).exec(argStringsPattern);
        if (match === null) {
            let msg;
            if (action.nargs === null) msg = 'expected one argument';
            else if (action.nargs === OPTIONAL) msg = 'expected at most one argument';
            else if (action.nargs === ONE_OR_MORE) msg = 'expected at least one argument';
            else msg = `expected ${action.nargs} argument${action.nargs === 1 ? '' : 's'}`;
            throw new ArgumentError(action, msg);
        }
        return match[1].length;
    }

    _matchArgumentsPartial(actions, argStringsPattern) {
        const result = [];
        for (let i = actions.length; i > 0; i--) {
            const actionsSlice = actions.slice(0, i);
            const pattern = actionsSlice.map((a) => this._getNargsPattern(a)).join('');
            const match = new RegExp('^' + pattern).exec(argStringsPattern);
            if (match !== null) {
                for (let g = 1; g < match.length; g++) result.push(match[g].length);
                break;
            }
        }
        return result;
    }

    _parseKnownArgs(argStrings, namespace) {
        const optionStringIndices = new Map();
        const patternParts = [];
        for (let i = 0; i < argStrings.length; i++) {
            const argString = argStrings[i];
            if (argString === '--') {
                patternParts.push('-');
                for (let j = i + 1; j < argStrings.length; j++) patternParts.push('A');
                break;
            }
            const optionTuple = this._parseOptional(argString);
            if (optionTuple === null) {
                patternParts.push('A');
            } else {
                optionStringIndices.set(i, optionTuple);
                patternParts.push('O');
            }
        }
        const argStringsPattern = patternParts.join('');

        const seenActions = new Set();
        const seenNonDefaultActions = new Set();
        const extras = [];

        const takeAction = (action, argumentStrings, optionString) => {
            seenActions.add(action);
            const argumentValues = this._getValues(action, argumentStrings);
            if (argumentValues !== action.default) seenNonDefaultActions.add(action);
            action.call(this, namespace, argumentValues, optionString);
        };

        const consumeOptional = (startIndex) => {
            const optionTuple = optionStringIndices.get(startIndex);
            let [action, optionString, explicitArg] = optionTuple;
            const actionTuples = [];
            let stop;

            for (;;) {
                if (action === null) {
                    extras.push(argStrings[startIndex]);
                    return startIndex + 1;
                }

                if (explicitArg !== null) {
                    const argCount = this._matchArgument(action, 'A');
                    if (argCount === 0 && !this.prefixChars.includes(optionString[1]) && explicitArg !== '') {
                        actionTuples.push([action, [], optionString]);
                        const char = optionString[0];
                        optionString = char + explicitArg[0];
                        const newExplicitArg = explicitArg.slice(1) || null;
                        if (optionString in this.optionStringActions) {
                            action = this.optionStringActions[optionString];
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
                    const argCount = this._matchArgument(action, selectedPatterns);
                    stop = start + argCount;
                    const args = argStrings.slice(start, stop);
                    actionTuples.push([action, args, optionString]);
                    break;
                }
            }

            for (const [a, args, optStr] of actionTuples) takeAction(a, args, optStr);
            return stop;
        };

        const positionals = this.getPositionalActions();

        const consumePositionals = (startIndex) => {
            const selectedPattern = argStringsPattern.slice(startIndex);
            const argCounts = this._matchArgumentsPartial(positionals, selectedPattern);
            for (let i = 0; i < argCounts.length; i++) {
                const action = positionals[i];
                const argCount = argCounts[i];
                const args = argStrings.slice(startIndex, startIndex + argCount);
                startIndex += argCount;
                takeAction(action, args, undefined);
            }
            positionals.splice(0, argCounts.length);
            return startIndex;
        };

        let startIndex = 0;
        const indices = [...optionStringIndices.keys()];
        const maxOptionStringIndex = indices.length ? Math.max(...indices) : -1;

        while (startIndex <= maxOptionStringIndex) {
            const nextOptionStringIndex = Math.min(...indices.filter((index) => index >= startIndex));
            if (startIndex !== nextOptionStringIndex) {
                const positionalsEndIndex = consumePositionals(startIndex);
                if (positionalsEndIndex > startIndex) {
                    startIndex = positionalsEndIndex;
                    continue;
                } else {
                    startIndex = positionalsEndIndex;
                }
            }

            if (!optionStringIndices.has(startIndex)) {
                extras.push(...argStrings.slice(startIndex, nextOptionStringIndex));
                startIndex = nextOptionStringIndex;
            }

            startIndex = consumeOptional(startIndex);
        }

        const stopIndex = consumePositionals(startIndex);
        extras.push(...argStrings.slice(stopIndex));

        const requiredActions = [];
        for (const action of this.actions) {
            if (!seenActions.has(action)) {
                if (action.required) requiredActions.push(getActionName(action));
                else if (
                    action.default !== null &&
                    typeof action.default === 'string' &&
                    namespace[action.dest] === action.default
                ) {
                    namespace[action.dest] = this._getValue(action, action.default);
                }
            }
        }

        if (requiredActions.length) {
            this.error(`the following arguments are required: ${requiredActions.join(', ')}`);
        }

        return [namespace, extras];
    }

    _getValues(action, argStrings) {
        if (argStrings.includes('--')) {
            argStrings = argStrings.slice();
            argStrings.splice(argStrings.indexOf('--'), 1);
        }

        let value;
        if (!argStrings.length && action.nargs === OPTIONAL) {
            value = action.optionStrings.length ? action.constValue : action.default;
            if (typeof value === 'string') {
                value = this._getValue(action, value);
                this._checkValue(action, value);
            }
        } else if (!argStrings.length && action.nargs === ZERO_OR_MORE && !action.optionStrings.length) {
            value = action.default !== null ? action.default : argStrings;
            this._checkValue(action, value);
        } else if (argStrings.length === 1 && (action.nargs === null || action.nargs === OPTIONAL)) {
            value = this._getValue(action, argStrings[0]);
            this._checkValue(action, value);
        } else {
            value = argStrings.map((v) => this._getValue(action, v));
            for (const v of value) this._checkValue(action, v);
        }

        return value;
    }

    _getValue(action, argString) {
        const typeFunc = action.type;
        if (!typeFunc) return argString;
        try {
            return typeFunc(argString);
        } catch (err) {
            const name = typeFunc.typeName || typeFunc.name || 'type';
            if (err && err.argparseMessage) {
                throw new ArgumentError(action, err.argparseMessage);
            }
            throw new ArgumentError(action, `invalid ${name} value: ${pyRepr(argString)}`);
        }
    }

    _checkValue(action, value) {
        if (action.choices !== null && action.choices !== undefined) {
            if (!action.choices.includes(value)) {
                const choices = action.choices.map((c) => pyRepr(c)).join(', ');
                throw new ArgumentError(action, `invalid choice: ${pyRepr(value)} (choose from ${choices})`);
            }
        }
    }
}

module.exports = {
    ArgumentParser,
    HelpFormatter,
    Action,
    ArgumentError,
    SystemExit,
    pyInt,
    terminalWidth,
    OPTIONAL,
    ZERO_OR_MORE,
    ONE_OR_MORE,
};

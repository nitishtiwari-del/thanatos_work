/*
  Licensed to the Apache Software Foundation (ASF) under one or more
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * A formatter of help messages for command line options.
 *
 * @deprecated since 1.10.0, use {@link org.apache.commons.cli.help.HelpFormatter} instead.
 * @module
 */

import { CR, LF, SP, TAB } from './Char.js';
import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/OptionFormatter.js';
import { IllegalArgumentException, requireNonNull } from '../java/errors.js';
import { DEFAULT_OPTION_GROUP_SEPARATOR } from '../help/AbstractHelpFormatter.js';
import { LINE_SEPARATOR } from '../java/format.js';
import { StringBuilder, compareToIgnoreCase, isWhitespace, newCharArray, sort, trim } from '../java/lang.js';
import { isEmpty } from './Util.js';
import { print } from '../java/system.js';

/** The header of the column of the option names. */
const HEADER_OPTIONS = 'Options';

/** The header of the column of the versions. */
const HEADER_SINCE = 'Since';

/** The header of the column of the descriptions. */
const HEADER_DESCRIPTION = 'Description';

/** The default width of a line. */
export const DEFAULT_WIDTH = 74;

/** The default padding at the left of a line. */
export const DEFAULT_LEFT_PAD = 1;

/** The default padding before a description. */
export const DEFAULT_DESC_PAD = 3;

/** The default prefix of the syntax line. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';

/** The default separator between the long name of an option and its argument. */
export const DEFAULT_LONG_OPT_SEPARATOR = ' ';

/** The default name of an argument. */
export const DEFAULT_ARG_NAME = 'arg';

/**
 * Gets the description of an option, which is empty when the option has none.
 *
 * @param {import('./Option.js').Option} option the option.
 * @return {string} the description.
 */
export function getDescription(option) {
    const desc = option.getDescription();
    return desc === null ? '' : desc;
}

/**
 * The description of a deprecated option the formatter writes when it is told to show deprecations.
 *
 * @param {import('./Option.js').Option} option the option.
 * @return {string} the description.
 */
const DEFAULT_DEPRECATED_FORMAT = option => `[Deprecated] ${getDescription(option)}`;

/**
 * A writer that collects what is printed to it, the {@code PrintWriter} the formatter writes to.
 */
export class PrintWriter {
    /**
     * Constructs a writer over a buffer, which is standard output when none is given.
     *
     * @param {?StringBuilder} [buffer] the buffer to write to.
     */
    constructor(buffer = null) {
        this.buffer = buffer;
    }

    /**
     * Prints a line.
     *
     * @param {string} text the line to print.
     */
    println(text) {
        if (this.buffer === null) {
            print(`${text}${LINE_SEPARATOR}`);
        } else {
            this.buffer.append(`${text}${LINE_SEPARATOR}`);
        }
    }
}

/**
 * Builds {@code HelpFormatter} instances.
 */
export class Builder {
    /** Constructs a builder with the default values. */
    constructor() {
        this.deprecatedFormatFunction = DEFAULT_DEPRECATED_FORMAT;
        this.printStream = new PrintWriter();
        this.showSince = false;
    }

    /**
     * Builds the formatter.
     *
     * @return {HelpFormatter} the formatter.
     */
    get() {
        return new HelpFormatter(this.deprecatedFormatFunction, this.printStream, this.showSince);
    }

    /**
     * Sets the writer the formatter prints to.
     *
     * @param {PrintWriter} printWriter the writer, not null.
     * @return {Builder} this.
     */
    setPrintWriter(printWriter) {
        this.printStream = requireNonNull(printWriter, 'printWriter');
        return this;
    }

    /**
     * Sets whether the formatter marks deprecated options, or the function that describes them.
     *
     * @param {boolean|?function(import('./Option.js').Option): string} useDefaultFormat whether to use the default
     *        format, or the function to use.
     * @return {Builder} this.
     */
    setShowDeprecated(useDefaultFormat) {
        if (typeof useDefaultFormat === 'boolean') {
            return this.setShowDeprecated(useDefaultFormat ? DEFAULT_DEPRECATED_FORMAT : null);
        }
        this.deprecatedFormatFunction = useDefaultFormat;
        return this;
    }

    /**
     * Sets whether the formatter shows the version an option was added in.
     *
     * @param {boolean} showSince whether to show the version.
     * @return {Builder} this.
     */
    setShowSince(showSince) {
        this.showSince = showSince;
        return this;
    }
}

/**
 * The comparator that sorts options by their key, ignoring case.
 *
 * @param {import('./Option.js').Option} opt1 the first option.
 * @param {import('./Option.js').Option} opt2 the second option.
 * @return {number} the order of the two options.
 */
const OPTION_COMPARATOR = (opt1, opt2) => compareToIgnoreCase(opt1.getKey(), opt2.getKey());

/**
 * A formatter of help messages for command line options.
 */
export class HelpFormatter {
    /**
     * Constructs a formatter.
     *
     * @param {?function(import('./Option.js').Option): string} [deprecatedFormatFunction] the function that describes
     *        a deprecated option, or null not to mark them.
     * @param {PrintWriter} [printWriter] the writer the formatter prints to.
     * @param {boolean} [showSince] whether to show the version an option was added in.
     */
    constructor(deprecatedFormatFunction = null, printWriter = new PrintWriter(), showSince = false) {
        this.defaultWidth = DEFAULT_WIDTH;
        this.defaultLeftPad = DEFAULT_LEFT_PAD;
        this.defaultDescPad = DEFAULT_DESC_PAD;
        this.defaultSyntaxPrefix = DEFAULT_SYNTAX_PREFIX;
        this.defaultNewLine = LINE_SEPARATOR;
        this.defaultOptPrefix = DEFAULT_OPT_PREFIX;
        this.defaultLongOptPrefix = DEFAULT_LONG_OPT_PREFIX;
        this.defaultArgName = DEFAULT_ARG_NAME;
        this.optionComparator = OPTION_COMPARATOR;
        this.deprecatedFormatFunction = deprecatedFormatFunction;
        this.printWriter = printWriter;
        this.showSince = showSince;
        this.longOptSeparator = DEFAULT_LONG_OPT_SEPARATOR;
    }

    /**
     * Creates a builder.
     *
     * @return {Builder} a new builder.
     */
    static builder() {
        return new Builder();
    }

    /**
     * Appends the usage clause of an option.
     *
     * @param {StringBuilder} buff the buffer to append to.
     * @param {import('./Option.js').Option} option the option to append.
     * @param {boolean} required whether the option is required.
     */
    appendOption(buff, option, required) {
        if (!required) {
            buff.append('[');
        }
        if (option.getOpt() !== null) {
            buff.append(DEFAULT_OPT_PREFIX).append(option.getOpt());
        } else {
            buff.append(DEFAULT_LONG_OPT_PREFIX).append(option.getLongOpt());
        }
        if (option.hasArg() && (option.getArgName() === null || option.getArgName().length > 0)) {
            buff.append(option.getOpt() === null ? this.longOptSeparator : ' ');
            buff.append(`<${option.getArgName() !== null ? option.getArgName() : this.getArgName()}>`);
        }
        if (!required) {
            buff.append(']');
        }
    }

    /**
     * Appends the usage clause of an option group.
     *
     * @param {StringBuilder} buff the buffer to append to.
     * @param {import('./OptionGroup.js').OptionGroup} optionGroup the group to append.
     */
    appendOptionGroup(buff, optionGroup) {
        if (!optionGroup.isRequired()) {
            buff.append('[');
        }
        const optList = [...optionGroup.getOptions()];
        if (this.getOptionComparator() !== null) {
            sort(optList, this.getOptionComparator());
        }
        for (let i = 0; i < optList.length; i++) {
            this.appendOption(buff, optList[i], true);
            if (i < optList.length - 1) {
                buff.append(DEFAULT_OPTION_GROUP_SEPARATOR);
            }
        }
        if (!optionGroup.isRequired()) {
            buff.append(']');
        }
    }

    /**
     * Appends the help for the options to a buffer.
     *
     * @param {StringBuilder} sb the buffer to append to.
     * @param {number} width the width of a line.
     * @param {import('./Options.js').Options} options the options to describe.
     * @param {number} leftPad the padding at the left of a line.
     * @param {number} descPad the padding before a description.
     * @return {StringBuilder} the buffer.
     */
    appendOptions(sb, width, options, leftPad, descPad) {
        const lpad = this.createPadding(leftPad);
        const dpad = this.createPadding(descPad);
        let max = 0;
        const maxSince = this.showSince ? this.determineMaxSinceLength(options) + leftPad | 0 : 0;
        const prefixList = [];
        const optList = options.helpOptions();
        if (this.getOptionComparator() !== null) {
            sort(optList, this.getOptionComparator());
        }
        for (const option of optList) {
            const optBuf = new StringBuilder();
            if (option.getOpt() === null) {
                optBuf.append(lpad).append('   ').append(this.getLongOptPrefix()).append(option.getLongOpt());
            } else {
                optBuf.append(lpad).append(this.getOptPrefix()).append(option.getOpt());
                if (option.hasLongOpt()) {
                    optBuf.append(',').append(this.getLongOptPrefix()).append(option.getLongOpt());
                }
            }
            if (option.hasArg()) {
                const argName = option.getArgName();
                if (argName !== null && argName.length === 0) {
                    optBuf.append(' ');
                } else {
                    optBuf.append(option.hasLongOpt() ? this.longOptSeparator : ' ');
                    optBuf.append(`<${argName !== null ? option.getArgName() : this.getArgName()}>`);
                }
            }
            prefixList.push(optBuf);
            max = Math.max(optBuf.toString().length + maxSince | 0, max);
        }
        const nextLineTabStop = max + descPad | 0;
        if (this.showSince) {
            const optHeader = new StringBuilder(HEADER_OPTIONS)
                .append(this.createPadding(max - maxSince - HEADER_OPTIONS.length + leftPad | 0))
                .append(HEADER_SINCE);
            optHeader.append(this.createPadding(max - optHeader.toString().length | 0))
                .append(lpad)
                .append(HEADER_DESCRIPTION);
            this.appendWrappedText(sb, width, nextLineTabStop, optHeader.toString());
            sb.append(this.getNewLine());
        }
        for (let i = 0; i < optList.length; i++) {
            const option = optList[i];
            const optBuf = new StringBuilder(prefixList[i].toString());
            if (optBuf.toString().length < max) {
                optBuf.append(this.createPadding(max - maxSince - optBuf.toString().length | 0));
                if (this.showSince) {
                    optBuf.append(lpad)
                        .append(option.getSince() === null ? DEFAULT_OPT_PREFIX : option.getSince());
                }
                optBuf.append(this.createPadding(max - optBuf.toString().length | 0));
            }
            optBuf.append(dpad);
            if (this.deprecatedFormatFunction !== null && option.isDeprecated()) {
                optBuf.append(trim(this.deprecatedFormatFunction(option)));
            } else if (option.getDescription() !== null) {
                optBuf.append(option.getDescription());
            }
            this.appendWrappedText(sb, width, nextLineTabStop, optBuf.toString());
            if (i < optList.length - 1) {
                sb.append(this.getNewLine());
            }
        }
        return sb;
    }

    /**
     * Appends text to a buffer, wrapped to a width.
     *
     * @param {StringBuilder} appendable the buffer to append to.
     * @param {number} width the width of a line.
     * @param {number} nextLineTabStop the column at which a wrapped line starts.
     * @param {string} text the text to append.
     * @return {StringBuilder} the buffer.
     */
    appendWrappedText(appendable, width, nextLineTabStop, text) {
        if (width <= 0) {
            return appendable;
        }
        let render = text;
        let nextLineTabStopPos = nextLineTabStop;
        let pos = this.findWrapPos(render, width, 0);
        if (pos === -1) {
            appendable.append(this.rtrim(render));
            return appendable;
        }
        appendable.append(this.rtrim(render.substring(0, pos))).append(this.getNewLine());
        if (nextLineTabStopPos >= width) {
            nextLineTabStopPos = 1;
        }
        const padding = this.createPadding(nextLineTabStopPos);
        for (;;) {
            render = padding + trim(render.substring(pos));
            pos = this.findWrapPos(render, width, 0);
            if (pos === -1) {
                appendable.append(render);
                return appendable;
            }
            if (render.length > width && pos === nextLineTabStopPos - 1) {
                pos = width;
            }
            appendable.append(this.rtrim(render.substring(0, pos))).append(this.getNewLine());
        }
    }

    /**
     * Creates a string of spaces.
     *
     * @param {number} len the length of the string.
     * @return {string} the string of spaces.
     */
    createPadding(len) {
        return newCharArray(len, ' ');
    }

    /**
     * Finds the length of the longest version an option was added in.
     *
     * @param {import('./Options.js').Options} options the options to measure.
     * @return {number} the length.
     */
    determineMaxSinceLength(options) {
        const minLen = HEADER_SINCE.length;
        const lengths = options.getOptions()
            .map(option => option.getSince() === null ? minLen : option.getSince().length);
        const len = lengths.length === 0 ? minLen : Math.max(...lengths);
        return len < minLen ? minLen : len;
    }

    /**
     * Finds the position at which the text wraps.
     *
     * @param {string} text the text to wrap.
     * @param {number} width the width of a line.
     * @param {number} startPos the position to start the search at.
     * @return {number} the position to wrap at, or -1 when the text fits.
     */
    findWrapPos(text, width, startPos) {
        let pos = text.indexOf(LF, startPos);
        if (pos !== -1 && pos <= width) {
            return pos + 1;
        }
        pos = text.indexOf(TAB, startPos);
        if (pos !== -1 && pos <= width) {
            return pos + 1;
        }
        if (startPos + width >= text.length) {
            return -1;
        }
        for (pos = startPos + width; pos >= startPos; --pos) {
            const c = text.charAt(pos);
            if (c === SP || c === LF || c === CR) {
                break;
            }
        }
        if (pos > startPos) {
            return pos;
        }
        pos = startPos + width;
        return pos === text.length ? -1 : pos;
    }

    /**
     * Gets the name of an argument.
     *
     * @return {?string} the name.
     */
    getArgName() {
        return this.defaultArgName;
    }

    /**
     * Gets the padding before a description.
     *
     * @return {number} the padding.
     */
    getDescPadding() {
        return this.defaultDescPad;
    }

    /**
     * Gets the padding at the left of a line.
     *
     * @return {number} the padding.
     */
    getLeftPadding() {
        return this.defaultLeftPad;
    }

    /**
     * Gets the prefix of a long option.
     *
     * @return {?string} the prefix.
     */
    getLongOptPrefix() {
        return this.defaultLongOptPrefix;
    }

    /**
     * Gets the separator between the long name of an option and its argument.
     *
     * @return {?string} the separator.
     */
    getLongOptSeparator() {
        return this.longOptSeparator;
    }

    /**
     * Gets the line separator.
     *
     * @return {?string} the line separator.
     */
    getNewLine() {
        return this.defaultNewLine;
    }

    /**
     * Gets the comparator that sorts the options.
     *
     * @return {?function(import('./Option.js').Option, import('./Option.js').Option): number} the comparator.
     */
    getOptionComparator() {
        return this.optionComparator;
    }

    /**
     * Gets the prefix of a short option.
     *
     * @return {?string} the prefix.
     */
    getOptPrefix() {
        return this.defaultOptPrefix;
    }

    /**
     * Gets the prefix of the syntax line.
     *
     * @return {?string} the prefix.
     */
    getSyntaxPrefix() {
        return this.defaultSyntaxPrefix;
    }

    /**
     * Gets the width of a line.
     *
     * @return {number} the width.
     */
    getWidth() {
        return this.defaultWidth;
    }

    /**
     * Prints the help for the options, with the syntax line, a header and a footer.
     *
     * @param {...*} args the arguments of one of the {@code printHelp} overloads.
     */
    printHelp(...args) {
        if (args[0] instanceof PrintWriter) {
            const [pw, width, cmdLineSyntax, header, options, leftPad, descPad, footer, autoUsage = false] = args;
            if (isEmpty(cmdLineSyntax)) {
                throw new IllegalArgumentException('cmdLineSyntax not provided');
            }
            if (autoUsage) {
                this.printUsage(pw, width, cmdLineSyntax, options);
            } else {
                this.printUsage(pw, width, cmdLineSyntax);
            }
            if (header !== null && header.length > 0) {
                this.printWrapped(pw, width, header);
            }
            this.printOptions(pw, width, options, leftPad, descPad);
            if (footer !== null && footer.length > 0) {
                this.printWrapped(pw, width, footer);
            }
            return;
        }
        if (typeof args[0] === 'number') {
            const [width, cmdLineSyntax, header, options, footer, autoUsage = false] = args;
            this.printHelp(this.printWriter, width, cmdLineSyntax, header, options, this.getLeftPadding(),
                this.getDescPadding(), footer, autoUsage);
            return;
        }
        if (args.length === 2 || args.length === 3 && typeof args[2] === 'boolean') {
            const [cmdLineSyntax, options, autoUsage = false] = args;
            this.printHelp(this.getWidth(), cmdLineSyntax, null, options, null, autoUsage);
            return;
        }
        const [cmdLineSyntax, header, options, footer, autoUsage = false] = args;
        this.printHelp(this.getWidth(), cmdLineSyntax, header, options, footer, autoUsage);
    }

    /**
     * Prints the help for the options.
     *
     * @param {PrintWriter} pw the writer to print to.
     * @param {number} width the width of a line.
     * @param {import('./Options.js').Options} options the options to describe.
     * @param {number} leftPad the padding at the left of a line.
     * @param {number} descPad the padding before a description.
     */
    printOptions(pw, width, options, leftPad, descPad) {
        pw.println(this.appendOptions(new StringBuilder(), width, options, leftPad, descPad).toString());
    }

    /**
     * Prints the syntax line, with the options when they are given.
     *
     * @param {PrintWriter} pw the writer to print to.
     * @param {number} width the width of a line.
     * @param {string} app the syntax of the command line.
     * @param {import('./Options.js').Options} [options] the options to describe.
     */
    printUsage(pw, width, app, options) {
        if (options === undefined) {
            const argPos = app.indexOf(' ') + 1;
            this.printWrapped(pw, width, this.getSyntaxPrefix().length + argPos, this.getSyntaxPrefix() + app);
            return;
        }
        const buff = new StringBuilder(this.getSyntaxPrefix()).append(app).append(SP);
        const processedGroups = [];
        const optList = [...options.getOptions()];
        if (this.getOptionComparator() !== null) {
            sort(optList, this.getOptionComparator());
        }
        for (let i = 0; i < optList.length; i++) {
            const option = optList[i];
            const group = options.getOptionGroup(option);
            if (group !== null) {
                if (!processedGroups.includes(group)) {
                    processedGroups.push(group);
                    this.appendOptionGroup(buff, group);
                }
            } else {
                this.appendOption(buff, option, option.isRequired());
            }
            if (i < optList.length - 1) {
                buff.append(SP);
            }
        }
        this.printWrapped(pw, width, buff.toString().indexOf(' ') + 1, buff.toString());
    }

    /**
     * Prints text, wrapped to a width.
     *
     * @param {PrintWriter} pw the writer to print to.
     * @param {number} width the width of a line.
     * @param {number|string} nextLineTabStopOrText the column at which a wrapped line starts, or the text.
     * @param {string} [text] the text to print.
     */
    printWrapped(pw, width, nextLineTabStopOrText, text) {
        if (text === undefined) {
            this.printWrapped(pw, width, 0, nextLineTabStopOrText);
            return;
        }
        pw.println(this.renderWrappedTextBlock(new StringBuilder(), width, nextLineTabStopOrText, text).toString());
    }

    /**
     * Renders the help for the options into a buffer.
     *
     * @param {StringBuilder} sb the buffer to append to.
     * @param {number} width the width of a line.
     * @param {import('./Options.js').Options} options the options to describe.
     * @param {number} leftPad the padding at the left of a line.
     * @param {number} descPad the padding before a description.
     * @return {StringBuilder} the buffer.
     */
    renderOptions(sb, width, options, leftPad, descPad) {
        return this.appendOptions(sb, width, options, leftPad, descPad);
    }

    /**
     * Renders text into a buffer, wrapped to a width.
     *
     * @param {StringBuilder} sb the buffer to append to.
     * @param {number} width the width of a line.
     * @param {number} nextLineTabStop the column at which a wrapped line starts.
     * @param {string} text the text to append.
     * @return {StringBuilder} the buffer.
     */
    renderWrappedText(sb, width, nextLineTabStop, text) {
        return this.appendWrappedText(sb, width, nextLineTabStop, text);
    }

    /**
     * Renders a block of text into a buffer, wrapping each of its lines.
     *
     * @param {StringBuilder} appendable the buffer to append to.
     * @param {number} width the width of a line.
     * @param {number} nextLineTabStop the column at which a wrapped line starts.
     * @param {string} text the text to append.
     * @return {StringBuilder} the buffer.
     */
    renderWrappedTextBlock(appendable, width, nextLineTabStop, text) {
        let firstLine = true;
        for (const line of readLines(text)) {
            if (!firstLine) {
                appendable.append(this.getNewLine());
            } else {
                firstLine = false;
            }
            this.appendWrappedText(appendable, width, nextLineTabStop, line);
        }
        return appendable;
    }

    /**
     * Removes the trailing whitespace of a string.
     *
     * @param {?string} s the string to trim.
     * @return {?string} the trimmed string.
     */
    rtrim(s) {
        if (isEmpty(s)) {
            return s;
        }
        let pos = s.length;
        while (pos > 0 && isWhitespace(s.charAt(pos - 1))) {
            --pos;
        }
        return s.substring(0, pos);
    }

    /**
     * Sets the name of an argument.
     *
     * @param {?string} name the name.
     */
    setArgName(name) {
        this.defaultArgName = name;
    }

    /**
     * Sets the padding before a description.
     *
     * @param {number} padding the padding.
     */
    setDescPadding(padding) {
        this.defaultDescPad = padding;
    }

    /**
     * Sets the padding at the left of a line.
     *
     * @param {number} padding the padding.
     */
    setLeftPadding(padding) {
        this.defaultLeftPad = padding;
    }

    /**
     * Sets the prefix of a long option.
     *
     * @param {?string} prefix the prefix.
     */
    setLongOptPrefix(prefix) {
        this.defaultLongOptPrefix = prefix;
    }

    /**
     * Sets the separator between the long name of an option and its argument.
     *
     * @param {?string} longOptSeparator the separator.
     */
    setLongOptSeparator(longOptSeparator) {
        this.longOptSeparator = longOptSeparator;
    }

    /**
     * Sets the line separator.
     *
     * @param {?string} newline the line separator.
     */
    setNewLine(newline) {
        this.defaultNewLine = newline;
    }

    /**
     * Sets the comparator that sorts the options.
     *
     * @param {?function(import('./Option.js').Option, import('./Option.js').Option): number} comparator the
     *        comparator, or null to keep the order of the options.
     */
    setOptionComparator(comparator) {
        this.optionComparator = comparator;
    }

    /**
     * Sets the prefix of a short option.
     *
     * @param {?string} prefix the prefix.
     */
    setOptPrefix(prefix) {
        this.defaultOptPrefix = prefix;
    }

    /**
     * Sets the prefix of the syntax line.
     *
     * @param {?string} prefix the prefix.
     */
    setSyntaxPrefix(prefix) {
        this.defaultSyntaxPrefix = prefix;
    }

    /**
     * Sets the width of a line.
     *
     * @param {number} width the width.
     */
    setWidth(width) {
        this.defaultWidth = width;
    }
}

/**
 * Splits text into lines, as a {@code BufferedReader} over it does: a line ends at a line feed, a carriage return or
 * the two together, and a trailing separator does not start a line of its own.
 *
 * @param {string} text the text to split.
 * @return {string[]} the lines.
 */
function readLines(text) {
    const lines = [];
    let line = '';
    for (let i = 0; i < text.length; i++) {
        const c = text.charAt(i);
        if (c === LF || c === CR) {
            lines.push(line);
            line = '';
            if (c === CR && i + 1 < text.length && text.charAt(i + 1) === LF) {
                i++;
            }
        } else {
            line += c;
        }
    }
    if (line.length > 0) {
        lines.push(line);
    }
    return lines;
}

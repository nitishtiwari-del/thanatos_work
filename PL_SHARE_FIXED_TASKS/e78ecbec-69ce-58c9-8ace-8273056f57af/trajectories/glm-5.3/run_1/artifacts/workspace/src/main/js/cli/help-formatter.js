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
 * The deprecated HelpFormatter, the port of org.apache.commons.cli.HelpFormatter:
 * the usage line, the wrapped options and the texts the application prints.
 */

import { Option } from './option.js';
import { OptionGroup } from './option-group.js';
import { Options } from './options.js';
import { DEFAULT_OPT_PREFIX, DEFAULT_LONG_OPT_PREFIX } from '../help/option-formatter.js';
import { DEFAULT_OPTION_GROUP_SEPARATOR } from '../help/abstract-help-formatter.js';
import { repeat } from '../help/util.js';
import { JStringBuilder, compareToIgnoreCase } from '../java/strings.js';
import { PrintWriter, readLines } from '../java/io.js';
import { out as systemOutStream, lineSeparator } from '../java/system.js';
import { isWhitespace } from '../java/character.js';
import { ClassCastException, IllegalArgumentException, NullPointerException, IOException,
    UncheckedIOException } from '../java/errors.js';

/** The header of the options column. */
const HEADER_OPTIONS = 'Options';

/** The header of the version column. */
const HEADER_SINCE = 'Since';

/** The header of the description column. */
const HEADER_DESCRIPTION = 'Description';

/** The width the help text wraps at by default. */
export const DEFAULT_WIDTH = 74;

/** The padding before the text by default. */
export const DEFAULT_LEFT_PAD = 1;

/** The padding before the description by default. */
export const DEFAULT_DESC_PAD = 3;

/** The prefix of a usage line by default. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';

/** The separator between the long option and its argument. */
export const DEFAULT_LONG_OPT_SEPARATOR = ' ';


/** The name of an argument by default. */
export const DEFAULT_ARG_NAME = 'arg';

/**
 * The comparator the options are sorted with by default: by their keys,
 * ignoring case.
 * @param {Option} opt1 the first option
 * @param {Option} opt2 the second option
 * @returns {number} the order of the two options
 */
export function compareOptions(opt1, opt2) {
    return compareToIgnoreCase(opt1.getKey(), opt2.getKey());
}

/**
 * Creates a new builder.
 * @returns {Builder} a new builder
 */
export function builder() {
    return new Builder();
}

/**
 * The description of the option, or the empty string when it has none.
 * @param {Option} option the option
 * @returns {string} the description
 */
export function getDescription(option) {
    const desc = option.getDescription();
    return desc === null || desc === undefined ? '' : desc;
}

/**
 * Builds HelpFormatter instances.
 */
export class Builder {
    /**
     * Constructs a new builder.
     */
    constructor() {
        /** How a deprecated option's description is formatted. */
        this.deprecatedFormatFunction = Builder.DEFAULT_DEPRECATED_FORMAT;
        /** The writer the help is printed to. */
        this.printStream = createDefaultPrintWriter();
        /** Whether the version column is shown. */
        this.showSince = false;
    }

    /**
     * Creates the new instance.
     * @returns {HelpFormatter} the new instance
     */
    get() {
        return HelpFormatter.with(this.deprecatedFormatFunction, this.printStream, this.showSince);
    }

    /**
     * Sets the writer the help is printed to.
     * @param {PrintWriter} printWriter the writer
     * @returns {Builder} this instance
     */
    setPrintWriter(printWriter) {
        this.printStream = requireNonNull(printWriter, 'printWriter');
        return this;
    }

    /**
     * Sets how a deprecated option's description is formatted: the default
     * format, or none.
     * @param {boolean|Function} useDefaultFormat the default format, or null
     * @returns {Builder} this instance
     */
    setShowDeprecated(useDefaultFormat) {
        if (typeof useDefaultFormat === 'boolean') {
            return this.setShowDeprecatedFunction(useDefaultFormat ? Builder.DEFAULT_DEPRECATED_FORMAT : null);
        }
        return this.setShowDeprecatedFunction(useDefaultFormat);
    }

    /**
     * Sets how a deprecated option's description is formatted.
     * @param {?Function} deprecatedFormatFunction the format function
     * @returns {Builder} this instance
     */
    setShowDeprecatedFunction(deprecatedFormatFunction) {
        this.deprecatedFormatFunction = deprecatedFormatFunction;
        return this;
    }

    /**
     * Sets whether the version column is shown.
     * @param {boolean} showSince whether the version column is shown
     * @returns {Builder} this instance
     */
    setShowSince(showSince) {
        this.showSince = showSince;
        return this;
    }
}

/** The "deprecated" notice with the description of the option. */
Builder.DEFAULT_DEPRECATED_FORMAT = (o) => `[Deprecated] ${getDescription(o)}`;

/** The writers a new builder prints to: the system output. */
function createDefaultPrintWriter() {
    return new PrintWriter(new WriterToStream(systemOutStream));
}

/**
 * A writer that writes the text to a PrintStream, the way the stream writer of
 * java.io does.
 */
class WriterToStream {
    /**
     * @param {Object} stream the stream
     */
    constructor(stream) {
        this.stream = stream;
    }

    /**
     * Appends the text.
     * @param {string} text the text
     * @returns {WriterToStream} this writer
     */
    append(text) {
        this.stream.write(text);
        return this;
    }

    /**
     * Flushes the stream.
     */
    flush() {
    }
}

/**
 * The deprecated HelpFormatter: it prints the help with the widths and the
 * separators its public fields give.
 */
export class HelpFormatter {
    /**
     * Constructs a new formatter with the defaults.
     */
    constructor() {
        /** The width the help text wraps at. */
        this.defaultWidth = DEFAULT_WIDTH;
        /** The padding before the text. */
        this.defaultLeftPad = DEFAULT_LEFT_PAD;
        /** The padding before the description. */
        this.defaultDescPad = DEFAULT_DESC_PAD;
        /** The prefix of a usage line. */
        this.defaultSyntaxPrefix = DEFAULT_SYNTAX_PREFIX;
        /** The line separator. */
        this.defaultNewLine = lineSeparator;
        /** The prefix of a short option. */
        this.defaultOptPrefix = DEFAULT_OPT_PREFIX;
        /** The prefix of a long option. */
        this.defaultLongOptPrefix = DEFAULT_LONG_OPT_PREFIX;
        /** The name of an argument. */
        this.defaultArgName = DEFAULT_ARG_NAME;
        /** The comparator the options are sorted with. */
        this.optionComparator = compareOptions;
        /** How a deprecated option's description is formatted. */
        this.deprecatedFormatFunction = null;
        /** The writer the help is printed to. */
        this.printWriter = createDefaultPrintWriter();
        /** Whether the version column is shown. */
        this.showSince = false;
        /** The separator between the long option and its argument. */
        this.longOptSeparator = DEFAULT_LONG_OPT_SEPARATOR;
    }

    /**
     * Constructs a new formatter with the builder's settings.
     * @param {?Function} deprecatedFormatFunction the deprecation format
     * @param {PrintWriter} printWriter the writer the help is printed to
     * @param {boolean} showSince whether the version column is shown
     */
    static with(deprecatedFormatFunction, printWriter, showSince) {
        const hf = new HelpFormatter();
        hf.deprecatedFormatFunction = deprecatedFormatFunction;
        hf.printWriter = printWriter;
        hf.showSince = showSince;
        return hf;
    }

    /**
     * Appends the option to the buffer: the names and the argument, between
     * brackets when it is not required.
     * @param {JStringBuilder} buff the buffer
     * @param {Option} option the option
     * @param {boolean} required whether the option is required
     */
    appendOption(buff, option, required) {
        if (!required) {
            buff.append('[');
        }
        if (option.getOpt() !== null && option.getOpt() !== undefined) {
            buff.append(DEFAULT_OPT_PREFIX).append(option.getOpt());
        } else {
            buff.append(DEFAULT_LONG_OPT_PREFIX).append(option.getLongOpt());
        }
        // if the Option has a value and a non blank argname
        if (option.hasArg() && (option.getArgName() === null || option.getArgName() === undefined
            || option.getArgName().length !== 0)) {
            buff.append(option.getOpt() === null || option.getOpt() === undefined
                ? this.longOptSeparator : ' ');
            buff.append('<').append(option.getArgName() !== null && option.getArgName() !== undefined
                ? option.getArgName() : this.getArgName()).append('>');
        }
        // if the Option is not a required option
        if (!required) {
            buff.append(']');
        }
    }

    /**
     * Appends the options of a group to the buffer, separated by the group
     * separator, between brackets when the group is not required.
     * @param {JStringBuilder} buff the buffer
     * @param {OptionGroup} optionGroup the group
     */
    appendOptionGroup(buff, optionGroup) {
        if (!optionGroup.isRequired()) {
            buff.append('[');
        }
        const optList = [...optionGroup.getOptions()];
        if (this.getOptionComparator() !== null && this.getOptionComparator() !== undefined) {
            sortWith(optList, this.getOptionComparator());
        }
        // for each option in the OptionGroup
        for (let i = 0; i < optList.length; i++) {
            // whether the option is required or not is handled at group level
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
     * Appends the options with their descriptions, wrapped at the width.
     * @param {Object} sb the appendable
     * @param {number} width the width of the lines
     * @param {Options} options the options
     * @param {number} leftPad the padding before the text
     * @param {number} descPad the padding before the description
     * @returns {Object} the appendable
     */
    appendOptions(sb, width, options, leftPad, descPad) {
        const lpad = this.createPadding(leftPad);
        const dpad = this.createPadding(descPad);
        // first create list containing only <lpad>-a,--aaa where
        // -a is opt and --aaa is long opt; in parallel look for
        // the longest opt string this list will be then used to
        // sort options ascending
        let max = 0;
        const maxSince = this.showSince ? this.determineMaxSinceLength(options) + leftPad : 0;
        const prefixList = [];
        const optList = options.helpOptions();
        if (this.getOptionComparator() !== null && this.getOptionComparator() !== undefined) {
            sortWith(optList, this.getOptionComparator());
        }
        for (const option of optList) {
            const optBuf = new JStringBuilder();
            if (option.getOpt() === null || option.getOpt() === undefined) {
                optBuf.append(lpad).append('   ').append(this.getLongOptPrefix()).append(option.getLongOpt());
            } else {
                optBuf.append(lpad).append(this.getOptPrefix()).append(option.getOpt());
                if (option.hasLongOpt()) {
                    optBuf.append(',').append(this.getLongOptPrefix()).append(option.getLongOpt());
                }
            }
            if (option.hasArg()) {
                const argName = option.getArgName();
                if (argName !== null && argName !== undefined && argName.length === 0) {
                    // if the option has a blank argname
                    optBuf.append(' ');
                } else {
                    optBuf.append(option.hasLongOpt() ? this.longOptSeparator : ' ');
                    optBuf.append('<').append(argName !== null && argName !== undefined
                        ? option.getArgName() : this.getArgName()).append('>');
                }
            }

            prefixList.push(optBuf);
            max = Math.max(optBuf.length() + maxSince, max);
        }
        const nextLineTabStop = max + descPad;
        if (this.showSince) {
            const optHeader = new JStringBuilder(HEADER_OPTIONS)
                .append(this.createPadding(max - maxSince - HEADER_OPTIONS.length + leftPad))
                .append(HEADER_SINCE);
            optHeader.append(this.createPadding(max - optHeader.length())).append(lpad).append(HEADER_DESCRIPTION);
            this.appendWrappedText(sb, width, nextLineTabStop, optHeader.toString());
            sb.append(this.getNewLine());
        }

        let x = 0;
        for (let i = 0; i < optList.length; i++) {
            const option = optList[i];
            const optBuf = new JStringBuilder(prefixList[x++].toString());
            if (optBuf.length() < max) {
                optBuf.append(this.createPadding(max - maxSince - optBuf.length()));
                if (this.showSince) {
                    optBuf.append(lpad).append(option.getSince() === null || option.getSince() === undefined
                        ? DEFAULT_OPT_PREFIX : option.getSince());
                }
                optBuf.append(this.createPadding(max - optBuf.length()));
            }
            optBuf.append(dpad);

            if (this.deprecatedFormatFunction !== null && this.deprecatedFormatFunction !== undefined
                && option.isDeprecated()) {
                optBuf.append(requireNonNull(this.deprecatedFormatFunction(option)).trim());
            } else if (option.getDescription() !== null && option.getDescription() !== undefined) {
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
     * Appends the text wrapped at the width, the lines after the first padded
     * to the tab stop.
     * @param {Object} appendable the appendable
     * @param {number} width the width of the lines
     * @param {number} nextLineTabStop the tab stop of the following lines
     * @param {string} text the text
     * @returns {Object} the appendable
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
            // stops infinite loop happening
            nextLineTabStopPos = 1;
        }
        // all following lines must be padded with nextLineTabStop space characters
        const padding = this.createPadding(nextLineTabStopPos);
        while (true) {
            render = padding + render.substring(pos).trim();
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
     * The padding of the length.
     * @param {number} len the length
     * @returns {string} the padding
     */
    createPadding(len) {
        return repeat(len, ' ');
    }

    /**
     * The length of the longest version string of the options.
     * @param {Options} options the options
     * @returns {number} the length
     */
    determineMaxSinceLength(options) {
        const minLen = HEADER_SINCE.length;
        let len = minLen;
        for (const o of options.getOptions()) {
            len = Math.max(len, o.getSince() === null || o.getSince() === undefined
                ? minLen : o.getSince().length);
        }
        return len < minLen ? minLen : len;
    }

    /**
     * The position the text wraps at: a line feed or tab within the width,
     * the last whitespace before the width, or the width itself.
     * @param {?string} text the text
     * @param {number} width the width of the line
     * @param {number} startPos the position the search starts at
     * @returns {number} the position the text wraps at, or -1
     */
    findWrapPos(text, width, startPos) {
        // the line ends before the max wrap pos or a new line char found
        let pos = text.indexOf('\n', startPos);
        if (pos !== -1 && pos <= width) {
            return pos + 1;
        }
        pos = text.indexOf('\t', startPos);
        if (pos !== -1 && pos <= width) {
            return pos + 1;
        }
        if (startPos + width >= text.length) {
            return -1;
        }
        // look for the last whitespace character before startPos+width
        for (pos = startPos + width; pos >= startPos; --pos) {
            const c = text[pos];
            if (c === ' ' || c === '\n' || c === '\r') {
                break;
            }
        }
        // if we found it - just return
        if (pos > startPos) {
            return pos;
        }
        // if we didn't find one, simply chop at startPos+width
        pos = startPos + width;
        return pos === text.length ? -1 : pos;
    }

    /**
     * The name of an argument.
     * @returns {string} the argument name
     */
    getArgName() {
        return this.defaultArgName;
    }

    /**
     * The padding before the description.
     * @returns {number} the padding
     */
    getDescPadding() {
        return this.defaultDescPad;
    }

    /**
     * The padding before the text.
     * @returns {number} the padding
     */
    getLeftPadding() {
        return this.defaultLeftPad;
    }

    /**
     * The prefix of a long option.
     * @returns {string} the prefix
     */
    getLongOptPrefix() {
        return this.defaultLongOptPrefix;
    }

    /**
     * The separator between the long option and its argument.
     * @returns {string} the separator
     */
    getLongOptSeparator() {
        return this.longOptSeparator;
    }

    /**
     * The line separator.
     * @returns {string} the line separator
     */
    getNewLine() {
        return this.defaultNewLine;
    }

    /**
     * The comparator the options are sorted with.
     * @returns {?Function} the comparator
     */
    getOptionComparator() {
        return this.optionComparator;
    }

    /**
     * The prefix of a short option.
     * @returns {string} the prefix
     */
    getOptPrefix() {
        return this.defaultOptPrefix;
    }

    /**
     * The prefix of a usage line.
     * @returns {string} the prefix
     */
    getSyntaxPrefix() {
        return this.defaultSyntaxPrefix;
    }

    /**
     * The width the help text wraps at.
     * @returns {number} the width
     */
    getWidth() {
        return this.defaultWidth;
    }

    /**
     * Prints the help of the command line at the default width.
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {Options} options the options
     */
    printHelp(cmdLineSyntax, options) {
        this.printHelpWidth(this.getWidth(), cmdLineSyntax, null, options, null, false);
    }

    /**
     * Prints the help of the command line at the default width, with the usage
     * syntax when asked.
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {Options} options the options
     * @param {boolean} autoUsage whether the usage syntax is printed
     */
    printHelpWithUsage(cmdLineSyntax, options, autoUsage) {
        this.printHelpWidthUsage(this.getWidth(), cmdLineSyntax, null, options, null, autoUsage);
    }

    /**
     * Prints the help of the command line at the default width, with the
     * header and the footer.
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {?string} header the header
     * @param {Options} options the options
     * @param {?string} footer the footer
     */
    printHelpAll(cmdLineSyntax, header, options, footer) {
        this.printHelpAllUsage(cmdLineSyntax, header, options, footer, false);
    }

    /**
     * Prints the help of the command line at the default width, with the
     * header, the footer and the usage syntax when asked.
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {?string} header the header
     * @param {Options} options the options
     * @param {?string} footer the footer
     * @param {boolean} autoUsage whether the usage syntax is printed
     */
    printHelpAllUsage(cmdLineSyntax, header, options, footer, autoUsage) {
        this.printHelpWidthUsage(this.getWidth(), cmdLineSyntax, header, options, footer, autoUsage);
    }

    /**
     * Prints the help of the command line at the width.
     * @param {number} width the width of the lines
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {?string} header the header
     * @param {Options} options the options
     * @param {?string} footer the footer
     */
    printHelpWidth(width, cmdLineSyntax, header, options, footer) {
        this.printHelpWidthUsage(width, cmdLineSyntax, header, options, footer, false);
    }

    /**
     * Prints the help of the command line at the width, with the usage syntax
     * when asked.
     * @param {number} width the width of the lines
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {?string} header the header
     * @param {Options} options the options
     * @param {?string} footer the footer
     * @param {boolean} autoUsage whether the usage syntax is printed
     */
    printHelpWidthUsage(width, cmdLineSyntax, header, options, footer, autoUsage) {
        const pw = new PrintWriter(this.printWriter);
        this.printHelpPadsUsage(pw, width, cmdLineSyntax, header, options, this.getLeftPadding(),
            this.getDescPadding(), footer, autoUsage);
        pw.flush();
    }

    /**
     * Prints the help of the command line to the writer, at the width.
     * @param {PrintWriter} pw the writer
     * @param {number} width the width of the lines
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {?string} header the header
     * @param {Options} options the options
     * @param {number} leftPad the padding before the text
     * @param {number} descPad the padding before the description
     * @param {?string} footer the footer
     */
    printHelpPads(pw, width, cmdLineSyntax, header, options, leftPad, descPad, footer) {
        this.printHelpPadsUsage(pw, width, cmdLineSyntax, header, options, leftPad, descPad, footer, false);
    }

    /**
     * Prints the help of the command line to the writer, at the width, with
     * the usage syntax when asked.
     * @param {PrintWriter} pw the writer
     * @param {number} width the width of the lines
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {?string} header the header
     * @param {Options} options the options
     * @param {number} leftPad the padding before the text
     * @param {number} descPad the padding before the description
     * @param {?string} footer the footer
     * @param {boolean} autoUsage whether the usage syntax is printed
     * @throws {IllegalArgumentException} when the command line syntax is empty
     */
    printHelpPadsUsage(pw, width, cmdLineSyntax, header, options, leftPad, descPad, footer, autoUsage) {
        if (cmdLineSyntax === null || cmdLineSyntax === undefined || cmdLineSyntax.length === 0) {
            throw new IllegalArgumentException('cmdLineSyntax not provided');
        }
        if (autoUsage) {
            this.printUsageWithOptions(pw, width, cmdLineSyntax, options);
        } else {
            this.printUsage(pw, width, cmdLineSyntax);
        }
        if (header !== null && header !== undefined && header.length > 0) {
            this.printWrapped(pw, width, header);
        }
        this.printOptionsPads(pw, width, options, leftPad, descPad);
        if (footer !== null && footer !== undefined && footer.length > 0) {
            this.printWrapped(pw, width, footer);
        }
    }

    /**
     * Prints the options to the writer.
     * @param {PrintWriter} pw the writer
     * @param {number} width the width of the lines
     * @param {Options} options the options
     * @param {number} leftPad the padding before the text
     * @param {number} descPad the padding before the description
     */
    printOptionsPads(pw, width, options, leftPad, descPad) {
        try {
            pw.println(this.appendOptions(new JStringBuilder(), width, options, leftPad, descPad).toString());
        } catch (e) {
            if (!(e instanceof IOException)) {
                throw e;
            }
            // Cannot happen
            throw new UncheckedIOException(e);
        }
    }

    /**
     * Prints the usage line of the application.
     * @param {PrintWriter} pw the writer
     * @param {number} width the width of the lines
     * @param {string} cmdLineSyntax the syntax of the command line
     */
    printUsage(pw, width, cmdLineSyntax) {
        const argPos = cmdLineSyntax.indexOf(' ') + 1;
        this.printWrappedTab(pw, width, this.getSyntaxPrefix().length + argPos,
            this.getSyntaxPrefix() + cmdLineSyntax);
    }

    /**
     * Prints the usage line of the application with the options.
     * @param {PrintWriter} pw the writer
     * @param {number} width the width of the lines
     * @param {string} app the name of the application
     * @param {Options} options the options
     */
    printUsageWithOptions(pw, width, app, options) {
        // initialize the string buffer
        const buff = new JStringBuilder(this.getSyntaxPrefix()).append(app).append(' ');
        // create a list for processed option groups
        const processedGroups = [];
        const optList = [...options.getOptions()];
        if (this.getOptionComparator() !== null && this.getOptionComparator() !== undefined) {
            sortWith(optList, this.getOptionComparator());
        }
        // iterate over the options
        for (let i = 0; i < optList.length; i++) {
            // get the next Option
            const option = optList[i];
            // check if the option is part of an OptionGroup
            const group = options.getOptionGroup(option);
            // if the option is part of a group
            if (group !== null && group !== undefined) {
                // and if the group has not already been processed
                if (!processedGroups.some((g) => g === group)) {
                    // add the group to the processed list
                    processedGroups.push(group);
                    // add the usage clause
                    this.appendOptionGroup(buff, group);
                }
                // otherwise the option was displayed in the group
                // previously so ignore it.
            }
            // if the Option is not part of an OptionGroup
            else {
                this.appendOption(buff, option, option.isRequired());
            }
            if (i < optList.length - 1) {
                buff.append(' ');
            }
        }

        // call printWrapped
        this.printWrappedTab(pw, width, buff.toString().indexOf(' ') + 1, buff.toString());
    }

    /**
     * Prints the text wrapped at the width, with the tab stop of the following
     * lines.
     * @param {PrintWriter} pw the writer
     * @param {number} width the width of the lines
     * @param {number} nextLineTabStop the tab stop of the following lines
     * @param {string} text the text
     */
    printWrappedTab(pw, width, nextLineTabStop, text) {
        pw.println(this.renderWrappedTextBlock(new JStringBuilder(), width, nextLineTabStop, text).toString());
    }

    /**
     * Prints the text wrapped at the width.
     * @param {PrintWriter} pw the writer
     * @param {number} width the width of the lines
     * @param {string} text the text
     */
    printWrapped(pw, width, text) {
        this.printWrappedTab(pw, width, 0, text);
    }

    /**
     * Renders the options into the buffer.
     * @param {Object} sb the buffer
     * @param {number} width the width of the lines
     * @param {Options} options the options
     * @param {number} leftPad the padding before the text
     * @param {number} descPad the padding before the description
     * @returns {Object} the buffer
     */
    renderOptions(sb, width, options, leftPad, descPad) {
        try {
            return this.appendOptions(sb, width, options, leftPad, descPad);
        } catch (e) {
            if (!(e instanceof IOException)) {
                throw e;
            }
            // Cannot happen
            throw new UncheckedIOException(e);
        }
    }

    /**
     * Renders the text wrapped into the buffer.
     * @param {Object} sb the buffer
     * @param {number} width the width of the lines
     * @param {number} nextLineTabStop the tab stop of the following lines
     * @param {string} text the text
     * @returns {Object} the buffer
     */
    renderWrappedText(sb, width, nextLineTabStop, text) {
        try {
            return this.appendWrappedText(sb, width, nextLineTabStop, text);
        } catch (e) {
            if (!(e instanceof IOException)) {
                throw e;
            }
            // Cannot happen.
            throw new UncheckedIOException(e);
        }
    }

    /**
     * Renders the block of text wrapped, line by line.
     * @param {Object} appendable the appendable
     * @param {number} width the width of the lines
     * @param {number} nextLineTabStop the tab stop of the following lines
     * @param {string} text the text
     * @returns {Object} the appendable
     */
    renderWrappedTextBlock(appendable, width, nextLineTabStop, text) {
        try {
            let firstLine = true;
            for (const line of readLines(text)) {
                if (!firstLine) {
                    appendable.append(this.getNewLine());
                } else {
                    firstLine = false;
                }
                this.appendWrappedText(appendable, width, nextLineTabStop, line);
            }
        } catch (e) {
            if (!(e instanceof IOException)) {
                throw e;
            }
            // cannot happen
        }
        return appendable;
    }

    /**
     * The text without its trailing whitespace.
     * @param {?string} s the text
     * @returns {?string} the text without the trailing whitespace
     */
    rtrim(s) {
        if (s === null || s === undefined || s.length === 0) {
            return s;
        }
        let pos = s.length;
        while (pos > 0 && isWhitespace(s[pos - 1])) {
            --pos;
        }
        return s.substring(0, pos);
    }

    /**
     * Sets the name of an argument.
     * @param {string} name the argument name
     */
    setArgName(name) {
        this.defaultArgName = name;
    }

    /**
     * Sets the padding before the description.
     * @param {number} padding the padding
     */
    setDescPadding(padding) {
        this.defaultDescPad = padding;
    }

    /**
     * Sets the padding before the text.
     * @param {number} padding the padding
     */
    setLeftPadding(padding) {
        this.defaultLeftPad = padding;
    }

    /**
     * Sets the prefix of a long option.
     * @param {string} prefix the prefix
     */
    setLongOptPrefix(prefix) {
        this.defaultLongOptPrefix = prefix;
    }

    /**
     * Sets the separator between the long option and its argument.
     * @param {string} longOptSeparator the separator
     */
    setLongOptSeparator(longOptSeparator) {
        this.longOptSeparator = longOptSeparator;
    }

    /**
     * Sets the line separator.
     * @param {string} newline the line separator
     */
    setNewLine(newline) {
        this.defaultNewLine = newline;
    }

    /**
     * Sets the comparator the options are sorted with.
     * @param {?Function} comparator the comparator
     */
    setOptionComparator(comparator) {
        this.optionComparator = comparator;
    }

    /**
     * Sets the prefix of a short option.
     * @param {string} prefix the prefix
     */
    setOptPrefix(prefix) {
        this.defaultOptPrefix = prefix;
    }

    /**
     * Sets the prefix of a usage line.
     * @param {string} prefix the prefix
     */
    setSyntaxPrefix(prefix) {
        this.defaultSyntaxPrefix = prefix;
    }

    /**
     * Sets the width the help text wraps at.
     * @param {number} width the width
     */
    setWidth(width) {
        this.defaultWidth = width;
    }
}

/**
 * Throws a NullPointerException when the value is null, the way
 * Objects.requireNonNull does.
 */
function requireNonNull(v, message) {
    if (v === null || v === undefined) {
        throw new NullPointerException(message);
    }
    return v;
}

/**
 * Sorts the list with the comparator, the way Collections.sort does: stably.
 * A null comparator asks for the natural ordering, which Option does not
 * have.
 */
function sortWith(list, comparator) {
    list.sort(comparator);
}

/**
 * The order of the options when no comparator sorts them.
 * @param {Option} opt1 the first option
 * @param {Option} opt2 the second option
 * @returns {number} the order of the two options
 */
export const NATURAL_ORDER = (opt1, opt2) => {
    // Option is not Comparable: List.sort(null) fails when it compares two
    throw new ClassCastException(`class ${opt1.constructor.name} cannot be cast to class java.lang.Comparable`);
};

// The public static constant of the class.
HelpFormatter.DEFAULT_LONG_OPT_SEPARATOR = DEFAULT_LONG_OPT_SEPARATOR;

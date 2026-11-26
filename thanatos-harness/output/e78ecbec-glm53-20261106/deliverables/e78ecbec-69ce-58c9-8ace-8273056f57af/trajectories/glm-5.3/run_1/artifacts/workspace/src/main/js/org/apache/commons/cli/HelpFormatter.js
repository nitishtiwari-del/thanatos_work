/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.  The ASF licenses this file to You under the
  Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The deprecated help formatter, which writes the help of a command line the way the library always did: a usage
 * line, the options in a column each, wrapped to the width it holds.
 */

import { CR, LF, SP, TAB } from './Util.js';
import { IllegalArgumentException } from '../../../../internal/java/exceptions.js';
import { DEFAULT_OPT_PREFIX, DEFAULT_LONG_OPT_PREFIX, DEFAULT_ARG_NAME } from './help/OptionFormatter.js';
import { DEFAULT_OPTION_GROUP_SEPARATOR } from './help/AbstractHelpFormatter.js';
import { Option } from './Option.js';

/** The header of the column of the option names. */
const HEADER_OPTIONS = 'Options';
/** The header of the column of the versions the options are deprecated since. */
const HEADER_SINCE = 'Since';
/** The header of the column of the descriptions. */
const HEADER_DESCRIPTION = 'Description';

/** The width the help output takes by default. */
export const DEFAULT_WIDTH = 74;
/** The padding of the left of the help output by default. */
export const DEFAULT_LEFT_PAD = 1;
/** The padding before the description by default. */
export const DEFAULT_DESC_PAD = 3;
/** The prefix of the usage line by default. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';
/** The separator of the short and the long name of an option by default. */
export const DEFAULT_LONG_OPT_SEPARATOR = ' ';

/** The format of the description of a deprecated option the builder writes by default. */
function defaultDeprecatedFormat(option) {
  return `[Deprecated] ${getDescription(option)}`;
}

/** The writer the system output writes to, replaced by the front end with the request's buffer. */
let systemOutput = text => process.stdout.write(text);

/**
 * Collects the text the system output writes, in the writer the front end sets for a request.
 *
 * @param {function(string)} writer the writer that takes text
 */
export function setSystemOutput(writer) {
  systemOutput = writer;
}

/**
 * Answers a print writer over the system output.
 *
 * @returns {Object} the print writer, with {@code print} and {@code println} methods
 */
function createDefaultPrintWriter() {
  let buffer = '';
  return {
    print(text) {
      buffer += `${text}`;
    },
    println(text) {
      buffer += text === undefined || text === null ? '\n' : `${text}\n`;
    },
    flush() {
      systemOutput(buffer);
      buffer = '';
    },
    toString() {
      return buffer;
    },
  };
}

/**
 * Builds the deprecated help formatter.
 */
export class Builder {
  #deprecatedFormatFunction = defaultDeprecatedFormat;
  #printWriter = createDefaultPrintWriter();
  #showSince = false;

  /**
   * Creates the formatter.
   *
   * @returns {HelpFormatter} a new formatter
   */
  get() {
    return HelpFormatter.fromBuilder(this.#deprecatedFormatFunction, this.#printWriter, this.#showSince);
  }

  /**
   * Sets the print writer the help is written to.
   *
   * @param {Object} printWriter the print writer
   * @returns {Builder} this builder
   */
  setPrintWriter(printWriter) {
    this.#printWriter = printWriter;
    return this;
  }

  /**
   * Sets whether the description of a deprecated option is written with the deprecation marked.
   *
   * @param {boolean} useDefaultFormat whether the default format is written
   * @returns {Builder} this builder
   */
  setShowDeprecatedWithBoolean(useDefaultFormat) {
    return this.setShowDeprecated(useDefaultFormat ? defaultDeprecatedFormat : null);
  }

  /**
   * Sets the format of the description of a deprecated option.
   *
   * @param {function(Option): string|null} deprecatedFormatFunction the format function
   * @returns {Builder} this builder
   */
  setShowDeprecated(deprecatedFormatFunction) {
    this.#deprecatedFormatFunction = deprecatedFormatFunction;
    return this;
  }

  /**
   * Sets whether the version an option is deprecated since is written.
   *
   * @param {boolean} showSince whether the version is written
   * @returns {Builder} this builder
   */
  setShowSince(showSince) {
    this.#showSince = showSince;
    return this;
  }
}

/**
 * The deprecated help formatter.
 */
export class HelpFormatter {
  #deprecatedFormatFunction;
  #printWriter;
  #showSince;
  longOptSeparator = DEFAULT_LONG_OPT_SEPARATOR;
  defaultWidth = DEFAULT_WIDTH;
  defaultLeftPad = DEFAULT_LEFT_PAD;
  defaultDescPad = DEFAULT_DESC_PAD;
  defaultSyntaxPrefix = DEFAULT_SYNTAX_PREFIX;
  defaultNewLine = '\n';
  defaultOptPrefix = DEFAULT_OPT_PREFIX;
  defaultLongOptPrefix = DEFAULT_LONG_OPT_PREFIX;
  defaultArgName = DEFAULT_ARG_NAME;
  optionComparator = defaultOptionComparator;

  /**
   * Constructs the deprecated help formatter.
   */
  constructor() {
    this.#deprecatedFormatFunction = null;
    this.#printWriter = createDefaultPrintWriter();
    this.#showSince = false;
  }

  /**
   * Answers a builder of the deprecated help formatter.
   *
   * @returns {Builder} a new builder
   */
  static builder() {
    return new Builder();
  }

  /**
   * Constructs the formatter with the values the builder holds.
   *
   * @param {function(Option): string|null} deprecatedFormatFunction the format of a deprecated description
   * @param {Object} printWriter the writer the help is written to
   * @param {boolean} showSince whether the version an option is deprecated since is written
   * @returns {HelpFormatter} the formatter
   */
  static fromBuilder(deprecatedFormatFunction, printWriter, showSince) {
    const formatter = new HelpFormatter();
    formatter.#deprecatedFormatFunction = deprecatedFormatFunction;
    formatter.#printWriter = printWriter;
    formatter.#showSince = showSince;
    return formatter;
  }

  /**
   * Answers the description of an option, or an empty string when it has none.
   *
   * @param {Option} option the option
   * @returns {string} the description
   */
  static getDescription(option) {
    return getDescription(option);
  }

  /**
   * Appends an option to the buffer of the usage line.
   *
   * @param {Array<string>} buff the buffer
   * @param {Option} option the option
   * @param {boolean} required whether the option is written as required
   */
  #appendOption(buff, option, required) {
    if (!required) {
      buff.push('[');
    }
    if (option.getOpt() !== null) {
      buff.push(DEFAULT_OPT_PREFIX, option.getOpt());
    } else {
      buff.push(DEFAULT_LONG_OPT_PREFIX, option.getLongOpt());
    }
    if (option.hasArg() && (option.getArgName() === null || option.getArgName().length !== 0)) {
      buff.push(option.getOpt() === null ? this.longOptSeparator : ' ');
      buff.push('<', option.getArgName() !== null ? option.getArgName() : this.getArgName(), '>');
    }
    if (!required) {
      buff.push(']');
    }
  }

  /**
   * Appends the options of a group to the buffer of the usage line.
   *
   * @param {Array<string>} buff the buffer
   * @param {OptionGroup} optionGroup the group
   */
  #appendOptionGroup(buff, optionGroup) {
    if (!optionGroup.isRequired()) {
      buff.push('[');
    }
    const optList = [...optionGroup.getOptions()];
    if (this.getOptionComparator() !== null) {
      optList.sort(this.getOptionComparator());
    }
    for (let i = 0; i < optList.length; i++) {
      this.#appendOption(buff, optList[i], true);
      if (i < optList.length - 1) {
        buff.push(DEFAULT_OPTION_GROUP_SEPARATOR);
      }
    }
    if (!optionGroup.isRequired()) {
      buff.push(']');
    }
  }

  /**
   * Appends the options of a set of options to an appendable, wrapped to the width.
   *
   * @param {Object} appendable the appendable, with an {@code append} method
   * @param {number} width the width the help output takes
   * @param {Options} options the options
   * @param {number} leftPad the padding of the left of the help output
   * @param {number} descPad the padding before the description
   * @returns {Object} the appendable
   */
  appendOptions(appendable, width, options, leftPad, descPad) {
    const lpad = this.createPadding(leftPad);
    const dpad = this.createPadding(descPad);
    let max = 0;
    const maxSince = this.#showSince ? this.#determineMaxSinceLength(options) + leftPad : 0;
    const prefixList = [];
    const optList = options.helpOptions();
    if (this.getOptionComparator() !== null) {
      optList.sort(this.getOptionComparator());
    }
    for (const option of optList) {
      const optBuf = [];
      if (option.getOpt() === null) {
        optBuf.push(lpad, '   ', this.getLongOptPrefix(), option.getLongOpt());
      } else {
        optBuf.push(lpad, this.getOptPrefix(), option.getOpt());
        if (option.hasLongOpt()) {
          optBuf.push(',', this.getLongOptPrefix(), option.getLongOpt());
        }
      }
      if (option.hasArg()) {
        const argName = option.getArgName();
        if (argName !== null && argName.length === 0) {
          optBuf.push(' ');
        } else {
          optBuf.push(option.hasLongOpt() ? this.longOptSeparator : ' ');
          optBuf.push('<', argName !== null ? option.getArgName() : this.getArgName(), '>');
        }
      }
      prefixList.push(optBuf.join(''));
      max = Math.max(optBuf.join('').length + maxSince, max);
    }
    const nextLineTabStop = max + descPad;
    if (this.#showSince) {
      const optHeader = [HEADER_OPTIONS,
        this.createPadding(max - maxSince - HEADER_OPTIONS.length + leftPad), HEADER_SINCE];
      let header = optHeader.join('');
      optHeader.push(this.createPadding(max - header.length), lpad, HEADER_DESCRIPTION);
      header = optHeader.join('');
      this.appendWrappedText(appendable, width, nextLineTabStop, header);
      appendable.append(this.getNewLine());
    }
    let x = 0;
    for (let i = 0; i < optList.length; i++) {
      const option = optList[i];
      const optBuf = [prefixList[x++]];
      if (optBuf[0].length < max) {
        optBuf.push(this.createPadding(max - maxSince - optBuf[0].length));
        if (this.#showSince) {
          optBuf.push(lpad, option.getSince() === null ? DEFAULT_OPT_PREFIX : option.getSince());
        }
        optBuf.push(this.createPadding(max - optBuf.join('').length));
      }
      optBuf.push(dpad);
      if (this.#deprecatedFormatFunction !== null && option.isDeprecated()) {
        optBuf.push(this.#deprecatedFormatFunction(option).trim());
      } else if (option.getDescription() !== null) {
        optBuf.push(option.getDescription());
      }
      this.appendWrappedText(appendable, width, nextLineTabStop, optBuf.join(''));
      if (i < optList.length - 1) {
        appendable.append(this.getNewLine());
      }
    }
    return appendable;
  }

  /**
   * Appends text to an appendable, wrapped to the width, with the tab stop of the lines after the first.
   *
   * @param {Object} appendable the appendable, with an {@code append} method
   * @param {number} width the width the help output takes
   * @param {number} nextLineTabStop the tab stop of the lines after the first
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
      nextLineTabStopPos = 1;
    }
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
   * Answers a string of the length the count names, of spaces.
   *
   * @param {number} len the number of spaces
   * @returns {string} the string
   */
  createPadding(len) {
    return ' '.repeat(len);
  }

  /**
   * Answers the length of the longest version an option is deprecated since.
   *
   * @param {Options} options the options
   * @returns {number} the length
   */
  #determineMaxSinceLength(options) {
    const minLen = HEADER_SINCE.length;
    let len = minLen;
    for (const option of options.getOptions()) {
      len = Math.max(len, option.getSince() === null ? minLen : option.getSince().length);
    }
    return len < minLen ? minLen : len;
  }

  /**
   * Answers the position the text wraps at within the width, from the position given.
   *
   * @param {string} text the text
   * @param {number} width the width the help output takes
   * @param {number} startPos the position the search begins at
   * @returns {number} the position, or -1 when the text does not wrap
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
   * Answers the name an argument takes by default.
   *
   * @returns {string} the name
   */
  getArgName() {
    return this.defaultArgName;
  }

  /**
   * Answers the padding before the description.
   *
   * @returns {number} the padding
   */
  getDescPadding() {
    return this.defaultDescPad;
  }

  /**
   * Answers the padding of the left of the help output.
   *
   * @returns {number} the padding
   */
  getLeftPadding() {
    return this.defaultLeftPad;
  }

  /**
   * Answers the prefix of the long name of an option.
   *
   * @returns {string} the prefix
   */
  getLongOptPrefix() {
    return this.defaultLongOptPrefix;
  }

  /**
   * Answers the separator of the short and the long name of an option.
   *
   * @returns {string} the separator
   */
  getLongOptSeparator() {
    return this.longOptSeparator;
  }

  /**
   * Answers the line separator the help output writes.
   *
   * @returns {string} the line separator
   */
  getNewLine() {
    return this.defaultNewLine;
  }

  /**
   * Answers the comparator the options are sorted with.
   *
   * @returns {function(Option, Option): number|null} the comparator
   */
  getOptionComparator() {
    return this.optionComparator;
  }

  /**
   * Answers the prefix of the short name of an option.
   *
   * @returns {string} the prefix
   */
  getOptPrefix() {
    return this.defaultOptPrefix;
  }

  /**
   * Answers the prefix of the usage line.
   *
   * @returns {string} the prefix
   */
  getSyntaxPrefix() {
    return this.defaultSyntaxPrefix;
  }

  /**
   * Answers the width the help output takes.
   *
   * @returns {number} the width
   */
  getWidth() {
    return this.defaultWidth;
  }

  /**
   * Writes the help of a command line, with a header and a footer, with the width and the padding the formatter
   * holds.
   *
   * @param {number} width the width the help output takes
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Options} options the options
   * @param {string|null} footer the footer
   */
  printHelpWithWidth(width, cmdLineSyntax, header, options, footer) {
    this.printHelpWithWidthAndAutoUsage(width, cmdLineSyntax, header, options, footer, false);
  }

  /**
   * Writes the help of a command line, with a header and a footer, with the width and the options of the usage line
   * the call names.
   *
   * @param {number} width the width the help output takes
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Options} options the options
   * @param {string|null} footer the footer
   * @param {boolean} autoUsage whether the usage line holds the options
   */
  printHelpWithWidthAndAutoUsage(width, cmdLineSyntax, header, options, footer, autoUsage) {
    const pw = this.#printWriter;
    this.printHelpToWriterWithAutoUsage(pw, width, cmdLineSyntax, header, options, this.getLeftPadding(),
      this.getDescPadding(), footer, autoUsage);
    pw.flush();
  }

  /**
   * Writes the help of a command line, with a header and a footer, with the width the formatter holds.
   *
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {Options} options the options
   */
  printHelp(cmdLineSyntax, options) {
    this.printHelpWithWidth(this.getWidth(), cmdLineSyntax, null, options, null);
  }

  /**
   * Writes the help of a command line, with the options of the usage line, with the width the formatter holds.
   *
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {Options} options the options
   * @param {boolean} autoUsage whether the usage line holds the options
   */
  printHelpWithAutoUsage(cmdLineSyntax, options, autoUsage) {
    this.printHelpWithWidthAndAutoUsage(this.getWidth(), cmdLineSyntax, null, options, null, autoUsage);
  }

  /**
   * Writes the help of a command line, with a header and a footer, with the width the formatter holds.
   *
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Options} options the options
   * @param {string|null} footer the footer
   */
  printHelpWithHeader(cmdLineSyntax, header, options, footer) {
    this.printHelpWithHeaderAndAutoUsage(cmdLineSyntax, header, options, footer, false);
  }

  /**
   * Writes the help of a command line, with a header and a footer and the options of the usage line, with the
   * width the formatter holds.
   *
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Options} options the options
   * @param {string|null} footer the footer
   * @param {boolean} autoUsage whether the usage line holds the options
   */
  printHelpWithHeaderAndAutoUsage(cmdLineSyntax, header, options, footer, autoUsage) {
    this.printHelpWithWidthAndAutoUsage(this.getWidth(), cmdLineSyntax, header, options, footer, autoUsage);
  }

  /**
   * Writes the help of a command line, with a header and a footer, with the width the formatter holds.
   *
   * @param {number} width the width the help output takes
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Options} options the options
   * @param {string|null} footer the footer
   * @param {boolean} autoUsage whether the usage line holds the options
   */

  /**
   * Writes the help of a command line to a print writer, with the padding of the description.
   *
   * @param {Object} pw the print writer
   * @param {number} width the width the help output takes
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Options} options the options
   * @param {number} leftPad the padding of the left of the help output
   * @param {number} descPad the padding before the description
   * @param {string|null} footer the footer
   */
  printHelpToWriter(pw, width, cmdLineSyntax, header, options, leftPad, descPad, footer) {
    this.printHelpToWriterWithAutoUsage(pw, width, cmdLineSyntax, header, options, leftPad, descPad, footer, false);
  }

  /**
   * Writes the help of a command line to a print writer.
   *
   * @param {Object} pw the print writer
   * @param {number} width the width the help output takes
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Options} options the options
   * @param {number} leftPad the padding of the left of the help output
   * @param {number} descPad the padding before the description
   * @param {string|null} footer the footer
   * @param {boolean} autoUsage whether the usage line holds the options
   */
  printHelpToWriterWithAutoUsage(pw, width, cmdLineSyntax, header, options, leftPad, descPad, footer, autoUsage) {
    if (isEmpty(cmdLineSyntax)) {
      throw new IllegalArgumentException('cmdLineSyntax not provided');
    }
    if (autoUsage) {
      this.printUsageWithOptions(pw, width, cmdLineSyntax, options);
    } else {
      this.printUsage(pw, width, cmdLineSyntax);
    }
    if (header !== null && header.length !== 0) {
      this.printWrappedToWriter(pw, width, header);
    }
    this.printOptions(pw, width, options, leftPad, descPad);
    if (footer !== null && footer.length !== 0) {
      this.printWrappedToWriter(pw, width, footer);
    }
  }

  /**
   * Writes the options to a print writer.
   *
   * @param {Object} pw the print writer
   * @param {number} width the width the help output takes
   * @param {Options} options the options
   * @param {number} leftPad the padding of the left of the help output
   * @param {number} descPad the padding before the description
   */
  printOptions(pw, width, options, leftPad, descPad) {
    const sb = stringAppendable();
    this.appendOptions(sb, width, options, leftPad, descPad);
    pw.println(sb.text());
  }

  /**
   * Writes the usage line of a command line to a print writer.
   *
   * @param {Object} pw the print writer
   * @param {number} width the width the help output takes
   * @param {string} cmdLineSyntax the syntax of the command line
   */
  printUsage(pw, width, cmdLineSyntax) {
    const argPos = cmdLineSyntax.indexOf(' ') + 1;
    this.printWrappedWithTabStop(pw, width, this.getSyntaxPrefix().length + argPos,
      this.getSyntaxPrefix() + cmdLineSyntax);
  }

  /**
   * Writes the usage line of a command line, with the options, to a print writer.
   *
   * @param {Object} pw the print writer
   * @param {number} width the width the help output takes
   * @param {string} app the syntax of the command line
   * @param {Options} options the options
   */
  printUsageWithOptions(pw, width, app, options) {
    const buff = [this.getSyntaxPrefix(), app, ' '];
    const processedGroups = [];
    const optList = [...options.getOptions()];
    if (this.getOptionComparator() !== null) {
      optList.sort(this.getOptionComparator());
    }
    for (let i = 0; i < optList.length; i++) {
      const option = optList[i];
      const group = options.getOptionGroup(option);
      if (group !== null) {
        if (!processedGroups.includes(group)) {
          processedGroups.push(group);
          this.#appendOptionGroup(buff, group);
        }
      } else {
        this.#appendOption(buff, option, option.isRequired());
      }
      if (i < optList.length - 1) {
        buff.push(' ');
      }
    }
    const text = buff.join('');
    this.printWrappedWithTabStop(pw, width, text.indexOf(' ') + 1, text);
  }

  /**
   * Writes text to a print writer, wrapped to the width, with the tab stop of the lines after the first.
   *
   * @param {Object} pw the print writer
   * @param {number} width the width the help output takes
   * @param {number} nextLineTabStop the tab stop of the lines after the first
   * @param {string} text the text
   */
  printWrappedWithTabStop(pw, width, nextLineTabStop, text) {
    pw.println(this.renderWrappedTextBlock(stringAppendable(), width, nextLineTabStop, text).text());
  }

  /**
   * Writes text to a print writer, wrapped to the width.
   *
   * @param {Object} pw the print writer
   * @param {number} width the width the help output takes
   * @param {string} text the text
   */
  printWrappedToWriter(pw, width, text) {
    this.printWrappedWithTabStop(pw, width, 0, text);
  }

  /**
   * Renders the options of a set of options into a string buffer.
   *
   * @param {Object} sb the string buffer
   * @param {number} width the width the help output takes
   * @param {Options} options the options
   * @param {number} leftPad the padding of the left of the help output
   * @param {number} descPad the padding before the description
   * @returns {Object} the string buffer
   */
  renderOptions(sb, width, options, leftPad, descPad) {
    return this.appendOptions(sb, width, options, leftPad, descPad);
  }

  /**
   * Renders text into a string buffer, wrapped to the width, with the tab stop of the lines after the first.
   *
   * @param {Object} sb the string buffer
   * @param {number} width the width the help output takes
   * @param {number} nextLineTabStop the tab stop of the lines after the first
   * @param {string} text the text
   * @returns {Object} the string buffer
   */
  renderWrappedText(sb, width, nextLineTabStop, text) {
    return this.appendWrappedText(sb, width, nextLineTabStop, text);
  }

  /**
   * Renders the block of text a print writer writes, each of its lines wrapped to the width.
   *
   * @param {Object} appendable the appendable
   * @param {number} width the width the help output takes
   * @param {number} nextLineTabStop the tab stop of the lines after the first
   * @param {string} text the text
   * @returns {Object} the appendable
   */
  renderWrappedTextBlock(appendable, width, nextLineTabStop, text) {
    const lines = text.split(/\r\n|\n|\r/);
    let firstLine = true;
    for (const line of lines) {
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
   * Answers a string with the whitespace of the end removed.
   *
   * @param {string} s the string
   * @returns {string} the string without the trailing whitespace
   */
  rtrim(s) {
    if (isEmpty(s)) {
      return s;
    }
    let pos = s.length;
    while (pos > 0 && isWhitespaceChar(s.charAt(pos - 1))) {
      --pos;
    }
    return s.substring(0, pos);
  }

  /**
   * Sets the name an argument takes by default.
   *
   * @param {string} name the name
   */
  setArgName(name) {
    this.defaultArgName = name;
  }

  /**
   * Sets the padding before the description.
   *
   * @param {number} padding the padding
   */
  setDescPadding(padding) {
    this.defaultDescPad = padding;
  }

  /**
   * Sets the padding of the left of the help output.
   *
   * @param {number} padding the padding
   */
  setLeftPadding(padding) {
    this.defaultLeftPad = padding;
  }

  /**
   * Sets the prefix of the long name of an option.
   *
   * @param {string} prefix the prefix
   */
  setLongOptPrefix(prefix) {
    this.defaultLongOptPrefix = prefix;
  }

  /**
   * Sets the separator of the short and the long name of an option.
   *
   * @param {string} longOptSeparator the separator
   */
  setLongOptSeparator(longOptSeparator) {
    this.longOptSeparator = longOptSeparator;
  }

  /**
   * Sets the line separator the help output writes.
   *
   * @param {string} newline the line separator
   */
  setNewLine(newline) {
    this.defaultNewLine = newline;
  }

  /**
   * Sets the comparator the options are sorted with.
   *
   * @param {function(Option, Option): number|null} comparator the comparator
   */
  setOptionComparator(comparator) {
    this.optionComparator = comparator;
  }

  /**
   * Sets the prefix of the short name of an option.
   *
   * @param {string} prefix the prefix
   */
  setOptPrefix(prefix) {
    this.defaultOptPrefix = prefix;
  }

  /**
   * Sets the prefix of the usage line.
   *
   * @param {string} prefix the prefix
   */
  setSyntaxPrefix(prefix) {
    this.defaultSyntaxPrefix = prefix;
  }

  /**
   * Sets the width the help output takes.
   *
   * @param {number} width the width
   */
  setWidth(width) {
    this.defaultWidth = width;
  }

}

/**
 * The comparator the options are sorted with by default, by their keys, whatever the case of their letters is.
 */
function defaultOptionComparator(opt1, opt2) {
  const a = opt1.getKey().toLowerCase();
  const b = opt2.getKey().toLowerCase();
  return a < b ? -1 : a > b ? 1 : 0;
}

/**
 * Answers the description of an option, or an empty string when it has none.
 *
 * @param {Option} option the option
 * @returns {string} the description
 */
function getDescription(option) {
  const desc = option.getDescription();
  return desc === null ? '' : desc;
}

export { getDescription };

/**
 * Tests whether a string is {@code null} or empty.
 *
 * @param {string|null} str the string
 * @returns {boolean} whether the string is empty
 */
function isEmpty(str) {
  return str === null || str === undefined || str.length === 0;
}

/**
 * Tests whether a character is whitespace, as the runtime's {@code Character.isWhitespace} does.
 *
 * @param {string} c the character
 * @returns {boolean} whether the character is whitespace
 */
function isWhitespaceChar(c) {
  const code = c.codePointAt(0);
  if (code === 0xa0 || code === 0x2007 || code === 0x202f) {
    return false;
  }
  return code === 0x20 || code === 0x85 || code === 0x1680 || code === 0x2028 || code === 0x2029
    || code === 0x205f || code === 0x3000 || code >= 0x09 && code <= 0x0d
    || code >= 0x1c && code <= 0x1f || code >= 0x2000 && code <= 0x200a;
}

/**
 * Answers an appendable that collects the text appended to it.
 *
 * @returns {Object} the appendable
 */
function stringAppendable() {
  let text = '';
  return {
    append(value) {
      text += `${value}`;
      return this;
    },
    text() {
      return text;
    },
    toString() {
      return text;
    },
  };
}

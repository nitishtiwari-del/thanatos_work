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
 * Apache Commons CLI: a library for defining command line options, parsing
 * the arguments with four parsers, converting option values and printing
 * help. The entry point of the package: every class of the library, the way
 * the Java package exports its types.
 */

export { AlreadySelectedException, AmbiguousOptionException, MissingArgumentException,
    MissingOptionException, ParseException, UnrecognizedOptionException } from './cli/parse-exception.js';
export { BasicParser } from './cli/basic-parser.js';
export { APOS, CR, EQUAL, LF, SP, TAB } from './cli/char.js';
export { CommandLine, builder as commandLineBuilder } from './cli/command-line.js';
export * as Converter from './cli/converter.js';
export { DefaultParser, NonOptionAction, builder as defaultParserBuilder } from './cli/default-parser.js';
export { DeprecatedAttributes, builder as deprecatedAttributesBuilder } from './cli/deprecated-attributes.js';
export { GnuParser } from './cli/gnu-parser.js';
export { HelpFormatter, DEFAULT_LONG_OPT_SEPARATOR, DEFAULT_WIDTH, DEFAULT_LEFT_PAD, DEFAULT_DESC_PAD,
    DEFAULT_ARG_NAME, compareOptions as compareOptionsByOption,
    builder as deprecatedHelpFormatterBuilder,
    getDescription as getHelpDescription } from './cli/help-formatter.js';
export { Option, UNINITIALIZED, UNLIMITED_VALUES } from './cli/option.js';
export { OptionBuilder } from './cli/option-builder.js';
export { OptionGroup } from './cli/option-group.js';
export { validate, ADDITIONAL_OPTION_CHARS, ADDITIONAL_LONG_CHARS } from './cli/option-validator.js';
export { Options } from './cli/options.js';
export { Parser } from './cli/parser.js';
export { parsePattern, getValueType, getValueClass, isValueCode, STRING_VALUE, OBJECT_VALUE,
    NUMBER_VALUE, DATE_VALUE, CLASS_VALUE, EXISTING_FILE_VALUE, FILE_VALUE, FILES_VALUE,
    URL_VALUE } from './cli/pattern-option-builder.js';
export { PosixParser } from './cli/posix-parser.js';
export { TypeHandler, createClass, createDate, createFile, createFiles, createNumber, createObject,
    createURL, createValue, createValueAsObject, openFile, createDefaultMap, getDefault } from './cli/type-handler.js';
export { EMPTY_STRING_ARRAY, equalsIgnoreCase, isEmptyArray, isEmpty, stripLeadingAndTrailingQuotes,
    stripLeadingHyphens } from './cli/util.js';
export { AbstractHelpFormatter, DEFAULT_COMPARATOR, DEFAULT_SYNTAX_PREFIX,
    DEFAULT_OPTION_GROUP_SEPARATOR } from './help/abstract-help-formatter.js';
export { FilterHelpAppendable } from './help/filter-help-appendable.js';
export { HelpAppendable, appendFormat, appendParagraphFormat } from './help/help-appendable.js';
export { HelpFormatter as NewHelpFormatter, builder as helpFormatterBuilder } from './help/help-formatter.js';
export { OptionFormatter, SIMPLE_DEPRECATED_FORMAT, COMPLEX_DEPRECATED_FORMAT, NO_DEPRECATED_FORMAT,
    builder as optionFormatterBuilder, from as optionFormatterFrom } from './help/option-formatter.js';
export { from as tableDefinition } from './help/table-definition.js';
export { TextHelpAppendable, DEFAULT_WIDTH as HELP_DEFAULT_WIDTH, DEFAULT_LEFT_PAD as HELP_DEFAULT_LEFT_PAD,
    DEFAULT_INDENT as HELP_DEFAULT_INDENT, DEFAULT_LIST_INDENT as HELP_DEFAULT_LIST_INDENT,
    indexOfWrap } from './help/text-help-appendable.js';
export { TextStyle, Alignment, UNSET_MAX_WIDTH, builder as textStyleBuilder } from './help/text-style.js';
export { Properties } from './java/hashtable.js';
export { CLASS_CHAR_SEQUENCE } from './java/classes.js';
export { PrintWriter, StringBuffer, StringWriter } from './java/io.js';
export { CLASS_BOOLEAN, CLASS_BYTE, CLASS_CHARACTER, CLASS_CLASS, CLASS_DATE, CLASS_DOUBLE, CLASS_FILE,
    CLASS_FILE_INPUT_STREAM, CLASS_FLOAT, CLASS_INTEGER, CLASS_LONG, CLASS_NUMBER, CLASS_OBJECT,
    CLASS_PATH, CLASS_SHORT, CLASS_STRING, CLASS_STRING_BUILDER, CLASS_URL } from './java/numbers.js';

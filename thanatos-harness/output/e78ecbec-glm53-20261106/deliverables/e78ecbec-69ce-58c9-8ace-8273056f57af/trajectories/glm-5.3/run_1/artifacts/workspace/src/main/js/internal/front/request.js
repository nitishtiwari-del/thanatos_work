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
 * The front end: it builds the objects a request's specs name from the library, makes the calls the request names on
 * them and answers the results as the response holds them.
 */

import { TYPE, JArray, javaClassName, stringOf } from '../java/objects.js';
import { Integer, Long, Double, Float, Short, Byte, BigInteger, BigDecimal, parseDouble, parseFloat,
  parseInt, parseLong, parseShort, parseByte, parseBigInteger, parseBigDecimal } from '../java/numbers.js';
import { NumberFormatException } from '../java/exceptions.js';
import { format } from '../java/format.js';
import { RequestError, Wrapped, stringWriter, printWriter } from './protocol.js';
import { toJson } from './json.js';
import { Option, UNINITIALIZED, UNLIMITED_VALUES } from '../../org/apache/commons/cli/Option.js';
import { OptionGroup } from '../../org/apache/commons/cli/OptionGroup.js';
import { Options } from '../../org/apache/commons/cli/Options.js';
import { builder as deprecatedAttributesBuilder } from '../../org/apache/commons/cli/DeprecatedAttributes.js';
import * as OptionBuilder from '../../org/apache/commons/cli/OptionBuilder.js';
import { parsePattern, getValueType, getValueClass, isValueCode } from '../../org/apache/commons/cli/PatternOptionBuilder.js';
import { TypeHandler, createDefaultMap, getDefault, createValue, createNumber, createFile, createFiles,
  createURL, createDate, createClass, createObject } from '../../org/apache/commons/cli/TypeHandler.js';
import * as Converter from '../../org/apache/commons/cli/Converter.js';
import { CommandLine, Builder as CommandLineBuilder, deprecatedHandler as defaultDeprecatedHandler,
  setDeprecatedHandlerOutput } from '../../org/apache/commons/cli/CommandLine.js';
import { DefaultParser, NonOptionAction, Builder as DefaultParserBuilder } from '../../org/apache/commons/cli/DefaultParser.js';
import { Parser } from '../../org/apache/commons/cli/Parser.js';
import { PosixParser } from '../../org/apache/commons/cli/PosixParser.js';
import { GnuParser } from '../../org/apache/commons/cli/GnuParser.js';
import { BasicParser } from '../../org/apache/commons/cli/BasicParser.js';
import { JavaProperties } from '../java/properties.js';
import { HelpFormatter as DeprecatedHelpFormatter, getDescription as deprecatedGetDescription } from '../../org/apache/commons/cli/HelpFormatter.js';
import { HelpFormatter, Builder as HelpBuilder } from '../../org/apache/commons/cli/help/HelpFormatter.js';
import { OptionFormatter, Builder as OptionFormatterBuilder, SIMPLE_DEPRECATED_FORMAT,
  COMPLEX_DEPRECATED_FORMAT, NO_DEPRECATED_FORMAT } from '../../org/apache/commons/cli/help/OptionFormatter.js';
import { DEFAULT_COMPARATOR } from '../../org/apache/commons/cli/help/AbstractHelpFormatter.js';
import { TextHelpAppendable, indexOfWrap, DEFAULT_WIDTH as HELP_DEFAULT_WIDTH,
  DEFAULT_LEFT_PAD as HELP_DEFAULT_LEFT_PAD, DEFAULT_INDENT as HELP_DEFAULT_INDENT } from '../../org/apache/commons/cli/help/TextHelpAppendable.js';
import { TextStyle, Builder as TextStyleBuilder, Alignment } from '../../org/apache/commons/cli/help/TextStyle.js';
import { from as tableDefinitionFrom } from '../../org/apache/commons/cli/help/TableDefinition.js';
import { AmbiguousOptionException, MissingArgumentException, MissingOptionException,
  AlreadySelectedException, UnrecognizedOptionException } from '../../org/apache/commons/cli/exceptions.js';
import { ProbeAppendable } from './probe.js';

/** The classes a request can name, by the binary name the request writes. */
const TYPES = new Map([
  ['java.lang.String', TYPE.STRING],
  ['java.lang.Object', TYPE.OBJECT],
  ['java.lang.Number', TYPE.NUMBER],
  ['java.lang.Class', TYPE.CLASS],
  ['java.lang.CharSequence', TYPE.CHAR_SEQUENCE],
  ['java.lang.StringBuilder', TYPE.STRING_BUILDER],
  ['java.lang.Boolean', TYPE.BOOLEAN],
  ['java.lang.Character', TYPE.CHARACTER],
  ['java.lang.Byte', TYPE.BYTE],
  ['java.lang.Short', TYPE.SHORT],
  ['java.lang.Integer', TYPE.INTEGER],
  ['java.lang.Long', TYPE.LONG],
  ['java.lang.Float', TYPE.FLOAT],
  ['java.lang.Double', TYPE.DOUBLE],
  ['java.math.BigInteger', TYPE.BIG_INTEGER],
  ['java.math.BigDecimal', TYPE.BIG_DECIMAL],
  ['java.util.Date', TYPE.DATE],
  ['java.io.File', TYPE.FILE],
  ['[Ljava.io.File;', TYPE.FILE_ARRAY],
  ['java.io.FileInputStream', TYPE.FILE_INPUT_STREAM],
  ['java.nio.file.Path', TYPE.PATH],
  ['java.net.URL', TYPE.URL],
]);

/**
 * The overloads of the CommandLine queries: the name of a query and the second parameter types it takes, an empty
 * string for none.
 */
const QUERY_OVERLOADS = new Map([
  ['hasOption', ['']],
  ['getOptionValue', ['', 'String', 'Supplier']],
  ['getOptionValues', ['']],
  ['getOptionCount', ['']],
  ['getOptionObject', ['']],
  ['getOptionProperties', ['']],
  ['getParsedOptionValue', ['', 'Object', 'Supplier']],
  ['getParsedOptionValues', ['', 'Object[]', 'Supplier']],
]);

/**
 * Tests whether a query takes the selector it names.
 *
 * @param {string} name the name of the query
 * @param {string} type the type of the selector
 * @returns {boolean} whether the selector is allowed
 */
function selectorAllowed(name, type) {
  switch (name) {
    case 'getOptionCount':
      return type !== 'OptionGroup';
    case 'getOptionObject':
      return type === 'char' || type === 'String';
    case 'getOptionProperties':
      return type === 'String' || type === 'Option';
    default:
      return true;
  }
}

/**
 * One request: the objects its specs build, the calls it makes and the results it answers.
 */
export class Request {
  refs = new Map();
  failed = false;
  handled = null;

  // ---------------------------------------------------- calls

  /**
   * One call of a request: its signature and its arguments, checked.
   */
  static Call = class Call {
    sig;
    args;

    /**
     * Constructs a call from the JSON array that names its signature and arguments.
     *
     * @param {*} raw the JSON array
     */
    constructor(raw) {
      if (!Array.isArray(raw) || raw.length === 0 || typeof raw[0] !== 'string') {
        throw new RequestError('bad member: call');
      }
      this.sig = raw[0];
      this.args = raw.slice(1);
    }

    /**
     * The error a call raises when its signature names no method the object has.
     *
     * @returns {RequestError} the error
     */
    unknown() {
      return new RequestError(`unknown method: ${this.sig}`);
    }

    /**
     * The error a call raises when its arguments are of the wrong number or JSON type.
     *
     * @returns {RequestError} the error
     */
    badArgs() {
      return new RequestError(`bad arguments: ${this.sig}`);
    }

    /**
     * Checks that the call has the number of arguments the method takes.
     *
     * @param {number} n the number of arguments
     */
    arity(n) {
      if (this.args.length !== n) {
        throw this.badArgs();
      }
    }

    /**
     * The argument at an index.
     *
     * @param {number} i the index
     * @returns {*} the argument
     */
    arg(i) {
      return this.args[i];
    }

    /**
     * The string argument at an index, which may be {@code null}.
     *
     * @param {number} i the index
     * @returns {string|null} the string
     */
    s(i) {
      const value = this.args[i];
      if (value !== null && typeof value !== 'string') {
        throw this.badArgs();
      }
      return value;
    }

    /**
     * The int argument at an index, a JSON number with an integral value in the int range.
     *
     * @param {number} i the index
     * @returns {number} the int
     */
    i(i) {
      return intValue(this.args[i], `bad arguments: ${this.sig}`);
    }

    /**
     * The double argument at an index.
     *
     * @param {number} i the index
     * @returns {Double} the double
     */
    d(i) {
      const value = this.args[i];
      if (!(value instanceof Double)) {
        throw this.badArgs();
      }
      return value;
    }

    /**
     * The boolean argument at an index.
     *
     * @param {number} i the index
     * @returns {boolean} the boolean
     */
    b(i) {
      const value = this.args[i];
      if (typeof value !== 'boolean') {
        throw this.badArgs();
      }
      return value;
    }

    /**
     * The char argument at an index, a JSON string of exactly one code unit.
     *
     * @param {number} i the index
     * @returns {string} the char
     */
    c(i) {
      const value = this.args[i];
      if (typeof value !== 'string' || value.length !== 1) {
        throw this.badArgs();
      }
      return value.charAt(0);
    }

    /**
     * The list of strings at an index.
     *
     * @param {number} i the index
     * @returns {Array<string>} the strings
     */
    strs(i) {
      const value = this.args[i];
      if (!Array.isArray(value)) {
        throw this.badArgs();
      }
      const out = [];
      for (const item of value) {
        if (item !== null && typeof item !== 'string') {
          throw this.badArgs();
        }
        out.push(item);
      }
      return out;
    }
  };

  /**
   * The list a call's argument at an index holds.
   *
   * @param {*} v the argument
   * @param {Request.Call} c the call
   * @returns {Array} the list
   */
  listArg(v, c) {
    if (!Array.isArray(v)) {
      throw c.badArgs();
    }
    return v;
  }

  /**
   * The calls a member of a request holds.
   *
   * @param {*} raw the member
   * @param {string} member the name of the member
   * @returns {Array<Request.Call>} the calls
   */
  calls(raw, member) {
    if (!Array.isArray(raw)) {
      throw new RequestError(`bad member: ${member}`);
    }
    return raw.map(item => new Request.Call(item));
  }

  // ---------------------------------------------------- named values

  /**
   * The class a request names, or {@code null}.
   *
   * @param {*} v the value that names the class
   * @param {string} err the message of the error an invalid value raises
   * @returns {*} the class
   */
  type(v, err) {
    if (v === null || v === undefined) {
      return null;
    }
    if (typeof v !== 'string') {
      throw new RequestError(err);
    }
    const type = TYPES.get(v);
    if (type === undefined) {
      throw new RequestError(err);
    }
    return type;
  }

  /**
   * The converter a request names, or {@code null}.
   *
   * @param {*} v the value that names the converter
   * @param {string} err the message of the error an invalid value raises
   * @returns {Function|null} the converter
   */
  converter(v, err) {
    if (v === null || v === undefined) {
      return null;
    }
    if (v instanceof Map) {
      if (!v.has('type') || v.get('type') === null || v.get('type') === undefined) {
        throw new RequestError(err);
      }
      return getDefault().getConverter(this.type(v.get('type'), err));
    }
    if (typeof v !== 'string') {
      throw new RequestError(err);
    }
    switch (v) {
      case 'DEFAULT':
        return Converter.DEFAULT;
      case 'NUMBER':
        return Converter.NUMBER;
      case 'FILE':
        return Converter.FILE;
      case 'PATH':
        return Converter.PATH;
      case 'URL':
        return Converter.URL;
      case 'DATE':
        return Converter.DATE;
      case 'CLASS':
        return Converter.CLASS;
      case 'OBJECT':
        return Converter.OBJECT;
      default:
        throw new RequestError(err);
    }
  }

  /**
   * The deprecation attributes a request names, or {@code null}.
   *
   * @param {*} v the value that names the attributes
   * @param {string} err the message of the error an invalid value raises
   * @returns {DeprecatedAttributes|null} the attributes
   */
  deprecated(v, err) {
    if (v === null || v === undefined) {
      return null;
    }
    if (!(v instanceof Map)) {
      throw new RequestError(err);
    }
    const description = v.get('description');
    const forRemoval = v.get('forRemoval');
    const since = v.get('since');
    if (description !== null && typeof description !== 'string' || v.has('forRemoval')
      && typeof forRemoval !== 'boolean' || since !== null && typeof since !== 'string') {
      throw new RequestError(err);
    }
    const b = deprecatedAttributesBuilder();
    if (v.has('description')) {
      b.setDescription(description);
    }
    if (v.has('forRemoval')) {
      b.setForRemoval(forRemoval);
    }
    if (v.has('since')) {
      b.setSince(since);
    }
    return b.get();
  }

  /**
   * The handler of a deprecated option a request names, or {@code null}.
   *
   * @param {*} v the value that names the handler
   * @param {string} err the message of the error an invalid value raises
   * @returns {Function|null} the handler
   */
  handler(v, err) {
    if (v === null || v === undefined) {
      return null;
    }
    if (v === 'default') {
      return defaultDeprecatedHandler;
    }
    if (v === 'collect') {
      if (this.handled === null) {
        this.handled = [];
      }
      const sink = this.handled;
      return option => sink.push(option.getKey());
    }
    throw new RequestError(err);
  }

  /**
   * The comparator a request names, or {@code null}.
   *
   * @param {*} v the value that names the comparator
   * @param {string} err the message of the error an invalid value raises
   * @returns {Function|null} the comparator
   */
  comparator(v, err) {
    if (v === null || v === undefined) {
      return null;
    }
    if (v === 'DEFAULT') {
      return DEFAULT_COMPARATOR;
    }
    if (v === 'REVERSED') {
      return (a, b) => DEFAULT_COMPARATOR(b, a);
    }
    if (v === 'NONE') {
      return () => 0;
    }
    throw new RequestError(err);
  }

  /**
   * The format of the description of a deprecated option a request names, or {@code null}.
   *
   * @param {*} v the value that names the format
   * @param {string} err the message of the error an invalid value raises
   * @returns {Function|null} the format function
   */
  deprecatedFormat(v, err) {
    if (v === null || v === undefined) {
      return null;
    }
    if (v === 'SIMPLE_DEPRECATED_FORMAT') {
      return SIMPLE_DEPRECATED_FORMAT;
    }
    if (v === 'COMPLEX_DEPRECATED_FORMAT') {
      return COMPLEX_DEPRECATED_FORMAT;
    }
    if (v === 'NO_DEPRECATED_FORMAT') {
      return NO_DEPRECATED_FORMAT;
    }
    if (v === 'DESCRIPTION_AND_ATTRIBUTES') {
      return option => format('%s [%s]', [deprecatedGetDescription(option), option.getDeprecated()]);
    }
    throw new RequestError(err);
  }

  /**
   * The format of the syntax form of an option a request names, or {@code null}.
   *
   * @param {*} v the value that names the format
   * @param {string} err the message of the error an invalid value raises
   * @returns {Function|null} the format function
   */
  syntaxFormat(v, err) {
    if (v === null || v === undefined) {
      return null;
    }
    if (v === 'BOTH_OPT') {
      return (f, required) => `${required ? '' : '?'}${f.getBothOpt()}${f.getArgName()}`;
    }
    throw new RequestError(err);
  }

  /**
   * The object a request names: a string, a boolean, an integral number, or a value of a type its name gives.
   *
   * @param {*} v the value
   * @param {string} err the message of the error an invalid value raises
   * @returns {*} the object
   */
  object(v, err) {
    if (v === null || v === undefined || typeof v === 'string' || typeof v === 'boolean') {
      return v;
    }
    if (v instanceof Double) {
      const d = v.value;
      if (Number.isInteger(d) && d >= -0x80000000 && d <= 0x7fffffff) {
        return new Integer(d);
      }
      if (Number.isInteger(d) && d >= -9.223372036854776e18 && d < 9.223372036854776e18) {
        return new Long(BigInt(d));
      }
      return v;
    }
    if (!(v instanceof Map)) {
      throw new RequestError(err);
    }
    const t = v.get('$type');
    const s = v.get('value');
    if (typeof t !== 'string' || typeof s !== 'string') {
      throw new RequestError(err);
    }
    try {
      switch (t) {
        case 'java.lang.String':
          return s;
        case 'java.lang.Boolean':
          return booleanValueOf(s);
        case 'java.lang.Character':
          if (s.length !== 1) {
            throw new RequestError('bad value');
          }
          return new JCharacter(s.charAt(0));
        case 'java.lang.Byte':
          return new Byte(parseByte(s));
        case 'java.lang.Short':
          return new Short(parseShort(s));
        case 'java.lang.Integer':
          return new Integer(parseInt(s));
        case 'java.lang.Long':
          return new Long(parseLong(s));
        case 'java.lang.Float':
          return new Float(parseFloat(s));
        case 'java.lang.Double':
          return new Double(parseDouble(s));
        case 'java.math.BigInteger':
          return new BigInteger(parseBigInteger(s));
        case 'java.math.BigDecimal':
          return new BigDecimal(parseBigDecimal(s));
        default:
          throw new RequestError(err);
      }
    } catch (e) {
      if (e instanceof NumberFormatException) {
        throw new RequestError('bad value');
      }
      throw e;
    }
  }

  /**
   * The array of objects a request names.
   *
   * @param {*} v the value
   * @param {string} err the message of the error an invalid value raises
   * @returns {Array|null} the objects
   */
  objects(v, err) {
    if (v === null || v === undefined) {
      return null;
    }
    if (!Array.isArray(v)) {
      throw new RequestError(err);
    }
    return v.map(item => this.object(item, err));
  }

  /**
   * The supplier a request names, or {@code null}.
   *
   * @param {*} v the value that names the supplier
   * @param {string} err the message of the error an invalid value raises
   * @param {function(*): *} convert the conversion of the value the supplier supplies
   * @returns {Function|null} the supplier
   */
  supplier(v, err, convert) {
    if (v === null || v === undefined) {
      return null;
    }
    if (!(v instanceof Map) || !v.has('supplies')) {
      throw new RequestError(err);
    }
    const value = convert(v.get('supplies'));
    return () => value;
  }

  /**
   * The builder of a style of a column of text a request names.
   *
   * @param {*} v the value that names the style
   * @param {string} err the message of the error an invalid value raises
   * @returns {TextStyleBuilder} the builder
   */
  styleBuilder(v, err) {
    if (!(v instanceof Map)) {
      throw new RequestError(err);
    }
    const b = new TextStyleBuilder();
    if (v.has('textStyle')) {
      b.setTextStyle(this.styleBuilder(v.get('textStyle'), err).get());
    }
    if (v.has('alignment')) {
      const a = v.get('alignment');
      if (a === null || a === undefined) {
        b.setAlignment(null);
      } else if (a === 'LEFT') {
        b.setAlignment(Alignment.LEFT);
      } else if (a === 'CENTER') {
        b.setAlignment(Alignment.CENTER);
      } else if (a === 'RIGHT') {
        b.setAlignment(Alignment.RIGHT);
      } else {
        throw new RequestError(err);
      }
    }
    if (v.has('leftPad')) {
      b.setLeftPad(intValue(v.get('leftPad'), err));
    }
    if (v.has('indent')) {
      b.setIndent(intValue(v.get('indent'), err));
    }
    if (v.has('scalable')) {
      if (typeof v.get('scalable') !== 'boolean') {
        throw new RequestError(err);
      }
      b.setScalable(v.get('scalable'));
    }
    if (v.has('minWidth')) {
      b.setMinWidth(intValue(v.get('minWidth'), err));
    }
    if (v.has('maxWidth')) {
      b.setMaxWidth(intValue(v.get('maxWidth'), err));
    }
    return b;
  }

  /**
   * The styles of the columns of a table a request names.
   *
   * @param {*} v the value that names the styles
   * @param {string} err the message of the error an invalid value raises
   * @returns {Array<TextStyle>} the styles
   */
  styles(v, err) {
    if (!Array.isArray(v)) {
      throw new RequestError(err);
    }
    return v.map(item => this.styleBuilder(item, err).get());
  }

  /**
   * The items of a list of strings a request names.
   *
   * @param {*} v the value that names the items
   * @param {string} err the message of the error an invalid value raises
   * @returns {Array<string>} the items
   */
  stringItems(v, err) {
    if (!Array.isArray(v)) {
      throw new RequestError(err);
    }
    const out = [];
    for (const item of v) {
      if (item !== null && typeof item !== 'string') {
        throw new RequestError(err);
      }
      out.push(item);
    }
    return out;
  }

  /**
   * The definition of a table a request names.
   *
   * @param {*} v the value that names the table
   * @param {string} err the message of the error an invalid value raises
   * @returns {Object} the definition of the table
   */
  table(v, err) {
    if (!(v instanceof Map)) {
      throw new RequestError(err);
    }
    const caption = v.get('caption');
    if (caption !== null && typeof caption !== 'string') {
      throw new RequestError(err);
    }
    const styles = this.styles(v.get('styles'), err);
    const headers = this.stringItems(v.get('headers'), err);
    if (!Array.isArray(v.get('rows'))) {
      throw new RequestError(err);
    }
    const rows = [];
    for (const row of v.get('rows')) {
      rows.push(this.stringItems(row, err));
    }
    return tableDefinitionFrom(caption, styles, headers, rows);
  }

  /**
   * The appendable a request names, over the text it writes.
   *
   * @param {*} v the value that names the appendable
   * @param {Object} out the writer the appendable writes to
   * @param {string} err the message of the error an invalid value raises
   * @returns {ProbeAppendable} the appendable
   */
  appendable(v, out, err) {
    if (!(v instanceof Map)) {
      throw new RequestError(err);
    }
    const a = new ProbeAppendable(out);
    if (v.has('maxWidth')) {
      a.setMaxWidth(intValue(v.get('maxWidth'), err));
    }
    if (v.has('leftPad')) {
      a.setLeftPad(intValue(v.get('leftPad'), err));
    }
    if (v.has('indent')) {
      a.setIndent(intValue(v.get('indent'), err));
    }
    return a;
  }

  // ---------------------------------------------------- specs

  /**
   * Registers an object a spec built under the id the spec names.
   *
   * @param {Map} m the spec
   * @param {*} built the object the spec built
   */
  register(m, built) {
    if (m.has('id')) {
      const id = str(m.get('id'), 'id');
      if (id === null) {
        throw new RequestError('bad member: id');
      }
      this.refs.set(id, built);
    }
  }

  /**
   * The object registered under the id a spec names, of the kind the spec asks for.
   *
   * @param {Map} m the spec
   * @param {Function} kind the class of the object
   * @returns {*} the object
   */
  ref(m, kind) {
    const id = m.get('ref');
    const r = typeof id === 'string' ? this.refs.get(id) : null;
    if (!(r instanceof kind)) {
      throw new RequestError(`bad ref: ${typeof id === 'string' ? id : toJson(id)}`);
    }
    return r;
  }

  /**
   * The option a spec names.
   *
   * @param {*} v the spec
   * @returns {Option|null} the option
   */
  option(v) {
    if (v === null || v === undefined) {
      return null;
    }
    const m = map(v, 'option');
    if (m.has('ref')) {
      return this.ref(m, Option);
    }
    let option;
    if (m.has('new')) {
      const a = list(m.get('new'), 'new');
      if (a.length === 2) {
        option = new Option(str(a[0], 'new'), str(a[1], 'new'));
      } else if (a.length === 3) {
        option = new Option(str(a[0], 'new'), bool(a[1], 'new'), str(a[2], 'new'));
      } else if (a.length === 4) {
        option = new Option(str(a[0], 'new'), str(a[1], 'new'), bool(a[2], 'new'), str(a[3], 'new'));
      } else {
        throw new RequestError('bad member: new');
      }
    } else if (m.has('builder')) {
      const calls = this.calls(m.get('builder'), 'builder');
      const b = Option.builder(m.has('of') ? str(m.get('of'), 'of') : null);
      for (const c of calls) {
        this.builderCall(b, c);
      }
      const terminal = m.has('terminal') ? m.get('terminal') : 'get';
      if (terminal === 'get') {
        option = b.get();
      } else if (terminal === 'build') {
        option = b.build();
      } else {
        throw new RequestError('bad member: terminal');
      }
    } else if (m.has('optionBuilder')) {
      option = this.optionBuilder(m);
    } else {
      throw new RequestError('bad member: option');
    }
    if (m.has('then')) {
      for (const c of this.calls(m.get('then'), 'then')) {
        if (!this.setter(option, c)) {
          throw c.unknown();
        }
      }
    }
    this.register(m, option);
    return option;
  }

  /**
   * Makes the calls a request names on the builder of an option.
   *
   * @param {Option.Builder} b the builder
   * @param {Request.Call} c the call
   */
  builderCall(b, c) {
    switch (c.sig) {
      case 'argName(String)':
        c.arity(1);
        b.argName(c.s(0));
        break;
      case 'converter(Converter)':
        c.arity(1);
        b.converter(this.converter(c.arg(0), `bad arguments: ${c.sig}`));
        break;
      case 'deprecated()':
        c.arity(0);
        b.deprecated();
        break;
      case 'deprecated(DeprecatedAttributes)':
        c.arity(1);
        b.deprecatedWith(this.deprecated(c.arg(0), `bad arguments: ${c.sig}`));
        break;
      case 'desc(String)':
        c.arity(1);
        b.desc(c.s(0));
        break;
      case 'hasArg()':
        c.arity(0);
        b.hasArg();
        break;
      case 'hasArg(boolean)':
        c.arity(1);
        b.hasArgWith(c.b(0));
        break;
      case 'hasArgs()':
        c.arity(0);
        b.hasArgs();
        break;
      case 'longOpt(String)':
        c.arity(1);
        b.longOpt(c.s(0));
        break;
      case 'numberOfArgs(int)':
        c.arity(1);
        b.numberOfArgs(c.i(0));
        break;
      case 'option(String)':
        c.arity(1);
        b.option(c.s(0));
        break;
      case 'optionalArg(boolean)':
        c.arity(1);
        b.optionalArg(c.b(0));
        break;
      case 'required()':
        c.arity(0);
        b.required();
        break;
      case 'required(boolean)':
        c.arity(1);
        b.requiredWith(c.b(0));
        break;
      case 'since(String)':
        c.arity(1);
        b.since(c.s(0));
        break;
      case 'type(Class)':
        c.arity(1);
        b.type(this.type(c.arg(0), `bad arguments: ${c.sig}`));
        break;
      case 'valueSeparator()':
        c.arity(0);
        b.valueSeparator();
        break;
      case 'valueSeparator(char)':
        c.arity(1);
        b.valueSeparatorWith(c.c(0));
        break;
      default:
        throw c.unknown();
    }
  }

  /**
   * The option the static OptionBuilder calls of a spec build.
   *
   * @param {Map} m the spec
   * @returns {Option} the option
   */
  optionBuilder(m) {
    const calls = this.calls(m.get('optionBuilder'), 'optionBuilder');
    const steps = [];
    for (const c of calls) {
      switch (c.sig) {
        case 'hasArg()':
          c.arity(0);
          steps.push(() => OptionBuilder.hasArg());
          break;
        case 'hasArg(boolean)': {
          c.arity(1);
          const v = c.b(0);
          steps.push(() => OptionBuilder.hasArgWith(v));
          break;
        }
        case 'hasArgs()':
          c.arity(0);
          steps.push(() => OptionBuilder.hasArgs());
          break;
        case 'hasArgs(int)': {
          c.arity(1);
          const v = c.i(0);
          steps.push(() => OptionBuilder.hasArgsWith(v));
          break;
        }
        case 'hasOptionalArg()':
          c.arity(0);
          steps.push(() => OptionBuilder.hasOptionalArg());
          break;
        case 'hasOptionalArgs()':
          c.arity(0);
          steps.push(() => OptionBuilder.hasOptionalArgs());
          break;
        case 'hasOptionalArgs(int)': {
          c.arity(1);
          const v = c.i(0);
          steps.push(() => OptionBuilder.hasOptionalArgsWith(v));
          break;
        }
        case 'isRequired()':
          c.arity(0);
          steps.push(() => OptionBuilder.isRequired());
          break;
        case 'isRequired(boolean)': {
          c.arity(1);
          const v = c.b(0);
          steps.push(() => OptionBuilder.isRequiredWith(v));
          break;
        }
        case 'withArgName(String)': {
          c.arity(1);
          const v = c.s(0);
          steps.push(() => OptionBuilder.withArgName(v));
          break;
        }
        case 'withDescription(String)': {
          c.arity(1);
          const v = c.s(0);
          steps.push(() => OptionBuilder.withDescription(v));
          break;
        }
        case 'withLongOpt(String)': {
          c.arity(1);
          const v = c.s(0);
          steps.push(() => OptionBuilder.withLongOpt(v));
          break;
        }
        case 'withType(Class)': {
          c.arity(1);
          const v = this.type(c.arg(0), `bad arguments: ${c.sig}`);
          steps.push(() => OptionBuilder.withType(v));
          break;
        }
        case 'withValueSeparator()':
          c.arity(0);
          steps.push(() => OptionBuilder.withValueSeparator());
          break;
        case 'withValueSeparator(char)': {
          c.arity(1);
          const v = c.c(0);
          steps.push(() => OptionBuilder.withValueSeparatorWith(v));
          break;
        }
        default:
          throw c.unknown();
      }
    }
    const create = m.get('create');
    if (m.has('create') && create !== null && typeof create !== 'string') {
      const cm = map(create, 'create');
      const ch = cm.get('char');
      if (typeof ch !== 'string' || ch.length !== 1) {
        throw new RequestError('bad member: create');
      }
    }
    for (const step of steps) {
      step();
    }
    if (!m.has('create')) {
      return OptionBuilder.create();
    }
    if (create === null || typeof create === 'string') {
      return OptionBuilder.createString(create);
    }
    return OptionBuilder.createChar(map(create, 'create').get('char').charAt(0));
  }

  /**
   * Makes the setter call a request names on an option, when the call is one.
   *
   * @param {Option} o the option
   * @param {Request.call} c the call
   * @returns {boolean} whether the call was a setter
   */
  setter(o, c) {
    switch (c.sig) {
      case 'setArgName(String)':
        c.arity(1);
        o.setArgName(c.s(0));
        return true;
      case 'setArgs(int)':
        c.arity(1);
        o.setArgs(c.i(0));
        return true;
      case 'setConverter(Converter)':
        c.arity(1);
        o.setConverter(this.converter(c.arg(0), `bad arguments: ${c.sig}`));
        return true;
      case 'setDescription(String)':
        c.arity(1);
        o.setDescription(c.s(0));
        return true;
      case 'setLongOpt(String)':
        c.arity(1);
        o.setLongOpt(c.s(0));
        return true;
      case 'setOptionalArg(boolean)':
        c.arity(1);
        o.setOptionalArg(c.b(0));
        return true;
      case 'setRequired(boolean)':
        c.arity(1);
        o.setRequired(c.b(0));
        return true;
      case 'setType(Class)':
        c.arity(1);
        o.setType(this.type(c.arg(0), `bad arguments: ${c.sig}`));
        return true;
      case 'setValueSeparator(char)':
        c.arity(1);
        o.setValueSeparator(c.c(0));
        return true;
      default:
        return false;
    }
  }

  /**
   * The group a spec names.
   *
   * @param {*} v the spec
   * @returns {OptionGroup|null} the group
   */
  group(v) {
    if (v === null || v === undefined) {
      return null;
    }
    const m = map(v, 'group');
    if (m.has('ref')) {
      return this.ref(m, OptionGroup);
    }
    const g = new OptionGroup();
    if (m.has('calls')) {
      for (const c of this.calls(m.get('calls'), 'calls')) {
        this.groupMutator(g, c);
      }
    }
    this.register(m, g);
    return g;
  }

  /**
   * Makes the call a request names on a group.
   *
   * @param {OptionGroup} g the group
   * @param {Request.call} c the call
   */
  groupMutator(g, c) {
    switch (c.sig) {
      case 'addOption(Option)':
        c.arity(1);
        g.addOption(this.option(c.arg(0)));
        return;
      case 'setRequired(boolean)':
        c.arity(1);
        g.setRequired(c.b(0));
        return;
      case 'setSelected(Option)': {
        c.arity(1);
        const o = this.option(c.arg(0));
        try {
          g.setSelected(o);
        } catch (e) {
          throw new Wrapped(e);
        }
        return;
      }
      default:
        throw c.unknown();
    }
  }

  /**
   * The set of options a spec names.
   *
   * @param {*} v the spec
   * @returns {Options} the options
   */
  options(v) {
    if (v instanceof Map) {
      const m = map(v, 'options');
      if (!m.has('pattern')) {
        throw new RequestError('bad member: options');
      }
      const pattern = str(m.get('pattern'), 'pattern');
      return parsePattern(pattern);
    }
    const options = new Options();
    for (const c of this.calls(v, 'options')) {
      if (!this.optionsMutator(options, c)) {
        throw c.unknown();
      }
    }
    return options;
  }

  /**
   * Makes the call a request names on a set of options, when the call is one it takes.
   *
   * @param {Options} options the options
   * @param {Request.call} c the call
   * @returns {boolean} whether the call was one the options take
   */
  optionsMutator(options, c) {
    switch (c.sig) {
      case 'addOption(Option)':
        c.arity(1);
        options.addOption(this.option(c.arg(0)));
        return true;
      case 'addOption(String,String)':
        c.arity(2);
        options.addOption(c.s(0), c.s(1));
        return true;
      case 'addOption(String,boolean,String)':
        c.arity(3);
        options.addOption(c.s(0), c.b(1), c.s(2));
        return true;
      case 'addOption(String,String,boolean,String)':
        c.arity(4);
        options.addOption(c.s(0), c.s(1), c.b(2), c.s(3));
        return true;
      case 'addOptionGroup(OptionGroup)':
        c.arity(1);
        options.addOptionGroup(this.group(c.arg(0)));
        return true;
      case 'addOptions(Options)':
        c.arity(1);
        options.addOptions(this.options(c.arg(0)));
        return true;
      case 'addRequiredOption(String,String,boolean,String)':
        c.arity(4);
        options.addRequiredOption(c.s(0), c.s(1), c.b(2), c.s(3));
        return true;
      default:
        return false;
    }
  }

  /**
   * The options the list a call's argument holds.
   *
   * @param {*} v the argument
   * @param {Request.call} c the call
   * @returns {Array<Option>} the options
   */
  optionList(v, c) {
    if (!Array.isArray(v)) {
      throw c.badArgs();
    }
    const out = [];
    for (const item of v) {
      out.push(this.option(item));
    }
    return out;
  }

  // ---------------------------------------------------- views

  /**
   * The view of an option the response holds.
   *
   * @param {Option} o the option
   * @returns {Map|null} the view
   */
  optView(o) {
    if (o === null || o === undefined) {
      return null;
    }
    const m = new Map();
    m.set('opt', o.getOpt());
    m.set('longOpt', o.getLongOpt());
    m.set('argName', o.getArgName());
    m.set('description', o.getDescription());
    m.set('args', o.getArgs());
    m.set('optionalArg', o.hasOptionalArg());
    m.set('required', o.isRequired());
    m.set('type', stringOf(o.getType()));
    m.set('valueSeparator', stringOf(o.getValueSeparator()));
    m.set('since', o.getSince());
    m.set('deprecated', this.depView(o.getDeprecated()));
    m.set('values', [...o.getValuesList()]);
    m.set('string', o.toString());
    return m;
  }

  /**
   * The views of the options the response holds.
   *
   * @param {Iterable<Option>} options the options
   * @returns {Array} the views
   */
  optViews(options) {
    const out = [];
    for (const o of options) {
      out.push(this.optView(o));
    }
    return out;
  }

  /**
   * The compact view of an option the results of a command line hold.
   *
   * @param {Option} o the option
   * @returns {Map} the view
   */
  compact(o) {
    const m = new Map();
    m.set('opt', o.getOpt());
    m.set('longOpt', o.getLongOpt());
    m.set('values', [...o.getValuesList()]);
    return m;
  }

  /**
   * The view of the deprecation attributes the response holds.
   *
   * @param {DeprecatedAttributes} d the attributes
   * @returns {Map|null} the view
   */
  depView(d) {
    if (d === null || d === undefined) {
      return null;
    }
    const m = new Map();
    m.set('description', d.getDescription());
    m.set('since', d.getSince());
    m.set('forRemoval', d.isForRemoval());
    m.set('string', d.toString());
    return m;
  }

  /**
   * The view of a group the response holds.
   *
   * @param {OptionGroup} g the group
   * @returns {Map|null} the view
   */
  groupView(g) {
    if (g === null || g === undefined) {
      return null;
    }
    const m = new Map();
    m.set('names', [...g.getNames()]);
    m.set('required', g.isRequired());
    m.set('selected', g.getSelected());
    m.set('string', g.toString());
    return m;
  }

  /**
   * The view of the required options the response holds, the strings and the groups.
   *
   * @param {Array|null} required the required options
   * @returns {Array|null} the views
   */
  requiredView(required) {
    if (required === null || required === undefined) {
      return null;
    }
    return required.map(o => o instanceof OptionGroup ? this.groupView(o) : o);
  }

  /**
   * The view of an object the response holds: its class, and its string or the items of its array.
   *
   * @param {*} o the object
   * @returns {Map|null} the view
   */
  obj(o) {
    if (o === null || o === undefined) {
      return null;
    }
    const m = new Map();
    // a plain array is the Object[] the front end builds from a request's argument
    m.set('class', o instanceof JArray || !Array.isArray(o) ? javaClassName(o) : '[Ljava.lang.Object;');
    if (o instanceof JArray) {
      m.set('items', o.items.map(item => this.obj(item)));
    } else if (Array.isArray(o)) {
      m.set('items', o.map(item => this.obj(item)));
    } else {
      m.set('string', stringOf(o));
    }
    return m;
  }

  /**
   * The view of an array of strings the response holds.
   *
   * @param {Array<string>|null} a the strings
   * @returns {Array|null} the view
   */
  stringList(a) {
    if (a === null || a === undefined) {
      return null;
    }
    return [...a];
  }

  /**
   * The view of a set of options the response holds.
   *
   * @param {Options} options the options
   * @returns {Map} the view
   */
  optionsView(options) {
    const m = new Map();
    m.set('options', this.optViews(options.getOptions()));
    m.set('required', this.requiredView(options.getRequiredOptions()));
    m.set('string', options.toString());
    return m;
  }

  /**
   * The view of a formatter of an option the response holds.
   *
   * @param {OptionFormatter} f the formatter
   * @returns {Map} the view
   */
  formatterView(f) {
    const m = new Map();
    m.set('opt', f.getOpt());
    m.set('longOpt', f.getLongOpt());
    m.set('bothOpt', f.getBothOpt());
    m.set('argName', f.getArgName());
    m.set('description', f.getDescription());
    m.set('since', f.getSince());
    m.set('required', f.isRequired());
    m.set('syntax', f.toSyntaxOption());
    return m;
  }

  /**
   * The view of the definition of a table the response holds.
   *
   * @param {Object} t the definition
   * @returns {Map} the view
   */
  tableView(t) {
    const m = new Map();
    m.set('caption', t.caption);
    m.set('styles', t.columnTextStyles.map(s => s.toString()));
    m.set('headers', [...t.headers]);
    m.set('rows', t.rows.map(r => [...r]));
    return m;
  }

  /**
   * The view of an exception the response holds: its class name, its message and the members its class adds.
   *
   * @param {*} e the exception
   * @returns {Map} the view
   */
  errView(e) {
    const error = e instanceof Wrapped ? e.cause : e;
    const m = new Map();
    m.set('name', error instanceof RequestError ? 'RequestError' : javaErrorName(error));
    m.set('message', error instanceof Error ? error.message : `${error}`);
    if (error instanceof AmbiguousOptionException) {
      m.set('option', error.getOption());
      m.set('matchingOptions', [...error.getMatchingOptions()]);
    } else if (error instanceof UnrecognizedOptionException) {
      m.set('option', error.getOption());
    } else if (error instanceof MissingArgumentException) {
      const o = error.getOption();
      m.set('option', o === null || o === undefined ? null : o.getKey());
    } else if (error instanceof AlreadySelectedException) {
      const o = error.getOption();
      m.set('option', o === null || o === undefined ? null : o.getKey());
      m.set('group', this.groupView(error.getOptionGroup()));
    } else if (error instanceof MissingOptionException) {
      m.set('missingOptions', this.requiredView(error.getMissingOptions()));
    }
    return m;
  }

  /**
   * The error response of an exception.
   *
   * @param {*} e the exception
   * @returns {Map} the response
   */
  error(e) {
    this.failed = true;
    const m = new Map();
    m.set('error', this.errView(e));
    return m;
  }

  // ---------------------------------------------------- operations

  /**
   * Runs a call, and answers its error response when it throws.
   *
   * @param {function(): *} body the call
   * @returns {*} the result of the call, or its error response
   */
  guarded(body) {
    try {
      return body();
    } catch (e) {
      if (e instanceof RequestError) {
        throw e;
      }
      if (e instanceof Wrapped) {
        return this.error(e.cause);
      }
      return this.error(e);
    }
  }

  /**
   * Handles a request: the operation its op member names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  handle(req) {
    const op = req.get('op');
    if (typeof op !== 'string') {
      throw new RequestError(`unknown op: ${req.has('op') ? toJson(op) : 'undefined'}`);
    }
    switch (op) {
      case 'parse':
        return this.parseOp(req);
      case 'commandLine':
        return this.commandLineOp(req);
      case 'option':
        return this.optionOp(req);
      case 'options':
        return this.optionsOp(req);
      case 'group':
        return this.groupOp(req);
      case 'pattern':
        return this.patternOp(req);
      case 'convert':
        return this.convertOp(req);
      case 'helpFormatter':
        return this.helpFormatterOp(req);
      case 'help':
        return this.helpOp(req);
      case 'optionFormatter':
        return this.optionFormatterOp(req);
      case 'textHelp':
        return this.textHelpOp(req);
      case 'textStyle':
        return this.textStyleOp(req);
      default:
        throw new RequestError(`unknown op: ${toJson(op)}`);
    }
  }

  /**
   * The calls a member of a request holds, or none when the member is absent.
   *
   * @param {Map} req the request
   * @param {string} name the name of the member
   * @returns {Array<Request.Call>} the calls
   */
  member(req, name) {
    return req.has(name) ? this.calls(req.get(name), name) : [];
  }

  /**
   * The response that holds the results of the calls of a request.
   *
   * @param {Array} results the results
   * @returns {Map} the response
   */
  results(results) {
    const m = new Map();
    m.set('results', results);
    return m;
  }

  // ---- parse

  /**
   * Handles a parse request: the parser, the options and the parses it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  parseOp(req) {
    const kind = req.has('parser') ? req.get('parser') : 'DefaultParser';
    let parser;
    if (kind === 'DefaultParser') {
      if (req.has('builder')) {
        const b = map(req.get('builder'), 'builder');
        const builder = new DefaultParserBuilder();
        if (b.has('allowPartialMatching')) {
          builder.setAllowPartialMatching(bool(b.get('allowPartialMatching'), 'allowPartialMatching'));
        }
        if (b.has('stripLeadingAndTrailingQuotes')) {
          const s = b.get('stripLeadingAndTrailingQuotes');
          if (s !== null && typeof s !== 'boolean') {
            throw new RequestError('bad member: stripLeadingAndTrailingQuotes');
          }
          builder.setStripLeadingAndTrailingQuotes(s);
        }
        if (b.has('deprecatedHandler')) {
          builder.setDeprecatedHandler(this.handler(b.get('deprecatedHandler'), 'bad member: deprecatedHandler'));
        }
        parser = builder.get();
      } else if (req.has('allowPartialMatching')) {
        parser = new DefaultParser(bool(req.get('allowPartialMatching'), 'allowPartialMatching'));
      } else {
        parser = new DefaultParser();
      }
    } else if (kind === 'PosixParser') {
      parser = new PosixParser();
    } else if (kind === 'GnuParser') {
      parser = new GnuParser();
    } else if (kind === 'BasicParser') {
      parser = new BasicParser();
    } else {
      throw new RequestError('bad member: parser');
    }
    const options = this.options(req.has('options') ? req.get('options') : []);
    const out = [];
    for (const p of list(req.has('parses') ? req.get('parses') : [], 'parses')) {
      out.push(this.parseCall(parser, options, map(p, 'parses')));
    }
    return this.results(out);
  }

  /**
   * Handles one parse of a parse request: the arguments, the properties and the queries it names.
   *
   * @param {*} parser the parser
   * @param {Options} options the options
   * @param {Map} p the parse
   * @returns {Map} the result of the parse
   */
  parseCall(parser, options, p) {
    let args;
    if (p.has('args') && p.get('args') !== null && p.get('args') !== undefined) {
      const l = list(p.get('args'), 'args');
      args = l.map(item => str(item, 'args'));
    } else {
      args = null;
    }
    const hasProps = p.has('properties');
    let props = null;
    if (hasProps && p.get('properties') !== null && p.get('properties') !== undefined) {
      props = new JavaProperties();
      for (const e of list(p.get('properties'), 'properties')) {
        const kv = list(e, 'properties');
        if (kv.length !== 2 || typeof kv[0] !== 'string' || typeof kv[1] !== 'string') {
          throw new RequestError('bad member: properties');
        }
        props.setProperty(kv[0], kv[1]);
      }
    }
    const hasStop = p.has('stopAtNonOption');
    const stop = hasStop && bool(p.get('stopAtNonOption'), 'stopAtNonOption');
    let action = null;
    const hasAction = p.has('nonOptionAction');
    if (hasAction) {
      if (!(parser instanceof DefaultParser)) {
        throw new RequestError('bad member: nonOptionAction');
      }
      const a = p.get('nonOptionAction');
      if (a !== null && a !== undefined) {
        if (typeof a !== 'string') {
          throw new RequestError('bad member: nonOptionAction');
        }
        action = NonOptionAction[a];
        if (action === undefined) {
          throw new RequestError('bad member: nonOptionAction');
        }
      }
    }
    const queries = this.member(p, 'queries');
    const mark = this.handled === null ? 0 : this.handled.length;
    const fprops = props;
    const faction = action;
    const parsed = this.guarded(() => {
      if (hasAction) {
        return parser.parseWithOptions(options, fprops, faction, args);
      }
      if (hasProps && hasStop) {
        return parser.parseWithStop(options, args, fprops, stop);
      }
      if (hasProps) {
        return parser.parseWithProperties(options, args, fprops);
      }
      if (hasStop) {
        return parser.parseWithStop(options, args, null, stop);
      }
      return parser.parse(options, args);
    });
    if (!(parsed instanceof CommandLine)) {
      return parsed;
    }
    return this.commandLineResult(parsed, queries, mark);
  }

  /**
   * The result of a parse or a command line: its arguments, its options and the results of its queries.
   *
   * @param {CommandLine} cl the command line
   * @param {Array<Request.Call>} queries the queries
   * @param {number} mark the number of keys a collect handler had received before
   * @returns {Map} the result
   */
  commandLineResult(cl, queries, mark) {
    const results = [];
    for (const q of queries) {
      results.push(this.query(cl, q));
    }
    const m = new Map();
    m.set('args', [...cl.getArgList()]);
    const opts = [];
    for (const o of cl.getOptions()) {
      opts.push(this.compact(o));
    }
    m.set('options', opts);
    m.set('queries', results);
    if (this.handled !== null) {
      m.set('handled', this.handled.slice(mark));
    }
    return m;
  }

  /**
   * The first parameter of a CommandLine query: its declared type and its value.
   */
  static Sel = class Sel {
    type;
    value;

    /**
     * Constructs the selector of a query.
     *
     * @param {string} type the declared type of the selector
     * @param {*} value the value of the selector
     */
    constructor(type, value) {
      this.type = type;
      this.value = value;
    }

    /** The char value of the selector. */
    ch() {
      return this.value;
    }

    /** The string value of the selector. */
    str() {
      return this.value;
    }

    /** The option the selector names. */
    option() {
      return this.value;
    }

    /** The group the selector names. */
    group() {
      return this.value;
    }
  };

  /**
   * Handles one query on a command line.
   *
   * @param {CommandLine} cl the command line
   * @param {Request.Call} c the query
   * @returns {*} the result of the query
   */
  query(cl, c) {
    switch (c.sig) {
      case 'getArgList()':
        c.arity(0);
        return this.guarded(() => [...cl.getArgList()]);
      case 'getArgs()':
        c.arity(0);
        return this.guarded(() => this.stringList(cl.getArgs()));
      case 'getOptions()':
        c.arity(0);
        return this.guarded(() => {
          const out = [];
          for (const o of cl.getOptions()) {
            out.push(this.compact(o));
          }
          return out;
        });
      case 'iterator()':
        c.arity(0);
        return this.guarded(() => {
          const out = [];
          for (let it = cl.iterator(); it.hasNext();) {
            out.push(this.compact(it.next()));
          }
          return out;
        });
      default:
        break;
    }
    const open = c.sig.indexOf('(');
    if (open < 0 || !c.sig.endsWith(')')) {
      throw c.unknown();
    }
    const name = c.sig.substring(0, open);
    const types = c.sig.substring(open + 1, c.sig.length - 1).split(',');
    const seconds = QUERY_OVERLOADS.get(name);
    if (seconds === undefined || types.length > 2) {
      throw c.unknown();
    }
    const t0 = types[0];
    const t1 = types.length === 2 ? types[1] : '';
    if (!(t0 === 'char' || t0 === 'String' || t0 === 'Option' || t0 === 'OptionGroup')
      || !selectorAllowed(name, t0) || (t1 === '' && types.length === 2) || !seconds.includes(t1)) {
      throw c.unknown();
    }
    c.arity(types.length);
    const err = `bad arguments: ${c.sig}`;
    let sel;
    switch (t0) {
      case 'char':
        sel = new Request.Sel(t0, c.c(0));
        break;
      case 'String':
        sel = new Request.Sel(t0, c.s(0));
        break;
      case 'Option':
        sel = new Request.Sel(t0, this.option(c.arg(0)));
        break;
      default:
        sel = new Request.Sel(t0, this.group(c.arg(0)));
        break;
    }
    let second;
    switch (t1) {
      case '':
        second = null;
        break;
      case 'String':
        second = c.s(1);
        break;
      case 'Object':
        second = this.object(c.arg(1), err);
        break;
      case 'Object[]':
        second = this.objects(c.arg(1), err);
        break;
      default:
        if (name === 'getParsedOptionValues') {
          second = this.supplier(c.arg(1), err, v => this.objects(v, err));
        } else if (name === 'getParsedOptionValue') {
          second = this.supplier(c.arg(1), err, v => this.object(v, err));
        } else {
          second = this.supplier(c.arg(1), err, v => {
            if (v !== null && typeof v !== 'string') {
              throw new RequestError(err);
            }
            return v;
          });
        }
        break;
    }
    return this.guarded(() => this.dispatchQuery(cl, name, sel, t1, second));
  }

  /**
   * Dispatches one query on a command line, by its name, its selector and the type of its second parameter.
   *
   * @param {CommandLine} cl the command line
   * @param {string} name the name of the query
   * @param {Request.Sel} sel the selector of the query
   * @param {string} t1 the type of the second parameter of the query
   * @param {*} second the second parameter of the query
   * @returns {*} the result of the query
   */
  dispatchQuery(cl, name, sel, t1, second) {
    const t0 = sel.type;
    switch (name) {
      case 'hasOption':
        return t0 === 'char' ? cl.hasOptionChar(sel.ch()) : t0 === 'String' ? cl.hasOption(sel.str())
          : t0 === 'Option' ? cl.hasOptionOf(sel.option()) : cl.hasOption(sel.group());
      case 'getOptionValues':
        return this.stringList(t0 === 'char' ? cl.getOptionValuesChar(sel.ch())
          : t0 === 'String' ? cl.getOptionValues(sel.str()) : t0 === 'Option' ? cl.getOptionValuesOf(sel.option())
            : cl.getOptionValues(sel.group()));
      case 'getOptionCount':
        return t0 === 'char' ? cl.getOptionCountChar(sel.ch()) : t0 === 'String' ? cl.getOptionCount(sel.str())
          : cl.getOptionCountOf(sel.option());
      case 'getOptionObject':
        return this.obj(t0 === 'char' ? cl.getOptionObject(sel.ch()) : cl.getOptionObject(sel.str()));
      case 'getOptionProperties':
        return this.obj(t0 === 'String' ? cl.getOptionProperties(sel.str())
          : cl.getOptionProperties(sel.option()));
      case 'getOptionValue':
        if (t1 === '') {
          return t0 === 'char' ? cl.getOptionValueChar(sel.ch()) : t0 === 'String' ? cl.getOptionValue(sel.str())
            : t0 === 'Option' ? cl.getOptionValue(sel.option()) : cl.getOptionValue(sel.group());
        }
        if (t1 === 'String') {
          return t0 === 'char' ? cl.getOptionValueCharWithDefault(sel.ch(), second)
            : t0 === 'String' ? cl.getOptionValueWithDefault(sel.str(), second)
              : t0 === 'Option' ? cl.getOptionValueWithDefault(sel.option(), second)
                : cl.getOptionValueWithDefault(sel.group(), second);
        }
        return t0 === 'char' ? cl.getOptionValueCharWithSupplier(sel.ch(), second)
          : t0 === 'String' ? cl.getOptionValueWithSupplier(sel.str(), second)
            : t0 === 'Option' ? cl.getOptionValueWithSupplier(sel.option(), second)
              : cl.getOptionValueWithSupplier(sel.group(), second);
      case 'getParsedOptionValue':
        if (t1 === '') {
          return this.obj(t0 === 'char' ? cl.getParsedOptionValueChar(sel.ch())
            : t0 === 'String' ? cl.getParsedOptionValue(sel.str())
              : t0 === 'Option' ? cl.getParsedOptionValueOf(sel.option())
                : cl.getParsedOptionValue(sel.group()));
        }
        if (t1 === 'Object') {
          return this.obj(t0 === 'char' ? cl.getParsedOptionValueCharWithDefault(sel.ch(), second)
            : t0 === 'String' ? cl.getParsedOptionValueWithDefault(sel.str(), second)
              : t0 === 'Option' ? cl.getParsedOptionValueWithDefault(sel.option(), second)
                : cl.getParsedOptionValueWithDefault(sel.group(), second));
        }
        return this.obj(t0 === 'char' ? cl.getParsedOptionValueCharWithSupplier(sel.ch(), second)
          : t0 === 'String' ? cl.getParsedOptionValueWithSupplier(sel.str(), second)
            : t0 === 'Option' ? cl.getParsedOptionValueWithSupplier(sel.option(), second)
              : cl.getParsedOptionValueWithSupplier(sel.group(), second));
      case 'getParsedOptionValues':
        if (t1 === '') {
          return this.obj(t0 === 'char' ? cl.getParsedOptionValuesChar(sel.ch())
            : t0 === 'String' ? cl.getParsedOptionValues(sel.str())
              : t0 === 'Option' ? cl.getParsedOptionValuesOf(sel.option())
                : cl.getParsedOptionValues(sel.group()));
        }
        if (t1 === 'Object[]') {
          return this.obj(t0 === 'char' ? cl.getParsedOptionValuesCharWithDefault(sel.ch(), second)
            : t0 === 'String' ? cl.getParsedOptionValuesWithDefault(sel.str(), second)
              : t0 === 'Option' ? cl.getParsedOptionValuesWithDefault(sel.option(), second)
                : cl.getParsedOptionValuesWithDefault(sel.group(), second));
        }
        return this.obj(t0 === 'char' ? cl.getParsedOptionValuesCharWithSupplier(sel.ch(), second)
          : t0 === 'String' ? cl.getParsedOptionValuesWithSupplier(sel.str(), second)
            : t0 === 'Option' ? cl.getParsedOptionValuesOfWithSupplier(sel.option(), second)
              : cl.getParsedOptionValuesWithSupplier(sel.group(), second));
      default:
        throw new Error(`cannot dispatch ${name}`);
    }
  }

  // ---- commandLine

  /**
   * Handles a commandLine request: the builder calls and the queries it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  commandLineOp(req) {
    const b = new CommandLineBuilder();
    for (const c of this.member(req, 'builder')) {
      switch (c.sig) {
        case 'addArg(String)':
          c.arity(1);
          b.addArg(c.s(0));
          break;
        case 'addOption(Option)':
          c.arity(1);
          b.addOption(this.option(c.arg(0)));
          break;
        case 'setDeprecatedHandler(Consumer)':
          c.arity(1);
          b.setDeprecatedHandler(this.handler(c.arg(0), `bad arguments: ${c.sig}`));
          break;
        default:
          throw c.unknown();
      }
    }
    const terminal = req.has('terminal') ? req.get('terminal') : 'get';
    let cl;
    if (terminal === 'get') {
      cl = b.get();
    } else if (terminal === 'build') {
      cl = b.build();
    } else {
      throw new RequestError('bad member: terminal');
    }
    return this.commandLineResult(cl, this.member(req, 'queries'), 0);
  }

  // ---- option

  /**
   * Handles an option request: the option and the calls it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  optionOp(req) {
    const o = this.option(req.get('option'));
    if (o === null || o === undefined) {
      throw new RequestError('bad member: option');
    }
    const out = [];
    for (const c of this.member(req, 'calls')) {
      out.push(this.optionCall(o, c));
    }
    return this.results(out);
  }

  /**
   * Handles one call on an option.
   *
   * @param {Option} o the option
   * @param {Request.Call} c the call
   * @returns {*} the result of the call
   */
  optionCall(o, c) {
    switch (c.sig) {
      case 'addValue(String)':
        c.arity(1);
        return this.guarded(() => {
          o.addValue(c.s(0));
          return null;
        });
      case 'clone()':
        c.arity(0);
        return this.guarded(() => this.optView(o.clone()));
      case 'equals(Option)': {
        c.arity(1);
        const other = this.option(c.arg(0));
        return this.guarded(() => o.equals(other));
      }
      case 'equals(String)':
        c.arity(1);
        return this.guarded(() => o.equals(c.s(0)));
      case 'getArgName()':
        c.arity(0);
        return this.guarded(() => o.getArgName());
      case 'getArgs()':
        c.arity(0);
        return this.guarded(() => o.getArgs());
      case 'getConverter(String)':
        c.arity(1);
        return this.guarded(() => this.obj(o.getConverter().apply(c.s(0))));
      case 'getDeprecated()':
        c.arity(0);
        return this.guarded(() => this.depView(o.getDeprecated()));
      case 'getDescription()':
        c.arity(0);
        return this.guarded(() => o.getDescription());
      case 'getId()':
        c.arity(0);
        return this.guarded(() => o.getId());
      case 'getKey()':
        c.arity(0);
        return this.guarded(() => o.getKey());
      case 'getLongOpt()':
        c.arity(0);
        return this.guarded(() => o.getLongOpt());
      case 'getOpt()':
        c.arity(0);
        return this.guarded(() => o.getOpt());
      case 'getSince()':
        c.arity(0);
        return this.guarded(() => o.getSince());
      case 'getType()':
        c.arity(0);
        return this.guarded(() => this.obj(o.getType()));
      case 'getValue()':
        c.arity(0);
        return this.guarded(() => o.getValue());
      case 'getValue(int)':
        c.arity(1);
        return this.guarded(() => o.getValue(c.i(0)));
      case 'getValue(String)':
        c.arity(1);
        return this.guarded(() => o.getValueOrDefault(c.s(0)));
      case 'getValueSeparator()':
        c.arity(0);
        return this.guarded(() => stringOf(o.getValueSeparator()));
      case 'getValues()':
        c.arity(0);
        return this.guarded(() => this.stringList(o.getValues()));
      case 'getValuesList()':
        c.arity(0);
        return this.guarded(() => [...o.getValuesList()]);
      case 'hasArg()':
        c.arity(0);
        return this.guarded(() => o.hasArg());
      case 'hasArgName()':
        c.arity(0);
        return this.guarded(() => o.hasArgName());
      case 'hasArgs()':
        c.arity(0);
        return this.guarded(() => o.hasArgs());
      case 'hasLongOpt()':
        c.arity(0);
        return this.guarded(() => o.hasLongOpt());
      case 'hasOptionalArg()':
        c.arity(0);
        return this.guarded(() => o.hasOptionalArg());
      case 'hasValueSeparator()':
        c.arity(0);
        return this.guarded(() => o.hasValueSeparator());
      case 'hashCode()':
        c.arity(0);
        return this.guarded(() => o.hashCode());
      case 'isDeprecated()':
        c.arity(0);
        return this.guarded(() => o.isDeprecated());
      case 'isRequired()':
        c.arity(0);
        return this.guarded(() => o.isRequired());
      case 'toString()':
        c.arity(0);
        return this.guarded(() => o.toString());
      default:
        if (this.setter(o, c)) {
          return null;
        }
        throw c.unknown();
    }
  }

  // ---- options

  /**
   * Handles an options request: the set of options and the calls it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  optionsOp(req) {
    const options = this.options(req.has('options') ? req.get('options') : []);
    const out = [];
    for (const c of this.member(req, 'calls')) {
      out.push(this.optionsCall(options, c));
    }
    return this.results(out);
  }

  /**
   * Handles one call on a set of options.
   *
   * @param {Options} options the options
   * @param {Request.Call} c the call
   * @returns {*} the result of the call
   */
  optionsCall(options, c) {
    switch (c.sig) {
      case 'addOption(Option)': {
        c.arity(1);
        const option = this.option(c.arg(0));
        return this.guarded(() => {
          options.addOption(option);
          return null;
        });
      }
      case 'addOption(String,String)':
        c.arity(2);
        return this.guarded(() => {
          options.addOption(c.s(0), c.s(1));
          return null;
        });
      case 'addOption(String,boolean,String)':
        c.arity(3);
        return this.guarded(() => {
          options.addOption(c.s(0), c.b(1), c.s(2));
          return null;
        });
      case 'addOption(String,String,boolean,String)':
      case 'addRequiredOption(String,String,boolean,String)': {
        c.arity(4);
        const required = c.sig.startsWith('addRequired');
        return this.guarded(() => {
          if (required) {
            options.addRequiredOption(c.s(0), c.s(1), c.b(2), c.s(3));
          } else {
            options.addOption(c.s(0), c.s(1), c.b(2), c.s(3));
          }
          return null;
        });
      }
      case 'addOptionGroup(OptionGroup)': {
        c.arity(1);
        const group = this.group(c.arg(0));
        return this.guarded(() => {
          options.addOptionGroup(group);
          return null;
        });
      }
      case 'addOptions(Options)': {
        c.arity(1);
        const added = this.options(c.arg(0));
        return this.guarded(() => {
          options.addOptions(added);
          return null;
        });
      }
      case 'getMatchingOptions(String)':
        c.arity(1);
        return this.guarded(() => [...options.getMatchingOptions(c.s(0))]);
      case 'getOption(String)':
        c.arity(1);
        return this.guarded(() => this.optView(options.getOption(c.s(0))));
      case 'getOptionGroup(Option)': {
        c.arity(1);
        const option = this.option(c.arg(0));
        return this.guarded(() => this.groupView(options.getOptionGroup(option)));
      }
      case 'getOptions()':
        c.arity(0);
        return this.guarded(() => this.optViews(options.getOptions()));
      case 'getRequiredOptions()':
        c.arity(0);
        return this.guarded(() => this.requiredView(options.getRequiredOptions()));
      case 'hasLongOption(String)':
        c.arity(1);
        return this.guarded(() => options.hasLongOption(c.s(0)));
      case 'hasOption(String)':
        c.arity(1);
        return this.guarded(() => options.hasOption(c.s(0)));
      case 'hasShortOption(String)':
        c.arity(1);
        return this.guarded(() => options.hasShortOption(c.s(0)));
      case 'toString()':
        c.arity(0);
        return this.guarded(() => options.toString());
      default:
        throw c.unknown();
    }
  }

  // ---- group

  /**
   * Handles a group request: the group and the calls it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  groupOp(req) {
    const g = this.group(req.get('group'));
    if (g === null || g === undefined) {
      throw new RequestError('bad member: group');
    }
    const out = [];
    for (const c of this.member(req, 'calls')) {
      switch (c.sig) {
        case 'addOption(Option)': {
          c.arity(1);
          const option = this.option(c.arg(0));
          out.push(this.guarded(() => {
            g.addOption(option);
            return null;
          }));
          break;
        }
        case 'setRequired(boolean)':
          c.arity(1);
          out.push(this.guarded(() => {
            g.setRequired(c.b(0));
            return null;
          }));
          break;
        case 'setSelected(Option)': {
          c.arity(1);
          const option = this.option(c.arg(0));
          out.push(this.guarded(() => {
            g.setSelected(option);
            return null;
          }));
          break;
        }
        case 'getNames()':
          c.arity(0);
          out.push(this.guarded(() => [...g.getNames()]));
          break;
        case 'getOptions()':
          c.arity(0);
          out.push(this.guarded(() => this.optViews(g.getOptions())));
          break;
        case 'getSelected()':
          c.arity(0);
          out.push(this.guarded(() => g.getSelected()));
          break;
        case 'isRequired()':
          c.arity(0);
          out.push(this.guarded(() => g.isRequired()));
          break;
        case 'isSelected()':
          c.arity(0);
          out.push(this.guarded(() => g.isSelected()));
          break;
        case 'toString()':
          c.arity(0);
          out.push(this.guarded(() => g.toString()));
          break;
        default:
          throw c.unknown();
      }
    }
    return this.results(out);
  }

  // ---- pattern

  /**
   * Handles a pattern request: the calls it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  patternOp(req) {
    const out = [];
    for (const c of this.member(req, 'calls')) {
      switch (c.sig) {
        case 'parsePattern(String)':
          c.arity(1);
          out.push(this.guarded(() => this.optionsView(parsePattern(c.s(0)))));
          break;
        case 'getValueType(char)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(getValueType(c.c(0)))));
          break;
        case 'getValueClass(char)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(getValueClass(c.c(0)))));
          break;
        case 'isValueCode(char)':
          c.arity(1);
          out.push(this.guarded(() => isValueCode(c.c(0))));
          break;
        default:
          throw c.unknown();
      }
    }
    return this.results(out);
  }

  // ---- convert

  /**
   * Handles a convert request: the calls it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  convertOp(req) {
    const out = [];
    for (const c of this.member(req, 'calls')) {
      switch (c.sig) {
        case 'createValue(String,Class)':
        case 'createValue(String,Object)': {
          c.arity(2);
          const value = c.s(0);
          const type = this.type(c.arg(1), `bad arguments: ${c.sig}`);
          out.push(this.guarded(() => this.obj(createValue(value, type))));
          break;
        }
        case 'createNumber(String)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(createNumber(c.s(0)))));
          break;
        case 'createFile(String)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(createFile(c.s(0)))));
          break;
        case 'createFiles(String)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(createFiles(c.s(0)))));
          break;
        case 'createURL(String)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(createURL(c.s(0)))));
          break;
        case 'createDate(String)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(createDate(c.s(0)))));
          break;
        case 'createClass(String)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(createClass(c.s(0)))));
          break;
        case 'createObject(String)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(createObject(c.s(0)))));
          break;
        case 'openFile(String)':
          c.arity(1);
          out.push(this.guarded(() => this.obj(openFile(c.s(0)))));
          break;
        case 'getConverter(Class,String)': {
          c.arity(2);
          const type = this.type(c.arg(0), `bad arguments: ${c.sig}`);
          const value = c.s(1);
          out.push(this.guarded(() => this.obj(getDefault().getConverter(type).apply(value))));
          break;
        }
        case 'apply(Converter,String)': {
          c.arity(2);
          const conv = this.converter(c.arg(0), `bad arguments: ${c.sig}`);
          if (conv === null) {
            throw c.badArgs();
          }
          out.push(this.guarded(() => this.obj(conv.apply(c.s(1)))));
          break;
        }
        case 'newTypeHandler(Map,Class,String)': {
          c.arity(3);
          const map = new Map();
          for (const e of this.listArg(c.arg(0), c)) {
            const kv = this.listArg(e, c);
            if (kv.length !== 2) {
              throw c.badArgs();
            }
            map.set(this.type(kv[0], `bad arguments: ${c.sig}`),
              this.converter(kv[1], `bad arguments: ${c.sig}`));
          }
          const t = this.type(c.arg(1), `bad arguments: ${c.sig}`);
          out.push(this.guarded(() => this.obj(new TypeHandler(map).getConverter(t).apply(c.s(2)))));
          break;
        }
        default:
          throw c.unknown();
      }
    }
    return this.results(out);
  }

  // ---- deprecated HelpFormatter

  /**
   * Handles a helpFormatter request: the deprecated formatter, the builder it names and its calls.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  helpFormatterOp(req) {
    let hf;
    let writer = null;
    if (req.has('builder')) {
      const b = map(req.get('builder'), 'builder');
      const builder = DeprecatedHelpFormatter.builder();
      if (b.has('printWriter')) {
        if (bool(b.get('printWriter'), 'printWriter')) {
          writer = stringWriter();
          builder.setPrintWriter(printWriter(writer));
        }
      }
      if (b.has('showDeprecated')) {
        const v = b.get('showDeprecated');
        if (typeof v === 'boolean') {
          builder.setShowDeprecatedWithBoolean(v);
        } else {
          builder.setShowDeprecated(this.deprecatedFormat(v, 'bad member: showDeprecated'));
        }
      }
      if (b.has('showSince')) {
        builder.setShowSince(bool(b.get('showSince'), 'showSince'));
      }
      hf = builder.get();
    } else {
      hf = new DeprecatedHelpFormatter();
    }
    const out = [];
    for (const c of this.member(req, 'calls')) {
      out.push(this.helpFormatterCall(hf, c));
    }
    const m = this.results(out);
    if (writer !== null) {
      m.set('writer', writer.toString());
    }
    return m;
  }

  /**
   * Runs a call that takes a print writer, and answers the text the call wrote to it.
   *
   * @param {function(Object): void} body the call
   * @returns {*} the text the call wrote, or the error response of the call
   */
  printed(body) {
    const writer = stringWriter();
    const pw = printWriter(writer);
    const r = this.guarded(() => {
      body(pw);
      return null;
    });
    pw.flush();
    if (r !== null && r !== undefined) {
      return r;
    }
    return writer.toString();
  }

  /**
   * Handles one call on the deprecated help formatter.
   *
   * @param {DeprecatedHelpFormatter} hf the formatter
   * @param {Request.Call} c the call
   * @returns {*} the result of the call
   */
  helpFormatterCall(hf, c) {
    switch (c.sig) {
      case 'printHelp(String,Options)': {
        c.arity(2);
        const cmd = c.s(0);
        const options = this.options(c.arg(1));
        return this.guarded(() => {
          hf.printHelp(cmd, options);
          return null;
        });
      }
      case 'printHelp(String,Options,boolean)': {
        c.arity(3);
        const cmd = c.s(0);
        const options = this.options(c.arg(1));
        const auto = c.b(2);
        return this.guarded(() => {
          hf.printHelpWithAutoUsage(cmd, options, auto);
          return null;
        });
      }
      case 'printHelp(String,String,Options,String)': {
        c.arity(4);
        const cmd = c.s(0);
        const header = c.s(1);
        const options = this.options(c.arg(2));
        const footer = c.s(3);
        return this.guarded(() => {
          hf.printHelpWithHeader(cmd, header, options, footer);
          return null;
        });
      }
      case 'printHelp(String,String,Options,String,boolean)': {
        c.arity(5);
        const cmd = c.s(0);
        const header = c.s(1);
        const options = this.options(c.arg(2));
        const footer = c.s(3);
        const auto = c.b(4);
        return this.guarded(() => {
          hf.printHelpWithHeaderAndAutoUsage(cmd, header, options, footer, auto);
          return null;
        });
      }
      case 'printHelp(int,String,String,Options,String)': {
        c.arity(5);
        const width = c.i(0);
        const cmd = c.s(1);
        const header = c.s(2);
        const options = this.options(c.arg(3));
        const footer = c.s(4);
        return this.guarded(() => {
          hf.printHelpWithWidth(width, cmd, header, options, footer);
          return null;
        });
      }
      case 'printHelp(int,String,String,Options,String,boolean)': {
        c.arity(6);
        const width = c.i(0);
        const cmd = c.s(1);
        const header = c.s(2);
        const options = this.options(c.arg(3));
        const footer = c.s(4);
        const auto = c.b(5);
        return this.guarded(() => {
          hf.printHelpWithWidthAndAutoUsage(width, cmd, header, options, footer, auto);
          return null;
        });
      }
      case 'printHelp(PrintWriter,int,String,String,Options,int,int,String)': {
        c.arity(7);
        const width = c.i(0);
        const cmd = c.s(1);
        const header = c.s(2);
        const options = this.options(c.arg(3));
        const left = c.i(4);
        const desc = c.i(5);
        const footer = c.s(6);
        return this.printed(pw => hf.printHelpToWriter(pw, width, cmd, header, options, left, desc, footer));
      }
      case 'printHelp(PrintWriter,int,String,String,Options,int,int,String,boolean)': {
        c.arity(8);
        const width = c.i(0);
        const cmd = c.s(1);
        const header = c.s(2);
        const options = this.options(c.arg(3));
        const left = c.i(4);
        const desc = c.i(5);
        const footer = c.s(6);
        const auto = c.b(7);
        return this.printed(pw =>
          hf.printHelpToWriterWithAutoUsage(pw, width, cmd, header, options, left, desc, footer, auto));
      }
      case 'printOptions(PrintWriter,int,Options,int,int)': {
        c.arity(4);
        const width = c.i(0);
        const options = this.options(c.arg(1));
        const left = c.i(2);
        const desc = c.i(3);
        return this.printed(pw => hf.printOptions(pw, width, options, left, desc));
      }
      case 'printUsage(PrintWriter,int,String)': {
        c.arity(2);
        const width = c.i(0);
        const cmd = c.s(1);
        return this.printed(pw => hf.printUsage(pw, width, cmd));
      }
      case 'printUsage(PrintWriter,int,String,Options)': {
        c.arity(3);
        const width = c.i(0);
        const cmd = c.s(1);
        const options = this.options(c.arg(2));
        return this.printed(pw => hf.printUsageWithOptions(pw, width, cmd, options));
      }
      case 'printWrapped(PrintWriter,int,int,String)': {
        c.arity(3);
        const width = c.i(0);
        const tab = c.i(1);
        const text = c.s(2);
        return this.printed(pw => hf.printWrappedWithTabStop(pw, width, tab, text));
      }
      case 'printWrapped(PrintWriter,int,String)': {
        c.arity(2);
        const width = c.i(0);
        const text = c.s(1);
        return this.printed(pw => hf.printWrappedToWriter(pw, width, text));
      }
      case 'renderOptions(StringBuffer,int,Options,int,int)': {
        c.arity(5);
        const sb = stringBuffer(this.nonNull(c.s(0), c));
        const width = c.i(1);
        const options = this.options(c.arg(2));
        const left = c.i(3);
        const desc = c.i(4);
        const r = this.guarded(() => {
          hf.renderOptions(sb, width, options, left, desc);
          return null;
        });
        return r !== null && r !== undefined ? r : sb.toString();
      }
      case 'renderWrappedText(StringBuffer,int,int,String)': {
        c.arity(4);
        const sb = stringBuffer(this.nonNull(c.s(0), c));
        const r = this.guarded(() => {
          hf.renderWrappedText(sb, c.i(1), c.i(2), c.s(3));
          return null;
        });
        return r !== null && r !== undefined ? r : sb.toString();
      }
      case 'findWrapPos(String,int,int)':
        c.arity(3);
        return this.guarded(() => hf.findWrapPos(c.s(0), c.i(1), c.i(2)));
      case 'rtrim(String)':
        c.arity(1);
        return this.guarded(() => hf.rtrim(c.s(0)));
      case 'createPadding(int)':
        c.arity(1);
        return this.guarded(() => hf.createPadding(c.i(0)));
      case 'getDescription(Option)': {
        c.arity(1);
        const option = this.option(c.arg(0));
        return this.guarded(() => deprecatedGetDescription(option));
      }
      case 'getArgName()':
        c.arity(0);
        return this.guarded(() => hf.getArgName());
      case 'getDescPadding()':
        c.arity(0);
        return this.guarded(() => hf.getDescPadding());
      case 'getLeftPadding()':
        c.arity(0);
        return this.guarded(() => hf.getLeftPadding());
      case 'getLongOptPrefix()':
        c.arity(0);
        return this.guarded(() => hf.getLongOptPrefix());
      case 'getLongOptSeparator()':
        c.arity(0);
        return this.guarded(() => hf.getLongOptSeparator());
      case 'getNewLine()':
        c.arity(0);
        return this.guarded(() => hf.getNewLine());
      case 'getOptPrefix()':
        c.arity(0);
        return this.guarded(() => hf.getOptPrefix());
      case 'getSyntaxPrefix()':
        c.arity(0);
        return this.guarded(() => hf.getSyntaxPrefix());
      case 'getWidth()':
        c.arity(0);
        return this.guarded(() => hf.getWidth());
      case 'getOptionComparator()':
        c.arity(0);
        return this.guarded(() => hf.getOptionComparator() === null ? null : true);
      case 'setArgName(String)':
        c.arity(1);
        return this.guarded(() => {
          hf.setArgName(c.s(0));
          return null;
        });
      case 'setDescPadding(int)':
        c.arity(1);
        return this.guarded(() => {
          hf.setDescPadding(c.i(0));
          return null;
        });
      case 'setLeftPadding(int)':
        c.arity(1);
        return this.guarded(() => {
          hf.setLeftPadding(c.i(0));
          return null;
        });
      case 'setLongOptPrefix(String)':
        c.arity(1);
        return this.guarded(() => {
          hf.setLongOptPrefix(c.s(0));
          return null;
        });
      case 'setLongOptSeparator(String)':
        c.arity(1);
        return this.guarded(() => {
          hf.setLongOptSeparator(c.s(0));
          return null;
        });
      case 'setNewLine(String)':
        c.arity(1);
        return this.guarded(() => {
          hf.setNewLine(c.s(0));
          return null;
        });
      case 'setOptPrefix(String)':
        c.arity(1);
        return this.guarded(() => {
          hf.setOptPrefix(c.s(0));
          return null;
        });
      case 'setSyntaxPrefix(String)':
        c.arity(1);
        return this.guarded(() => {
          hf.setSyntaxPrefix(c.s(0));
          return null;
        });
      case 'setWidth(int)':
        c.arity(1);
        return this.guarded(() => {
          hf.setWidth(c.i(0));
          return null;
        });
      case 'setOptionComparator(Comparator)': {
        c.arity(1);
        const comparator = this.comparator(c.arg(0), `bad arguments: ${c.sig}`);
        return this.guarded(() => {
          hf.setOptionComparator(comparator);
          return null;
        });
      }
      default:
        throw c.unknown();
    }
  }

  /**
   * The string buffer a call's argument names, which must not be {@code null}.
   *
   * @param {string|null} s the string
   * @param {Request.Call} c the call
   * @returns {string} the string
   */
  nonNull(s, c) {
    if (s === null || s === undefined) {
      throw c.badArgs();
    }
    return s;
  }

  // ---- help.HelpFormatter

  /**
   * Handles a help request: the help formatter, the builder it names and its calls.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  helpOp(req) {
    const b = req.has('builder') ? map(req.get('builder'), 'builder') : new Map();
    let text = null;
    const builder = new HelpBuilder();
    if (b.has('comparator')) {
      builder.setComparator(this.comparator(b.get('comparator'), 'bad member: comparator'));
    }
    if (b.has('helpAppendable')) {
      const a = b.get('helpAppendable');
      if (a === null || a === undefined) {
        builder.setHelpAppendable(null);
      } else {
        text = stringWriter();
        builder.setHelpAppendable(this.appendable(a, text, 'bad member: helpAppendable'));
      }
    }
    if (b.has('optionFormatBuilder')) {
      const v = b.get('optionFormatBuilder');
      builder.setOptionFormatBuilder(v === null || v === undefined ? null
        : this.formatBuilder(new OptionFormatterBuilder(), this.calls(v, 'optionFormatBuilder')));
    }
    if (b.has('optionGroupSeparator')) {
      builder.setOptionGroupSeparator(str(b.get('optionGroupSeparator'), 'optionGroupSeparator'));
    }
    if (b.has('showSince')) {
      builder.setShowSince(bool(b.get('showSince'), 'showSince'));
    }
    let hf;
    try {
      hf = builder.get();
    } catch (e) {
      throw new Wrapped(e);
    }
    const out = [];
    for (const c of this.member(req, 'calls')) {
      out.push(this.helpCall(hf, c));
    }
    const m = this.results(out);
    if (text !== null) {
      m.set('text', text.toString());
    }
    return m;
  }

  /**
   * Makes the calls a request names on the builder of a formatter of an option.
   *
   * @param {OptionFormatterBuilder} b the builder
   * @param {Array<Request.Call>} calls the calls
   * @returns {OptionFormatterBuilder} the builder
   */
  formatBuilder(b, calls) {
    for (const c of calls) {
      switch (c.sig) {
        case 'setArgumentNameDelimiters(String,String)':
          c.arity(2);
          b.setArgumentNameDelimiters(c.s(0), c.s(1));
          break;
        case 'setDefaultArgName(String)':
          c.arity(1);
          b.setDefaultArgName(c.s(0));
          break;
        case 'setDeprecatedFormatFunction(Function)':
          c.arity(1);
          b.setDeprecatedFormatFunction(this.deprecatedFormat(c.arg(0), `bad arguments: ${c.sig}`));
          break;
        case 'setLongOptPrefix(String)':
          c.arity(1);
          b.setLongOptPrefix(c.s(0));
          break;
        case 'setOptArgSeparator(String)':
          c.arity(1);
          b.setOptArgSeparator(c.s(0));
          break;
        case 'setOptionalDelimiters(String,String)':
          c.arity(2);
          b.setOptionalDelimiters(c.s(0), c.s(1));
          break;
        case 'setOptPrefix(String)':
          c.arity(1);
          b.setOptPrefix(c.s(0));
          break;
        case 'setOptSeparator(String)':
          c.arity(1);
          b.setOptSeparator(c.s(0));
          break;
        case 'setSyntaxFormatFunction(BiFunction)':
          c.arity(1);
          b.setSyntaxFormatFunction(this.syntaxFormat(c.arg(0), `bad arguments: ${c.sig}`));
          break;
        default:
          throw c.unknown();
      }
    }
    return b;
  }

  /**
   * Handles one call on the help formatter of the help package.
   *
   * @param {HelpFormatter} hf the formatter
   * @param {Request.Call} c the call
   * @returns {*} the result of the call
   */
  helpCall(hf, c) {
    switch (c.sig) {
      case 'printHelp(String,String,Options,String,boolean)': {
        c.arity(5);
        const cmd = c.s(0);
        const header = c.s(1);
        const options = this.options(c.arg(2));
        const footer = c.s(3);
        const auto = c.b(4);
        return this.guarded(() => {
          hf.printHelpWithOptions(cmd, header, options, footer, auto);
          return null;
        });
      }
      case 'printHelp(String,String,Iterable,String,boolean)': {
        c.arity(5);
        const cmd = c.s(0);
        const header = c.s(1);
        const optionList = this.optionList(c.arg(2), c);
        const footer = c.s(3);
        const auto = c.b(4);
        return this.guarded(() => {
          hf.printHelp(cmd, header, optionList, footer, auto);
          return null;
        });
      }
      case 'printOptions(Options)': {
        c.arity(1);
        const options = this.options(c.arg(0));
        return this.guarded(() => {
          hf.printOptions(options);
          return null;
        });
      }
      case 'printOptions(Iterable)': {
        c.arity(1);
        const optionList = this.optionList(c.arg(0), c);
        return this.guarded(() => {
          hf.printOptions(optionList);
          return null;
        });
      }
      case 'printOptions(TableDefinition)': {
        c.arity(1);
        const table = this.table(c.arg(0), `bad arguments: ${c.sig}`);
        return this.guarded(() => {
          hf.printOptionsFromTable(table);
          return null;
        });
      }
      case 'sort(Options)': {
        c.arity(1);
        const options = c.arg(0) === null || c.arg(0) === undefined ? null : this.options(c.arg(0));
        return this.guarded(() => this.optViews(hf.sort(options)));
      }
      case 'sort(Iterable)': {
        c.arity(1);
        const optionList = c.arg(0) === null || c.arg(0) === undefined ? null : this.optionList(c.arg(0), c);
        return this.guarded(() => this.optViews(hf.sort(optionList)));
      }
      case 'toArgName(String)': {
        c.arity(1);
        const argName = c.s(0);
        return this.guarded(() => hf.toArgName(argName));
      }
      case 'toSyntaxOptions(Options)': {
        c.arity(1);
        const options = this.options(c.arg(0));
        return this.guarded(() => hf.toSyntaxOptionsOfOptions(options));
      }
      case 'toSyntaxOptions(Iterable)': {
        c.arity(1);
        const optionList = this.optionList(c.arg(0), c);
        return this.guarded(() => hf.toSyntaxOptions(optionList));
      }
      case 'toSyntaxOptions(OptionGroup)': {
        c.arity(1);
        const group = this.group(c.arg(0));
        return this.guarded(() => hf.toSyntaxOptionsOfGroup(group));
      }
      case 'getOptionFormatter(Option)': {
        c.arity(1);
        const option = this.option(c.arg(0));
        return this.guarded(() => this.formatterView(hf.getOptionFormatter(option)));
      }
      case 'getSyntaxPrefix()':
        c.arity(0);
        return this.guarded(() => hf.getSyntaxPrefix());
      case 'setSyntaxPrefix(String)': {
        c.arity(1);
        const prefix = c.s(0);
        return this.guarded(() => {
          hf.setSyntaxPrefix(prefix);
          return null;
        });
      }
      case 'getTableDefinition(Iterable)': {
        c.arity(1);
        const optionList = this.optionList(c.arg(0), c);
        return this.guarded(() => this.tableView(hf.getTableDefinition(optionList)));
      }
      default:
        throw c.unknown();
    }
  }

  // ---- OptionFormatter

  /**
   * Handles an optionFormatter request: the option, the builder and the calls it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  optionFormatterOp(req) {
    const option = this.option(req.get('option'));
    let last = null;
    let f;
    try {
      if (req.has('builder')) {
        last = this.formatBuilder(new OptionFormatterBuilder(), this.calls(req.get('builder'), 'builder'));
        f = last.build(option);
      } else {
        f = OptionFormatter.from(option);
      }
      if (req.has('copy')) {
        last = this.formatBuilder(new OptionFormatterBuilder(f), this.calls(req.get('copy'), 'copy'));
        f = last.build(option);
      }
    } catch (e) {
      if (e instanceof RequestError) {
        throw e;
      }
      throw new Wrapped(e);
    }
    const formatter = f;
    const builder = last !== null ? last : new OptionFormatterBuilder();
    const out = [];
    for (const c of this.member(req, 'calls')) {
      switch (c.sig) {
        case 'getArgName()':
          c.arity(0);
          out.push(this.guarded(() => formatter.getArgName()));
          break;
        case 'getBothOpt()':
          c.arity(0);
          out.push(this.guarded(() => formatter.getBothOpt()));
          break;
        case 'getDescription()':
          c.arity(0);
          out.push(this.guarded(() => formatter.getDescription()));
          break;
        case 'getLongOpt()':
          c.arity(0);
          out.push(this.guarded(() => formatter.getLongOpt()));
          break;
        case 'getOpt()':
          c.arity(0);
          out.push(this.guarded(() => formatter.getOpt()));
          break;
        case 'getSince()':
          c.arity(0);
          out.push(this.guarded(() => formatter.getSince()));
          break;
        case 'isRequired()':
          c.arity(0);
          out.push(this.guarded(() => formatter.isRequired()));
          break;
        case 'toOptional(String)':
          c.arity(1);
          out.push(this.guarded(() => formatter.toOptional(c.s(0))));
          break;
        case 'toSyntaxOption()':
          c.arity(0);
          out.push(this.guarded(() => formatter.toSyntaxOption()));
          break;
        case 'toSyntaxOption(boolean)':
          c.arity(1);
          out.push(this.guarded(() => formatter.toSyntaxOptionWith(c.b(0))));
          break;
        case 'toArgName(String)':
          c.arity(1);
          out.push(this.guarded(() => builder.toArgName(c.s(0))));
          break;
        default:
          throw c.unknown();
      }
    }
    return this.results(out);
  }

  // ---- TextHelpAppendable

  /**
   * Handles a textHelp request: the appendable and the calls it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  textHelpOp(req) {
    const text = stringWriter();
    const a = this.appendable(req.has('appendable') ? req.get('appendable') : new Map(), text,
      'bad member: appendable');
    const out = [];
    for (const c of this.member(req, 'calls')) {
      out.push(this.textHelpCall(a, c));
    }
    const m = this.results(out);
    m.set('text', text.toString());
    return m;
  }

  /**
   * Handles one call on the appendable the help output writes to.
   *
   * @param {ProbeAppendable} a the appendable
   * @param {Request.Call} c the call
   * @returns {*} the result of the call
   */
  textHelpCall(a, c) {
    switch (c.sig) {
      case 'appendHeader(int,CharSequence)':
        c.arity(2);
        return this.guarded(() => {
          a.appendHeader(c.i(0), c.s(1));
          return null;
        });
      case 'appendList(boolean,Collection)':
        c.arity(2);
        return this.guarded(() => {
          a.appendList(c.b(0), c.arg(1) === null || c.arg(1) === undefined ? null : c.strs(1));
          return null;
        });
      case 'appendParagraph(CharSequence)':
        c.arity(1);
        return this.guarded(() => {
          a.appendParagraph(c.s(0));
          return null;
        });
      case 'appendTable(TableDefinition)': {
        c.arity(1);
        const table = this.table(c.arg(0), `bad arguments: ${c.sig}`);
        return this.guarded(() => {
          a.appendTable(table);
          return null;
        });
      }
      case 'appendTitle(CharSequence)':
        c.arity(1);
        return this.guarded(() => {
          a.appendTitle(c.s(0));
          return null;
        });
      case 'appendFormat(String,Object...)':
      case 'appendParagraphFormat(String,Object...)': {
        c.arity(2);
        const fmt = c.s(0);
        if (c.arg(1) === null || c.arg(1) === undefined) {
          throw c.badArgs();
        }
        const args = this.objects(c.arg(1), `bad arguments: ${c.sig}`);
        const paragraph = c.sig.startsWith('appendParagraphFormat');
        return this.guarded(() => {
          if (paragraph) {
            a.appendParagraphFormat(fmt, args);
          } else {
            a.appendFormat(fmt, args);
          }
          return null;
        });
      }
      case 'printWrapped(String)':
        c.arity(1);
        return this.guarded(() => {
          a.printWrapped(c.s(0));
          return null;
        });
      case 'printWrapped(String,TextStyle)': {
        c.arity(2);
        const text = c.s(0);
        const style = this.styleBuilder(c.arg(1), `bad arguments: ${c.sig}`).get();
        return this.guarded(() => {
          a.printWrappedWithStyle(text, style);
          return null;
        });
      }
      case 'append(char)':
        c.arity(1);
        return this.guarded(() => {
          a.append(c.c(0));
          return null;
        });
      case 'append(CharSequence)':
        c.arity(1);
        return this.guarded(() => {
          a.appendText(c.s(0));
          return null;
        });
      case 'append(CharSequence,int,int)':
        c.arity(3);
        return this.guarded(() => {
          a.appendPart(c.s(0), c.i(1), c.i(2));
          return null;
        });
      case 'getIndent()':
        c.arity(0);
        return this.guarded(() => a.getIndent());
      case 'getLeftPad()':
        c.arity(0);
        return this.guarded(() => a.getLeftPad());
      case 'getMaxWidth()':
        c.arity(0);
        return this.guarded(() => a.getMaxWidth());
      case 'setIndent(int)':
        c.arity(1);
        return this.guarded(() => {
          a.setIndent(c.i(0));
          return null;
        });
      case 'setLeftPad(int)':
        c.arity(1);
        return this.guarded(() => {
          a.setLeftPad(c.i(0));
          return null;
        });
      case 'setMaxWidth(int)':
        c.arity(1);
        return this.guarded(() => {
          a.setMaxWidth(c.i(0));
          return null;
        });
      case 'getTextStyleBuilder()':
        c.arity(0);
        return this.guarded(() => a.getTextStyleBuilder().get().toString());
      case 'indexOfWrap(CharSequence,int,int)':
        c.arity(3);
        return this.guarded(() => indexOfWrap(c.s(0), c.i(1), c.i(2)));
      case 'makeColumnQueue(CharSequence,TextStyle)': {
        c.arity(2);
        const text = c.s(0);
        const style = this.styleBuilder(c.arg(1), `bad arguments: ${c.sig}`).get();
        return this.guarded(() => [...a.columnQueue(text, style)]);
      }
      case 'adjustTableFormat(TableDefinition)': {
        c.arity(1);
        const table = this.table(c.arg(0), `bad arguments: ${c.sig}`);
        return this.guarded(() => this.tableView(a.adjust(table)));
      }
      case 'resize(TextStyle.Builder,double)': {
        c.arity(2);
        const sb = this.styleBuilder(c.arg(0), `bad arguments: ${c.sig}`);
        const f = c.d(1);
        return this.guarded(() => a.resizeBuilder(sb, f).get().toString());
      }
      case 'writeColumnQueues(List,List)': {
        c.arity(2);
        const queues = [];
        for (const q of this.listArg(c.arg(0), c)) {
          queues.push([...this.stringItems(q, `bad arguments: ${c.sig}`)]);
        }
        const st = this.styles(c.arg(1), `bad arguments: ${c.sig}`);
        return this.guarded(() => {
          a.writeQueues(queues, st);
          return null;
        });
      }
      default:
        throw c.unknown();
    }
  }

  // ---- TextStyle

  /**
   * Handles a textStyle request: the style and the calls it names.
   *
   * @param {Map} req the request
   * @returns {Map} the response
   */
  textStyleOp(req) {
    const style = this.styleBuilder(req.has('style') ? req.get('style') : new Map(), 'bad member: style').get();
    const out = [];
    for (const c of this.member(req, 'calls')) {
      switch (c.sig) {
        case 'getAlignment()':
          c.arity(0);
          out.push(this.guarded(() => style.getAlignment() === null || style.getAlignment() === undefined
            ? null : style.getAlignment()));
          break;
        case 'getIndent()':
          c.arity(0);
          out.push(this.guarded(() => style.getIndent()));
          break;
        case 'getLeftPad()':
          c.arity(0);
          out.push(this.guarded(() => style.getLeftPad()));
          break;
        case 'getMaxWidth()':
          c.arity(0);
          out.push(this.guarded(() => style.getMaxWidth()));
          break;
        case 'getMinWidth()':
          c.arity(0);
          out.push(this.guarded(() => style.getMinWidth()));
          break;
        case 'isScalable()':
          c.arity(0);
          out.push(this.guarded(() => style.isScalable()));
          break;
        case 'pad(boolean,CharSequence)':
          c.arity(2);
          out.push(this.guarded(() => stringOf(style.pad(c.b(0), c.s(1)))));
          break;
        case 'toString()':
          c.arity(0);
          out.push(this.guarded(() => style.toString()));
          break;
        default:
          throw c.unknown();
      }
    }
    return this.results(out);
  }
}

/**
 * The appendable the front end makes for a request, whose protected members the front end may call.
 */
export function probe(out) {
  return new ProbeAppendable(out);
}

/**
 * The int a request names, a JSON number with an integral value in the int range.
 *
 * @param {*} v the value
 * @param {string} err the message of the error an invalid value raises
 * @returns {number} the int
 */
export function intValue(v, err) {
  if (!(v instanceof Double)) {
    throw new RequestError(err);
  }
  const d = v.value;
  if (!Number.isInteger(d) || d < -0x80000000 || d > 0x7fffffff) {
    throw new RequestError(err);
  }
  return d;
}

/**
 * The string a request names, or {@code null}.
 *
 * @param {*} v the value
 * @param {string} member the name of the member the value is
 * @returns {string|null} the string
 */
export function str(v, member) {
  if (v !== null && typeof v !== 'string') {
    throw new RequestError(`bad member: ${member}`);
  }
  return v;
}

/**
 * The boolean a request names.
 *
 * @param {*} v the value
 * @param {string} member the name of the member the value is
 * @returns {boolean} the boolean
 */
export function bool(v, member) {
  if (typeof v !== 'boolean') {
    throw new RequestError(`bad member: ${member}`);
  }
  return v;
}

/**
 * The list a request names.
 *
 * @param {*} v the value
 * @param {string} member the name of the member the value is
 * @returns {Array} the list
 */
export function list(v, member) {
  if (!Array.isArray(v)) {
    throw new RequestError(`bad member: ${member}`);
  }
  return v;
}

/**
 * The object a request names.
 *
 * @param {*} v the value
 * @param {string} member the name of the member the value is
 * @returns {Map} the object
 */
export function map(v, member) {
  if (!(v instanceof Map)) {
    throw new RequestError(`bad member: ${member}`);
  }
  return v;
}

/**
 * The string buffer a call names, with the content its argument gives.
 *
 * @param {string} text the content
 * @returns {Object} the string buffer, with {@code append} and {@code toString}
 */
export function stringBuffer(text) {
  let content = text;
  return {
    append(value) {
      content += `${value}`;
      return this;
    },
    toString() {
      return content;
    },
  };
}

/**
 * The boolean the string names, as the runtime's {@code Boolean.valueOf} gives it.
 *
 * @param {string} value the string
 * @returns {boolean} the boolean
 */
function booleanValueOf(value) {
  return value.toLowerCase() === 'true';
}

/**
 * The binary name of the Java class of an error, as the response reports it.
 *
 * @param {*} error the error
 * @returns {string} the class name
 */
function javaErrorName(error) {
  if (error instanceof RequestError) {
    return 'RequestError';
  }
  const name = error?.className ?? error?.constructor?.javaClass;
  return name ?? (error instanceof Error ? 'java.lang.RuntimeException' : 'java.lang.Throwable');
}

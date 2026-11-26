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
 * One request of the command: the values it names, the objects it builds and the views it reports them in.
 *
 * @module
 */

import * as Converter from '../cli/Converter.js';
import * as OptionBuilderState from '../cli/OptionBuilder.js';
import * as TypeHandler from '../cli/TypeHandler.js';
import { Alignment, TextStyle } from '../help/TextStyle.js';
import { DEFAULT_COMPARATOR } from '../help/AbstractHelpFormatter.js';
import {
    JavaArray,
    JavaBoolean,
    JavaByte,
    JavaCharacter,
    JavaDouble,
    JavaFloat,
    JavaInteger,
    JavaLong,
    JavaShort,
    classNameOf,
    javaToString,
} from '../java/values.js';
import { JavaBigDecimal, JavaBigInteger } from '../java/bignum.js';
import { AlreadySelectedException } from '../cli/AlreadySelectedException.js';
import { AmbiguousOptionException } from '../cli/AmbiguousOptionException.js';
import { DEPRECATED_HANDLER } from '../cli/CommandLine.js';
import { DeprecatedAttributes } from '../cli/DeprecatedAttributes.js';
import { NumberFormatException, asJavaThrowable } from '../java/errors.js';
import { MissingArgumentException } from '../cli/MissingArgumentException.js';
import { MissingOptionException } from '../cli/MissingOptionException.js';
import { Option } from '../cli/Option.js';
import {
    COMPLEX_DEPRECATED_FORMAT,
    NO_DEPRECATED_FORMAT,
    OptionFormatter,
    SIMPLE_DEPRECATED_FORMAT,
} from '../help/OptionFormatter.js';
import { OptionGroup } from '../cli/OptionGroup.js';
import { Options } from '../cli/Options.js';
import { RequestError, Wrapped } from './errors.js';
import { StringBuilder } from '../java/lang.js';
import { TableDefinition } from '../help/TableDefinition.js';
import { TextHelpAppendable } from '../help/TextHelpAppendable.js';
import { UnrecognizedOptionException } from '../cli/UnrecognizedOptionException.js';
import { classForName } from '../java/classes.js';
import { format } from '../java/format.js';
import { getDescription } from '../cli/HelpFormatter.js';
import { parseBoolean, parseByte, parseDouble, parseFloat, parseInt, parseLong, parseShort } from '../java/numbers.js';
import { parsePattern } from '../cli/PatternOptionBuilder.js';
import { stringifyJson } from './json.js';

/** The classes a request may name, by the binary name it names them with. */
const TYPES = new Map([
    ['java.lang.String', false],
    ['java.lang.Object', false],
    ['java.lang.Number', false],
    ['java.lang.Class', false],
    ['java.lang.CharSequence', true],
    ['java.lang.StringBuilder', false],
    ['java.lang.Boolean', false],
    ['java.lang.Character', false],
    ['java.lang.Byte', false],
    ['java.lang.Short', false],
    ['java.lang.Integer', false],
    ['java.lang.Long', false],
    ['java.lang.Float', false],
    ['java.lang.Double', false],
    ['java.math.BigInteger', false],
    ['java.math.BigDecimal', false],
    ['java.util.Date', false],
    ['java.io.File', false],
    ['[Ljava.io.File;', false],
    ['java.io.FileInputStream', false],
    ['java.nio.file.Path', true],
    ['java.net.URL', false],
]);

/** The converters a request may name. */
const CONVERTERS = new Map([
    ['DEFAULT', Converter.DEFAULT],
    ['NUMBER', Converter.NUMBER],
    ['FILE', Converter.FILE],
    ['PATH', Converter.PATH],
    ['URL', Converter.URL],
    ['DATE', Converter.DATE],
    ['CLASS', Converter.CLASS],
    ['OBJECT', Converter.OBJECT],
]);

/** The functions that describe a deprecated option a request may name. */
const DEPRECATED_FORMATS = new Map([
    ['SIMPLE_DEPRECATED_FORMAT', SIMPLE_DEPRECATED_FORMAT],
    ['COMPLEX_DEPRECATED_FORMAT', COMPLEX_DEPRECATED_FORMAT],
    ['NO_DEPRECATED_FORMAT', NO_DEPRECATED_FORMAT],
    ['DESCRIPTION_AND_ATTRIBUTES',
        option => format('%s [%s]', [getDescription(option), javaToString(option.getDeprecated())])],
]);

/**
 * Tests whether a value is a map, the JSON form of an object.
 *
 * @param {*} value the value to test.
 * @param {string} member the name of the member the value is of.
 * @return {Map<string, *>} the map.
 */
export function map(value, member) {
    if (!(value instanceof Map)) {
        throw new RequestError(`bad member: ${member}`);
    }
    return value;
}

/**
 * Tests whether a value is an array.
 *
 * @param {*} value the value to test.
 * @param {string} member the name of the member the value is of.
 * @return {Array<*>} the array.
 */
export function list(value, member) {
    if (!Array.isArray(value)) {
        throw new RequestError(`bad member: ${member}`);
    }
    return value;
}

/**
 * Tests whether an argument of a call is an array.
 *
 * @param {*} value the value to test.
 * @param {Call} call the call the value is an argument of.
 * @return {Array<*>} the array.
 */
export function listArg(value, call) {
    if (!Array.isArray(value)) {
        throw call.badArgs();
    }
    return value;
}

/**
 * Tests whether a value is a string or null.
 *
 * @param {*} value the value to test.
 * @param {string} member the name of the member the value is of.
 * @return {?string} the string.
 */
export function str(value, member) {
    if (value !== null && typeof value !== 'string') {
        throw new RequestError(`bad member: ${member}`);
    }
    return value;
}

/**
 * Tests whether a value is a boolean.
 *
 * @param {*} value the value to test.
 * @param {string} member the name of the member the value is of.
 * @return {boolean} the boolean.
 */
export function bool(value, member) {
    if (typeof value !== 'boolean') {
        throw new RequestError(`bad member: ${member}`);
    }
    return value;
}

/** One call of a request: its signature and its arguments, checked. */
export class Call {
    /**
     * Constructs a call from its JSON form.
     *
     * @param {*} raw the array of the signature and the arguments.
     */
    constructor(raw) {
        const elements = list(raw, 'call');
        if (elements.length === 0 || typeof elements[0] !== 'string') {
            throw new RequestError('bad member: call');
        }
        this.sig = elements[0];
        this.args = elements.slice(1);
    }

    /**
     * Returns the error an unknown method raises.
     *
     * @return {RequestError} the error.
     */
    unknown() {
        return new RequestError(`unknown method: ${this.sig}`);
    }

    /**
     * Returns the error arguments of the wrong number or kind raise.
     *
     * @return {RequestError} the error.
     */
    badArgs() {
        return new RequestError(`bad arguments: ${this.sig}`);
    }

    /**
     * Checks the number of arguments.
     *
     * @param {number} count the number of arguments the signature takes.
     */
    arity(count) {
        if (this.args.length !== count) {
            throw this.badArgs();
        }
    }

    /**
     * Gets an argument as it was written.
     *
     * @param {number} index the index of the argument.
     * @return {*} the argument.
     */
    arg(index) {
        return this.args[index];
    }

    /**
     * Gets a string argument.
     *
     * @param {number} index the index of the argument.
     * @return {?string} the argument.
     */
    s(index) {
        const value = this.args[index];
        if (value !== null && typeof value !== 'string') {
            throw this.badArgs();
        }
        return value;
    }

    /**
     * Gets an {@code int} argument.
     *
     * @param {number} index the index of the argument.
     * @return {number} the argument.
     */
    i(index) {
        const value = this.args[index];
        if (typeof value !== 'number' || !Number.isInteger(value) || value < -2147483648 || value > 2147483647) {
            throw this.badArgs();
        }
        return value;
    }

    /**
     * Gets a {@code double} argument.
     *
     * @param {number} index the index of the argument.
     * @return {number} the argument.
     */
    d(index) {
        const value = this.args[index];
        if (typeof value !== 'number') {
            throw this.badArgs();
        }
        return value;
    }

    /**
     * Gets a {@code boolean} argument.
     *
     * @param {number} index the index of the argument.
     * @return {boolean} the argument.
     */
    b(index) {
        const value = this.args[index];
        if (typeof value !== 'boolean') {
            throw this.badArgs();
        }
        return value;
    }

    /**
     * Gets a {@code char} argument, a string of one code unit.
     *
     * @param {number} index the index of the argument.
     * @return {string} the argument.
     */
    c(index) {
        const value = this.args[index];
        if (typeof value !== 'string' || value.length !== 1) {
            throw this.badArgs();
        }
        return value;
    }

    /**
     * Gets an argument that is a collection of strings.
     *
     * @param {number} index the index of the argument.
     * @return {Array<?string>} the argument.
     */
    strs(index) {
        const value = this.args[index];
        if (!Array.isArray(value)) {
            throw this.badArgs();
        }
        return value.map(element => {
            if (element !== null && typeof element !== 'string') {
                throw this.badArgs();
            }
            return element;
        });
    }
}

/**
 * One request: the objects it registers, whether it reported an error and the option keys its handler collected.
 */
export class Request {
    /** Constructs a request. */
    constructor() {
        this.refs = new Map();
        this.failed = false;
        this.handled = null;
    }

    /**
     * Reads a list of calls.
     *
     * @param {*} raw the array of calls.
     * @param {string} member the name of the member the calls are of.
     * @return {Call[]} the calls.
     */
    calls(raw, member) {
        return list(raw, member).map(element => new Call(element));
    }

    /**
     * Reads the calls of a member of the request, which may be absent.
     *
     * @param {Map<string, *>} req the request.
     * @param {string} name the name of the member.
     * @return {Call[]} the calls.
     */
    member(req, name) {
        return req.has(name) ? this.calls(req.get(name), name) : [];
    }

    /**
     * Reads a class.
     *
     * @param {*} value the binary name of the class, or null.
     * @param {string} err the message of the error a bad value raises.
     * @return {?import('../java/classes.js').JavaClass} the class.
     */
    type(value, err) {
        if (value === null) {
            return null;
        }
        if (typeof value !== 'string' || !TYPES.has(value)) {
            throw new RequestError(err);
        }
        return classForName(value, TYPES.get(value));
    }

    /**
     * Reads a converter.
     *
     * @param {*} value the name of the converter, the type to convert to, or null.
     * @param {string} err the message of the error a bad value raises.
     * @return {?function(string): *} the converter.
     */
    converter(value, err) {
        if (value === null) {
            return null;
        }
        if (value instanceof Map) {
            if (!value.has('type') || value.get('type') === null) {
                throw new RequestError(err);
            }
            return TypeHandler.getDefault().getConverter(this.type(value.get('type'), err));
        }
        if (typeof value !== 'string' || !CONVERTERS.has(value)) {
            throw new RequestError(err);
        }
        return CONVERTERS.get(value);
    }

    /**
     * Reads the attributes of a deprecated option.
     *
     * @param {*} value the attributes, or null.
     * @param {string} err the message of the error a bad value raises.
     * @return {?DeprecatedAttributes} the attributes.
     */
    deprecated(value, err) {
        if (value === null) {
            return null;
        }
        if (!(value instanceof Map)) {
            throw new RequestError(err);
        }
        const description = value.get('description') ?? null;
        const forRemoval = value.get('forRemoval') ?? null;
        const since = value.get('since') ?? null;
        if (description !== null && typeof description !== 'string'
            || value.has('forRemoval') && typeof forRemoval !== 'boolean'
            || since !== null && typeof since !== 'string') {
            throw new RequestError(err);
        }
        const builder = DeprecatedAttributes.builder();
        if (value.has('description')) {
            builder.setDescription(description);
        }
        if (value.has('forRemoval')) {
            builder.setForRemoval(forRemoval);
        }
        if (value.has('since')) {
            builder.setSince(since);
        }
        return builder.get();
    }

    /**
     * Reads a handler of deprecated options.
     *
     * @param {*} value the name of the handler, or null.
     * @param {string} err the message of the error a bad value raises.
     * @return {?function(Option): void} the handler.
     */
    handler(value, err) {
        if (value === null) {
            return null;
        }
        if (value === 'default') {
            return DEPRECATED_HANDLER;
        }
        if (value === 'collect') {
            if (this.handled === null) {
                this.handled = [];
            }
            const sink = this.handled;
            return option => sink.push(option.getKey());
        }
        throw new RequestError(err);
    }

    /**
     * Reads a comparator of options.
     *
     * @param {*} value the name of the comparator, or null.
     * @param {string} err the message of the error a bad value raises.
     * @return {?function(Option, Option): number} the comparator.
     */
    comparator(value, err) {
        if (value === null) {
            return null;
        }
        if (value === 'DEFAULT') {
            return DEFAULT_COMPARATOR;
        }
        if (value === 'REVERSED') {
            return (left, right) => DEFAULT_COMPARATOR(right, left);
        }
        if (value === 'NONE') {
            return () => 0;
        }
        throw new RequestError(err);
    }

    /**
     * Reads a function that describes a deprecated option.
     *
     * @param {*} value the name of the function, or null.
     * @param {string} err the message of the error a bad value raises.
     * @return {?function(Option): string} the function.
     */
    deprecatedFormat(value, err) {
        if (value === null) {
            return null;
        }
        if (typeof value !== 'string' || !DEPRECATED_FORMATS.has(value)) {
            throw new RequestError(err);
        }
        return DEPRECATED_FORMATS.get(value);
    }

    /**
     * Reads a function that lays out the syntax of an option.
     *
     * @param {*} value the name of the function, or null.
     * @param {string} err the message of the error a bad value raises.
     * @return {?function(OptionFormatter, ?boolean): string} the function.
     */
    syntaxFormat(value, err) {
        if (value === null) {
            return null;
        }
        if (value === 'BOTH_OPT') {
            return (formatter, required) => `${required ? '' : '?'}${formatter.getBothOpt()}${formatter.getArgName()}`;
        }
        throw new RequestError(err);
    }

    /**
     * Reads an object.
     *
     * @param {*} value the value of the object.
     * @param {string} err the message of the error a bad value raises.
     * @return {*} the object.
     */
    object(value, err) {
        if (value === null || typeof value === 'string') {
            return value;
        }
        if (typeof value === 'boolean') {
            return new JavaBoolean(value);
        }
        if (typeof value === 'number') {
            if (Number.isInteger(value) && value >= -2147483648 && value <= 2147483647) {
                return new JavaInteger(value);
            }
            if (Number.isInteger(value) && value >= -(2 ** 63) && value < 2 ** 63) {
                return new JavaLong(BigInt(value));
            }
            return new JavaDouble(value);
        }
        if (!(value instanceof Map)) {
            throw new RequestError(err);
        }
        const type = value.get('$type');
        const text = value.get('value');
        if (typeof type !== 'string' || typeof text !== 'string') {
            throw new RequestError(err);
        }
        return this.boxed(type, text, err);
    }

    /**
     * Builds the boxed value a named type and a string stand for.
     *
     * @param {string} type the binary name of the class of the value.
     * @param {string} text the value, as {@code valueOf} reads it.
     * @param {string} err the message of the error an unknown type raises.
     * @return {*} the value.
     */
    boxed(type, text, err) {
        try {
            switch (type) {
            case 'java.lang.String':
                return text;
            case 'java.lang.Boolean':
                return new JavaBoolean(parseBoolean(text));
            case 'java.lang.Character':
                if (text.length !== 1) {
                    throw new RequestError('bad value');
                }
                return new JavaCharacter(text);
            case 'java.lang.Byte':
                return new JavaByte(parseByte(text));
            case 'java.lang.Short':
                return new JavaShort(parseShort(text));
            case 'java.lang.Integer':
                return new JavaInteger(parseInt(text));
            case 'java.lang.Long':
                return new JavaLong(parseLong(text));
            case 'java.lang.Float':
                return new JavaFloat(parseFloat(text));
            case 'java.lang.Double':
                return new JavaDouble(parseDouble(text));
            case 'java.math.BigInteger':
                return JavaBigInteger.parse(text);
            case 'java.math.BigDecimal':
                return JavaBigDecimal.parse(text);
            default:
                throw new RequestError(err);
            }
        } catch (error) {
            if (error instanceof NumberFormatException) {
                throw new RequestError('bad value');
            }
            throw error;
        }
    }

    /**
     * Reads an array of objects.
     *
     * @param {*} value the array, or null.
     * @param {string} err the message of the error a bad value raises.
     * @return {?Array<*>} the objects.
     */
    objects(value, err) {
        if (value === null) {
            return null;
        }
        if (!Array.isArray(value)) {
            throw new RequestError(err);
        }
        return value.map(element => this.object(element, err));
    }

    /**
     * Reads a supplier, which a request writes as the value it supplies.
     *
     * @param {*} value the supplier, or null.
     * @param {string} err the message of the error a bad value raises.
     * @param {function(*): *} convert the conversion of the value the supplier supplies.
     * @return {?function(): *} the supplier.
     */
    supplier(value, err, convert) {
        if (value === null) {
            return null;
        }
        if (!(value instanceof Map) || !value.has('supplies')) {
            throw new RequestError(err);
        }
        const supplied = convert(value.get('supplies'));
        return () => supplied;
    }

    /**
     * Reads a number with an integral value in the range of an {@code int}.
     *
     * @param {*} value the value to read.
     * @param {string} err the message of the error a bad value raises.
     * @return {number} the number.
     */
    intValue(value, err) {
        if (typeof value !== 'number' || !Number.isInteger(value) || value < -2147483648 || value > 2147483647) {
            throw new RequestError(err);
        }
        return value;
    }

    /**
     * Reads a text style.
     *
     * @param {*} value the style.
     * @param {string} err the message of the error a bad value raises.
     * @return {import('../help/TextStyle.js').Builder} the style builder.
     */
    styleBuilder(value, err) {
        if (!(value instanceof Map)) {
            throw new RequestError(err);
        }
        const builder = TextStyle.builder();
        if (value.has('textStyle')) {
            builder.setTextStyle(this.styleBuilder(value.get('textStyle'), err).get());
        }
        if (value.has('alignment')) {
            const alignment = value.get('alignment');
            if (alignment === null) {
                builder.setAlignment(null);
            } else if (alignment === 'LEFT' || alignment === 'CENTER' || alignment === 'RIGHT') {
                builder.setAlignment(Alignment[alignment]);
            } else {
                throw new RequestError(err);
            }
        }
        if (value.has('leftPad')) {
            builder.setLeftPad(this.intValue(value.get('leftPad'), err));
        }
        if (value.has('indent')) {
            builder.setIndent(this.intValue(value.get('indent'), err));
        }
        if (value.has('scalable')) {
            if (typeof value.get('scalable') !== 'boolean') {
                throw new RequestError(err);
            }
            builder.setScalable(value.get('scalable'));
        }
        if (value.has('minWidth')) {
            builder.setMinWidth(this.intValue(value.get('minWidth'), err));
        }
        if (value.has('maxWidth')) {
            builder.setMaxWidth(this.intValue(value.get('maxWidth'), err));
        }
        return builder;
    }

    /**
     * Reads a list of text styles.
     *
     * @param {*} value the styles.
     * @param {string} err the message of the error a bad value raises.
     * @return {Array<TextStyle>} the styles.
     */
    styles(value, err) {
        if (!Array.isArray(value)) {
            throw new RequestError(err);
        }
        return value.map(element => this.styleBuilder(element, err).get());
    }

    /**
     * Reads a list of strings.
     *
     * @param {*} value the strings.
     * @param {string} err the message of the error a bad value raises.
     * @return {Array<?string>} the strings.
     */
    stringItems(value, err) {
        if (!Array.isArray(value)) {
            throw new RequestError(err);
        }
        return value.map(element => {
            if (element !== null && typeof element !== 'string') {
                throw new RequestError(err);
            }
            return element;
        });
    }

    /**
     * Reads a table.
     *
     * @param {*} value the table.
     * @param {string} err the message of the error a bad value raises.
     * @return {TableDefinition} the table.
     */
    table(value, err) {
        if (!(value instanceof Map)) {
            throw new RequestError(err);
        }
        const caption = value.get('caption') ?? null;
        if (caption !== null && typeof caption !== 'string') {
            throw new RequestError(err);
        }
        const styles = this.styles(value.get('styles'), err);
        const headers = this.stringItems(value.get('headers'), err);
        if (!Array.isArray(value.get('rows'))) {
            throw new RequestError(err);
        }
        const rows = value.get('rows').map(row => this.stringItems(row, err));
        return TableDefinition.from(caption, styles, headers, rows);
    }

    /**
     * Reads an appendable that writes to a buffer.
     *
     * @param {*} value the appendable.
     * @param {StringBuilder} out the buffer to write to.
     * @param {string} err the message of the error a bad value raises.
     * @return {TextHelpAppendable} the appendable.
     */
    appendable(value, out, err) {
        if (!(value instanceof Map)) {
            throw new RequestError(err);
        }
        const maxWidth = value.has('maxWidth') ? this.intValue(value.get('maxWidth'), err) : null;
        const leftPad = value.has('leftPad') ? this.intValue(value.get('leftPad'), err) : null;
        const indent = value.has('indent') ? this.intValue(value.get('indent'), err) : null;
        const appendable = new TextHelpAppendable(out);
        if (maxWidth !== null) {
            appendable.setMaxWidth(maxWidth);
        }
        if (leftPad !== null) {
            appendable.setLeftPad(leftPad);
        }
        if (indent !== null) {
            appendable.setIndent(indent);
        }
        return appendable;
    }

    /**
     * Registers an object under the identifier a spec gives it.
     *
     * @param {Map<string, *>} spec the spec of the object.
     * @param {*} built the object that was built.
     */
    register(spec, built) {
        if (spec.has('id')) {
            const id = str(spec.get('id'), 'id');
            if (id === null) {
                throw new RequestError('bad member: id');
            }
            this.refs.set(id, built);
        }
    }

    /**
     * Looks up an object a spec refers to.
     *
     * @param {Map<string, *>} spec the spec that refers to the object.
     * @param {Function} kind the class the object must be an instance of.
     * @return {*} the object.
     */
    ref(spec, kind) {
        const id = spec.get('ref');
        const found = typeof id === 'string' ? this.refs.get(id) : undefined;
        if (!(found instanceof kind)) {
            throw new RequestError(`bad ref: ${typeof id === 'string' ? id : stringifyJson(id ?? null, true)}`);
        }
        return found;
    }

    /**
     * Builds an option from its spec.
     *
     * @param {*} value the spec of the option, or null.
     * @return {?Option} the option.
     */
    option(value) {
        if (value === null) {
            return null;
        }
        const spec = map(value, 'option');
        if (spec.has('ref')) {
            return this.ref(spec, Option);
        }
        let option;
        if (spec.has('new')) {
            const args = list(spec.get('new'), 'new');
            if (args.length === 2) {
                option = new Option(str(args[0], 'new'), str(args[1], 'new'));
            } else if (args.length === 3) {
                option = new Option(str(args[0], 'new'), bool(args[1], 'new'), str(args[2], 'new'));
            } else if (args.length === 4) {
                option = new Option(str(args[0], 'new'), str(args[1], 'new'), bool(args[2], 'new'),
                    str(args[3], 'new'));
            } else {
                throw new RequestError('bad member: new');
            }
        } else if (spec.has('builder')) {
            const calls = this.calls(spec.get('builder'), 'builder');
            const builder = spec.has('of') ? Option.builder(str(spec.get('of'), 'of')) : Option.builder();
            calls.forEach(call => this.builderCall(builder, call));
            const terminal = spec.has('terminal') ? spec.get('terminal') : 'get';
            if (terminal === 'get') {
                option = builder.get();
            } else if (terminal === 'build') {
                option = builder.build();
            } else {
                throw new RequestError('bad member: terminal');
            }
        } else if (spec.has('optionBuilder')) {
            option = this.optionBuilder(spec);
        } else {
            throw new RequestError('bad member: option');
        }
        if (spec.has('then')) {
            this.calls(spec.get('then'), 'then').forEach(call => {
                if (!this.setter(option, call)) {
                    throw call.unknown();
                }
            });
        }
        this.register(spec, option);
        return option;
    }

    /**
     * Makes one call on the builder of an option.
     *
     * @param {import('../cli/Option.js').Builder} builder the builder.
     * @param {Call} call the call to make.
     */
    builderCall(builder, call) {
        switch (call.sig) {
        case 'argName(String)':
            call.arity(1);
            builder.argName(call.s(0));
            break;
        case 'converter(Converter)':
            call.arity(1);
            builder.converter(this.converter(call.arg(0), `bad arguments: ${call.sig}`));
            break;
        case 'deprecated()':
            call.arity(0);
            builder.deprecated();
            break;
        case 'deprecated(DeprecatedAttributes)':
            call.arity(1);
            builder.deprecated(this.deprecated(call.arg(0), `bad arguments: ${call.sig}`));
            break;
        case 'desc(String)':
            call.arity(1);
            builder.desc(call.s(0));
            break;
        case 'hasArg()':
            call.arity(0);
            builder.hasArg();
            break;
        case 'hasArg(boolean)':
            call.arity(1);
            builder.hasArg(call.b(0));
            break;
        case 'hasArgs()':
            call.arity(0);
            builder.hasArgs();
            break;
        case 'longOpt(String)':
            call.arity(1);
            builder.longOpt(call.s(0));
            break;
        case 'numberOfArgs(int)':
            call.arity(1);
            builder.numberOfArgs(call.i(0));
            break;
        case 'option(String)':
            call.arity(1);
            builder.option(call.s(0));
            break;
        case 'optionalArg(boolean)':
            call.arity(1);
            builder.optionalArg(call.b(0));
            break;
        case 'required()':
            call.arity(0);
            builder.required();
            break;
        case 'required(boolean)':
            call.arity(1);
            builder.required(call.b(0));
            break;
        case 'since(String)':
            call.arity(1);
            builder.since(call.s(0));
            break;
        case 'type(Class)':
            call.arity(1);
            builder.type(this.type(call.arg(0), `bad arguments: ${call.sig}`));
            break;
        case 'valueSeparator()':
            call.arity(0);
            builder.valueSeparator();
            break;
        case 'valueSeparator(char)':
            call.arity(1);
            builder.valueSeparator(call.c(0));
            break;
        default:
            throw call.unknown();
        }
    }

    /**
     * Builds an option with the static option builder, whose calls are checked before the first is made.
     *
     * @param {Map<string, *>} spec the spec of the option.
     * @return {Option} the option.
     */
    optionBuilder(spec) {
        const calls = this.calls(spec.get('optionBuilder'), 'optionBuilder');
        const steps = [];
        for (const call of calls) {
            switch (call.sig) {
            case 'hasArg()':
                call.arity(0);
                steps.push(() => OptionBuilderState.hasArg());
                break;
            case 'hasArg(boolean)': {
                call.arity(1);
                const value = call.b(0);
                steps.push(() => OptionBuilderState.hasArg(value));
                break;
            }
            case 'hasArgs()':
                call.arity(0);
                steps.push(() => OptionBuilderState.hasArgs());
                break;
            case 'hasArgs(int)': {
                call.arity(1);
                const value = call.i(0);
                steps.push(() => OptionBuilderState.hasArgs(value));
                break;
            }
            case 'hasOptionalArg()':
                call.arity(0);
                steps.push(() => OptionBuilderState.hasOptionalArg());
                break;
            case 'hasOptionalArgs()':
                call.arity(0);
                steps.push(() => OptionBuilderState.hasOptionalArgs());
                break;
            case 'hasOptionalArgs(int)': {
                call.arity(1);
                const value = call.i(0);
                steps.push(() => OptionBuilderState.hasOptionalArgs(value));
                break;
            }
            case 'isRequired()':
                call.arity(0);
                steps.push(() => OptionBuilderState.isRequired());
                break;
            case 'isRequired(boolean)': {
                call.arity(1);
                const value = call.b(0);
                steps.push(() => OptionBuilderState.isRequired(value));
                break;
            }
            case 'withArgName(String)': {
                call.arity(1);
                const value = call.s(0);
                steps.push(() => OptionBuilderState.withArgName(value));
                break;
            }
            case 'withDescription(String)': {
                call.arity(1);
                const value = call.s(0);
                steps.push(() => OptionBuilderState.withDescription(value));
                break;
            }
            case 'withLongOpt(String)': {
                call.arity(1);
                const value = call.s(0);
                steps.push(() => OptionBuilderState.withLongOpt(value));
                break;
            }
            case 'withType(Class)': {
                call.arity(1);
                const value = this.type(call.arg(0), `bad arguments: ${call.sig}`);
                steps.push(() => OptionBuilderState.withType(value));
                break;
            }
            case 'withValueSeparator()':
                call.arity(0);
                steps.push(() => OptionBuilderState.withValueSeparator());
                break;
            case 'withValueSeparator(char)': {
                call.arity(1);
                const value = call.c(0);
                steps.push(() => OptionBuilderState.withValueSeparator(value));
                break;
            }
            default:
                throw call.unknown();
            }
        }
        const create = spec.get('create') ?? null;
        if (spec.has('create') && create !== null && typeof create !== 'string') {
            const createSpec = map(create, 'create');
            const character = createSpec.get('char');
            if (typeof character !== 'string' || character.length !== 1) {
                throw new RequestError('bad member: create');
            }
        }
        steps.forEach(step => step());
        if (!spec.has('create')) {
            return OptionBuilderState.create();
        }
        if (create === null || typeof create === 'string') {
            return OptionBuilderState.create(create);
        }
        return OptionBuilderState.create(create.get('char'));
    }

    /**
     * Makes one setter call on an option.
     *
     * @param {Option} option the option.
     * @param {Call} call the call to make.
     * @return {boolean} whether the call named a setter.
     */
    setter(option, call) {
        switch (call.sig) {
        case 'setArgName(String)':
            call.arity(1);
            option.setArgName(call.s(0));
            return true;
        case 'setArgs(int)':
            call.arity(1);
            option.setArgs(call.i(0));
            return true;
        case 'setConverter(Converter)':
            call.arity(1);
            option.setConverter(this.converter(call.arg(0), `bad arguments: ${call.sig}`));
            return true;
        case 'setDescription(String)':
            call.arity(1);
            option.setDescription(call.s(0));
            return true;
        case 'setLongOpt(String)':
            call.arity(1);
            option.setLongOpt(call.s(0));
            return true;
        case 'setOptionalArg(boolean)':
            call.arity(1);
            option.setOptionalArg(call.b(0));
            return true;
        case 'setRequired(boolean)':
            call.arity(1);
            option.setRequired(call.b(0));
            return true;
        case 'setType(Class)':
            call.arity(1);
            option.setType(this.type(call.arg(0), `bad arguments: ${call.sig}`));
            return true;
        case 'setValueSeparator(char)':
            call.arity(1);
            option.setValueSeparator(call.c(0));
            return true;
        default:
            return false;
        }
    }

    /**
     * Builds an option group from its spec.
     *
     * @param {*} value the spec of the group, or null.
     * @return {?OptionGroup} the group.
     */
    group(value) {
        if (value === null) {
            return null;
        }
        const spec = map(value, 'group');
        if (spec.has('ref')) {
            return this.ref(spec, OptionGroup);
        }
        const group = new OptionGroup();
        if (spec.has('calls')) {
            this.calls(spec.get('calls'), 'calls').forEach(call => this.groupMutator(group, call));
        }
        this.register(spec, group);
        return group;
    }

    /**
     * Makes one call on an option group while its spec is built.
     *
     * @param {OptionGroup} group the group.
     * @param {Call} call the call to make.
     */
    groupMutator(group, call) {
        switch (call.sig) {
        case 'addOption(Option)':
            call.arity(1);
            group.addOption(this.option(call.arg(0)));
            break;
        case 'setRequired(boolean)':
            call.arity(1);
            group.setRequired(call.b(0));
            break;
        case 'setSelected(Option)': {
            call.arity(1);
            const option = this.option(call.arg(0));
            try {
                group.setSelected(option);
            } catch (error) {
                if (error instanceof AlreadySelectedException) {
                    throw new Wrapped(error);
                }
                throw error;
            }
            break;
        }
        default:
            throw call.unknown();
        }
    }

    /**
     * Builds the options of a request, either from a pattern or from a list of calls.
     *
     * @param {*} value the spec of the options.
     * @return {Options} the options.
     */
    options(value) {
        if (value instanceof Map) {
            const spec = map(value, 'options');
            if (!spec.has('pattern')) {
                throw new RequestError('bad member: options');
            }
            return parsePattern(str(spec.get('pattern'), 'pattern'));
        }
        const options = new Options();
        this.calls(value, 'options').forEach(call => {
            if (!this.optionsMutator(options, call)) {
                throw call.unknown();
            }
        });
        return options;
    }

    /**
     * Makes one call on an options object while its spec is built.
     *
     * @param {Options} options the options.
     * @param {Call} call the call to make.
     * @return {boolean} whether the call named a method that adds options.
     */
    optionsMutator(options, call) {
        switch (call.sig) {
        case 'addOption(Option)':
            call.arity(1);
            options.addOption(this.option(call.arg(0)));
            return true;
        case 'addOption(String,String)':
            call.arity(2);
            options.addOption(call.s(0), call.s(1));
            return true;
        case 'addOption(String,boolean,String)':
            call.arity(3);
            options.addOption(call.s(0), call.b(1), call.s(2));
            return true;
        case 'addOption(String,String,boolean,String)':
            call.arity(4);
            options.addOption(call.s(0), call.s(1), call.b(2), call.s(3));
            return true;
        case 'addOptionGroup(OptionGroup)':
            call.arity(1);
            options.addOptionGroup(this.group(call.arg(0)));
            return true;
        case 'addOptions(Options)':
            call.arity(1);
            options.addOptions(this.options(call.arg(0)));
            return true;
        case 'addRequiredOption(String,String,boolean,String)':
            call.arity(4);
            options.addRequiredOption(call.s(0), call.s(1), call.b(2), call.s(3));
            return true;
        default:
            return false;
        }
    }

    /**
     * Builds a list of options from their specs.
     *
     * @param {*} value the specs of the options.
     * @param {Call} call the call the list is an argument of.
     * @return {Option[]} the options.
     */
    optionList(value, call) {
        if (!Array.isArray(value)) {
            throw call.badArgs();
        }
        return value.map(element => this.option(element));
    }

    /**
     * Builds the view of an option.
     *
     * @param {?Option} option the option.
     * @return {?Map<string, *>} the view.
     */
    optView(option) {
        if (option === null) {
            return null;
        }
        return new Map([
            ['opt', option.getOpt()],
            ['longOpt', option.getLongOpt()],
            ['argName', option.getArgName()],
            ['description', option.getDescription()],
            ['args', option.getArgs()],
            ['optionalArg', option.hasOptionalArg()],
            ['required', option.isRequired()],
            ['type', javaToString(option.getType())],
            ['valueSeparator', option.getValueSeparator()],
            ['since', option.getSince()],
            ['deprecated', this.depView(option.getDeprecated())],
            ['values', [...option.getValuesList()]],
            ['string', option.toString()],
        ]);
    }

    /**
     * Builds the views of a list of options.
     *
     * @param {Option[]} options the options.
     * @return {Array<*>} the views.
     */
    optViews(options) {
        return options.map(option => this.optView(option));
    }

    /**
     * Builds the short view of an option, the one a command line reports.
     *
     * @param {Option} option the option.
     * @return {Map<string, *>} the view.
     */
    compact(option) {
        return new Map([
            ['opt', option.getOpt()],
            ['longOpt', option.getLongOpt()],
            ['values', [...option.getValuesList()]],
        ]);
    }

    /**
     * Builds the view of the attributes of a deprecated option.
     *
     * @param {?DeprecatedAttributes} deprecated the attributes.
     * @return {?Map<string, *>} the view.
     */
    depView(deprecated) {
        if (deprecated === null) {
            return null;
        }
        return new Map([
            ['description', deprecated.getDescription()],
            ['since', deprecated.getSince()],
            ['forRemoval', deprecated.isForRemoval()],
            ['string', deprecated.toString()],
        ]);
    }

    /**
     * Builds the view of an option group.
     *
     * @param {?OptionGroup} group the group.
     * @return {?Map<string, *>} the view.
     */
    groupView(group) {
        if (group === null) {
            return null;
        }
        return new Map([
            ['names', [...group.getNames()]],
            ['required', group.isRequired()],
            ['selected', group.getSelected()],
            ['string', group.toString()],
        ]);
    }

    /**
     * Builds the view of a list of required options, which holds option keys and option groups.
     *
     * @param {?Array<*>} required the required options.
     * @return {?Array<*>} the view.
     */
    requiredView(required) {
        if (required === null || required === undefined) {
            return null;
        }
        return required.map(element => element instanceof OptionGroup ? this.groupView(element) : element);
    }

    /**
     * Builds the view of an object, which names its class.
     *
     * @param {*} value the object.
     * @return {?Map<string, *>} the view.
     */
    obj(value) {
        if (value === null || value === undefined) {
            return null;
        }
        if (value instanceof JavaArray) {
            return new Map([
                ['class', classNameOf(value)],
                ['items', value.items.map(item => this.obj(item))],
            ]);
        }
        return new Map([
            ['class', classNameOf(value)],
            ['string', javaToString(value)],
        ]);
    }

    /**
     * Builds the view of an array of strings, which may be null.
     *
     * @param {?string[]} values the strings.
     * @return {?Array<?string>} the view.
     */
    stringList(values) {
        return values === null ? null : [...values];
    }

    /**
     * Builds the view of an options object.
     *
     * @param {Options} options the options.
     * @return {Map<string, *>} the view.
     */
    optionsView(options) {
        return new Map([
            ['options', this.optViews(options.getOptions())],
            ['required', this.requiredView(options.getRequiredOptions())],
            ['string', options.toString()],
        ]);
    }

    /**
     * Builds the view of an option formatter.
     *
     * @param {OptionFormatter} formatter the formatter.
     * @return {Map<string, *>} the view.
     */
    formatterView(formatter) {
        return new Map([
            ['opt', formatter.getOpt()],
            ['longOpt', formatter.getLongOpt()],
            ['bothOpt', formatter.getBothOpt()],
            ['argName', formatter.getArgName()],
            ['description', formatter.getDescription()],
            ['since', formatter.getSince()],
            ['required', formatter.isRequired()],
            ['syntax', formatter.toSyntaxOption()],
        ]);
    }

    /**
     * Builds the view of a table.
     *
     * @param {TableDefinition} table the table.
     * @return {Map<string, *>} the view.
     */
    tableView(table) {
        return new Map([
            ['caption', table.caption()],
            ['styles', table.columnTextStyles().map(style => style.toString())],
            ['headers', [...table.headers()]],
            ['rows', [...table.rows()].map(row => [...row])],
        ]);
    }

    /**
     * Builds the view of an exception.
     *
     * @param {JavaThrowable} error the exception.
     * @return {Map<string, *>} the view.
     */
    errView(error) {
        const view = new Map([
            ['name', error.javaClass],
            ['message', error.getMessage()],
        ]);
        if (error instanceof AmbiguousOptionException) {
            view.set('option', error.getOption());
            view.set('matchingOptions', [...error.getMatchingOptions()]);
        } else if (error instanceof UnrecognizedOptionException) {
            view.set('option', error.getOption());
        } else if (error instanceof MissingArgumentException) {
            const option = error.getOption();
            view.set('option', option === null ? null : option.getKey());
        } else if (error instanceof AlreadySelectedException) {
            const option = error.getOption();
            view.set('option', option === null ? null : option.getKey());
            view.set('group', this.groupView(error.getOptionGroup()));
        } else if (error instanceof MissingOptionException) {
            view.set('missingOptions', this.requiredView(error.getMissingOptions()));
        }
        return view;
    }

    /**
     * Builds an error result and marks the request as failed.
     *
     * @param {JavaThrowable} error the exception.
     * @return {Map<string, *>} the result.
     */
    error(error) {
        this.failed = true;
        return new Map([['error', this.errView(error)]]);
    }

    /**
     * Runs one call, turning a library exception into its error result.
     *
     * @param {function(): *} body the call to run.
     * @return {*} the result of the call, or the error it raised.
     */
    guarded(body) {
        try {
            return body();
        } catch (error) {
            if (error instanceof RequestError) {
                throw error;
            }
            if (error instanceof Wrapped) {
                return this.error(error.cause);
            }
            const thrown = asJavaThrowable(error);
            if (thrown === null) {
                throw error;
            }
            return this.error(thrown);
        }
    }

    /**
     * Builds the result of a list of results.
     *
     * @param {Array<*>} results the results.
     * @return {Map<string, *>} the response.
     */
    results(results) {
        return new Map([['results', results]]);
    }
}

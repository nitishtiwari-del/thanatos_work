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
 * One request: its named values, the specs they describe, the views of the
 * results and the errors the library reports. The port of the Request class
 * of the reference command's front end.
 */

import { RequestError, toJson } from './json.js';
import { Option, builder as optionBuilder } from '../cli/option.js';
import { OptionGroup } from '../cli/option-group.js';
import { Options } from '../cli/options.js';
import { DeprecatedAttributes, builder as deprecatedAttributesBuilder } from '../cli/deprecated-attributes.js';
import { OptionBuilder } from '../cli/option-builder.js';
import { DEPRECATED_HANDLER } from '../cli/command-line.js';
import {
    AmbiguousOptionException, UnrecognizedOptionException, MissingArgumentException,
    MissingOptionException, AlreadySelectedException, ParseException,
} from '../cli/parse-exception.js';
import { getDefault } from '../cli/type-handler.js';
import { parsePattern } from '../cli/pattern-option-builder.js';
import * as Converter from '../cli/converter.js';
import { getDescription } from '../cli/help-formatter.js';
import { DEFAULT_COMPARATOR } from '../help/abstract-help-formatter.js';
import { OptionFormatter, SIMPLE_DEPRECATED_FORMAT,
    COMPLEX_DEPRECATED_FORMAT, NO_DEPRECATED_FORMAT } from '../help/option-formatter.js';
import { TextStyle, builder as textStyleBuilder, Alignment } from '../help/text-style.js';
import { from as tableFrom } from '../help/table-definition.js';
import { TextHelpAppendable } from '../help/text-help-appendable.js';
import { format } from '../java/formatter.js';
import { JInteger, JLong, JByte, JShort, JCharacter, JFloat, JDouble, JArray, JClass,
    INT_MAX, INT_MIN, parseIntValue, parseLongValue, parseByteValue, parseShortValue,
    parseDouble, parseFloatValue, classOf } from '../java/numbers.js';
import { TYPE_CLASSES, CLASS_OBJECT_ARRAY } from '../java/classes.js';
import { parseBigInteger, parseBigDecimal } from '../java/bignum.js';
import { NumberFormatException, JavaError } from '../java/errors.js';

/** A library exception a spec builder caught, to report as the request's error. */
export class Wrapped extends Error {
    /**
     * @param {JavaError} cause the exception
     */
    constructor(cause) {
        super(String(cause));
        this.cause = cause;
    }
}

/**
 * One call: its signature and its arguments, checked when they are read.
 */
export class Call {
    /**
     * @param {*} raw the call as the request gives it
     */
    constructor(raw) {
        const l = list(raw, 'call');
        if (l.length === 0 || typeof l[0] !== 'string') {
            throw new RequestError('bad member: call');
        }
        /** The signature of the method. */
        this.sig = l[0];
        /** The arguments of the call. */
        this.args = l.slice(1);
    }

    /**
     * @returns {RequestError} the error an unknown method reports
     */
    unknown() {
        return new RequestError(`unknown method: ${this.sig}`);
    }

    /**
     * @returns {RequestError} the error a malformed argument list reports
     */
    badArgs() {
        return new RequestError(`bad arguments: ${this.sig}`);
    }

    /**
     * Checks the number of the arguments.
     * @param {number} n the expected number
     */
    arity(n) {
        if (this.args.length !== n) {
            throw this.badArgs();
        }
    }

    /**
     * @param {number} i the index
     * @returns {*} the argument
     */
    arg(i) {
        return this.args[i];
    }

    /**
     * The string argument, or null.
     * @param {number} i the index
     * @returns {?string} the argument
     */
    s(i) {
        const v = this.args[i];
        if (v !== null && typeof v !== 'string') {
            throw this.badArgs();
        }
        return v;
    }

    /**
     * The int argument.
     * @param {number} i the index
     * @returns {number} the argument
     */
    i(i) {
        return integer(this.args[i], `bad arguments: ${this.sig}`);
    }

    /**
     * The double argument.
     * @param {number} i the index
     * @returns {number} the argument
     */
    d(i) {
        const v = this.args[i];
        if (typeof v !== 'number') {
            throw this.badArgs();
        }
        return v;
    }

    /**
     * The boolean argument.
     * @param {number} i the index
     * @returns {boolean} the argument
     */
    b(i) {
        const v = this.args[i];
        if (typeof v !== 'boolean') {
            throw this.badArgs();
        }
        return v;
    }

    /**
     * The char argument.
     * @param {number} i the index
     * @returns {string} the argument
     */
    c(i) {
        const v = this.args[i];
        if (typeof v !== 'string' || v.length !== 1) {
            throw this.badArgs();
        }
        return v;
    }

    /**
     * The list of strings argument.
     * @param {number} i the index
     * @returns {string[]} the argument
     */
    strs(i) {
        const v = this.args[i];
        if (!Array.isArray(v)) {
            throw this.badArgs();
        }
        const out = [];
        for (const o of v) {
            if (o !== null && typeof o !== 'string') {
                throw this.badArgs();
            }
            out.push(o);
        }
        return out;
    }
}

/**
 * The request values: the helpers the request and the operations read the
 * members with, and the views they build of the results.
 */
export class Request {
    /**
     * Constructs a new request.
     */
    constructor() {
        /** The named specs the request registered, by id. */
        this.refs = new Map();
        /** Whether the request reported an error. */
        this.failed = false;
        /** The keys the collect handlers collected, or null. */
        this.handled = null;
    }

    // ---------------------------------------------------- the request values

    /**
     * Runs the body; a library exception becomes the {"error": ERR} result,
     * the front end's own errors become the request's error.
     * @param {function(): *} body the body
     * @returns {*} the result of the body, or the error object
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
     * Builds the error response and marks the request failed.
     * @param {*} e the exception
     * @returns {Map} the error response
     */
    error(e) {
        this.failed = true;
        const m = new Map();
        m.set('error', this.errView(e));
        return m;
    }

    /**
     * The view of an exception: its name and message, and the members the
     * exceptions of the library carry.
     * @param {*} e the exception
     * @returns {Map} the view
     */
    errView(e) {
        const m = new Map();
        m.set('name', e instanceof RequestError ? 'RequestError' : e instanceof JavaError
            ? e.className : nullDeref(e) ? 'java.lang.NullPointerException' : e.constructor.name);
        m.set('message', e instanceof JavaError ? e.getMessage() : nullDeref(e)
            ? null : String(e.message ?? null));
        if (e instanceof AmbiguousOptionException) {
            m.set('option', e.getOption());
            m.set('matchingOptions', [...e.getMatchingOptions()]);
        } else if (e instanceof UnrecognizedOptionException) {
            m.set('option', e.getOption());
        } else if (e instanceof MissingArgumentException) {
            const o = e.getOption();
            m.set('option', o === null || o === undefined ? null : o.getKey());
        } else if (e instanceof AlreadySelectedException) {
            const o = e.getOption();
            m.set('option', o === null || o === undefined ? null : o.getKey());
            m.set('group', this.groupView(e.getOptionGroup()));
        } else if (e instanceof MissingOptionException) {
            m.set('missingOptions', this.requiredView(e.getMissingOptions()));
        }
        return m;
    }

    // ---------------------------------------------------- the views

    /**
     * The view of an option: every member the library gives.
     * @param {?Option} o the option
     * @returns {?Map} the view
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
        m.set('args', new JInteger(o.getArgs()));
        m.set('optionalArg', o.hasOptionalArg());
        m.set('required', o.isRequired());
        m.set('type', String(o.getType()));
        m.set('valueSeparator', String(o.getValueSeparator()));
        m.set('since', o.getSince());
        m.set('deprecated', this.depView(o.getDeprecated()));
        m.set('values', [...o.getValuesList()]);
        m.set('string', o.toString());
        return m;
    }

    /**
     * The views of the options.
     * @param {Iterable.<Option>} options the options
     * @returns {Map[]} the views
     */
    optViews(options) {
        const out = [];
        for (const o of options) {
            out.push(this.optView(o));
        }
        return out;
    }

    /**
     * The view of an option of a parsed command line.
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
     * The view of the deprecated attributes of an option.
     * @param {?DeprecatedAttributes} d the attributes
     * @returns {?Map} the view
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
     * The view of an option group.
     * @param {?OptionGroup} g the group
     * @returns {?Map} the view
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
     * The views of the required options: the strings and the groups.
     * @param {?Array} required the required options
     * @returns {?Array} the views
     */
    requiredView(required) {
        if (required === null || required === undefined) {
            return null;
        }
        const out = [];
        for (const o of required) {
            out.push(o instanceof OptionGroup ? this.groupView(o) : o);
        }
        return out;
    }

    /**
     * The view of a value the library built: its class and its text, or the
     * items of an array.
     * @param {*} o the value
     * @returns {?Map} the view
     */
    obj(o) {
        if (o === null || o === undefined) {
            return null;
        }
        const m = new Map();
        const clazz = classOf(o);
        m.set('class', clazz.getName());
        if (clazz.isArray) {
            const items = [];
            for (let i = 0; i < o.items.length; i++) {
                items.push(this.obj(o.items[i]));
            }
            m.set('items', items);
        } else {
            m.set('string', String(o));
        }
        return m;
    }

    /**
     * The strings of an array, or null.
     * @param {?string[]} a the array
     * @returns {?string[]} the strings
     */
    stringList(a) {
        if (a === null || a === undefined) {
            return null;
        }
        return [...a];
    }

    /**
     * The view of the options.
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
     * The view of an option formatter.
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
     * The view of a table.
     * @param {Object} t the table
     * @returns {Map} the view
     */
    tableView(t) {
        const m = new Map();
        m.set('caption', t.caption());
        const styles = [];
        for (const s of t.columnTextStyles()) {
            styles.push(s.toString());
        }
        m.set('styles', styles);
        m.set('headers', [...t.headers()]);
        const rows = [];
        for (const r of t.rows()) {
            rows.push([...r]);
        }
        m.set('rows', rows);
        return m;
    }

    // ---------------------------------------------------- named values

    /**
     * The calls of a member, or none.
     * @param {Map} req the request
     * @param {string} name the member
     * @returns {Call[]} the calls
     */
    member(req, name) {
        return req.has(name) ? this.calls(req.get(name), name) : [];
    }

    /**
     * The calls of a value.
     * @param {*} raw the value
     * @param {string} member the member the value came from
     * @returns {Call[]} the calls
     */
    calls(raw, member) {
        const out = [];
        for (const o of list(raw, member)) {
            out.push(new Call(o));
        }
        return out;
    }

    /**
     * The map of the results.
     * @param {Array} results the results
     * @returns {Map} the view
     */
    results(results) {
        const m = new Map();
        m.set('results', results);
        return m;
    }

    /**
     * Registers the built object under its id.
     * @param {Map} m the spec
     * @param {*} built the built object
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
     * The object a spec refers to, or the error.
     * @param {Map} m the spec
     * @param {Function} kind the class the object must be an instance of
     * @returns {*} the object
     */
    ref(m, kind) {
        const id = m.get('ref');
        const r = typeof id === 'string' ? this.refs.get(id) : null;
        if (!kind.isInstance(r)) {
            throw new RequestError(`bad ref: ${typeof id === 'string' ? id : toJson(id)}`);
        }
        return r;
    }

    // ---------------------------------------------------- spec builders

    /**
     * The option a spec describes.
     * @param {*} v the spec
     * @returns {?Option} the option
     */
    option(v) {
        if (v === null || v === undefined) {
            return null;
        }
        const m = map(v, 'option');
        if (m.has('ref')) {
            return this.ref(m, CLASS_OPTION);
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
            const b = m.has('of') ? optionBuilder(str(m.get('of'), 'of')) : optionBuilder();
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
            option = this.optionBuilderSpec(m);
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
     * Runs the calls of an Option.Builder spec.
     * @param {Object} b the builder
     * @param {Call} c the call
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
                b.deprecated(this.deprecated(c.arg(0), `bad arguments: ${c.sig}`));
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
                b.hasArg(c.b(0));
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
                b.required(c.b(0));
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
                b.valueSeparator(c.c(0));
                break;
            default:
                throw c.unknown();
        }
    }

    /**
     * The option the deprecated OptionBuilder spec describes: every call is
     * checked before any of them runs.
     * @param {Map} m the spec
     * @returns {Option} the option
     */
    optionBuilderSpec(m) {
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
                    steps.push(() => OptionBuilder.hasArg(v));
                    break;
                }
                case 'hasArgs()':
                    c.arity(0);
                    steps.push(() => OptionBuilder.hasArgs());
                    break;
                case 'hasArgs(int)': {
                    c.arity(1);
                    const v = c.i(0);
                    steps.push(() => OptionBuilder.hasArgs(v));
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
                    steps.push(() => OptionBuilder.hasOptionalArgs(v));
                    break;
                }
                case 'isRequired()':
                    c.arity(0);
                    steps.push(() => OptionBuilder.isRequired());
                    break;
                case 'isRequired(boolean)': {
                    c.arity(1);
                    const v = c.b(0);
                    steps.push(() => OptionBuilder.isRequired(v));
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
                    steps.push(() => OptionBuilder.withValueSeparator(v));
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
            return OptionBuilder.create(create);
        }
        return OptionBuilder.create(map(create, 'create').get('char')[0]);
    }

    /**
     * Runs one setter of an option.
     * @param {Option} o the option
     * @param {Call} c the call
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
     * The group a spec describes.
     * @param {*} v the spec
     * @returns {?OptionGroup} the group
     */
    group(v) {
        if (v === null || v === undefined) {
            return null;
        }
        const m = map(v, 'group');
        if (m.has('ref')) {
            return this.ref(m, CLASS_GROUP);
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
     * Runs one call of a group spec.
     * @param {OptionGroup} g the group
     * @param {Call} c the call
     * @returns {boolean} whether the call ran
     */
    groupMutator(g, c) {
        switch (c.sig) {
            case 'addOption(Option)':
                c.arity(1);
                g.addOption(this.option(c.arg(0)));
                return true;
            case 'setRequired(boolean)':
                c.arity(1);
                g.setRequired(c.b(0));
                return true;
            case 'setSelected(Option)': {
                c.arity(1);
                const o = this.option(c.arg(0));
                try {
                    g.setSelected(o);
                } catch (e) {
                    if (e instanceof AlreadySelectedException) {
                        throw new Wrapped(e);
                    }
                    throw e;
                }
                return true;
            }
            default:
                throw c.unknown();
        }
    }

    /**
     * The options a spec describes: the calls, or the pattern.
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
     * Runs one call of an options spec.
     * @param {Options} options the options
     * @param {Call} c the call
     * @returns {boolean} whether the call ran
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
     * The options of a list of option specs.
     * @param {*} v the value
     * @param {Call} c the call
     * @returns {Option[]} the options
     */
    optionList(v, c) {
        if (!Array.isArray(v)) {
            throw c.badArgs();
        }
        const out = [];
        for (const o of v) {
            out.push(this.option(o));
        }
        return out;
    }

    /**
     * The class a value names.
     * @param {*} v the value
     * @param {string} err the error
     * @returns {?JClass} the class
     */
    type(v, err) {
        if (v === null || v === undefined) {
            return null;
        }
        if (typeof v !== 'string') {
            throw new RequestError(err);
        }
        const clazz = TYPE_CLASSES.get(v);
        if (clazz === undefined) {
            throw new RequestError(err);
        }
        return clazz;
    }

    /**
     * The converter a value names.
     * @param {*} v the value
     * @param {string} err the error
     * @returns {?Function} the converter
     */
    converter(v, err) {
        if (v === null || v === undefined) {
            return null;
        }
        if (v instanceof Map) {
            if (!v.has('type') || v.get('type') === null) {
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
     * The deprecated attributes a spec describes.
     * @param {*} v the spec
     * @param {string} err the error
     * @returns {?DeprecatedAttributes} the attributes
     */
    deprecated(v, err) {
        if (v === null || v === undefined) {
            return null;
        }
        if (!(v instanceof Map)) {
            throw new RequestError(err);
        }
        const m = v;
        const d = m.get('description');
        const f = m.get('forRemoval');
        const s = m.get('since');
        if (d !== null && d !== undefined && typeof d !== 'string'
            || m.has('forRemoval') && typeof f !== 'boolean'
            || s !== null && s !== undefined && typeof s !== 'string') {
            throw new RequestError(err);
        }
        const b = deprecatedAttributesBuilder();
        if (m.has('description')) {
            b.setDescription(d);
        }
        if (m.has('forRemoval')) {
            b.setForRemoval(f);
        }
        if (m.has('since')) {
            b.setSince(s);
        }
        return b.get();
    }

    /**
     * The handler a value names.
     * @param {*} v the value
     * @param {string} err the error
     * @returns {?Function} the handler
     */
    handler(v, err) {
        if (v === null || v === undefined) {
            return null;
        }
        if (v === 'default') {
            return DEPRECATED_HANDLER;
        }
        if (v === 'collect') {
            if (this.handled === null) {
                this.handled = [];
            }
            const sink = this.handled;
            return (o) => sink.push(o.getKey());
        }
        throw new RequestError(err);
    }

    /**
     * The comparator a value names.
     * @param {*} v the value
     * @param {string} err the error
     * @returns {?Function} the comparator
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
     * The deprecation format a value names.
     * @param {*} v the value
     * @param {string} err the error
     * @returns {?Function} the format function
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
            return (o) => format('%s [%s]', [getDescription(o), o.getDeprecated()]);
        }
        throw new RequestError(err);
    }

    /**
     * The syntax format a value names.
     * @param {*} v the value
     * @param {string} err the error
     * @returns {?Function} the format function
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
     * The Object a value describes, or the value itself.
     * @param {*} v the value
     * @param {string} err the error
     * @returns {*} the object
     */
    object(v, err) {
        if (v === null || v === undefined || typeof v === 'string' || typeof v === 'boolean') {
            return v;
        }
        if (typeof v === 'number') {
            const d = v;
            if (d === rint(d) && d >= INT_MIN && d <= INT_MAX) {
                return new JInteger(d);
            }
            if (d === rint(d) && d >= -0x8000000000000000 && d < 0x8000000000000000) {
                return new JLong(d);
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
        const value = s;
        try {
            switch (t) {
                case 'java.lang.String':
                    return value;
                case 'java.lang.Boolean':
                    return parseBooleanValue(value);
                case 'java.lang.Character':
                    if (value.length !== 1) {
                        throw new RequestError('bad value');
                    }
                    return new JCharacter(value);
                case 'java.lang.Byte':
                    return new JByte(parseByteValue(value));
                case 'java.lang.Short':
                    return new JShort(parseShortValue(value));
                case 'java.lang.Integer':
                    return new JInteger(parseIntValue(value));
                case 'java.lang.Long':
                    return new JLong(parseLongValue(value));
                case 'java.lang.Float':
                    return new JFloat(parseFloatValue(value));
                case 'java.lang.Double':
                    return new JDouble(parseDouble(value));
                case 'java.math.BigInteger':
                    return parseBigInteger(value);
                case 'java.math.BigDecimal':
                    return parseBigDecimal(value);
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
     * The objects a list describes, or null.
     * @param {*} v the value
     * @param {string} err the error
     * @returns {?JArray} the array
     */
    objects(v, err) {
        if (v === null || v === undefined) {
            return null;
        }
        if (!Array.isArray(v)) {
            throw new RequestError(err);
        }
        const out = new Array(v.length);
        for (let i = 0; i < out.length; i++) {
            out[i] = this.object(v[i], err);
        }
        return new JArray(CLASS_OBJECT_ARRAY, out);
    }

    /**
     * A Supplier argument: null or {"supplies": V}.
     * @param {*} v the value
     * @param {string} err the error
     * @param {function(*): *} convert converts the supplied value
     * @returns {?function(): *} the supplier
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
     * The text style builder a spec describes.
     * @param {*} v the spec
     * @param {string} err the error
     * @returns {Object} the builder
     */
    styleBuilder(v, err) {
        if (!(v instanceof Map)) {
            throw new RequestError(err);
        }
        const m = v;
        const b = textStyleBuilder();
        if (m.has('textStyle')) {
            b.setTextStyle(this.styleBuilder(m.get('textStyle'), err).get());
        }
        if (m.has('alignment')) {
            const a = m.get('alignment');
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
        if (m.has('leftPad')) {
            b.setLeftPad(intValue(m.get('leftPad'), err));
        }
        if (m.has('indent')) {
            b.setIndent(intValue(m.get('indent'), err));
        }
        if (m.has('scalable')) {
            if (typeof m.get('scalable') !== 'boolean') {
                throw new RequestError(err);
            }
            b.setScalable(m.get('scalable'));
        }
        if (m.has('minWidth')) {
            b.setMinWidth(intValue(m.get('minWidth'), err));
        }
        if (m.has('maxWidth')) {
            b.setMaxWidth(intValue(m.get('maxWidth'), err));
        }
        return b;
    }

    /**
     * The text styles a list of specs describes.
     * @param {*} v the list
     * @param {string} err the error
     * @returns {TextStyle[]} the styles
     */
    styles(v, err) {
        if (!Array.isArray(v)) {
            throw new RequestError(err);
        }
        const out = [];
        for (const o of v) {
            out.push(this.styleBuilder(o, err).get());
        }
        return out;
    }

    /**
     * The strings of a list, or the error.
     * @param {*} v the list
     * @param {string} err the error
     * @returns {string[]} the strings
     */
    stringItems(v, err) {
        if (!Array.isArray(v)) {
            throw new RequestError(err);
        }
        const out = [];
        for (const o of v) {
            if (o !== null && typeof o !== 'string') {
                throw new RequestError(err);
            }
            out.push(o);
        }
        return out;
    }

    /**
     * The table a spec describes.
     * @param {*} v the spec
     * @param {string} err the error
     * @returns {Object} the table
     */
    table(v, err) {
        if (!(v instanceof Map)) {
            throw new RequestError(err);
        }
        const m = v;
        const caption = m.get('caption');
        if (caption !== null && caption !== undefined && typeof caption !== 'string') {
            throw new RequestError(err);
        }
        const styles = this.styles(m.get('styles'), err);
        const headers = this.stringItems(m.get('headers'), err);
        if (!Array.isArray(m.get('rows'))) {
            throw new RequestError(err);
        }
        const rows = [];
        for (const r of m.get('rows')) {
            rows.push(this.stringItems(r, err));
        }
        return tableFrom(caption, styles, headers, rows);
    }

    /**
     * The ProbeAppendable a spec describes, over the output.
     * @param {*} v the spec
     * @param {Object} out the output
     * @param {string} err the error
     * @returns {ProbeAppendable} the appendable
     */
    appendable(v, out, err) {
        if (!(v instanceof Map)) {
            throw new RequestError(err);
        }
        const m = v;
        const maxWidth = m.has('maxWidth') ? intValue(m.get('maxWidth'), err) : null;
        const leftPad = m.has('leftPad') ? intValue(m.get('leftPad'), err) : null;
        const indent = m.has('indent') ? intValue(m.get('indent'), err) : null;
        const a = new ProbeAppendable(out);
        if (maxWidth !== null) {
            a.setMaxWidth(maxWidth);
        }
        if (leftPad !== null) {
            a.setLeftPad(leftPad);
        }
        if (indent !== null) {
            a.setIndent(indent);
        }
        return a;
    }
}

/**
 * Tests whether the error is the failure of reading a member of null, which
 * the Java runtime reports as a NullPointerException with no message.
 * @param {*} e the error
 * @returns {boolean} whether the error is a dereference of null
 */
function nullDeref(e) {
    return e instanceof TypeError
        && /^Cannot (?:read propert(?:y|ies)|set propert(?:y|ies)|convert undefined or null)/.test(e.message ?? '');
}

/**
 * The classes of the objects a spec may refer to.
 */
const CLASS_OPTION = new JClass('org.apache.commons.cli.Option', false, (o) => o instanceof Option);
const CLASS_GROUP = new JClass('org.apache.commons.cli.OptionGroup', false, (o) => o instanceof OptionGroup);
const CLASS_OPTIONS = new JClass('org.apache.commons.cli.Options', false, (o) => o instanceof Options);

/**
 * A TextHelpAppendable whose protected members the front end may call.
 */
export class ProbeAppendable extends TextHelpAppendable {
    /**
     * @param {Object} output the output the text goes to
     */
    constructor(output) {
        super(output);
    }

    /**
     * Widens the columns of the table.
     * @param {Object} table the table
     * @returns {Object} the adjusted table
     */
    adjust(table) {
        return this.adjustTableFormat(table);
    }

    /**
     * The queue of the lines the column wraps into.
     * @param {string} text the text
     * @param {TextStyle} style the style
     * @returns {string[]} the queue
     */
    columnQueue(text, style) {
        return this.makeColumnQueue(text, style);
    }

    /**
     * Scales the style a builder holds down.
     * @param {Object} builder the builder
     * @param {number} fraction the fraction
     * @returns {Object} the builder
     */
    resizeBuilder(builder, fraction) {
        return super.resizeBuilder(builder, fraction);
    }

    /**
     * Writes the queues of the columns side by side.
     * @param {Array[]} queues the queues
     * @param {TextStyle[]} styles the styles
     */
    writeQueues(queues, styles) {
        return this.writeColumnQueues(queues, styles);
    }
}

// ---------------------------------------------------- the value helpers

/**
 * The map of the member.
 */
export function map(v, member) {
    if (!(v instanceof Map)) {
        throw new RequestError(`bad member: ${member}`);
    }
    return v;
}

/**
 * The list of the member.
 */
export function list(v, member) {
    if (!Array.isArray(v)) {
        throw new RequestError(`bad member: ${member}`);
    }
    return v;
}

/**
 * The string of the member.
 */
export function str(v, member) {
    if (v !== null && v !== undefined && typeof v !== 'string') {
        throw new RequestError(`bad member: ${member}`);
    }
    return v;
}

/**
 * The boolean of the member.
 */
export function bool(v, member) {
    if (typeof v !== 'boolean') {
        throw new RequestError(`bad member: ${member}`);
    }
    return v;
}

/**
 * The int of the member.
 */
export function integer(v, err) {
    if (typeof v !== 'number') {
        throw new RequestError(err);
    }
    const d = v;
    if (d !== rint(d) || d < INT_MIN || d > INT_MAX) {
        throw new RequestError(err);
    }
    return Math.trunc(d);
}

/**
 * The int of a member, with the error the front end names.
 */
export function intValue(v, err) {
    return integer(v, err);
}

/**
 * The strings of the member.
 */
export function strings(v, member) {
    const out = [];
    for (const o of list(v, member)) {
        out.push(str(o, member));
    }
    return out;
}

/**
 * The value of Boolean.valueOf.
 */
export function parseBooleanValue(value) {
    if (value === 'true') {
        return true;
    }
    return false;
}

/**
 * The double nearest the value, ties to even, the way Math.rint works.
 * @param {number} d the value
 * @returns {number} the nearest integer
 */
function rint(d) {
    const f = Math.floor(d);
    const diff = d - f;
    if (diff === 0.5) {
        return f % 2 === 0 ? f : f + 1;
    }
    return Math.round(d);
}

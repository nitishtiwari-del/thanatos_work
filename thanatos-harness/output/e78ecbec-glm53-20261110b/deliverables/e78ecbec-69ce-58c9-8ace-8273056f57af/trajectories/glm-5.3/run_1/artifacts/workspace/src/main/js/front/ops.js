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
 * The operations a request names, the port of the operation bodies of the
 * reference command's front end: every op builds the objects its spec
 * describes and runs the calls the request makes on them.
 */

import { RequestError, toJson } from './json.js';
import { Wrapped, map, list, str, bool } from './request.js';
import { Option } from '../cli/option.js';
import { OptionGroup } from '../cli/option-group.js';
import { CommandLine, builder as commandLineBuilder } from '../cli/command-line.js';
import { DefaultParser, NonOptionAction, builder as defaultParserBuilder } from '../cli/default-parser.js';
import { Parser } from '../cli/parser.js';
import { PosixParser } from '../cli/posix-parser.js';
import { GnuParser } from '../cli/gnu-parser.js';
import { BasicParser } from '../cli/basic-parser.js';
import { parsePattern, getValueType, getValueClass, isValueCode } from '../cli/pattern-option-builder.js';
import {
    createValue, createValueAsObject, createNumber, createFile, createFiles, createURL, createDate,
    createClass, createObject, openFile, TypeHandler, getDefault,
} from '../cli/type-handler.js';
import { HelpFormatter, getDescription, builder as helpFormatterBuilder } from '../cli/help-formatter.js';
import { builder as helpBuilder } from '../help/help-formatter.js';
import { OptionFormatter, builder as optionFormatterBuilder } from '../help/option-formatter.js';
import { TextHelpAppendable, indexOfWrap } from '../help/text-help-appendable.js';
import { JInteger, JArray } from '../java/numbers.js';
import { CLASS_OBJECT_ARRAY } from '../java/classes.js';
import { Properties } from '../java/hashtable.js';
import { JStringBuilder } from '../java/strings.js';
import { StringWriter, PrintWriter } from '../java/io.js';
import { IllegalArgumentException } from '../java/errors.js';

/**
 * Handles one request: dispatches to its operation.
 * @param {Request} request the request
 * @param {Map} req the request object
 * @returns {Map} the response
 */
export function handle(request, req) {
    const op = req.get('op');
    if (typeof op !== 'string') {
        throw new RequestError(`unknown op: ${req.has('op') ? toJson(op) : 'undefined'}`);
    }
    switch (op) {
        case 'parse':
            return parseOp(request, req);
        case 'commandLine':
            return commandLineOp(request, req);
        case 'option':
            return optionOp(request, req);
        case 'options':
            return optionsOp(request, req);
        case 'group':
            return groupOp(request, req);
        case 'pattern':
            return patternOp(request, req);
        case 'convert':
            return convertOp(request, req);
        case 'helpFormatter':
            return helpFormatterOp(request, req);
        case 'help':
            return helpOp(request, req);
        case 'optionFormatter':
            return optionFormatterOp(request, req);
        case 'textHelp':
            return textHelpOp(request, req);
        case 'textStyle':
            return textStyleOp(request, req);
        default:
            throw new RequestError(`unknown op: ${toJson(op)}`);
    }
}

// ------------------------------------------------------------------ parse

/**
 * The parse operation: one parser over one options spec, with the parses the
 * request makes.
 */
function parseOp(request, req) {
    const kind = req.has('parser') ? req.get('parser') : 'DefaultParser';
    let parser;
    if (kind === 'DefaultParser') {
        if (req.has('builder')) {
            const b = map(req.get('builder'), 'builder');
            const builder = defaultParserBuilder();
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
                builder.setDeprecatedHandler(request.handler(b.get('deprecatedHandler'), 'bad member: deprecatedHandler'));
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
    const options = request.options(req.has('options') ? req.get('options') : []);
    const out = [];
    for (const p of list(req.has('parses') ? req.get('parses') : [], 'parses')) {
        out.push(parseCall(request, parser, options, map(p, 'parses')));
    }
    return request.results(out);
}

/**
 * One parse of the parse operation, with the queries over its command line.
 */
function parseCall(request, parser, options, p) {
    let args;
    if (p.has('args') && p.get('args') !== null && p.get('args') !== undefined) {
        const l = list(p.get('args'), 'args');
        args = new Array(l.length);
        for (let i = 0; i < args.length; i++) {
            args[i] = str(l[i], 'args');
        }
    } else {
        args = null;
    }
    const hasProps = p.has('properties');
    let props = null;
    if (hasProps && p.get('properties') !== null && p.get('properties') !== undefined) {
        props = new Properties();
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
            if (!Object.hasOwn(NON_OPTION_ACTIONS, a)) {
                throw new RequestError('bad member: nonOptionAction');
            }
            action = NON_OPTION_ACTIONS[a];
        }
    }
    const queries = request.member(p, 'queries');
    const mark = request.handled === null ? 0 : request.handled.length;
    const fprops = props;
    const faction = action;
    const parsed = request.guarded(() => {
        if (hasAction) {
            return parser.parseWithAction(options, fprops, faction, args);
        }
        if (hasProps && hasStop) {
            return parser instanceof DefaultParser ? parser.parseWithPropertiesAndStop(options, args, fprops, stop)
                : parser.parseWithPropertiesAndStop(options, args, fprops, stop);
        }
        if (hasProps) {
            return parser instanceof DefaultParser ? parser.parseWithProperties(options, args, fprops)
                : parser.parseWithProperties(options, args, fprops);
        }
        if (hasStop) {
            return parser.parseWithStop(options, args, stop);
        }
        return parser.parse(options, args);
    });
    if (!(parsed instanceof CommandLine)) {
        return parsed;
    }
    return commandLineResult(request, parsed, queries, mark);
}

/** The NonOptionAction values the request names, by name. */
const NON_OPTION_ACTIONS = {
    STOP: NonOptionAction.STOP,
    IGNORE: NonOptionAction.IGNORE,
    THROW: NonOptionAction.THROW,
};

/**
 * The result of a parse: the arguments, the options, the queries and the keys
 * a collect handler collected.
 */
function commandLineResult(request, cl, queries, mark) {
    const results = [];
    for (const q of queries) {
        results.push(query(request, cl, q));
    }
    const m = new Map();
    m.set('args', [...cl.getArgList()]);
    const opts = [];
    for (const o of cl.getOptions()) {
        opts.push(request.compact(o));
    }
    m.set('options', opts);
    m.set('queries', results);
    if (request.handled !== null) {
        m.set('handled', request.handled.slice(mark));
    }
    return m;
}

/** The first parameter of a CommandLine query: its declared type and value. */
class Sel {
    /**
     * @param {string} type the declared type
     * @param {*} value the value
     */
    constructor(type, value) {
        this.type = type;
        this.value = value;
    }

    /**
     * @returns {string} the char value
     */
    ch() {
        return this.value;
    }

    /**
     * @returns {string} the String value
     */
    str() {
        return this.value;
    }

    /**
     * @returns {Option} the Option value
     */
    option() {
        return this.value;
    }

    /**
     * @returns {OptionGroup} the OptionGroup value
     */
    group() {
        return this.value;
    }
}

/** The CommandLine query overloads: name -> the second parameter types it takes. */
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
 * Whether the query takes the type as its first parameter.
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
 * One query over a command line.
 */
function query(request, cl, c) {
    switch (c.sig) {
        case 'getArgList()':
            c.arity(0);
            return request.guarded(() => [...cl.getArgList()]);
        case 'getArgs()':
            c.arity(0);
            return request.guarded(() => request.stringList(cl.getArgs()));
        case 'getOptions()':
            c.arity(0);
            return request.guarded(() => {
                const out = [];
                for (const o of cl.getOptions()) {
                    out.push(request.compact(o));
                }
                return out;
            });
        case 'iterator()':
            c.arity(0);
            return request.guarded(() => {
                const out = [];
                for (const o of cl.iterator()) {
                    out.push(request.compact(o));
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
        || !selectorAllowed(name, t0) || t1 === '' && types.length === 2 || !seconds.includes(t1)) {
        throw c.unknown();
    }
    c.arity(types.length);
    const err = `bad arguments: ${c.sig}`;
    let sel;
    switch (t0) {
        case 'char':
            sel = new Sel(t0, c.c(0));
            break;
        case 'String':
            sel = new Sel(t0, c.s(0));
            break;
        case 'Option':
            sel = new Sel(t0, request.option(c.arg(0)));
            break;
        default:
            sel = new Sel(t0, request.group(c.arg(0)));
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
            second = request.object(c.arg(1), err);
            break;
        case 'Object[]':
            second = request.objects(c.arg(1), err);
            break;
        default:
            if (name === 'getParsedOptionValues') {
                second = request.supplier(c.arg(1), err, (v) => request.objects(v, err));
            } else if (name === 'getParsedOptionValue') {
                second = request.supplier(c.arg(1), err, (v) => request.object(v, err));
            } else {
                second = request.supplier(c.arg(1), err, (v) => {
                    if (v !== null && v !== undefined && typeof v !== 'string') {
                        throw new RequestError(err);
                    }
                    return v;
                });
            }
            break;
    }
    return request.guarded(() => dispatchQuery(request, cl, name, sel, t1, second));
}

/**
 * Dispatches one query to the method of the command line.
 */
function dispatchQuery(request, cl, name, sel, t1, second) {
    const t0 = sel.type;
    switch (name) {
        case 'hasOption':
            switch (t0) {
                case 'char':
                    return cl.hasOptionChar(sel.ch());
                case 'String':
                    return cl.hasOptionByName(sel.str());
                case 'Option':
                    return cl.hasOption(sel.option());
                default:
                    return cl.hasOptionGroup(sel.group());
            }
        case 'getOptionValues':
            switch (t0) {
                case 'char':
                    return request.stringList(cl.getOptionValuesChar(sel.ch()));
                case 'String':
                    return request.stringList(cl.getOptionValuesByName(sel.str()));
                case 'Option':
                    return request.stringList(cl.getOptionValuesOf(sel.option()));
                default:
                    return request.stringList(cl.getOptionValuesOfGroup(sel.group()));
            }
        case 'getOptionCount':
            switch (t0) {
                case 'char':
                    return new JInteger(cl.getOptionCountChar(sel.ch()));
                case 'String':
                    return new JInteger(cl.getOptionCountByName(sel.str()));
                default:
                    return new JInteger(cl.getOptionCount(sel.option()));
            }
        case 'getOptionObject':
            return t0 === 'char' ? request.obj(cl.getOptionObjectChar(sel.ch()))
                : request.obj(cl.getOptionObject(sel.str()));
        case 'getOptionProperties':
            return t0 === 'String' ? request.obj(cl.getOptionProperties(sel.str()))
                : request.obj(cl.getOptionPropertiesOf(sel.option()));
        case 'getOptionValue':
            if (t1 === '') {
                switch (t0) {
                    case 'char':
                        return cl.getOptionValueChar(sel.ch());
                    case 'String':
                        return cl.getOptionValueByName(sel.str());
                    case 'Option':
                        return cl.getOptionValue(sel.option());
                    default:
                        return cl.getOptionValueOfGroup(sel.group());
                }
            }
            if (t1 === 'String') {
                const d = second;
                switch (t0) {
                    case 'char':
                        return cl.getOptionValueCharDefault(sel.ch(), d);
                    case 'String':
                        return cl.getOptionValueByNameDefault(sel.str(), d);
                    case 'Option':
                        return cl.getOptionValueDefault(sel.option(), d);
                    default:
                        return cl.getOptionValueOfGroupDefault(sel.group(), d);
                }
            }
            const ds = second;
            switch (t0) {
                case 'char':
                    return cl.getOptionValueCharSupplier(sel.ch(), ds);
                case 'String':
                    return cl.getOptionValueByNameSupplier(sel.str(), ds);
                case 'Option':
                    return cl.getOptionValueSupplier(sel.option(), ds);
                default:
                    return cl.getOptionValueOfGroupSupplier(sel.group(), ds);
            }
        case 'getParsedOptionValue':
            if (t1 === '') {
                switch (t0) {
                    case 'char':
                        return request.obj(cl.getParsedOptionValueChar(sel.ch()));
                    case 'String':
                        return request.obj(cl.getParsedOptionValueByName(sel.str()));
                    case 'Option':
                        return request.obj(cl.getParsedOptionValue(sel.option()));
                    default:
                        return request.obj(cl.getParsedOptionValueOfGroup(sel.group()));
                }
            }
            if (t1 === 'Object') {
                const d = second;
                switch (t0) {
                    case 'char':
                        return request.obj(cl.getParsedOptionValueCharDefault(sel.ch(), d));
                    case 'String':
                        return request.obj(cl.getParsedOptionValueByNameDefault(sel.str(), d));
                    case 'Option':
                        return request.obj(cl.getParsedOptionValueDefault(sel.option(), d));
                    default:
                        return request.obj(cl.getParsedOptionValueOfGroupDefault(sel.group(), d));
                }
            }
            const ps = second;
            switch (t0) {
                case 'char':
                    return request.obj(cl.getParsedOptionValueCharSupplier(sel.ch(), ps));
                case 'String':
                    return request.obj(cl.getParsedOptionValueByNameSupplier(sel.str(), ps));
                case 'Option':
                    return request.obj(cl.getParsedOptionValueSupplier(sel.option(), ps));
                default:
                    return request.obj(cl.getParsedOptionValueOfGroupSupplier(sel.group(), ps));
            }
        case 'getParsedOptionValues':
            if (t1 === '') {
                switch (t0) {
                    case 'char':
                        return request.obj(cl.getParsedOptionValuesChar(sel.ch()));
                    case 'String':
                        return request.obj(cl.getParsedOptionValuesByName(sel.str()));
                    case 'Option':
                        return request.obj(cl.getParsedOptionValues(sel.option()));
                    default:
                        return request.obj(cl.getParsedOptionValuesOfGroup(sel.group()));
                }
            }
            if (t1 === 'Object[]') {
                const d = second;
                switch (t0) {
                    case 'char':
                        return request.obj(cl.getParsedOptionValuesCharDefault(sel.ch(), d));
                    case 'String':
                        return request.obj(cl.getParsedOptionValuesByNameDefault(sel.str(), d));
                    case 'Option':
                        return request.obj(cl.getParsedOptionValuesDefault(sel.option(), d));
                    default:
                        return request.obj(cl.getParsedOptionValuesOfGroupDefault(sel.group(), d));
                }
            }
            const as = second;
            switch (t0) {
                case 'char':
                    return request.obj(cl.getParsedOptionValuesCharSupplier(sel.ch(), as));
                case 'String':
                    return request.obj(cl.getParsedOptionValuesByNameSupplier(sel.str(), as));
                case 'Option':
                    return request.obj(cl.getParsedOptionValuesSupplier(sel.option(), as));
                default:
                    return request.obj(cl.getParsedOptionValuesOfGroupSupplier(sel.group(), as));
            }
        default:
            throw new Error(name);
    }
}

// ------------------------------------------------------------------ commandLine

/**
 * The commandLine operation: a CommandLine built directly, with the queries
 * the request makes on it.
 */
function commandLineOp(request, req) {
    const b = commandLineBuilder();
    for (const c of request.member(req, 'builder')) {
        switch (c.sig) {
            case 'addArg(String)':
                c.arity(1);
                b.addArg(c.s(0));
                break;
            case 'addOption(Option)':
                c.arity(1);
                b.addOption(request.option(c.arg(0)));
                break;
            case 'setDeprecatedHandler(Consumer)':
                c.arity(1);
                b.setDeprecatedHandler(request.handler(c.arg(0), `bad arguments: ${c.sig}`));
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
    return commandLineResult(request, cl, request.member(req, 'queries'), 0);
}

// ------------------------------------------------------------------ option

/**
 * The option operation: the calls the request makes on one option.
 */
function optionOp(request, req) {
    const o = request.option(req.get('option'));
    if (o === null || o === undefined) {
        throw new RequestError('bad member: option');
    }
    const out = [];
    for (const c of request.member(req, 'calls')) {
        out.push(optionCall(request, o, c));
    }
    return request.results(out);
}

/**
 * One call on an option.
 */
function optionCall(request, o, c) {
    switch (c.sig) {
        case 'addValue(String)': {
            c.arity(1);
            const v = c.s(0);
            return request.guarded(() => o.addValue(v));
        }
        case 'clone()':
            c.arity(0);
            return request.guarded(() => request.optView(o.clone()));
        case 'equals(Option)': {
            c.arity(1);
            const other = request.option(c.arg(0));
            return request.guarded(() => o.equals(other));
        }
        case 'equals(String)': {
            c.arity(1);
            const other = c.s(0);
            return request.guarded(() => o.equals(other));
        }
        case 'getArgName()':
            c.arity(0);
            return request.guarded(() => o.getArgName());
        case 'getArgs()':
            c.arity(0);
            return request.guarded(() => new JInteger(o.getArgs()));
        case 'getConverter(String)': {
            c.arity(1);
            const v = c.s(0);
            return request.guarded(() => request.obj(o.getConverter()(v)));
        }
        case 'getDeprecated()':
            c.arity(0);
            return request.guarded(() => request.depView(o.getDeprecated()));
        case 'getDescription()':
            c.arity(0);
            return request.guarded(() => o.getDescription());
        case 'getId()':
            c.arity(0);
            return request.guarded(() => new JInteger(o.getId()));
        case 'getKey()':
            c.arity(0);
            return request.guarded(() => o.getKey());
        case 'getLongOpt()':
            c.arity(0);
            return request.guarded(() => o.getLongOpt());
        case 'getOpt()':
            c.arity(0);
            return request.guarded(() => o.getOpt());
        case 'getSince()':
            c.arity(0);
            return request.guarded(() => o.getSince());
        case 'getType()':
            c.arity(0);
            return request.guarded(() => request.obj(o.getType()));
        case 'getValue()':
            c.arity(0);
            return request.guarded(() => o.getValue());
        case 'getValue(int)': {
            c.arity(1);
            const i = c.i(0);
            return request.guarded(() => o.getValue(i));
        }
        case 'getValue(String)': {
            c.arity(1);
            const d = c.s(0);
            return request.guarded(() => o.getValue(d));
        }
        case 'getValueSeparator()':
            c.arity(0);
            return request.guarded(() => String(o.getValueSeparator()));
        case 'getValues()':
            c.arity(0);
            return request.guarded(() => request.stringList(o.getValues()));
        case 'getValuesList()':
            c.arity(0);
            return request.guarded(() => [...o.getValuesList()]);
        case 'hasArg()':
            c.arity(0);
            return request.guarded(() => o.hasArg());
        case 'hasArgName()':
            c.arity(0);
            return request.guarded(() => o.hasArgName());
        case 'hasArgs()':
            c.arity(0);
            return request.guarded(() => o.hasArgs());
        case 'hasLongOpt()':
            c.arity(0);
            return request.guarded(() => o.hasLongOpt());
        case 'hasOptionalArg()':
            c.arity(0);
            return request.guarded(() => o.hasOptionalArg());
        case 'hasValueSeparator()':
            c.arity(0);
            return request.guarded(() => o.hasValueSeparator());
        case 'hashCode()':
            c.arity(0);
            return request.guarded(() => new JInteger(o.hashCode()));
        case 'isDeprecated()':
            c.arity(0);
            return request.guarded(() => o.isDeprecated());
        case 'isRequired()':
            c.arity(0);
            return request.guarded(() => o.isRequired());
        case 'toString()':
            c.arity(0);
            return request.guarded(() => o.toString());
        default:
            if (request.setter(o, c)) {
                return null;
            }
            throw c.unknown();
    }
}

// ------------------------------------------------------------------ options

/**
 * The options operation: the calls the request makes on one Options.
 */
function optionsOp(request, req) {
    const options = request.options(req.has('options') ? req.get('options') : []);
    const out = [];
    for (const c of request.member(req, 'calls')) {
        out.push(optionsCall(request, options, c));
    }
    return request.results(out);
}

/**
 * One call on an Options.
 */
function optionsCall(request, options, c) {
    switch (c.sig) {
        case 'addOption(Option)': {
            c.arity(1);
            const o = request.option(c.arg(0));
            return request.guarded(() => {
                options.addOption(o);
                return null;
            });
        }
        case 'addOption(String,String)': {
            c.arity(2);
            const a = c.s(0);
            const b = c.s(1);
            return request.guarded(() => {
                options.addOption(a, b);
                return null;
            });
        }
        case 'addOption(String,boolean,String)': {
            c.arity(3);
            const a = c.s(0);
            const b = c.b(1);
            const d = c.s(2);
            return request.guarded(() => {
                options.addOption(a, b, d);
                return null;
            });
        }
        case 'addOption(String,String,boolean,String)':
        case 'addRequiredOption(String,String,boolean,String)': {
            c.arity(4);
            const a = c.s(0);
            const l = c.s(1);
            const b = c.b(2);
            const d = c.s(3);
            const required = c.sig.startsWith('addRequired');
            return request.guarded(() => {
                if (required) {
                    options.addRequiredOption(a, l, b, d);
                } else {
                    options.addOption(a, l, b, d);
                }
                return null;
            });
        }
        case 'addOptionGroup(OptionGroup)': {
            c.arity(1);
            const g = request.group(c.arg(0));
            return request.guarded(() => {
                options.addOptionGroup(g);
                return null;
            });
        }
        case 'addOptions(Options)': {
            c.arity(1);
            const other = request.options(c.arg(0));
            return request.guarded(() => {
                options.addOptions(other);
                return null;
            });
        }
        case 'getMatchingOptions(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => [...options.getMatchingOptions(s)]);
        }
        case 'getOption(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => request.optView(options.getOption(s)));
        }
        case 'getOptionGroup(Option)': {
            c.arity(1);
            const o = request.option(c.arg(0));
            return request.guarded(() => request.groupView(options.getOptionGroup(o)));
        }
        case 'getOptions()':
            c.arity(0);
            return request.guarded(() => request.optViews(options.getOptions()));
        case 'getRequiredOptions()':
            c.arity(0);
            return request.guarded(() => request.requiredView(options.getRequiredOptions()));
        case 'hasLongOption(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => options.hasLongOption(s));
        }
        case 'hasOption(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => options.hasOption(s));
        }
        case 'hasShortOption(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => options.hasShortOption(s));
        }
        case 'toString()':
            c.arity(0);
            return request.guarded(() => options.toString());
        default:
            throw c.unknown();
    }
}

// ------------------------------------------------------------------ group

/**
 * The group operation: the calls the request makes on one group.
 */
function groupOp(request, req) {
    const g = request.group(req.get('group'));
    if (g === null || g === undefined) {
        throw new RequestError('bad member: group');
    }
    const out = [];
    for (const c of request.member(req, 'calls')) {
        switch (c.sig) {
            case 'addOption(Option)': {
                c.arity(1);
                const o = request.option(c.arg(0));
                out.push(request.guarded(() => {
                    g.addOption(o);
                    return null;
                }));
                break;
            }
            case 'setRequired(boolean)': {
                c.arity(1);
                const b = c.b(0);
                out.push(request.guarded(() => {
                    g.setRequired(b);
                    return null;
                }));
                break;
            }
            case 'setSelected(Option)': {
                c.arity(1);
                const o = request.option(c.arg(0));
                out.push(request.guarded(() => {
                    g.setSelected(o);
                    return null;
                }));
                break;
            }
            case 'getNames()':
                c.arity(0);
                out.push(request.guarded(() => [...g.getNames()]));
                break;
            case 'getOptions()':
                c.arity(0);
                out.push(request.guarded(() => request.optViews(g.getOptions())));
                break;
            case 'getSelected()':
                c.arity(0);
                out.push(request.guarded(() => g.getSelected()));
                break;
            case 'isRequired()':
                c.arity(0);
                out.push(request.guarded(() => g.isRequired()));
                break;
            case 'isSelected()':
                c.arity(0);
                out.push(request.guarded(() => g.isSelected()));
                break;
            case 'toString()':
                c.arity(0);
                out.push(request.guarded(() => g.toString()));
                break;
            default:
                throw c.unknown();
        }
    }
    return request.results(out);
}

// ------------------------------------------------------------------ pattern

/**
 * The pattern operation: the options a pattern describes, and the value
 * classes of its letters.
 */
function patternOp(request, req) {
    const out = [];
    for (const c of request.member(req, 'calls')) {
        switch (c.sig) {
            case 'parsePattern(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.optionsView(parsePattern(s))));
                break;
            }
            case 'getValueType(char)': {
                c.arity(1);
                const ch = c.c(0);
                out.push(request.guarded(() => request.obj(getValueType(ch))));
                break;
            }
            case 'getValueClass(char)': {
                c.arity(1);
                const ch = c.c(0);
                out.push(request.guarded(() => request.obj(getValueClass(ch))));
                break;
            }
            case 'isValueCode(char)': {
                c.arity(1);
                const ch = c.c(0);
                out.push(request.guarded(() => isValueCode(ch)));
                break;
            }
            default:
                throw c.unknown();
        }
    }
    return request.results(out);
}

// ------------------------------------------------------------------ convert

/**
 * The convert operation: the conversions of the TypeHandler and the
 * Converter constants.
 */
function convertOp(request, req) {
    const out = [];
    for (const c of request.member(req, 'calls')) {
        switch (c.sig) {
            case 'createValue(String,Class)': {
                c.arity(2);
                const s = c.s(0);
                const t = request.type(c.arg(1), `bad arguments: ${c.sig}`);
                out.push(request.guarded(() => request.obj(createValue(s, t))));
                break;
            }
            case 'createValue(String,Object)': {
                c.arity(2);
                const s = c.s(0);
                const t = request.type(c.arg(1), `bad arguments: ${c.sig}`);
                out.push(request.guarded(() => request.obj(createValueAsObject(s, t))));
                break;
            }
            case 'createNumber(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.obj(createNumber(s))));
                break;
            }
            case 'createFile(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.obj(createFile(s))));
                break;
            }
            case 'createFiles(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.obj(createFiles(s))));
                break;
            }
            case 'createURL(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.obj(createURL(s))));
                break;
            }
            case 'createDate(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.obj(createDate(s))));
                break;
            }
            case 'createClass(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.obj(createClass(s))));
                break;
            }
            case 'createObject(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.obj(createObject(s))));
                break;
            }
            case 'openFile(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => request.obj(openFile(s))));
                break;
            }
            case 'getConverter(Class,String)': {
                c.arity(2);
                const t = request.type(c.arg(0), `bad arguments: ${c.sig}`);
                const s = c.s(1);
                out.push(request.guarded(() => request.obj(getDefault().getConverter(t)(s))));
                break;
            }
            case 'apply(Converter,String)': {
                c.arity(2);
                const conv = request.converter(c.arg(0), `bad arguments: ${c.sig}`);
                if (conv === null || conv === undefined) {
                    throw c.badArgs();
                }
                const s = c.s(1);
                out.push(request.guarded(() => request.obj(conv(s))));
                break;
            }
            case 'newTypeHandler(Map,Class,String)': {
                c.arity(3);
                const converterMap = new Map();
                for (const e of list(c.arg(0))) {
                    if (!Array.isArray(e)) {
                        throw c.badArgs();
                    }
                    const kv = e;
                    if (kv.length !== 2) {
                        throw c.badArgs();
                    }
                    converterMap.set(request.type(kv[0], `bad arguments: ${c.sig}`),
                        request.converter(kv[1], `bad arguments: ${c.sig}`));
                }
                const t = request.type(c.arg(1), `bad arguments: ${c.sig}`);
                const s = c.s(2);
                out.push(request.guarded(() => request.obj(new TypeHandler(converterMap).getConverter(t)(s))));
                break;
            }
            default:
                throw c.unknown();
        }
    }
    return request.results(out);
}

// ------------------------------------------------------------------ deprecated HelpFormatter

/**
 * The helpFormatter operation: the deprecated HelpFormatter, with the writer
 * its builder prints to.
 */
function helpFormatterOp(request, req) {
    let hf;
    let writer = null;
    if (req.has('builder')) {
        const b = map(req.get('builder'), 'builder');
        const builder = helpFormatterBuilder();
        if (b.has('printWriter')) {
            if (bool(b.get('printWriter'), 'printWriter')) {
                writer = new StringWriter();
                builder.setPrintWriter(new PrintWriter(writer));
            }
        }
        if (b.has('showDeprecated')) {
            const v = b.get('showDeprecated');
            if (typeof v === 'boolean') {
                builder.setShowDeprecated(v);
            } else {
                builder.setShowDeprecated(request.deprecatedFormat(v, 'bad member: showDeprecated'));
            }
        }
        if (b.has('showSince')) {
            builder.setShowSince(bool(b.get('showSince'), 'showSince'));
        }
        hf = builder.get();
    } else {
        hf = new HelpFormatter();
    }
    const out = [];
    for (const c of request.member(req, 'calls')) {
        out.push(helpFormatterCall(request, hf, c));
    }
    const m = request.results(out);
    if (writer !== null) {
        m.set('writer', writer.toString());
    }
    return m;
}

/**
 * Runs one call with a fresh writer, returning the text it printed.
 */
function printed(request, body) {
    const sw = new StringWriter();
    const pw = new PrintWriter(sw);
    const r = request.guarded(() => {
        body(pw);
        return null;
    });
    pw.flush();
    if (r !== null && r !== undefined) {
        return r;
    }
    return sw.toString();
}

/**
 * One call on the deprecated HelpFormatter.
 */
function helpFormatterCall(request, hf, c) {
    switch (c.sig) {
        case 'printHelp(String,Options)': {
            c.arity(2);
            const a = c.s(0);
            const o = request.options(c.arg(1));
            return request.guarded(() => {
                hf.printHelp(a, o);
                return null;
            });
        }
        case 'printHelp(String,Options,boolean)': {
            c.arity(3);
            const a = c.s(0);
            const o = request.options(c.arg(1));
            const u = c.b(2);
            return request.guarded(() => {
                hf.printHelpWithUsage(a, o, u);
                return null;
            });
        }
        case 'printHelp(String,String,Options,String)': {
            c.arity(4);
            const a = c.s(0);
            const h = c.s(1);
            const o = request.options(c.arg(2));
            const f = c.s(3);
            return request.guarded(() => {
                hf.printHelpAll(a, h, o, f);
                return null;
            });
        }
        case 'printHelp(String,String,Options,String,boolean)': {
            c.arity(5);
            const a = c.s(0);
            const h = c.s(1);
            const o = request.options(c.arg(2));
            const f = c.s(3);
            const u = c.b(4);
            return request.guarded(() => {
                hf.printHelpAllUsage(a, h, o, f, u);
                return null;
            });
        }
        case 'printHelp(int,String,String,Options,String)': {
            c.arity(5);
            const w = c.i(0);
            const a = c.s(1);
            const h = c.s(2);
            const o = request.options(c.arg(3));
            const f = c.s(4);
            return request.guarded(() => {
                hf.printHelpWidth(w, a, h, o, f);
                return null;
            });
        }
        case 'printHelp(int,String,String,Options,String,boolean)': {
            c.arity(6);
            const w = c.i(0);
            const a = c.s(1);
            const h = c.s(2);
            const o = request.options(c.arg(3));
            const f = c.s(4);
            const u = c.b(5);
            return request.guarded(() => {
                hf.printHelpWidthUsage(w, a, h, o, f, u);
                return null;
            });
        }
        case 'printHelp(PrintWriter,int,String,String,Options,int,int,String)': {
            c.arity(7);
            const w = c.i(0);
            const a = c.s(1);
            const h = c.s(2);
            const o = request.options(c.arg(3));
            const lp = c.i(4);
            const dp = c.i(5);
            const f = c.s(6);
            return printed(request, (pw) => hf.printHelpPads(pw, w, a, h, o, lp, dp, f));
        }
        case 'printHelp(PrintWriter,int,String,String,Options,int,int,String,boolean)': {
            c.arity(8);
            const w = c.i(0);
            const a = c.s(1);
            const h = c.s(2);
            const o = request.options(c.arg(3));
            const lp = c.i(4);
            const dp = c.i(5);
            const f = c.s(6);
            const u = c.b(7);
            return printed(request, (pw) => hf.printHelpPadsUsage(pw, w, a, h, o, lp, dp, f, u));
        }
        case 'printOptions(PrintWriter,int,Options,int,int)': {
            c.arity(4);
            const w = c.i(0);
            const o = request.options(c.arg(1));
            const lp = c.i(2);
            const dp = c.i(3);
            return printed(request, (pw) => hf.printOptionsPads(pw, w, o, lp, dp));
        }
        case 'printUsage(PrintWriter,int,String)': {
            c.arity(2);
            const w = c.i(0);
            const a = c.s(1);
            return printed(request, (pw) => hf.printUsage(pw, w, a));
        }
        case 'printUsage(PrintWriter,int,String,Options)': {
            c.arity(3);
            const w = c.i(0);
            const a = c.s(1);
            const o = request.options(c.arg(2));
            return printed(request, (pw) => hf.printUsageWithOptions(pw, w, a, o));
        }
        case 'printWrapped(PrintWriter,int,int,String)': {
            c.arity(3);
            const w = c.i(0);
            const t = c.i(1);
            const s = c.s(2);
            return printed(request, (pw) => hf.printWrappedTab(pw, w, t, s));
        }
        case 'printWrapped(PrintWriter,int,String)': {
            c.arity(2);
            const w = c.i(0);
            const s = c.s(1);
            return printed(request, (pw) => hf.printWrapped(pw, w, s));
        }
        case 'renderOptions(StringBuffer,int,Options,int,int)': {
            c.arity(5);
            const sb = new JStringBuilder(nonNull(c.s(0), c));
            const w = c.i(1);
            const o = request.options(c.arg(2));
            const lp = c.i(3);
            const dp = c.i(4);
            const r = request.guarded(() => {
                hf.renderOptions(sb, w, o, lp, dp);
                return null;
            });
            return r !== null && r !== undefined ? r : sb.toString();
        }
        case 'renderWrappedText(StringBuffer,int,int,String)': {
            c.arity(4);
            const sb = new JStringBuilder(nonNull(c.s(0), c));
            const w = c.i(1);
            const t = c.i(2);
            const s = c.s(3);
            const r = request.guarded(() => {
                hf.renderWrappedText(sb, w, t, s);
                return null;
            });
            return r !== null && r !== undefined ? r : sb.toString();
        }
        case 'findWrapPos(String,int,int)': {
            c.arity(3);
            const s = c.s(0);
            const w = c.i(1);
            const p = c.i(2);
            return request.guarded(() => new JInteger(hf.findWrapPos(s, w, p)));
        }
        case 'rtrim(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => hf.rtrim(s));
        }
        case 'createPadding(int)': {
            c.arity(1);
            const n = c.i(0);
            return request.guarded(() => hf.createPadding(n));
        }
        case 'getDescription(Option)': {
            c.arity(1);
            const o = request.option(c.arg(0));
            return request.guarded(() => getDescription(o));
        }
        case 'getArgName()':
            c.arity(0);
            return request.guarded(() => hf.getArgName());
        case 'getDescPadding()':
            c.arity(0);
            return request.guarded(() => new JInteger(hf.getDescPadding()));
        case 'getLeftPadding()':
            c.arity(0);
            return request.guarded(() => new JInteger(hf.getLeftPadding()));
        case 'getLongOptPrefix()':
            c.arity(0);
            return request.guarded(() => hf.getLongOptPrefix());
        case 'getLongOptSeparator()':
            c.arity(0);
            return request.guarded(() => hf.getLongOptSeparator());
        case 'getNewLine()':
            c.arity(0);
            return request.guarded(() => hf.getNewLine());
        case 'getOptPrefix()':
            c.arity(0);
            return request.guarded(() => hf.getOptPrefix());
        case 'getSyntaxPrefix()':
            c.arity(0);
            return request.guarded(() => hf.getSyntaxPrefix());
        case 'getWidth()':
            c.arity(0);
            return request.guarded(() => new JInteger(hf.getWidth()));
        case 'getOptionComparator()':
            c.arity(0);
            return request.guarded(() => hf.getOptionComparator() === null || hf.getOptionComparator() === undefined
                ? null : true);
        case 'setArgName(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                hf.setArgName(s);
                return null;
            });
        }
        case 'setDescPadding(int)': {
            c.arity(1);
            const n = c.i(0);
            return request.guarded(() => {
                hf.setDescPadding(n);
                return null;
            });
        }
        case 'setLeftPadding(int)': {
            c.arity(1);
            const n = c.i(0);
            return request.guarded(() => {
                hf.setLeftPadding(n);
                return null;
            });
        }
        case 'setLongOptPrefix(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                hf.setLongOptPrefix(s);
                return null;
            });
        }
        case 'setLongOptSeparator(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                hf.setLongOptSeparator(s);
                return null;
            });
        }
        case 'setNewLine(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                hf.setNewLine(s);
                return null;
            });
        }
        case 'setOptPrefix(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                hf.setOptPrefix(s);
                return null;
            });
        }
        case 'setSyntaxPrefix(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                hf.setSyntaxPrefix(s);
                return null;
            });
        }
        case 'setOptionComparator(Comparator)': {
            c.arity(1);
            const cmp = request.comparator(c.arg(0), `bad arguments: ${c.sig}`);
            return request.guarded(() => {
                hf.setOptionComparator(cmp);
                return null;
            });
        }
        case 'setWidth(int)': {
            c.arity(1);
            const n = c.i(0);
            return request.guarded(() => {
                hf.setWidth(n);
                return null;
            });
        }
        default:
            throw c.unknown();
    }
}

/**
 * The first argument of a StringBuffer call, or the error.
 */
function nonNull(s, c) {
    if (s === null || s === undefined) {
        throw c.badArgs();
    }
    return s;
}

// ------------------------------------------------------------------ help package

/**
 * The help operation: the HelpFormatter of the help package, with the
 * appendable its builder writes to.
 */
function helpOp(request, req) {
    const b = req.has('builder') ? map(req.get('builder'), 'builder') : new Map();
    let text = null;
    const builder = helpBuilder();
    if (b.has('comparator')) {
        builder.setComparator(request.comparator(b.get('comparator'), 'bad member: comparator'));
    }
    if (b.has('helpAppendable')) {
        const a = b.get('helpAppendable');
        if (a === null || a === undefined) {
            builder.setHelpAppendable(null);
        } else {
            text = new JStringBuilder();
            builder.setHelpAppendable(request.appendable(a, text, 'bad member: helpAppendable'));
        }
    }
    if (b.has('optionFormatBuilder')) {
        const v = b.get('optionFormatBuilder');
        builder.setOptionFormatBuilder(v === null || v === undefined ? null
            : formatBuilder(request, optionFormatterBuilder(), request.calls(v, 'optionFormatBuilder')));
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
        if (e instanceof RequestError) {
            throw e;
        }
        throw new Wrapped(e);
    }
    const out = [];
    for (const c of request.member(req, 'calls')) {
        out.push(helpCall(request, hf, c));
    }
    const m = request.results(out);
    if (text !== null) {
        m.set('text', text.toString());
    }
    return m;
}

/**
 * Runs the calls of an OptionFormatter.Builder spec.
 */
function formatBuilder(request, b, calls) {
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
                b.setDeprecatedFormatFunction(request.deprecatedFormat(c.arg(0), `bad arguments: ${c.sig}`));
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
                b.setSyntaxFormatFunction(request.syntaxFormat(c.arg(0), `bad arguments: ${c.sig}`));
                break;
            default:
                throw c.unknown();
        }
    }
    return b;
}

/**
 * One call on the HelpFormatter of the help package.
 */
function helpCall(request, hf, c) {
    switch (c.sig) {
        case 'printHelp(String,String,Options,String,boolean)': {
            c.arity(5);
            const a = c.s(0);
            const h = c.s(1);
            const o = request.options(c.arg(2));
            const f = c.s(3);
            const u = c.b(4);
            return request.guarded(() => {
                hf.printHelpOptions(a, h, o, f, u);
                return null;
            });
        }
        case 'printHelp(String,String,Iterable,String,boolean)': {
            c.arity(5);
            const a = c.s(0);
            const h = c.s(1);
            const o = request.optionList(c.arg(2), c);
            const f = c.s(3);
            const u = c.b(4);
            return request.guarded(() => {
                hf.printHelpIterable(a, h, o, f, u);
                return null;
            });
        }
        case 'printOptions(Options)': {
            c.arity(1);
            const o = request.options(c.arg(0));
            return request.guarded(() => {
                hf.printOptions(o);
                return null;
            });
        }
        case 'printOptions(Iterable)': {
            c.arity(1);
            const o = request.optionList(c.arg(0), c);
            return request.guarded(() => {
                hf.printOptions(o);
                return null;
            });
        }
        case 'printOptions(TableDefinition)': {
            c.arity(1);
            const t = request.table(c.arg(0), `bad arguments: ${c.sig}`);
            return request.guarded(() => {
                hf.printOptions(t);
                return null;
            });
        }
        case 'sort(Options)': {
            c.arity(1);
            const o = c.arg(0) === null || c.arg(0) === undefined ? null : request.options(c.arg(0));
            return request.guarded(() => request.optViews(hf.sort(o)));
        }
        case 'sort(Iterable)': {
            c.arity(1);
            const o = c.arg(0) === null || c.arg(0) === undefined ? null : request.optionList(c.arg(0), c);
            return request.guarded(() => request.optViews(hf.sort(o)));
        }
        case 'toArgName(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => hf.toArgName(s));
        }
        case 'toSyntaxOptions(Options)': {
            c.arity(1);
            const o = request.options(c.arg(0));
            return request.guarded(() => hf.toSyntaxOptions(o));
        }
        case 'toSyntaxOptions(Iterable)': {
            c.arity(1);
            const o = request.optionList(c.arg(0), c);
            return request.guarded(() => hf.toSyntaxOptions(o));
        }
        case 'toSyntaxOptions(OptionGroup)': {
            c.arity(1);
            const g = request.group(c.arg(0));
            return request.guarded(() => hf.toSyntaxOptionsOfGroup(g));
        }
        case 'getOptionFormatter(Option)': {
            c.arity(1);
            const o = request.option(c.arg(0));
            return request.guarded(() => request.formatterView(hf.getOptionFormatter(o)));
        }
        case 'getSyntaxPrefix()':
            c.arity(0);
            return request.guarded(() => hf.getSyntaxPrefix());
        case 'setSyntaxPrefix(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                hf.setSyntaxPrefix(s);
                return null;
            });
        }
        case 'getTableDefinition(Iterable)': {
            c.arity(1);
            const o = request.optionList(c.arg(0), c);
            return request.guarded(() => request.tableView(hf.getTableDefinition(o)));
        }
        default:
            throw c.unknown();
    }
}

// ------------------------------------------------------------------ OptionFormatter

/**
 * The optionFormatter operation: the formatter of one option, with the
 * builder its spec describes.
 */
function optionFormatterOp(request, req) {
    const option = request.option(req.get('option'));
    let last = null;
    let f;
    try {
        if (req.has('builder')) {
            last = formatBuilder(request, optionFormatterBuilder(), request.calls(req.get('builder'), 'builder'));
            f = last.build(option);
        } else {
            f = OptionFormatter.from(option);
        }
        if (req.has('copy')) {
            const copyCalls = request.calls(req.get('copy'), 'copy');
            last = formatBuilder(request, new OptionFormatter.Builder(f), copyCalls);
            f = last.build(option);
        }
    } catch (e) {
        if (e instanceof RequestError) {
            throw e;
        }
        throw new Wrapped(e);
    }
    const formatter = f;
    const builder = last !== null ? last : optionFormatterBuilder();
    const out = [];
    for (const c of request.member(req, 'calls')) {
        switch (c.sig) {
            case 'getArgName()':
                c.arity(0);
                out.push(request.guarded(() => formatter.getArgName()));
                break;
            case 'getBothOpt()':
                c.arity(0);
                out.push(request.guarded(() => formatter.getBothOpt()));
                break;
            case 'getDescription()':
                c.arity(0);
                out.push(request.guarded(() => formatter.getDescription()));
                break;
            case 'getLongOpt()':
                c.arity(0);
                out.push(request.guarded(() => formatter.getLongOpt()));
                break;
            case 'getOpt()':
                c.arity(0);
                out.push(request.guarded(() => formatter.getOpt()));
                break;
            case 'getSince()':
                c.arity(0);
                out.push(request.guarded(() => formatter.getSince()));
                break;
            case 'isRequired()':
                c.arity(0);
                out.push(request.guarded(() => formatter.isRequired()));
                break;
            case 'toOptional(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => formatter.toOptional(s)));
                break;
            }
            case 'toSyntaxOption()':
                c.arity(0);
                out.push(request.guarded(() => formatter.toSyntaxOption()));
                break;
            case 'toSyntaxOption(boolean)': {
                c.arity(1);
                const b = c.b(0);
                out.push(request.guarded(() => formatter.toSyntaxOptionWithRequired(b)));
                break;
            }
            case 'toArgName(String)': {
                c.arity(1);
                const s = c.s(0);
                out.push(request.guarded(() => builder.toArgName(s)));
                break;
            }
            default:
                throw c.unknown();
        }
    }
    return request.results(out);
}

// ------------------------------------------------------------------ TextHelpAppendable

/**
 * The textHelp operation: a ProbeAppendable, with the calls the request makes
 * on it.
 */
function textHelpOp(request, req) {
    const text = new JStringBuilder();
    const a = request.appendable(req.has('appendable') ? req.get('appendable') : new Map(), text, 'bad member: appendable');
    const out = [];
    for (const c of request.member(req, 'calls')) {
        out.push(textHelpCall(request, a, c));
    }
    const m = request.results(out);
    m.set('text', text.toString());
    return m;
}

/**
 * One call on a ProbeAppendable.
 */
function textHelpCall(request, a, c) {
    switch (c.sig) {
        case 'appendHeader(int,CharSequence)': {
            c.arity(2);
            const level = c.i(0);
            const s = c.s(1);
            return request.guarded(() => {
                a.appendHeader(level, s);
                return null;
            });
        }
        case 'appendList(boolean,Collection)': {
            c.arity(2);
            const ordered = c.b(0);
            const l = c.arg(1) === null || c.arg(1) === undefined ? null : c.strs(1);
            return request.guarded(() => {
                a.appendList(ordered, l);
                return null;
            });
        }
        case 'appendParagraph(CharSequence)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                a.appendParagraph(s);
                return null;
            });
        }
        case 'appendTable(TableDefinition)': {
            c.arity(1);
            const t = request.table(c.arg(0), `bad arguments: ${c.sig}`);
            return request.guarded(() => {
                a.appendTable(t);
                return null;
            });
        }
        case 'appendTitle(CharSequence)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                a.appendTitle(s);
                return null;
            });
        }
        case 'appendFormat(String,Object...)':
        case 'appendParagraphFormat(String,Object...)': {
            c.arity(2);
            const fmt = c.s(0);
            if (c.arg(1) === null || c.arg(1) === undefined) {
                throw c.badArgs();
            }
            const args = request.objects(c.arg(1), `bad arguments: ${c.sig}`);
            const paragraph = c.sig.startsWith('appendParagraphFormat');
            return request.guarded(() => {
                if (paragraph) {
                    a.appendParagraphFormat(fmt, args.items);
                } else {
                    a.appendFormat(fmt, args.items);
                }
                return null;
            });
        }
        case 'printWrapped(String)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                a.printWrapped(s);
                return null;
            });
        }
        case 'printWrapped(String,TextStyle)': {
            c.arity(2);
            const s = c.s(0);
            const st = request.styleBuilder(c.arg(1), `bad arguments: ${c.sig}`).get();
            return request.guarded(() => {
                a.printWrappedWithStyle(s, st);
                return null;
            });
        }
        case 'append(char)': {
            c.arity(1);
            const ch = c.c(0);
            return request.guarded(() => {
                a.append(ch);
                return null;
            });
        }
        case 'append(CharSequence)': {
            c.arity(1);
            const s = c.s(0);
            return request.guarded(() => {
                a.append(s);
                return null;
            });
        }
        case 'append(CharSequence,int,int)': {
            c.arity(3);
            const s = c.s(0);
            const start = c.i(1);
            const end = c.i(2);
            return request.guarded(() => {
                a.append(s, start, end);
                return null;
            });
        }
        case 'getIndent()':
            c.arity(0);
            return request.guarded(() => new JInteger(a.getIndent()));
        case 'getLeftPad()':
            c.arity(0);
            return request.guarded(() => new JInteger(a.getLeftPad()));
        case 'getMaxWidth()':
            c.arity(0);
            return request.guarded(() => new JInteger(a.getMaxWidth()));
        case 'setIndent(int)': {
            c.arity(1);
            const n = c.i(0);
            return request.guarded(() => {
                a.setIndent(n);
                return null;
            });
        }
        case 'setLeftPad(int)': {
            c.arity(1);
            const n = c.i(0);
            return request.guarded(() => {
                a.setLeftPad(n);
                return null;
            });
        }
        case 'setMaxWidth(int)': {
            c.arity(1);
            const n = c.i(0);
            return request.guarded(() => {
                a.setMaxWidth(n);
                return null;
            });
        }
        case 'getTextStyleBuilder()':
            c.arity(0);
            return request.guarded(() => a.getTextStyleBuilder().get().toString());
        case 'indexOfWrap(CharSequence,int,int)': {
            c.arity(3);
            const s = c.s(0);
            const w = c.i(1);
            const p = c.i(2);
            return request.guarded(() => new JInteger(indexOfWrap(s, w, p)));
        }
        case 'makeColumnQueue(CharSequence,TextStyle)': {
            c.arity(2);
            const s = c.s(0);
            const st = request.styleBuilder(c.arg(1), `bad arguments: ${c.sig}`).get();
            return request.guarded(() => [...a.columnQueue(s, st)]);
        }
        case 'adjustTableFormat(TableDefinition)': {
            c.arity(1);
            const t = request.table(c.arg(0), `bad arguments: ${c.sig}`);
            return request.guarded(() => request.tableView(a.adjust(t)));
        }
        case 'resize(TextStyle.Builder,double)': {
            c.arity(2);
            const sb = request.styleBuilder(c.arg(0), `bad arguments: ${c.sig}`);
            const f = c.d(1);
            return request.guarded(() => a.resizeBuilder(sb, f).get().toString());
        }
        case 'writeColumnQueues(List,List)': {
            c.arity(2);
            const queues = [];
            for (const q of list(c.arg(0))) {
                queues.push(request.stringItems(q, `bad arguments: ${c.sig}`));
            }
            const st = request.styles(c.arg(1), `bad arguments: ${c.sig}`);
            return request.guarded(() => {
                a.writeQueues(queues, st);
                return null;
            });
        }
        default:
            throw c.unknown();
    }
}

// ------------------------------------------------------------------ TextStyle

/**
 * The textStyle operation: one text style, with the calls the request makes
 * on it.
 */
function textStyleOp(request, req) {
    const style = request.styleBuilder(req.has('style') ? req.get('style') : new Map(), 'bad member: style').get();
    const out = [];
    for (const c of request.member(req, 'calls')) {
        switch (c.sig) {
            case 'getAlignment()':
                c.arity(0);
                out.push(request.guarded(() => style.getAlignment()));
                break;
            case 'getIndent()':
                c.arity(0);
                out.push(request.guarded(() => new JInteger(style.getIndent())));
                break;
            case 'getLeftPad()':
                c.arity(0);
                out.push(request.guarded(() => new JInteger(style.getLeftPad())));
                break;
            case 'getMaxWidth()':
                c.arity(0);
                out.push(request.guarded(() => new JInteger(style.getMaxWidth())));
                break;
            case 'getMinWidth()':
                c.arity(0);
                out.push(request.guarded(() => new JInteger(style.getMinWidth())));
                break;
            case 'isScalable()':
                c.arity(0);
                out.push(request.guarded(() => style.isScalable()));
                break;
            case 'pad(boolean,CharSequence)': {
                c.arity(2);
                const b = c.b(0);
                const s = c.s(1);
                out.push(request.guarded(() => String(style.pad(b, s))));
                break;
            }
            case 'toString()':
                c.arity(0);
                out.push(request.guarded(() => style.toString()));
                break;
            default:
                throw c.unknown();
        }
    }
    return request.results(out);
}

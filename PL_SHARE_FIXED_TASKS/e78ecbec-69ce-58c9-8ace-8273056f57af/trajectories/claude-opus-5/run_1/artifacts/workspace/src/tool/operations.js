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
 * The operations of the command: each one builds the objects a request describes, makes the calls it lists and
 * reports one result for each of them.
 *
 * @module
 */

import * as DeprecatedHelp from '../cli/HelpFormatter.js';
import * as PatternOptionBuilder from '../cli/PatternOptionBuilder.js';
import * as TypeHandler from '../cli/TypeHandler.js';
import { Builder as OptionFormatterBuilder, OptionFormatter } from '../help/OptionFormatter.js';
import { TextHelpAppendable, indexOfWrap } from '../help/TextHelpAppendable.js';
import { bool, list, listArg, map, str } from './request.js';
import { BasicParser } from '../cli/BasicParser.js';
import { CommandLine } from '../cli/CommandLine.js';
import { DefaultParser, NonOptionAction } from '../cli/DefaultParser.js';
import { GnuParser } from '../cli/GnuParser.js';
import { HelpFormatter } from '../help/HelpFormatter.js';
import { JavaArray } from '../java/values.js';
import { JavaProperties } from '../java/collections.js';
import { PosixParser } from '../cli/PosixParser.js';
import { RequestError, Wrapped } from './errors.js';
import { RuntimeException, nullPointer } from '../java/errors.js';
import { StringBuilder } from '../java/lang.js';
import { stringifyJson } from './json.js';

/** The queries of a command line, by the types their second parameter may have. */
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

/** The types the first parameter of a query may have. */
const SELECTOR_TYPES = ['char', 'String', 'Option', 'OptionGroup'];

/**
 * Tests whether a query takes a selector of a type.
 *
 * @param {string} name the name of the query.
 * @param {string} type the type of the selector.
 * @return {boolean} whether the query has such an overload.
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
 * Wraps the objects of a request in the array a query takes as its default values.
 *
 * @param {?Array<*>} items the objects, or null.
 * @return {?JavaArray} the array.
 */
function toObjectArray(items) {
    return items === null ? null : new JavaArray('[Ljava.lang.Object;', items);
}

/**
 * Runs one call that writes to a print writer and reports what it wrote.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {function(DeprecatedHelp.PrintWriter): void} body the call to run.
 * @return {*} the text the call wrote, or the error it raised.
 */
function printed(request, body) {
    const buffer = new StringBuilder();
    const writer = new DeprecatedHelp.PrintWriter(buffer);
    const result = request.guarded(() => {
        body(writer);
        return null;
    });
    return result !== null ? result : buffer.toString();
}

/**
 * Runs the queries of a command line and reports the state it is left in.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {CommandLine} cl the command line.
 * @param {import('./request.js').Call[]} queries the queries to run.
 * @param {number} mark the number of options the handler had collected before the parse began.
 * @return {Map<string, *>} the result.
 */
function commandLineResult(request, cl, queries, mark) {
    const results = queries.map(query => runQuery(request, cl, query));
    const result = new Map([
        ['args', [...cl.getArgList()]],
        ['options', cl.getOptions().map(option => request.compact(option))],
        ['queries', results],
    ]);
    if (request.handled !== null) {
        result.set('handled', request.handled.slice(mark));
    }
    return result;
}

/**
 * Runs one query of a command line.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {CommandLine} cl the command line.
 * @param {import('./request.js').Call} call the query to run.
 * @return {*} the result of the query.
 */
function runQuery(request, cl, call) {
    switch (call.sig) {
    case 'getArgList()':
        call.arity(0);
        return request.guarded(() => [...cl.getArgList()]);
    case 'getArgs()':
        call.arity(0);
        return request.guarded(() => request.stringList(cl.getArgs()));
    case 'getOptions()':
        call.arity(0);
        return request.guarded(() => cl.getOptions().map(option => request.compact(option)));
    case 'iterator()':
        call.arity(0);
        return request.guarded(() => [...cl.iterator()].map(option => request.compact(option)));
    default:
        break;
    }
    const open = call.sig.indexOf('(');
    if (open < 0 || !call.sig.endsWith(')')) {
        throw call.unknown();
    }
    const name = call.sig.substring(0, open);
    const types = call.sig.substring(open + 1, call.sig.length - 1).split(',');
    const seconds = QUERY_OVERLOADS.get(name);
    if (seconds === undefined || types.length > 2) {
        throw call.unknown();
    }
    const first = types[0];
    const second = types.length === 2 ? types[1] : '';
    if (!SELECTOR_TYPES.includes(first) || !selectorAllowed(name, first)
        || second === '' && types.length === 2 || !seconds.includes(second)) {
        throw call.unknown();
    }
    call.arity(types.length);
    const err = `bad arguments: ${call.sig}`;
    let selector;
    switch (first) {
    case 'char':
        selector = call.c(0);
        break;
    case 'String':
        selector = call.s(0);
        break;
    case 'Option':
        selector = request.option(call.arg(0));
        break;
    default:
        selector = request.group(call.arg(0));
        break;
    }
    let argument;
    switch (second) {
    case '':
        argument = undefined;
        break;
    case 'String':
        argument = call.s(1);
        break;
    case 'Object':
        argument = request.object(call.arg(1), err);
        break;
    case 'Object[]':
        argument = toObjectArray(request.objects(call.arg(1), err));
        break;
    default:
        if (name === 'getParsedOptionValues') {
            argument = request.supplier(call.arg(1), err, value => toObjectArray(request.objects(value, err)));
        } else if (name === 'getParsedOptionValue') {
            argument = request.supplier(call.arg(1), err, value => request.object(value, err));
        } else {
            argument = request.supplier(call.arg(1), err, value => {
                if (value !== null && typeof value !== 'string') {
                    throw new RequestError(err);
                }
                return value;
            });
        }
        break;
    }
    return request.guarded(() => dispatchQuery(request, cl, name, selector, second, argument));
}

/**
 * Makes one query on a command line.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {CommandLine} cl the command line.
 * @param {string} name the name of the query.
 * @param {*} selector the option the query is about.
 * @param {string} second the type of the second parameter.
 * @param {*} argument the second argument, when the query takes one.
 * @return {*} the result of the query.
 */
function dispatchQuery(request, cl, name, selector, second, argument) {
    switch (name) {
    case 'hasOption':
        return cl.hasOption(selector);
    case 'getOptionValues':
        return request.stringList(cl.getOptionValues(selector));
    case 'getOptionCount':
        return cl.getOptionCount(selector);
    case 'getOptionObject':
        return request.obj(cl.getOptionObject(selector));
    case 'getOptionProperties':
        return request.obj(cl.getOptionProperties(selector));
    case 'getOptionValue':
        return second === '' ? cl.getOptionValue(selector) : cl.getOptionValue(selector, argument);
    case 'getParsedOptionValue':
        return request.obj(second === '' ? cl.getParsedOptionValue(selector)
            : cl.getParsedOptionValue(selector, argument));
    default:
        return request.obj(second === '' ? cl.getParsedOptionValues(selector)
            : cl.getParsedOptionValues(selector, argument));
    }
}

/**
 * Builds the parser a request asks for.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {*} the parser.
 */
function newParser(request, req) {
    const kind = req.has('parser') ? req.get('parser') : 'DefaultParser';
    if (kind === 'DefaultParser') {
        if (req.has('builder')) {
            const spec = map(req.get('builder'), 'builder');
            const builder = DefaultParser.builder();
            if (spec.has('allowPartialMatching')) {
                builder.setAllowPartialMatching(bool(spec.get('allowPartialMatching'), 'allowPartialMatching'));
            }
            if (spec.has('stripLeadingAndTrailingQuotes')) {
                const value = spec.get('stripLeadingAndTrailingQuotes');
                if (value !== null && typeof value !== 'boolean') {
                    throw new RequestError('bad member: stripLeadingAndTrailingQuotes');
                }
                builder.setStripLeadingAndTrailingQuotes(value);
            }
            if (spec.has('deprecatedHandler')) {
                builder.setDeprecatedHandler(
                    request.handler(spec.get('deprecatedHandler'), 'bad member: deprecatedHandler'));
            }
            return builder.get();
        }
        if (req.has('allowPartialMatching')) {
            return new DefaultParser(bool(req.get('allowPartialMatching'), 'allowPartialMatching'));
        }
        return new DefaultParser();
    }
    if (kind === 'PosixParser') {
        return new PosixParser();
    }
    if (kind === 'GnuParser') {
        return new GnuParser();
    }
    if (kind === 'BasicParser') {
        return new BasicParser();
    }
    throw new RequestError('bad member: parser');
}

/**
 * Runs one parse of a request.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {*} parser the parser.
 * @param {import('../cli/Options.js').Options} options the options to parse by.
 * @param {Map<string, *>} spec the spec of the parse.
 * @return {*} the result of the parse.
 */
function parseCall(request, parser, options, spec) {
    let args = null;
    if (spec.has('args') && spec.get('args') !== null) {
        args = list(spec.get('args'), 'args').map(element => str(element, 'args'));
    }
    const hasProps = spec.has('properties');
    let props = null;
    if (hasProps && spec.get('properties') !== null) {
        props = new JavaProperties();
        for (const entry of list(spec.get('properties'), 'properties')) {
            const pair = list(entry, 'properties');
            if (pair.length !== 2 || typeof pair[0] !== 'string' || typeof pair[1] !== 'string') {
                throw new RequestError('bad member: properties');
            }
            props.setProperty(pair[0], pair[1]);
        }
    }
    const hasStop = spec.has('stopAtNonOption');
    const stop = hasStop && bool(spec.get('stopAtNonOption'), 'stopAtNonOption');
    let action = null;
    const hasAction = spec.has('nonOptionAction');
    if (hasAction) {
        if (!(parser instanceof DefaultParser)) {
            throw new RequestError('bad member: nonOptionAction');
        }
        const value = spec.get('nonOptionAction');
        if (value !== null) {
            if (typeof value !== 'string' || !Object.hasOwn(NonOptionAction, value)) {
                throw new RequestError('bad member: nonOptionAction');
            }
            action = NonOptionAction[value];
        }
    }
    const queries = request.member(spec, 'queries');
    const mark = request.handled === null ? 0 : request.handled.length;
    const parsed = request.guarded(() => {
        if (hasAction) {
            return parser.parseArguments(options, props, action, args);
        }
        if (hasProps && hasStop) {
            return parser.parse(options, args, props, stop);
        }
        if (hasProps) {
            return parser.parse(options, args, props);
        }
        if (hasStop) {
            return parser.parse(options, args, stop);
        }
        return parser.parse(options, args);
    });
    if (!(parsed instanceof CommandLine)) {
        return parsed;
    }
    return commandLineResult(request, parsed, queries, mark);
}

/**
 * Runs the parse operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function parseOp(request, req) {
    const parser = newParser(request, req);
    const options = request.options(req.has('options') ? req.get('options') : []);
    const results = list(req.has('parses') ? req.get('parses') : [], 'parses')
        .map(spec => parseCall(request, parser, options, map(spec, 'parses')));
    return request.results(results);
}

/**
 * Runs the commandLine operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function commandLineOp(request, req) {
    const builder = CommandLine.builder();
    for (const call of request.member(req, 'builder')) {
        switch (call.sig) {
        case 'addArg(String)':
            call.arity(1);
            builder.addArg(call.s(0));
            break;
        case 'addOption(Option)':
            call.arity(1);
            builder.addOption(request.option(call.arg(0)));
            break;
        case 'setDeprecatedHandler(Consumer)':
            call.arity(1);
            builder.setDeprecatedHandler(request.handler(call.arg(0), `bad arguments: ${call.sig}`));
            break;
        default:
            throw call.unknown();
        }
    }
    const terminal = req.has('terminal') ? req.get('terminal') : 'get';
    let cl;
    if (terminal === 'get') {
        cl = builder.get();
    } else if (terminal === 'build') {
        cl = builder.build();
    } else {
        throw new RequestError('bad member: terminal');
    }
    return commandLineResult(request, cl, request.member(req, 'queries'), 0);
}

/**
 * Runs one call on an option.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Option} option the option.
 * @param {import('./request.js').Call} call the call to make.
 * @return {*} the result of the call.
 */
function optionCall(request, option, call) {
    switch (call.sig) {
    case 'addValue(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => option.addValue(value));
    }
    case 'clone()':
        call.arity(0);
        return request.guarded(() => request.optView(option.clone()));
    case 'equals(Option)': {
        call.arity(1);
        const other = request.option(call.arg(0));
        return request.guarded(() => option.equals(other));
    }
    case 'equals(String)': {
        call.arity(1);
        const other = call.s(0);
        return request.guarded(() => option.equals(other));
    }
    case 'getArgName()':
        call.arity(0);
        return request.guarded(() => option.getArgName());
    case 'getArgs()':
        call.arity(0);
        return request.guarded(() => option.getArgs());
    case 'getConverter(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => request.obj(option.getConverter()(value)));
    }
    case 'getDeprecated()':
        call.arity(0);
        return request.guarded(() => request.depView(option.getDeprecated()));
    case 'getDescription()':
        call.arity(0);
        return request.guarded(() => option.getDescription());
    case 'getId()':
        call.arity(0);
        return request.guarded(() => option.getId());
    case 'getKey()':
        call.arity(0);
        return request.guarded(() => option.getKey());
    case 'getLongOpt()':
        call.arity(0);
        return request.guarded(() => option.getLongOpt());
    case 'getOpt()':
        call.arity(0);
        return request.guarded(() => option.getOpt());
    case 'getSince()':
        call.arity(0);
        return request.guarded(() => option.getSince());
    case 'getType()':
        call.arity(0);
        return request.guarded(() => request.obj(option.getType()));
    case 'getValue()':
        call.arity(0);
        return request.guarded(() => option.getValue());
    case 'getValue(int)': {
        call.arity(1);
        const index = call.i(0);
        return request.guarded(() => option.getValue(index));
    }
    case 'getValue(String)': {
        call.arity(1);
        const fallback = call.s(0);
        return request.guarded(() => option.getValue(fallback));
    }
    case 'getValueSeparator()':
        call.arity(0);
        return request.guarded(() => option.getValueSeparator());
    case 'getValues()':
        call.arity(0);
        return request.guarded(() => request.stringList(option.getValues()));
    case 'getValuesList()':
        call.arity(0);
        return request.guarded(() => [...option.getValuesList()]);
    case 'hasArg()':
        call.arity(0);
        return request.guarded(() => option.hasArg());
    case 'hasArgName()':
        call.arity(0);
        return request.guarded(() => option.hasArgName());
    case 'hasArgs()':
        call.arity(0);
        return request.guarded(() => option.hasArgs());
    case 'hasLongOpt()':
        call.arity(0);
        return request.guarded(() => option.hasLongOpt());
    case 'hasOptionalArg()':
        call.arity(0);
        return request.guarded(() => option.hasOptionalArg());
    case 'hasValueSeparator()':
        call.arity(0);
        return request.guarded(() => option.hasValueSeparator());
    case 'hashCode()':
        call.arity(0);
        return request.guarded(() => option.hashCode());
    case 'isDeprecated()':
        call.arity(0);
        return request.guarded(() => option.isDeprecated());
    case 'isRequired()':
        call.arity(0);
        return request.guarded(() => option.isRequired());
    case 'toString()':
        call.arity(0);
        return request.guarded(() => option.toString());
    default:
        if (request.setter(option, call)) {
            return null;
        }
        throw call.unknown();
    }
}

/**
 * Runs the option operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function optionOp(request, req) {
    const option = request.option(req.get('option') ?? null);
    if (option === null) {
        throw new RequestError('bad member: option');
    }
    return request.results(request.member(req, 'calls').map(call => optionCall(request, option, call)));
}

/**
 * Runs one call on an options object.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {import('../cli/Options.js').Options} options the options.
 * @param {import('./request.js').Call} call the call to make.
 * @return {*} the result of the call.
 */
function optionsCall(request, options, call) {
    switch (call.sig) {
    case 'addOption(Option)': {
        call.arity(1);
        const option = request.option(call.arg(0));
        return request.guarded(() => {
            options.addOption(option);
            return null;
        });
    }
    case 'addOption(String,String)': {
        call.arity(2);
        const opt = call.s(0);
        const description = call.s(1);
        return request.guarded(() => {
            options.addOption(opt, description);
            return null;
        });
    }
    case 'addOption(String,boolean,String)': {
        call.arity(3);
        const opt = call.s(0);
        const hasArg = call.b(1);
        const description = call.s(2);
        return request.guarded(() => {
            options.addOption(opt, hasArg, description);
            return null;
        });
    }
    case 'addOption(String,String,boolean,String)':
    case 'addRequiredOption(String,String,boolean,String)': {
        call.arity(4);
        const opt = call.s(0);
        const longOpt = call.s(1);
        const hasArg = call.b(2);
        const description = call.s(3);
        const required = call.sig.startsWith('addRequired');
        return request.guarded(() => {
            if (required) {
                options.addRequiredOption(opt, longOpt, hasArg, description);
            } else {
                options.addOption(opt, longOpt, hasArg, description);
            }
            return null;
        });
    }
    case 'addOptionGroup(OptionGroup)': {
        call.arity(1);
        const group = request.group(call.arg(0));
        return request.guarded(() => {
            options.addOptionGroup(group);
            return null;
        });
    }
    case 'addOptions(Options)': {
        call.arity(1);
        const other = request.options(call.arg(0));
        return request.guarded(() => {
            options.addOptions(other);
            return null;
        });
    }
    case 'getMatchingOptions(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => [...options.getMatchingOptions(value)]);
    }
    case 'getOption(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => request.optView(options.getOption(value)));
    }
    case 'getOptionGroup(Option)': {
        call.arity(1);
        const option = request.option(call.arg(0));
        return request.guarded(() => request.groupView(options.getOptionGroup(option)));
    }
    case 'getOptions()':
        call.arity(0);
        return request.guarded(() => request.optViews(options.getOptions()));
    case 'getRequiredOptions()':
        call.arity(0);
        return request.guarded(() => request.requiredView(options.getRequiredOptions()));
    case 'hasLongOption(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => options.hasLongOption(value));
    }
    case 'hasOption(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => options.hasOption(value));
    }
    case 'hasShortOption(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => options.hasShortOption(value));
    }
    case 'toString()':
        call.arity(0);
        return request.guarded(() => options.toString());
    default:
        throw call.unknown();
    }
}

/**
 * Runs the options operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function optionsOp(request, req) {
    const options = request.options(req.has('options') ? req.get('options') : []);
    return request.results(request.member(req, 'calls').map(call => optionsCall(request, options, call)));
}

/**
 * Runs the group operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function groupOp(request, req) {
    const group = request.group(req.get('group') ?? null);
    if (group === null) {
        throw new RequestError('bad member: group');
    }
    const results = [];
    for (const call of request.member(req, 'calls')) {
        switch (call.sig) {
        case 'addOption(Option)': {
            call.arity(1);
            const option = request.option(call.arg(0));
            results.push(request.guarded(() => {
                group.addOption(option);
                return null;
            }));
            break;
        }
        case 'setRequired(boolean)': {
            call.arity(1);
            const required = call.b(0);
            results.push(request.guarded(() => {
                group.setRequired(required);
                return null;
            }));
            break;
        }
        case 'setSelected(Option)': {
            call.arity(1);
            const option = request.option(call.arg(0));
            results.push(request.guarded(() => {
                group.setSelected(option);
                return null;
            }));
            break;
        }
        case 'getNames()':
            call.arity(0);
            results.push(request.guarded(() => [...group.getNames()]));
            break;
        case 'getOptions()':
            call.arity(0);
            results.push(request.guarded(() => request.optViews(group.getOptions())));
            break;
        case 'getSelected()':
            call.arity(0);
            results.push(request.guarded(() => group.getSelected()));
            break;
        case 'isRequired()':
            call.arity(0);
            results.push(request.guarded(() => group.isRequired()));
            break;
        case 'isSelected()':
            call.arity(0);
            results.push(request.guarded(() => group.isSelected()));
            break;
        case 'toString()':
            call.arity(0);
            results.push(request.guarded(() => group.toString()));
            break;
        default:
            throw call.unknown();
        }
    }
    return request.results(results);
}

/**
 * Runs the pattern operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function patternOp(request, req) {
    const results = [];
    for (const call of request.member(req, 'calls')) {
        switch (call.sig) {
        case 'parsePattern(String)': {
            call.arity(1);
            const pattern = call.s(0);
            results.push(request.guarded(() => request.optionsView(PatternOptionBuilder.parsePattern(pattern))));
            break;
        }
        case 'getValueType(char)': {
            call.arity(1);
            const ch = call.c(0);
            results.push(request.guarded(() => request.obj(PatternOptionBuilder.getValueType(ch))));
            break;
        }
        case 'getValueClass(char)': {
            call.arity(1);
            const ch = call.c(0);
            results.push(request.guarded(() => request.obj(PatternOptionBuilder.getValueClass(ch))));
            break;
        }
        case 'isValueCode(char)': {
            call.arity(1);
            const ch = call.c(0);
            results.push(request.guarded(() => PatternOptionBuilder.isValueCode(ch)));
            break;
        }
        default:
            throw call.unknown();
        }
    }
    return request.results(results);
}

/**
 * Runs the convert operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function convertOp(request, req) {
    const results = [];
    for (const call of request.member(req, 'calls')) {
        switch (call.sig) {
        case 'createValue(String,Class)':
        case 'createValue(String,Object)': {
            call.arity(2);
            const value = call.s(0);
            const type = request.type(call.arg(1), `bad arguments: ${call.sig}`);
            results.push(request.guarded(() => request.obj(TypeHandler.createValue(value, type))));
            break;
        }
        case 'createNumber(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => request.obj(TypeHandler.createNumber(value))));
            break;
        }
        case 'createFile(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => request.obj(TypeHandler.createFile(value))));
            break;
        }
        case 'createFiles(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => request.obj(TypeHandler.createFiles(value))));
            break;
        }
        case 'createURL(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => request.obj(TypeHandler.createURL(value))));
            break;
        }
        case 'createDate(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => request.obj(TypeHandler.createDate(value))));
            break;
        }
        case 'createClass(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => request.obj(TypeHandler.createClass(value))));
            break;
        }
        case 'createObject(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => request.obj(TypeHandler.createObject(value))));
            break;
        }
        case 'openFile(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => request.obj(TypeHandler.openFile(value))));
            break;
        }
        case 'getConverter(Class,String)': {
            call.arity(2);
            const type = request.type(call.arg(0), `bad arguments: ${call.sig}`);
            const value = call.s(1);
            results.push(request.guarded(() => request.obj(TypeHandler.getDefault().getConverter(type)(value))));
            break;
        }
        case 'apply(Converter,String)': {
            call.arity(2);
            const converter = request.converter(call.arg(0), `bad arguments: ${call.sig}`);
            if (converter === null) {
                throw call.badArgs();
            }
            const value = call.s(1);
            results.push(request.guarded(() => request.obj(converter(value))));
            break;
        }
        case 'newTypeHandler(Map,Class,String)': {
            call.arity(3);
            const converters = new Map();
            for (const entry of listArg(call.arg(0), call)) {
                const pair = listArg(entry, call);
                if (pair.length !== 2) {
                    throw call.badArgs();
                }
                converters.set(request.type(pair[0], `bad arguments: ${call.sig}`),
                    request.converter(pair[1], `bad arguments: ${call.sig}`));
            }
            const type = request.type(call.arg(1), `bad arguments: ${call.sig}`);
            const value = call.s(2);
            results.push(request.guarded(() => {
                const converter = new TypeHandler.TypeHandler(converters).getConverter(type);
                if (converter === null) {
                    // A map that holds a null converter for the type gives one back, which cannot be applied.
                    nullPointer();
                }
                return request.obj(converter(value));
            }));
            break;
        }
        default:
            throw call.unknown();
        }
    }
    return request.results(results);
}

/**
 * Runs one call on the deprecated help formatter.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {DeprecatedHelp.HelpFormatter} hf the formatter.
 * @param {import('./request.js').Call} call the call to make.
 * @return {*} the result of the call.
 */
function helpFormatterCall(request, hf, call) {
    switch (call.sig) {
    case 'printHelp(String,Options)': {
        call.arity(2);
        const syntax = call.s(0);
        const options = request.options(call.arg(1));
        return request.guarded(() => {
            hf.printHelp(syntax, options);
            return null;
        });
    }
    case 'printHelp(String,Options,boolean)': {
        call.arity(3);
        const syntax = call.s(0);
        const options = request.options(call.arg(1));
        const autoUsage = call.b(2);
        return request.guarded(() => {
            hf.printHelp(syntax, options, autoUsage);
            return null;
        });
    }
    case 'printHelp(String,String,Options,String)': {
        call.arity(4);
        const syntax = call.s(0);
        const header = call.s(1);
        const options = request.options(call.arg(2));
        const footer = call.s(3);
        return request.guarded(() => {
            hf.printHelp(syntax, header, options, footer);
            return null;
        });
    }
    case 'printHelp(String,String,Options,String,boolean)': {
        call.arity(5);
        const syntax = call.s(0);
        const header = call.s(1);
        const options = request.options(call.arg(2));
        const footer = call.s(3);
        const autoUsage = call.b(4);
        return request.guarded(() => {
            hf.printHelp(syntax, header, options, footer, autoUsage);
            return null;
        });
    }
    case 'printHelp(int,String,String,Options,String)': {
        call.arity(5);
        const width = call.i(0);
        const syntax = call.s(1);
        const header = call.s(2);
        const options = request.options(call.arg(3));
        const footer = call.s(4);
        return request.guarded(() => {
            hf.printHelp(width, syntax, header, options, footer);
            return null;
        });
    }
    case 'printHelp(int,String,String,Options,String,boolean)': {
        call.arity(6);
        const width = call.i(0);
        const syntax = call.s(1);
        const header = call.s(2);
        const options = request.options(call.arg(3));
        const footer = call.s(4);
        const autoUsage = call.b(5);
        return request.guarded(() => {
            hf.printHelp(width, syntax, header, options, footer, autoUsage);
            return null;
        });
    }
    case 'printHelp(PrintWriter,int,String,String,Options,int,int,String)': {
        call.arity(7);
        const width = call.i(0);
        const syntax = call.s(1);
        const header = call.s(2);
        const options = request.options(call.arg(3));
        const leftPad = call.i(4);
        const descPad = call.i(5);
        const footer = call.s(6);
        return printed(request, writer =>
            hf.printHelp(writer, width, syntax, header, options, leftPad, descPad, footer));
    }
    case 'printHelp(PrintWriter,int,String,String,Options,int,int,String,boolean)': {
        call.arity(8);
        const width = call.i(0);
        const syntax = call.s(1);
        const header = call.s(2);
        const options = request.options(call.arg(3));
        const leftPad = call.i(4);
        const descPad = call.i(5);
        const footer = call.s(6);
        const autoUsage = call.b(7);
        return printed(request, writer =>
            hf.printHelp(writer, width, syntax, header, options, leftPad, descPad, footer, autoUsage));
    }
    case 'printOptions(PrintWriter,int,Options,int,int)': {
        call.arity(4);
        const width = call.i(0);
        const options = request.options(call.arg(1));
        const leftPad = call.i(2);
        const descPad = call.i(3);
        return printed(request, writer => hf.printOptions(writer, width, options, leftPad, descPad));
    }
    case 'printUsage(PrintWriter,int,String)': {
        call.arity(2);
        const width = call.i(0);
        const syntax = call.s(1);
        return printed(request, writer => hf.printUsage(writer, width, syntax));
    }
    case 'printUsage(PrintWriter,int,String,Options)': {
        call.arity(3);
        const width = call.i(0);
        const syntax = call.s(1);
        const options = request.options(call.arg(2));
        return printed(request, writer => hf.printUsage(writer, width, syntax, options));
    }
    case 'printWrapped(PrintWriter,int,int,String)': {
        call.arity(3);
        const width = call.i(0);
        const tabStop = call.i(1);
        const text = call.s(2);
        return printed(request, writer => hf.printWrapped(writer, width, tabStop, text));
    }
    case 'printWrapped(PrintWriter,int,String)': {
        call.arity(2);
        const width = call.i(0);
        const text = call.s(1);
        return printed(request, writer => hf.printWrapped(writer, width, text));
    }
    case 'renderOptions(StringBuffer,int,Options,int,int)': {
        call.arity(5);
        const buffer = new StringBuilder(nonNull(call.s(0), call));
        const width = call.i(1);
        const options = request.options(call.arg(2));
        const leftPad = call.i(3);
        const descPad = call.i(4);
        const result = request.guarded(() => {
            hf.renderOptions(buffer, width, options, leftPad, descPad);
            return null;
        });
        return result !== null ? result : buffer.toString();
    }
    case 'renderWrappedText(StringBuffer,int,int,String)': {
        call.arity(4);
        const buffer = new StringBuilder(nonNull(call.s(0), call));
        const width = call.i(1);
        const tabStop = call.i(2);
        const text = call.s(3);
        const result = request.guarded(() => {
            hf.renderWrappedText(buffer, width, tabStop, text);
            return null;
        });
        return result !== null ? result : buffer.toString();
    }
    case 'findWrapPos(String,int,int)': {
        call.arity(3);
        const text = call.s(0);
        const width = call.i(1);
        const startPos = call.i(2);
        return request.guarded(() => hf.findWrapPos(text, width, startPos));
    }
    case 'rtrim(String)': {
        call.arity(1);
        const text = call.s(0);
        return request.guarded(() => hf.rtrim(text));
    }
    case 'createPadding(int)': {
        call.arity(1);
        const length = call.i(0);
        return request.guarded(() => hf.createPadding(length));
    }
    case 'getDescription(Option)': {
        call.arity(1);
        const option = request.option(call.arg(0));
        return request.guarded(() => DeprecatedHelp.getDescription(option));
    }
    case 'getArgName()':
        call.arity(0);
        return request.guarded(() => hf.getArgName());
    case 'getDescPadding()':
        call.arity(0);
        return request.guarded(() => hf.getDescPadding());
    case 'getLeftPadding()':
        call.arity(0);
        return request.guarded(() => hf.getLeftPadding());
    case 'getLongOptPrefix()':
        call.arity(0);
        return request.guarded(() => hf.getLongOptPrefix());
    case 'getLongOptSeparator()':
        call.arity(0);
        return request.guarded(() => hf.getLongOptSeparator());
    case 'getNewLine()':
        call.arity(0);
        return request.guarded(() => hf.getNewLine());
    case 'getOptPrefix()':
        call.arity(0);
        return request.guarded(() => hf.getOptPrefix());
    case 'getSyntaxPrefix()':
        call.arity(0);
        return request.guarded(() => hf.getSyntaxPrefix());
    case 'getWidth()':
        call.arity(0);
        return request.guarded(() => hf.getWidth());
    case 'getOptionComparator()':
        call.arity(0);
        return request.guarded(() => hf.getOptionComparator() === null ? null : true);
    case 'setArgName(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => {
            hf.setArgName(value);
            return null;
        });
    }
    case 'setDescPadding(int)': {
        call.arity(1);
        const value = call.i(0);
        return request.guarded(() => {
            hf.setDescPadding(value);
            return null;
        });
    }
    case 'setLeftPadding(int)': {
        call.arity(1);
        const value = call.i(0);
        return request.guarded(() => {
            hf.setLeftPadding(value);
            return null;
        });
    }
    case 'setLongOptPrefix(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => {
            hf.setLongOptPrefix(value);
            return null;
        });
    }
    case 'setLongOptSeparator(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => {
            hf.setLongOptSeparator(value);
            return null;
        });
    }
    case 'setNewLine(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => {
            hf.setNewLine(value);
            return null;
        });
    }
    case 'setOptPrefix(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => {
            hf.setOptPrefix(value);
            return null;
        });
    }
    case 'setSyntaxPrefix(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => {
            hf.setSyntaxPrefix(value);
            return null;
        });
    }
    case 'setWidth(int)': {
        call.arity(1);
        const value = call.i(0);
        return request.guarded(() => {
            hf.setWidth(value);
            return null;
        });
    }
    case 'setOptionComparator(Comparator)': {
        call.arity(1);
        const comparator = request.comparator(call.arg(0), `bad arguments: ${call.sig}`);
        return request.guarded(() => {
            hf.setOptionComparator(comparator);
            return null;
        });
    }
    default:
        throw call.unknown();
    }
}

/**
 * Checks that an argument is not null, which a string buffer may not be.
 *
 * @param {?string} value the value of the argument.
 * @param {import('./request.js').Call} call the call the argument is of.
 * @return {string} the value.
 */
function nonNull(value, call) {
    if (value === null) {
        throw call.badArgs();
    }
    return value;
}

/**
 * Runs the helpFormatter operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function helpFormatterOp(request, req) {
    let hf;
    let writer = null;
    if (req.has('builder')) {
        const spec = map(req.get('builder'), 'builder');
        const builder = DeprecatedHelp.HelpFormatter.builder();
        if (spec.has('printWriter') && bool(spec.get('printWriter'), 'printWriter')) {
            writer = new StringBuilder();
            builder.setPrintWriter(new DeprecatedHelp.PrintWriter(writer));
        }
        if (spec.has('showDeprecated')) {
            const value = spec.get('showDeprecated');
            if (typeof value === 'boolean') {
                builder.setShowDeprecated(value);
            } else {
                builder.setShowDeprecated(request.deprecatedFormat(value, 'bad member: showDeprecated'));
            }
        }
        if (spec.has('showSince')) {
            builder.setShowSince(bool(spec.get('showSince'), 'showSince'));
        }
        hf = builder.get();
    } else {
        hf = new DeprecatedHelp.HelpFormatter();
    }
    const results = request.member(req, 'calls').map(call => helpFormatterCall(request, hf, call));
    const response = request.results(results);
    if (writer !== null) {
        response.set('writer', writer.toString());
    }
    return response;
}

/**
 * Makes the calls of a request on the builder of an option formatter.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {import('../help/OptionFormatter.js').Builder} builder the builder.
 * @param {import('./request.js').Call[]} calls the calls to make.
 * @return {import('../help/OptionFormatter.js').Builder} the builder.
 */
function formatBuilder(request, builder, calls) {
    for (const call of calls) {
        switch (call.sig) {
        case 'setArgumentNameDelimiters(String,String)':
            call.arity(2);
            builder.setArgumentNameDelimiters(call.s(0), call.s(1));
            break;
        case 'setDefaultArgName(String)':
            call.arity(1);
            builder.setDefaultArgName(call.s(0));
            break;
        case 'setDeprecatedFormatFunction(Function)':
            call.arity(1);
            builder.setDeprecatedFormatFunction(request.deprecatedFormat(call.arg(0), `bad arguments: ${call.sig}`));
            break;
        case 'setLongOptPrefix(String)':
            call.arity(1);
            builder.setLongOptPrefix(call.s(0));
            break;
        case 'setOptArgSeparator(String)':
            call.arity(1);
            builder.setOptArgSeparator(call.s(0));
            break;
        case 'setOptionalDelimiters(String,String)':
            call.arity(2);
            builder.setOptionalDelimiters(call.s(0), call.s(1));
            break;
        case 'setOptPrefix(String)':
            call.arity(1);
            builder.setOptPrefix(call.s(0));
            break;
        case 'setOptSeparator(String)':
            call.arity(1);
            builder.setOptSeparator(call.s(0));
            break;
        case 'setSyntaxFormatFunction(BiFunction)':
            call.arity(1);
            builder.setSyntaxFormatFunction(request.syntaxFormat(call.arg(0), `bad arguments: ${call.sig}`));
            break;
        default:
            throw call.unknown();
        }
    }
    return builder;
}

/**
 * Runs one call on the help formatter of the help package.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {HelpFormatter} hf the formatter.
 * @param {import('./request.js').Call} call the call to make.
 * @return {*} the result of the call.
 */
function helpCall(request, hf, call) {
    switch (call.sig) {
    case 'printHelp(String,String,Options,String,boolean)':
    case 'printHelp(String,String,Iterable,String,boolean)': {
        call.arity(5);
        const syntax = call.s(0);
        const header = call.s(1);
        const options = call.sig.includes('Iterable')
            ? request.optionList(call.arg(2), call) : request.options(call.arg(2));
        const footer = call.s(3);
        const autoUsage = call.b(4);
        return request.guarded(() => {
            hf.printHelp(syntax, header, options, footer, autoUsage);
            return null;
        });
    }
    case 'printOptions(Options)': {
        call.arity(1);
        const options = request.options(call.arg(0));
        return request.guarded(() => {
            hf.printOptions(options);
            return null;
        });
    }
    case 'printOptions(Iterable)': {
        call.arity(1);
        const options = request.optionList(call.arg(0), call);
        return request.guarded(() => {
            hf.printOptions(options);
            return null;
        });
    }
    case 'printOptions(TableDefinition)': {
        call.arity(1);
        const table = request.table(call.arg(0), `bad arguments: ${call.sig}`);
        return request.guarded(() => {
            hf.printOptions(table);
            return null;
        });
    }
    case 'sort(Options)': {
        call.arity(1);
        const options = call.arg(0) === null ? null : request.options(call.arg(0));
        return request.guarded(() => request.optViews(hf.sort(options)));
    }
    case 'sort(Iterable)': {
        call.arity(1);
        const options = call.arg(0) === null ? null : request.optionList(call.arg(0), call);
        return request.guarded(() => request.optViews(hf.sort(options)));
    }
    case 'toArgName(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => hf.toArgName(value));
    }
    case 'toSyntaxOptions(Options)': {
        call.arity(1);
        const options = request.options(call.arg(0));
        return request.guarded(() => hf.toSyntaxOptions(options));
    }
    case 'toSyntaxOptions(Iterable)': {
        call.arity(1);
        const options = request.optionList(call.arg(0), call);
        return request.guarded(() => hf.toSyntaxOptions(options));
    }
    case 'toSyntaxOptions(OptionGroup)': {
        call.arity(1);
        const group = request.group(call.arg(0));
        return request.guarded(() => hf.toSyntaxOptions(group));
    }
    case 'getOptionFormatter(Option)': {
        call.arity(1);
        const option = request.option(call.arg(0));
        return request.guarded(() => request.formatterView(hf.getOptionFormatter(option)));
    }
    case 'getSyntaxPrefix()':
        call.arity(0);
        return request.guarded(() => hf.getSyntaxPrefix());
    case 'setSyntaxPrefix(String)': {
        call.arity(1);
        const value = call.s(0);
        return request.guarded(() => {
            hf.setSyntaxPrefix(value);
            return null;
        });
    }
    case 'getTableDefinition(Iterable)': {
        call.arity(1);
        const options = request.optionList(call.arg(0), call);
        return request.guarded(() => request.tableView(hf.getTableDefinition(options)));
    }
    default:
        throw call.unknown();
    }
}

/**
 * Runs the help operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function helpOp(request, req) {
    const spec = req.has('builder') ? map(req.get('builder'), 'builder') : new Map();
    let text = null;
    const builder = HelpFormatter.builder();
    if (spec.has('comparator')) {
        builder.setComparator(request.comparator(spec.get('comparator'), 'bad member: comparator'));
    }
    if (spec.has('helpAppendable')) {
        const value = spec.get('helpAppendable');
        if (value === null) {
            builder.setHelpAppendable(null);
        } else {
            text = new StringBuilder();
            builder.setHelpAppendable(request.appendable(value, text, 'bad member: helpAppendable'));
        }
    }
    if (spec.has('optionFormatBuilder')) {
        const value = spec.get('optionFormatBuilder');
        builder.setOptionFormatBuilder(value === null ? null
            : formatBuilder(request, OptionFormatter.builder(), request.calls(value, 'optionFormatBuilder')));
    }
    if (spec.has('optionGroupSeparator')) {
        builder.setOptionGroupSeparator(str(spec.get('optionGroupSeparator'), 'optionGroupSeparator'));
    }
    if (spec.has('showSince')) {
        builder.setShowSince(bool(spec.get('showSince'), 'showSince'));
    }
    let hf;
    try {
        hf = builder.get();
    } catch (error) {
        if (error instanceof RuntimeException) {
            throw new Wrapped(error);
        }
        throw error;
    }
    const results = request.member(req, 'calls').map(call => helpCall(request, hf, call));
    const response = request.results(results);
    if (text !== null) {
        response.set('text', text.toString());
    }
    return response;
}

/**
 * Runs the optionFormatter operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function optionFormatterOp(request, req) {
    const option = request.option(req.get('option') ?? null);
    let last = null;
    let formatter;
    try {
        if (req.has('builder')) {
            last = formatBuilder(request, OptionFormatter.builder(), request.calls(req.get('builder'), 'builder'));
            formatter = last.build(option);
        } else {
            formatter = OptionFormatter.from(option);
        }
        if (req.has('copy')) {
            const copyCalls = request.calls(req.get('copy'), 'copy');
            last = formatBuilder(request, new OptionFormatterBuilder(formatter), copyCalls);
            formatter = last.build(option);
        }
    } catch (error) {
        if (error instanceof RequestError) {
            throw error;
        }
        if (error instanceof RuntimeException) {
            throw new Wrapped(error);
        }
        throw error;
    }
    const builder = last !== null ? last : OptionFormatter.builder();
    const results = [];
    for (const call of request.member(req, 'calls')) {
        switch (call.sig) {
        case 'getArgName()':
            call.arity(0);
            results.push(request.guarded(() => formatter.getArgName()));
            break;
        case 'getBothOpt()':
            call.arity(0);
            results.push(request.guarded(() => formatter.getBothOpt()));
            break;
        case 'getDescription()':
            call.arity(0);
            results.push(request.guarded(() => formatter.getDescription()));
            break;
        case 'getLongOpt()':
            call.arity(0);
            results.push(request.guarded(() => formatter.getLongOpt()));
            break;
        case 'getOpt()':
            call.arity(0);
            results.push(request.guarded(() => formatter.getOpt()));
            break;
        case 'getSince()':
            call.arity(0);
            results.push(request.guarded(() => formatter.getSince()));
            break;
        case 'isRequired()':
            call.arity(0);
            results.push(request.guarded(() => formatter.isRequired()));
            break;
        case 'toOptional(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => formatter.toOptional(value)));
            break;
        }
        case 'toSyntaxOption()':
            call.arity(0);
            results.push(request.guarded(() => formatter.toSyntaxOption()));
            break;
        case 'toSyntaxOption(boolean)': {
            call.arity(1);
            const required = call.b(0);
            results.push(request.guarded(() => formatter.toSyntaxOption(required)));
            break;
        }
        case 'toArgName(String)': {
            call.arity(1);
            const value = call.s(0);
            results.push(request.guarded(() => builder.toArgName(value)));
            break;
        }
        default:
            throw call.unknown();
        }
    }
    return request.results(results);
}

/**
 * Runs one call on a text help appendable.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {TextHelpAppendable} appendable the appendable.
 * @param {import('./request.js').Call} call the call to make.
 * @return {*} the result of the call.
 */
function textHelpCall(request, appendable, call) {
    switch (call.sig) {
    case 'appendHeader(int,CharSequence)': {
        call.arity(2);
        const level = call.i(0);
        const text = call.s(1);
        return request.guarded(() => {
            appendable.appendHeader(level, text);
            return null;
        });
    }
    case 'appendList(boolean,Collection)': {
        call.arity(2);
        const ordered = call.b(0);
        const items = call.arg(1) === null ? null : call.strs(1);
        return request.guarded(() => {
            appendable.appendList(ordered, items);
            return null;
        });
    }
    case 'appendParagraph(CharSequence)': {
        call.arity(1);
        const text = call.s(0);
        return request.guarded(() => {
            appendable.appendParagraph(text);
            return null;
        });
    }
    case 'appendTable(TableDefinition)': {
        call.arity(1);
        const table = request.table(call.arg(0), `bad arguments: ${call.sig}`);
        return request.guarded(() => {
            appendable.appendTable(table);
            return null;
        });
    }
    case 'appendTitle(CharSequence)': {
        call.arity(1);
        const text = call.s(0);
        return request.guarded(() => {
            appendable.appendTitle(text);
            return null;
        });
    }
    case 'appendFormat(String,Object...)':
    case 'appendParagraphFormat(String,Object...)': {
        call.arity(2);
        const formatString = call.s(0);
        if (call.arg(1) === null) {
            throw call.badArgs();
        }
        const args = request.objects(call.arg(1), `bad arguments: ${call.sig}`);
        const paragraph = call.sig.startsWith('appendParagraphFormat');
        return request.guarded(() => {
            if (paragraph) {
                appendable.appendParagraphFormat(formatString, args);
            } else {
                appendable.appendFormat(formatString, args);
            }
            return null;
        });
    }
    case 'printWrapped(String)': {
        call.arity(1);
        const text = call.s(0);
        return request.guarded(() => {
            appendable.printWrapped(text);
            return null;
        });
    }
    case 'printWrapped(String,TextStyle)': {
        call.arity(2);
        const text = call.s(0);
        const style = request.styleBuilder(call.arg(1), `bad arguments: ${call.sig}`).get();
        return request.guarded(() => {
            appendable.printWrapped(text, style);
            return null;
        });
    }
    case 'append(char)': {
        call.arity(1);
        const ch = call.c(0);
        return request.guarded(() => {
            appendable.append(ch);
            return null;
        });
    }
    case 'append(CharSequence)': {
        call.arity(1);
        const text = call.s(0);
        return request.guarded(() => {
            appendable.append(text);
            return null;
        });
    }
    case 'append(CharSequence,int,int)': {
        call.arity(3);
        const text = call.s(0);
        const start = call.i(1);
        const end = call.i(2);
        return request.guarded(() => {
            appendable.append(text, start, end);
            return null;
        });
    }
    case 'getIndent()':
        call.arity(0);
        return request.guarded(() => appendable.getIndent());
    case 'getLeftPad()':
        call.arity(0);
        return request.guarded(() => appendable.getLeftPad());
    case 'getMaxWidth()':
        call.arity(0);
        return request.guarded(() => appendable.getMaxWidth());
    case 'setIndent(int)': {
        call.arity(1);
        const value = call.i(0);
        return request.guarded(() => {
            appendable.setIndent(value);
            return null;
        });
    }
    case 'setLeftPad(int)': {
        call.arity(1);
        const value = call.i(0);
        return request.guarded(() => {
            appendable.setLeftPad(value);
            return null;
        });
    }
    case 'setMaxWidth(int)': {
        call.arity(1);
        const value = call.i(0);
        return request.guarded(() => {
            appendable.setMaxWidth(value);
            return null;
        });
    }
    case 'getTextStyleBuilder()':
        call.arity(0);
        return request.guarded(() => appendable.getTextStyleBuilder().get().toString());
    case 'indexOfWrap(CharSequence,int,int)': {
        call.arity(3);
        const text = call.s(0);
        const width = call.i(1);
        const startPos = call.i(2);
        return request.guarded(() => indexOfWrap(text, width, startPos));
    }
    case 'makeColumnQueue(CharSequence,TextStyle)': {
        call.arity(2);
        const text = call.s(0);
        const style = request.styleBuilder(call.arg(1), `bad arguments: ${call.sig}`).get();
        return request.guarded(() => [...appendable.makeColumnQueue(text, style)]);
    }
    case 'adjustTableFormat(TableDefinition)': {
        call.arity(1);
        const table = request.table(call.arg(0), `bad arguments: ${call.sig}`);
        return request.guarded(() => request.tableView(appendable.adjustTableFormat(table)));
    }
    case 'resize(TextStyle.Builder,double)': {
        call.arity(2);
        const style = request.styleBuilder(call.arg(0), `bad arguments: ${call.sig}`);
        const fraction = call.d(1);
        return request.guarded(() => appendable.resize(style, fraction).get().toString());
    }
    case 'writeColumnQueues(List,List)': {
        call.arity(2);
        const queues = listArg(call.arg(0), call)
            .map(queue => request.stringItems(queue, `bad arguments: ${call.sig}`));
        const styles = request.styles(call.arg(1), `bad arguments: ${call.sig}`);
        return request.guarded(() => {
            appendable.writeColumnQueues(queues, styles);
            return null;
        });
    }
    default:
        throw call.unknown();
    }
}

/**
 * Runs the textHelp operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function textHelpOp(request, req) {
    const text = new StringBuilder();
    const appendable = request.appendable(req.has('appendable') ? req.get('appendable') : new Map(), text,
        'bad member: appendable');
    const results = request.member(req, 'calls').map(call => textHelpCall(request, appendable, call));
    const response = request.results(results);
    response.set('text', text.toString());
    return response;
}

/**
 * Runs the textStyle operation.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
function textStyleOp(request, req) {
    const style = request.styleBuilder(req.has('style') ? req.get('style') : new Map(), 'bad member: style').get();
    const results = [];
    for (const call of request.member(req, 'calls')) {
        switch (call.sig) {
        case 'getAlignment()':
            call.arity(0);
            results.push(request.guarded(() => style.getAlignment()));
            break;
        case 'getIndent()':
            call.arity(0);
            results.push(request.guarded(() => style.getIndent()));
            break;
        case 'getLeftPad()':
            call.arity(0);
            results.push(request.guarded(() => style.getLeftPad()));
            break;
        case 'getMaxWidth()':
            call.arity(0);
            results.push(request.guarded(() => style.getMaxWidth()));
            break;
        case 'getMinWidth()':
            call.arity(0);
            results.push(request.guarded(() => style.getMinWidth()));
            break;
        case 'isScalable()':
            call.arity(0);
            results.push(request.guarded(() => style.isScalable()));
            break;
        case 'pad(boolean,CharSequence)': {
            call.arity(2);
            const addIndent = call.b(0);
            const text = call.s(1);
            results.push(request.guarded(() => String(style.pad(addIndent, text))));
            break;
        }
        case 'toString()':
            call.arity(0);
            results.push(request.guarded(() => style.toString()));
            break;
        default:
            throw call.unknown();
        }
    }
    return request.results(results);
}

/**
 * Runs one request.
 *
 * @param {import('./request.js').Request} request the request.
 * @param {Map<string, *>} req the request.
 * @return {Map<string, *>} the response.
 */
export function handle(request, req) {
    const op = req.get('op');
    if (typeof op !== 'string') {
        throw new RequestError(`unknown op: ${req.has('op') ? stringifyJson(op, true) : 'undefined'}`);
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
        throw new RequestError(`unknown op: ${stringifyJson(op, true)}`);
    }
}

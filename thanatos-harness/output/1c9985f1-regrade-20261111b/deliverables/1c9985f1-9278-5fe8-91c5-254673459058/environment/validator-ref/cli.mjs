#!/usr/bin/env node
// validator-cli: the reference command line over validator.js.
//
// It exposes the library as a command so that a single invocation has a standard output, a standard error and an
// exit status that can be compared. Nothing here validates or sanitizes anything itself: every answer comes from
// the library in ../original/src/index.js.
//
//   validator-cli script            read JSON Lines operations from standard input, one result line each
//   validator-cli call <fn> [arg…]  call one function; standard input is its first argument unless --no-input
//   validator-cli get <name>        print a non-function property of the library (version, locale lists, …)
//   validator-cli list              print the library's property names, in the library's own order
//   validator-cli version           print the versions
//   validator-cli help              print this usage
//
// VALUES.  Every value the library returns is printed in one line in this encoding:
//
//   undefined            undefined
//   null                 null
//   boolean              true / false
//   number               '#' followed by String(n); -0, NaN, Infinity and -Infinity print as themselves
//   bigint               '#' followed by the digits and 'n'
//   string               JSON.stringify of the string
//   Date                 '@' followed by date.toISOString()
//   RegExp               '/' source '/' flags
//   array                '[' the encoded elements joined with ',' ']'
//   plain object         '{' JSON.stringify(key) ':' encoded value, joined with ',' '}'
//   function             '<function ' the function's name '>'
//
// A thrown value prints as '!' followed by `${err.name}: ${err.message}` for an Error, or '!throw ' and the encoded
// value otherwise.
//
// ARGUMENTS.  Arguments are JSON values, with objects of one key '$' standing for what JSON cannot write:
//
//   {"$":"undefined"}                      undefined
//   {"$":"NaN"} {"$":"Infinity"} {"$":"-Infinity"} {"$":"-0"}
//   {"$":"regexp","source":"…","flags":"…"}   new RegExp(source, flags)
//   {"$":"date","value":…}                 new Date(value)
//   {"$":"bigint","value":"…"}             BigInt(value)
//
// The marker is recognised at any depth, inside arrays and inside the option objects.
//
// SCRIPT.  Each non-empty line of standard input is one JSON object:
//
//   {"fn":"isEmail","args":["a@b.co",{"allow_display_name":true}]}
//        call validator[fn] with those arguments and print the encoded result
//   {"get":"isAlphaLocales"}
//        print the encoded value of that property
//   {"chain":[["trim"],["normalizeEmail",{"all_lowercase":false}],["isEmail"]],"input":" A@B.co "}
//        feed input through the steps, each step's result being the first argument of the next, and print the last
//        result; a step that throws stops the chain and prints '!step ' the step's index ' ' the error
//
// Lines of only whitespace are skipped. A line that is not a JSON object, or an operation without 'fn', 'get' or
// 'chain', is a usage error: nothing more is read, the message goes to standard error and the exit status is 2.
// Otherwise the exit status is 1 if any operation threw and 0 if none did.
import { readFileSync } from 'node:fs';
import validator from '../original/src/index.js';

const USAGE = `usage: validator-cli <command> [argument…]

  script              read JSON Lines operations from standard input
  call <fn> [arg…]    call one function, standard input first unless --no-input
  get <name>          print a property of the library
  list                print the library's property names
  version             print the versions
  help                print this usage
`;

function numberToString(n) {
  if (Number.isNaN(n)) return 'NaN';
  if (n === Infinity) return 'Infinity';
  if (n === -Infinity) return '-Infinity';
  if (n === 0 && Object.is(n, -0)) return '-0';
  return String(n);
}

function encode(value) {
  if (value === undefined) return 'undefined';
  if (value === null) return 'null';
  switch (typeof value) {
    case 'boolean': return value ? 'true' : 'false';
    case 'number': return `#${numberToString(value)}`;
    case 'bigint': return `#${value.toString()}n`;
    case 'string': return JSON.stringify(value);
    case 'function': return `<function ${value.name}>`;
    case 'symbol': return `<symbol ${value.description}>`;
    default: break;
  }
  if (value instanceof Date) {
    const time = value.getTime();
    return Number.isNaN(time) ? '@Invalid Date' : `@${value.toISOString()}`;
  }
  if (value instanceof RegExp) return `/${value.source}/${value.flags}`;
  if (Array.isArray(value)) return `[${value.map(encode).join(',')}]`;
  return `{${Object.keys(value).map((k) => `${JSON.stringify(k)}:${encode(value[k])}`).join(',')}}`;
}

function encodeThrown(thrown) {
  if (thrown instanceof Error) return `!${thrown.name}: ${thrown.message}`;
  return `!throw ${encode(thrown)}`;
}

function decode(value) {
  if (value === null || typeof value !== 'object') return value;
  if (Array.isArray(value)) return value.map(decode);
  if (Object.prototype.hasOwnProperty.call(value, '$')) {
    switch (value.$) {
      case 'undefined': return undefined;
      case 'NaN': return NaN;
      case 'Infinity': return Infinity;
      case '-Infinity': return -Infinity;
      case '-0': return -0;
      case 'regexp': return new RegExp(value.source, value.flags === undefined ? '' : value.flags);
      case 'date': return new Date(decode(value.value));
      case 'bigint': return BigInt(value.value);
      default: throw new UsageError(`unknown marker '${value.$}'`);
    }
  }
  const out = {};
  for (const key of Object.keys(value)) out[key] = decode(value[key]);
  return out;
}

class UsageError extends Error {}

function lookup(name) {
  if (!Object.prototype.hasOwnProperty.call(validator, name)) throw new Error(`unknown name '${name}'`);
  return validator[name];
}

function callFunction(name, args) {
  const fn = lookup(name);
  if (typeof fn !== 'function') throw new Error(`'${name}' is not a function`);
  return fn(...args);
}

function runOperation(op) {
  if (op === null || typeof op !== 'object' || Array.isArray(op)) throw new UsageError('operation is not an object');
  if (Object.prototype.hasOwnProperty.call(op, 'fn')) {
    const args = op.args === undefined ? [] : op.args;
    if (!Array.isArray(args)) throw new UsageError("'args' is not an array");
    return callFunction(op.fn, args.map(decode));
  }
  if (Object.prototype.hasOwnProperty.call(op, 'get')) return lookup(op.get);
  if (Object.prototype.hasOwnProperty.call(op, 'chain')) {
    if (!Array.isArray(op.chain)) throw new UsageError("'chain' is not an array");
    let value = decode(op.input);
    for (let i = 0; i < op.chain.length; i += 1) {
      const step = op.chain[i];
      if (!Array.isArray(step) || step.length === 0) throw new UsageError(`step ${i} is not a non-empty array`);
      try {
        value = callFunction(step[0], [value, ...step.slice(1).map(decode)]);
      } catch (err) {
        const inner = encodeThrown(err);
        throw new Chained(`step ${i} ${inner.slice(1)}`);
      }
    }
    return value;
  }
  throw new UsageError("operation has none of 'fn', 'get' and 'chain'");
}

class Chained extends Error {}

function script(text) {
  const out = [];
  let failed = false;
  const lines = text.split('\n');
  for (let i = 0; i < lines.length; i += 1) {
    if (lines[i].trim() === '') continue;
    let op;
    try {
      op = JSON.parse(lines[i]);
    } catch (err) {
      throw new UsageError(`line ${i + 1}: ${err.message}`);
    }
    try {
      out.push(encode(runOperation(op)));
    } catch (err) {
      if (err instanceof UsageError) throw new UsageError(`line ${i + 1}: ${err.message}`);
      failed = true;
      out.push(err instanceof Chained ? `!${err.message}` : encodeThrown(err));
    }
  }
  if (out.length > 0) process.stdout.write(`${out.join('\n')}\n`);
  return failed ? 1 : 0;
}

function readStdin() {
  try {
    return readFileSync(0, 'utf8');
  } catch (err) {
    if (err.code === 'EAGAIN' || err.code === 'EOF') return '';
    throw err;
  }
}

function main(argv) {
  if (argv.length === 0) {
    process.stderr.write(USAGE);
    return 2;
  }
  const command = argv[0];
  const rest = argv.slice(1);
  switch (command) {
    case 'help':
    case '--help':
    case '-h':
      process.stdout.write(USAGE);
      return 0;
    case 'version':
    case '--version':
    case '-V':
      process.stdout.write(`validator-cli 1.0.0 (validator.js ${validator.version})\n`);
      return 0;
    case 'list':
      if (rest.length > 0) throw new UsageError(`list takes no argument, got '${rest[0]}'`);
      process.stdout.write(`${Object.keys(validator).join('\n')}\n`);
      return 0;
    case 'get': {
      if (rest.length !== 1) throw new UsageError('get takes one name');
      process.stdout.write(`${encode(lookup(rest[0]))}\n`);
      return 0;
    }
    case 'script':
      if (rest.length > 0) throw new UsageError(`script takes no argument, got '${rest[0]}'`);
      return script(readStdin());
    case 'call': {
      let args = rest;
      let useStdin = true;
      if (args[0] === '--no-input') {
        useStdin = false;
        args = args.slice(1);
      }
      if (args.length === 0) throw new UsageError('call takes a function name');
      const [name, ...jsonArgs] = args;
      const decoded = jsonArgs.map((text, i) => {
        try {
          return decode(JSON.parse(text));
        } catch (err) {
          if (err instanceof UsageError) throw err;
          throw new UsageError(`argument ${i + 1}: ${err.message}`);
        }
      });
      const all = useStdin ? [readStdin(), ...decoded] : decoded;
      try {
        process.stdout.write(`${encode(callFunction(name, all))}\n`);
      } catch (err) {
        process.stderr.write(`validator-cli: ${encodeThrown(err).slice(1)}\n`);
        return 1;
      }
      return 0;
    }
    default:
      throw new UsageError(`unknown command '${command}'`);
  }
}

let status;
try {
  status = main(process.argv.slice(2));
} catch (err) {
  if (err instanceof UsageError) {
    process.stderr.write(`validator-cli: ${err.message}\n`);
    status = 2;
  } else {
    process.stderr.write(`validator-cli: ${encodeThrown(err).slice(1)}\n`);
    status = 1;
  }
}
process.exitCode = status;

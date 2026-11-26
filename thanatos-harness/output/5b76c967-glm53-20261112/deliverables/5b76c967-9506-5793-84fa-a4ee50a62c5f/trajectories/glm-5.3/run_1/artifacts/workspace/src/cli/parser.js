// Port of clap's argument parser (parser/parser.rs, parser/validator.rs) and
// `clap_lex`, reduced to the settings vivid uses: no value terminators, no
// value delimiters, no `allow_hyphen_values`, no external subcommands, no
// groups and no required arguments.

import { createUsageWithTitle } from './usage.js';
import { didYouMean, didYouMeanFlag } from './suggestions.js';
import {
  ClapError,
  getHelpFlag,
  invalidSubcommandError,
  invalidUtf8Error,
  invalidValueError,
  missingSubcommandError,
  tooManyValuesError,
  unrecognizedSubcommandError,
  unknownArgumentError,
} from './errors.js';
import { writeHelp } from './help.js';
import { decodeUtf8, lossyString } from './lossy.js';

import fs from 'node:fs';

// A command-line argument as raw bytes; `str` is null when the bytes are not
// valid UTF-8.
export class RawArg {
  constructor(bytes) {
    this.bytes = bytes;
    this.str = decodeUtf8(bytes);
  }
}

// Read the raw arguments, skipping the program name. On Linux the bytes come
// from `/proc/self/cmdline`; elsewhere `process.argv` is used. The Node
// executable is the first entry there, so the first two are dropped.
export function readRawArgs() {
  if (process.platform === 'linux') {
    try {
      const data = fs.readFileSync('/proc/self/cmdline');
      const parts = [];
      let start = 0;
      for (let i = 0; i < data.length; i += 1) {
        if (data[i] === 0) {
          parts.push(data.subarray(start, i));
          start = i + 1;
        }
      }
      if (start < data.length) {
        parts.push(data.subarray(start));
      }
      if (parts.length > 2) {
        return parts.slice(2).map((b) => new RawArg(b));
      }
    } catch {
      // Fall through to `process.argv`.
    }
  }
  return process.argv.slice(2).map((a) => new RawArg(Buffer.from(a, 'utf8')));
}

// `clap_lex::ParsedArg`
class ParsedArg {
  constructor(raw) {
    this.raw = raw;
  }

  toValue() {
    return this.raw.str;
  }

  // `is_escape`: exactly "--"
  isEscape() {
    return this.raw.bytes.length === 2 && this.raw.bytes[0] === 0x2d &&
      this.raw.bytes[1] === 0x2d;
  }

  // `is_short`: starts with a single "-" and is not just "-"
  isShort() {
    return this.raw.bytes.length > 1 && this.raw.bytes[0] === 0x2d &&
      !(this.raw.bytes.length === 2 && this.raw.bytes[1] === 0x2d);
  }

  // `is_long`: starts with "--" and is not exactly "--"
  isLong() {
    return this.raw.bytes.length > 2 && this.raw.bytes[0] === 0x2d &&
      this.raw.bytes[1] === 0x2d;
  }

  // `display`: `to_string_lossy`
  display() {
    return this.raw.str !== null ? this.raw.str : lossyString(this.raw.bytes);
  }

  // `to_long`: split "--flag=value" into (flag, value).
  toLong() {
    if (!this.isLong()) {
      return null;
    }
    const rest = this.raw.bytes.subarray(2);
    const eq = rest.indexOf(0x3d);
    if (eq === -1) {
      return { flagBytes: rest, flag: decodeUtf8(rest), value: null };
    }
    const flagBytes = rest.subarray(0, eq);
    const value = rest.subarray(eq + 1);
    return { flagBytes, flag: decodeUtf8(flagBytes), value };
  }

  // `to_short`
  toShort() {
    if (!this.isShort()) {
      return null;
    }
    return new ShortFlags(this.raw.bytes.subarray(1));
  }
}

// `clap_lex::ShortFlags`
class ShortFlags {
  constructor(bytes) {
    this.bytes = bytes;
    this.pos = 0; // byte position of the next flag
    this.done = false; // the whole remainder was returned as a value
  }

  clone() {
    const c = new ShortFlags(this.bytes);
    c.pos = this.pos;
    c.done = this.done;
    return c;
  }

  // `next_flag`: the next flag character, or the invalid UTF-8 remainder.
  nextFlag() {
    if (this.pos >= this.bytes.length) {
      return null;
    }
    const decoded = decodeChar(this.bytes, this.pos);
    if (decoded !== null) {
      this.pos += decoded.length;
      return decoded.char;
    }
    if (this.done) {
      return null;
    }
    this.done = true;
    return { invalid: this.bytes.subarray(this.pos) };
  }

  // `next_value_os`: the value attached after the current flag position.
  nextValueOs() {
    if (this.pos < this.bytes.length && !this.done) {
      const value = this.bytes.subarray(this.pos);
      this.pos = this.bytes.length;
      this.done = true;
      return value;
    }
    return null;
  }
}

// Decode the character at `pos`, following `split_nonutf8_once` (null when the
// bytes at `pos` cannot start a valid UTF-8 sequence).
function decodeChar(bytes, pos) {
  const b = bytes[pos];
  if (b < 0x80) {
    return { char: String.fromCharCode(b), length: 1 };
  }
  if (b >= 0xc2 && b <= 0xdf && (bytes[pos + 1] & 0xc0) === 0x80) {
    return { char: String.fromCharCode(((b & 0x1f) << 6) | (bytes[pos + 1] & 0x3f)), length: 2 };
  }
  if (b >= 0xe0 && b <= 0xef && (bytes[pos + 1] & 0xc0) === 0x80 &&
    (bytes[pos + 2] & 0xc0) === 0x80) {
    const value = ((b & 0x0f) << 12) | ((bytes[pos + 1] & 0x3f) << 6) | (bytes[pos + 2] & 0x3f);
    if (value >= 0x800 && !(value >= 0xd800 && value <= 0xdfff)) {
      return { char: String.fromCharCode(value), length: 3 };
    }
  }
  if (b >= 0xf0 && b <= 0xf4 && (bytes[pos + 1] & 0xc0) === 0x80 &&
    (bytes[pos + 2] & 0xc0) === 0x80 && (bytes[pos + 3] & 0xc0) === 0x80) {
    const value = ((b & 0x07) << 18) | ((bytes[pos + 1] & 0x3f) << 12) |
      ((bytes[pos + 2] & 0x3f) << 6) | (bytes[pos + 3] & 0x3f);
    if (value >= 0x10000 && value <= 0x10ffff) {
      return { char: String.fromCodePoint(value), length: 4 };
    }
  }
  return null;
}

// Values collected for one argument occurrence.
class MatchedArg {
  constructor(source) {
    this.values = [];
    this.source = source;
  }
}

export class ArgMatcher {
  constructor() {
    this.args = new Map(); // id -> MatchedArg (insertion order)
    this.pending = null; // { id, ident, rawVals: Buffer[] }
    this.subcommand = null; // { name, matches }
  }

  contains(id) {
    return this.args.has(id);
  }

  argIds() {
    return [...this.args.keys()];
  }

  getOne(id) {
    const m = this.args.get(id);
    if (m === undefined || m.values.length === 0) {
      return null;
    }
    return m.values[m.values.length - 1].value;
  }

  remove(id) {
    return this.args.delete(id);
  }

  startCustomArg(arg, source) {
    this.args.set(arg.id, new MatchedArg(source));
  }

  addValTo(id, value) {
    const m = this.args.get(id);
    m.values.push({ value });
  }

  // `pending_values_mut`
  pendingValuesMut(id, ident) {
    if (this.pending === null || this.pending.id !== id) {
      this.pending = { id, ident, rawVals: [] };
    }
    return this.pending.rawVals;
  }

  takePending() {
    const p = this.pending;
    this.pending = null;
    return p;
  }

  pendingArgId() {
    return this.pending !== null ? this.pending.id : null;
  }

  // `needs_more_vals`
  needsMoreVals(arg) {
    const numPending = this.pending !== null ? this.pending.rawVals.length : 0;
    return numPending < arg.numArgs.max;
  }

  // `check_explicit` with `ArgPredicate::IsPresent`
  checkExplicitPresent(id) {
    const m = this.args.get(id);
    return m !== undefined && m.source !== 'DefaultValue';
  }
}

// `parser::ParseState`
const VALUES_DONE = 'ValuesDone';

export class Parser {
  constructor(cmd) {
    this.cmd = cmd;
  }

  // `Parser::get_matches_with`
  getMatchesWith(matcher, rawArgs, cursor) {
    this.parse(matcher, rawArgs, cursor);
    const pendingErr = this.resolvePending(matcher);
    if (pendingErr !== null) {
      throw pendingErr;
    }
    this.addDefaults(matcher);
    this.validate(matcher);
  }

  // `Parser::parse`
  parse(matcher, rawArgs, cursor) {
    let subcmdName = null;
    let parseState = { state: VALUES_DONE };
    let posCounter = 1;
    let trailingValues = false;

    while (cursor.idx < rawArgs.length) {
      const argOs = new ParsedArg(rawArgs[cursor.idx]);
      cursor.idx += 1;

      if (!trailingValues) {
        if (parseState.state === VALUES_DONE) {
          const scName = this.possibleSubcommand(argOs.toValue());
          if (scName !== null) {
            if (scName === 'help' && !this.cmd.disableHelpSubcommand) {
              throw this.parseHelpSubcommand(rawArgs.slice(cursor.idx));
            }
            subcmdName = scName;
            break;
          }
        }

        if (argOs.isEscape()) {
          trailingValues = true;
          continue;
        }
        const long = argOs.toLong();
        if (long !== null) {
          const res = this.parseLongArg(long, matcher);
          switch (res.state) {
            case VALUES_DONE:
              parseState = { state: VALUES_DONE };
              continue;
            case 'Opt':
              parseState = { state: 'Opt', id: res.id };
              continue;
            case 'NoMatchingArg': {
              this.resolvePending(matcher);
              const remainingArgs = rawArgs.slice(cursor.idx).map((r) => r.str);
              throw this.didYouMeanError(res.arg, matcher, remainingArgs,
                trailingValues);
            }
            case 'UnneededAttachedValue': {
              this.resolvePending(matcher);
              throw tooManyValuesError(this.cmd, res.rest, res.arg,
                createUsageWithTitle(this.cmd, res.used));
            }
            default:
              break;
          }
        } else {
          const shortArg = argOs.toShort();
          if (shortArg !== null) {
            const res = this.parseShortArg(shortArg, matcher);
            switch (res.state) {
              case 'NoArg':
                break;
              case VALUES_DONE:
                parseState = { state: VALUES_DONE };
                continue;
              case 'Opt':
                parseState = { state: 'Opt', id: res.id };
                continue;
              case 'NoMatchingArg': {
                this.resolvePending(matcher);
                const suggestedTrailingArg = !trailingValues && this.cmd.hasPositionals();
                throw unknownArgumentError(this.cmd, res.arg, null,
                  suggestedTrailingArg, createUsageWithTitle(this.cmd, []));
              }
              default:
                break;
            }
          }
        }

        if (parseState.state === 'Opt') {
          const arg = this.cmd.find(parseState.id);
          const argValues = matcher.pendingValuesMut(arg.id, null);
          argValues.push(argOs.raw.bytes);
          parseState = matcher.needsMoreVals(arg)
            ? { state: 'Opt', id: arg.id }
            : { state: VALUES_DONE };
          continue;
        }
      }

      // Positional argument handling.
      const posArg = this.cmd.findIndex(posCounter);
      if (posArg !== null) {
        if (matcher.pendingArgId() !== posArg.id) {
          const err = this.resolvePending(matcher);
          if (err !== null) {
            throw err;
          }
        }
        const argValues = matcher.pendingValuesMut(posArg.id, 'Index');
        argValues.push(argOs.raw.bytes);
        if (!posArg.isMultiple()) {
          posCounter += 1;
          parseState = { state: VALUES_DONE };
        } else {
          parseState = { state: 'Pos', id: posArg.id };
        }
      } else {
        this.resolvePending(matcher);
        throw this.matchArgError(argOs, trailingValues);
      }
    }

    if (subcmdName !== null) {
      const sc = this.cmd.buildSubcommand(subcmdName);
      const scMatcher = new ArgMatcher();
      const subParser = new Parser(sc);
      subParser.getMatchesWith(scMatcher, rawArgs, cursor);
      matcher.subcommand = { name: subcmdName, matches: scMatcher };
    }
  }

  // `Parser::match_arg_error`
  matchArgError(argOs, trailingValues) {
    if (trailingValues) {
      if (this.possibleSubcommand(argOs.toValue()) !== null) {
        return unnecessaryDoubleDashError(this.cmd, argOs.display(),
          createUsageWithTitle(this.cmd, []));
      }
    }

    const suggestedTrailingArg = !trailingValues && this.cmd.hasPositionals() &&
      (argOs.isLong() || argOs.isShort());

    if (this.cmd.hasSubcommands()) {
      const candidates = didYouMean(argOs.display(), this.cmd.allSubcommandNames());
      if (candidates.length > 0) {
        return invalidSubcommandError(this.cmd, argOs.display(), candidates,
          this.cmd.getBinNameFallback(), suggestedTrailingArg,
          createUsageWithTitle(this.cmd, []));
      }

      if (!this.cmd.hasPositionals() || this.cmd.inferSubcommands) {
        return unrecognizedSubcommandError(this.cmd, argOs.display(),
          createUsageWithTitle(this.cmd, []));
      }
    }

    return unknownArgumentError(this.cmd, argOs.display(), null, suggestedTrailingArg,
      createUsageWithTitle(this.cmd, []));
  }

  // `Parser::possible_subcommand`
  possibleSubcommand(arg) {
    if (arg === null) {
      return null;
    }
    if (this.cmd.inferSubcommands) {
      const matches = [];
      for (const sc of this.cmd.subcommands) {
        if (sc.name.startsWith(arg)) {
          matches.push(sc.name);
        }
      }
      if (matches.length === 1) {
        return matches[0];
      }
    }
    const sc = this.cmd.findSubcommand(arg);
    if (sc !== null) {
      return sc.name;
    }
    return null;
  }

  // `Parser::parse_help_subcommand`
  parseHelpSubcommand(cmds) {
    let cmd = this.cmd;
    for (const cmdArg of cmds) {
      const name = cmdArg.str;
      const sc = name !== null ? cmd.findSubcommand(name) : null;
      if (sc === null) {
        throw unrecognizedSubcommandError(cmd, lossyString(cmdArg.bytes),
          createUsageWithTitle(cmd, []));
      }
      cmd = cmd.buildSubcommand(sc.name);
    }
    return helpError(cmd, true);
  }

  // `Parser::parse_long_arg`
  parseLongArg(long, matcher) {
    if (long.flag === null) {
      return { result: { state: 'NoMatchingArg', arg: lossyString(long.flagBytes) } };
    }

    const arg = this.cmd.findLong(long.flag);

    if (arg !== null) {
      if (arg.takesValue()) {
        const result = this.parseOptValue('Long', long.value, arg, matcher,
          long.value !== null);
        return result;
      }
      if (long.value !== null) {
        const used = matcher.argIds()
          .filter((id) => matcher.checkExplicitPresent(id))
          .filter((id) => {
            const a = this.cmd.find(id);
            return a !== null && !a.hide;
          });
        used.push(arg.id);
        return {
          state: 'UnneededAttachedValue',
          rest: lossyString(long.value),
          used,
          arg: arg.toString(),
        };
      }
      return this.react('Long', 'CommandLine', arg, [], matcher);
    }
    return { state: 'NoMatchingArg', arg: long.flag };
  }

  // `Parser::parse_short_arg`
  parseShortArg(shortArg, matcher) {
    for (;;) {
      const c = shortArg.nextFlag();
      if (c === null) {
        return { state: 'NoArg' };
      }
      if (typeof c !== 'string') {
        return { state: 'NoMatchingArg', arg: `-${lossyString(c.invalid)}` };
      }

      const arg = this.cmd.findShort(c);
      if (arg === null) {
        return { state: 'NoMatchingArg', arg: `-${c}` };
      }

      if (!arg.takesValue()) {
        const result = this.react('Short', 'CommandLine', arg, [], matcher);
        if (result.state === VALUES_DONE) {
          continue;
        }
        return result;
      }

      // Check for a trailing concatenated value.
      const valBytes = shortArg.clone().nextValueOs();
      const hasVal = valBytes !== null && valBytes.length > 0;
      const hasEq = hasVal && valBytes[0] === 0x3d;
      const value = hasEq ? valBytes.subarray(1) : valBytes;

      return this.parseOptValue('Short', hasVal ? value : null, arg, matcher, hasEq);
    }
  }

  // `Parser::parse_opt_value`
  parseOptValue(ident, attachedValue, arg, matcher, hasEq) {
    if (attachedValue !== null) {
      this.react(ident, 'CommandLine', arg, [attachedValue], matcher);
      return { state: VALUES_DONE };
    }
    const err = this.resolvePending(matcher);
    if (err !== null) {
      throw err;
    }
    matcher.pendingValuesMut(arg.id, ident);
    return { state: 'Opt', id: arg.id };
  }

  // `Parser::resolve_pending`: returns the error, if any, without throwing.
  resolvePending(matcher) {
    const pending = matcher.takePending();
    if (pending === null) {
      return null;
    }
    const arg = this.cmd.find(pending.id);
    const result = this.react(pending.ident, 'CommandLine', arg, pending.rawVals, matcher, true);
    return result instanceof ClapError ? result : null;
  }

  // `Parser::react`. `resolve` selects the return style of `resolve_pending`
  // (return the error) over the usual one (throw it).
  react(ident, source, arg, rawVals, matcher, resolve = false) {
    const pendingErr = this.resolvePending(matcher);
    if (pendingErr !== null) {
      if (resolve) {
        return pendingErr;
      }
      throw pendingErr;
    }

    if (source === 'CommandLine') {
      const verifyErr = this.verifyNumArgs(arg, rawVals);
      if (verifyErr !== null) {
        if (resolve) {
          return verifyErr;
        }
        throw verifyErr;
      }
    }

    switch (arg.action) {
      case 'Set':
      case 'Append': {
        if (matcher.remove(arg.id)) {
          const conflict = new ClapError('ArgumentConflict', new Map([
            ['InvalidArg', arg.toString()],
            ['PriorArg', arg.toString()],
          ]), null, getHelpFlag(this.cmd));
          if (resolve) {
            return conflict;
          }
          throw conflict;
        }
        matcher.startCustomArg(arg, source);
        for (const rawVal of rawVals) {
          const rawArg = rawVal instanceof RawArg ? rawVal : new RawArg(rawVal);
          const value = this.parseValue(arg, rawArg);
          if (value.error !== undefined) {
            if (resolve) {
              return value.error;
            }
            throw value.error;
          }
          matcher.addValTo(arg.id, value.value);
        }
        return { state: VALUES_DONE };
      }
      case 'Help': {
        throw helpError(this.cmd, ident === 'Long' || ident === 'Index' ||
          ident === null);
      }
      case 'Version': {
        throw versionError(this.cmd, ident === 'Long' || ident === 'Index' ||
          ident === null);
      }
      default:
        return { state: VALUES_DONE };
    }
  }

  // `Parser::verify_num_args`
  verifyNumArgs(arg, rawVals) {
    const actual = rawVals.length;
    const expected = arg.numArgs;

    if (0 < expected.min && actual === 0) {
      return invalidValueError(this.cmd, '', arg.possibleValues
        .filter((pv) => !pv.hide)
        .map((pv) => pv.name), arg.toString());
    }
    if (expected.max < actual) {
      return tooManyValuesError(this.cmd, lossyString(rawVals[actual - 1]),
        arg.toString(), createUsageWithTitle(this.cmd, []));
    }
    return null;
  }

  // `Parser::push_arg_values` (the value parsers vivid uses)
  parseValue(arg, rawArg) {
    if (rawArg.str === null) {
      return { error: invalidUtf8Error(this.cmd, createUsageWithTitle(this.cmd, [])) };
    }
    if (arg.possibleValues.length > 0) {
      if (arg.possibleValues.some((pv) => pv.name === rawArg.str)) {
        return { value: rawArg.str };
      }
      return {
        error: invalidValueError(this.cmd, rawArg.str,
          arg.possibleValues.filter((pv) => !pv.hide).map((pv) => pv.name),
          arg.toString()),
      };
    }
    return { value: rawArg.str };
  }

  // `Parser::add_defaults`
  addDefaults(matcher) {
    for (const arg of this.cmd.args) {
      if (arg.defaultValues.length === 0) {
        continue;
      }
      if (matcher.contains(arg.id)) {
        continue;
      }
      this.react(null, 'DefaultValue', arg,
        arg.defaultValues.map((dv) => Buffer.from(dv, 'utf8')), matcher);
    }
  }

  // `Validator::validate`
  validate(matcher) {
    const hasSubcmd = matcher.subcommand !== null;
    if (!hasSubcmd && this.cmd.subcommandRequired) {
      throw missingSubcommandError(this.cmd, this.cmd.getBinNameFallback(),
        this.cmd.allSubcommandNames(), createUsageWithTitle(this.cmd, []));
    }
  }

  // `Parser::did_you_mean_error`
  didYouMeanError(arg, matcher, remainingArgs, trailingValues) {
    const longs = this.cmd.longs();
    const didYouMeanResult = didYouMeanFlag(arg, remainingArgs, longs, this.cmd.subcommands);

    const used = matcher.argIds()
      .filter((id) => matcher.checkExplicitPresent(id))
      .filter((id) => {
        const a = this.cmd.find(id);
        return a !== null && !a.hide;
      });

    const suggestedTrailingArg = didYouMeanResult === null &&
      !trailingValues && this.cmd.hasPositionals();

    const suggestion = didYouMeanResult === null
      ? null
      : { flag: `--${didYouMeanResult.flag}`, sub: didYouMeanResult.sub };

    return unknownArgumentError(this.cmd, `--${arg}`, suggestion, suggestedTrailingArg,
      createUsageWithTitle(this.cmd, used));
  }
}

// `ClapError::unnecessary_double_dash`
function unnecessaryDoubleDashError(cmd, arg, usage) {
  const context = new Map();
  context.set('InvalidArg', arg);
  if (usage !== null) {
    context.set('Usage', usage);
  }
  context.set('Suggested', [
    `subcommand '${arg}' exists; to use it, remove the '--' before it`,
  ]);
  return new ClapError('UnknownArgument', context, null, getHelpFlag(cmd));
}

// `Parser::help_err`
function helpError(cmd, useLong) {
  const styled = writeHelp(cmd, useLong && cmd.longHelpExists);
  return new ClapError('DisplayHelp', new Map(), styled, getHelpFlag(cmd));
}

// `Parser::version_err`
function versionError(cmd, useLong) {
  const styled = renderVersion(cmd, useLong);
  return new ClapError('DisplayVersion', new Map(), styled, getHelpFlag(cmd));
}

// `Command::_render_version`
export function renderVersion(cmd, useLong) {
  const ver = useLong
    ? (cmd.longVersion ?? cmd.version ?? '')
    : (cmd.version ?? cmd.longVersion ?? '');
  const displayName = cmd.getDisplayNameFallback();
  return `${displayName} ${ver}\n`;
}

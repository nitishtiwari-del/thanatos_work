// Port of clap's parser, trimmed to the features vivid's interface uses: one option with an
// enumerated value, one option with a free value, flags for help and version, subcommands with
// prefix inference, a single optional positional per subcommand and clap's own `help` subcommand.

import { toStringLossy, toStringStrict } from '../os.js';
import { ArgCursor } from './args.js';
import {
  ACTION,
  allSubcommandNames,
  argToString,
  buildCommand,
  findArgByLong,
  findArgByShort,
  findPositional,
  findSubcommand,
  positionals,
  takesValue,
} from './definition.js';
import {
  argumentConflict,
  displayHelp,
  displayVersion,
  invalidSubcommand,
  invalidUtf8,
  invalidValue,
  missingSubcommand,
  tooManyValues,
  unknownArgument,
  unnecessaryDoubleDash,
  unrecognizedSubcommand,
} from './error.js';
import { didYouMean } from './similarity.js';
import { createUsageWithTitle } from './usage.js';

const COMMAND_LINE = 'command-line';
const DEFAULT_VALUE = 'default-value';

class Matcher {
  constructor() {
    this.entries = new Map();
    this.pending = null;
  }

  start(id, source) {
    const existing = this.entries.get(id);
    if (existing === undefined) {
      this.entries.set(id, { values: [], source });
    } else {
      existing.source = source;
    }
  }

  addValue(id, value) {
    this.entries.get(id).values.push(value);
  }

  contains(id) {
    return this.entries.has(id);
  }

  remove(id) {
    return this.entries.delete(id);
  }

  // The arguments that came from the command line, in the order they were seen.
  presentIds() {
    const ids = [];
    for (const [id, entry] of this.entries) {
      if (entry.source === COMMAND_LINE) {
        ids.push(id);
      }
    }
    return ids;
  }

  getOne(id) {
    const entry = this.entries.get(id);
    if (entry === undefined || entry.values.length === 0) {
      return null;
    }
    return entry.values[entry.values.length - 1];
  }
}

class Parser {
  constructor(cmd) {
    this.cmd = cmd;
    this.matcher = new Matcher();
    this.subcommandName = null;
    this.subcommandMatches = null;
  }

  usage(used = []) {
    return createUsageWithTitle(this.cmd, used);
  }

  getMatchesWith(cursor) {
    this.parse(cursor);
    this.resolvePending();
    this.addDefaults();
    this.validate();
    return {
      args: this.matcher,
      subcommand: this.subcommandName === null ? null : { name: this.subcommandName, args: this.subcommandMatches },
    };
  }

  parse(cursor) {
    let parseState = null;
    let positionalIndex = 1;
    let validArgFound = false;
    let trailingValues = false;
    let subcommand = null;

    for (let arg = cursor.next(); arg !== null; arg = cursor.next()) {
      if (!trailingValues) {
        if (parseState === null) {
          const name = this.possibleSubcommand(arg, validArgFound);
          if (name !== null) {
            if (name === 'help' && !this.cmd.disableHelpSubcommand) {
              this.parseHelpSubcommand(cursor.remaining());
            }
            subcommand = name;
            break;
          }
        }

        if (arg.isEscape()) {
          trailingValues = true;
          continue;
        }

        const long = arg.toLong();
        if (long !== null) {
          const result = this.parseLongArg(long);
          if (result.found) {
            validArgFound = true;
          }
          if (result.kind === 'values-done') {
            parseState = null;
            continue;
          }
          if (result.kind === 'opt') {
            parseState = result.id;
            continue;
          }
          if (result.kind === 'unneeded-attached-value') {
            this.resolvePending();
            throw tooManyValues(this.cmd, result.rest, result.arg, this.usage(result.used));
          }
          this.resolvePending();
          throw this.didYouMeanError(result.arg, cursor.remaining(), trailingValues);
        }

        const short = arg.toShort();
        if (short !== null) {
          const result = this.parseShortArg(short);
          if (result.found) {
            validArgFound = true;
          }
          if (result.kind === 'values-done') {
            parseState = null;
            continue;
          }
          if (result.kind === 'opt') {
            parseState = result.id;
            continue;
          }
          if (result.kind === 'no-matching-arg') {
            this.resolvePending();
            const suggestedTrailingArg = !trailingValues && positionals(this.cmd).length > 0;
            throw unknownArgument(this.cmd, result.arg, null, suggestedTrailingArg, this.usage());
          }
          // A lone '-': fall through to the positional arguments.
        }

        if (parseState !== null) {
          const option = this.findArg(parseState);
          const values = this.pendingValues(parseState, null);
          values.push(arg.bytes);
          parseState = values.length < option.maxValues ? parseState : null;
          continue;
        }
      }

      const positional = findPositional(this.cmd, positionalIndex);
      if (positional === null) {
        this.resolvePending();
        throw this.matchArgError(arg, validArgFound, trailingValues);
      }

      // No positional of vivid takes more than one value, so a pending one always resolves here.
      this.resolvePending();
      this.pendingValues(positional.id, 'index').push(arg.bytes);
      positionalIndex += 1;
      parseState = null;
      validArgFound = true;
    }

    if (subcommand !== null) {
      this.parseSubcommand(subcommand, cursor);
    }
  }

  findArg(id) {
    return this.cmd.args.find((arg) => arg.id === id) ?? null;
  }

  pendingValues(id, ident) {
    if (this.matcher.pending !== null && this.matcher.pending.id !== id) {
      this.resolvePending();
    }
    if (this.matcher.pending === null) {
      this.matcher.pending = { id, ident, rawValues: [] };
    }
    return this.matcher.pending.rawValues;
  }

  resolvePending() {
    const pending = this.matcher.pending;
    if (pending === null) {
      return;
    }
    this.matcher.pending = null;
    this.react(pending.ident, COMMAND_LINE, this.findArg(pending.id), pending.rawValues);
  }

  // `Parser::possible_subcommand`.
  possibleSubcommand(arg, validArgFound) {
    const name = arg.value();
    if (name === null) {
      return null;
    }
    if (this.cmd.inferSubcommands) {
      const inferred = this.cmd.subcommands.filter((subcommand) => subcommand.name.startsWith(name));
      if (inferred.length === 1) {
        return inferred[0].name;
      }
    }
    const exact = findSubcommand(this.cmd, name);
    return exact === null ? null : exact.name;
  }

  // `Parser::parse_help_subcommand`, which always ends in an error.
  parseHelpSubcommand(remaining) {
    let cmd = this.cmd;
    for (const arg of remaining) {
      const name = arg.value();
      const found = name === null ? null : findSubcommand(cmd, name);
      if (found === null) {
        throw unrecognizedSubcommand(cmd, arg.display(), createUsageWithTitle(cmd));
      }
      cmd = found;
    }
    throw displayHelp(cmd);
  }

  parseSubcommand(name, cursor) {
    const subcommand = findSubcommand(this.cmd, name);
    const parser = new Parser(subcommand);
    const matches = parser.getMatchesWith(cursor);
    this.subcommandName = subcommand.name;
    this.subcommandMatches = matches.args;
  }

  // `Parser::parse_long_arg`.
  parseLongArg(long) {
    if (long.name === null) {
      return { kind: 'no-matching-arg', arg: toStringLossy(long.flag), found: false };
    }
    const arg = findArgByLong(this.cmd, long.name);
    if (arg === null) {
      return { kind: 'no-matching-arg', arg: long.name, found: false };
    }
    if (takesValue(arg)) {
      return { ...this.parseOptValue('long', long.value, arg), found: true };
    }
    if (long.value !== null) {
      const used = [...this.matcher.presentIds(), arg.id];
      return {
        kind: 'unneeded-attached-value',
        rest: toStringLossy(long.value),
        used,
        arg: argToString(arg),
        found: true,
      };
    }
    return { ...this.react('long', COMMAND_LINE, arg, []), found: true };
  }

  // `Parser::parse_short_arg`.
  parseShortArg(short) {
    let result = { kind: 'no-arg' };
    for (let flag = short.nextFlag(); flag !== null; flag = short.nextFlag()) {
      if (flag.character === null) {
        return { kind: 'no-matching-arg', arg: `-${toStringLossy(flag.invalid)}`, found: false };
      }
      const arg = findArgByShort(this.cmd, flag.character);
      if (arg === null) {
        return { kind: 'no-matching-arg', arg: `-${flag.character}`, found: false };
      }
      if (!takesValue(arg)) {
        result = { ...this.react('short', COMMAND_LINE, arg, []), found: true };
        continue;
      }

      let value = short.peekValue();
      if (value !== null && value.length === 0) {
        value = null;
      }
      if (value !== null && value[0] === 0x3d) {
        value = value.subarray(1);
      }
      return { ...this.parseOptValue('short', value, arg), found: true };
    }
    return result;
  }

  // `Parser::parse_opt_value`.
  parseOptValue(ident, attachedValue, arg) {
    if (attachedValue !== null) {
      return this.react(ident, COMMAND_LINE, arg, [attachedValue]);
    }
    this.resolvePending();
    this.pendingValues(arg.id, ident);
    return { kind: 'opt', id: arg.id };
  }

  // `Parser::react`.
  react(ident, source, arg, rawValues) {
    this.resolvePending();

    if (source === COMMAND_LINE) {
      this.verifyNumArgs(arg, rawValues);
    }

    if (arg.action === ACTION.help) {
      throw displayHelp(this.cmd);
    }
    if (arg.action === ACTION.version) {
      throw displayVersion(this.cmd);
    }

    if (this.matcher.remove(arg.id)) {
      throw argumentConflict(this.cmd, argToString(arg), this.usage());
    }
    this.matcher.start(arg.id, source);
    for (const rawValue of rawValues) {
      this.matcher.addValue(arg.id, this.parseValue(arg, rawValue));
    }
    return { kind: 'values-done' };
  }

  // `Parser::verify_num_args`.
  verifyNumArgs(arg, rawValues) {
    if (arg.minValues > 0 && rawValues.length === 0) {
      const possible = arg.possibleValues ?? [];
      throw invalidValue(this.cmd, '', possible, argToString(arg));
    }
  }

  // `ValueParser::string` and `PossibleValuesParser`.
  parseValue(arg, rawValue) {
    const text = Buffer.isBuffer(rawValue) ? toStringStrict(rawValue) : rawValue;
    if (text === null) {
      throw invalidUtf8(this.cmd, this.usage());
    }
    if (arg.possibleValues !== null && !arg.possibleValues.includes(text)) {
      throw invalidValue(this.cmd, text, arg.possibleValues, argToString(arg));
    }
    return text;
  }

  // `Parser::add_defaults`.
  addDefaults() {
    for (const arg of this.cmd.args) {
      if (arg.defaultValue !== null && !this.matcher.contains(arg.id)) {
        this.react(null, DEFAULT_VALUE, arg, [arg.defaultValue]);
      }
    }
  }

  // `Validator::validate`.
  validate() {
    if (this.subcommandName === null && this.cmd.subcommandRequired) {
      throw missingSubcommand(
        this.cmd,
        this.cmd.binName ?? this.cmd.name,
        allSubcommandNames(this.cmd),
        this.usage(),
      );
    }
  }

  // `Parser::did_you_mean_error`, for an unknown long argument.
  didYouMeanError(name, remaining, trailingValues) {
    const longs = this.cmd.args.filter((arg) => arg.long !== null).map((arg) => arg.long);
    let suggestion = null;
    const candidate = didYouMean(name, longs).pop();
    if (candidate !== undefined) {
      suggestion = [candidate, null];
    } else {
      let best = null;
      for (const subcommand of this.cmd.subcommands) {
        const subcommandLongs = subcommand.args.filter((arg) => arg.long !== null).map((arg) => arg.long);
        const subcommandCandidate = didYouMean(name, subcommandLongs).pop();
        if (subcommandCandidate === undefined) {
          continue;
        }
        const score = remaining.findIndex((item) => item.value() === subcommand.name);
        if (score < 0) {
          continue;
        }
        if (best === null || score < best.score) {
          best = { score, suggestion: [subcommandCandidate, subcommand.name] };
        }
      }
      if (best !== null) {
        suggestion = best.suggestion;
      }
    }

    if (suggestion !== null && suggestion[1] === null) {
      const arg = findArgByLong(this.cmd, suggestion[0]);
      if (arg !== null) {
        this.matcher.start(arg.id, COMMAND_LINE);
      }
    }
    const used = this.matcher.presentIds();
    const suggestedTrailingArg = suggestion === null && !trailingValues && positionals(this.cmd).length > 0;
    const named = suggestion === null ? null : [`--${suggestion[0]}`, suggestion[1]];
    return unknownArgument(this.cmd, `--${name}`, named, suggestedTrailingArg, this.usage(used));
  }

  // `Parser::match_arg_error`.
  matchArgError(arg, validArgFound, trailingValues) {
    if (trailingValues && this.possibleSubcommand(arg, validArgFound) !== null) {
      return unnecessaryDoubleDash(this.cmd, arg.display(), this.usage());
    }

    const suggestedTrailingArg =
      !trailingValues && positionals(this.cmd).length > 0 && (arg.isLong() || arg.isShort());

    if (this.cmd.subcommands.length > 0) {
      const candidates = didYouMean(arg.display(), allSubcommandNames(this.cmd));
      if (candidates.length !== 0) {
        return invalidSubcommand(
          this.cmd,
          arg.display(),
          candidates,
          this.cmd.binName ?? this.cmd.name,
          suggestedTrailingArg,
          this.usage(),
        );
      }
      if (positionals(this.cmd).length === 0 || this.cmd.inferSubcommands) {
        return unrecognizedSubcommand(this.cmd, arg.display(), this.usage());
      }
    }

    return unknownArgument(this.cmd, arg.display(), null, suggestedTrailingArg, this.usage());
  }
}

// `Command::get_matches_from`.
export function getMatches(rawArguments) {
  const cmd = buildCommand();
  const parser = new Parser(cmd);
  return parser.getMatchesWith(new ArgCursor(rawArguments));
}

// The argument parser of clap 4.6.6 (`src/parser/parser.rs` and
// `src/parser/validator.rs`), for the features vivid's command uses.

import { ArgAction, argToString, findSubcommand, getPositionals, takesValue } from './command.js';
import { ClapErrors } from './error.js';
import { renderHelp, renderVersion } from './help.js';
import { didYouMean, didYouMeanFlag } from './suggestions.js';
import { usageWithTitle } from './usage.js';
import { toStr, toStringLossy } from '../utf8.js';

const EQUALS = 0x3d;

/** The values the parser collected for one command. */
export class Matches {
  constructor() {
    this.args = new Map();
    this.subcommand = null;
  }

  getOne(id) {
    const values = this.args.get(id);
    return values === undefined || values.length === 0 ? null : values[values.length - 1];
  }
}

class Matcher {
  constructor() {
    this.matches = new Matches();
    this.pending = null;
  }

  ids() {
    return [...this.matches.args.keys()];
  }

  contains(id) {
    return this.matches.args.has(id);
  }

  remove(id) {
    return this.matches.args.delete(id);
  }

  startArg(id) {
    if (!this.matches.args.has(id)) this.matches.args.set(id, []);
  }

  push(id, value) {
    this.startArg(id);
    this.matches.args.get(id).push(value);
  }
}

function minValuesOf(arg) {
  if (arg.action === ArgAction.Help || arg.action === ArgAction.Version) return 0;
  return arg.minValues ?? 1;
}

export class Parser {
  constructor(cmd, columns) {
    this.cmd = cmd;
    this.columns = columns;
  }

  /** Parses the arguments of this command, returning its matches. */
  getMatches(args, start) {
    const matcher = new Matcher();
    this.parse(matcher, args, start);
    this.resolvePending(matcher);
    this.addDefaults(matcher);
    this.validate(matcher);
    return matcher.matches;
  }

  parse(matcher, args, start) {
    let subcommandName = null;
    let parseState = { kind: 'ValuesDone' };
    let posCounter = 1;
    let trailingValues = false;
    let index = start;

    while (index < args.length) {
      const argOs = args[index];
      index += 1;

      if (!trailingValues) {
        if (parseState.kind === 'ValuesDone') {
          const name = this.possibleSubcommand(argOs.toValue());
          if (name !== null) {
            if (name === 'help' && !this.cmd.disableHelpSubcommand) {
              this.parseHelpSubcommand(args.slice(index));
            }
            subcommandName = name;
            break;
          }
        }

        if (argOs.isEscape()) {
          trailingValues = true;
          continue;
        }

        let result = null;
        if (argOs.isLong()) result = this.parseLongArg(matcher, argOs);
        else if (argOs.isShort()) result = this.parseShortArg(matcher, argOs);

        if (result !== null && result.kind !== 'NoArg') {
          if (result.kind === 'Opt') {
            parseState = { kind: 'Opt', id: result.id };
            continue;
          }
          if (result.kind === 'ValuesDone') {
            parseState = { kind: 'ValuesDone' };
            continue;
          }
          this.resolvePending(matcher);
          throw this.argResultError(result, argOs, matcher, args.slice(index), trailingValues);
        }

        if (parseState.kind === 'Opt') {
          matcher.pending.values.push(argOs.bytes);
          parseState = { kind: 'ValuesDone' };
          continue;
        }
      }

      const positional = getPositionals(this.cmd).find((arg) => arg.index === posCounter);
      if (positional === undefined) {
        this.resolvePending(matcher);
        throw this.matchArgError(argOs, trailingValues);
      }

      const multiple = positional.action === ArgAction.Append;
      if (matcher.pending === null || matcher.pending.id !== positional.id || !multiple) {
        this.resolvePending(matcher);
        matcher.pending = { id: positional.id, arg: positional, values: [] };
      }
      matcher.pending.values.push(argOs.bytes);
      if (multiple) {
        parseState = { kind: 'Pos', id: positional.id };
      } else {
        posCounter += 1;
        parseState = { kind: 'ValuesDone' };
      }
    }

    if (subcommandName !== null) {
      const sub = findSubcommand(this.cmd, subcommandName);
      matcher.matches.subcommand = {
        name: sub.name,
        matches: new Parser(sub, this.columns).getMatches(args, index),
      };
    }
  }

  /** The subcommand an argument names, also by a unique prefix of its name. */
  possibleSubcommand(value) {
    if (value === null) return null;

    if (this.cmd.inferSubcommands) {
      const matching = this.cmd.subcommands.filter((sub) => sub.name.startsWith(value));
      if (matching.length === 1) return matching[0].name;
    }
    const exact = findSubcommand(this.cmd, value);
    return exact === null ? null : exact.name;
  }

  /** The `help` subcommand: always shows a help page or fails. */
  parseHelpSubcommand(remaining) {
    let sc = this.cmd;
    for (const arg of remaining) {
      const name = arg.toValue();
      const found = name === null ? null : findSubcommand(sc, name);
      if (found === null) {
        throw ClapErrors.unrecognizedSubcommand(sc, arg.display, usageWithTitle(sc));
      }
      sc = found;
    }
    throw ClapErrors.displayHelp(sc, renderHelp(sc, this.columns));
  }

  parseLongArg(matcher, argOs) {
    const { flag, flagDisplay, value } = argOs.toLong();
    if (flag === null) return { kind: 'NoMatchingArg', arg: `--${flagDisplay}` };

    const arg = this.cmd.args.find((candidate) => candidate.long === flag);
    if (arg === undefined) return { kind: 'NoMatchingArg', arg: `--${flag}` };

    if (takesValue(arg)) return this.parseOptValue(matcher, arg, value);

    if (value !== null) {
      const used = matcher.ids().filter((id) => id !== arg.id);
      used.push(arg.id);
      return {
        kind: 'UnneededAttachedValue',
        rest: toStringLossy(value),
        used: used.map((id) => this.cmd.args.find((candidate) => candidate.id === id)),
        arg: argToString(arg),
      };
    }

    this.react(matcher, arg, []);
    return { kind: 'ValuesDone' };
  }

  parseShortArg(matcher, argOs) {
    const shortFlags = argOs.toShort();
    let result = { kind: 'NoArg' };

    for (;;) {
      const next = shortFlags.nextFlag();
      if (next === null) break;
      if (next.invalid !== undefined) {
        return { kind: 'NoMatchingArg', arg: `-${toStringLossy(next.invalid)}` };
      }

      const arg = this.cmd.args.find((candidate) => candidate.short === next.flag);
      if (arg === undefined) return { kind: 'NoMatchingArg', arg: `-${next.flag}` };

      if (!takesValue(arg)) {
        this.react(matcher, arg, []);
        result = { kind: 'ValuesDone' };
        continue;
      }

      let value = shortFlags.clone().nextValue();
      if (value !== null && value[0] === EQUALS) value = value.subarray(1);
      return this.parseOptValue(matcher, arg, value);
    }
    return result;
  }

  parseOptValue(matcher, arg, value) {
    if (value !== null) {
      this.react(matcher, arg, [value]);
      return { kind: 'ValuesDone' };
    }
    this.resolvePending(matcher);
    matcher.pending = { id: arg.id, arg, values: [] };
    return { kind: 'Opt', id: arg.id };
  }

  resolvePending(matcher) {
    const pending = matcher.pending;
    if (pending === null) return;
    matcher.pending = null;
    this.react(matcher, pending.arg, pending.values);
  }

  /** `Parser::react()`: records values, or acts on help and version. */
  react(matcher, arg, rawValues) {
    this.resolvePending(matcher);
    this.verifyNumArgs(arg, rawValues);

    if (arg.action === ArgAction.Help) {
      throw ClapErrors.displayHelp(this.cmd, renderHelp(this.cmd, this.columns));
    }
    if (arg.action === ArgAction.Version) {
      throw ClapErrors.displayVersion(this.cmd, renderVersion(this.cmd));
    }

    if (arg.action === ArgAction.Set && matcher.remove(arg.id)) {
      throw ClapErrors.argumentConflict(
        this.cmd,
        argToString(arg),
        argToString(arg),
        usageWithTitle(this.cmd)
      );
    }

    matcher.startArg(arg.id);
    for (const rawValue of rawValues) matcher.push(arg.id, this.parseValue(arg, rawValue));
  }

  verifyNumArgs(arg, rawValues) {
    if (minValuesOf(arg) > 0 && rawValues.length === 0) {
      throw ClapErrors.invalidValue(this.cmd, '', arg.possibleValues ?? [], argToString(arg));
    }
  }

  parseValue(arg, rawValue) {
    const value = toStr(rawValue);
    if (value === null) throw ClapErrors.invalidUtf8(this.cmd, usageWithTitle(this.cmd));

    if (arg.possibleValues !== undefined && !arg.possibleValues.includes(value)) {
      throw ClapErrors.invalidValue(this.cmd, value, arg.possibleValues, argToString(arg));
    }
    return value;
  }

  addDefaults(matcher) {
    for (const arg of this.cmd.args) {
      if (arg.defaultValue === undefined || matcher.contains(arg.id)) continue;
      matcher.push(arg.id, arg.defaultValue);
    }
  }

  validate(matcher) {
    if (matcher.matches.subcommand === null && this.cmd.subcommandRequired) {
      throw ClapErrors.missingSubcommand(
        this.cmd,
        this.cmd.binName,
        this.cmd.subcommands.map((sub) => sub.name),
        usageWithTitle(this.cmd)
      );
    }
  }

  argResultError(result, argOs, matcher, remaining, trailingValues) {
    if (result.kind === 'UnneededAttachedValue') {
      return ClapErrors.tooManyValues(
        this.cmd,
        result.rest,
        result.arg,
        usageWithTitle(this.cmd, result.used)
      );
    }
    if (argOs.isLong()) {
      return this.didYouMeanError(result.arg, matcher, remaining, trailingValues);
    }
    return ClapErrors.unknownArgument(
      this.cmd,
      result.arg,
      null,
      this.trailingArgSuggestion(result.arg, trailingValues, true),
      usageWithTitle(this.cmd)
    );
  }

  /** The tip that suggests passing a flag-like argument after `--`. */
  trailingArgSuggestion(display, trailingValues, looksLikeFlag) {
    if (trailingValues || !looksLikeFlag || getPositionals(this.cmd).length === 0) return [];
    return [`to pass '${display}' as a value, use '-- ${display}'`];
  }

  matchArgError(argOs, trailingValues) {
    const display = argOs.display;
    if (trailingValues && this.possibleSubcommand(argOs.toValue()) !== null) {
      return ClapErrors.unknownArgument(
        this.cmd,
        display,
        null,
        [`subcommand '${display}' exists; to use it, remove the '--' before it`],
        usageWithTitle(this.cmd)
      );
    }

    const looksLikeFlag = argOs.isLong() || argOs.isShort();

    if (this.cmd.subcommands.length > 0) {
      const candidates = didYouMean(
        display,
        this.cmd.subcommands.map((sub) => sub.name)
      );
      if (candidates.length > 0) {
        const suggestions =
          this.trailingArgSuggestion(display, trailingValues, looksLikeFlag).length === 0
            ? []
            : [`to pass '${display}' as a value, use '${this.cmd.binName} -- ${display}'`];
        return ClapErrors.invalidSubcommand(
          this.cmd,
          display,
          candidates,
          suggestions,
          usageWithTitle(this.cmd)
        );
      }

      if (getPositionals(this.cmd).length === 0 || this.cmd.inferSubcommands) {
        return ClapErrors.unrecognizedSubcommand(this.cmd, display, usageWithTitle(this.cmd));
      }
    }

    return ClapErrors.unknownArgument(
      this.cmd,
      display,
      null,
      this.trailingArgSuggestion(display, trailingValues, looksLikeFlag),
      usageWithTitle(this.cmd)
    );
  }

  /** The error for an unknown long flag, with a suggestion if one is similar. */
  didYouMeanError(arg, matcher, remaining, trailingValues) {
    const flag = arg.slice(2);
    const longs = this.cmd.args
      .filter((candidate) => candidate.long !== undefined)
      .map((candidate) => candidate.long);
    const guess = didYouMeanFlag(
      flag,
      remaining.map((raw) => raw.display),
      longs,
      this.cmd.subcommands
    );

    if (guess !== null && guess.subcommand === null) {
      const suggested = this.cmd.args.find((candidate) => candidate.long === guess.flag);
      if (suggested !== undefined) matcher.startArg(suggested.id);
    }

    const used = matcher
      .ids()
      .map((id) => this.cmd.args.find((candidate) => candidate.id === id))
      .filter((candidate) => candidate !== undefined);

    const suggestions = guess === null ? this.trailingArgSuggestion(arg, trailingValues, true) : [];
    let suggestedArg = null;
    if (guess !== null && guess.subcommand !== null) {
      suggestions.push(`'${guess.subcommand} --${guess.flag}' exists`);
    } else if (guess !== null) {
      suggestedArg = `--${guess.flag}`;
    }

    return ClapErrors.unknownArgument(
      this.cmd,
      arg,
      suggestedArg,
      suggestions,
      usageWithTitle(this.cmd, used)
    );
  }
}

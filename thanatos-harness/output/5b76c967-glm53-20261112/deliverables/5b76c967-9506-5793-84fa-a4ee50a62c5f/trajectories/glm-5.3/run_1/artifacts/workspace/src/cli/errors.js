// Port of clap's error types and the rich error formatter
// (error/mod.rs, error/format.rs), with colors disabled.

import { didYouMean } from './suggestions.js';

const TAB = '  ';

const KIND_STR = {
  InvalidValue: "one of the values isn't valid for an argument",
  UnknownArgument: 'unexpected argument found',
  InvalidSubcommand: 'unrecognized subcommand',
  NoEquals: 'equal is needed when assigning values to one of the arguments',
  ValueValidation: 'invalid value for one of the arguments',
  TooManyValues: 'unexpected value for an argument found',
  TooFewValues: 'more values required for an argument',
  WrongNumberOfValues: 'too many or too few values for an argument',
  ArgumentConflict: 'an argument cannot be used with one or more of the other specified arguments',
  MissingRequiredArgument: 'one or more required arguments were not provided',
  MissingSubcommand: 'a subcommand is required but one was not provided',
  InvalidUtf8: 'invalid UTF-8 was detected in one or more arguments',
};

// A clap error: `kind`, an insertion-ordered `context` map, an optional
// pre-rendered `message` (help/version) and the `helpFlag` for the trailing
// "For more information" line.
export class ClapError {
  constructor(kind, context, message, helpFlag) {
    this.name = 'ClapError';
    this.kind = kind;
    this.context = context; // Map<ContextKind, value>
    this.messageStyled = message;
    this.helpFlag = helpFlag;
  }

  get(kind) {
    return this.context.get(kind) ?? null;
  }

  isHelpOrVersion() {
    return this.kind === 'DisplayHelp' ||
      this.kind === 'DisplayVersion' ||
      this.kind === 'DisplayHelpOnMissingArgumentOrSubcommand';
  }

  // `Error::use_stderr`
  useStderr() {
    return !this.isHelpOrVersion();
  }

  // `Error::exit`'s status
  exitCode() {
    return this.useStderr() ? 2 : 0;
  }

  // `RichFormatter::format_error`
  render() {
    if (this.isHelpOrVersion()) {
      return this.messageStyled;
    }

    let styled = 'error: ';

    const dynamic = this.writeDynamicContext();
    if (dynamic === null) {
      styled += this.kindAsStr() ?? this.messageStyled ?? 'unknown cause';
    } else {
      styled += dynamic;
    }

    let suggested = false;
    const suggestedSubcommand = this.get('SuggestedSubcommand');
    if (suggestedSubcommand !== null) {
      styled += '\n';
      if (!suggested) {
        styled += '\n';
        suggested = true;
      }
      styled += didYouMeanSection('subcommand', suggestedSubcommand);
    }
    const suggestedArg = this.get('SuggestedArg');
    if (suggestedArg !== null) {
      styled += '\n';
      if (!suggested) {
        styled += '\n';
        suggested = true;
      }
      styled += didYouMeanSection('argument', suggestedArg);
    }
    const suggestedValue = this.get('SuggestedValue');
    if (suggestedValue !== null) {
      styled += '\n';
      if (!suggested) {
        styled += '\n';
        suggested = true;
      }
      styled += didYouMeanSection('value', suggestedValue);
    }
    const suggestions = this.get('Suggested');
    if (suggestions !== null) {
      if (!suggested) {
        styled += '\n';
      }
      for (const suggestion of suggestions) {
        styled += `\n${TAB}tip: ${suggestion}`;
      }
    }

    const usage = this.get('Usage');
    if (usage !== null) {
      styled += `\n\n${usage}`;
    }

    styled += tryHelp(this.helpFlag);

    return styled;
  }

  kindAsStr() {
    return KIND_STR[this.kind] ?? null;
  }

  // `RichFormatter::write_dynamic_context`
  writeDynamicContext() {
    switch (this.kind) {
      case 'ArgumentConflict': {
        let out = '';
        let priorArg = this.get('PriorArg');
        const invalidArg = this.get('InvalidArg');
        if (invalidArg !== null) {
          if (priorArg === invalidArg) {
            priorArg = null;
            out += `the argument '${invalidArg}' cannot be used multiple times`;
          } else {
            out += `the argument '${invalidArg}' cannot be used with`;
          }
        } else {
          const invalidSub = this.get('InvalidSubcommand');
          if (invalidSub !== null) {
            out += `the subcommand '${invalidSub}' cannot be used with`;
          } else {
            out += this.kindAsStr();
          }
        }

        if (priorArg !== null) {
          if (Array.isArray(priorArg)) {
            out += ':';
            for (const v of priorArg) {
              out += `\n${TAB}${v}`;
            }
          } else {
            out += ` '${priorArg}'`;
          }
        }
        return out;
      }
      case 'NoEquals': {
        const invalidArg = this.get('InvalidArg');
        if (invalidArg !== null) {
          return `equal sign is needed when assigning values to '${invalidArg}'`;
        }
        return null;
      }
      case 'InvalidValue': {
        const invalidArg = this.get('InvalidArg');
        const invalidValue = this.get('InvalidValue');
        if (invalidArg !== null && invalidValue !== null) {
          let out;
          if (invalidValue === '') {
            out = `a value is required for '${invalidArg}' but none was supplied`;
          } else {
            out = `invalid value '${invalidValue}' for '${invalidArg}'`;
          }
          const values = this.get('ValidValue');
          out += writeValuesList('possible values', values);
          return out;
        }
        return null;
      }
      case 'InvalidSubcommand': {
        const invalidSub = this.get('InvalidSubcommand');
        if (invalidSub !== null) {
          return `unrecognized subcommand '${invalidSub}'`;
        }
        return null;
      }
      case 'MissingRequiredArgument': {
        const invalidArg = this.get('InvalidArg');
        if (invalidArg !== null) {
          let out = 'the following required arguments were not provided:';
          for (const v of invalidArg) {
            out += `\n${TAB}${v}`;
          }
          return out;
        }
        return null;
      }
      case 'MissingSubcommand': {
        const invalidSub = this.get('InvalidSubcommand');
        if (invalidSub !== null) {
          let out = `'${invalidSub}' requires a subcommand but one was not provided`;
          const values = this.get('ValidSubcommand');
          out += writeValuesList('subcommands', values);
          return out;
        }
        return null;
      }
      case 'TooManyValues': {
        const invalidArg = this.get('InvalidArg');
        const invalidValue = this.get('InvalidValue');
        if (invalidArg !== null && invalidValue !== null) {
          return `unexpected value '${invalidValue}' for '${invalidArg}' found; ` +
            'no more were expected';
        }
        return null;
      }
      case 'TooFewValues': {
        const invalidArg = this.get('InvalidArg');
        const actualNumValues = this.get('ActualNumValues');
        const minValues = this.get('MinValues');
        if (invalidArg !== null && actualNumValues !== null && minValues !== null) {
          const wereProvided = actualNumValues > 1 ? ' were provided' : ' was provided';
          return `${minValues} values required by '${invalidArg}'; only ` +
            `${actualNumValues}${wereProvided}`;
        }
        return null;
      }
      case 'WrongNumberOfValues': {
        const invalidArg = this.get('InvalidArg');
        const actualNumValues = this.get('ActualNumValues');
        const numValues = this.get('ExpectedNumValues');
        if (invalidArg !== null && actualNumValues !== null && numValues !== null) {
          const wereProvided = actualNumValues > 1 ? ' were provided' : ' was provided';
          return `${numValues} values required for '${invalidArg}' but ` +
            `${actualNumValues}${wereProvided}`;
        }
        return null;
      }
      case 'UnknownArgument': {
        const invalidArg = this.get('InvalidArg');
        if (invalidArg !== null) {
          return `unexpected argument '${invalidArg}' found`;
        }
        return null;
      }
      default:
        return null;
    }
  }
}

function writeValuesList(listName, possibleValues) {
  if (possibleValues === null || possibleValues.length === 0) {
    return '';
  }
  let styled = `\n${TAB}[${listName}: `;
  styled += possibleValues.join(', ');
  styled += ']';
  return styled;
}

function didYouMeanSection(context, possibles) {
  let styled = `${TAB}tip:`;
  if (!Array.isArray(possibles)) {
    styled += ` a similar ${context} exists: '${possibles}'`;
  } else if (possibles.length === 1) {
    styled += ` a similar ${context} exists: '${possibles[0]}'`;
  } else {
    styled += ` some similar ${context}s exist: `;
    styled += possibles.map((p) => `'${p}'`).join(', ');
  }
  return styled;
}

// `format::try_help`
function tryHelp(help) {
  if (help !== null) {
    return `\n\nFor more information, try '${help}'.\n`;
  }
  return '\n';
}

// `format::get_help_flag`
export function getHelpFlag(cmd) {
  if (!cmd.disableHelpFlag) {
    return '--help';
  }
  if (cmd.hasSubcommands() && !cmd.disableHelpSubcommand) {
    return 'help';
  }
  return null;
}

// Error constructors (error/mod.rs).

function withCmd(kind, cmd, context, message = null) {
  return new ClapError(kind, context, message, getHelpFlag(cmd));
}

export function invalidValueError(cmd, badVal, goodVals, arg) {
  const context = new Map();
  context.set('InvalidArg', arg);
  context.set('InvalidValue', badVal);
  context.set('ValidValue', goodVals);
  const suggestion = didYouMean(badVal, goodVals).pop();
  if (suggestion !== undefined) {
    context.set('SuggestedValue', suggestion);
  }
  return withCmd('InvalidValue', cmd, context);
}

export function invalidSubcommandError(cmd, subcmd, didYouMean, name, suggestedTrailingArg, usage) {
  const context = new Map();
  const suggestions = [];
  if (suggestedTrailingArg) {
    suggestions.push(`to pass '${subcmd}' as a value, use '${name} -- ${subcmd}'`);
  }
  context.set('InvalidSubcommand', subcmd);
  context.set('SuggestedSubcommand', didYouMean);
  if (suggestions.length > 0) {
    context.set('Suggested', suggestions);
  }
  if (usage !== null) {
    context.set('Usage', usage);
  }
  return withCmd('InvalidSubcommand', cmd, context);
}

export function unrecognizedSubcommandError(cmd, subcmd, usage) {
  const context = new Map();
  context.set('InvalidSubcommand', subcmd);
  if (usage !== null) {
    context.set('Usage', usage);
  }
  return withCmd('InvalidSubcommand', cmd, context);
}

export function missingSubcommandError(cmd, parent, available, usage) {
  const context = new Map();
  context.set('InvalidSubcommand', parent);
  context.set('ValidSubcommand', available);
  if (usage !== null) {
    context.set('Usage', usage);
  }
  return withCmd('MissingSubcommand', cmd, context);
}

export function unknownArgumentError(cmd, arg, didYouMean, suggestedTrailingArg, usage) {
  const context = new Map();
  const suggestions = [];
  if (suggestedTrailingArg) {
    suggestions.push(`to pass '${arg}' as a value, use '-- ${arg}'`);
  }
  context.set('InvalidArg', arg);
  if (usage !== null) {
    context.set('Usage', usage);
  }
  if (didYouMean !== null) {
    if (didYouMean.sub !== null) {
      suggestions.push(`'${didYouMean.sub} ${didYouMean.flag}' exists`);
    } else {
      context.set('SuggestedArg', didYouMean.flag);
    }
  }
  if (suggestions.length > 0) {
    context.set('Suggested', suggestions);
  }
  return withCmd('UnknownArgument', cmd, context);
}

export function tooManyValuesError(cmd, val, arg, usage) {
  const context = new Map();
  context.set('InvalidArg', arg);
  context.set('InvalidValue', val);
  if (usage !== null) {
    context.set('Usage', usage);
  }
  return withCmd('TooManyValues', cmd, context);
}

export function invalidUtf8Error(cmd, usage) {
  const context = new Map();
  if (usage !== null) {
    context.set('Usage', usage);
  }
  return withCmd('InvalidUtf8', cmd, context);
}

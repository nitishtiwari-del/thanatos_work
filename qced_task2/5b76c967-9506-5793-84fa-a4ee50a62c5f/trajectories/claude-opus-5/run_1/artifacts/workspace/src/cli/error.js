// Usage errors, help and version output of clap 4.6.6 (`src/error/`).

import { helpFlagOf } from './command.js';
import { didYouMean } from './suggestions.js';

const TAB = '  ';

export const ErrorKind = {
  InvalidValue: 'InvalidValue',
  UnknownArgument: 'UnknownArgument',
  InvalidSubcommand: 'InvalidSubcommand',
  TooManyValues: 'TooManyValues',
  ArgumentConflict: 'ArgumentConflict',
  MissingSubcommand: 'MissingSubcommand',
  InvalidUtf8: 'InvalidUtf8',
  DisplayHelp: 'DisplayHelp',
  DisplayVersion: 'DisplayVersion',
};

const KIND_MESSAGES = {
  [ErrorKind.InvalidValue]: "one of the values isn't valid for an argument",
  [ErrorKind.UnknownArgument]: 'unexpected argument found',
  [ErrorKind.InvalidSubcommand]: 'unrecognized subcommand',
  [ErrorKind.TooManyValues]: 'unexpected value for an argument found',
  [ErrorKind.ArgumentConflict]:
    'an argument cannot be used with one or more of the other specified arguments',
  [ErrorKind.MissingSubcommand]: 'a subcommand is required but one was not provided',
  [ErrorKind.InvalidUtf8]: 'invalid UTF-8 was detected in one or more arguments',
};

/**
 * An error of the command line parser. Help and version requests are errors
 * too, as they are in clap: they go to standard output and exit successfully.
 */
export class ClapError extends Error {
  constructor(kind, context = {}) {
    super(kind);
    this.name = 'ClapError';
    this.kind = kind;
    this.context = context;
  }

  useStderr() {
    return this.kind !== ErrorKind.DisplayHelp && this.kind !== ErrorKind.DisplayVersion;
  }

  exitCode() {
    return this.useStderr() ? 2 : 0;
  }

  /** The complete output of the error, including its trailing newline. */
  render() {
    if (this.context.message !== undefined) return this.context.message;

    let styled = `error: ${dynamicContext(this.kind, this.context) ?? KIND_MESSAGES[this.kind]}`;

    let suggested = false;
    for (const [key, label] of [
      ['suggestedSubcommands', 'subcommand'],
      ['suggestedArgs', 'argument'],
      ['suggestedValues', 'value'],
    ]) {
      const values = this.context[key];
      if (values === undefined || values.length === 0) continue;
      styled += '\n';
      if (!suggested) {
        styled += '\n';
        suggested = true;
      }
      styled += formatTip(label, values);
    }

    const suggestions = this.context.suggestions ?? [];
    if (suggestions.length > 0) {
      if (!suggested) styled += '\n';
      for (const suggestion of suggestions) styled += `\n${TAB}tip: ${suggestion}`;
    }

    if (this.context.usage !== undefined) styled += `\n\n${this.context.usage}`;

    if (this.context.helpFlag) {
      styled += `\n\nFor more information, try '${this.context.helpFlag}'.\n`;
    } else {
      styled += '\n';
    }
    return styled;
  }
}

function formatTip(context, possibles) {
  const head =
    possibles.length === 1 ? `a similar ${context} exists: ` : `some similar ${context}s exist: `;
  return `${TAB}tip: ${head}${possibles.map((possible) => `'${possible}'`).join(', ')}`;
}

function escapeValue(value) {
  const needsEscaping = value.length === 0 || /\s/u.test(value);
  return needsEscaping ? JSON.stringify(value) : value;
}

function valuesList(name, values) {
  if (values === undefined || values.length === 0) return '';
  return `\n${TAB}[${name}: ${values.map(escapeValue).join(', ')}]`;
}

function dynamicContext(kind, context) {
  switch (kind) {
    case ErrorKind.ArgumentConflict:
      if (context.priorArg === context.invalidArg) {
        return `the argument '${context.invalidArg}' cannot be used multiple times`;
      }
      return `the argument '${context.invalidArg}' cannot be used with '${context.priorArg}'`;
    case ErrorKind.InvalidValue: {
      const head =
        context.invalidValue.length === 0
          ? `a value is required for '${context.invalidArg}' but none was supplied`
          : `invalid value '${context.invalidValue}' for '${context.invalidArg}'`;
      return head + valuesList('possible values', context.validValues);
    }
    case ErrorKind.InvalidSubcommand:
      return `unrecognized subcommand '${context.invalidSubcommand}'`;
    case ErrorKind.MissingSubcommand:
      return (
        `'${context.invalidSubcommand}' requires a subcommand but one was not provided` +
        valuesList('subcommands', context.validSubcommands)
      );
    case ErrorKind.TooManyValues:
      return (
        `unexpected value '${context.invalidValue}' for '${context.invalidArg}' found; ` +
        'no more were expected'
      );
    case ErrorKind.UnknownArgument:
      return `unexpected argument '${context.invalidArg}' found`;
    default:
      return null;
  }
}

const withCmd = (cmd, context) => ({ ...context, helpFlag: helpFlagOf(cmd) });

export const ClapErrors = {
  displayHelp: (cmd, message) => new ClapError(ErrorKind.DisplayHelp, withCmd(cmd, { message })),

  displayVersion: (cmd, message) =>
    new ClapError(ErrorKind.DisplayVersion, withCmd(cmd, { message })),

  argumentConflict: (cmd, arg, other, usage) =>
    new ClapError(
      ErrorKind.ArgumentConflict,
      withCmd(cmd, { invalidArg: arg, priorArg: other, usage })
    ),

  invalidValue: (cmd, badValue, goodValues, arg) =>
    new ClapError(
      ErrorKind.InvalidValue,
      withCmd(cmd, {
        invalidArg: arg,
        invalidValue: badValue,
        validValues: goodValues,
        suggestedValues: didYouMean(badValue, goodValues).slice(-1),
      })
    ),

  invalidSubcommand: (cmd, subcommand, candidates, suggestions, usage) =>
    new ClapError(
      ErrorKind.InvalidSubcommand,
      withCmd(cmd, {
        invalidSubcommand: subcommand,
        suggestedSubcommands: candidates,
        suggestions,
        usage,
      })
    ),

  unrecognizedSubcommand: (cmd, subcommand, usage) =>
    new ClapError(
      ErrorKind.InvalidSubcommand,
      withCmd(cmd, { invalidSubcommand: subcommand, usage })
    ),

  missingSubcommand: (cmd, parent, available, usage) =>
    new ClapError(
      ErrorKind.MissingSubcommand,
      withCmd(cmd, { invalidSubcommand: parent, validSubcommands: available, usage })
    ),

  invalidUtf8: (cmd, usage) => new ClapError(ErrorKind.InvalidUtf8, withCmd(cmd, { usage })),

  tooManyValues: (cmd, value, arg, usage) =>
    new ClapError(
      ErrorKind.TooManyValues,
      withCmd(cmd, { invalidValue: value, invalidArg: arg, usage })
    ),

  unknownArgument: (cmd, arg, suggestedArg, suggestions, usage) =>
    new ClapError(
      ErrorKind.UnknownArgument,
      withCmd(cmd, {
        invalidArg: arg,
        suggestedArgs: suggestedArg === null ? [] : [suggestedArg],
        suggestions,
        usage,
      })
    ),
};

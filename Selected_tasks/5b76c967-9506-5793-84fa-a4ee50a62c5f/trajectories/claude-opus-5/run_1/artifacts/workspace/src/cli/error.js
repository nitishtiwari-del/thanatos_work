// Port of clap's `RichFormatter`: the text, the stream and the exit status of a command line
// error.  Colors are left out; clap strips them when the output is not a terminal.

import { helpFlag, renderHelp, renderVersion } from './help.js';
import { didYouMean } from './similarity.js';

const TAB = '  ';

export class ClapError extends Error {
  constructor(content, stream, exitCode) {
    super(content);
    this.name = 'ClapError';
    this.content = content;
    this.stream = stream;
    this.exitCode = exitCode;
  }
}

export function displayHelp(cmd) {
  return new ClapError(renderHelp(cmd), 'stdout', 0);
}

export function displayVersion(cmd) {
  return new ClapError(renderVersion(cmd), 'stdout', 0);
}

// `Escape`.
function escapeValue(value) {
  if (value.length !== 0 && !/\s/u.test(value)) {
    return value;
  }
  return JSON.stringify(value);
}

// `write_values_list`.
function valuesList(name, values) {
  if (values.length === 0) {
    return '';
  }
  return `\n${TAB}[${name}: ${values.map((value) => escapeValue(value)).join(', ')}]`;
}

// `did_you_mean`.
function similarTip(context, possibles) {
  const names = possibles.map((possible) => `'${possible}'`).join(', ');
  if (possibles.length === 1) {
    return `${TAB}tip: a similar ${context} exists: ${names}`;
  }
  return `${TAB}tip: some similar ${context}s exist: ${names}`;
}

// `RichFormatter::format_error`.
function usageError(cmd, parts) {
  let content = `error: ${parts.message}`;
  let suggested = false;

  for (const [context, possibles] of [
    ['subcommand', parts.suggestedSubcommand],
    ['argument', parts.suggestedArg],
    ['value', parts.suggestedValue],
  ]) {
    if (possibles === null) {
      continue;
    }
    content += '\n';
    if (!suggested) {
      content += '\n';
      suggested = true;
    }
    content += similarTip(context, possibles);
  }

  if (parts.suggestions !== null) {
    if (!suggested) {
      content += '\n';
    }
    for (const suggestion of parts.suggestions) {
      content += `\n${TAB}tip: ${suggestion}`;
    }
  }

  if (parts.usage !== null) {
    content += `\n\n${parts.usage}`;
  }

  const flag = helpFlag(cmd);
  content += flag === null ? '\n' : `\n\nFor more information, try '${flag}'.\n`;

  return new ClapError(content, 'stderr', 2);
}

function baseParts(message) {
  return {
    message,
    suggestedSubcommand: null,
    suggestedArg: null,
    suggestedValue: null,
    suggestions: null,
    usage: null,
  };
}

export function unknownArgument(cmd, argument, suggestion, suggestedTrailingArg, usage) {
  const parts = baseParts(`unexpected argument '${argument}' found`);
  const suggestions = [];
  if (suggestedTrailingArg) {
    suggestions.push(`to pass '${argument}' as a value, use '-- ${argument}'`);
  }
  if (suggestion !== null) {
    const [flag, subcommand] = suggestion;
    if (subcommand === null) {
      parts.suggestedArg = [flag];
    } else {
      suggestions.push(`'${subcommand} ${flag}' exists`);
    }
  }
  if (suggestions.length !== 0) {
    parts.suggestions = suggestions;
  }
  parts.usage = usage;
  return usageError(cmd, parts);
}

export function unnecessaryDoubleDash(cmd, argument, usage) {
  const parts = baseParts(`unexpected argument '${argument}' found`);
  parts.suggestions = [`subcommand '${argument}' exists; to use it, remove the '--' before it`];
  parts.usage = usage;
  return usageError(cmd, parts);
}

export function invalidValue(cmd, badValue, goodValues, argument) {
  const message =
    badValue.length === 0
      ? `a value is required for '${argument}' but none was supplied`
      : `invalid value '${badValue}' for '${argument}'`;
  const parts = baseParts(message + valuesList('possible values', goodValues));
  const suggestion = didYouMean(badValue, goodValues).pop();
  if (suggestion !== undefined) {
    parts.suggestedValue = [suggestion];
  }
  return usageError(cmd, parts);
}

export function unrecognizedSubcommand(cmd, subcommand, usage) {
  const parts = baseParts(`unrecognized subcommand '${subcommand}'`);
  parts.usage = usage;
  return usageError(cmd, parts);
}

export function invalidSubcommand(cmd, subcommand, candidates, name, suggestedTrailingArg, usage) {
  const parts = baseParts(`unrecognized subcommand '${subcommand}'`);
  parts.suggestedSubcommand = candidates;
  parts.suggestions = suggestedTrailingArg
    ? [`to pass '${subcommand}' as a value, use '${name} -- ${subcommand}'`]
    : [];
  parts.usage = usage;
  return usageError(cmd, parts);
}

export function missingSubcommand(cmd, parent, available, usage) {
  const message = `'${parent}' requires a subcommand but one was not provided`;
  const parts = baseParts(message + valuesList('subcommands', available));
  parts.usage = usage;
  return usageError(cmd, parts);
}

export function argumentConflict(cmd, argument, usage) {
  const parts = baseParts(`the argument '${argument}' cannot be used multiple times`);
  parts.usage = usage;
  return usageError(cmd, parts);
}

export function tooManyValues(cmd, value, argument, usage) {
  const message = `unexpected value '${value}' for '${argument}' found; no more were expected`;
  const parts = baseParts(message);
  parts.usage = usage;
  return usageError(cmd, parts);
}

export function invalidUtf8(cmd, usage) {
  const parts = baseParts('invalid UTF-8 was detected in one or more arguments');
  parts.usage = usage;
  return usageError(cmd, parts);
}

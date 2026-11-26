// Usage strings of clap 4.6.6 (`src/output/usage.rs`).

import { ArgAction, argToString, getNonPositionals, getPositionals } from './command.js';
import { trimEnd } from './textwrap.js';

const DEFAULT_SUB_VALUE_NAME = 'COMMAND';

function needsOptionsTag(cmd) {
  return getNonPositionals(cmd).some((arg) => {
    if (arg.long === 'help' || arg.long === 'version') return false;
    if (arg.action === ArgAction.Help || arg.action === ArgAction.Version) return false;
    return !arg.required;
  });
}

function writeArgs(cmd, included, forceOptional) {
  const requiredOpts = [];
  const requiredPositionals = [];

  for (const arg of included) {
    const stylized = argToString(arg, !forceOptional);
    if (arg.positional) requiredPositionals[arg.index] = stylized;
    else if (!requiredOpts.includes(stylized)) requiredOpts.push(stylized);
  }

  for (const positional of getPositionals(cmd)) {
    if (requiredPositionals[positional.index] === undefined) {
      requiredPositionals[positional.index] = argToString(positional, false);
    }
  }

  let text = '';
  if (!forceOptional) {
    for (const arg of requiredOpts) text += `${arg} `;
  }
  for (const positional of requiredPositionals) {
    if (positional !== undefined) text += `${positional} `;
  }
  return text;
}

function writeArgUsage(cmd, included, inclReqs) {
  let text = '';
  if (cmd.usageName.length > 0) text += `${cmd.usageName} `;
  if (included.length === 0 && needsOptionsTag(cmd)) text += '[OPTIONS] ';
  return text + writeArgs(cmd, included, !inclReqs);
}

function writeSubcommandUsage(cmd) {
  if (cmd.subcommands.length === 0) return '';
  return cmd.subcommandRequired ? `<${DEFAULT_SUB_VALUE_NAME}>` : `[${DEFAULT_SUB_VALUE_NAME}]`;
}

/** The usage of a command as the help page shows it. */
export function helpUsage(cmd) {
  return trimEnd(writeArgUsage(cmd, [], true) + writeSubcommandUsage(cmd));
}

/** The usage of a command in an error, naming the arguments already used. */
export function usageWithTitle(cmd, used = []) {
  if (used.length === 0) return `Usage: ${helpUsage(cmd)}`;

  let text = writeArgUsage(cmd, used, true);
  if (cmd.subcommandRequired) text += `<${DEFAULT_SUB_VALUE_NAME}>`;
  return `Usage: ${trimEnd(text)}`;
}

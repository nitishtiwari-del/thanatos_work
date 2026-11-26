// Port of clap's usage generation.  vivid has no required arguments and no argument groups, so
// only the parts that can be reached are kept.

import { ACTION, argToString, nonPositionals, positionals } from './definition.js';

const SUBCOMMAND_VALUE_NAME = 'COMMAND';

function usageName(cmd) {
  return cmd.usageName ?? cmd.binName ?? cmd.name;
}

// `Usage::needs_options_tag`.
function needsOptionsTag(cmd) {
  for (const arg of nonPositionals(cmd)) {
    if (arg.long === 'help' || arg.long === 'version') {
      continue;
    }
    if (arg.action === ACTION.help || arg.action === ACTION.version) {
      continue;
    }
    if (arg.required) {
      continue;
    }
    return true;
  }
  return false;
}

// `Usage::write_args`.
function writeArgs(cmd, included, forceOptional) {
  const requiredOptions = [];
  const requiredPositionals = [];

  for (const id of included) {
    const arg = cmd.args.find((candidate) => candidate.id === id);
    if (arg === undefined) {
      continue;
    }
    const stylized = argToString(arg, !forceOptional);
    if (arg.positional) {
      requiredPositionals[arg.index] = stylized;
    } else if (!requiredOptions.includes(stylized)) {
      requiredOptions.push(stylized);
    }
  }

  for (const arg of positionals(cmd)) {
    if (requiredPositionals[arg.index] === undefined) {
      requiredPositionals[arg.index] = argToString(arg, false);
    }
  }

  let rendered = '';
  if (!forceOptional) {
    for (const option of requiredOptions) {
      rendered += `${option} `;
    }
  }
  for (const arg of requiredPositionals) {
    if (arg !== undefined) {
      rendered += `${arg} `;
    }
  }
  return rendered;
}

// `Usage::write_arg_usage`.
function argUsage(cmd, included, includeRequirements) {
  let rendered = '';
  const name = usageName(cmd);
  if (name.length > 0) {
    rendered += `${name} `;
  }
  if (included.length === 0 && needsOptionsTag(cmd)) {
    rendered += '[OPTIONS] ';
  }
  return rendered + writeArgs(cmd, included, !includeRequirements);
}

// `Usage::write_subcommand_usage`.
function subcommandUsage(cmd) {
  if (cmd.subcommands.length === 0) {
    return '';
  }
  return cmd.subcommandRequired ? `<${SUBCOMMAND_VALUE_NAME}>` : `[${SUBCOMMAND_VALUE_NAME}]`;
}

// `Usage::create_usage_no_title`.
export function createUsage(cmd, used = []) {
  let rendered;
  if (used.length === 0) {
    rendered = argUsage(cmd, [], true) + subcommandUsage(cmd);
  } else {
    rendered = argUsage(cmd, used, true);
    if (cmd.subcommandRequired) {
      rendered += `<${SUBCOMMAND_VALUE_NAME}>`;
    }
  }
  return rendered.trimEnd();
}

// `Usage::create_usage_with_title`.
export function createUsageWithTitle(cmd, used = []) {
  return `Usage: ${createUsage(cmd, used)}`;
}

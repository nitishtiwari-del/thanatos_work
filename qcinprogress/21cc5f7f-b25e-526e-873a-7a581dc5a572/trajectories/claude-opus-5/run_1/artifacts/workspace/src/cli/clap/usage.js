// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { DEFAULT_SUBCOMMAND_VALUE_NAME } from './command.js';
import { Styles } from './styles.js';

/**
 * Whether the usage string needs an `[OPTIONS]` placeholder: the generated help
 * and version flags, hidden arguments and required options do not count.
 *
 * @param {import('./command.js').Command} cmd
 * @returns {boolean}
 */
function needsOptionsTag(cmd) {
  return cmd.nonPositionals().some((arg) => {
    if (arg.longName === 'help' || arg.longName === 'version') {
      return false;
    }
    return !arg.isHidden && !arg.isRequired;
  });
}

/**
 * The usage string shown in help output.
 *
 * @param {import('./command.js').Command} cmd
 * @param {Styles} [styles]
 * @returns {string}
 */
export function helpUsage(cmd, styles = Styles.plain()) {
  let usage = styles.literal(cmd.usageName);

  if (needsOptionsTag(cmd)) {
    usage += ` ${styles.placeholder('[OPTIONS]')}`;
  }

  for (const positional of cmd.positionals()) {
    if (!positional.isHidden) {
      usage += ` ${styles.placeholder(positional.stylized())}`;
    }
  }

  if (cmd.hasVisibleSubcommands()) {
    const valueName = DEFAULT_SUBCOMMAND_VALUE_NAME;
    usage += ` ${styles.placeholder(
      cmd.isSubcommandRequired ? `<${valueName}>` : `[${valueName}]`,
    )}`;
  }

  return usage;
}

/**
 * The context aware usage string shown with some errors: the arguments that
 * were already used, the ones that are still required, every positional (the
 * command does not collapse them) and the subcommand placeholder.
 *
 * @param {import('./command.js').Command} cmd
 * @param {string[]} used ids of the arguments that took part in the error
 * @param {Styles} [styles]
 * @returns {string}
 */
export function smartUsage(cmd, used, styles = Styles.plain()) {
  let usage = styles.literal(cmd.usageName);

  const options = cmd.nonPositionals().filter((arg) => !arg.isHidden);

  /**
   * @param {import('./arg.js').Arg} arg
   */
  const pushOption = (arg) => {
    usage += ` ${styles.literal(`--${arg.longName}`)}`;
    if (arg.takesValue()) {
      usage += ` ${styles.placeholder(`<${arg.placeholder()}>`)}`;
    }
  };

  for (const arg of options) {
    if (arg.isRequired && !used.includes(arg.id)) {
      pushOption(arg);
    }
  }
  // The arguments the user supplied keep the order they appeared in.
  for (const id of used) {
    const arg = options.find((option) => option.id === id);
    if (arg !== undefined) {
      pushOption(arg);
    }
  }

  for (const positional of cmd.positionals()) {
    if (!positional.isHidden) {
      usage += ` ${styles.placeholder(positional.stylized(used.includes(positional.id)))}`;
    }
  }

  if (cmd.hasVisibleSubcommands() && cmd.isSubcommandRequired) {
    usage += ` ${styles.placeholder(`<${DEFAULT_SUBCOMMAND_VALUE_NAME}>`)}`;
  }

  return usage;
}

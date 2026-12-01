// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { Arg, ArgAction } from './arg.js';

/** The value name used for a subcommand in usage strings. */
export const DEFAULT_SUBCOMMAND_VALUE_NAME = 'COMMAND';

/** The declaration of a (sub)command. */
export class Command {
  /**
   * @param {string} name
   */
  constructor(name) {
    /** @type {string} */
    this.name = name;
    /** @type {string|null} */
    this.versionText = null;
    /** @type {string|null} */
    this.aboutText = null;
    /** @type {string|null} */
    this.longAboutText = null;
    /** @type {string[]} */
    this.aliases = [];
    /** @type {Arg[]} */
    this.args = [];
    /** @type {Command[]} */
    this.subcommands = [];
    /** @type {boolean} */
    this.isSubcommandRequired = false;
    /** @type {boolean} */
    this.isArgRequiredElseHelp = false;
    /** @type {number|null} */
    this.maxTermWidthValue = null;
    /** @type {boolean} */
    this.allowsNegativeNumbers = false;
    /** @type {boolean} */
    this.dontCollapseArgs = false;
    /** @type {boolean} */
    this.helpFlagDisabled = false;
    /** @type {boolean} */
    this.helpSubcommandDisabled = false;
    /** @type {boolean} */
    this.collectsAllArgs = false;
    /** @type {number|null} */
    this.currentDisplayOrder = 0;
    /** @type {string} */
    this.usageName = name;
    /** @type {boolean} */
    this.longHelpExists = false;
    /** @type {boolean} */
    this.isBuilt = false;
  }

  /**
   * @param {string} name
   * @returns {Command}
   */
  static new(name) {
    return new Command(name);
  }

  /**
   * @param {string} text
   * @returns {Command}
   */
  version(text) {
    this.versionText = text;
    return this;
  }

  /**
   * @param {string} text
   * @returns {Command}
   */
  about(text) {
    this.aboutText = text;
    return this;
  }

  /**
   * @param {string} text
   * @returns {Command}
   */
  longAbout(text) {
    this.longAboutText = text;
    return this;
  }

  /**
   * Add a hidden alias for this command.
   *
   * @param {string} name
   * @returns {Command}
   */
  alias(name) {
    this.aliases.push(name);
    return this;
  }

  /**
   * @param {number|null} order the next display order, or `null` to sort
   *   arguments and subcommands alphabetically instead
   * @returns {Command}
   */
  nextDisplayOrder(order) {
    this.currentDisplayOrder = order;
    return this;
  }

  /**
   * @param {boolean} required
   * @returns {Command}
   */
  subcommandRequired(required) {
    this.isSubcommandRequired = required;
    return this;
  }

  /**
   * @param {boolean} required
   * @returns {Command}
   */
  argRequiredElseHelp(required) {
    this.isArgRequiredElseHelp = required;
    return this;
  }

  /**
   * @param {number} width
   * @returns {Command}
   */
  maxTermWidth(width) {
    this.maxTermWidthValue = width;
    return this;
  }

  /**
   * @param {boolean} allow
   * @returns {Command}
   */
  allowNegativeNumbers(allow) {
    this.allowsNegativeNumbers = allow;
    return this;
  }

  /**
   * @param {boolean} dontCollapse
   * @returns {Command}
   */
  dontCollapseArgsInUsage(dontCollapse) {
    this.dontCollapseArgs = dontCollapse;
    return this;
  }

  /**
   * @param {boolean} disable
   * @returns {Command}
   */
  disableHelpFlag(disable) {
    this.helpFlagDisabled = disable;
    return this;
  }

  /**
   * @param {boolean} disable
   * @returns {Command}
   */
  disableHelpSubcommand(disable) {
    this.helpSubcommandDisabled = disable;
    return this;
  }

  /**
   * Take every remaining token as a positional value, even the ones that look
   * like flags. The generated `help` subcommand works this way.
   *
   * @param {boolean} collect
   * @returns {Command}
   */
  collectAllArgs(collect) {
    this.collectsAllArgs = collect;
    return this;
  }

  /**
   * @param {Arg} arg
   * @returns {Command}
   */
  arg(arg) {
    if (this.currentDisplayOrder !== null && !arg.isPositional()) {
      arg.displayOrder ??= this.currentDisplayOrder;
      this.currentDisplayOrder += 1;
    }
    this.args.push(arg);
    return this;
  }

  /**
   * @param {Command} subcommand
   * @returns {Command}
   */
  subcommand(subcommand) {
    this.subcommands.push(subcommand);
    return this;
  }

  /**
   * Finish the declaration: add the generated help flag and help subcommand,
   * number the positional arguments and compute the usage names.
   *
   * @param {string|null} [parentUsageName]
   * @returns {Command}
   */
  build(parentUsageName = null) {
    if (this.isBuilt) {
      return this;
    }
    this.isBuilt = true;

    if (parentUsageName !== null) {
      this.usageName = `${parentUsageName} ${this.name}`;
    }

    this.longHelpExists = this.longAboutText !== null || this.args.some((a) => a.contributesLongHelp());

    if (this.subcommands.length > 0 && !this.helpSubcommandDisabled) {
      this.subcommands.push(
        Command.new('help')
          .about('Print this message or the help of the given subcommand(s)')
          .arg(
            Arg.new('subcommand')
              .action(ArgAction.Append)
              .valueName(DEFAULT_SUBCOMMAND_VALUE_NAME)
              .help('Print help for the subcommand(s)'),
          )
          .disableHelpFlag(true)
          .disableHelpSubcommand(true)
          .collectAllArgs(true),
      );
    }

    if (!this.helpFlagDisabled) {
      const helpArg = Arg.new('help').short('h').long('help').action(ArgAction.Help);
      if (this.longHelpExists) {
        helpArg
          .help("Print help (see more with '--help')")
          .longHelp("Print help (see a summary with '-h')");
      } else {
        helpArg.help('Print help');
      }
      this.args.push(helpArg);
    }

    if (this.versionText !== null) {
      this.args.push(
        Arg.new('version').short('V').long('version').action(ArgAction.Version).help('Print version'),
      );
    }

    let positionalIndex = 1;
    for (const arg of this.args) {
      if (arg.isPositional()) {
        arg.index = positionalIndex;
        positionalIndex += 1;
      }
    }

    for (const subcommand of this.subcommands) {
      // The terminal width limit is a global setting.
      subcommand.maxTermWidthValue ??= this.maxTermWidthValue;
      subcommand.build(this.usageName);
    }

    return this;
  }

  /** @returns {Arg[]} the positional arguments, in index order */
  positionals() {
    return this.args.filter((arg) => arg.isPositional());
  }

  /** @returns {Arg[]} the options and flags, in declaration order */
  nonPositionals() {
    return this.args.filter((arg) => !arg.isPositional());
  }

  /** @returns {Arg[]} the arguments that must be provided */
  requiredArgs() {
    return this.args.filter((arg) => arg.isRequired);
  }

  /** @returns {boolean} whether any subcommand is shown in help */
  hasVisibleSubcommands() {
    return this.subcommands.length > 0;
  }

  /**
   * @param {string} name a subcommand name or alias
   * @returns {Command|null}
   */
  findSubcommand(name) {
    return (
      this.subcommands.find((sub) => sub.name === name || sub.aliases.includes(name)) ?? null
    );
  }

  /**
   * @param {string} long
   * @returns {Arg|null}
   */
  findLong(long) {
    return this.args.find((arg) => arg.longName === long) ?? null;
  }

  /**
   * @param {string} short
   * @returns {Arg|null}
   */
  findShort(short) {
    return this.args.find((arg) => arg.shortName === short) ?? null;
  }

  /**
   * @param {string} id
   * @returns {Arg|null}
   */
  findArg(id) {
    return this.args.find((arg) => arg.id === id) ?? null;
  }

  /** @returns {string[]} every subcommand name followed by its aliases */
  allSubcommandNames() {
    /** @type {string[]} */
    const names = [];
    for (const sub of this.subcommands) {
      names.push(sub.name, ...sub.aliases);
    }
    return names;
  }

  /** @returns {string[]} the long flags of this command's arguments */
  longFlagNames() {
    return this.args
      .filter((arg) => arg.longName !== null)
      .map((arg) => /** @type {string} */ (arg.longName));
  }
}

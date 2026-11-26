// The command line interface of vivid, as clap 4.6.6 builds it.

export const ArgAction = {
  Set: 'Set',
  Append: 'Append',
  Help: 'Help',
  Version: 'Version',
};

const DEFAULT_DISPLAY_ORDER = 999;

/** The rendered value names of an argument, `<name>` or `[name]`. */
function renderArgVal(arg, required) {
  const valueName = arg.valueName ?? arg.id;
  const minValues = arg.minValues ?? 1;
  const names = minValues === 0 ? [valueName] : new Array(Math.max(minValues, 1)).fill(valueName);

  let rendered = names
    .map((name, n) => {
      const isOptionalVal = minValues === 0;
      const isPastMin = minValues <= n;
      const isOptional = arg.positional ? !required || isPastMin : !isOptionalVal && isPastMin;
      return isOptional ? `[${name}]` : `<${name}>`;
    })
    .join(' ');

  if (names.length < (arg.maxValues ?? 1) || (arg.positional && arg.action === ArgAction.Append)) {
    rendered += '...';
  }
  return rendered;
}

export function takesValue(arg) {
  return arg.action === ArgAction.Set || arg.action === ArgAction.Append;
}

/** `Arg::stylize_arg_suffix()`: the value part of an argument's rendering. */
export function argSuffix(arg, required) {
  let suffix = '';
  const isRequired = required ?? Boolean(arg.required);
  if (takesValue(arg) && !arg.positional) {
    suffix += (arg.minValues ?? 1) === 0 ? ' [' : ' ';
  }
  if (takesValue(arg) || arg.positional) {
    suffix += renderArgVal(arg, isRequired);
  }
  if (takesValue(arg) && !arg.positional && (arg.minValues ?? 1) === 0) suffix += ']';
  return suffix;
}

/** `Arg::stylized()`: how an argument appears in usage strings and errors. */
export function argToString(arg, required = null) {
  let text = '';
  if (arg.long !== undefined) text += `--${arg.long}`;
  else if (arg.short !== undefined) text += `-${arg.short}`;
  return text + argSuffix(arg, required);
}

export function getPositionals(cmd) {
  return cmd.args.filter((arg) => arg.positional);
}

export function getNonPositionals(cmd) {
  return cmd.args.filter((arg) => !arg.positional);
}

export function findSubcommand(cmd, name) {
  return cmd.subcommands.find((sub) => sub.name === name) ?? null;
}

export function helpFlagOf(cmd) {
  if (!cmd.disableHelpFlag) return '--help';
  if (cmd.subcommands.length > 0 && !cmd.disableHelpSubcommand) return 'help';
  return null;
}

function finishCommand(cmd, parentBinName) {
  cmd.binName = parentBinName === null ? cmd.name : `${parentBinName} ${cmd.name}`;
  cmd.usageName = cmd.binName;
  cmd.disableVersionFlag = cmd.disableVersionFlag || cmd.version === undefined;
  cmd.disableHelpSubcommand = cmd.disableHelpSubcommand || cmd.subcommands.length === 0;

  let displayOrder = 0;
  for (const arg of cmd.args) {
    if (!arg.positional) {
      arg.displayOrder = displayOrder;
      displayOrder += 1;
    }
  }
  for (const sub of cmd.subcommands) {
    sub.displayOrder = displayOrder;
    displayOrder += 1;
  }

  if (!cmd.disableHelpFlag) {
    cmd.args.push({
      id: 'help',
      short: 'h',
      long: 'help',
      action: ArgAction.Help,
      help: 'Print help',
      displayOrder: DEFAULT_DISPLAY_ORDER,
    });
  }
  if (!cmd.disableVersionFlag) {
    cmd.args.push({
      id: 'version',
      short: 'V',
      long: 'version',
      action: ArgAction.Version,
      help: 'Print version',
      displayOrder: DEFAULT_DISPLAY_ORDER,
    });
  }
  if (!cmd.disableHelpSubcommand) {
    cmd.subcommands.push(
      command({
        name: 'help',
        about: 'Print this message or the help of the given subcommand(s)',
        disableHelpFlag: true,
        args: [
          {
            id: 'subcommand',
            positional: true,
            action: ArgAction.Append,
            minValues: 0,
            maxValues: Infinity,
            valueName: 'COMMAND',
            help: 'Print help for the subcommand(s)',
          },
        ],
      })
    );
    cmd.subcommands[cmd.subcommands.length - 1].displayOrder = DEFAULT_DISPLAY_ORDER;
  }

  let index = 1;
  for (const arg of cmd.args) {
    if (arg.positional) {
      arg.index = index;
      index += 1;
    }
  }

  for (const sub of cmd.subcommands) finishCommand(sub, cmd.binName);
  return cmd;
}

function command(spec) {
  return {
    subcommandRequired: false,
    inferSubcommands: false,
    disableHelpFlag: false,
    disableVersionFlag: false,
    disableHelpSubcommand: false,
    maxTermWidth: 100,
    args: [],
    subcommands: [],
    ...spec,
  };
}

function assertUnique(values, what, where) {
  const seen = new Set();
  for (const value of values) {
    if (value === undefined) continue;
    if (seen.has(value)) throw new Error(`${where}: duplicate ${what} '${value}'`);
    seen.add(value);
  }
}

/**
 * `Command::debug_assert()`: checks that a command is consistent, so that
 * mistakes in its definition show up as a failing test.
 */
export function debugAssertCommand(cmd) {
  assertUnique(
    cmd.args.map((arg) => arg.id),
    'argument name',
    cmd.name
  );
  assertUnique(
    cmd.args.map((arg) => arg.long),
    'long flag',
    cmd.name
  );
  assertUnique(
    cmd.args.map((arg) => arg.short),
    'short flag',
    cmd.name
  );
  assertUnique(
    getPositionals(cmd).map((arg) => arg.index),
    'positional index',
    cmd.name
  );
  assertUnique(
    cmd.subcommands.map((sub) => sub.name),
    'subcommand',
    cmd.name
  );

  for (const arg of cmd.args) {
    if (arg.positional && arg.index === undefined) {
      throw new Error(`${cmd.name}: positional '${arg.id}' has no index`);
    }
    if (!arg.positional && arg.long === undefined && arg.short === undefined) {
      throw new Error(`${cmd.name}: option '${arg.id}' has neither a long nor a short flag`);
    }
    if (
      arg.defaultValue !== undefined &&
      arg.possibleValues !== undefined &&
      !arg.possibleValues.includes(arg.defaultValue)
    ) {
      throw new Error(`${cmd.name}: default value of '${arg.id}' is not a possible value`);
    }
  }

  if (cmd.subcommandRequired && cmd.subcommands.length === 0) {
    throw new Error(`${cmd.name}: a subcommand is required but none is defined`);
  }

  for (const sub of cmd.subcommands) debugAssertCommand(sub);
}

/** The `vivid` command, built like `cli()` of the original builds it. */
export function buildCli(version, about) {
  const theme = {
    id: 'theme',
    positional: true,
    action: ArgAction.Set,
    help: 'Name of the color theme',
  };

  return finishCommand(
    command({
      name: 'vivid',
      version,
      about,
      subcommandRequired: true,
      inferSubcommands: true,
      args: [
        {
          id: 'color-mode',
          short: 'm',
          long: 'color-mode',
          action: ArgAction.Set,
          valueName: 'mode',
          possibleValues: ['8-bit', '24-bit'],
          defaultValue: '24-bit',
          help: 'Type of ANSI colors to be used',
        },
        {
          id: 'database',
          short: 'd',
          long: 'database',
          action: ArgAction.Set,
          valueName: 'path',
          help: 'Path to filetypes database (filetypes.yml)',
        },
      ],
      subcommands: [
        command({
          name: 'generate',
          about: 'Generate a LS_COLORS expression',
          args: [{ ...theme }],
        }),
        command({
          name: 'preview',
          about: 'Preview a given theme',
          args: [{ ...theme }],
        }),
        command({ name: 'themes', about: 'Prints list of available themes' }),
      ],
    }),
    null
  );
}

// The command line interface, as the Rust version declared it with clap.

export const ACTION = {
  set: 'set',
  append: 'append',
  help: 'help',
  version: 'version',
};

const DEFAULT_ORDER = 999;

function option(order, properties) {
  return {
    positional: false,
    index: null,
    short: null,
    long: null,
    valueName: null,
    possibleValues: null,
    defaultValue: null,
    minValues: 1,
    maxValues: 1,
    numValues: 1,
    required: false,
    displayOrder: order,
    ...properties,
  };
}

function positional(properties) {
  return option(DEFAULT_ORDER, { positional: true, index: 1, ...properties });
}

function helpArg() {
  return option(DEFAULT_ORDER, {
    id: 'help',
    short: 'h',
    long: 'help',
    action: ACTION.help,
    help: 'Print help',
    minValues: 0,
    maxValues: 0,
    numValues: 0,
  });
}

function themeArg() {
  return positional({
    id: 'theme',
    action: ACTION.set,
    help: 'Name of the color theme',
  });
}

function command(properties) {
  return {
    about: null,
    args: [],
    subcommands: [],
    subcommandRequired: false,
    inferSubcommands: false,
    disableHelpFlag: false,
    disableHelpSubcommand: true,
    displayOrder: DEFAULT_ORDER,
    version: null,
    maxTermWidth: null,
    ...properties,
  };
}

// The `help` subcommand clap adds itself; it never parses its arguments, but it shows up in the
// command list, in `all_subcommand_names` and with `vivid help help`.
function helpSubcommand() {
  return command({
    name: 'help',
    usageName: 'vivid help',
    about: 'Print this message or the help of the given subcommand(s)',
    disableHelpFlag: true,
    args: [
      positional({
        id: 'subcommand',
        action: ACTION.append,
        valueName: 'COMMAND',
        help: 'Print help for the subcommand(s)',
        minValues: 0,
        maxValues: Number.POSITIVE_INFINITY,
        numValues: null,
      }),
    ],
  });
}

export function buildCommand() {
  const root = rootCommand();
  // `_propagate_subcommand` hands the extensions, among them the maximum width, to subcommands.
  for (const subcommand of root.subcommands) {
    subcommand.maxTermWidth = root.maxTermWidth;
  }
  return root;
}

function rootCommand() {
  return command({
    name: 'vivid',
    usageName: 'vivid',
    binName: 'vivid',
    version: '0.11.1',
    about: 'LS_COLORS manager with multiple themes',
    subcommandRequired: true,
    inferSubcommands: true,
    disableHelpSubcommand: false,
    maxTermWidth: 100,
    args: [
      option(0, {
        id: 'color-mode',
        short: 'm',
        long: 'color-mode',
        action: ACTION.set,
        valueName: 'mode',
        possibleValues: ['8-bit', '24-bit'],
        defaultValue: '24-bit',
        help: 'Type of ANSI colors to be used',
      }),
      option(1, {
        id: 'database',
        short: 'd',
        long: 'database',
        action: ACTION.set,
        valueName: 'path',
        help: 'Path to filetypes database (filetypes.yml)',
      }),
      helpArg(),
      option(DEFAULT_ORDER, {
        id: 'version',
        short: 'V',
        long: 'version',
        action: ACTION.version,
        help: 'Print version',
        minValues: 0,
        maxValues: 0,
        numValues: 0,
      }),
    ],
    subcommands: [
      command({
        name: 'generate',
        usageName: 'vivid generate',
        about: 'Generate a LS_COLORS expression',
        displayOrder: 2,
        args: [themeArg(), helpArg()],
      }),
      command({
        name: 'preview',
        usageName: 'vivid preview',
        about: 'Preview a given theme',
        displayOrder: 3,
        args: [themeArg(), helpArg()],
      }),
      command({
        name: 'themes',
        usageName: 'vivid themes',
        about: 'Prints list of available themes',
        displayOrder: 4,
        args: [helpArg()],
      }),
      helpSubcommand(),
    ],
  });
}

export function takesValue(arg) {
  return arg.maxValues > 0;
}

export function positionals(cmd) {
  return cmd.args.filter((arg) => arg.positional);
}

export function nonPositionals(cmd) {
  return cmd.args.filter((arg) => !arg.positional);
}

export function findArgByLong(cmd, long) {
  return cmd.args.find((arg) => arg.long === long) ?? null;
}

export function findArgByShort(cmd, short) {
  return cmd.args.find((arg) => arg.short === short) ?? null;
}

export function findPositional(cmd, index) {
  return cmd.args.find((arg) => arg.positional && arg.index === index) ?? null;
}

export function findSubcommand(cmd, name) {
  return cmd.subcommands.find((subcommand) => subcommand.name === name) ?? null;
}

export function allSubcommandNames(cmd) {
  return cmd.subcommands.map((subcommand) => subcommand.name);
}

// `Arg::render_arg_val`.
function renderArgValue(arg, required) {
  const minimum = Math.max(arg.minValues, 1);
  const name = arg.valueName ?? arg.id;
  const names = [];
  for (let i = 0; i < minimum; i += 1) {
    names.push(name);
  }

  let rendered = '';
  for (let n = 0; n < names.length; n += 1) {
    const isOptionalValue = arg.minValues === 0;
    const isPastMinimum = arg.minValues <= n;
    const isOptional = arg.positional ? !required || isPastMinimum : !isOptionalValue && isPastMinimum;
    if (n !== 0) {
      rendered += ' ';
    }
    rendered += isOptional ? `[${names[n]}]` : `<${names[n]}>`;
  }

  let extraValues = names.length < arg.maxValues;
  if (arg.positional && arg.action === ACTION.append) {
    extraValues = true;
  }
  return extraValues ? `${rendered}...` : rendered;
}

// `Arg::stylize_arg_suffix`.
export function argSuffix(arg, required) {
  let rendered = '';
  let needClosingBracket = false;
  if (takesValue(arg) && !arg.positional) {
    if (arg.minValues === 0) {
      needClosingBracket = true;
      rendered += ' [';
    } else {
      rendered += ' ';
    }
  }
  if (takesValue(arg) || arg.positional) {
    rendered += renderArgValue(arg, required ?? arg.required);
  }
  if (needClosingBracket) {
    rendered += ']';
  }
  return rendered;
}

// `Arg::stylized`, which is also `impl Display for Arg` when `required` is not given.
export function argToString(arg, required = null) {
  let rendered = '';
  if (arg.long !== null) {
    rendered += `--${arg.long}`;
  } else if (arg.short !== null) {
    rendered += `-${arg.short}`;
  }
  return rendered + argSuffix(arg, required);
}

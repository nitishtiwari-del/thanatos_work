// Port of clap's help and version output.
//
// `Command::write_help_err` ands its `use_long` with `long_help_exists()`, which is false for
// vivid's interface (no long help, no long about, no documented possible values), so `-h` and
// `--help` both render the short form.

import { envString } from '../os.js';
import { argSuffix, argToString, nonPositionals, positionals } from './definition.js';
import { displayWidth, indent, trimStartLines, wrapStyled } from './textwrap.js';
import { createUsage } from './usage.js';

const TAB = '  ';
const TAB_WIDTH = TAB.length;
const NEXT_LINE_INDENT = '        ';
const SHORT_SIZE = 4;
const DEFAULT_TERM_WIDTH = 100;

// `usize::from_str`, which accepts a single leading '+'.
function parseUsize(text) {
  if (text === null || !/^\+?[0-9]+$/.test(text)) {
    return null;
  }
  const value = BigInt(text.startsWith('+') ? text.slice(1) : text);
  return value > 18446744073709551615n ? null : Number(value);
}

// `HelpTemplate::term_w`: the terminal is never a tty here, so `COLUMNS` decides.
export function termWidth(cmd) {
  const columns = parseUsize(envString('COLUMNS'));
  const current = columns ?? DEFAULT_TERM_WIDTH;
  const maximum = cmd.maxTermWidth === null || cmd.maxTermWidth === 0 ? Infinity : cmd.maxTermWidth;
  return Math.min(current, maximum);
}

// `Escape`: values that are empty or hold white space are shown as a Rust debug string.
function escapeValue(value) {
  if (value.length !== 0 && !/\s/u.test(value)) {
    return value;
  }
  return JSON.stringify(value);
}

// `HelpTemplate::spec_vals` for short help.
function specValues(arg) {
  const parts = [];
  if (arg.maxValues > 0 && arg.defaultValue !== null) {
    parts.push(`[default: ${escapeValue(arg.defaultValue)}]`);
  }
  if (arg.possibleValues !== null && arg.possibleValues.length > 0) {
    const values = arg.possibleValues.map((value) => escapeValue(value)).join(', ');
    parts.push(`[possible values: ${values}]`);
  }
  return parts.join(' ');
}

function forcesNextLine(about, specs, longest, width) {
  const helpWidth = displayWidth(about) + displayWidth(specs);
  const taken = longest + TAB_WIDTH * 2;
  return width >= taken && taken / width > 0.4 && helpWidth > width - taken;
}

// `HelpTemplate::help`, for an argument or a subcommand.
function aboutBlock(about, specs, nextLineHelp, longest, width) {
  let rendered = '';
  if (nextLineHelp) {
    rendered += `\n${TAB}${NEXT_LINE_INDENT}`;
  }

  const spaces = nextLineHelp ? TAB.length + NEXT_LINE_INDENT.length : longest + TAB_WIDTH * 2;
  const trailingIndent = ' '.repeat(spaces);

  let help = about;
  if (specs.length !== 0) {
    if (help.length !== 0) {
      help += ' ';
    }
    help += specs;
  }

  const available = Math.max(width - spaces, 0);
  return rendered + indent(wrapStyled(help, available), '', trailingIndent);
}

function optionSortKey(arg) {
  let key;
  if (arg.short !== null) {
    key = arg.short.toLowerCase() + (arg.short >= 'a' && arg.short <= 'z' ? '0' : '1');
  } else if (arg.long !== null) {
    key = arg.long;
  } else {
    key = `{${arg.id}`;
  }
  return [arg.displayOrder, key];
}

function positionalSortKey(arg) {
  return [arg.index ?? 0, ''];
}

function byKey(sortKey) {
  return (left, right) => {
    const [leftOrder, leftName] = sortKey(left);
    const [rightOrder, rightName] = sortKey(right);
    if (leftOrder !== rightOrder) {
      return leftOrder - rightOrder;
    }
    return leftName < rightName ? -1 : leftName > rightName ? 1 : 0;
  };
}

// `HelpTemplate::align_to_about`.
function alignToAbout(arg, nextLineHelp, longest) {
  if (nextLineHelp) {
    return 0;
  }
  if (!arg.positional) {
    const selfLength = displayWidth(argToString(arg)) + SHORT_SIZE;
    const padding = arg.long !== null ? TAB_WIDTH : TAB_WIDTH + 4;
    return longest + padding - selfLength;
  }
  return longest + TAB_WIDTH - displayWidth(argToString(arg));
}

// `HelpTemplate::write_args`.
function writeArgs(args, sortKey, width) {
  let longest = 2;
  for (const arg of args) {
    const argWidth = displayWidth(argToString(arg));
    longest = Math.max(longest, arg.long !== null ? argWidth + SHORT_SIZE : argWidth);
  }

  const sorted = [...args].sort(byKey(sortKey));
  const nextLineHelp = sorted.some((arg) => forcesNextLine(arg.help, specValues(arg), longest, width));

  let rendered = '';
  sorted.forEach((arg, position) => {
    if (position !== 0) {
      rendered += '\n';
    }
    rendered += TAB;
    if (arg.short !== null) {
      rendered += `-${arg.short}`;
    } else if (arg.long !== null) {
      rendered += '    ';
    }
    if (arg.long !== null) {
      if (arg.short !== null) {
        rendered += ', ';
      }
      rendered += `--${arg.long}`;
    }
    rendered += argSuffix(arg, null);
    rendered += ' '.repeat(alignToAbout(arg, nextLineHelp, longest));
    rendered += aboutBlock(arg.help, specValues(arg), nextLineHelp, longest, width);
  });
  return rendered;
}

// `HelpTemplate::write_subcommands`.
function writeSubcommands(cmd, width) {
  let longest = 2;
  for (const subcommand of cmd.subcommands) {
    longest = Math.max(longest, displayWidth(subcommand.name));
  }

  const sorted = [...cmd.subcommands].sort(byKey((subcommand) => [subcommand.displayOrder, subcommand.name]));
  const nextLineHelp = sorted.some((subcommand) => forcesNextLine(subcommand.about, '', longest, width));

  let rendered = '';
  sorted.forEach((subcommand, position) => {
    if (position !== 0) {
      rendered += '\n';
    }
    rendered += TAB + subcommand.name;
    if (!nextLineHelp) {
      rendered += ' '.repeat(longest + TAB_WIDTH - displayWidth(subcommand.name));
    }
    rendered += aboutBlock(subcommand.about, '', nextLineHelp, longest, width);
  });
  return rendered;
}

// `HelpTemplate::write_all_args`.
function writeAllArgs(cmd, width) {
  const positionalArgs = positionals(cmd);
  const optionArgs = nonPositionals(cmd);

  let rendered = '';
  let first = true;

  if (cmd.subcommands.length > 0) {
    first = false;
    rendered += 'Commands:\n';
    rendered += writeSubcommands(cmd, width);
  }
  if (positionalArgs.length > 0) {
    if (!first) {
      rendered += '\n\n';
    }
    first = false;
    rendered += 'Arguments:\n';
    rendered += writeArgs(positionalArgs, positionalSortKey, width);
  }
  if (optionArgs.length > 0) {
    if (!first) {
      rendered += '\n\n';
    }
    rendered += 'Options:\n';
    rendered += writeArgs(optionArgs, optionSortKey, width);
  }
  return rendered;
}

// `write_help` with clap's default template.  Every command of vivid has arguments or
// subcommands, so the template that leaves out the argument list is never used.
export function renderHelp(cmd) {
  const width = termWidth(cmd);
  let rendered = '';
  if (cmd.about !== null) {
    rendered += `${wrapStyled(cmd.about, width)}\n`;
  }
  rendered += `\nUsage: ${createUsage(cmd)}\n\n`;
  rendered += writeAllArgs(cmd, width);
  return `${trimStartLines(rendered).trimEnd()}\n`;
}

// `Command::_render_version`.
export function renderVersion(cmd) {
  return `${cmd.name} ${cmd.version ?? ''}\n`;
}

// `get_help_flag`: every command of vivid either has clap's own help flag or, like the `help`
// subcommand, no help flag and no subcommands to defer to.
export function helpFlag(cmd) {
  return cmd.disableHelpFlag ? null : '--help';
}

// The help pages of clap 4.6.6 (`src/output/help_template.rs`).
//
// vivid defines no long help anywhere, so `use_long` is always false for its
// commands and clap renders the short layout for `-h`, `--help` and `help`.

import { argSuffix, getNonPositionals, getPositionals, takesValue } from './command.js';
import { displayWidth, indentText, trimEnd, wrapText } from './textwrap.js';
import { helpUsage } from './usage.js';

const TAB = '  ';
const TAB_WIDTH = TAB.length;
const SHORT_SIZE = 4;

/** The width help is wrapped to: `COLUMNS` if it is a number, capped at 100. */
export function termWidth(cmd, columns) {
  const isNumber = typeof columns === 'string' && /^\+?[0-9]+$/.test(columns);
  return Math.min(isNumber ? Number(columns) : 100, cmd.maxTermWidth);
}

function optionSortKey(arg) {
  if (arg.short !== undefined) {
    const lower = arg.short.toLowerCase();
    return lower + (arg.short === lower ? '0' : '1');
  }
  if (arg.long !== undefined) return arg.long;
  return `{${arg.id}`;
}

function compareText(a, b) {
  if (a < b) return -1;
  return a > b ? 1 : 0;
}

/** Orders entries like clap's `BTreeMap<(display order, key), _>` does. */
function byDisplayOrder(entries) {
  return entries
    .slice()
    .sort((a, b) => a.order - b.order || compareText(a.key, b.key))
    .map((entry) => entry.value);
}

function specVals(arg) {
  const parts = [];
  if (takesValue(arg) && arg.defaultValue !== undefined) {
    parts.push(`[default: ${arg.defaultValue}]`);
  }
  if (arg.possibleValues !== undefined && arg.possibleValues.length > 0) {
    parts.push(`[possible values: ${arg.possibleValues.join(', ')}]`);
  }
  return parts.join(' ');
}

class HelpWriter {
  constructor(cmd, width) {
    this.cmd = cmd;
    this.width = width;
  }

  /** The complete help page of the command. */
  render() {
    let out = '';
    if (this.cmd.about !== undefined) out += `${wrapText(this.cmd.about, this.width)}\n`;
    out += `\nUsage: ${helpUsage(this.cmd)}\n\n`;
    out += this.allArgs();

    const firstBreak = out.indexOf('\n');
    if (firstBreak >= 0 && out.slice(0, firstBreak + 1).trim().length === 0) {
      out = out.slice(firstBreak + 1);
    }
    return `${trimEnd(out)}\n`;
  }

  allArgs() {
    const positionals = getPositionals(this.cmd);
    const nonPositionals = getNonPositionals(this.cmd);
    const hasSubcommands = this.cmd.subcommands.length > 0;

    const sections = [];
    if (hasSubcommands) sections.push(`Commands:\n${this.subcommands()}`);
    if (positionals.length > 0) {
      const sorted = byDisplayOrder(
        positionals.map((arg) => ({ order: arg.index, key: '', value: arg }))
      );
      sections.push(`Arguments:\n${this.args(sorted)}`);
    }
    if (nonPositionals.length > 0) {
      const sorted = byDisplayOrder(
        nonPositionals.map((arg) => ({
          order: arg.displayOrder,
          key: optionSortKey(arg),
          value: arg,
        }))
      );
      sections.push(`Options:\n${this.args(sorted)}`);
    }
    return sections.join('\n\n');
  }

  args(args) {
    let longest = 2;
    for (const arg of args) {
      const width = displayWidth(argDisplay(arg));
      longest = Math.max(longest, arg.long === undefined ? width : width + SHORT_SIZE);
    }

    const nextLineHelp = args.some((arg) => this.argNextLineHelp(arg, longest));
    return args.map((arg) => this.arg(arg, nextLineHelp, longest)).join('\n');
  }

  arg(arg, nextLineHelp, longest) {
    let out = TAB;
    if (arg.short !== undefined) out += `-${arg.short}`;
    else if (arg.long !== undefined) out += '    ';
    if (arg.long !== undefined) out += `${arg.short === undefined ? '' : ', '}--${arg.long}`;
    out += argSuffix(arg, null);
    out += ' '.repeat(this.padding(arg, nextLineHelp, longest));

    return out + this.help(arg.help ?? '', specVals(arg), nextLineHelp, longest);
  }

  padding(arg, nextLineHelp, longest) {
    if (nextLineHelp) return 0;
    if (!arg.positional) {
      const selfLength = displayWidth(argDisplay(arg)) + SHORT_SIZE;
      const padding = arg.long === undefined ? TAB_WIDTH + 4 : TAB_WIDTH;
      return longest + padding - selfLength;
    }
    return longest + TAB_WIDTH - displayWidth(argDisplay(arg));
  }

  help(about, extra, nextLineHelp, longest) {
    let out = '';
    if (nextLineHelp) out += `\n${TAB}${NEXT_LINE_INDENT}`;

    const spaces = nextLineHelp ? TAB_WIDTH + NEXT_LINE_INDENT.length : longest + TAB_WIDTH * 2;
    const trailingIndent = ' '.repeat(spaces);

    let text = about;
    if (extra.length > 0) text += text.length > 0 ? ` ${extra}` : extra;

    const available = Math.max(0, this.width - spaces);
    return out + indentText(wrapText(text, available), '', trailingIndent);
  }

  argNextLineHelp(arg, longest) {
    const helpWidth = displayWidth(arg.help ?? '') + displayWidth(specVals(arg));
    const taken = longest + TAB_WIDTH * 2;
    return this.width >= taken && taken / this.width > 0.4 && helpWidth > this.width - taken;
  }

  subcommands() {
    const subcommands = byDisplayOrder(
      this.cmd.subcommands.map((sub) => ({ order: sub.displayOrder, key: sub.name, value: sub }))
    );

    let longest = 2;
    for (const sub of subcommands) longest = Math.max(longest, displayWidth(sub.name));

    const nextLineHelp = subcommands.some((sub) => this.subcommandNextLineHelp(sub, longest));

    return subcommands
      .map((sub) => {
        let out = TAB + sub.name;
        if (!nextLineHelp) out += ' '.repeat(longest + TAB_WIDTH - displayWidth(sub.name));
        return out + this.help(sub.about ?? '', '', nextLineHelp, longest);
      })
      .join('\n');
  }

  subcommandNextLineHelp(sub, longest) {
    const helpWidth = displayWidth(sub.about ?? '');
    const taken = longest + TAB_WIDTH * 2;
    return this.width >= taken && taken / this.width > 0.4 && helpWidth > this.width - taken;
  }
}

const NEXT_LINE_INDENT = '        ';

function argDisplay(arg) {
  if (arg.long !== undefined) return `--${arg.long}${argSuffix(arg, null)}`;
  if (arg.short !== undefined) return `-${arg.short}${argSuffix(arg, null)}`;
  return argSuffix(arg, null);
}

/** The help page of a command, as `-h`, `--help` and `help` print it. */
export function renderHelp(cmd, columns) {
  return new HelpWriter(cmd, termWidth(cmd, columns)).render();
}

/** The version message of a command, as `-V` and `--version` print it. */
export function renderVersion(cmd) {
  return `${cmd.name} ${cmd.version}\n`;
}

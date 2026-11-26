// Port of clap's help output (output/help_template.rs), with colors disabled
// and `unicode-width` disabled (each character is one column wide).

import {
  displayWidth,
  indentStyled,
  replaceNewlineVar,
  wrapStyled,
  wrapText,
} from './textwrap.js';
import { createUsageNoTitle } from './usage.js';

const TAB = '  ';
const TAB_WIDTH = TAB.length; // 2
const SHORT_SIZE = 4;
const NEXT_LINE_INDENT = '        ';

// `write_help` (output/help.rs): render and clean up.
export function writeHelp(cmd, useLong) {
  const styled = renderHelp(cmd, useLong);
  // Remove any lines from unused sections, then any trailing whitespace.
  let s = trimStartLines(styled);
  s = s.replace(/[\t\n\x0b\x0c\r\x20\x85\xa0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+$/u, '');
  return `${s}\n`;
}

function trimStartLines(s) {
  const pos = s.indexOf('\n');
  if (pos !== -1) {
    const leading = s.slice(0, pos + 1);
    if (leading.trim() === '') {
      return s.slice(pos + 1);
    }
  }
  return s;
}

// `AutoHelp::write_help`: pick the template and render it.
function renderHelp(cmd, useLong) {
  const pos = cmd.getPositionals().length > 0;
  const nonPos = cmd.getNonPositionals().length > 0;
  const subcmds = cmd.hasVisibleSubcommands();

  const template = pos || nonPos || subcmds
    ? '{before-help}{about-with-newline}\n{usage-heading} {usage}\n\n{all-args}{after-help}'
    : '{before-help}{about-with-newline}\n{usage-heading} {usage}{after-help}';

  return writeTemplatedHelp(cmd, template, useLong);
}

// `HelpTemplate::write_templated_help`
function writeTemplatedHelp(cmd, template, useLong) {
  let out = '';
  const parts = template.split('{');
  out += parts[0];
  for (let i = 1; i < parts.length; i += 1) {
    const part = parts[i];
    const brace = part.indexOf('}');
    if (brace === -1) {
      continue;
    }
    const tag = part.slice(0, brace);
    const rest = part.slice(brace + 1);
    switch (tag) {
      case 'name':
        out += wrapText(cmd.getDisplayNameFallback(), termW(cmd));
        break;
      case 'version':
        out += wrapText(cmd.version ?? '', termW(cmd));
        break;
      case 'about':
        out += writeAbout(cmd, useLong, false, false);
        break;
      case 'about-with-newline':
        out += writeAbout(cmd, useLong, false, true);
        break;
      case 'usage-heading':
        out += 'Usage:';
        break;
      case 'before-help':
        out += writeBeforeAfterHelp(cmd, cmd.beforeHelp);
        break;
      case 'after-help':
        out += writeBeforeAfterHelp(cmd, cmd.afterHelp);
        break;
      case 'usage':
        out += createUsageNoTitle(cmd, []) ?? '';
        break;
      case 'all-args':
        out += writeAllArgs(cmd, useLong);
        break;
      default:
        out += `{${tag}}`;
        break;
    }
    out += rest;
  }
  return out;
}

// `HelpTemplate::write_before_help` / `write_after_help` (vivid sets
// neither, so this writes nothing).
function writeBeforeAfterHelp(cmd, text) {
  if (text === null || text === undefined) {
    return '';
  }
  const out = wrapStyled(replaceNewlineVar(text), termW(cmd));
  return out.length > 0 ? `${out}\n` : out;
}

// `HelpTemplate::write_about`
function writeAbout(cmd, useLong, beforeNewLine, afterNewLine) {
  const about = useLong ? (cmd.longAbout ?? cmd.about) : cmd.about;
  let out = '';
  if (about !== null) {
    if (beforeNewLine) {
      out += '\n';
    }
    out += wrapStyled(replaceNewlineVar(about), termW(cmd));
    if (afterNewLine) {
      out += '\n';
    }
  }
  return out;
}

// `HelpTemplate::write_all_args`
function writeAllArgs(cmd, useLong) {
  const header = '';
  const pos = cmd.getPositionals().filter((a) => shouldShowArg(useLong, a));
  const nonPos = cmd.getNonPositionals().filter((a) => shouldShowArg(useLong, a));
  const subcmds = cmd.hasVisibleSubcommands();

  let out = '';
  let first = true;

  if (subcmds) {
    if (!first) {
      out += '\n\n';
    }
    first = false;
    out += `${header}Commands:${header}\n`;
    out += writeSubcommands(cmd);
  }

  if (pos.length > 0) {
    if (!first) {
      out += '\n\n';
    }
    first = false;
    out += `${header}Arguments:${header}\n`;
    out += writeArgsHelp(cmd, pos, useLong, positionalSortKey);
  }

  if (nonPos.length > 0) {
    if (!first) {
      out += '\n\n';
    }
    first = false;
    out += `${header}Options:${header}\n`;
    out += writeArgsHelp(cmd, nonPos, useLong, optionSortKey);
  }

  return out;
}

function shouldShowArg(useLong, arg) {
  if (arg.hide) {
    return false;
  }
  // vivid sets none of `hide_long_help`/`hide_short_help`/`next_line_help`,
  // so both help variants show every non-hidden argument.
  return true;
}

function positionalSortKey(arg) {
  return [arg.index ?? 0, ''];
}

function optionSortKey(arg) {
  let key;
  if (arg.short !== null) {
    key = arg.short.toLowerCase();
    key += arg.short === arg.short.toLowerCase() ? '0' : '1';
  } else if (arg.long !== null) {
    key = arg.long;
  } else {
    key = `{${arg.id}`;
  }
  return [arg.displayOrder ?? 999, key];
}

// `BTreeMap` iteration order for `(usize, String)` keys.
function compareKeys(a, b) {
  if (a[0] !== b[0]) {
    return a[0] < b[0] ? -1 : 1;
  }
  return a[1] < b[1] ? -1 : (a[1] > b[1] ? 1 : 0);
}

// `HelpTemplate::write_args`
function writeArgsHelp(cmd, args, useLong, sortKey) {
  let longest = 2;
  const ordV = new Map();
  for (const arg of args) {
    if (!shouldShowArg(useLong, arg)) {
      continue;
    }
    const width = displayWidth(arg.toString());
    const actualWidth = arg.long !== null ? width + SHORT_SIZE : width;
    longest = Math.max(longest, actualWidth);
    ordV.set(sortKey(arg), arg);
  }

  const sorted = [...ordV.keys()].sort(compareKeys).map((k) => ordV.get(k));
  const nextLineHelp = willArgsWrap(cmd, args, longest, useLong);

  let out = '';
  for (let i = 0; i < sorted.length; i += 1) {
    if (i !== 0) {
      out += '\n';
      if (nextLineHelp && useLong) {
        out += '\n';
      }
    }
    out += writeArg(cmd, sorted[i], useLong, nextLineHelp, longest);
  }
  return out;
}

function willArgsWrap(cmd, args, longest, useLong) {
  return args
    .filter((arg) => shouldShowArg(useLong, arg))
    .some((arg) => argNextLineHelp(cmd, arg, specVals(arg), longest, useLong));
}

// `HelpTemplate::arg_next_line_help`
function argNextLineHelp(cmd, arg, specValsStr, longest, useLong) {
  if (useLong) {
    return true;
  }
  const h = arg.help ?? arg.longHelp ?? '';
  const hW = displayWidth(h) + displayWidth(specValsStr);
  const taken = longest + TAB_WIDTH * 2;
  const width = termW(cmd);
  return width >= taken && (taken / width) > 0.40 && hW > (width - taken);
}

// `HelpTemplate::write_arg`
function writeArg(cmd, arg, useLong, nextLineHelp, longest) {
  const specValsStr = specVals(arg, useLong);

  let out = TAB;
  // short()
  if (arg.short !== null) {
    out += `-${arg.short}`;
  } else if (arg.long !== null) {
    out += '    ';
  }
  // long()
  if (arg.long !== null) {
    if (arg.short !== null) {
      out += ', ';
    }
    out += `--${arg.long}`;
  }
  out += arg.stylizedArgSuffix(null);

  // align_to_about()
  let padding;
  if (useLong || nextLineHelp) {
    padding = 0;
  } else if (!arg.isPositional()) {
    const selfLen = displayWidth(arg.toString()) + SHORT_SIZE;
    const pad = arg.long !== null ? TAB_WIDTH : TAB_WIDTH + 4;
    padding = longest + pad - selfLen;
  } else {
    const selfLen = displayWidth(arg.toString());
    padding = longest + TAB_WIDTH - selfLen;
  }
  out += ' '.repeat(padding);

  const about = useLong ? (arg.longHelp ?? arg.help ?? '') : (arg.help ?? arg.longHelp ?? '');

  out += help(cmd, arg, about, specValsStr, nextLineHelp, longest, useLong);
  return out;
}

// `HelpTemplate::help`
function help(cmd, arg, about, specValsStr, nextLineHelp, longest, useLong) {
  let out = '';
  if (nextLineHelp) {
    out += '\n';
    out += TAB;
    out += NEXT_LINE_INDENT;
  }

  const spaces = nextLineHelp ? TAB.length + NEXT_LINE_INDENT.length : longest + TAB_WIDTH * 2;
  const trailingIndent = ' '.repeat(spaces);

  let helpText = about;
  let helpIsEmpty = helpText === '';
  helpText = replaceNewlineVar(helpText);

  const nextLineSpecs = useLong && arg !== null;
  if (specValsStr !== '' && !nextLineSpecs) {
    if (!helpIsEmpty) {
      helpText += ' ';
    }
    helpText += specValsStr;
    helpIsEmpty = helpText === '';
  }

  const availChars = Math.max(0, termW(cmd) - spaces);
  helpText = wrapStyled(helpText, availChars);
  helpText = indentStyled('', helpText, trailingIndent);
  out += helpText;

  return out;
}

// `HelpTemplate::spec_vals`
function specVals(arg, useLong) {
  const specValsList = [];
  if (arg.takesValue() && arg.defaultValues.length > 0) {
    const dvs = arg.defaultValues.map((dv) => escapeValue(dv)).join(' ');
    specValsList.push(`[default: ${dvs}]`);
  }

  if (arg.possibleValues.length > 0) {
    const pvs = arg.possibleValues
      .filter((pv) => !pv.hide)
      .map((pv) => escapeValue(pv.name))
      .join(', ');
    if (pvs !== '') {
      specValsList.push(`[possible values: ${pvs}]`);
    }
  }
  const connector = useLong ? '\n' : ' ';
  return specValsList.join(connector);
}

// `util::Escape`: `str` Debug formatting (quoted with escapes) when the value
// is empty or contains whitespace, plain otherwise.
const WHITESPACE_RE = /[\t\n\x0b\x0c\r\x20\x85\xa0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/u;

function escapeValue(value) {
  if (value === '' || WHITESPACE_RE.test(value)) {
    return debugQuote(value);
  }
  return value;
}

function debugQuote(s) {
  let out = '"';
  for (const ch of s) {
    const code = ch.codePointAt(0);
    if (ch === '"') {
      out += '\\"';
    } else if (ch === '\\') {
      out += '\\\\';
    } else if (ch === '\n') {
      out += '\\n';
    } else if (ch === '\r') {
      out += '\\r';
    } else if (ch === '\t') {
      out += '\\t';
    } else if (code < 0x20 || code === 0x7f) {
      out += `\\u{${code.toString(16)}}`;
    } else {
      out += ch;
    }
  }
  return `${out}"`;
}

// `HelpTemplate::write_subcommands`
function writeSubcommands(cmd) {
  let longest = 2;
  const ordV = new Map();
  for (const subcommand of cmd.subcommands) {
    if (subcommand.hide) {
      continue;
    }
    const styled = subcommand.name;
    longest = Math.max(longest, displayWidth(styled));
    ordV.set([subcommand.displayOrder ?? 999, styled], { styled, subcommand });
  }

  const sorted = [...ordV.keys()].sort(compareKeys).map((k) => ordV.get(k));
  const nextLineHelp = willSubcommandsWrap(cmd, longest);

  let out = '';
  for (let i = 0; i < sorted.length; i += 1) {
    if (0 < i) {
      out += '\n';
    }
    out += writeSubcommand(cmd, sorted[i].styled, sorted[i].subcommand, nextLineHelp, longest);
  }
  return out;
}

function willSubcommandsWrap(cmd, longest) {
  return cmd.subcommands
    .filter((sc) => !sc.hide)
    .some((sc) => subcommandNextLineHelp(cmd, sc, scSpecVals(sc), longest));
}

function subcommandNextLineHelp(cmd, sc, specValsStr, longest) {
  const h = sc.about ?? sc.longAbout ?? '';
  const hW = displayWidth(h) + displayWidth(specValsStr);
  const taken = longest + TAB_WIDTH * 2;
  const width = termW(cmd);
  return width >= taken && (taken / width) > 0.40 && hW > (width - taken);
}

function scSpecVals() {
  return '';
}

// `HelpTemplate::write_subcommand` + `subcmd`
function writeSubcommand(cmd, scStr, subcommand, nextLineHelp, longest) {
  const specValsStr = scSpecVals(subcommand);
  const about = subcommand.about ?? subcommand.longAbout ?? '';

  let out = TAB;
  out += scStr;
  if (!nextLineHelp) {
    const width = displayWidth(scStr);
    const padding = longest + TAB_WIDTH - width;
    out += ' '.repeat(padding);
  }

  out += help(cmd, null, about, specValsStr, nextLineHelp, longest, false);
  return out;
}

// `HelpTemplate::term_w`: terminal width capped at `max_term_width`; when the
// terminal width is unknown, 100 columns are assumed.
export function termW(cmd) {
  const currentWidth = dimensions() ?? 100;
  const maxWidth = cmd.maxTermWidth;
  if (maxWidth === null || maxWidth === 0) {
    return currentWidth;
  }
  return Math.min(currentWidth, maxWidth);
}

// `HelpTemplate::dimensions`: the terminal size, or `COLUMNS`, or none.
function dimensions() {
  // `terminal_size::terminal_size()` looks at stdout.
  if (process.stdout.isTTY) {
    const ttyColumns = process.stdout.columns;
    if (ttyColumns !== undefined && ttyColumns > 0) {
      return ttyColumns;
    }
  }
  const columns = process.env.COLUMNS;
  if (columns !== undefined) {
    const parsed = parseUsize(columns);
    if (parsed !== null) {
      return parsed;
    }
  }
  return null;
}

// `parse_env`: `usize::from_str` accepts an optional `+` and decimal digits,
// and fails on overflow.
function parseUsize(s) {
  if (!/^\+?\d+$/.test(s)) {
    return null;
  }
  const digits = s.replace(/^\+/, '');
  const trimmed = digits.replace(/^0+/, '');
  if (trimmed.length > 20) {
    return null;
  }
  const value = BigInt(trimmed === '' ? '0' : trimmed);
  if (value > 18446744073709551615n) {
    return null;
  }
  if (value > 9007199254740991n) {
    // Beyond `Number.MAX_SAFE_INTEGER`; such a width disables wrapping.
    return 9007199254740992;
  }
  return Number(value);
}

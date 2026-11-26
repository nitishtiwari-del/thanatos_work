// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The help renderer of the command-line library.
 *
 * The layout follows the library's default template:
 *
 *     {about-with-newline}
 *     {usage-heading} {usage}
 *
 *     {all-args}
 *
 * where `{all-args}` lists the subcommands, then the positional arguments, then
 * the options, each in its own section.
 */

import { displayWidth, indentLines, trimEnd, wrapText } from './textwrap.js';
import { Styles } from './styles.js';
import { helpUsage } from './usage.js';

/** The indentation unit used throughout the help output. */
const TAB_WIDTH = 2;

/** The indentation of help text that is printed on its own line. */
const NEXT_LINE_INDENT = 10;

/** The fallback terminal width when none can be determined. */
const DEFAULT_TERM_WIDTH = 100;

/**
 * The width help output is wrapped to.
 *
 * @param {import('./command.js').Command} cmd
 * @param {Record<string, string|undefined>} env
 * @returns {number}
 */
export function termWidth(cmd, env) {
  const columns = env.COLUMNS;
  let currentWidth = DEFAULT_TERM_WIDTH;
  if (columns !== undefined && /^\+?[0-9]+$/.test(columns)) {
    const parsed = Number(columns);
    if (Number.isSafeInteger(parsed)) {
      currentWidth = parsed;
    }
  }
  const maxWidth =
    cmd.maxTermWidthValue === null || cmd.maxTermWidthValue === 0
      ? Number.MAX_SAFE_INTEGER
      : cmd.maxTermWidthValue;
  return Math.min(currentWidth, maxWidth);
}

/**
 * The `[default: …]` and `[possible values: …]` annotations of an argument.
 *
 * @param {import('./arg.js').Arg} arg
 * @param {boolean} useLong
 * @returns {string}
 */
function specVals(arg, useLong) {
  /** @type {string[]} */
  const parts = [];

  if (arg.takesValue() && arg.defaultValueText !== null && !arg.hidesDefaultValue) {
    parts.push(`[default: ${arg.defaultValueText}]`);
  }
  if (arg.possibleValues !== null && !arg.hidesPossibleValues) {
    parts.push(`[possible values: ${arg.possibleValues.join(', ')}]`);
  }

  return parts.join(useLong ? '\n' : ' ');
}

/**
 * Whether the help of an entry has to be printed on its own line.
 *
 * @param {string} about
 * @param {string} spec
 * @param {number} longest
 * @param {number} width
 * @param {boolean} useLong
 * @returns {boolean}
 */
function nextLineHelp(about, spec, longest, width, useLong) {
  if (useLong) {
    return true;
  }
  const helpWidth = displayWidth(about) + displayWidth(spec);
  const taken = longest + TAB_WIDTH * 2;
  return width >= taken && taken / width > 0.4 && helpWidth > width - taken;
}

/**
 * Render a help text block, either aligned behind the entry or on the lines
 * that follow it.
 *
 * @param {string} about
 * @param {string} spec
 * @param {boolean} onNextLine
 * @param {number} longest
 * @param {number} width
 * @param {boolean} useLong
 * @returns {string}
 */
function renderHelpText(about, spec, onNextLine, longest, width, useLong) {
  let help = about;
  if (spec !== '') {
    if (help !== '') {
      help += useLong ? '\n\n' : ' ';
    }
    help += spec;
  }
  help = trimEnd(help);

  const spaces = onNextLine ? NEXT_LINE_INDENT : longest + TAB_WIDTH * 2;
  const available = Math.max(0, width - spaces);
  return indentLines(wrapText(help, available), ' '.repeat(spaces));
}

/**
 * @typedef {object} Entry
 * @property {string} spec the specification, without styling, for measuring
 * @property {string} styledSpec the specification as it is printed
 * @property {string} about the help text
 * @property {string} annotations the `[default: …]` and `[possible values: …]`
 *   suffixes
 */

/**
 * Lay out a section of entries: an aligned specification followed by its help.
 *
 * @param {Entry[]} entries
 * @param {boolean} useLong
 * @param {number} width
 * @returns {string}
 */
function writeEntries(entries, useLong, width) {
  // The shortest an entry can legally be is 2 (i.e. `-x`).
  let longest = 2;
  for (const entry of entries) {
    longest = Math.max(longest, displayWidth(entry.spec));
  }

  const onNextLine = entries.some((entry) =>
    nextLineHelp(entry.about, entry.annotations, longest, width, useLong),
  );

  const lines = entries.map((entry) => {
    let line = ' '.repeat(TAB_WIDTH) + entry.styledSpec;
    if (onNextLine) {
      line += `\n${' '.repeat(NEXT_LINE_INDENT)}`;
    } else {
      line += ' '.repeat(longest + TAB_WIDTH - displayWidth(entry.spec));
    }
    return (
      line +
      renderHelpText(entry.about, entry.annotations, onNextLine, longest, width, useLong)
    );
  });

  return lines.join(onNextLine && useLong ? '\n\n' : '\n');
}

/**
 * Render the specification of an argument the way it appears in the list of
 * arguments of a help page, where a missing short flag is padded out.
 *
 * @param {import('./arg.js').Arg} arg
 * @param {Styles} styles
 * @returns {string}
 */
function argSpec(arg, styles) {
  if (arg.isPositional()) {
    return styles.placeholder(arg.stylized());
  }
  let spec = '';
  if (arg.shortName !== null) {
    spec += styles.literal(`-${arg.shortName}`);
  } else if (arg.longName !== null) {
    spec += '    ';
  }
  if (arg.longName !== null) {
    if (arg.shortName !== null) {
      spec += ', ';
    }
    spec += styles.literal(`--${arg.longName}`);
  }
  if (arg.takesValue()) {
    spec += ` ${styles.placeholder(`<${arg.placeholder()}>`)}`;
  }
  return spec;
}

/**
 * The key an option is sorted by: short flags first in case insensitive order,
 * then long-only flags by name.
 *
 * @param {import('./arg.js').Arg} arg
 * @returns {string}
 */
function optionSortKey(arg) {
  if (arg.shortName !== null) {
    const lower = arg.shortName.toLowerCase();
    return lower + (arg.shortName === lower ? '0' : '1');
  }
  if (arg.longName !== null) {
    return arg.longName;
  }
  return `{${arg.id}`;
}

/**
 * Render the help page of a command.
 *
 * @param {import('./command.js').Command} cmd
 * @param {boolean} useLong
 * @param {Record<string, string|undefined>} env
 * @param {Styles} [styles]
 * @returns {string}
 */
export function renderHelp(cmd, useLong, env, styles = Styles.plain()) {
  const width = termWidth(cmd, env);

  /** @type {string[]} */
  const out = [];

  const about = useLong ? (cmd.longAboutText ?? cmd.aboutText) : cmd.aboutText;
  if (about !== null) {
    out.push(`${wrapText(about, width)}\n`);
  }

  out.push(`\n${styles.header('Usage:')} ${helpUsage(cmd, styles)}\n\n`);

  /** @type {string[]} */
  const sections = [];

  if (cmd.hasVisibleSubcommands()) {
    const subcommands = [...cmd.subcommands].sort((a, b) =>
      a.name < b.name ? -1 : a.name > b.name ? 1 : 0,
    );
    const entries = subcommands.map((sub) => ({
      spec: sub.name,
      styledSpec: styles.literal(sub.name),
      about: sub.aboutText ?? '',
      annotations: '',
    }));
    sections.push(`${styles.header('Commands:')}\n${writeEntries(entries, useLong, width)}`);
  }

  const positionals = cmd.positionals().filter((arg) => !arg.isHidden);
  if (positionals.length > 0) {
    sections.push(
      `${styles.header('Arguments:')}\n${writeEntries(
        positionals.map((arg) => argEntry(arg, useLong, styles)),
        useLong,
        width,
      )}`,
    );
  }

  const options = cmd.nonPositionals().filter((arg) => !arg.isHidden);
  if (options.length > 0) {
    const sorted = [...options].sort((a, b) => {
      const orderDiff = a.effectiveDisplayOrder() - b.effectiveDisplayOrder();
      if (orderDiff !== 0) {
        return orderDiff;
      }
      const keyA = optionSortKey(a);
      const keyB = optionSortKey(b);
      return keyA < keyB ? -1 : keyA > keyB ? 1 : 0;
    });
    sections.push(
      `${styles.header('Options:')}\n${writeEntries(
        sorted.map((arg) => argEntry(arg, useLong, styles)),
        useLong,
        width,
      )}`,
    );
  }

  out.push(sections.join('\n\n'));

  // Remove any extra lines because we over-planned.
  return `${trimEnd(out.join(''))}\n`;
}

/**
 * @param {import('./arg.js').Arg} arg
 * @param {boolean} useLong
 * @param {Styles} styles
 * @returns {Entry}
 */
function argEntry(arg, useLong, styles) {
  return {
    spec: argSpec(arg, Styles.plain()),
    styledSpec: argSpec(arg, styles),
    about: arg.aboutText(useLong),
    annotations: specVals(arg, useLong),
  };
}

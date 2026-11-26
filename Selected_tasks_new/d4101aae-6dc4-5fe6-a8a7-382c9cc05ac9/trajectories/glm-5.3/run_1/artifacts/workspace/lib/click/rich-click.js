/**
 * rich-click 1.9.9 help and error rendering: usage lines, help text
 * paragraphs, the Options and Commands panels, the "Try ... for help"
 * suggestion and the Error panel, byte-compatible with the original output.
 */

const { Text, cellLen } = require("../rich/text.js");
const { Console, ConsoleOptions, Measurement, Padding, renderToLines } = require("../rich/renderables.js");
const { Panel, BOXES } = require("../rich/panel.js");
const { Table, Column } = require("../rich/table.js");
const { Align, Columns, Renderables } = require("../rich/misc.js");
const { Exit } = require("./core.js");
const { setCellSize } = require("../rich/cells.js");

/**
 * The resolved rich-click theme (default-box) with the values the formatter
 * uses. Styles are irrelevant without colour, so only layout-affecting values
 * are kept.
 */
const CONFIG = {
  optionsTableColumnTypes: ["required", "opt_long", "opt_short", "metavar", "help"],
  commandsTableColumnTypes: ["name", "aliases", "help"],
  optionsTableHelpSections: ["help", "deprecated", "envvar", "default", "required"],
  commandsTableHelpSections: ["help", "deprecated"],
  optionsPanelTitle: "Options",
  commandsPanelTitle: "Commands",
  argumentsPanelTitle: "Arguments",
  errorsPanelTitle: "Error",
  panelTitleString: "{}",
  panelTitlePadding: 1,
  paddingUsage: 1,
  paddingHelptext: [0, 1, 1, 1],
  paddingHelptextFirstLine: 0,
  paddingEpilog: 1,
  paddingErrorsPanel: [0, 0, 1, 0],
  paddingErrorsSuggestion: [0, 1, 0, 1],
  paddingHeaderText: [1, 1, 0, 1],
  delimiterComma: ",",
  delimiterSlash: "/",
  appendMetavarsHelpString: "({})",
  rangeString: "[{}]",
  envvarString: "[env var: {}]",
  defaultString: "\\[default: {}]",
  requiredLongString: "\\[required]",
  requiredShortString: "*",
  commandsTableColumnWidthRatio: [null, null],
  optionsTableExpand: true,
  commandsTableExpand: true,
  showArguments: null,
  groupArgumentsOptions: false,
  useClickShortHelp: false,
  headerText: null,
  footerText: null,
  errorsSuggestion: null,
  errorsEpilogue: null,
  textParagraphLinebreaks: null,
  alignErrorsPanel: "left",
};

let terminalWidthCache = undefined;

/**
 * The default width from the `TERMINAL_WIDTH` environment variable, like
 * rich_click's `terminal_width_default`. Evaluated once per process.
 *
 * @returns {number|null} The width, or null when unset or not an integer.
 */
function terminalWidthDefault() {
  if (terminalWidthCache !== undefined) return terminalWidthCache;
  const width = process.env.TERMINAL_WIDTH;
  let result = null;
  if (width) {
    const parsed = parseIntStrict(width);
    if (parsed !== null) {
      result = parsed;
    } else {
      process.stderr.write(
        "/opt/bmv-original/lib/python3.12/site-packages/rich_click/rich_click.py:104: " +
          "UserWarning: Environment variable `TERMINAL_WIDTH` cannot be cast to an integer.\n" +
          "  WIDTH: Optional[int] = terminal_width_default()\n" +
          "/opt/bmv-original/lib/python3.12/site-packages/rich_click/rich_click.py:105: " +
          "UserWarning: Environment variable `TERMINAL_WIDTH` cannot be cast to an integer.\n" +
          "  MAX_WIDTH: Optional[int] = terminal_width_default()\n",
      );
    }
  }
  terminalWidthCache = result;
  return result;
}

/**
 * Parse a string as a Python `int` literal, or return null when invalid.
 *
 * @param {string} value The value to parse.
 * @returns {number|null} The integer, or null.
 */
function parseIntStrict(value) {
  const text = value.replace(/^\s+|\s+$/g, "");
  if (text === "") return null;
  const match = /^([+-]?)(\d[\d_]*)$/.exec(text);
  if (!match) return null;
  let digits = "";
  for (const ch of match[2]) {
    if (!/[0-9]/.test(ch)) return null;
    digits += ch;
  }
  const result = parseInt(digits, 10);
  return match[1] === "-" ? -result : result;
}

/**
 * A help formatter that renders to an in-memory console.
 */
class RichHelpFormatter {
  /**
   * @param {object} [opts] Options.
   * @param {number|null} [opts.width] An explicit console width.
   */
  constructor({ width = null } = {}) {
    this.console = new Console({ width: width !== null ? width : terminalWidthDefault() });
    /** @type {Array<string>} */
    this.lines = [];
  }

  /**
   * Write a renderable, appending its lines to the output.
   *
   * @param {object|string} renderable The renderable.
   */
  write(renderable) {
    this.lines.push(...this.console.renderLines(renderable, null, false));
  }

  /**
   * The rendered output, one line per entry.
   *
   * @returns {Array<string>} The lines.
   */
  getLines() {
    return this.lines;
  }

  /**
   * The rendered output.
   *
   * @returns {string} The output text.
   */
  getValue() {
    return this.lines.map((l) => `${l}\n`).join("");
  }
}

/**
 * Render a help text string like the formatter's `rich_text` (plain text).
 *
 * @param {string} text The text.
 * @returns {Text} The text renderable.
 */
function richText(text) {
  return new Text(cleanDoc(text));
}

/**
 * Python's inspect.cleandoc: dedent, remove leading/trailing blank lines.
 *
 * @param {string} doc The document.
 * @returns {string} The cleaned document.
 */
function cleanDoc(doc) {
  if (!doc) return "";
  const lines = doc.split("\n");
  let margin = null;
  for (let i = 1; i < lines.length; i += 1) {
    const line = lines[i];
    if (line.trim() === "") continue;
    const match = /^[ \t]*/.exec(line)[0];
    if (margin === null) margin = match;
    else {
      for (let j = 0; j < Math.min(margin.length, match.length); j += 1) {
        if (margin[j] !== match[j]) {
          margin = margin.slice(0, j);
          break;
        }
      }
    }
  }
  if (margin !== null && margin.length) {
    lines[0] = lines[0].startsWith(margin) ? lines[0].slice(margin.length) : lines[0];
    for (let i = 1; i < lines.length; i += 1) {
      lines[i] = lines[i].startsWith(margin) ? lines[i].slice(margin.length) : lines[i];
    }
  }
  let start = 0;
  let end = lines.length;
  while (start < end && lines[start].trim() === "") start += 1;
  while (end > start && lines[end - 1].trim() === "") end -= 1;
  return lines.slice(start, end).join("\n");
}

/**
 * Build the usage renderable.
 *
 * @param {Context} ctx The context.
 * @param {RichHelpFormatter} formatter The formatter.
 */
function writeUsage(ctx, formatter) {
  const prog = ctx.commandPath;
  const args = ctx.command.collectUsagePieces(ctx).join(" ");
  const prefix = "Usage:";
  formatter.write(
    new Padding(
      new Columns([new Text(prefix), new Text(prog), new Text(args)]),
      CONFIG.paddingUsage,
    ),
  );
}

/**
 * Build the command help text (first paragraph and remaining paragraphs).
 *
 * @param {object} command The command.
 * @param {Context} ctx The context.
 * @param {RichHelpFormatter} formatter The formatter.
 */
function writeHelpText(command, ctx, formatter) {
  if (command.help || command.deprecated || command.aliases) {
    formatter.write(
      new Padding(new Align(getHelpTextGroup(command, formatter), "left", false), CONFIG.paddingHelptext),
    );
  }
}

/**
 * Split a command's help into the rendered first paragraph and the rest.
 *
 * @param {object} command The command.
 * @param {RichHelpFormatter} formatter The formatter.
 * @returns {Array<object>} The help text renderables.
 */
function getHelpTextGroup(command, formatter) {
  /** @type {Array<object>} */
  const result = [];
  let helpText = cleanDoc(command.help || "");
  helpText = helpText.split("\f")[0];

  const firstLine = helpText.split("\n\n")[0];
  const firstLineText = firstLine.startsWith("\b") ? firstLine : firstLine.replace(/\n/g, " ");
  result.push(new Padding(richText(firstLineText.trim()), CONFIG.paddingHelptextFirstLine));

  const remainingParagraphs = helpText.split("\n\n").slice(1);
  const lb = CONFIG.textParagraphLinebreaks ?? "\n";

  if (remainingParagraphs.length > 0) {
    /** @type {Array<string>} */
    const buf = [];
    for (const para of remainingParagraphs) {
      if (para.startsWith("\b")) {
        buf.push(`${para.replace(/^[ \t\b\n]+/, "").replace(/[ \t\b\n]+$/, "")}\n`);
        buf.push(lb);
      } else {
        let continuation = false;
        let list = false;
        let first = true;
        for (const p of para.split("\n")) {
          if (p.startsWith("* ") || p.startsWith("- ")) {
            continuation = false;
            if (!first) buf.push("\n");
            list = true;
            buf.push(p);
          } else if (list && p.startsWith("  ")) {
            buf.push(" ");
            buf.push(p.replace(/^\s+/, ""));
          } else if (p.startsWith("    ") || p.startsWith("> ")) {
            continuation = false;
            list = false;
            if (!first) buf.push("\n");
            buf.push(p);
          } else if (continuation) {
            buf.push(" ");
            buf.push(p);
          } else {
            list = false;
            buf.push(p);
            continuation = true;
          }
          first = false;
        }
      }
      buf.push(lb);
    }
    const remainingLines = buf.join("");
    result.push(richText(remainingLines));
  }
  if (command.aliases) {
    result.push(richText(`Aliases: ${command.aliases.join(", ")}`));
  }
  return result;
}

/**
 * Build a parameter's help sections (help, deprecated, envvar, default, required).
 *
 * @param {object} param The parameter.
 * @param {Context} ctx The context.
 * @param {RichHelpFormatter} formatter The formatter.
 * @returns {Array<Text|null>} The sections.
 */
function getParameterHelpSections(param, ctx, formatter) {
  const sections = [];
  for (const section of CONFIG.optionsTableHelpSections) {
    if (section === "help") {
      sections.push(getParameterHelp(param));
    } else if (section === "required") {
      sections.push(param.required ? new Text(CONFIG.requiredLongString) : null);
    } else if (section === "envvar") {
      sections.push(getParameterEnvVar(param));
    } else if (section === "default") {
      sections.push(getParameterDefault(param, ctx));
    } else if (section === "deprecated") {
      sections.push(param.deprecated ? new Text("\\[deprecated]") : null);
    } else {
      sections.push(null);
    }
  }
  return sections;
}

/**
 * A parameter's help text with single line breaks removed.
 *
 * @param {object} param The parameter.
 * @returns {Text|null} The help text.
 */
function getParameterHelp(param) {
  if (!param.help) return null;
  const paragraphs = param.help.split("\n\n");
  const cleaned = paragraphs.map((x) =>
    x.startsWith("\b") ? `${x.replace(/^[ \t\b\n]+/, "").replace(/[ \t\b\n]+$/, "")}\n` : x.replace(/\n/g, " ").trim(),
  );
  let helpText = cleaned.join("\n").trim();
  if (param.deprecated) {
    helpText = helpText.replace(/\(DEPRECATED(\: .*?)?\)$/, "");
  }
  return new Text(helpText);
}

/**
 * A parameter's environment variable text.
 *
 * @param {object} param The parameter.
 * @returns {Text|null} The envvar text.
 */
function getParameterEnvVar(param) {
  if (!param.showEnvvar) return null;
  const envvar = typeof param.envvar === "string" ? param.envvar : null;
  if (envvar !== null) {
    return new Text(CONFIG.envvarString.replace("{}", envvar));
  }
  return null;
}

/**
 * A parameter's default value text.
 *
 * @param {object} param The parameter.
 * @param {Context} ctx The context.
 * @returns {Text|null} The default text.
 */
function getParameterDefault(param, ctx) {
  const defaultValue = param.getDefault(ctx);
  let showDefault = false;
  if (param.showDefault === null || param.showDefault === undefined) {
    showDefault = false;
  } else if (typeof param.showDefault === "string") {
    showDefault = true;
  } else {
    showDefault = param.showDefault;
  }
  let defaultString = null;
  if (showDefault && defaultValue !== undefined && defaultValue !== null) {
    if (Array.isArray(defaultValue)) {
      defaultString = defaultValue.map((d) => String(d)).join(", ");
    } else if (param.isBoolFlag && param.secondaryOpts.length) {
      const opt = defaultValue ? param.opts[0] : param.secondaryOpts[0];
      const first = opt.slice(0, 1);
      let result = opt;
      if (opt.slice(1, 2) === first) result = opt.slice(2);
      else result = opt.slice(1);
      defaultString = result;
    } else if (param.isBoolFlag && !param.secondaryOpts.length && !defaultValue) {
      defaultString = "";
    } else if (defaultValue === "") {
      defaultString = '""';
    } else {
      defaultString = String(defaultValue);
    }
  }
  if (defaultString) {
    return new Text(CONFIG.defaultString.replace("{}", defaultString.replace(/\[/g, "\\[")));
  }
  return null;
}

/**
 * The metavar column text for a parameter.
 *
 * @param {object} param The parameter.
 * @param {Context} ctx The context.
 * @param {boolean} [showRange] Whether to include the range description.
 * @returns {Text|null} The metavar text.
 */
function getParameterHelpMetavarCol(param, ctx, showRange = true) {
  const metavar = new Text();
  metavar.overflow = "fold";
  let metavarStr = param.makeMetavar(ctx);

  const isArgument = param.paramTypeName === "argument";
  if (isArgument && new RegExp(`^\\[?${param.name.toUpperCase()}]?$`).test(metavarStr)) {
    metavarStr = param.type.name.toUpperCase();
  }

  if (isArgument || (metavarStr !== "BOOLEAN" && !param.isFlag)) {
    metavar.plain += metavarStr;
  }

  if (
    param.type.describeRange !== undefined &&
    !(param.count && param.type.min === 0 && param.type.max === null)
  ) {
    const rangeStr = param.type.describeRange();
    if (showRange && rangeStr) {
      metavar.plain += ` ${CONFIG.rangeString.replace("{}", rangeStr)}`;
    }
  }

  if (metavar.plain === "") return null;
  return metavar;
}

/**
 * The metavar text appended to the help text.
 *
 * @param {object} param The parameter.
 * @param {Context} ctx The context.
 * @param {boolean} showRange Whether to include the range description.
 * @returns {Text|null} The metavar text.
 */
function getParameterMetavar(param, ctx, showRange) {
  let metavarStr = param.makeMetavar(ctx);
  const isArgument = param.paramTypeName === "argument";
  if (isArgument && new RegExp(`^\\[?${param.name.toUpperCase()}]?$`).test(metavarStr)) {
    metavarStr = param.type.name.toUpperCase();
  }
  if (isArgument || (metavarStr !== "BOOLEAN" && !param.isFlag)) {
    metavarStr = metavarStr.replace(/\[/g, "").replace(/\]/g, "");
    if (showRange && param.type.describeRange !== undefined) {
      const rangeStr = param.type.describeRange();
      if (rangeStr) metavarStr += ` ${rangeStr}`;
    }
    const t = new Text(CONFIG.appendMetavarsHelpString.replace("{}", metavarStr));
    t.overflow = "fold";
    return t;
  }
  return null;
}

/**
 * The option name columns: primary, secondary, long and short.
 *
 * @param {object} param The parameter.
 * @param {Context} ctx The context.
 * @returns {[Text|null, Text|null, Text|null, Text|null, Text|null]} The columns.
 */
function getParameterHelpOpt(param, ctx) {
  /** @type {Array<string>} */
  const optLongPrimary = [];
  /** @type {Array<string>} */
  const optShortPrimary = [];
  /** @type {Array<string>} */
  const optLongSecondary = [];
  /** @type {Array<string>} */
  const optShortSecondary = [];

  for (const opt of param.opts) {
    if (param.paramTypeName === "argument") optLongPrimary.push(opt.toUpperCase());
    else if (opt.includes("--")) optLongPrimary.push(opt);
    else optShortPrimary.push(opt);
  }
  for (const opt of param.secondaryOpts) {
    if (param.paramTypeName === "argument") optLongSecondary.push(opt.toUpperCase());
    else if (opt.includes("--")) optLongSecondary.push(opt);
    else optShortSecondary.push(opt);
  }

  /** @type {Array<Text>} */
  const primaryCols = [];
  /** @type {Array<Text>} */
  const secondaryCols = [];
  /** @type {Array<Text>} */
  const longCols = [];
  /** @type {Array<Text>} */
  const shortCols = [];

  const comma = new Text(CONFIG.delimiterComma);
  const slash = new Text(CONFIG.delimiterSlash);

  for (const o of optShortPrimary) {
    const oh = new Text(o.trim());
    primaryCols.push(oh, comma);
    shortCols.push(oh, comma);
  }
  for (const o of optLongPrimary) {
    const oh = new Text(o.trim());
    primaryCols.push(oh, comma);
    longCols.push(oh, comma);
  }
  if (optShortSecondary.length) {
    shortCols.pop();
    shortCols.push(slash);
    for (const o of optShortSecondary) {
      const oh = new Text(o.trim());
      secondaryCols.push(oh, comma);
      shortCols.push(oh, comma);
    }
  }
  if (optLongSecondary.length) {
    longCols.pop();
    longCols.push(slash);
    for (const o of optLongSecondary) {
      const oh = new Text(o.trim());
      secondaryCols.push(oh, comma);
      longCols.push(oh, comma);
    }
  }

  let allCols = [...primaryCols];
  if (secondaryCols.length) {
    allCols = [...primaryCols.slice(0, -1), slash, ...secondaryCols];
  }

  /**
   * Join the columns into one folded text.
   *
   * @param {Array<Text>} cols The columns.
   * @returns {Text|null} The joined text.
   */
  function renderable(cols) {
    if (!cols.length) return null;
    if (cols.length === 1) return cols[0];
    const t = new Text("");
    t.overflow = "fold";
    return t.join(cols);
  }

  return [
    renderable(primaryCols.slice(0, -1)),
    renderable(secondaryCols.slice(0, -1)),
    renderable(longCols.slice(0, -1)),
    renderable(shortCols.slice(0, -1)),
    renderable(allCols.slice(0, -1)),
  ];
}

/**
 * The help cell of a parameter: the sections joined by spaces in a Columns.
 *
 * @param {object} param The parameter.
 * @param {Context} ctx The context.
 * @returns {Columns} The help cell renderable.
 */
function getHelpParameter(param, ctx) {
  const sections = getParameterHelpSections(param, ctx, null).filter((s) => s !== null);
  const t = new Text(" ");
  t.overflow = "fold";
  return new Columns([t.join(sections)]);
}

/**
 * The table row for one parameter.
 *
 * @param {object} param The parameter.
 * @param {Context} ctx The context.
 * @returns {Array<object|null>} The row cells.
 */
function getParameterTableRow(param, ctx) {
  const [, , longFinal, shortFinal] = getParameterHelpOpt(param, ctx);

  const cells = [];
  for (const col of CONFIG.optionsTableColumnTypes) {
    if (col === "required") {
      cells.push(param.required ? new Text(CONFIG.requiredShortString) : null);
    } else if (col === "opt_long") {
      cells.push(longFinal);
    } else if (col === "opt_short") {
      cells.push(shortFinal);
    } else if (col === "metavar") {
      cells.push(getParameterHelpMetavarCol(param, ctx));
    } else if (col === "help") {
      cells.push(getHelpParameter(param, ctx));
    } else {
      cells.push(null);
    }
  }
  return cells;
}

/**
 * The command name cell.
 *
 * @param {object} command The command.
 * @param {Context} ctx The context.
 * @param {string} [fallbackName] The registered name.
 * @returns {Text} The name text.
 */
function getCommandNameHelp(command, ctx, fallbackName = null) {
  let commandName = null;
  if (ctx.command.isGroup) {
    for (const [key, value] of ctx.command.commands) {
      if (command === value) {
        commandName = key;
        break;
      }
    }
  }
  if (commandName === null) commandName = fallbackName ?? command.name ?? "";
  return new Text(commandName);
}

/**
 * A subcommand's short help text (its first paragraph).
 *
 * @param {object} command The command.
 * @returns {Text} The help text.
 */
function getCommandHelp(command) {
  const helpText = command.shortHelp ?? command.help ?? "";
  const paragraphs = cleanDoc(helpText).split("\n\n");
  paragraphs[0] = paragraphs[0].startsWith("\b")
    ? paragraphs[0].replace(/\b\n/g, "")
    : paragraphs[0].replace(/\n/g, " ");
  const text = paragraphs[0].trim();
  return new Text(cleanDoc(text));
}

/**
 * The table row for one subcommand.
 *
 * @param {object} command The command.
 * @param {Context} ctx The context.
 * @param {string} [name] The registered name.
 * @returns {Array<object|null>} The row cells.
 */
function getCommandTableRow(command, ctx, name = null) {
  const cells = [];
  for (const col of CONFIG.commandsTableColumnTypes) {
    if (col === "name") {
      cells.push(getCommandNameHelp(command, ctx, name));
    } else if (col === "aliases") {
      cells.push(command.aliases ? new Text(command.aliases.join(",")) : null);
    } else if (col === "help") {
      cells.push(getCommandHelp(command));
    } else {
      cells.push(null);
    }
  }
  return cells;
}

/**
 * Construct the panels for a command's help output.
 *
 * @param {object} command The command.
 * @param {Context} ctx The context.
 * @returns {Array<{name: string, kind: string}>} Panels.
 */
function constructPanels(command, ctx) {
  const panels = [];
  const hasOptions = listAllOptions(command, ctx).length > 0;
  if (hasOptions) {
    panels.push({ name: CONFIG.optionsPanelTitle, kind: "options" });
  }
  if (command.isGroup) {
    panels.push({ name: CONFIG.commandsPanelTitle, kind: "commands" });
  }
  return panels;
}

/**
 * List all options of a command, like RichOptionPanel.list_all_objects.
 *
 * @param {object} command The command.
 * @param {Context} ctx The context.
 * @returns {Array<object>} The parameters.
 */
function listAllOptions(command, ctx) {
  return command.getParams(ctx).filter((p) => !p.hidden && p.paramTypeName !== "argument");
}

/**
 * Render the Options or Commands panel.
 *
 * @param {object} panel The panel definition.
 * @param {object} command The command.
 * @param {Context} ctx The context.
 * @returns {Panel} The panel renderable.
 */
function renderPanel(panel, command, ctx) {
  const table = new Table({
    showHeader: false,
    box: null,
    padding: [0, 1],
    padEdge: false,
    expand: panel.kind === "options" ? CONFIG.optionsTableExpand : CONFIG.commandsTableExpand,
  });

  /** @type {Array<Array<object|null>>} */
  const rows = [];
  if (panel.kind === "options") {
    for (const param of listAllOptions(command, ctx)) {
      rows.push(getParameterTableRow(param, ctx));
    }
  } else {
    for (const cmdName of command.listCommands(ctx)) {
      const cmd = command.getCommand(ctx, cmdName);
      if (cmd !== null) rows.push(getCommandTableRow(cmd, ctx, cmdName));
    }
  }

  const headers = CONFIG[
    panel.kind === "options" ? "optionsTableColumnTypes" : "commandsTableColumnTypes"
  ].map((i) => i.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase()));

  const filtered = [];
  if (rows.length) {
    for (let colIdx = 0; colIdx < rows[0].length; colIdx += 1) {
      const any = rows.some((row) => row[colIdx]);
      if (any) filtered.push({ colIdx });
    }
  }

  if (panel.kind === "commands") {
    table.addColumn({ noWrap: true });
    table.addColumn({ noWrap: false });
    for (const row of rows) {
      table.addRow(...filtered.map((f) => row[f.colIdx]));
    }
  } else {
    for (const row of rows) {
      table.addRow(...filtered.map((f) => row[f.colIdx]));
    }
  }

  return new Panel(table, {
    box: BOXES.ROUNDED,
    title: new Text(CONFIG.panelTitleString.replace("{}", panel.name)),
    titleAlign: "left",
    padding: [0, 1],
    titlePadding: CONFIG.panelTitlePadding,
  });
}

/**
 * Format the full help output for a context.
 *
 * @param {Context} ctx The context.
 * @param {object} [options] Options.
 * @param {number|null} [options.width] An explicit width.
 * @returns {string} The help text.
 */
function getHelpText(ctx, { width = null } = {}) {
  const formatter = new RichHelpFormatter({ width });
  const command = ctx.command;
  writeUsage(ctx, formatter);
  writeHelpText(command, ctx, formatter);
  for (const panel of constructPanels(command, ctx)) {
    const rendered = renderPanel(panel, command, ctx);
    if (rendered.renderable instanceof Table && rendered.renderable.rows.length === 0) continue;
    formatter.write(rendered);
  }
  writeEpilog(command, ctx, formatter);
  return formatter.getValue().replace(/\n$/, "");
}

/**
 * Write the epilog and footer text, if any.
 *
 * @param {object} command The command.
 * @param {Context} ctx The context.
 * @param {RichHelpFormatter} formatter The formatter.
 */
function writeEpilog(command, ctx, formatter) {
  if (command.epilog) {
    const lines = command.epilog.split("\n\n");
    const epilog = lines.map((x) => x.replace(/\n/g, " ").trim()).join("\n");
    formatter.write(new Padding(new Align(new Text(cleanDoc(epilog)), "left", false), CONFIG.paddingEpilog));
  }
  if (CONFIG.footerText) {
    formatter.write(new Padding(new Text(CONFIG.footerText), CONFIG.paddingHeaderText));
  }
}

/**
 * Print the help for a context to stdout and exit with code 0.
 *
 * @param {Context} ctx The context.
 */
function printHelp(ctx) {
  process.stdout.write(`${getHelpText(ctx)}\n`);
  throw new Exit(0);
}

/**
 * Print a click error to stderr, mirroring rich_format_error.
 *
 * @param {object} err The exception.
 * @param {object} command The command the error occurred in.
 */
function printError(err, command) {
  const formatter = new RichHelpFormatter();
  if (err.ctx !== null && err.ctx !== undefined) {
    writeUsage(err.ctx, formatter);
    const hasHelpOption =
      err.ctx.command.addHelpOption && err.ctx.helpOptionNamesAvailable.length > 0;
    if (hasHelpOption) {
      const cmdPath = err.ctx.commandPath;
      const helpOptionName = err.ctx.helpOptionNames[0];
      const suggestion = new Text(" ").join([
        new Text("Try"),
        new Text(`'${cmdPath} ${helpOptionName}'`),
        new Text("for help"),
      ]);
      formatter.write(new Padding(suggestion, CONFIG.paddingErrorsSuggestion));
    }
  }
  if (err.message !== undefined) {
    formatter.write(
      new Padding(
        new Panel(new Text(typeof err.formatMessage === "function" ? err.formatMessage() : err.message), {
          box: BOXES.ROUNDED,
          title: new Text(CONFIG.errorsPanelTitle),
          titleAlign: "left",
          titlePadding: CONFIG.panelTitlePadding,
        }),
        CONFIG.paddingErrorsPanel,
      ),
    );
  }
  if (CONFIG.errorsEpilogue) {
    formatter.write(new Padding(new Text(CONFIG.errorsEpilogue), CONFIG.paddingErrorsPanel));
  }
  process.stderr.write(formatter.getValue());
}

/**
 * Build the panel used for warnings, mirroring `print_warning` in ui.py.
 *
 * @param {string} msg The message.
 * @param {string} title The panel title.
 * @returns {object} The padded panel.
 */
function getWarningPanel(msg, title) {
  return new Padding(
    new Panel(richText(msg), {
      box: BOXES.ROUNDED,
      title: new Text(title),
      titleAlign: CONFIG.alignErrorsPanel,
      titlePadding: CONFIG.panelTitlePadding,
      borderStyle: "yellow",
    }),
    [0, 0, 1, 0],
  );
}

module.exports = {
  CONFIG,
  RichHelpFormatter,
  cleanDoc,
  getHelpText,
  getWarningPanel,
  printError,
  printHelp,
  richText,
};

"use strict";

const { Console } = require("../rich/console");
const { Text } = require("../rich/text");
const { Padding, Renderables, Align } = require("../rich/render");
const { Table } = require("../rich/table");
const { Columns } = require("../rich/columns");
const { Panel } = require("../rich/panel");
const { ROUNDED } = require("../rich/box");
const { cleandoc } = require("../py/textwrap");

/** The parts of rich-click's `default-box` theme that affect plain output. */
const CONFIG = {
  optionsTableColumnTypes: ["required", "opt_long", "opt_short", "metavar", "help"],
  commandsTableColumnTypes: ["name", "aliases", "help"],
  optionsTableHelpSections: ["help", "deprecated", "envvar", "default", "required"],
  optionsTablePadding: [0, 1],
  optionsPanelPadding: [0, 1],
  paddingUsage: 1,
  paddingHelptext: [0, 1, 1, 1],
  paddingErrorsPanel: [0, 0, 1, 0],
  paddingErrorsSuggestion: [0, 1, 0, 1],
  panelTitlePadding: 1,
  optionsPanelTitle: "Options",
  commandsPanelTitle: "Commands",
  errorsPanelTitle: "Error",
  delimiterComma: ",",
  delimiterSlash: "/",
  defaultString: "[default: {}]",
  envvarString: "[env var: {}]",
  requiredLongString: "[required]",
  requiredShortString: "*",
  rangeString: "[{}]",
};

/**
 * Build the help text renderables for a command.
 *
 * @param {object} command The command.
 * @returns {object[]} The renderables.
 */
function getHelpText(command) {
  const result = [];
  const helpText = cleandoc(command.help || "").split("\f")[0];
  let firstLine = helpText.split("\n\n")[0];
  if (!firstLine.startsWith("\b")) firstLine = firstLine.replace(/\n/g, " ");
  result.push(new Padding(new Text(firstLine.trim()), 0));
  const remainingParagraphs = helpText.split("\n\n").slice(1);
  if (remainingParagraphs.length) {
    const buffer = [];
    for (const para of remainingParagraphs) {
      if (para.startsWith("\b")) {
        buffer.push(`${para.replace(/^[\b\n]+|[\b\n]+$/g, "")}\n`);
        buffer.push("\n");
      } else {
        let continuation = false;
        let isList = false;
        let first = true;
        for (const line of para.split("\n")) {
          if (line.startsWith("* ") || line.startsWith("- ")) {
            continuation = false;
            if (!first) buffer.push("\n");
            isList = true;
            buffer.push(line);
          } else if (isList && line.startsWith("  ")) {
            buffer.push(" ");
            buffer.push(line.replace(/^\s+/, ""));
          } else if (line.startsWith("    ") || line.startsWith("> ")) {
            continuation = false;
            isList = false;
            if (!first) buffer.push("\n");
            buffer.push(line);
          } else if (continuation) {
            buffer.push(" ");
            buffer.push(line);
          } else {
            isList = false;
            buffer.push(line);
            continuation = true;
          }
          first = false;
        }
      }
      buffer.push("\n");
    }
    result.push(new Text(cleandoc(buffer.join(""))));
  }
  return result;
}

/**
 * Render the usage line.
 *
 * @param {Console} console The console to print to.
 * @param {string} prog The program path.
 * @param {string} args The usage pieces.
 */
function writeUsage(console, prog, args = "") {
  const columns = new Columns([new Text("Usage:"), new Text(prog), new Text(args)]);
  console.print(new Padding(columns, CONFIG.paddingUsage));
}

/** Build the option name cells for a parameter. */
function getParameterHelpOpt(param) {
  const optLongPrimary = [];
  const optShortPrimary = [];
  const optLongSecondary = [];
  const optShortSecondary = [];
  const isArgument = param.paramTypeName === "argument";
  for (const opt of param.opts) {
    if (isArgument) optLongPrimary.push(opt.toUpperCase());
    else if (opt.includes("--")) optLongPrimary.push(opt);
    else optShortPrimary.push(opt);
  }
  for (const opt of param.secondaryOpts) {
    if (isArgument) optLongSecondary.push(opt.toUpperCase());
    else if (opt.includes("--")) optLongSecondary.push(opt);
    else optShortSecondary.push(opt);
  }
  const comma = new Text(CONFIG.delimiterComma);
  const slash = new Text(CONFIG.delimiterSlash);
  const primaryCols = [];
  const secondaryCols = [];
  let longCols = [];
  let shortCols = [];
  for (const opt of optShortPrimary) {
    const text = new Text(opt.trim());
    primaryCols.push(text, comma);
    shortCols.push(text, comma);
  }
  for (const opt of optLongPrimary) {
    const text = new Text(opt.trim());
    primaryCols.push(text, comma);
    longCols.push(text, comma);
  }
  if (optShortSecondary.length) {
    shortCols = shortCols.slice(0, -1);
    shortCols.push(slash);
    for (const opt of optShortSecondary) {
      const text = new Text(opt.trim());
      secondaryCols.push(text, comma);
      shortCols.push(text, comma);
    }
  }
  if (optLongSecondary.length) {
    longCols = longCols.slice(0, -1);
    longCols.push(slash);
    for (const opt of optLongSecondary) {
      const text = new Text(opt.trim());
      secondaryCols.push(text, comma);
      longCols.push(text, comma);
    }
  }
  let allCols = primaryCols;
  if (secondaryCols.length) allCols = [...primaryCols.slice(0, -1), slash, ...secondaryCols];
  const renderable = (cols) => {
    if (!cols.length) return null;
    if (cols.length === 1) return cols[0];
    return new Text("", { overflow: "fold" }).join(cols);
  };
  return {
    primary: renderable(primaryCols.slice(0, -1)),
    secondary: renderable(secondaryCols.slice(0, -1)),
    long: renderable(longCols.slice(0, -1)),
    short: renderable(shortCols.slice(0, -1)),
    all: renderable(allCols.slice(0, -1)),
  };
}

/** Build the metavar cell for a parameter. */
function getParameterHelpMetavarCol(param, showRange = true) {
  const metavar = new Text("", { overflow: "fold" });
  let metavarStr = param.makeMetavar();
  const isArgument = param.paramTypeName === "argument";
  if (isArgument && new RegExp(`^\\[?${param.name.toUpperCase()}\\]?`).test(metavarStr)) {
    metavarStr = param.type.name.toUpperCase();
  }
  if (isArgument || (metavarStr !== "BOOLEAN" && !param.isFlag)) metavar.append(metavarStr);
  const type = param.type;
  if (type && typeof type.describeRange === "function") {
    const skipCount = param.count && type.min === 0n && type.max === null;
    if (!skipCount) {
      const rangeStr = type.describeRange();
      if (showRange && rangeStr) metavar.append(" " + CONFIG.rangeString.replace("{}", rangeStr));
    }
  }
  if (metavar.plain === "") return null;
  return metavar;
}

/** Build the help cell for a parameter. */
function getHelpParameter(param) {
  const sections = [];
  for (const section of CONFIG.optionsTableHelpSections) {
    if (section === "help") {
      if (param.help) {
        const paragraphs = param.help.split("\n\n").map((item) =>
          item.startsWith("\b") ? `${item.replace(/^[\b\n]+|[\b\n]+$/g, "")}\n` : item.replace(/\n/g, " ").trim()
        );
        sections.push(new Text(paragraphs.join("\n").trim()));
      }
    } else if (section === "envvar") {
      if (param.showEnvvar && param.envvar) {
        const envvar = Array.isArray(param.envvar) ? param.envvar.join(", ") : param.envvar;
        sections.push(new Text(CONFIG.envvarString.replace("{}", envvar)));
      }
    } else if (section === "required") {
      if (param.required) sections.push(new Text(CONFIG.requiredLongString));
    }
  }
  if (!sections.length) return new Columns([]);
  return new Columns([new Text(" ", { overflow: "fold" }).join(sections)]);
}

/** Build a table row for a parameter. */
function getParameterRow(param) {
  const opts = getParameterHelpOpt(param);
  const cells = [];
  for (const column of CONFIG.optionsTableColumnTypes) {
    if (column === "required") cells.push(param.required ? new Text(CONFIG.requiredShortString) : null);
    else if (column === "opt_long") cells.push(opts.long);
    else if (column === "opt_short") cells.push(opts.short);
    else if (column === "metavar") cells.push(getParameterHelpMetavarCol(param));
    else if (column === "help") cells.push(getHelpParameter(param));
    else cells.push(null);
  }
  return cells;
}

/** Is a cell empty for the purposes of dropping a column? */
function isEmptyCell(cell) {
  if (cell === null || cell === undefined) return true;
  if (cell instanceof Text) return cell.plain === "";
  if (cell instanceof Columns) return cell.renderables.length === 0;
  return false;
}

/**
 * Build the options panel for a command.
 *
 * @param {object} command The command.
 * @param {object} ctx The context.
 * @returns {Panel|null} The panel, or `null` when there are no options.
 */
function buildOptionsPanel(command, ctx) {
  const params = command.getParams(ctx).filter((param) => param.paramTypeName === "option" && !param.hidden);
  if (!params.length) return null;
  const rows = params.map((param) => getParameterRow(param));
  const columnCount = CONFIG.optionsTableColumnTypes.length;
  const keep = [];
  for (let index = 0; index < columnCount; index++) {
    keep.push(rows.some((row) => !isEmptyCell(row[index])));
  }
  const table = new Table({
    showHeader: false,
    box: null,
    padEdge: false,
    padding: CONFIG.optionsTablePadding,
    expand: true,
  });
  for (const row of rows) {
    table.addRow(...row.filter((cell, index) => keep[index]));
  }
  if (!table.rows.length) return null;
  return new Panel(table, {
    title: new Text(CONFIG.optionsPanelTitle),
    titleAlign: "left",
    box: ROUNDED,
    padding: CONFIG.optionsPanelPadding,
    titlePadding: CONFIG.panelTitlePadding,
  });
}

/**
 * Build the commands panel for a group.
 *
 * @param {object} group The group.
 * @param {object} ctx The context.
 * @returns {Panel|null} The panel, or `null` when there are no commands.
 */
function buildCommandsPanel(group, ctx) {
  const table = new Table({
    showHeader: false,
    box: null,
    padEdge: false,
    padding: CONFIG.optionsTablePadding,
    expand: true,
  });
  table.addColumn({ noWrap: true });
  table.addColumn({ noWrap: false });
  const rows = [];
  for (const name of group.listCommands(ctx)) {
    const command = group.getCommand(ctx, name);
    if (!command || command.hidden) continue;
    const helpText = command.shortHelp || command.help || "";
    const paragraphs = cleandoc(helpText).split("\n\n");
    if (!paragraphs[0].startsWith("\b")) paragraphs[0] = paragraphs[0].replace(/\n/g, " ");
    else paragraphs[0] = paragraphs[0].replace(/\b\n/g, "");
    rows.push([new Text(name), null, new Text(paragraphs[0].trim())]);
  }
  if (!rows.length) return null;
  const keep = [0, 1, 2].map((index) => rows.some((row) => !isEmptyCell(row[index])));
  for (const row of rows) table.addRow(...row.filter((cell, index) => keep[index]));
  return new Panel(table, {
    title: new Text(CONFIG.commandsPanelTitle),
    titleAlign: "left",
    box: ROUNDED,
    padding: CONFIG.optionsPanelPadding,
    titlePadding: CONFIG.panelTitlePadding,
  });
}

/**
 * Render the full help page for a command.
 *
 * @param {object} command The command.
 * @param {object} ctx The context.
 * @returns {string} The help page without trailing newlines.
 */
function formatHelp(command, ctx) {
  const console = new Console();
  writeUsage(console, ctx.commandPath, command.collectUsagePieces(ctx).join(" "));
  if (command.help || command.deprecated) {
    console.print(
      new Padding(new Align(new Renderables(getHelpText(command)), { pad: false }), CONFIG.paddingHelptext)
    );
  }
  const optionsPanel = buildOptionsPanel(command, ctx);
  if (optionsPanel) console.print(optionsPanel);
  if (typeof command.listCommands === "function") {
    const commandsPanel = buildCommandsPanel(command, ctx);
    if (commandsPanel) console.print(commandsPanel);
  }
  return console.getValue().replace(/\n+$/, "");
}

/**
 * Render only the usage line of a command.
 *
 * @param {object} command The command.
 * @param {object} ctx The context.
 * @returns {string} The usage block.
 */
function formatUsageOnly(command, ctx) {
  const console = new Console();
  writeUsage(console, ctx.commandPath, command.collectUsagePieces(ctx).join(" "));
  return console.getValue().replace(/\n+$/, "");
}

/**
 * Render a click exception the way rich-click does.
 *
 * @param {object} error The click exception.
 * @returns {string} The text to write to stderr.
 */
function formatError(error) {
  const console = new Console();
  const ctx = error.ctx || null;
  if (ctx) {
    writeUsage(console, ctx.commandPath, ctx.command.collectUsagePieces(ctx).join(" "));
    const helpOption = ctx.command.getHelpOption(ctx);
    if (helpOption) {
      const suggestion = new Text(" ").join([
        new Text("Try"),
        new Text(`'${ctx.commandPath} ${ctx.helpOptionNames[0]}'`),
        new Text("for help"),
      ]);
      console.print(new Padding(suggestion, CONFIG.paddingErrorsSuggestion));
    }
  }
  const panel = new Panel(new Text(error.formatMessage()), {
    title: new Text(CONFIG.errorsPanelTitle),
    titleAlign: "left",
    box: ROUNDED,
  });
  console.print(new Padding(panel, CONFIG.paddingErrorsPanel));
  return console.getValue();
}

/**
 * Render a warning panel the way `bumpversion.ui.print_warning` does.
 *
 * @param {string} message The warning message.
 * @returns {string} The text to write to stderr.
 */
function formatWarning(message) {
  const console = new Console();
  const panel = new Panel(new Text(message), {
    title: new Text("Warning"),
    titleAlign: "left",
    box: ROUNDED,
  });
  console.print(new Padding(panel, [0, 0, 1, 0]));
  return console.getValue();
}

module.exports = { formatHelp, formatUsageOnly, formatError, formatWarning, CONFIG };

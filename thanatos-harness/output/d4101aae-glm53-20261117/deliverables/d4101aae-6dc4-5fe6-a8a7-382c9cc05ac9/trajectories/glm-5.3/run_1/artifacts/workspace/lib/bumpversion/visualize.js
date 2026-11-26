/**
 * Visualize the bumpversion process, mirroring `bumpversion/visualize.py`.
 */

const { getNextVersion } = require("./bump.js");
const { baseContext, getContext } = require("./context.js");
const { BumpVersionError, PyValueError } = require("./exceptions.js");
const { printInfo } = require("./ui.js");

/** The box characters for each style. */
const BOX_CHARS = {
  ascii: ["+", "+", "+", "+", "+", "+", "+", "+", "-", "|", "+"],
  light: ["╯", "╮", "╭", "╰", "┤", "┴", "┬", "├", "─", "│", "┼"],
};

/** A border definition. */
class Border {
  /**
   * @param {string} cornerBottomRight The bottom-right corner.
   * @param {string} cornerTopRight The top-right corner.
   * @param {string} cornerTopLeft The top-left corner.
   * @param {string} cornerBottomLeft The bottom-left corner.
   * @param {string} dividerLeft The left divider.
   * @param {string} dividerUp The up divider.
   * @param {string} dividerDown The down divider.
   * @param {string} dividerRight The right divider.
   * @param {string} line The line.
   * @param {string} pipe The pipe.
   * @param {string} cross The cross.
   */
  constructor(
    cornerBottomRight,
    cornerTopRight,
    cornerTopLeft,
    cornerBottomLeft,
    dividerLeft,
    dividerUp,
    dividerDown,
    dividerRight,
    line,
    pipe,
    cross,
  ) {
    this.cornerBottomRight = cornerBottomRight;
    this.cornerTopRight = cornerTopRight;
    this.cornerTopLeft = cornerTopLeft;
    this.cornerBottomLeft = cornerBottomLeft;
    this.dividerLeft = dividerLeft;
    this.dividerUp = dividerUp;
    this.dividerDown = dividerDown;
    this.dividerRight = dividerRight;
    this.line = line;
    this.pipe = pipe;
    this.cross = cross;
  }
}

/**
 * Return the first part of a string with the bump character or spaces, like
 * `lead_string`.
 *
 * @param {string} versionStr The string to render as the starting point.
 * @param {Border} border The border definition.
 * @param {boolean} [blank] Whether to return a blank string.
 * @returns {string} The version bump string or a blank string.
 */
function leadString(versionStr, border, blank = false) {
  const versionBump = `${versionStr} ${border.line.repeat(2)} bump ${border.line}`;
  return blank ? " ".repeat(versionBump.length) : versionBump;
}

/**
 * Return the correct connection string, like `connection_str`.
 *
 * @param {Border} border The border definition.
 * @param {boolean} [hasNext] Whether there is a next line.
 * @param {boolean} [hasPrevious] Whether there is a previous line.
 * @returns {string} The connection string.
 */
function connectionStr(border, hasNext = false, hasPrevious = false) {
  if (hasNext && hasPrevious) {
    return border.dividerRight + border.line;
  } else if (hasNext) {
    return border.dividerDown + border.line;
  } else if (hasPrevious) {
    return border.cornerBottomLeft + border.line;
  }
  return border.line.repeat(2);
}

/**
 * Return the version part string with the correct padding, like `labeled_line`.
 *
 * @param {string} label The label.
 * @param {Border} border The border definition.
 * @param {number|null} [fitLength] The length to fit the label to.
 * @returns {string} The labeled line.
 */
function labeledLine(label, border, fitLength = null) {
  if (fitLength === null) {
    fitLength = label.length;
  }
  return ` ${label} ${border.line.repeat(fitLength - label.length)}${border.line} `;
}

/**
 * Return the version parts that are in the configuration, like `filter_version_parts`.
 *
 * @param {object} config The configuration.
 * @returns {string[]} The version parts.
 */
function filterVersionParts(config) {
  const versionParts = config.versionConfig.order.filter((part) => !part.startsWith("$"));
  const defaultContext = baseContext(config);
  return versionParts.filter((part) => !defaultContext.has(part));
}

/**
 * Output a visualization of the bump-my-version bump process, like `visualize`.
 *
 * @param {object} config The configuration.
 * @param {string} versionStr The version string.
 * @param {string} [boxStyle] The box style.
 */
function visualize(config, versionStr, boxStyle = "light") {
  const version = config.versionConfig.parse(versionStr, { raiseError: true });
  const versionParts = filterVersionParts(config);
  const numParts = versionParts.length;

  const style = boxStyle in BOX_CHARS ? boxStyle : "light";
  const border = new Border(...BOX_CHARS[style]);

  const versionLead = leadString(versionStr, border);
  const blankLead = leadString(versionStr, border, true);
  const versionPartLength = Math.max(...versionParts.map((part) => part.length));
  const lines = [];
  versionParts.forEach((part, i) => {
    const line = [i === 0 ? versionLead : blankLead];

    let nextVersionStr;
    try {
      const nextVersion = getNextVersion(version, config, part, null);
      nextVersionStr = config.versionConfig.serialize(nextVersion, getContext(config));
    } catch (e) {
      if (!(e instanceof BumpVersionError) && !(e instanceof PyValueError)) {
        throw e;
      }
      nextVersionStr = `invalid: ${e.message}`;
    }

    const hasNext = i < numParts - 1;
    const hasPrevious = i > 0;
    line.push(connectionStr(border, hasNext, hasPrevious));
    line.push(labeledLine(part, border, versionPartLength));
    line.push(nextVersionStr);
    lines.push(line.join(""));
  });
  printInfo(lines.join("\n"));
}

module.exports = {
  BOX_CHARS,
  Border,
  connectionStr,
  filterVersionParts,
  labeledLine,
  leadString,
  visualize,
};

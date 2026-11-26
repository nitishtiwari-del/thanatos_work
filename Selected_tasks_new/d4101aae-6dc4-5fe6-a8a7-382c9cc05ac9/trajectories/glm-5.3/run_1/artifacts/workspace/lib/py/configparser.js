/**
 * A port of the parts of Python's `configparser` that bump-my-version uses:
 * `RawConfigParser` and `ConfigParser` (with basic interpolation).
 */

/** An error from the configparser module. */
class ConfigParserError extends Error {}

/** An error for a duplicate section. */
class DuplicateSectionError extends ConfigParserError {}

/** An error for a duplicate option. */
class DuplicateOptionError extends ConfigParserError {}

/** An error for a missing section. */
class NoSectionError extends ConfigParserError {}

/** An error for a missing section header. */
class MissingSectionHeaderError extends ConfigParserError {}

/** An error for interpolation failures. */
class InterpolationError extends ConfigParserError {}

/** The section header pattern, like `SECTCRE`. */
const SECTCRE = /^\[([^\n]+)\]/;

/** The option pattern, like `OPTCRE`. */
const OPTCRE = /^((?:(?!=|:)\S)*(?:\s+(?:(?!=|:)\S)+)*)\s*(=|:)\s*(.*)$/;

/** The pattern for non-space characters, like `NONSPACECRE`. */
const NONSPACECRE = /\S/;

/**
 * Read and write configuration files, like `configparser.RawConfigParser`.
 */
class RawConfigParser {
  /**
   * @param {object} [defaults] The default values.
   */
  constructor(defaults = {}) {
    this._sections = {};
    this._defaults = {};
    this._proxies = {};
    for (const [key, value] of Object.entries(defaults)) {
      this._defaults[this.optionxform(key)] = value;
    }
    this._interpolation = new Interpolation();
  }

  /**
   * The option name transform, like `optionxform`.
   *
   * @param {string} name The option name.
   * @returns {string} The transformed name.
   */
  optionxform(name) {
    return name.toLowerCase();
  }

  /**
   * The section names, like `sections`.
   *
   * @returns {string[]} The names.
   */
  sections() {
    return Object.keys(this._sections);
  }

  /**
   * Whether a section exists.
   *
   * @param {string} sectionName The section name.
   * @returns {boolean} Whether it exists.
   */
  hasSection(sectionName) {
    return Object.prototype.hasOwnProperty.call(this._sections, sectionName);
  }

  /**
   * Add a section, like `add_section`.
   *
   * @param {string} sectionName The section name.
   */
  addSection(sectionName) {
    if (sectionName === "DEFAULT") {
      return;
    }
    if (this.hasSection(sectionName)) {
      throw new DuplicateSectionError(`Section '${sectionName}' already exists`);
    }
    this._sections[sectionName] = {};
    this._proxies[sectionName] = new SectionProxy(this, sectionName);
  }

  /**
   * The options of a section, like `options`.
   *
   * @param {string} sectionName The section name.
   * @returns {string[]} The options.
   */
  options(sectionName) {
    if (!this.hasSection(sectionName)) {
      throw new NoSectionError(`No section: '${sectionName}'`);
    }
    const section = this._sections[sectionName];
    return [...Object.keys(this._defaults), ...Object.keys(section).filter((k) => !(k in this._defaults))];
  }

  /**
   * The items of a section, like `items`.
   *
   * @param {string} sectionName The section name.
   * @returns {Array<[string, string]>} The items.
   */
  items(sectionName) {
    if (!this.hasSection(sectionName)) {
      throw new NoSectionError(`No section: '${sectionName}'`);
    }
    const values = this._unifyValues(sectionName);
    return values.map(([key, value]) => [key, this._interpolation.beforeGet(this, sectionName, key, value)]);
  }

  /**
   * The merged values of a section with the defaults, like `_unify_values`.
   *
   * @param {string} sectionName The section name.
   * @returns {Array<[string, string]>} The values.
   */
  _unifyValues(sectionName) {
    const section = this._sections[sectionName];
    const out = [];
    const seen = new Set();
    for (const key of Object.keys(this._defaults)) {
      out.push([key, this._defaults[key]]);
      seen.add(key);
    }
    for (const key of Object.keys(section)) {
      if (seen.has(key)) continue;
      out.push([key, section[key]]);
    }
    return out;
  }

  /**
   * Get a value, like `get`.
   *
   * @param {string} sectionName The section name.
   * @param {string} option The option.
   * @param {*} [fallback] The fallback.
   * @returns {string} The value.
   */
  get(sectionName, option, fallback = undefined) {
    const key = this.optionxform(option);
    if (this.hasSection(sectionName)) {
      const section = this._sections[sectionName];
      if (Object.prototype.hasOwnProperty.call(section, key)) {
        return this._interpolation.beforeGet(this, sectionName, key, section[key]);
      }
    }
    if (Object.prototype.hasOwnProperty.call(this._defaults, key)) {
      return this._interpolation.beforeGet(this, sectionName, key, this._defaults[key]);
    }
    if (fallback !== undefined) return fallback;
    throw new ConfigParserError(`No option '${option}' in section: '${sectionName}'`);
  }

  /**
   * Set a value, like `set`.
   *
   * @param {string} sectionName The section name.
   * @param {string} option The option.
   * @param {string} value The value.
   */
  set(sectionName, option, value = "") {
    const key = this.optionxform(option);
    if (!this.hasSection(sectionName) && sectionName !== "DEFAULT") {
      throw new NoSectionError(`No section: '${sectionName}'`);
    }
    const section = sectionName === "DEFAULT" ? this._defaults : this._sections[sectionName];
    section[key] = value;
  }

  /**
   * Read a file, like `read`.
   *
   * @param {string} filePath The file path.
   * @returns {string[]} The successfully read files.
   */
  read(filePath) {
    const fs = require("node:fs");
    let contents;
    try {
      contents = fs.readFileSync(filePath, "utf-8");
    } catch {
      return [];
    }
    this.readString(contents, filePath);
    return [filePath];
  }

  /**
   * Read configuration from a string, like `read_string`.
   *
   * @param {string} string The contents.
   * @param {string} [source] The source name.
   */
  readString(string, source = "<string>") {
    this._read(string.split("\n"), source);
  }

  /**
   * Parse the lines of a configuration file, like `_read`.
   *
   * @param {string[]} lines The lines.
   * @param {string} fpname The file name.
   */
  _read(lines, fpname) {
    const elementsAdded = new Set();
    let cursect = null;
    let sectname = null;
    let optname = null;
    let indentLevel = 0;
    let err = null;
    let lineno = 0;
    try {
      for (const rawLine of lines) {
        const line = rawLine.endsWith("\r") ? rawLine.slice(0, -1) : rawLine;
        lineno += 1;
        const value = line.trim();
        if (!value) {
          // add empty line to the value, but only if there was no comment on the line
          if (cursect !== null && optname !== null && cursect[optname] !== undefined && cursect[optname] !== null) {
            cursect[optname].push("");
          }
          continue;
        }
        // a full-line comment?
        if (value.startsWith("#") || value.startsWith(";")) {
          continue;
        }
        // an inline comment?
        const strippedValue = stripInlineComments(value);
        // continuation line?
        const firstNonspace = NONSPACECRE.exec(line);
        const curIndentLevel = firstNonspace === null ? 0 : firstNonspace.index;
        if (cursect !== null && optname !== null && curIndentLevel > indentLevel) {
          cursect[optname].push(strippedValue);
        } else {
          indentLevel = curIndentLevel;
          // is it a section header?
          const mo = SECTCRE.exec(strippedValue);
          if (mo !== null) {
            sectname = mo[1];
            if (Object.prototype.hasOwnProperty.call(this._sections, sectname)) {
              if (elementsAdded.has(sectname)) {
                throw new DuplicateSectionError(
                  `Section '${sectname}' in file '${fpname}' already exists on line ${lineno}.`,
                );
              }
              cursect = this._sections[sectname];
              elementsAdded.add(sectname);
            } else if (sectname === "DEFAULT") {
              cursect = this._defaults;
            } else {
              cursect = {};
              this._sections[sectname] = cursect;
              this._proxies[sectname] = new SectionProxy(this, sectname);
              elementsAdded.add(sectname);
            }
            // So sections can't start with a continuation line
            optname = null;
          } else if (cursect === null) {
            throw new MissingSectionHeaderError(fpname, lineno, line);
          } else {
            const omo = OPTCRE.exec(strippedValue);
            if (omo !== null) {
              const rawOptname = omo[1];
              const optval = omo[3];
              if (!rawOptname) {
                err = this._handleError(err, fpname, lineno, line);
              }
              optname = this.optionxform(rawOptname.replace(/\s+$/, ""));
              if (elementsAdded.has(`${sectname}\u0000${optname}`)) {
                throw new DuplicateOptionError(
                  `Option '${optname}' in section '${sectname}' in file '${fpname}' already exists on line ${lineno}.`,
                );
              }
              elementsAdded.add(`${sectname}\u0000${optname}`);
              cursect[optname] = [optval.trim()];
            } else {
              // a non-fatal parsing error occurred.
              err = this._handleError(err, fpname, lineno, line);
            }
          }
        }
      }
    } finally {
      this._joinMultilineValues();
    }
    if (err !== null) {
      throw err;
    }
  }

  /**
   * Handle a parsing error, like `_handle_error`.
   *
   * @param {Error|null} exc The current exception.
   * @param {string} fpname The file name.
   * @param {number} lineno The line number.
   * @param {string} line The line.
   * @returns {Error} The exception.
   */
  _handleError(exc, fpname, lineno, line) {
    if (exc === null) {
      exc = new ConfigParserError(`Source contains parsing errors: ${fpname}\n\t[line ${lineno}]: ${line}`);
    }
    return exc;
  }

  /**
   * Join the multiline values, like `_join_multiline_values`.
   */
  _joinMultilineValues() {
    const defaults = ["DEFAULT", this._defaults];
    for (const [section, options] of [defaults, ...Object.entries(this._sections)]) {
      for (const [name, val] of Object.entries(options)) {
        if (Array.isArray(val)) {
          const joined = val.join("\n").replace(/\s+$/, "");
          options[name] = this._interpolation.beforeRead(this, section, name, joined);
        }
      }
    }
  }
}

/**
 * Strip inline comments, like the parser's default behavior with
 * `inline_comment_prefixes` unset: no inline comments are stripped.
 *
 * @param {string} value The value.
 * @returns {string} The stripped value.
 */
function stripInlineComments(value) {
  return value;
}

/**
 * Read and write configuration files with interpolation, like
 * `configparser.ConfigParser`.
 */
class ConfigParser extends RawConfigParser {
  /**
   * @param {object} [defaults] The default values.
   */
  constructor(defaults = {}) {
    super(defaults);
    this._interpolation = new BasicInterpolation();
  }
}

/**
 * A section proxy, like `configparser.SectionProxy`.
 */
class SectionProxy {
  /**
   * @param {RawConfigParser} parser The parser.
   * @param {string} name The section name.
   */
  constructor(parser, name) {
    this.parser = parser;
    this.name = name;
  }
}

/** The base interpolation, which does nothing. */
class Interpolation {
  /**
   * Return the value unchanged at read time.
   *
   * @returns {string} The value.
   */
  beforeRead(parser, section, option, value) {
    return value;
  }

  /**
   * Return the value unchanged at get time.
   *
   * @returns {string} The value.
   */
  beforeGet(parser, section, option, value) {
    return value;
  }
}

/**
 * Basic interpolation, like `configparser.BasicInterpolation`.
 */
class BasicInterpolation {
  /**
   * Return the value unchanged at read time.
   *
   * @returns {string} The value.
   */
  beforeRead(parser, section, option, value) {
    return value;
  }

  /**
   * Interpolate a raw value, like `before_get`.
   *
   * @param {RawConfigParser} parser The parser.
   * @param {string} section The section name.
   * @param {string} option The option name.
   * @param {string} value The raw value.
   * @returns {string} The interpolated value.
   */
  beforeGet(parser, section, option, value) {
    return interpolate(parser, section, option, value, 1);
  }
}

/**
 * Interpolate a value, resolving `%(name)s` references and `%%`.
 *
 * @param {RawConfigParser} parser The parser.
 * @param {string} section The section name.
 * @param {string} option The option name.
 * @param {string} value The raw value.
 * @param {number} depth The interpolation depth.
 * @returns {string} The interpolated value.
 */
function interpolate(parser, section, option, value, depth) {
  let rest = value;
  let out = "";
  while (rest.length > 0) {
    const pct = rest.indexOf("%");
    if (pct === -1) {
      out += rest;
      break;
    }
    out += rest.slice(0, pct);
    if (rest[pct + 1] === "%") {
      out += "%";
      rest = rest.slice(pct + 2);
      continue;
    }
    if (rest[pct + 1] !== "(") {
      throw new InterpolationError(
        `'%' must be followed by '%' or '(' in option '${option}' in section '${section}'`,
      );
    }
    const end = rest.indexOf(")s", pct);
    if (end === -1) {
      throw new InterpolationError(
        `bad interpolation variable reference in option '${option}' in section '${section}'`,
      );
    }
    const name = rest.slice(pct + 2, end);
    let nested;
    try {
      nested = parser.get(section, name);
    } catch (e) {
      throw new InterpolationError(`Bad value variable '${name}': ${e.message}`);
    }
    if (depth > 10) {
      throw new InterpolationError(
        `Maximum interpolation depth exceeded in value for option '${option}' in section '${section}'`,
      );
    }
    out += interpolate(parser, section, option, nested, depth + 1);
    rest = rest.slice(end + 2);
  }
  return out;
}

module.exports = {
  BasicInterpolation,
  ConfigParser,
  ConfigParserError,
  DuplicateOptionError,
  DuplicateSectionError,
  Interpolation,
  InterpolationError,
  MissingSectionHeaderError,
  NoSectionError,
  RawConfigParser,
  SectionProxy,
};

/**
 * The context for rendering messages and tags, mirroring `bumpversion/context.py`.
 */

const { PyDateTime } = require("../py/values.js");
const { strftime } = require("../py/strftime.js");

/** The month abbreviations from Python's `calendar.month_abbr`. */
const MONTH_ABBREVIATIONS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

/** The CalVer placeholders and their regular expressions. */
const CALVER_PATTERN_MAP = {
  "{YYYY}": "(?:[1-9][0-9]{3})",
  "{YY}": "(?:[1-9][0-9]?|0|[1-9][0-9]{2})",
  "{0Y}": "(?:[0-9]{2}|[0-9]{3})",
  "{MMM}": `(?:${MONTH_ABBREVIATIONS.join("|")})`,
  "{MM}": "(?:1[0-2]|[1-9])",
  "{0M}": "(?:1[0-2]|0[1-9])",
  "{DD}": "(?:3[0-1]|[1-2][0-9]|[1-9])",
  "{0D}": "(?:3[0-1]|[1-2][0-9]|0[1-9])",
  "{JJJ}": "(?:36[0-6]|3[0-5][0-9]|[1-2][0-9][0-9]|[1-9][0-9]|[1-9])",
  "{00J}": "(?:36[0-6]|3[0-5][0-9]|[1-2][0-9][0-9]|0[1-9][0-9]|00[1-9])",
  "{Q}": "(?:[1-4])",
  "{WW}": "(?:5[0-3]|[1-4][0-9]|[0-9])",
  "{0W}": "(?:5[0-3]|[0-4][0-9])",
  "{UU}": "(?:5[0-3]|[1-4][0-9]|[0-9])",
  "{0U}": "(?:5[0-3]|[0-4][0-9])",
  "{VV}": "(?:5[0-3]|[1-4][0-9]|[1-9])",
  "{0V}": "(?:5[0-3]|[1-4][0-9]|0[1-9])",
  "{GGGG}": "(?:[1-9][0-9]{3})",
  "{GG}": "(?:[0-9][0-9]?)",
  "{0G}": "(?:[0-9]{2})",
  "{INC0}": "(?:[0-9]+)",
  "{INC1}": "[1-9][0-9]*",
};

/**
 * Convert the CalVer format string to a regular expression pattern.
 *
 * @param {string} calverFormat The format string.
 * @returns {string} The pattern.
 */
function calverStringToRegex(calverFormat) {
  let pattern = calverFormat;
  for (const [key, value] of Object.entries(CALVER_PATTERN_MAP)) {
    pattern = pattern.split(key).join(value);
  }
  return pattern;
}

/**
 * The environment with keys wrapped in `${}`.
 *
 * @returns {object} The prefixed environment.
 */
function prefixedEnviron() {
  const out = {};
  for (const [key, value] of Object.entries(process.env)) {
    out[`$${key}`] = value;
  }
  return out;
}

/**
 * A chain of dictionaries, like Python's `collections.ChainMap`.
 *
 * Maps added later have higher priority, mirroring `new_child`.
 */
class ChainMap {
  /**
   * @param {object[]} maps The maps, in descending priority order.
   */
  constructor(maps = [{}]) {
    this.maps = maps;
  }

  /**
   * Look up a key in the chain.
   *
   * @param {string} key The key.
   * @returns {*} The value, or undefined.
   */
  get(key) {
    for (const map of this.maps) {
      if (Object.prototype.hasOwnProperty.call(map, key)) return map[key];
    }
    return undefined;
  }

  /**
   * Whether the chain has a key.
   *
   * @param {string} key The key.
   * @returns {boolean} Whether it has the key.
   */
  has(key) {
    return this.maps.some((map) => Object.prototype.hasOwnProperty.call(map, key));
  }

  /**
   * The first map in the chain, where values are set.
   */
  get firstMap() {
    return this.maps[0];
  }

  /**
   * Add a map with the highest priority, like `new_child`.
   *
   * @param {object} [map] The map.
   * @returns {ChainMap} The new chain map.
   */
  newChild(map = {}) {
    return new ChainMap([map, ...this.maps]);
  }

  /**
   * Set a value in the first map, like `dict.__setitem__`.
   *
   * @param {string} key The key.
   * @param {*} value The value.
   */
  set(key, value) {
    this.maps[0][key] = value;
  }

  /**
   * The keys of all maps in the chain, in order of first appearance.
   *
   * @returns {string[]} The keys.
   */
  keys() {
    const out = [];
    for (const map of this.maps) {
      for (const key of Object.keys(map)) {
        if (!out.includes(key)) out.push(key);
      }
    }
    return out;
  }
}

/**
 * The default context for rendering messages and tags.
 *
 * @param {object} config The configuration.
 * @returns {ChainMap} The context.
 */
function baseContext(config) {
  const { pyNow, pyNowUTC } = require("../py/values.js");
  const scm = config.scmInfo.asDict();
  return new ChainMap([
    { now: pyNow(), utcnow: pyNowUTC() },
    prefixedEnviron(),
    scm,
    { "#": "#", ";": ";" },
  ]);
}

/**
 * The context for rendering messages and tags.
 *
 * @param {object} config The configuration.
 * @param {object|null} [currentVersion] The current version.
 * @param {object|null} [newVersion] The new version.
 * @returns {ChainMap} The context.
 */
function getContext(config, currentVersion = null, newVersion = null) {
  let ctx = baseContext(config);
  ctx = ctx.newChild({ current_version: config.currentVersion });
  if (currentVersion !== null) {
    const values = {};
    for (const part of Object.keys(currentVersion.components)) {
      values[`current_${part}`] = currentVersion.get(part).value;
    }
    ctx = ctx.newChild(values);
  }
  if (newVersion !== null) {
    const values = {};
    for (const part of Object.keys(newVersion.components)) {
      values[`new_${part}`] = newVersion.get(part).value;
    }
    ctx = ctx.newChild(values);
  }
  return ctx;
}

/**
 * The full structure of a datetime for CalVer formatting.
 *
 * @param {PyDateTime} currentDt The datetime.
 * @returns {object} The values.
 */
function getDatetimeInfo(currentDt) {
  const shortYear = currentDt.year >= 2000 ? currentDt.year - 2000 : currentDt.year % 100;
  const pad2 = (n) => String(n).padStart(2, "0");
  const lstrip0 = (s) => s.replace(/^0+/, "");
  return {
    YYYY: strftime(currentDt, "%Y"),
    YY: String(shortYear),
    "0Y": pad2(shortYear),
    MMM: strftime(currentDt, "%b"),
    MM: String(currentDt.month),
    "0M": strftime(currentDt, "%m"),
    DD: String(currentDt.day),
    "0D": strftime(currentDt, "%d"),
    JJJ: lstrip0(strftime(currentDt, "%j")),
    "00J": strftime(currentDt, "%j"),
    Q: String(Math.floor((currentDt.month - 1) / 3) + 1),
    WW: lstrip0(strftime(currentDt, "%W")) || "0",
    "0W": strftime(currentDt, "%W"),
    UU: lstrip0(strftime(currentDt, "%U")) || "0",
    "0U": strftime(currentDt, "%U"),
    VV: lstrip0(strftime(currentDt, "%V")) || "0",
    "0V": strftime(currentDt, "%V"),
    GGGG: strftime(currentDt, "%G"),
    GG: lstrip0(strftime(currentDt, "%G").slice(2)) || "0",
    "0G": strftime(currentDt, "%G").slice(2),
  };
}

module.exports = {
  CALVER_PATTERN_MAP,
  ChainMap,
  baseContext,
  calverStringToRegex,
  getContext,
  getDatetimeInfo,
  prefixedEnviron,
};

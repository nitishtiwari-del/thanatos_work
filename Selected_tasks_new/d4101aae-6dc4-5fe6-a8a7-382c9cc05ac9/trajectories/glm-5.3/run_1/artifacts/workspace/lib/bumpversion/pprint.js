/**
 * A port of the parts of Python's `pprint` that bump-my-version uses.
 *
 * Supports dicts, lists, tuples, sets, strings, and objects with a `pyRepr`
 * method (which mirrors Python's `__repr__`).
 */

const { pyRepr } = require("../py/values.js");

/** A helper object that behaves like the string stream pformat writes to. */
class StringStream {
  constructor() {
    this.parts = [];
  }

  /**
   * Write text.
   *
   * @param {string} text The text.
   */
  write(text) {
    this.parts.push(text);
  }

  /**
   * The written text.
   *
   * @returns {string} The text.
   */
  get value() {
    return this.parts.join("");
  }
}

/**
 * The pretty printer, like `pprint.PrettyPrinter`.
 */
class PrettyPrinter {
  /**
   * @param {object} [opts] The options.
   * @param {number} [opts.indent] The indent per level.
   * @param {number} [opts.width] The maximum width.
   * @param {number|null} [opts.depth] The maximum depth.
   * @param {boolean} [opts.compact] Whether to use compact mode.
   * @param {boolean} [opts.sortDicts] Whether to sort dictionary keys.
   */
  constructor({ indent = 1, width = 80, depth = null, compact = false, sortDicts = true } = {}) {
    this._indentPerLevel = indent;
    this._width = width;
    this._depth = depth;
    this._compact = compact;
    this._sortDicts = sortDicts;
    this._readable = false;
    this._recursive = false;
    this._dispatch = new Map();
    this._dispatch.set("dict", (obj, stream, i, a, c, l) => this._pprintDict(obj, stream, i, a, c, l));
    this._dispatch.set("list", (obj, stream, i, a, c, l) => this._pprintList(obj, stream, i, a, c, l));
    this._dispatch.set("tuple", (obj, stream, i, a, c, l) => this._pprintTuple(obj, stream, i, a, c, l));
    this._dispatch.set("set", (obj, stream, i, a, c, l) => this._pprintSet(obj, stream, i, a, c, l));
    this._dispatch.set("string", (obj, stream, i, a, c, l) => this._pprintStr(obj, stream, i, a, c, l));
  }

  /**
   * The kind of an object, mapped to its dispatch printer.
   *
   * @param {*} object The object.
   * @returns {string|null} The kind.
   */
  _kind(object) {
    if (Array.isArray(object)) return "list";
    if (object instanceof Set) return "set";
    if (object instanceof PyTupleClass) return "tuple";
    if (typeof object === "string") return "string";
    if (isPlainObject(object)) return "dict";
    return null;
  }

  /**
   * Format an object to text, like `pformat`.
   *
   * @param {*} object The object.
   * @returns {string} The text.
   */
  pformat(object) {
    const stream = new StringStream();
    this._format(object, stream, 0, 0, new Map(), 0);
    return stream.value;
  }

  /**
   * Format an object recursively, like `_format`.
   *
   * @param {*} object The object.
   * @param {StringStream} stream The stream.
   * @param {number} indent The indent.
   * @param {number} allowance The allowance.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   */
  _format(object, stream, indent, allowance, context, level) {
    const objid = idOf(object);
    if (objid !== null && context.has(objid)) {
      stream.write(`<Recursion on dict with id=${objid}>`);
      this._recursive = true;
      this._readable = false;
      return;
    }
    const rep = this._repr(object, context, level);
    const maxWidth = this._width - indent - allowance;
    if (rep.length > maxWidth) {
      const kind = this._kind(object);
      if (kind !== null) {
        if (objid !== null) context.set(objid, 1);
        this._dispatch.get(kind)(object, stream, indent, allowance, context, level + 1);
        if (objid !== null) context.delete(objid);
        return;
      }
    }
    stream.write(rep);
  }

  /**
   * The representation of an object, like `_repr`.
   *
   * @param {*} object The object.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   * @returns {string} The representation.
   */
  _repr(object, context, level) {
    return this._safeRepr(object, context, this._depth, level)[0];
  }

  /**
   * The safe representation of an object, like `_safe_repr`.
   *
   * @param {*} object The object.
   * @param {Map<number, number>} context The recursion context.
   * @param {number|null} maxlevels The maximum levels.
   * @param {number} level The level.
   * @returns {[string, boolean, boolean]} The representation and flags.
   */
  _safeRepr(object, context, maxlevels, level) {
    if (object === null || object === undefined) {
      return ["None", true, false];
    }
    if (typeof object === "number" || typeof object === "boolean") {
      return [pyRepr(object), true, false];
    }
    if (typeof object === "string") {
      return [pyRepr(object), true, false];
    }
    if (object instanceof PyFloatClass) {
      return [pyRepr(object), true, false];
    }
    if (isPlainObject(object)) {
      const keys = Object.keys(object);
      if (keys.length === 0) {
        return ["{}", true, false];
      }
      const objid = idOf(object);
      if (maxlevels && level >= maxlevels) {
        return ["{...}", false, objid !== null && context.has(objid)];
      }
      if (objid !== null && context.has(objid)) {
        return [recursionRepr(object), false, true];
      }
      if (objid !== null) context.set(objid, 1);
      const components = [];
      level += 1;
      const items = this._sortDicts
        ? Object.entries(object).sort((x, y) => safeTupleCompare(x[0], y[0]))
        : Object.entries(object);
      for (const [k, v] of items) {
        const krepr = this._safeRepr(k, context, maxlevels, level)[0];
        const vrepr = this._safeRepr(v, context, maxlevels, level)[0];
        components.push(`${krepr}: ${vrepr}`);
      }
      if (objid !== null) context.delete(objid);
      return [`{${components.join(", ")}}`, true, false];
    }
    if (Array.isArray(object)) {
      if (object.length === 0) {
        return ["[]", true, false];
      }
      const objid = idOf(object);
      if (maxlevels && level >= maxlevels) {
        return ["[...]", false, objid !== null && context.has(objid)];
      }
      if (objid !== null && context.has(objid)) {
        return [recursionRepr(object), false, true];
      }
      if (objid !== null) context.set(objid, 1);
      const components = [];
      level += 1;
      for (const o of object) {
        components.push(this._safeRepr(o, context, maxlevels, level)[0]);
      }
      if (objid !== null) context.delete(objid);
      return [`[${components.join(", ")}]`, true, false];
    }
    if (object instanceof PyTupleClass) {
      const items = object.items;
      if (items.length === 0) {
        return ["()", true, false];
      }
      const format = items.length === 1 ? "(%s,)" : "(%s)";
      const objid = idOf(object);
      if (maxlevels && level >= maxlevels) {
        return [format.replace("%s", "..."), false, objid !== null && context.has(objid)];
      }
      if (objid !== null && context.has(objid)) {
        return [recursionRepr(object), false, true];
      }
      if (objid !== null) context.set(objid, 1);
      const components = [];
      level += 1;
      for (const o of items) {
        components.push(this._safeRepr(o, context, maxlevels, level)[0]);
      }
      if (objid !== null) context.delete(objid);
      return [format.replace("%s", components.join(", ")), true, false];
    }
    if (object instanceof Set) {
      const items = [...object];
      if (items.length === 0) {
        return ["set()", true, false];
      }
      const objid = idOf(object);
      if (maxlevels && level >= maxlevels) {
        return ["{...}", false, objid !== null && context.has(objid)];
      }
      if (objid !== null && context.has(objid)) {
        return [recursionRepr(object), false, true];
      }
      if (objid !== null) context.set(objid, 1);
      const components = [];
      level += 1;
      for (const o of items) {
        components.push(this._safeRepr(o, context, maxlevels, level)[0]);
      }
      if (objid !== null) context.delete(objid);
      return [`{${components.join(", ")}}`, true, false];
    }
    const rep = objectRepr(object);
    return [rep, rep !== "" && !rep.startsWith("<"), false];
  }

  /**
   * Print a dict, like `_pprint_dict`.
   *
   * @param {object} object The dict.
   * @param {StringStream} stream The stream.
   * @param {number} indent The indent.
   * @param {number} allowance The allowance.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   */
  _pprintDict(object, stream, indent, allowance, context, level) {
    stream.write("{");
    if (this._indentPerLevel > 1) {
      stream.write(" ".repeat(this._indentPerLevel - 1));
    }
    const keys = Object.keys(object);
    if (keys.length > 0) {
      const items = this._sortDicts
        ? Object.entries(object).sort((x, y) => safeTupleCompare(x[0], y[0]))
        : Object.entries(object);
      this._formatDictItems(items, stream, indent, allowance + 1, context, level);
    }
    stream.write("}");
  }

  /**
   * Format the items of a dict, like `_format_dict_items`.
   *
   * @param {Array<[*, *]>} items The items.
   * @param {StringStream} stream The stream.
   * @param {number} indent The indent.
   * @param {number} allowance The allowance.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   */
  _formatDictItems(items, stream, indent, allowance, context, level) {
    indent += this._indentPerLevel;
    const delimnl = `,\n${" ".repeat(indent)}`;
    const lastIndex = items.length - 1;
    items.forEach(([key, ent], i) => {
      const last = i === lastIndex;
      const rep = this._repr(key, context, level);
      stream.write(rep);
      stream.write(": ");
      this._format(ent, stream, indent + rep.length + 2, last ? allowance : 1, context, level);
      if (!last) {
        stream.write(delimnl);
      }
    });
  }

  /**
   * Print a list, like `_pprint_list`.
   *
   * @param {Array} object The list.
   * @param {StringStream} stream The stream.
   * @param {number} indent The indent.
   * @param {number} allowance The allowance.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   */
  _pprintList(object, stream, indent, allowance, context, level) {
    stream.write("[");
    this._formatItems(object, stream, indent, allowance + 1, context, level);
    stream.write("]");
  }

  /**
   * Print a tuple, like `_pprint_tuple`.
   *
   * @param {object} object The tuple.
   * @param {StringStream} stream The stream.
   * @param {number} indent The indent.
   * @param {number} allowance The allowance.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   */
  _pprintTuple(object, stream, indent, allowance, context, level) {
    stream.write("(");
    const endchar = object.items.length === 1 ? ",)" : ")";
    this._formatItems(object.items, stream, indent, allowance + endchar.length, context, level);
    stream.write(endchar);
  }

  /**
   * Print a set, like `_pprint_set`.
   *
   * @param {Set} object The set.
   * @param {StringStream} stream The stream.
   * @param {number} indent The indent.
   * @param {number} allowance The allowance.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   */
  _pprintSet(object, stream, indent, allowance, context, level) {
    if (object.size === 0) {
      stream.write("set()");
      return;
    }
    stream.write("{");
    const items = [...object].sort((x, y) => safeKeyCompare(x, y));
    this._formatItems(items, stream, indent, allowance + 1, context, level);
    stream.write("}");
  }

  /**
   * Print a string, like `_pprint_str`.
   *
   * @param {string} object The string.
   * @param {StringStream} stream The stream.
   * @param {number} indent The indent.
   * @param {number} allowance The allowance.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   */
  _pprintStr(object, stream, indent, allowance, context, level) {
    if (object.length === 0) {
      stream.write(pyRepr(object));
      return;
    }
    const chunks = [];
    const lines = splitLinesKeepEnds(object);
    if (level === 1) {
      indent += 1;
      allowance += 1;
    }
    let maxWidth1 = this._width - indent;
    const maxWidth = this._width - indent;
    let rep = "";
    lines.forEach((line, i) => {
      rep = pyRepr(line);
      if (i === lines.length - 1) {
        maxWidth1 -= allowance;
      }
      if (rep.length <= maxWidth1) {
        chunks.push(rep);
      } else {
        // A list of alternating (non-space, space) strings
        const parts = line.match(/\S*\s*/g) ?? [];
        if (parts.length > 0 && parts[parts.length - 1] === "") parts.pop();
        let maxWidth2 = maxWidth;
        let current = "";
        parts.forEach((part, j) => {
          const candidate = current + part;
          if (j === parts.length - 1 && i === lines.length - 1) {
            maxWidth2 -= allowance;
          }
          if (pyRepr(candidate).length > maxWidth2) {
            if (current) chunks.push(pyRepr(current));
            current = part;
          } else {
            current = candidate;
          }
        });
        if (current) chunks.push(pyRepr(current));
      }
    });
    if (chunks.length === 1) {
      stream.write(rep);
      return;
    }
    if (level === 1) {
      stream.write("(");
    }
    chunks.forEach((rep, i) => {
      if (i > 0) {
        stream.write(`\n${" ".repeat(indent)}`);
      }
      stream.write(rep);
    });
    if (level === 1) {
      stream.write(")");
    }
  }

  /**
   * Format the items of a sequence, like `_format_items`.
   *
   * @param {Array} items The items.
   * @param {StringStream} stream The stream.
   * @param {number} indent The indent.
   * @param {number} allowance The allowance.
   * @param {Map<number, number>} context The recursion context.
   * @param {number} level The level.
   */
  _formatItems(items, stream, indent, allowance, context, level) {
    indent += this._indentPerLevel;
    if (this._indentPerLevel > 1) {
      stream.write(" ".repeat(this._indentPerLevel - 1));
    }
    const delimnl = `,\n${" ".repeat(indent)}`;
    let delim = "";
    let width = this._width - indent + 1;
    let maxWidth = this._width - indent + 1;
    let last = false;
    for (let i = 0; i < items.length; i += 1) {
      const ent = items[i];
      last = i === items.length - 1;
      if (last) {
        maxWidth -= allowance;
        width -= allowance;
      }
      if (this._compact) {
        const rep = this._repr(ent, context, level);
        const w = rep.length + 2;
        if (width < w) {
          width = maxWidth;
          if (delim) {
            delim = delimnl;
          }
        }
        if (width >= w) {
          width -= w;
          stream.write(delim);
          delim = ", ";
          stream.write(rep);
          continue;
        }
      }
      stream.write(delim);
      delim = delimnl;
      this._format(ent, stream, indent, last ? allowance : 1, context, level);
    }
  }
}

/** The tuple class, imported lazily to avoid a cycle. */
let PyTupleClass = null;

/** The float class, imported lazily to avoid a cycle. */
let PyFloatClass = null;

/**
 * Load the lazily imported classes.
 */
function loadClasses() {
  if (PyTupleClass === null) {
    const values = require("../py/values.js");
    PyTupleClass = values.PyTuple;
    PyFloatClass = values.PyFloat;
  }
}

/**
 * The id of an object for recursion detection.
 *
 * @param {*} object The object.
 * @returns {number|null} The id.
 */
function idOf(object) {
  if (object === null || typeof object !== "object") return null;
  if (!Object.prototype.hasOwnProperty.call(object, "__pyid")) {
    Object.defineProperty(object, "__pyid", { value: ++idCounter, enumerable: false, configurable: false });
  }
  return object.__pyid;
}

/** The counter for object ids. */
let idCounter = 0;

/**
 * The repr of a recursion, like `_recursion`.
 *
 * @param {*} object The object.
 * @returns {string} The representation.
 */
function recursionRepr(object) {
  const name = className(object);
  return `<Recursion on ${name} with id=${idOf(object)}>`;
}

/**
 * The class name of an object.
 *
 * @param {*} object The object.
 * @returns {string} The name.
 */
function className(object) {
  if (Array.isArray(object)) return "list";
  if (object instanceof Set) return "set";
  if (isPlainObject(object)) return "dict";
  return object.constructor?.name ?? "object";
}

/**
 * Whether an object is a plain object (a Python dict equivalent).
 *
 * @param {*} object The object.
 * @returns {boolean} Whether it is a plain object.
 */
function isPlainObject(object) {
  if (object === null || typeof object !== "object") return false;
  if (Array.isArray(object) || object instanceof Set) return false;
  if (object instanceof require("../py/values.js").PyTuple) return false;
  if (typeof object.pyRepr === "function") return false;
  if (object.constructor === Object) return true;
  return false;
}

/**
 * The repr of an object, using its `pyRepr` method when available.
 *
 * @param {*} object The object.
 * @returns {string} The representation.
 */
function objectRepr(object) {
  if (object !== null && typeof object === "object" && typeof object.pyRepr === "function") {
    return object.pyRepr();
  }
  return pyRepr(object);
}

/**
 * Compare two strings as Python compares tuples of the safe key.
 *
 * @param {string} a The first key.
 * @param {string} b The second key.
 * @returns {number} The comparison.
 */
function safeTupleCompare(a, b) {
  return a < b ? -1 : a > b ? 1 : 0;
}

/**
 * Compare two values as Python's `_safe_key` ordering.
 *
 * @param {*} a The first value.
 * @param {*} b The second value.
 * @returns {number} The comparison.
 */
function safeKeyCompare(a, b) {
  const aStr = typeof a === "string";
  const bStr = typeof b === "string";
  if (aStr && bStr) return a < b ? -1 : a > b ? 1 : 0;
  if (aStr) return 1;
  if (bStr) return -1;
  return 0;
}

/**
 * Split a string into lines, keeping the line endings, like `str.splitlines(True)`.
 *
 * @param {string} s The string.
 * @returns {string[]} The lines.
 */
function splitLinesKeepEnds(s) {
  const out = [];
  let start = 0;
  for (let i = 0; i < s.length; i += 1) {
    const c = s[i];
    if (c === "\n" || c === "\r" || c === "\v" || c === "\f" || c === "\x1c" || c === "\x1d" || c === "\x1e" || c === "\x85" || c === "\u2028" || c === "\u2029") {
      let end = i + 1;
      if (c === "\r" && s[end] === "\n") end += 1;
      out.push(s.slice(start, end));
      start = end;
      i = end - 1;
    }
  }
  if (start < s.length) out.push(s.slice(start));
  return out;
}

/**
 * Format an object into a pretty-printed representation, like `pprint.pformat`.
 *
 * @param {*} object The object.
 * @param {object} [opts] The options.
 * @returns {string} The text.
 */
function pformat(object, opts = {}) {
  return new PrettyPrinter(opts).pformat(object);
}

/**
 * Pretty-print an object to a string, like `pprint.pprint` into a stream.
 *
 * @param {*} object The object.
 * @param {object} [opts] The options.
 * @returns {string} The text, with a trailing newline.
 */
function pprintFormat(object, opts = {}) {
  return `${pformat(object, opts)}\n`;
}

loadClasses();

module.exports = {
  PrettyPrinter,
  pformat,
  pprintFormat,
};

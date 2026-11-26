/**
 * The option parser, a faithful port of click 8.5's internal `_OptionParser`
 * (originally derived from optparse), including short option bundling and the
 * exact error messages.
 */

const {
  BadArgumentUsage,
  BadOptionUsage,
  NoSuchOption,
  UNSET,
} = require("./core.js");
const { splitOpt } = require("./parameters.js");

const FLAG_NEEDS_VALUE = Symbol("flag_needs_value");

/**
 * A single command line option in the parser.
 */
class ParserOption {
  /**
   * @param {object} obj The click parameter this option belongs to.
   * @param {Array<string>} opts The option strings.
   * @param {string|null} dest The destination name.
   * @param {object} [attrs] Parser attributes: action, nargs, constValue.
   */
  constructor(obj, opts, dest, { action = "store", nargs = 1, constValue = null } = {}) {
    this.shortOpts = [];
    this.longOpts = [];
    this.prefixes = new Set();

    for (const opt of opts) {
      const [prefix] = splitOpt(opt);
      if (!prefix) {
        throw new Error(`Invalid start character for option (${opt})`);
      }
      this.prefixes.add(prefix[0]);
      if (prefix.length === 1 && opt.length === 2) {
        this.shortOpts.push(opt);
      } else {
        this.longOpts.push(opt);
        this.prefixes.add(prefix);
      }
    }
    this.dest = dest;
    this.action = action;
    this.nargs = nargs;
    this.constValue = constValue;
    this.obj = obj;
  }

  /**
   * Whether the option takes a value.
   */
  get takesValue() {
    return this.action === "store" || this.action === "append";
  }

  /**
   * Store the parsed value into the parser state.
   *
   * @param {*} value The value.
   * @param {ParsingState} state The parser state.
   */
  process(value, state) {
    if (this.action === "store") {
      state.opts[this.dest] = value;
    } else if (this.action === "store_const") {
      state.opts[this.dest] = this.constValue;
    } else if (this.action === "append") {
      if (!Array.isArray(state.opts[this.dest])) state.opts[this.dest] = [];
      state.opts[this.dest].push(value);
    } else if (this.action === "append_const") {
      if (!Array.isArray(state.opts[this.dest])) state.opts[this.dest] = [];
      state.opts[this.dest].push(this.constValue);
    } else if (this.action === "count") {
      state.opts[this.dest] = (state.opts[this.dest] ?? 0) + 1;
    } else {
      throw new Error(`unknown action '${this.action}'`);
    }
    state.order.push(this.obj);
  }
}

/**
 * A positional argument in the parser.
 */
class ParserArgument {
  /**
   * @param {object} obj The click argument.
   * @param {string} dest The destination name.
   * @param {number} nargs The number of arguments.
   */
  constructor(obj, dest, nargs = 1) {
    this.dest = dest;
    this.nargs = nargs;
    this.obj = obj;
  }

  /**
   * Store the parsed value into the parser state.
   *
   * @param {*} value The value.
   * @param {ParsingState} state The parser state.
   */
  process(value, state) {
    if (this.nargs > 1) {
      const holes = value.filter((v) => v === UNSET).length;
      if (holes === value.length) {
        value = UNSET;
      } else if (holes !== 0) {
        throw new BadArgumentUsage(`Argument '${this.dest}' takes ${this.nargs} values.`);
      }
    }
    if (Array.isArray(value) && value.length === 0) value = UNSET;
    state.opts[this.dest] = value;
    state.order.push(this.obj);
  }
}

/**
 * The mutable state while parsing.
 */
class ParsingState {
  /**
   * @param {Array<string>} rargs The remaining arguments.
   */
  constructor(rargs) {
    this.opts = {};
    this.largs = [];
    this.rargs = [...rargs];
    this.order = [];
  }
}

/**
 * The option parser.
 */
class Parser {
  /**
   * @param {Context} ctx The context, or null.
   */
  constructor(ctx = null) {
    this.ctx = ctx;
    this.allowInterspersedArgs = ctx === null ? true : ctx.allowInterspersedArgs;
    this.ignoreUnknownOptions = ctx === null ? false : ctx.ignoreUnknownOptions;
    this.shortOpt = new Map();
    this.longOpt = new Map();
    this.optPrefixes = new Set(["-", "--"]);
    /** @type {Array<ParserArgument>} */
    this.args = [];
  }

  /**
   * Add an option.
   *
   * @param {object} obj The parameter.
   * @param {Array<string>} opts The option strings.
   * @param {string|null} dest The destination.
   * @param {object} [attrs] Parser attributes.
   */
  addOption(obj, opts, dest, attrs = {}) {
    const option = new ParserOption(obj, opts, dest, attrs);
    for (const prefix of option.prefixes) this.optPrefixes.add(prefix);
    for (const opt of option.shortOpts) this.shortOpt.set(opt, option);
    for (const opt of option.longOpts) this.longOpt.set(opt, option);
  }

  /**
   * Add a positional argument.
   *
   * @param {object} obj The argument parameter.
   * @param {string} dest The destination.
   * @param {number} [nargs] The number of arguments.
   */
  addArgument(obj, dest, nargs = 1) {
    this.args.push(new ParserArgument(obj, dest, nargs));
  }

  /**
   * Parse an argument list into (values, leftover args, order).
   *
   * @param {Array<string>} args The arguments.
   * @returns {[object, Array<string>, Array<object>]} Values, leftover args and order.
   */
  parseArgs(args) {
    const state = new ParsingState(args);
    this.processArgsForOptions(state);
    this.processArgsForArgs(state);
    return [state.opts, state.largs, state.order];
  }

  /**
   * Distribute positional arguments to the argument slots.
   *
   * @param {ParsingState} state The parser state.
   */
  processArgsForArgs(state) {
    const [pargs, args] = unpackArgs([...state.largs, ...state.rargs], this.args.map((a) => a.nargs));
    this.args.forEach((arg, index) => arg.process(pargs[index], state));
    state.largs = args;
    state.rargs = [];
  }

  /**
   * Process all leading options.
   *
   * @param {ParsingState} state The parser state.
   */
  processArgsForOptions(state) {
    while (state.rargs.length) {
      const arg = state.rargs.shift();
      const arglen = [...arg].length;
      if (arg === "--") return;
      if (this.optPrefixes.has(arg[0]) && arglen > 1) {
        this.processOpts(arg, state);
      } else if (this.allowInterspersedArgs) {
        state.largs.push(arg);
      } else {
        state.rargs.unshift(arg);
        return;
      }
    }
  }

  /**
   * Match a long option.
   *
   * @param {string} opt The option string.
   * @param {string|null} explicitValue An explicitly attached value.
   * @param {ParsingState} state The parser state.
   */
  matchLongOpt(opt, explicitValue, state) {
    if (!this.longOpt.has(opt)) {
      throw new NoSuchOption(opt, null, [...this.longOpt.keys()], this.ctx);
    }
    const option = this.longOpt.get(opt);
    let value;
    if (option.takesValue) {
      if (explicitValue !== null) state.rargs.unshift(explicitValue);
      value = this.getValueFromState(opt, option, state);
    } else if (explicitValue !== null) {
      throw new BadOptionUsage(opt, `Option '${opt}' does not take a value.`);
    } else {
      value = UNSET;
    }
    option.process(value, state);
  }

  /**
   * Match a bundle of short options.
   *
   * @param {string} arg The argument string.
   * @param {ParsingState} state The parser state.
   */
  matchShortOpt(arg, state) {
    let stop = false;
    let i = 1;
    const prefix = arg[0];
    const unknownOptions = [];

    for (const ch of [...arg].slice(1)) {
      const opt = `${prefix}${ch}`;
      const option = this.shortOpt.get(opt);
      i += 1;

      if (!option) {
        if (this.ignoreUnknownOptions) {
          unknownOptions.push(ch);
          continue;
        }
        throw new NoSuchOption(opt, null, null, this.ctx);
      }
      let value;
      if (option.takesValue) {
        if (i < [...arg].length) {
          state.rargs.unshift([...arg].slice(i).join(""));
          stop = true;
        }
        value = this.getValueFromState(opt, option, state);
      } else {
        value = UNSET;
      }
      option.process(value, state);
      if (stop) break;
    }

    if (this.ignoreUnknownOptions && unknownOptions.length) {
      state.largs.push(`${prefix}${unknownOptions.join("")}`);
    }
  }

  /**
   * Take the value for an option from the remaining arguments.
   *
   * @param {string} optionName The option name (for errors).
   * @param {ParserOption} option The parser option.
   * @param {ParsingState} state The parser state.
   * @returns {*} The value.
   */
  getValueFromState(optionName, option, state) {
    const nargs = option.nargs;
    let value;
    if (state.rargs.length < nargs) {
      if (option.obj._flagNeedsValue) {
        value = FLAG_NEEDS_VALUE;
      } else {
        throw new BadOptionUsage(optionName, `Option '${optionName}' requires an argument.`);
      }
    } else if (nargs === 1) {
      const nextRarg = state.rargs[0];
      if (
        option.obj._flagNeedsValue &&
        typeof nextRarg === "string" &&
        this.optPrefixes.has(nextRarg[0]) &&
        nextRarg.length > 1
      ) {
        value = FLAG_NEEDS_VALUE;
      } else {
        value = state.rargs.shift();
      }
    } else {
      value = state.rargs.slice(0, nargs);
      state.rargs.splice(0, nargs);
    }
    return value;
  }

  /**
   * Process an option-looking argument.
   *
   * @param {string} arg The argument string.
   * @param {ParsingState} state The parser state.
   */
  processOpts(arg, state) {
    let explicitValue = null;
    let longOpt;
    if (arg.includes("=")) {
      const eqIndex = arg.indexOf("=");
      longOpt = arg.slice(0, eqIndex);
      explicitValue = arg.slice(eqIndex + 1);
    } else {
      longOpt = arg;
    }

    try {
      this.matchLongOpt(longOpt, explicitValue, state);
    } catch (err) {
      if (err instanceof NoSuchOption) {
        // A one-dash prefix falls back to short option handling.
        if (!this.optPrefixes.has(arg.slice(0, 2))) {
          this.matchShortOpt(arg, state);
          return;
        }
        if (!this.ignoreUnknownOptions) throw err;
        state.largs.push(arg);
        return;
      }
      throw err;
    }
  }
}

/**
 * Distribute arguments to the argument slots, like click's _unpack_args.
 *
 * @param {Array<string>} args The arguments.
 * @param {Array<number>} nargsSpec The nargs for each slot.
 * @returns {[Array<*>, Array<string>]} The values for each slot and leftovers.
 */
function unpackArgs(args, nargsSpec) {
  const a = [...args];
  const spec = [...nargsSpec];
  /** @type {Array<*>} */
  const rv = [];
  let spos = null;

  while (spec.length) {
    const nargs = spec.shift();
    if (nargs === 1) {
      rv.push(a.length ? a.shift() : UNSET);
    } else if (nargs > 1) {
      const x = [];
      for (let i = 0; i < nargs; i += 1) x.push(a.length ? a.shift() : UNSET);
      rv.push(x);
    } else if (nargs < 0) {
      if (spos !== null) throw new TypeError("Cannot have two nargs < 0");
      spos = rv.length;
      rv.push(UNSET);
    }
  }

  if (spos !== null) {
    rv[spos] = [...a];
    a.length = 0;
  }
  return [rv, a];
}

module.exports = {
  Parser,
  ParsingState,
  FLAG_NEEDS_VALUE,
  unpackArgs,
  UNSET,
};

"use strict";

const {
  UsageError,
  BadOptionUsage,
  NoSuchOption,
  NoSuchCommand,
  MissingParameter,
  NoArgsIsHelpError,
  Exit,
} = require("./errors");
const { STRING, BOOL, BoolParamType, IntRange, ParamType, Choice } = require("./types");
const { pyRepr } = require("../py/repr");
const { PyTuple } = require("../py/values");

/** Sentinel for a value that has not been set. */
const UNSET = Symbol("UNSET");

/** Split an option string into its prefix and name. */
function splitOpt(opt) {
  const first = opt[0];
  if (!first) return ["", opt];
  if (!/[a-zA-Z0-9]/.test(first)) {
    if (opt[1] === first) return [opt.slice(0, 2), opt.slice(2)];
    return [first, opt.slice(1)];
  }
  return ["", opt];
}

/** The invocation context of a command. */
class Context {
  /**
   * @param {Command} command The command being invoked.
   * @param {object} [options] Context options.
   */
  constructor(command, options = {}) {
    this.command = command;
    this.parent = options.parent || null;
    this.infoName = options.infoName ?? null;
    this.params = {};
    this.args = [];
    this.protectedArgs = [];
    this.resilientParsing = options.resilientParsing ?? false;
    this.obj = options.obj ?? (this.parent ? this.parent.obj : null);
    const settings = command.contextSettings || {};
    this.helpOptionNames =
      options.helpOptionNames ||
      settings.helpOptionNames ||
      (this.parent ? this.parent.helpOptionNames : ["--help"]);
    this.ignoreUnknownOptions = settings.ignoreUnknownOptions ?? options.ignoreUnknownOptions ?? false;
    this.allowInterspersedArgs = settings.allowInterspersedArgs ?? !(command instanceof Group);
    this.allowExtraArgs = settings.allowExtraArgs ?? command instanceof Group;
    this.invokedSubcommand = null;
  }

  /** @returns {string} The full command path, e.g. `bump-my-version bump`. */
  get commandPath() {
    let path = this.infoName || "";
    if (this.parent) path = `${this.parent.commandPath} ${path}`.trim();
    return path;
  }

  /** @returns {string} The rendered help page. */
  getHelp() {
    return this.command.getHelp(this);
  }

  /** @returns {string} The rendered usage line. */
  getUsage() {
    return this.command.getUsage(this);
  }

  /** Raise a {@link UsageError} for this context. */
  fail(message) {
    throw new UsageError(message, this);
  }

  /** Exit the program with the given status. */
  exit(code = 0) {
    throw new Exit(code);
  }
}

/** Base class for options and arguments. */
class Parameter {
  /**
   * @param {string[]} paramDecls The parameter declarations.
   * @param {object} [attrs] Parameter attributes.
   */
  constructor(paramDecls, attrs = {}) {
    this.type = attrs.type || null;
    this.required = attrs.required ?? false;
    this.callback = attrs.callback || null;
    this.nargs = attrs.nargs ?? 1;
    this.multiple = attrs.multiple ?? false;
    this.exposeValue = attrs.exposeValue ?? true;
    this.default = attrs.default === undefined ? null : attrs.default;
    this.isEager = attrs.isEager ?? false;
    this.metavar = attrs.metavar ?? null;
    this.envvar = attrs.envvar ?? null;
    this.hidden = attrs.hidden ?? false;
    this.allowFromAutoenv = attrs.allowFromAutoenv ?? true;
    this.deprecated = attrs.deprecated ?? false;
    this.paramDecls = paramDecls;
  }

  /** @returns {string} The error hint shown in messages. */
  getErrorHint() {
    return this.opts.map((opt) => pyRepr(opt)).join(" / ");
  }

  /** @returns {string} The metavar for help output. */
  makeMetavar() {
    if (this.metavar !== null) return this.metavar;
    let metavar = this.type.getMetavar(this);
    if (metavar === null || metavar === undefined) metavar = this.type.name.toUpperCase();
    if (this.nargs !== 1) metavar += "...";
    return metavar;
  }

  /** Resolve the value from the environment. */
  resolveEnvvarValue(env) {
    if (!this.envvar) return null;
    if (typeof this.envvar === "string") {
      const rv = env[this.envvar];
      if (rv) return rv;
      return null;
    }
    for (const name of this.envvar) {
      const rv = env[name];
      if (rv) return rv;
    }
    return null;
  }

  /** Resolve and split the environment value. */
  valueFromEnvvar(env) {
    const rv = this.resolveEnvvarValue(env);
    if (rv !== null && this.nargs !== 1) return this.type.splitEnvvarValue(rv);
    return rv;
  }

  /** Convert and validate a value against the type, nargs and multiple. */
  typeCastValue(ctx, value) {
    if (value === null) return this.multiple || this.nargs === -1 ? new PyTuple([]) : value;
    const convertOne = (item) => this.type.convert(item, this, ctx);
    let convert;
    if (this.nargs === 1 || this.type.isComposite) convert = convertOne;
    else if (this.nargs === -1) convert = (items) => new PyTuple(Array.from(items).map(convertOne));
    else {
      convert = (items) => {
        const list = Array.from(items);
        if (list.length !== this.nargs) {
          throw new UsageError(`Takes ${this.nargs} values but ${list.length} was given.`, ctx);
        }
        return new PyTuple(list.map(convertOne));
      };
    }
    if (!this.multiple) return convert(value);
    const items = value instanceof PyTuple ? value.toArray() : Array.from(value);
    return new PyTuple(items.map((item) => convert(item)));
  }

  /** Is the value missing? */
  valueIsMissing(value) {
    if (value === UNSET || value === null) return true;
    if ((this.nargs !== 1 || this.multiple) && value instanceof PyTuple && value.length === 0) return true;
    return false;
  }

  /** Collect the value from the parser, environment or default. */
  consumeValue(ctx, opts, env) {
    let value = Object.prototype.hasOwnProperty.call(opts, this.name) ? opts[this.name] : UNSET;
    let source = value !== UNSET ? "COMMANDLINE" : "DEFAULT";
    if (value === UNSET) {
      const envvarValue = this.valueFromEnvvar(env);
      if (envvarValue !== null && envvarValue !== undefined) {
        value = envvarValue;
        source = "ENVIRONMENT";
      }
    }
    if (value === UNSET) {
      const defaultValue = this.getDefault(ctx);
      if (defaultValue !== null && defaultValue !== undefined) {
        value = defaultValue;
        source = "DEFAULT";
      } else if (defaultValue === null) {
        value = null;
      }
    }
    return [value, source];
  }

  /** @returns {*} The parameter default. */
  getDefault() {
    return typeof this.default === "function" ? this.default() : this.default;
  }

  /** Process a parsed value: cast, check and run the callback. */
  processValue(ctx, value) {
    let result = value;
    if (result === UNSET) {
      if (this.multiple || this.nargs === -1) result = new PyTuple([]);
    } else {
      result = this.typeCastValue(ctx, result);
    }
    if (this.required && this.valueIsMissing(result)) {
      throw new MissingParameter("", ctx, this, this.paramTypeName);
    }
    if (this.callback) {
      result = this.callback(ctx, this, result === UNSET ? null : result);
    }
    return result;
  }

  /** Process the parse result and store it in the context. */
  handleParseResult(ctx, opts, args, env) {
    const [value] = this.consumeValue(ctx, opts, env);
    const processed = this.processValue(ctx, value);
    if (this.exposeValue) ctx.params[this.name] = processed === UNSET ? null : processed;
    return args;
  }
}

/** A command line option. */
class Option extends Parameter {
  /**
   * @param {string[]} paramDecls The option declarations.
   * @param {object} [attrs] Option attributes.
   */
  constructor(paramDecls, attrs = {}) {
    super(paramDecls, attrs);
    this.paramTypeName = "option";
    this.help = attrs.help ?? null;
    this.showDefault = attrs.showDefault ?? null;
    this.showEnvvar = attrs.showEnvvar ?? false;
    this.count = attrs.count ?? false;
    this.prompt = attrs.prompt ?? false;
    this.flagNeedsValue = attrs.flagNeedsValue ?? false;
    const parsed = this.parseDecls(paramDecls, attrs.exposeValue ?? true);
    this.name = parsed.name;
    this.opts = parsed.opts;
    this.secondaryOpts = parsed.secondaryOpts;

    let isFlag = attrs.isFlag;
    let flagValue = attrs.flagValue;
    if (isFlag === undefined || isFlag === null) {
      if (this.secondaryOpts.length) {
        isFlag = true;
        flagValue = flagValue === undefined ? true : flagValue;
      } else if (flagValue !== undefined && flagValue !== null) {
        isFlag = true;
      } else {
        isFlag = false;
      }
    }
    this.isFlag = Boolean(isFlag);
    this.isBoolFlag = this.isFlag && (flagValue === undefined || flagValue === null || typeof flagValue === "boolean");
    this.flagValue = flagValue === undefined ? (this.isFlag ? true : null) : flagValue;

    if (this.count) {
      if (!this.type) this.type = new IntRange(0n, null);
      if (this.default === null || this.default === undefined) this.default = 0n;
    }
    if (this.isFlag && !this.count) {
      if (this.default === null && attrs.default === undefined) this.default = false;
      if (!this.type) this.type = BOOL;
    }
    if (!this.type) this.type = STRING;
    if (this.multiple && this.default === null && attrs.default === undefined) this.default = new PyTuple([]);
  }

  /** Parse option declarations into a name, primary and secondary options. */
  parseDecls(decls, exposeValue) {
    const opts = [];
    const secondaryOpts = [];
    let name = null;
    for (const decl of decls) {
      if (!decl) continue;
      if (!decl.startsWith("-")) {
        name = decl;
        continue;
      }
      if (decl.includes("/")) {
        const [first, second] = decl.split("/");
        opts.push(first.trim());
        if (second.trim()) secondaryOpts.push(second.trim());
        if (name === null) name = splitOpt(first.trim())[1].replace(/-/g, "_").toLowerCase();
      } else {
        opts.push(decl);
        const [, possibleName] = splitOpt(decl);
        if (name === null || (decl.startsWith("--") && name.length < possibleName.length)) {
          if (name === null || decl.startsWith("--")) name = possibleName.replace(/-/g, "_").toLowerCase();
        }
      }
    }
    if (name === null && exposeValue) throw new Error(`Could not determine name for option ${decls.join(", ")}`);
    return { name, opts, secondaryOpts };
  }

  /** @returns {boolean} Does the option consume a value? */
  get takesValue() {
    return !this.isFlag && !this.count;
  }

  /** Resolve the value from the environment, handling flags. */
  valueFromEnvvar(env) {
    const rv = this.resolveEnvvarValue(env);
    if (rv === null || rv === undefined) return null;
    if (this.isFlag && !this.isBoolFlag) {
      if (rv === this.flagValue) return this.flagValue;
      const parsed = BoolParamType.strToBool(rv);
      if (parsed === null) return null;
      return parsed ? this.flagValue : false;
    }
    const valueDepth = (this.nargs !== 1 ? 1 : 0) + (this.multiple ? 1 : 0);
    if (valueDepth > 0) {
      let multiRv = this.type.splitEnvvarValue(rv);
      if (this.multiple && this.nargs !== 1) {
        const batched = [];
        for (let i = 0; i < multiRv.length; i += this.nargs) batched.push(new PyTuple(multiRv.slice(i, i + this.nargs)));
        multiRv = batched;
      }
      return new PyTuple(multiRv);
    }
    return rv;
  }

  /** Add this option to the parser. */
  addToParser(parser) {
    let action = "store";
    if (this.count) action = "count";
    else if (this.isFlag) action = "store_const";
    if (this.multiple) action = action === "store" ? "append" : "append_const";
    parser.addOption(this, this.opts, this.name, action, this.nargs, this.isFlag ? this.flagValue : null);
    if (this.secondaryOpts.length) {
      const secondaryAction = this.multiple ? "append_const" : "store_const";
      parser.addOption(this, this.secondaryOpts, this.name, secondaryAction, this.nargs, false);
    }
  }
}

/** A positional command line argument. */
class Argument extends Parameter {
  /**
   * @param {string[]} paramDecls The argument declarations.
   * @param {object} [attrs] Argument attributes.
   */
  constructor(paramDecls, attrs = {}) {
    super(paramDecls, attrs);
    this.paramTypeName = "argument";
    const name = paramDecls[0];
    this.name = name.replace(/-/g, "_").toLowerCase();
    this.opts = [name];
    this.secondaryOpts = [];
    if (attrs.required === undefined || attrs.required === null) {
      this.required = attrs.default === undefined || attrs.default === null ? this.nargs > 0 : false;
    }
    if (!this.type) this.type = STRING;
    if (this.nargs === -1 && (this.default === null || this.default === undefined)) this.default = new PyTuple([]);
  }

  /** @returns {string} The error hint shown in messages. */
  getErrorHint() {
    return pyRepr(this.makeMetavar());
  }

  /** @returns {string} The metavar for help output. */
  makeMetavar() {
    if (this.metavar !== null) return this.metavar;
    let varName = this.type.getMetavar(this);
    if (!varName) varName = this.name.toUpperCase();
    const alreadyBracketed = varName.startsWith("[") && varName.endsWith("]");
    if (!this.required && !alreadyBracketed) varName = `[${varName}]`;
    if (this.nargs !== 1) varName += "...";
    return varName;
  }

  /** Add this argument to the parser. */
  addToParser(parser) {
    parser.addArgument(this, this.name, this.nargs);
  }
}

/** The click option parser. */
class OptionParser {
  /** @param {Context|null} ctx The context the parser belongs to. */
  constructor(ctx = null) {
    this.ctx = ctx;
    this.allowInterspersedArgs = ctx ? ctx.allowInterspersedArgs : true;
    this.ignoreUnknownOptions = ctx ? ctx.ignoreUnknownOptions : false;
    this.shortOpt = new Map();
    this.longOpt = new Map();
    this.optPrefixes = new Set(["-", "--"]);
    this.args = [];
  }

  /** Register an option with the parser. */
  addOption(obj, opts, dest, action = "store", nargs = 1, constValue = null) {
    const option = { obj, opts, dest, action, nargs, const: constValue };
    for (const opt of opts) {
      const [prefix] = splitOpt(opt);
      this.optPrefixes.add(prefix);
      if (prefix.length === 1 && opt.length === 2) this.shortOpt.set(opt, option);
      else this.longOpt.set(opt, option);
    }
  }

  /** Register a positional argument with the parser. */
  addArgument(obj, dest, nargs = 1) {
    this.args.push({ obj, dest, nargs });
  }

  /**
   * Parse the command line arguments.
   *
   * @param {string[]} args The arguments.
   * @returns {{opts: object, largs: string[], order: object[]}} The parse result.
   */
  parseArgs(args) {
    const state = { opts: {}, largs: [], rargs: args.slice(), order: [] };
    try {
      this.processArgsForOptions(state);
      this.processArgsForArgs(state);
    } catch (error) {
      if (!(this.ctx && this.ctx.resilientParsing)) throw error;
    }
    return { opts: state.opts, largs: state.largs, order: state.order };
  }

  /** Consume the positional arguments. */
  processArgsForArgs(state) {
    const [pargs, args] = unpackArgs(state.largs.concat(state.rargs), this.args.map((arg) => arg.nargs));
    this.args.forEach((arg, index) => {
      const value = pargs[index];
      if (value !== UNSET) state.opts[arg.dest] = value;
      state.order.push(arg.obj);
    });
    state.largs = args;
    state.rargs = [];
  }

  /** Consume the options. */
  processArgsForOptions(state) {
    while (state.rargs.length) {
      const arg = state.rargs.shift();
      if (arg === "--") return;
      if (this.optPrefixes.has(arg.slice(0, 1)) && arg.length > 1) {
        this.processOpts(arg, state);
      } else if (this.allowInterspersedArgs) {
        state.largs.push(arg);
      } else {
        state.rargs.unshift(arg);
        return;
      }
    }
  }

  /** Store a parsed value in the state according to the action. */
  processValue(option, value, state) {
    const { dest, action } = option;
    if (action === "store") {
      state.opts[dest] = value;
    } else if (action === "store_const") {
      state.opts[dest] = option.const;
    } else if (action === "append") {
      const current = state.opts[dest];
      const items = current ? current.toArray() : [];
      items.push(value);
      state.opts[dest] = new PyTuple(items);
    } else if (action === "append_const") {
      const current = state.opts[dest];
      const items = current ? current.toArray() : [];
      items.push(option.const);
      state.opts[dest] = new PyTuple(items);
    } else if (action === "count") {
      state.opts[dest] = (state.opts[dest] || 0n) + 1n;
    }
    if (option.obj) state.order.push(option.obj);
  }

  /** Match a long option. */
  matchLongOpt(opt, explicitValue, state) {
    if (!this.longOpt.has(opt)) {
      throw new NoSuchOption(opt, null, Array.from(this.longOpt.keys()), this.ctx);
    }
    const option = this.longOpt.get(opt);
    let value;
    if (option.obj.takesValue) {
      if (explicitValue !== null && explicitValue !== undefined) state.rargs.unshift(explicitValue);
      value = this.getValueFromState(opt, option, state);
    } else if (explicitValue !== null && explicitValue !== undefined) {
      throw new BadOptionUsage(opt, `Option ${pyRepr(opt)} does not take a value.`, this.ctx);
    } else {
      value = null;
    }
    this.processValue(option, value, state);
  }

  /** Match one or more short options. */
  matchShortOpt(arg, state) {
    let stop = false;
    let i = 1;
    const prefix = arg[0];
    const unknownOptions = [];
    for (const char of arg.slice(1)) {
      const opt = `${prefix}${char}`;
      const option = this.shortOpt.get(opt);
      i += 1;
      if (!option) {
        if (this.ignoreUnknownOptions) {
          unknownOptions.push(char);
          continue;
        }
        throw new NoSuchOption(opt, null, null, this.ctx);
      }
      let value;
      if (option.obj.takesValue) {
        if (i < arg.length) {
          state.rargs.unshift(arg.slice(i));
          stop = true;
        }
        value = this.getValueFromState(opt, option, state);
      } else {
        value = null;
      }
      this.processValue(option, value, state);
      if (stop) break;
    }
    if (this.ignoreUnknownOptions && unknownOptions.length) {
      state.largs.push(`${prefix}${unknownOptions.join("")}`);
    }
  }

  /** Get the value for an option from the remaining arguments. */
  getValueFromState(optionName, option, state) {
    const nargs = option.nargs;
    if (state.rargs.length < nargs) {
      if (option.obj.flagNeedsValue) return UNSET;
      const plural = nargs === 1 ? `Option ${pyRepr(optionName)} requires an argument.` : `Option ${pyRepr(optionName)} requires ${nargs} arguments.`;
      throw new BadOptionUsage(optionName, plural, this.ctx);
    }
    if (nargs === 1) return state.rargs.shift();
    const value = new PyTuple(state.rargs.slice(0, nargs));
    state.rargs.splice(0, nargs);
    return value;
  }

  /** Process a single option argument. */
  processOpts(arg, state) {
    let explicitValue = null;
    let longOpt = arg;
    if (arg.includes("=")) {
      const index = arg.indexOf("=");
      longOpt = arg.slice(0, index);
      explicitValue = arg.slice(index + 1);
    }
    try {
      this.matchLongOpt(longOpt, explicitValue, state);
    } catch (error) {
      if (!(error instanceof NoSuchOption)) throw error;
      if (!this.optPrefixes.has(arg.slice(0, 2))) {
        this.matchShortOpt(arg, state);
        return;
      }
      if (!this.ignoreUnknownOptions) throw error;
      state.largs.push(arg);
    }
  }
}

/**
 * Unpack arguments according to an nargs specification.
 *
 * @param {string[]} args The arguments.
 * @param {number[]} nargsSpec The nargs of each positional parameter.
 * @returns {[Array, string[]]} The unpacked values and the remaining arguments.
 */
function unpackArgs(args, nargsSpec) {
  const queue = args.slice();
  const spec = nargsSpec.slice();
  const rv = [];
  let spos = null;
  const fetch = () => {
    if (spos === null) return queue.length ? queue.shift() : UNSET;
    return queue.length ? queue.pop() : UNSET;
  };
  while (spec.length) {
    const nargs = spos === null ? spec.shift() : spec.pop();
    if (nargs === 1) {
      rv.push(fetch());
    } else if (nargs > 1) {
      const values = [];
      for (let i = 0; i < nargs; i++) values.push(fetch());
      if (spos !== null) values.reverse();
      rv.push(new PyTuple(values));
    } else if (nargs < 0) {
      if (spos !== null) throw new TypeError("Cannot have two nargs < 0");
      spos = rv.length;
      rv.push(null);
    }
  }
  if (spos !== null) {
    const remaining = spec.reduce((sum, value) => sum + value, 0);
    const values = queue.splice(0, Math.max(0, queue.length - remaining));
    rv[spos] = new PyTuple(values);
    const reversed = [];
    for (let i = rv.length - 1; i > spos; i--) reversed.push(rv[i]);
    reversed.reverse();
    for (let i = 0; i < reversed.length; i++) rv[spos + 1 + i] = reversed[i];
  }
  return [rv, queue];
}

/**
 * Order parameters for processing: eager parameters first, then by the order
 * they appeared on the command line (click's `iter_params_for_processing`).
 *
 * @param {Parameter[]} invocationOrder The parameters in invocation order.
 * @param {Parameter[]} declarationOrder The parameters in declaration order.
 * @returns {Parameter[]} The processing order.
 */
function iterParamsForProcessing(invocationOrder, declarationOrder) {
  return declarationOrder
    .map((param, index) => ({ param, index }))
    .sort((left, right) => {
      const leftEager = left.param.isEager ? 0 : 1;
      const rightEager = right.param.isEager ? 0 : 1;
      if (leftEager !== rightEager) return leftEager - rightEager;
      const leftIndex = invocationOrder.indexOf(left.param);
      const rightIndex = invocationOrder.indexOf(right.param);
      const leftKey = leftIndex === -1 ? Infinity : leftIndex;
      const rightKey = rightIndex === -1 ? Infinity : rightIndex;
      if (leftKey !== rightKey) return leftKey - rightKey;
      return left.index - right.index;
    })
    .map((item) => item.param);
}

/** A click command. */
class Command {
  /**
   * @param {string} name The command name.
   * @param {object} [options] Command options.
   */
  constructor(name, options = {}) {
    this.name = name;
    this.callback = options.callback || null;
    this.params = options.params || [];
    this.help = options.help ?? null;
    this.shortHelp = options.shortHelp ?? null;
    this.epilog = options.epilog ?? null;
    this.contextSettings = options.contextSettings || {};
    this.addHelpOption = options.addHelpOption ?? true;
    this.noArgsIsHelp = options.noArgsIsHelp ?? false;
    this.deprecated = options.deprecated ?? false;
    this.hidden = options.hidden ?? false;
    this._helpOption = null;
  }

  /** @returns {Parameter[]} All parameters including the help option. */
  getParams(ctx) {
    const params = this.params.slice();
    const helpOption = this.getHelpOption(ctx);
    if (helpOption) params.push(helpOption);
    return params;
  }

  /** @returns {Option|null} The help option, created on demand. */
  getHelpOption(ctx) {
    const names = ctx ? ctx.helpOptionNames : ["--help"];
    if (!names.length || !this.addHelpOption) return null;
    if (this._helpOption === null) {
      this._helpOption = new Option(names, {
        isFlag: true,
        exposeValue: false,
        isEager: true,
        help: "Show this message and exit.",
        callback: (context, param, value) => {
          if (value && !context.resilientParsing) {
            process.stdout.write(context.getHelp() + "\n");
            context.exit();
          }
          return value;
        },
      });
    }
    return this._helpOption;
  }

  /** @returns {string[]} The usage pieces after the program name. */
  collectUsagePieces(ctx) {
    const rv = [];
    if (this.getParams(ctx).some((param) => param instanceof Option && !param.hidden)) rv.push("[OPTIONS]");
    for (const param of this.getParams(ctx)) {
      if (param instanceof Argument) {
        const metavar = param.makeMetavar();
        if (metavar) rv.push(metavar);
      }
    }
    return rv;
  }

  /** Create the invocation context. */
  makeContext(infoName, args, parent = null, extra = {}) {
    const ctx = new Context(this, { infoName, parent, ...extra });
    this.parseArgs(ctx, args);
    return ctx;
  }

  /** Parse the arguments into the context. */
  parseArgs(ctx, args) {
    if (!args.length && this.noArgsIsHelp && !ctx.resilientParsing) {
      throw new NoArgsIsHelpError(ctx);
    }
    const parser = this.makeParser(ctx);
    const { opts, largs, order } = parser.parseArgs(args);
    for (const param of iterParamsForProcessing(order, this.getParams(ctx))) {
      param.handleParseResult(ctx, opts, largs, process.env);
    }
    if (largs.length && !ctx.allowExtraArgs && !ctx.resilientParsing) {
      ctx.fail(`Got unexpected extra argument${largs.length !== 1 ? "s" : ""} (${largs.join(" ")})`);
    }
    ctx.args = largs;
    return largs;
  }

  /** Build the option parser. */
  makeParser(ctx) {
    const parser = new OptionParser(ctx);
    for (const param of this.getParams(ctx)) param.addToParser(parser, ctx);
    return parser;
  }

  /** Invoke the command callback, attaching the context to usage errors. */
  invoke(ctx) {
    if (!this.callback) return null;
    try {
      return this.callback(ctx.params, ctx);
    } catch (error) {
      if (error instanceof UsageError && error.ctx === null) error.ctx = ctx;
      throw error;
    }
  }

  /** @returns {string} The help page. */
  getHelp(ctx) {
    // Imported here because the help renderer inspects commands and parameters.
    const { formatHelp } = require("./richhelp");
    return formatHelp(this, ctx);
  }

  /** @returns {string} The usage line. */
  getUsage(ctx) {
    const { formatUsageOnly } = require("./richhelp");
    return formatUsageOnly(this, ctx);
  }

  /** @returns {string} The short help shown in a command list. */
  getShortHelpStr(limit = 45) {
    if (this.shortHelp) return this.shortHelp;
    if (this.help) return this.help.split("\n\n")[0].trim();
    return "";
  }
}

/** A click group of subcommands. */
class Group extends Command {
  /**
   * @param {string} name The group name.
   * @param {object} [options] Group options.
   */
  constructor(name, options = {}) {
    super(name, options);
    this.commands = new Map();
    this.noArgsIsHelp = options.noArgsIsHelp ?? true;
    this.invokeWithoutCommand = options.invokeWithoutCommand ?? false;
    this.subcommandMetavar = options.subcommandMetavar || "COMMAND [ARGS]...";
  }

  /** Register a subcommand. */
  addCommand(command, name = null) {
    this.commands.set(name || command.name, command);
  }

  /** @returns {string[]} The sorted command names. */
  listCommands() {
    return Array.from(this.commands.keys()).sort();
  }

  /** @returns {Command|null} The command with the given name. */
  getCommand(ctx, name) {
    return this.commands.get(name) || null;
  }

  /** @returns {string[]} The usage pieces after the program name. */
  collectUsagePieces(ctx) {
    const rv = super.collectUsagePieces(ctx);
    rv.push(this.subcommandMetavar);
    return rv;
  }

  /** Parse the group arguments, leaving the subcommand for later. */
  parseArgs(ctx, args) {
    if (!args.length && this.noArgsIsHelp && !ctx.resilientParsing) {
      throw new NoArgsIsHelpError(ctx);
    }
    const rest = super.parseArgs(ctx, args);
    ctx.protectedArgs = rest.slice(0, 1);
    ctx.args = rest.slice(1);
    return ctx.args;
  }

  /** Resolve a subcommand from the remaining arguments. */
  resolveCommand(ctx, args) {
    const cmdName = String(args[0]);
    const cmd = this.getCommand(ctx, cmdName);
    if (!cmd && !ctx.resilientParsing) {
      if (splitOpt(cmdName)[0]) this.parseArgs(ctx, args);
      ctx.fail(`No such command ${pyRepr(cmdName)}.`);
    }
    return [cmd ? cmdName : null, cmd, args.slice(1)];
  }

  /** Invoke the group callback and then the subcommand. */
  invoke(ctx) {
    const args = ctx.protectedArgs.concat(ctx.args);
    if (!args.length) {
      if (this.invokeWithoutCommand) return super.invoke(ctx);
      throw new NoArgsIsHelpError(ctx);
    }
    super.invoke(ctx);
    const [cmdName, cmd, remaining] = this.resolveCommand(ctx, args);
    ctx.invokedSubcommand = cmdName;
    const subCtx = cmd.makeContext(cmdName, remaining, ctx);
    return cmd.invoke(subCtx);
  }
}

module.exports = {
  Context,
  Command,
  Group,
  Option,
  Argument,
  Parameter,
  OptionParser,
  ParamType,
  Choice,
  IntRange,
  UNSET,
  splitOpt,
  unpackArgs,
  iterParamsForProcessing,
};

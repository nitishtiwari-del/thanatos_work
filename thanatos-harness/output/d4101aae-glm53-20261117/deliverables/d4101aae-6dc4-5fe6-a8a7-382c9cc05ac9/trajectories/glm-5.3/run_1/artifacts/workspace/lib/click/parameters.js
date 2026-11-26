/**
 * Parameters (options and arguments) mirroring click 8.5: declaration parsing,
 * value consumption from the command line, environment and defaults, type
 * conversion and metavar generation.
 */

const { UNSET, BadParameter, MissingParameter, UsageError } = require("./core.js");
const { BoolParamType, IntRange, StringParamType } = require("./types.js");

/**
 * Split an option declaration into prefix and value (click's _split_opt).
 *
 * @param {string} opt The declaration.
 * @returns {[string, string]} Prefix and value.
 */
function splitOpt(opt) {
  const first = opt.slice(0, 1);
  if (/^[a-zA-Z0-9]/.test(opt)) return ["", opt];
  if (opt.slice(1, 2) === first) return [opt.slice(0, 2), opt.slice(2)];
  return [first, opt.slice(1)];
}

/**
 * The base parameter: an option or an argument.
 */
class Parameter {
  /**
   * @param {Array<string>} paramDecls The declarations.
   * @param {object} [opts] Parameter attributes.
   */
  constructor(paramDecls, opts = {}) {
    this.paramTypeName = "parameter";
    const [name, opts_, secondaryOpts] = this.parseDecls(paramDecls, opts.exposeValue !== false);
    this.name = name;
    this.opts = opts_;
    this.secondaryOpts = secondaryOpts;
    this.type = opts.type ?? new StringParamType();
    this.required = opts.required ?? false;
    this.default = opts.default !== undefined ? opts.default : UNSET;
    this.multiple = opts.multiple ?? false;
    this.nargs = opts.nargs ?? 1;
    this.envvar = opts.envvar ?? null;
    this.allowFromAutoenv = opts.allowFromAutoenv ?? true;
    this.help = opts.help ?? null;
    this.hidden = opts.hidden ?? false;
    this.callback = opts.callback ?? null;
    this.exposeValue = opts.exposeValue ?? true;
    this.isEager = opts.isEager ?? false;
    this.metavar = opts.metavar ?? null;
    this.showDefault = opts.showDefault ?? null;
    this.showEnvvar = opts.showEnvvar ?? false;
    this.showChoices = opts.showChoices ?? true;
    this.deprecated = opts.deprecated ?? false;
  }

  /**
   * Parse the declarations into a name and option lists.
   *
   * @param {Array<string>} decls The declarations.
   * @param {boolean} exposeValue Whether the value is exposed to the callback.
   * @returns {[string, Array<string>, Array<string>]} Name, opts, secondary opts.
   */
  parseDecls(decls, exposeValue) {
    if (!decls.length) {
      if (!exposeValue) return ["", [], []];
      throw new TypeError("Argument is marked as exposed, but does not have a name.");
    }
    if (decls.length === 1) {
      return [decls[0].replace(/-/g, "_").toLowerCase(), [decls[0]], []];
    }
    throw new TypeError(
      `Arguments take exactly one parameter declaration, got ${decls.length}: ${decls}.`,
    );
  }

  /**
   * The human readable parameter name.
   */
  get humanReadableName() {
    return this.name;
  }

  /**
   * Generate the metavar for this parameter.
   *
   * @param {Context} ctx The context.
   * @returns {string} The metavar.
   */
  makeMetavar(ctx) {
    if (this.metavar !== null) return this.metavar;
    let metavar = this.type.getMetavar(this, ctx);
    if (metavar === null) metavar = this.type.name.toUpperCase();
    if (this.nargs !== 1) metavar += "...";
    return metavar;
  }

  /**
   * Pieces of the usage line contributed by this parameter.
   *
   * @param {Context} ctx The context.
   * @returns {Array<string>} The usage pieces.
   */
  // eslint-disable-next-line no-unused-vars
  getUsagePieces(ctx) {
    return [];
  }

  /**
   * The error hint, like click's Parameter.get_error_hint.
   *
   * @param {Context|null} ctx The context.
   * @returns {string} The hint.
   */
  getErrorHint(ctx) {
    const hintList = this.opts && this.opts.length ? this.opts : [this.humanReadableName];
    return hintList.map((x) => `'${x}'`).join(" / ");
  }

  /**
   * Resolve the value from the environment variable.
   *
   * @param {Context} ctx The context.
   * @returns {string|null} The raw value.
   */
  // eslint-disable-next-line no-unused-vars
  resolveEnvvarValue(ctx) {
    if (this.envvar !== null) {
      const value = process.env[this.envvar];
      if (value) return value;
    }
    return null;
  }

  /**
   * Process the value from the environment variable into the final form.
   *
   * @param {Context} ctx The context.
   * @returns {*|null} The value, or null when unset.
   */
  valueFromEnvvar(ctx) {
    const rv = this.resolveEnvvarValue(ctx);
    if (rv === null) return null;
    const valueDepth = (this.nargs !== 1 ? 1 : 0) + (this.multiple ? 1 : 0);
    if (valueDepth > 0) {
      return rv.split(/\s+/).filter((s) => s !== "");
    }
    return rv;
  }

  /**
   * The default value from the context's default map.
   *
   * @param {Context} ctx The context.
   * @returns {*} The mapped default, or UNSET.
   */
  lookupDefault(ctx) {
    if (ctx.defaultMap !== null && Object.prototype.hasOwnProperty.call(ctx.defaultMap, this.name)) {
      return ctx.defaultMap[this.name];
    }
    return UNSET;
  }

  /**
   * The default value from the context map or the parameter itself.
   *
   * @param {Context} ctx The context.
   * @returns {*} The default.
   */
  getDefault(ctx) {
    const defaultMapValue = this.lookupDefault(ctx);
    if (defaultMapValue !== UNSET) return defaultMapValue;
    return this.default;
  }

  /**
   * Consume the value from the parser state, environment, default map or
   * default, in that order of precedence.
   *
   * @param {Context} ctx The context.
   * @param {object} opts The parsed options.
   * @returns {[*, string]} The value and its source.
   */
  consumeValue(ctx, opts) {
    let value = Object.prototype.hasOwnProperty.call(opts, this.name) ? opts[this.name] : UNSET;
    let source = value !== UNSET ? "COMMANDLINE" : "DEFAULT";
    if (value === UNSET) {
      const envvarValue = this.valueFromEnvvar(ctx);
      if (envvarValue !== null) {
        value = envvarValue;
        source = "ENVIRONMENT";
      }
    }
    if (value === UNSET) {
      const defaultMapValue = ctx.lookupDefault(this.name);
      if (defaultMapValue !== UNSET || ctx.defaultMapHas(this.name)) {
        value = defaultMapValue;
        source = "DEFAULT_MAP";
        if (typeof value === "string" && this.nargs !== 1) {
          value = value.split(/\s+/).filter((s) => s !== "");
        }
      }
    }
    if (value === UNSET) {
      const defaultValue = this.getDefault(ctx);
      if (defaultValue !== UNSET) {
        value = defaultValue;
        source = "DEFAULT";
      }
    }
    return [value, source];
  }

  /**
   * Cast a value through the parameter's type, honouring nargs and multiple.
   *
   * @param {Context} ctx The context.
   * @param {*} value The value.
   * @returns {*} The cast value.
   */
  typeCastValue(ctx, value) {
    if (value === null) {
      if (this.multiple || this.nargs === -1) return [];
      return value;
    }
    const convertOne = (v) => this.type.convert(v, this, ctx);
    if (this.nargs === 1) {
      if (this.multiple) return asArray(value).map(convertOne);
      return convertOne(value);
    }
    const values = asArray(value).map(convertOne);
    if (this.nargs === -1) return values;
    if (values.length !== this.nargs) {
      throw new BadParameter(
        `Takes ${this.nargs} values but ${values.length === 1 ? "1 was given" : `${values.length} were given`}.`,
        { ctx, param: this },
      );
    }
    return values;
  }

  /**
   * Check whether a value counts as missing.
   *
   * @param {*} value The value.
   * @returns {boolean} Whether the value is missing.
   */
  valueIsMissing(value) {
    if (value === UNSET) return true;
    if ((this.nargs !== 1 || this.multiple) && Array.isArray(value) && value.length === 0) {
      return true;
    }
    return false;
  }

  /**
   * Process a consumed value: cast, check for missing, run the callback.
   *
   * @param {Context} ctx The context.
   * @param {*} value The value.
   * @returns {*} The processed value.
   */
  processValue(ctx, value) {
    if (value === UNSET) {
      if (this.multiple || this.nargs === -1) value = [];
    } else {
      value = this.typeCastValue(ctx, value);
    }
    if (this.required && this.valueIsMissing(value)) {
      throw new MissingParameter({ ctx, param: this });
    }
    if (this.callback !== null) {
      value = this.callback(ctx, this, value === UNSET ? null : value);
    }
    return value;
  }

  /**
   * Handle the parsed result: consume, process and store in the context.
   *
   * @param {Context} ctx The context.
   * @param {object} opts The parsed options.
   * @returns {Array<*>} The value and remaining args.
   */
  handleParseResult(ctx, opts) {
    let value;
    try {
      const [consumed, source] = this.consumeValue(ctx, opts);
      ctx.setParameterSource(this.name, source);
      value = this.processValue(ctx, consumed);
    } catch (err) {
      if (err instanceof UsageError && err.ctx === null) err.ctx = ctx;
      if (err instanceof BadParameter && err.param === null) err.param = this;
      throw err;
    }
    if (this.exposeValue) {
      ctx.params[this.name] = value;
    }
    return [value, ctx.args];
  }
}

/**
 * An option: a parameter prefixed with `-` or `--`.
 */
class Option extends Parameter {
  /**
   * @param {Array<string>} paramDecls The declarations.
   * @param {object} [opts] Option attributes.
   */
  constructor(paramDecls, opts = {}) {
    super(paramDecls, opts);
    this.paramTypeName = "option";
    if (opts.isFlag === undefined) {
      this.isFlag = opts.flagValue !== undefined || this.secondaryOpts.length > 0;
    } else {
      this.isFlag = opts.isFlag;
    }
    this.flagValue = opts.flagValue !== undefined ? opts.flagValue : UNSET;
    // click's _pick_type: a flag without an explicit type whose flag value is
    // unset or boolean is a boolean flag.
    if (
      opts.type === undefined &&
      this.isFlag &&
      !opts.count &&
      (this.flagValue === UNSET || typeof this.flagValue === "boolean")
    ) {
      this.type = new BoolParamType();
    }
    this.count = opts.count ?? false;
    if (this.count && opts.type === undefined) {
      this.type = new IntRange({ min: 0 });
      if (this.default === UNSET) this.default = 0;
    }
    this.prompt = null;
    this._flagNeedsValue = false;
  }

  /**
   * Whether this option is a boolean flag, like click's `is_bool_flag`:
   * a flag whose type is the boolean parameter type.
   */
  get isBoolFlag() {
    return this.isFlag && this.type instanceof BoolParamType;
  }

  /**
   * The value used when the flag is activated without a value.
   */
  get flagActivationValue() {
    return this.flagValue === UNSET ? true : this.flagValue;
  }

  /**
   * Parse declarations, separating negative flags into secondary opts.
   *
   * @param {Array<string>} decls The declarations.
   * @param {boolean} exposeValue Whether the value is exposed.
   * @returns {[string, Array<string>, Array<string>]} Name, opts, secondary opts.
   */
  parseDecls(decls, exposeValue) {
    const opts = [];
    const secondaryOpts = [];
    /** @type {string|null} */
    let name = null;
    const possibleNames = [];

    for (const decl of decls) {
      if (/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(decl)) {
        if (name !== null) throw new TypeError(`Name '${name}' defined twice`);
        name = decl;
      } else {
        const splitChar = decl.slice(0, 1) === "/" ? ";" : "/";
        if (decl.includes(splitChar)) {
          const [first, ...rest] = decl.split(splitChar);
          const second = rest.join(splitChar);
          const firstTrimmed = first.replace(/\s+$/, "");
          if (firstTrimmed) {
            possibleNames.push(splitOpt(firstTrimmed));
            opts.push(firstTrimmed);
          }
          const secondTrimmed = second.replace(/^\s+/, "");
          if (secondTrimmed) secondaryOpts.push(secondTrimmed);
          if (firstTrimmed === secondTrimmed) {
            throw new TypeError(`Boolean option '${decl}' cannot use the same flag for true/false.`);
          }
        } else {
          possibleNames.push(splitOpt(decl));
          opts.push(decl);
        }
      }
    }

    if (name === null && possibleNames.length) {
      possibleNames.sort((a, b) => b[0].length - a[0].length);
      const candidate = possibleNames[0][1].replace(/-/g, "_").toLowerCase();
      if (/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(candidate)) name = candidate;
    }
    if (name === null) {
      if (!exposeValue) return ["", opts, secondaryOpts];
      throw new TypeError(`Could not determine name for option with declarations ${JSON.stringify(decls)}`);
    }
    if (!opts.length && !secondaryOpts.length) {
      throw new TypeError(
        `No options defined but a name was passed (${name}). Did you mean to declare an argument instead? Did you mean to pass '--${name}'?`,
      );
    }
    return [name, opts, secondaryOpts];
  }

  /**
   * Generate the metavar for this option, like `Parameter.make_metavar`.
   *
   * Options use the type's name (or the type's own metavar), with no brackets.
   *
   * @param {Context} ctx The context.
   * @returns {string} The metavar.
   */
  makeMetavar(ctx) {
    if (this.metavar !== null) return this.metavar;
    let metavar = this.type.getMetavar(this, ctx);
    if (metavar === null) metavar = this.type.name.toUpperCase();
    if (this.nargs !== 1) metavar += "...";
    return metavar;
  }

  /**
   * The human readable name (metavar or upper-cased name).
   */
  get humanReadableName() {
    if (this.metavar !== null) return this.metavar;
    return this.name.toUpperCase();
  }

  /**
   * The error hint, like `Option.get_error_hint`, including the env var.
   *
   * @param {Context|null} ctx The context.
   * @returns {string} The hint.
   */
  getErrorHint(ctx) {
    let result = super.getErrorHint(ctx);
    if (this.showEnvvar && this.envvar !== null) {
      result += ` (env var: '${this.envvar}')`;
    }
    return result;
  }

  /**
   * Resolve the envvar, honouring allow_from_autoenv.
   *
   * @param {Context} ctx The context.
   * @returns {string|null} The raw envvar value.
   */
  resolveEnvvarValue(ctx) {
    const rv = super.resolveEnvvarValue(ctx);
    if (rv !== null) return rv;
    if (this.allowFromAutoenv && ctx.autoEnvvarPrefix !== null && this.name) {
      const envvar = `${ctx.autoEnvvarPrefix}_${this.name.toUpperCase()}`;
      const value = process.env[envvar];
      if (value) return value;
    }
    return null;
  }

  /**
   * Process the envvar value: non-boolean flags analyse the value and
   * multi-value parameters split it.
   *
   * @param {Context} ctx The context.
   * @returns {*|null} The value.
   */
  valueFromEnvvar(ctx) {
    const rv = this.resolveEnvvarValue(ctx);
    if (rv === null) return null;
    if (this.isFlag && !this.isBoolFlag) {
      if (rv === this.flagValue) return this.flagValue;
      const parsed = BoolParamType.strToBool(rv);
      if (parsed === null) return null;
      return parsed ? this.flagValue : false;
    }
    const valueDepth = (this.nargs !== 1 ? 1 : 0) + (this.multiple ? 1 : 0);
    if (valueDepth > 0) {
      return rv.split(/\s+/).filter((s) => s !== "");
    }
    return rv;
  }

  /**
   * Process the value, resolving boolean flags without a value to false.
   *
   * @param {Context} ctx The context.
   * @param {*} value The value.
   * @returns {*} The processed value.
   */
  processValue(ctx, value) {
    if (this.isFlag && !this.required && this.isBoolFlag && value === UNSET) {
      value = false;
      if (this.callback !== null) value = this.callback(ctx, this, value);
      return value;
    }
    return super.processValue(ctx, value);
  }

  /**
   * Add this option to a parser, mirroring click's Option.add_to_parser.
   *
   * @param {Parser} parser The parser.
   * @param {Context} ctx The context.
   */
  // eslint-disable-next-line no-unused-vars
  addToParser(parser, ctx) {
    let action;
    if (this.multiple) action = "append";
    else if (this.count) action = "count";
    else action = "store";

    if (this.isFlag) {
      action = `${action}_const`;
      if (this.isBoolFlag && this.secondaryOpts.length) {
        parser.addOption(this, this.opts, this.name, { action, constValue: true });
        parser.addOption(this, this.secondaryOpts, this.name, { action, constValue: false });
      } else {
        parser.addOption(this, this.opts, this.name, { action, constValue: this.flagActivationValue });
      }
    } else {
      parser.addOption(this, this.opts, this.name, { action, nargs: this.nargs });
    }
  }
}

/**
 * A positional argument.
 */
class Argument extends Parameter {
  /**
   * @param {Array<string>} paramDecls The declarations (a single name).
   * @param {object} [opts] Argument attributes.
   */
  constructor(paramDecls, opts = {}) {
    let required = opts.required;
    if (required === undefined) {
      required = opts.default !== undefined ? false : (opts.nargs ?? 1) > 0;
    }
    super(paramDecls, { ...opts, required });
    this.paramTypeName = "argument";
  }

  /**
   * Generate the metavar for this argument, adding brackets when optional.
   *
   * @param {Context} ctx The context.
   * @returns {string} The metavar.
   */
  makeMetavar(ctx) {
    if (this.metavar !== null) return this.metavar;
    let var_ = this.type.getMetavar(this, ctx);
    if (!var_) var_ = this.name.toUpperCase();
    const alreadyBracketed = var_.startsWith("[") && var_.endsWith("]");
    if (this.deprecated) var_ += "!";
    if (!this.required && !alreadyBracketed) var_ = `[${var_}]`;
    if (this.nargs !== 1) var_ += "...";
    return var_;
  }

  /**
   * The human readable name (upper-cased argument name).
   */
  get humanReadableName() {
    if (this.metavar !== null) return this.metavar;
    return this.name.toUpperCase();
  }

  /**
   * The error hint, like `Argument.get_error_hint`.
   *
   * @param {Context|null} ctx The context.
   * @returns {string} The hint.
   */
  getErrorHint(ctx) {
    if (ctx !== null && ctx !== undefined) return `'${this.makeMetavar(ctx)}'`;
    return `'${this.humanReadableName}'`;
  }

  /**
   * Usage pieces: the metavar.
   *
   * @param {Context} ctx The context.
   * @returns {Array<string>} The usage pieces.
   */
  getUsagePieces(ctx) {
    return [this.makeMetavar(ctx)];
  }

  /**
   * Add this argument to a parser.
   *
   * @param {Parser} parser The parser.
   * @param {Context} ctx The context.
   */
  // eslint-disable-next-line no-unused-vars
  addToParser(parser, ctx) {
    parser.addArgument(this, this.name, this.nargs);
  }
}

/**
 * Coerce a value to an array.
 *
 * @param {*} value The value.
 * @returns {Array<*>} The array.
 */
function asArray(value) {
  if (Array.isArray(value)) return value;
  return [value];
}

module.exports = {
  Argument,
  Option,
  Parameter,
  asArray,
  splitOpt,
  UNSET,
};

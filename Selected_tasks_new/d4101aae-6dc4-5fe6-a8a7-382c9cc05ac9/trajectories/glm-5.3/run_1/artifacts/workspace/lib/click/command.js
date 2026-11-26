/**
 * Commands and groups mirroring click 8.5: context creation, parameter
 * processing, subcommand resolution and the main entry point, including
 * rich-click's error and help printing.
 */

const {
  BadParameter,
  ClickException,
  Exit,
  NoArgsIsHelpError,
  NoSuchCommand,
  UNSET,
  UsageError,
  getCloseMatches,
} = require("./core.js");
const { Option, Argument, splitOpt } = require("./parameters.js");
const { Parser } = require("./parser.js");
const helpRendering = require("./rich-click.js");

/**
 * The context for one command invocation.
 */
class Context {
  /**
   * @param {Command} command The command.
   * @param {string|null} infoName The command name as invoked.
   * @param {Context|null} [parent] The parent context.
   * @param {object} [extra] Extra context settings from the command.
   */
  constructor(command, infoName, parent = null, extra = {}) {
    this.command = command;
    this.infoName = infoName;
    this.parent = parent;
    this.params = {};
    this.args = [];
    this.protectedArgs = [];
    this.defaultMap = extra.defaultMap ?? null;
    this.autoEnvvarPrefix = extra.autoEnvvarPrefix ?? null;
    this.helpOptionNames = extra.helpOptionNames ?? (parent !== null ? parent.helpOptionNames : ["--help"]);
    this.allowInterspersedArgs =
      extra.allowInterspersedArgs ?? command.allowInterspersedArgs;
    this.ignoreUnknownOptions = extra.ignoreUnknownOptions ?? command.ignoreUnknownOptions;
    this.allowExtraArgs = extra.allowExtraArgs ?? command.allowExtraArgs;
    this.resilientParsing = extra.resilientParsing ?? false;
    this.parameterSources = {};
    this.invokedSubcommand = null;
    this.commandPath =
      parent === null || parent.commandPath === ""
        ? String(infoName ?? command.name ?? "")
        : `${parent.commandPath} ${infoName ?? command.name ?? ""}`;
  }

  /**
   * The root context.
   */
  get root() {
    let ctx = this;
    while (ctx.parent !== null) ctx = ctx.parent;
    return ctx;
  }

  /**
   * Look up a default in the default map.
   *
   * @param {string} name The parameter name.
   * @returns {*} The value or UNSET.
   */
  lookupDefault(name) {
    if (this.defaultMap !== null && Object.prototype.hasOwnProperty.call(this.defaultMap, name)) {
      return this.defaultMap[name];
    }
    return UNSET;
  }

  /**
   * Whether the default map has a key (even when its value is undefined).
   *
   * @param {string} name The parameter name.
   * @returns {boolean} Whether the key exists.
   */
  defaultMapHas(name) {
    return this.defaultMap !== null && Object.prototype.hasOwnProperty.call(this.defaultMap, name);
  }

  /**
   * Record the source of a parameter value.
   *
   * @param {string} name The parameter name.
   * @param {string} source The source name.
   */
  setParameterSource(name, source) {
    this.parameterSources[name] = source;
  }

  /**
   * The parameter source for a name, or null.
   *
   * @param {string} name The parameter name.
   * @returns {string|null} The source.
   */
  getParameterSource(name) {
    return this.parameterSources[name] ?? null;
  }

  /**
   * The help option names not shadowed by other parameters.
   *
   * @returns {Array<string>} The available help option names.
   */
  get helpOptionNamesAvailable() {
    const names = [...new Set(this.helpOptionNames)];
    for (const param of this.command.params) {
      for (const name of [...param.opts, ...param.secondaryOpts]) {
        const prefix = name.startsWith("--") ? "--" : "-";
        const bare = name.slice(prefix.length);
        const idx = names.indexOf(`${prefix}${bare}`);
        if (idx !== -1) names.splice(idx, 1);
      }
    }
    return names;
  }

  /**
   * The help option, or null when disabled.
   *
   * @returns {Option|null} The help option.
   */
  get helpOption() {
    const names = this.helpOptionNamesAvailable;
    if (!names.length || !this.command.addHelpOption) return null;
    if (this.command._helpOption === null) {
      this.command._helpOption = new Option(names, {
        isFlag: true,
        exposeValue: false,
        isEager: true,
        help: "Show this message and exit.",
        callback: (ctx, param, value) => {
          if (value && !ctx.resilientParsing) {
            const { getHelpText } = require("./rich-click.js");
            process.stdout.write(`${getHelpText(ctx)}\n`);
            throw new Exit(0);
          }
          return value;
        },
      });
    }
    return this.command._helpOption;
  }

  /**
   * Print the help and exit.
   */
  getHelp() {
    return helpRendering.getHelpText(this);
  }

  /**
   * Exit the program with a status code.
   *
   * @param {number} [code] The exit code.
   */
  exit(code = 0) {
    throw new Exit(code);
  }

  /**
   * Raise a usage error with this context attached.
   *
   * @param {string} message The message.
   */
  fail(message) {
    throw new UsageError(message, this);
  }

  /**
   * Invoke a callback with the given arguments.
   *
   * @param {Function} callback The callback.
   * @param {...*} callArgs The arguments.
   * @returns {*} The callback's return value.
   */
  invoke(callback, ...callArgs) {
    return callback(...callArgs);
  }
}

/**
 * A single command with parameters and a callback.
 */
class Command {
  /**
   * @param {object} [opts] Command attributes.
   */
  constructor({
    name = null,
    callback = null,
    params = [],
    help = null,
    contextSettings = {},
    addHelpOption = true,
    noArgsIsHelp = false,
    allowInterspersedArgs = true,
    ignoreUnknownOptions = false,
    deprecated = null,
    aliases = null,
  } = {}) {
    this.name = name;
    this.callback = callback;
    this.params = [...params];
    this.help = help;
    this.contextSettings = { ...contextSettings };
    this.addHelpOption = addHelpOption;
    this.noArgsIsHelp = noArgsIsHelp;
    this.allowInterspersedArgs = allowInterspersedArgs;
    this.ignoreUnknownOptions = ignoreUnknownOptions;
    this.deprecated = deprecated;
    this.aliases = aliases;
    this._helpOption = null;
    this.optionsMetavar = "[OPTIONS]";
    this.allowExtraArgs = false;
  }

  /**
   * Whether this command is a group with subcommands.
   */
  get isGroup() {
    return false;
  }

  /**
   * All parameters of this command (including the help option).
   *
   * @param {Context} ctx The context.
   * @returns {Array<Parameter>} The parameters.
   */
  getParams(ctx) {
    const params = [...this.params];
    const helpOption = ctx.helpOption;
    if (helpOption !== null) params.push(helpOption);
    return params;
  }

  /**
   * Collect the pieces of the usage line.
   *
   * @param {Context} ctx The context.
   * @returns {Array<string>} The usage pieces.
   */
  collectUsagePieces(ctx) {
    const rv = [];
    if (this.optionsMetavar) rv.push(this.optionsMetavar);
    for (const param of this.getParams(ctx)) rv.push(...param.getUsagePieces(ctx));
    return rv;
  }

  /**
   * Make the parser for this command.
   *
   * @param {Context} ctx The context.
   * @returns {Parser} The parser.
   */
  makeParser(ctx) {
    const parser = new Parser(ctx);
    for (const param of this.getParams(ctx)) param.addToParser(parser, ctx);
    return parser;
  }

  /**
   * Parse the arguments for this command.
   *
   * @param {Context} ctx The context.
   * @param {Array<string>} args The arguments.
   * @returns {Array<string>} The remaining arguments.
   */
  parseArgs(ctx, args) {
    if (!args.length && this.noArgsIsHelp) {
      throw new NoArgsIsHelpError(ctx);
    }
    const parser = this.makeParser(ctx);
    const [opts, argsLeft, paramOrder] = parser.parseArgs(args);

    for (const param of iterParamsForProcessing(paramOrder, this.getParams(ctx))) {
      param.handleParseResult(ctx, opts);
    }

    for (const [name, value] of Object.entries(ctx.params)) {
      if (value === UNSET) ctx.params[name] = null;
    }

    if (argsLeft.length && !ctx.allowExtraArgs) {
      const all = argsLeft.map(String).join(" ");
      const plural = argsLeft.length === 1 ? "" : "s";
      ctx.fail(`Got unexpected extra argument${plural} (${all})`);
    }

    ctx.args = argsLeft;
    return argsLeft;
  }

  /**
   * Invoke this command's callback with the parsed parameters.
   *
   * Like click's `Context.invoke`, usage errors raised by the callback get
   * this context attached when they do not have one.
   *
   * @param {Context} ctx The context.
   * @returns {*} The callback's return value.
   */
  invoke(ctx) {
    if (this.callback === null) return undefined;
    try {
      return this.callback(ctx, { ...ctx.params });
    } catch (err) {
      if (err instanceof UsageError && (err.ctx === null || err.ctx === undefined)) {
        err.ctx = ctx;
      }
      throw err;
    }
  }

  /**
   * Make the context for an invocation of this command.
   *
   * @param {string|null} infoName The command name as invoked.
   * @param {Array<string>} args The arguments.
   * @param {Context|null} [parent] The parent context.
   * @returns {Context} The context.
   */
  makeContext(infoName, args, parent = null) {
    const extra = { ...this.contextSettings };
    const ctx = new Context(this, infoName, parent, extra);
    this.parseArgs(ctx, args);
    return ctx;
  }
}

/**
 * A group of subcommands.
 */
class Group extends Command {
  /**
   * @param {object} [opts] Command attributes.
   */
  constructor(opts = {}) {
    super({ ...opts, noArgsIsHelp: opts.noArgsIsHelp ?? true });
    this.commands = new Map();
    this.subcommandMetavar = "COMMAND [ARGS]...";
    this.allowInterspersedArgs = false;
    this.allowExtraArgs = true;
  }

  /**
   * Whether this command is a group with subcommands.
   */
  get isGroup() {
    return true;
  }

  /**
   * Add a subcommand.
   *
   * @param {Command} command The command.
   * @param {string} [name] An alternative name.
   */
  addCommand(command, name = null) {
    const cmdName = name ?? command.name;
    if (command.name === null) command.name = cmdName;
    this.commands.set(cmdName, command);
  }

  /**
   * List the subcommand names, sorted like click.
   *
   * @param {Context} ctx The context.
   * @returns {Array<string>} The command names.
   */
  // eslint-disable-next-line no-unused-vars
  listCommands(ctx) {
    return [...this.commands.keys()].sort();
  }

  /**
   * Get a subcommand by name.
   *
   * @param {Context} ctx The context.
   * @param {string} cmdName The command name.
   * @returns {Command|null} The command.
   */
  // eslint-disable-next-line no-unused-vars
  getCommand(ctx, cmdName) {
    return this.commands.get(cmdName) ?? null;
  }

  /**
   * Collect the usage pieces including the subcommand metavar.
   *
   * @param {Context} ctx The context.
   * @returns {Array<string>} The usage pieces.
   */
  collectUsagePieces(ctx) {
    const rv = super.collectUsagePieces(ctx);
    rv.push(this.subcommandMetavar);
    return rv;
  }

  /**
   * Resolve a subcommand from the arguments.
   *
   * @param {Context} ctx The context.
   * @param {Array<string>} args The arguments.
   * @returns {[string|null, Command|null, Array<string>]} Name, command, args.
   */
  resolveCommand(ctx, args) {
    const cmdName = args[0];
    const cmd = this.getCommand(ctx, cmdName);

    if (cmd === null && !ctx.resilientParsing) {
      if (splitOpt(cmdName)[0]) {
        this.parseArgs(ctx, args);
      }
      throw new NoSuchCommand(cmdName, null, [...this.commands.keys()], ctx);
    }
    return [cmdName, cmd, args.slice(1)];
  }

  /**
   * Parse the arguments, separating the subcommand name from its arguments.
   *
   * @param {Context} ctx The context.
   * @param {Array<string>} args The arguments.
   * @returns {Array<string>} The remaining arguments.
   */
  parseArgs(ctx, args) {
    if (!args.length && this.noArgsIsHelp) {
      throw new NoArgsIsHelpError(ctx);
    }
    const rest = super.parseArgs(ctx, args);
    if (rest.length) {
      ctx.protectedArgs = [rest[0]];
      ctx.args = rest.slice(1);
    }
    return ctx.args;
  }

  /**
   * Invoke the group: dispatch to the resolved subcommand.
   *
   * @param {Context} ctx The context.
   * @returns {*} The subcommand's return value.
   */
  invoke(ctx) {
    if (!ctx.protectedArgs.length) {
      ctx.fail("Missing command.");
    }
    const args = [...ctx.protectedArgs, ...ctx.args];
    ctx.args = [];
    ctx.protectedArgs = [];

    const [cmdName, cmd, cmdArgs] = this.resolveCommand(ctx, args);
    ctx.invokedSubcommand = cmdName;
    const subCtx = cmd.makeContext(cmdName, cmdArgs, ctx);
    return cmd.invoke(subCtx);
  }
}

/**
 * Order the parameters for processing: eager ones first, then by invocation
 * order, then by declaration order.
 *
 * @param {Array<Parameter>} invocationOrder The order params were invoked in.
 * @param {Array<Parameter>} declarationOrder The declared order.
 * @returns {Array<Parameter>} The processing order.
 */
function iterParamsForProcessing(invocationOrder, declarationOrder) {
  const invocationIndex = new Map();
  invocationOrder.forEach((param, index) => {
    if (!invocationIndex.has(param)) invocationIndex.set(param, index);
  });
  return [...declarationOrder]
    .map((param, index) => ({ param, index }))
    .sort((a, b) => {
      const aEager = a.param.isEager ? 0 : 1;
      const bEager = b.param.isEager ? 0 : 1;
      if (aEager !== bEager) return aEager - bEager;
      const aIdx = invocationIndex.has(a.param) ? invocationIndex.get(a.param) : Infinity;
      const bIdx = invocationIndex.has(b.param) ? invocationIndex.get(b.param) : Infinity;
      if (aIdx !== bIdx) return aIdx - bIdx;
      return a.index - b.index;
    })
    .map((item) => item.param);
}

module.exports = {
  Command,
  Context,
  Group,
  iterParamsForProcessing,
  main,
  UNSET,
  Exit,
  ClickException,
  UsageError,
  NoArgsIsHelpError,
  Option,
  Argument,
  getCloseMatches,
};

/**
 * Run a command like rich-click's `RichCommand.main`: parse, dispatch and
 * handle errors, printing help or error output exactly as the original does.
 *
 * @param {Command} command The command to run.
 * @param {Array<string>} [args] The arguments (defaults to process.argv).
 * @param {string} [progName] The program name.
 * @returns {number} The exit code.
 */
function main(command, args = null, progName = null) {
  if (args === null) {
    args = process.argv.slice(2);
  }
  if (progName === null) {
    progName = detectProgramName();
  }
  try {
    try {
      const ctx = command.makeContext(progName, args, null);
      command.invoke(ctx);
      return 0;
    } catch (err) {
      if (err instanceof Exit) {
        return err.exitCode;
      }
      if (err instanceof NoArgsIsHelpError) {
        process.stdout.write(`${err.message}\n`);
        return err.exitCode;
      }
      if (err instanceof ClickException) {
        helpRendering.printError(err, command);
        return err.exitCode;
      }
      throw err;
    }
  } catch (err) {
    if (err instanceof Exit) {
      return err.exitCode;
    }
    throw err;
  }
}

/**
 * Detect the program name like click's _detect_program_name.
 *
 * @returns {string} The program name.
 */
function detectProgramName() {
  const path = require("node:path");
  const argv0 = process.argv[0] ?? "bump-my-version";
  const name = path.basename(argv0);
  if (name === "node" || name === "node.exe") {
    const script = process.argv[1] ?? "";
    return path.basename(script, path.extname(script)) || "bump-my-version";
  }
  return name;
}

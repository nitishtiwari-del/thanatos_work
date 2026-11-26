/**
 * The bump-my-version command line interface: the command group with its
 * subcommands, options and help texts, mirroring bumpversion/cli.py and
 * bumpversion/cli_options.py.
 */

const { Group, Command, Context, Option, Argument, main } = require("../click/command.js");
const { Choice, StringParamType, BoolParamType } = require("../click/types.js");
const { Exit, UsageError, BadOptionUsage, BadArgumentUsage } = require("../click/core.js");
const { getHelpText } = require("../click/rich-click.js");
const { VERSION } = require("./version.js");
const config = require("./config/index.js");
const { findConfigFile } = require("./config/files.js");
const { getOverrides } = require("./utils.js");
const { setupLogging, getIndentedLogger, printInfo } = require("./ui.js");
const bumpModule = require("./bump.js");
const { doShow } = require("./show.js");
const { visualize } = require("./visualize.js");
const { ConfigOption, configOption } = require("./click_config.js");
const filesModule = require("./files.js");
const { ConfiguredFile, resolveFileConfig } = filesModule;
const { getContext } = require("./context.js");

const logger = getIndentedLogger("bumpversion.cli");

/**
 * The help option callback: print help and exit.
 *
 * @param {Context} ctx The context.
 * @param {Option} param The parameter.
 * @param {boolean} value The value.
 * @returns {boolean} The value.
 */
function helpCallback(ctx, param, value) {
  if (value && !ctx.resilientParsing) {
    process.stdout.write(`${getHelpText(ctx)}\n`);
    throw new Exit(0);
  }
  return value;
}

// ---------------------------------------------------------------------------
// Shared options
// ---------------------------------------------------------------------------

/**
 * Build the `--config-file` option.
 *
 * @returns {ConfigOption} The option.
 */
function config_file_option() {
  return new ConfigOption(["--config-file"], {
    envvar: "BUMPVERSION_CONFIG_FILE",
    help: "Config file to read most of the variables from.",
  });
}

/**
 * Build the `-v/--verbose` count option.
 *
 * @returns {Option} The option.
 */
function verbose_option() {
  return new Option(["-v", "--verbose"], {
    count: true,
    required: false,
    envvar: "BUMPVERSION_VERBOSE",
    help: "Print verbose logging to stderr. Can specify several times for more verbosity.",
  });
}

/**
 * Build the `--allow-dirty/--no-allow-dirty` tri-state option.
 *
 * @returns {Option} The option.
 */
function allow_dirty_option() {
  return new Option(["--allow-dirty/--no-allow-dirty"], {
    default: null,
    required: false,
    envvar: "BUMPVERSION_ALLOW_DIRTY",
    help: "Don't abort if working directory is dirty, or explicitly abort if dirty.",
  });
}

/**
 * Build the `--current-version` option.
 *
 * @returns {Option} The option.
 */
function current_version_option() {
  return new Option(["--current-version"], {
    metavar: "VERSION",
    required: false,
    envvar: "BUMPVERSION_CURRENT_VERSION",
    help: "Version that needs to be updated",
  });
}

/**
 * Build the `--new-version` option.
 *
 * @param {string} [help] The help text.
 * @returns {Option} The option.
 */
function new_version_option(help = "New version that should be in the files") {
  return new Option(["--new-version"], {
    metavar: "VERSION",
    required: false,
    envvar: "BUMPVERSION_NEW_VERSION",
    help,
  });
}

/**
 * Build the `--to` option.
 *
 * @returns {Option} The option.
 */
function to_option() {
  return new Option(["--to", "to_value"], {
    metavar: "VALUE",
    required: false,
    envvar: "BUMPVERSION_TO",
    help:
      "Set the VERSION_PART to this value instead of incrementing it. " +
      "Use `--new-version` to replace the whole version.",
  });
}

/**
 * Build the `--parse` option.
 *
 * @returns {Option} The option.
 */
function parse_option() {
  return new Option(["--parse"], {
    metavar: "REGEX",
    required: false,
    envvar: "BUMPVERSION_PARSE",
    help: "Regex parsing the version string",
  });
}

/**
 * Build the multiple `--serialize` option.
 *
 * @returns {Option} The option.
 */
function serialize_option() {
  return new Option(["--serialize"], {
    metavar: "FORMAT",
    multiple: true,
    required: false,
    envvar: "BUMPVERSION_SERIALIZE",
    help: "How to format what is parsed back to a version",
  });
}

/**
 * Build the `--search` option.
 *
 * @returns {Option} The option.
 */
function search_option() {
  return new Option(["--search"], {
    metavar: "SEARCH",
    required: false,
    envvar: "BUMPVERSION_SEARCH",
    help: "Template for complete string to search",
  });
}

/**
 * Build the `--replace` option.
 *
 * @returns {Option} The option.
 */
function replace_str_option() {
  return new Option(["--replace"], {
    metavar: "REPLACE",
    required: false,
    envvar: "BUMPVERSION_REPLACE",
    help: "Template for complete string to replace",
  });
}

/**
 * Build the `--regex/--no-regex` tri-state option.
 *
 * @returns {Option} The option.
 */
function regex_option() {
  return new Option(["--regex/--no-regex"], {
    default: null,
    envvar: "BUMPVERSION_REGEX",
    help:
      "Treat the search parameter as a regular expression or explicitly do not treat it as a regular expression.",
  });
}

/**
 * Build the `--no-configured-files` flag.
 *
 * @returns {Option} The option.
 */
function no_configured_files_option() {
  return new Option(["--no-configured-files"], {
    isFlag: true,
    envvar: "BUMPVERSION_NO_CONFIGURED_FILES",
    help:
      "Only replace the version in files specified on the command line, " +
      "ignoring the files from the configuration file.",
  });
}

/**
 * Build the `--dry-run` flag.
 *
 * @returns {Option} The option.
 */
function dry_run_option() {
  return new Option(["--dry-run", "-n"], {
    isFlag: true,
    envvar: "BUMPVERSION_DRY_RUN",
    help: "Don't write any files, just pretend.",
  });
}

/**
 * Build the `--ignore-missing-files` option, either a flag or a tri-state.
 *
 * @param {boolean} isFlag Whether to build the flag variant.
 * @returns {Option} The option.
 */
function ignore_missing_files_option(isFlag) {
  if (isFlag) {
    return new Option(["--ignore-missing-files"], {
      isFlag: true,
      envvar: "BUMPVERSION_IGNORE_MISSING_FILES",
      help: "Ignore any missing files when searching and replacing in files.",
    });
  }
  return new Option(["--ignore-missing-files/--no-ignore-missing-files"], {
    default: null,
    envvar: "BUMPVERSION_IGNORE_MISSING_FILES",
    help: "Ignore any missing files when searching and replacing in files.",
  });
}

/**
 * Build the `--ignore-missing-version` option, either a flag or a tri-state.
 *
 * @param {boolean} isFlag Whether to build the flag variant.
 * @returns {Option} The option.
 */
function ignore_missing_version_option(isFlag) {
  if (isFlag) {
    return new Option(["--ignore-missing-version"], {
      isFlag: true,
      envvar: "BUMPVERSION_IGNORE_MISSING_VERSION",
      help: "Ignore any Version Not Found errors when searching and replacing in files.",
    });
  }
  return new Option(["--ignore-missing-version/--no-ignore-missing-version"], {
    default: null,
    envvar: "BUMPVERSION_IGNORE_MISSING_VERSION",
    help: "Ignore any Version Not Found errors when searching and replacing in files.",
  });
}

/**
 * Build the `--commit/--no-commit` tri-state option.
 *
 * @returns {Option} The option.
 */
function commit_option() {
  return new Option(["--commit/--no-commit"], {
    default: null,
    envvar: "BUMPVERSION_COMMIT",
    help: "Commit to version control",
  });
}

/**
 * Build the `--tag/--no-tag` tri-state option.
 *
 * @returns {Option} The option.
 */
function tag_option() {
  return new Option(["--tag/--no-tag"], {
    default: null,
    envvar: "BUMPVERSION_TAG",
    help: "Create a tag in version control",
  });
}

/**
 * Build the `--push-tag/--no-push-tag` tri-state option.
 *
 * @returns {Option} The option.
 */
function push_tag_option() {
  return new Option(["--push-tag/--no-push-tag"], {
    default: null,
    envvar: "BUMPVERSION_PUSH_TAG",
    help: "Push the tag to the remote after creation (only works with --tag)",
  });
}

/**
 * Build the `--sign-tags/--no-sign-tags` tri-state option.
 *
 * @returns {Option} The option.
 */
function sign_tags_option() {
  return new Option(["--sign-tags/--no-sign-tags"], {
    default: null,
    envvar: "BUMPVERSION_SIGN_TAGS",
    help: "Sign tags if created",
  });
}

/**
 * Build the `--tag-name` option.
 *
 * @returns {Option} The option.
 */
function tag_name_option() {
  return new Option(["--tag-name"], {
    metavar: "TAG_NAME",
    required: false,
    envvar: "BUMPVERSION_TAG_NAME",
    help: "Tag name (only works with --tag)",
  });
}

/**
 * Build the `--tag-message` option.
 *
 * @returns {Option} The option.
 */
function tag_message_option() {
  return new Option(["--tag-message"], {
    metavar: "TAG_MESSAGE",
    required: false,
    envvar: "BUMPVERSION_TAG_MESSAGE",
    help: "Tag message",
  });
}

/**
 * Build the `-m/--message` option.
 *
 * @returns {Option} The option.
 */
function message_option() {
  return new Option(["-m", "--message"], {
    metavar: "COMMIT_MSG",
    required: false,
    envvar: "BUMPVERSION_MESSAGE",
    help: "Commit message",
  });
}

/**
 * Build the `--commit-args` option.
 *
 * @returns {Option} The option.
 */
function commit_args_option() {
  return new Option(["--commit-args"], {
    metavar: "COMMIT_ARGS",
    required: false,
    envvar: "BUMPVERSION_COMMIT_ARGS",
    help: "Extra arguments to commit command",
  });
}

// ---------------------------------------------------------------------------
// The bump command
// ---------------------------------------------------------------------------

/**
 * The `bump` subcommand: change the version.
 *
 * @param {Context} ctx The context.
 * @param {object} params The parsed parameters.
 */
function bumpCallback(ctx, params) {
  const {
    args,
    config_file: configFile,
    verbose,
    allow_dirty: allowDirty,
    current_version: currentVersion,
    new_version: newVersion,
    to_value: toValue,
    parse,
    serialize,
    search,
    replace,
    regex,
    no_configured_files: noConfiguredFiles,
    ignore_missing_files: ignoreMissingFiles,
    ignore_missing_version: ignoreMissingVersion,
    dry_run: dryRun,
    commit,
    tag,
    push_tag: pushTag,
    sign_tags: signTags,
    tag_name: tagName,
    tag_message: tagMessage,
    message,
    commit_args: commitArgs,
  } = params;

  if (toValue !== null && toValue !== undefined) {
    if (newVersion) {
      throw new BadOptionUsage("to", "--to cannot be used with --new-version.");
    }
    if (!args || !args.length) {
      throw new BadOptionUsage("to", "--to requires a VERSION_PART argument.");
    }
  }

  setupLogging(verbose);

  logger.info(`Starting BumpVersion ${VERSION}`);

  const overrides = getOverrides({
    allow_dirty: allowDirty,
    current_version: currentVersion,
    parse,
    serialize: serialize && serialize.length ? serialize : null,
    search,
    replace,
    commit,
    tag,
    push_tag: pushTag,
    sign_tags: signTags,
    tag_name: tagName,
    tag_message: tagMessage,
    message,
    commit_args: commitArgs,
    ignore_missing_files: ignoreMissingFiles,
    ignore_missing_version: ignoreMissingVersion,
    regex,
  });

  const foundConfigFile = findConfigFile(configFile);
  const cfg = config.getConfiguration(foundConfigFile, overrides);
  let versionPart;
  let files;
  if (args && args.length) {
    if (!Object.keys(cfg.parts).includes(args[0])) {
      throw new BadArgumentUsage(`Unknown version component: ${args[0]}`);
    }
    versionPart = args[0];
    files = args.slice(1);
  } else {
    versionPart = null;
    files = args ?? [];
  }

  cfg.allowDirty = allowDirty !== null && allowDirty !== undefined ? allowDirty : cfg.allowDirty;
  if (!cfg.allowDirty && cfg.scmInfo.tool) {
    cfg.scmInfo.tool.assertNondirty();
  }

  if (noConfiguredFiles) {
    cfg.excludeConfiguredFiles();
  }

  if (files && files.length) {
    cfg.addFiles(files);
    cfg.includedPaths = files;
  }

  logger.dedent();
  bumpModule.doBump(versionPart, newVersion, cfg, foundConfigFile, dryRun, toValue);
}

const bumpCommand = new Command({
  name: "bump",
  help: `Change the version.

ARGS may contain any of the following:

VERSION_PART is the part of the version to increase, e.g. \`minor\`.
Valid values include those given in the \`--serialize\` / \`--parse\` option.

FILES are additional file(s) to modify.
If you want to rewrite only files specified on the command line, use with the
\`--no-configured-files\` option.`,
  contextSettings: { ignoreUnknownOptions: true },
  params: [
    new Argument(["args"], { nargs: -1 }),
    config_file_option(),
    verbose_option(),
    allow_dirty_option(),
    current_version_option(),
    new_version_option(),
    to_option(),
    parse_option(),
    serialize_option(),
    search_option(),
    replace_str_option(),
    regex_option(),
    no_configured_files_option(),
    ignore_missing_files_option(false),
    ignore_missing_version_option(false),
    dry_run_option(),
    commit_option(),
    tag_option(),
    push_tag_option(),
    sign_tags_option(),
    tag_name_option(),
    tag_message_option(),
    message_option(),
    commit_args_option(),
  ],
  callback: bumpCallback,
});

// ---------------------------------------------------------------------------
// The replace command
// ---------------------------------------------------------------------------

/**
 * The `replace` subcommand: replace the version in files.
 *
 * @param {Context} ctx The context.
 * @param {object} params The parsed parameters.
 */
function replaceCallback(ctx, params) {
  const {
    files,
    config_file: configFile,
    verbose,
    allow_dirty: allowDirty,
    current_version: currentVersion,
    new_version: newVersion,
    parse,
    serialize,
    search,
    replace,
    regex,
    no_configured_files: noConfiguredFiles,
    ignore_missing_version: ignoreMissingVersion,
    ignore_missing_files: ignoreMissingFiles,
    dry_run: dryRun,
  } = params;

  setupLogging(verbose);

  logger.info(`Starting BumpVersion ${VERSION}`);

  const overrides = getOverrides({
    allow_dirty: allowDirty,
    current_version: currentVersion,
    new_version: newVersion,
    parse,
    serialize: serialize && serialize.length ? serialize : null,
    commit: false,
    tag: false,
    sign_tags: false,
    tag_name: null,
    tag_message: null,
    message: null,
    commit_args: null,
    ignore_missing_version: ignoreMissingVersion,
    ignore_missing_files: ignoreMissingFiles,
    regex,
  });

  const foundConfigFile = findConfigFile(configFile);
  const cfg = config.getConfiguration(foundConfigFile, overrides);

  cfg.allowDirty = allowDirty !== null && allowDirty !== undefined ? allowDirty : cfg.allowDirty;
  if (!cfg.allowDirty && cfg.scmInfo.tool) {
    cfg.scmInfo.tool.assertNondirty();
  }

  if (noConfiguredFiles) {
    cfg.excludeConfiguredFiles();
  }

  if (files && files.length) {
    cfg.addFiles(files);
    cfg.includedPaths = files;
  }

  const configuredFiles = cfg.filesToModify.map(
    (fileCfg) => new ConfiguredFile(fileCfg, cfg.versionConfig, search, replace),
  );

  const version = cfg.versionConfig.parse(cfg.currentVersion);
  let nextVersion = null;
  if (newVersion) {
    nextVersion = cfg.versionConfig.parse(newVersion);
  }

  const ctxData = getContext(cfg, version, nextVersion);

  filesModule.modifyFiles(configuredFiles, version, nextVersion, ctxData, dryRun);
}

const replaceCommand = new Command({
  name: "replace",
  help: `Replace the version in files.

FILES are additional file(s) to modify.
If you want to rewrite only files specified on the command line, use with the
\`--no-configured-files\` option.`,
  params: [
    new Argument(["files"], { nargs: -1 }),
    config_file_option(),
    verbose_option(),
    allow_dirty_option(),
    current_version_option(),
    new_version_option("New version that should be in the files. If not specified, it will be None."),
    parse_option(),
    serialize_option(),
    search_option(),
    replace_str_option(),
    regex_option(),
    no_configured_files_option(),
    ignore_missing_version_option(true),
    ignore_missing_files_option(true),
    dry_run_option(),
  ],
  callback: replaceCallback,
});

// ---------------------------------------------------------------------------
// The show command
// ---------------------------------------------------------------------------

/**
 * The `show` subcommand: show current configuration information.
 *
 * @param {Context} ctx The context.
 * @param {object} params The parsed parameters.
 */
function showCallback(ctx, params) {
  const { args, config_file: configFile, format_, increment, current_version: currentVersion } = params;
  const foundConfigFile = findConfigFile(configFile);
  const cfg = config.getConfiguration(foundConfigFile);
  if (!args || !args.length) {
    doShow("all", { config: cfg, format_, increment, currentVersion });
  } else {
    doShow(...args, { config: cfg, format_, increment, currentVersion });
  }
}

const showCommand = new Command({
  name: "show",
  help: `Show current configuration information.

ARGS may contain one or more configuration attributes. For example:

- \`bump-my-version show current_version\`

- \`bump-my-version show files.0.filename\`

- \`bump-my-version show scm_info.branch_name\`

- \`bump-my-version show current_version scm_info.distance_to_latest_tag\``,
  params: [
    new Argument(["args"], { nargs: -1 }),
    config_file_option(),
    new Option(["-f", "--format", "format_"], {
      required: false,
      envvar: "BUMPVERSION_FORMAT",
      type: new Choice(["default", "yaml", "json"], { caseSensitive: false }),
      default: "default",
      help: "Specify the output format.",
    }),
    new Option(["-i", "--increment"], {
      required: false,
      envvar: "BUMPVERSION_INCREMENT",
      type: new StringParamType(),
      help: "Increment the version component and add `new_version` to the configuration.",
    }),
    current_version_option(),
  ],
  callback: showCallback,
});

// ---------------------------------------------------------------------------
// The show-bump command
// ---------------------------------------------------------------------------

/**
 * The `show-bump` subcommand: visualize the possible bumps.
 *
 * @param {Context} ctx The context.
 * @param {object} params The parsed parameters.
 */
function showBumpCallback(ctx, params) {
  const { version, config_file: configFile, ascii, verbose } = params;
  setupLogging(verbose);
  const foundConfigFile = findConfigFile(configFile);
  const cfg = config.getConfiguration(foundConfigFile);
  let versionStr = version;
  if (!versionStr) {
    versionStr = cfg.currentVersion;
  }
  const boxStyle = ascii ? "ascii" : "light";
  visualize(cfg, versionStr, boxStyle);
}

const showBumpCommand = new Command({
  name: "show-bump",
  help: "Show the possible versions resulting from the bump subcommand.",
  params: [
    new Argument(["version"], { nargs: 1, required: false, default: "" }),
    config_file_option(),
    new Option(["--ascii"], { isFlag: true, help: "Use ASCII characters only." }),
    verbose_option(),
  ],
  callback: showBumpCallback,
});

// ---------------------------------------------------------------------------
// The sample-config command
// ---------------------------------------------------------------------------

/**
 * The `sample-config` subcommand: print a sample configuration file.
 *
 * @param {Context} ctx The context.
 * @param {object} params The parsed parameters.
 */
function sampleConfigCallback(ctx, params) {
  const { prompt, destination } = params;
  const { createConfiguration } = require("./config/create.js");
  const { dumps: tomlDumps } = require("../toml/index.js");
  let destinationValue = destination;
  if (prompt) {
    destinationValue = require("./config/prompt.js").selectDestination(destination);
  }
  const destinationConfig = createConfiguration(destinationValue, prompt);
  const text = tomlDumps(destinationConfig);
  if (destinationValue === "stdout") {
    printInfo(text);
  } else {
    require("node:fs").writeFileSync(destinationValue, text, "utf-8");
  }
}

const sampleConfigCommand = new Command({
  name: "sample-config",
  help: "Print a sample configuration file.",
  params: [
    new Option(["--prompt/--no-prompt"], {
      default: true,
      help: "Ask the user questions about the configuration.",
    }),
    new Option(["--destination"], {
      default: "stdout",
      help: "Where to write the sample configuration.",
      type: new Choice(["stdout", ".bumpversion.toml", "pyproject.toml"]),
    }),
  ],
  callback: sampleConfigCallback,
});

// ---------------------------------------------------------------------------
// The main command group
// ---------------------------------------------------------------------------

/**
 * The --version option callback: print the version line and exit.
 *
 * @param {Context} ctx The context.
 * @param {Option} param The parameter.
 * @param {boolean} value The value.
 * @returns {boolean} The value.
 */
function versionCallback(ctx, param, value) {
  if (!value || ctx.resilientParsing) return value;
  const progName = detectProgramName();
  process.stdout.write(`${progName}, version ${VERSION}\n`);
  throw new Exit(0);
}

/**
 * Detect the program name from the invocation, like click's _detect_program_name.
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

const cli = new Group({
  name: "cli",
  help: "Version bump your Python project.",
  contextSettings: { helpOptionNames: ["-h", "--help"] },
  addHelpOption: true,
});

cli.params.push(
  new Option(["--version"], {
    isFlag: true,
    exposeValue: false,
    isEager: true,
    help: "Show the version and exit.",
    callback: versionCallback,
  }),
);

cli.addCommand(bumpCommand);
cli.addCommand(showCommand);
cli.addCommand(replaceCommand);
cli.addCommand(sampleConfigCommand);
cli.addCommand(showBumpCommand);

module.exports = {
  bumpCommand,
  cli,
  main,
  replaceCommand,
  sampleConfigCommand,
  showBumpCommand,
  showCommand,
};

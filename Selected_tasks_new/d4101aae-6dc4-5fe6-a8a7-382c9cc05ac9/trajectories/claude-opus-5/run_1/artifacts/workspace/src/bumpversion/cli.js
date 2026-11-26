"use strict";

const { Command, Group, Option, Argument, Choice } = require("../click/core");
const { Exit } = require("../click/errors");
const options = require("./cli_options");
const { VERSION } = require("./version");

/**
 * Build the `--version` option.
 *
 * @returns {Option} The version option.
 */
function versionOption() {
  return new Option(["--version"], {
    isFlag: true,
    exposeValue: false,
    isEager: true,
    help: "Show the version and exit.",
    callback: (ctx, param, value) => {
      if (value && !ctx.resilientParsing) {
        process.stdout.write(`bump-my-version, version ${VERSION}\n`);
        ctx.exit();
      }
      return value;
    },
  });
}

/**
 * Build the `bump` command.
 *
 * @returns {Command} The command.
 */
function buildBumpCommand() {
  return new Command("bump", {
    contextSettings: { ignoreUnknownOptions: true },
    help: [
      "Change the version.",
      "",
      "ARGS may contain any of the following:",
      "",
      "VERSION_PART is the part of the version to increase, e.g. `minor`.",
      "Valid values include those given in the `--serialize` / `--parse` option.",
      "",
      "FILES are additional file(s) to modify.",
      "If you want to rewrite only files specified on the command line, use with the",
      "`--no-configured-files` option.",
    ].join("\n"),
    params: [
      new Argument(["args"], { nargs: -1 }),
      options.configFileOption(),
      options.verboseOption(),
      options.allowDirtyOption(),
      options.currentVersionOption(),
      options.newVersionOption(),
      options.toOption(),
      options.parseOption(),
      options.serializeOption(),
      options.searchOption(),
      options.replaceStrOption(),
      options.regexOption(),
      options.noConfiguredFilesOption(),
      options.ignoreMissingFilesOption(),
      options.ignoreMissingVersionOption(),
      options.dryRunOption(),
      options.commitOption(),
      options.tagOption(),
      options.pushTagOption(),
      options.signTagsOption(),
      options.tagNameOption(),
      options.tagMessageOption(),
      options.messageOption(),
      options.commitArgsOption(),
    ],
    callback: (params) => require("./commands/bump").bump(params),
  });
}

/**
 * Build the `replace` command.
 *
 * @returns {Command} The command.
 */
function buildReplaceCommand() {
  return new Command("replace", {
    help: [
      "Replace the version in files.",
      "",
      "FILES are additional file(s) to modify.",
      "If you want to rewrite only files specified on the command line, use with the",
      "`--no-configured-files` option.",
    ].join("\n"),
    params: [
      new Argument(["files"], { nargs: -1 }),
      options.configFileOption(),
      options.verboseOption(),
      options.allowDirtyOption(),
      options.currentVersionOption(),
      new Option(["--new-version"], {
        metavar: "VERSION",
        required: false,
        envvar: "BUMPVERSION_NEW_VERSION",
        help: "New version that should be in the files. If not specified, it will be None.",
      }),
      options.parseOption(),
      options.serializeOption(),
      options.searchOption(),
      options.replaceStrOption(),
      options.regexOption(),
      options.noConfiguredFilesOption(),
      options.ignoreMissingVersionOption(true),
      options.ignoreMissingFilesOption(true),
      options.dryRunOption(),
    ],
    callback: (params) => require("./commands/replace").replace(params),
  });
}

/**
 * Build the `show` command.
 *
 * @returns {Command} The command.
 */
function buildShowCommand() {
  return new Command("show", {
    help: [
      "Show current configuration information.",
      "",
      "ARGS may contain one or more configuration attributes. For example:",
      "",
      "- `bump-my-version show current_version`",
      "",
      "- `bump-my-version show files.0.filename`",
      "",
      "- `bump-my-version show scm_info.branch_name`",
      "",
      "- `bump-my-version show current_version scm_info.distance_to_latest_tag`",
    ].join("\n"),
    params: [
      new Argument(["args"], { nargs: -1 }),
      options.configFileOption(),
      new Option(["-f", "--format", "format_"], {
        required: false,
        envvar: "BUMPVERSION_FORMAT",
        type: new Choice(["default", "yaml", "json"], false),
        default: "default",
        help: "Specify the output format.",
      }),
      new Option(["-i", "--increment"], {
        required: false,
        envvar: "BUMPVERSION_INCREMENT",
        help: "Increment the version component and add `new_version` to the configuration.",
      }),
      options.currentVersionOption(),
    ],
    callback: (params) => require("./commands/show").show(params),
  });
}

/**
 * Build the `show-bump` command.
 *
 * @returns {Command} The command.
 */
function buildShowBumpCommand() {
  return new Command("show-bump", {
    help: "Show the possible versions resulting from the bump subcommand.",
    params: [
      new Argument(["version"], { nargs: 1, required: false, default: "" }),
      options.configFileOption(),
      new Option(["--ascii"], { isFlag: true, help: "Use ASCII characters only." }),
      options.verboseOption(),
    ],
    callback: (params) => require("./commands/show_bump").showBump(params),
  });
}

/**
 * Build the `sample-config` command.
 *
 * @returns {Command} The command.
 */
function buildSampleConfigCommand() {
  return new Command("sample-config", {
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
    callback: (params) => require("./commands/sample_config").sampleConfig(params),
  });
}

/**
 * Build the top level command group.
 *
 * @returns {Group} The `bump-my-version` group.
 */
function buildCli() {
  const cli = new Group("cli", {
    help: "Version bump your Python project.",
    contextSettings: { helpOptionNames: ["-h", "--help"] },
    params: [versionOption()],
  });
  cli.addCommand(buildBumpCommand());
  cli.addCommand(buildShowCommand());
  cli.addCommand(buildReplaceCommand());
  cli.addCommand(buildSampleConfigCommand());
  cli.addCommand(buildShowBumpCommand());
  return cli;
}

module.exports = { buildCli, Exit };

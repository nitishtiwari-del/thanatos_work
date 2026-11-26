"use strict";

const { Option } = require("../click/core");
const { ConfigOption } = require("./click_config");

/**
 * Shared click option definitions for the bump-my-version commands.
 *
 * Factory functions are used for options whose type or default intentionally
 * differs between commands, so divergence cannot happen silently.
 */

/** @returns {ConfigOption} The `--config-file` option. */
const configFileOption = () =>
  new ConfigOption(["--config-file"], {
    envvar: "BUMPVERSION_CONFIG_FILE",
    help: "Config file to read most of the variables from.",
  });

/** @returns {Option} The `-v/--verbose` option. */
const verboseOption = () =>
  new Option(["-v", "--verbose"], {
    count: true,
    required: false,
    envvar: "BUMPVERSION_VERBOSE",
    help: "Print verbose logging to stderr. Can specify several times for more verbosity.",
  });

/** @returns {Option} The `--allow-dirty/--no-allow-dirty` option. */
const allowDirtyOption = () =>
  new Option(["--allow-dirty/--no-allow-dirty"], {
    default: null,
    required: false,
    envvar: "BUMPVERSION_ALLOW_DIRTY",
    help: "Don't abort if working directory is dirty, or explicitly abort if dirty.",
  });

/** @returns {Option} The `--current-version` option. */
const currentVersionOption = () =>
  new Option(["--current-version"], {
    metavar: "VERSION",
    required: false,
    envvar: "BUMPVERSION_CURRENT_VERSION",
    help: "Version that needs to be updated",
  });

/** @returns {Option} The `--new-version` option. */
const newVersionOption = () =>
  new Option(["--new-version"], {
    metavar: "VERSION",
    required: false,
    envvar: "BUMPVERSION_NEW_VERSION",
    help: "New version that should be in the files",
  });

/** @returns {Option} The `--to` option. */
const toOption = () =>
  new Option(["--to", "to_value"], {
    metavar: "VALUE",
    required: false,
    envvar: "BUMPVERSION_TO",
    help:
      "Set the VERSION_PART to this value instead of incrementing it. " +
      "Use `--new-version` to replace the whole version.",
  });

/** @returns {Option} The `--parse` option. */
const parseOption = () =>
  new Option(["--parse"], {
    metavar: "REGEX",
    required: false,
    envvar: "BUMPVERSION_PARSE",
    help: "Regex parsing the version string",
  });

/** @returns {Option} The `--serialize` option. */
const serializeOption = () =>
  new Option(["--serialize"], {
    metavar: "FORMAT",
    multiple: true,
    required: false,
    envvar: "BUMPVERSION_SERIALIZE",
    help: "How to format what is parsed back to a version",
  });

/** @returns {Option} The `--search` option. */
const searchOption = () =>
  new Option(["--search"], {
    metavar: "SEARCH",
    required: false,
    envvar: "BUMPVERSION_SEARCH",
    help: "Template for complete string to search",
  });

/** @returns {Option} The `--replace` option. */
const replaceStrOption = () =>
  new Option(["--replace"], {
    metavar: "REPLACE",
    required: false,
    envvar: "BUMPVERSION_REPLACE",
    help: "Template for complete string to replace",
  });

/** @returns {Option} The `--regex/--no-regex` option. */
const regexOption = () =>
  new Option(["--regex/--no-regex"], {
    default: null,
    envvar: "BUMPVERSION_REGEX",
    help: "Treat the search parameter as a regular expression or explicitly do not treat it as a regular expression.",
  });

/** @returns {Option} The `--no-configured-files` option. */
const noConfiguredFilesOption = () =>
  new Option(["--no-configured-files"], {
    isFlag: true,
    envvar: "BUMPVERSION_NO_CONFIGURED_FILES",
    help:
      "Only replace the version in files specified on the command line, " +
      "ignoring the files from the configuration file.",
  });

/** @returns {Option} The `--dry-run/-n` option. */
const dryRunOption = () =>
  new Option(["--dry-run", "-n"], {
    isFlag: true,
    envvar: "BUMPVERSION_DRY_RUN",
    help: "Don't write any files, just pretend.",
  });

/**
 * Return the `--ignore-missing-files` option.
 *
 * @param {boolean} [isFlag] When `true`, a plain flag without a `--no-` counterpart.
 * @returns {Option} The option.
 */
function ignoreMissingFilesOption(isFlag = false) {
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
 * Return the `--ignore-missing-version` option.
 *
 * @param {boolean} [isFlag] When `true`, a plain flag without a `--no-` counterpart.
 * @returns {Option} The option.
 */
function ignoreMissingVersionOption(isFlag = false) {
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

/** @returns {Option} The `--commit/--no-commit` option. */
const commitOption = () =>
  new Option(["--commit/--no-commit"], {
    default: null,
    envvar: "BUMPVERSION_COMMIT",
    help: "Commit to version control",
  });

/** @returns {Option} The `--tag/--no-tag` option. */
const tagOption = () =>
  new Option(["--tag/--no-tag"], {
    default: null,
    envvar: "BUMPVERSION_TAG",
    help: "Create a tag in version control",
  });

/** @returns {Option} The `--push-tag/--no-push-tag` option. */
const pushTagOption = () =>
  new Option(["--push-tag/--no-push-tag"], {
    default: null,
    envvar: "BUMPVERSION_PUSH_TAG",
    help: "Push the tag to the remote after creation (only works with --tag)",
  });

/** @returns {Option} The `--sign-tags/--no-sign-tags` option. */
const signTagsOption = () =>
  new Option(["--sign-tags/--no-sign-tags"], {
    default: null,
    envvar: "BUMPVERSION_SIGN_TAGS",
    help: "Sign tags if created",
  });

/** @returns {Option} The `--tag-name` option. */
const tagNameOption = () =>
  new Option(["--tag-name"], {
    metavar: "TAG_NAME",
    required: false,
    envvar: "BUMPVERSION_TAG_NAME",
    help: "Tag name (only works with --tag)",
  });

/** @returns {Option} The `--tag-message` option. */
const tagMessageOption = () =>
  new Option(["--tag-message"], {
    metavar: "TAG_MESSAGE",
    required: false,
    envvar: "BUMPVERSION_TAG_MESSAGE",
    help: "Tag message",
  });

/** @returns {Option} The `-m/--message` option. */
const messageOption = () =>
  new Option(["-m", "--message"], {
    metavar: "COMMIT_MSG",
    required: false,
    envvar: "BUMPVERSION_MESSAGE",
    help: "Commit message",
  });

/** @returns {Option} The `--commit-args` option. */
const commitArgsOption = () =>
  new Option(["--commit-args"], {
    metavar: "COMMIT_ARGS",
    required: false,
    envvar: "BUMPVERSION_COMMIT_ARGS",
    help: "Extra arguments to commit command",
  });

module.exports = {
  configFileOption,
  verboseOption,
  allowDirtyOption,
  currentVersionOption,
  newVersionOption,
  toOption,
  parseOption,
  serializeOption,
  searchOption,
  replaceStrOption,
  regexOption,
  noConfiguredFilesOption,
  dryRunOption,
  ignoreMissingFilesOption,
  ignoreMissingVersionOption,
  commitOption,
  tagOption,
  pushTagOption,
  signTagsOption,
  tagNameOption,
  tagMessageOption,
  messageOption,
  commitArgsOption,
};

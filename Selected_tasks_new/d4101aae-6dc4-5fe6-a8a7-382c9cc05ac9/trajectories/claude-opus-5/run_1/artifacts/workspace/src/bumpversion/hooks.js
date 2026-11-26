"use strict";

const { spawnSync } = require("node:child_process");
const re = require("../py/re");
const { PyDateTime } = require("../py/datetime");
const { shlexSplit, shlexQuote } = require("../py/shlex");
const { pyRepr } = require("../py/repr");
const { pyFormat } = require("../py/format");
const { getContext } = require("./context");
const { HookError } = require("./exceptions");
const { getIndentedLogger } = require("./ui");

const PREFIX = "BVHOOK_";

const logger = getIndentedLogger("bumpversion.hooks");

const SHELL_SYNTAX_RE = re.compile("[|;&`$<>()\\n\\r]");

/**
 * Does the command string contain shell metacharacters?
 *
 * @param {string} script The command string.
 * @returns {boolean} `true` when shell syntax is present.
 */
function hasShellSyntax(script) {
  return Boolean(SHELL_SYNTAX_RE.search(script));
}

/**
 * Run a command using argv-based execution.
 *
 * @param {string} script The command string.
 * @param {object|null} [environment] The environment for the command.
 * @returns {{returncode: number, stdout: string, stderr: string}} The result.
 */
function runCommand(script, environment = null) {
  if (typeof script !== "string") throw new TypeError(`\`script\` must be a string, not ${typeof script}`);
  if (environment && typeof environment !== "object") {
    throw new TypeError(`\`environment\` must be a dict, not ${typeof environment}`);
  }
  const args = shlexSplit(script);
  const result = spawnSync(args[0], args.slice(1), {
    env: environment || process.env,
    encoding: "utf-8",
    shell: false,
  });
  if (result.error) {
    const error = new Error(result.error.message);
    error.name = result.error.code === "ENOENT" ? "FileNotFoundError" : result.error.code || "OSError";
    throw error;
  }
  return { returncode: result.status, stdout: result.stdout || "", stderr: result.stderr || "" };
}

/**
 * The base environment variables for hooks.
 *
 * @param {object} config The configuration.
 * @returns {object} The environment.
 */
function baseEnv(config) {
  return {
    [`${PREFIX}NOW`]: PyDateTime.now().isoformat(),
    [`${PREFIX}UTCNOW`]: PyDateTime.utcnow().isoformat(),
    ...process.env,
    ...scmEnv(config),
  };
}

/**
 * The SCM environment variables for hooks.
 *
 * @param {object} config The configuration.
 * @returns {object} The environment.
 */
function scmEnv(config) {
  const scm = config.scm_info;
  return {
    [`${PREFIX}COMMIT_SHA`]: scm.commit_sha || "",
    [`${PREFIX}SHORT_COMMIT_SHA`]: scm.short_commit_sha || "",
    [`${PREFIX}DISTANCE_TO_LATEST_TAG`]: String(scm.distance_to_latest_tag) || "0",
    [`${PREFIX}IS_DIRTY`]: scm.dirty === null ? "None" : scm.dirty ? "True" : "False",
    [`${PREFIX}BRANCH_NAME`]: scm.branch_name || "",
    [`${PREFIX}SHORT_BRANCH_NAME`]: scm.short_branch_name || "",
    [`${PREFIX}CURRENT_VERSION`]: scm.current_version || "",
    [`${PREFIX}CURRENT_TAG`]: scm.current_tag || "",
  };
}

/**
 * The environment variables for each version component with a prefix.
 *
 * @param {object} version The version.
 * @param {string} versionPrefix The prefix for the variable names.
 * @returns {object} The environment.
 */
function versionEnv(version, versionPrefix) {
  const result = {};
  for (const part of version.keys()) {
    result[`${PREFIX}${versionPrefix}${part.toUpperCase()}`] = version.get(part).value;
  }
  return result;
}

/**
 * The environment variables for the new version and tag name.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @returns {object} The environment.
 */
function newVersionEnv(config, currentVersion, newVersion) {
  const ctx = getContext(config, currentVersion, newVersion);
  const newVersionString = config.versionConfig.serialize(newVersion, ctx);
  ctx.set("new_version", newVersionString);
  const newVersionTag = pyFormat(config.tag_name, ctx);
  return {
    [`${PREFIX}NEW_VERSION`]: newVersionString,
    [`${PREFIX}NEW_TAG`]: newVersionTag,
    [`${PREFIX}NEW_VERSION_TAG`]: newVersionTag,
  };
}

/**
 * Build the context for formatting hook command strings.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object|null} [newVersion] The new version.
 * @returns {object} The context.
 */
function hookContext(config, currentVersion, newVersion = null) {
  const ctx = { current_version: config.current_version || "" };
  for (const part of currentVersion.keys()) ctx[`current_${part}`] = currentVersion.get(part).value;
  if (newVersion !== null && newVersion !== undefined) {
    const baseCtx = getContext(config, currentVersion, newVersion);
    ctx.new_version = config.versionConfig.serialize(newVersion, baseCtx);
    for (const part of newVersion.keys()) ctx[`new_${part}`] = newVersion.get(part).value;
  }
  return ctx;
}

const PLACEHOLDER_RE = re.compile("\\{(\\w+)\\}");

/**
 * Replace known version placeholders in hook command strings.
 *
 * @param {string[]} hooks The hook command strings.
 * @param {object} context The placeholder values.
 * @returns {string[]} The formatted hooks.
 */
function formatHooks(hooks, context) {
  if (!context || !Object.keys(context).length) return hooks;
  return hooks.map((hook) => replacePlaceholders(hook, context));
}

/** Replace `{name}` placeholders that exist in the context. */
function replacePlaceholders(hook, context) {
  let output = "";
  let position = 0;
  for (const match of PLACEHOLDER_RE.finditer(hook)) {
    output += hook.slice(position, match.start);
    const key = match.group(1);
    if (Object.prototype.hasOwnProperty.call(context, key)) {
      output += shlexQuote(String(context[key]));
    } else {
      output += match.group(0);
    }
    position = match.end;
  }
  output += hook.slice(position);
  return output;
}

/**
 * The environment for `setup_hooks`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @returns {object} The environment.
 */
function getSetupHookEnv(config, currentVersion) {
  return { ...baseEnv(config), ...scmEnv(config), ...versionEnv(currentVersion, "CURRENT_") };
}

/**
 * The environment for `pre_commit_hooks`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @returns {object} The environment.
 */
function getPreCommitHookEnv(config, currentVersion, newVersion) {
  return {
    ...baseEnv(config),
    ...scmEnv(config),
    ...versionEnv(currentVersion, "CURRENT_"),
    ...versionEnv(newVersion, "NEW_"),
    ...newVersionEnv(config, currentVersion, newVersion),
  };
}

/**
 * The environment for `post_commit_hooks`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @returns {object} The environment.
 */
function getPostCommitHookEnv(config, currentVersion, newVersion) {
  return getPreCommitHookEnv(config, currentVersion, newVersion);
}

/**
 * Run a list of command-line programs.
 *
 * @param {string[]} hooks The hook command strings.
 * @param {object} env The environment for the hooks.
 * @param {boolean} [dryRun] `true` for a dry run.
 * @param {boolean} [allowShellHooks] Allow shell syntax in hooks.
 * @param {object|null} [context] Placeholder values, or `null` for no substitution.
 */
function runHooks(hooks, env, dryRun = false, allowShellHooks = false, context = null) {
  let scripts = hooks;
  if (context !== null && context !== undefined && !allowShellHooks) scripts = formatHooks(hooks, context);
  logger.indent();
  for (const script of scripts) {
    if (dryRun) {
      logger.info(`Would run ${pyRepr(script)}`);
      continue;
    }
    logger.info(`Running ${pyRepr(script)}`);
    logger.indent();
    let result;
    if (hasShellSyntax(script)) {
      if (!allowShellHooks) {
        throw new HookError(
          `Hook ${pyRepr(script)} contains shell syntax (pipes, redirects, or variable expansion). ` +
            "Set `allow_shell_hooks = true` in your configuration to enable shell execution, " +
            "or rewrite the hook as an explicit command without shell syntax."
        );
      }
      logger.warning(`Hook ${pyRepr(script)} uses shell syntax. Consider rewriting as an explicit command.`);
      const spawn = spawnSync(script, { env, encoding: "utf-8", shell: "/bin/sh" });
      result = { returncode: spawn.status, stdout: spawn.stdout || "", stderr: spawn.stderr || "" };
    } else {
      result = runCommand(script, env);
    }
    if (result.returncode !== 0) {
      logger.warning(result.stdout);
      logger.warning(result.stderr);
      throw new HookError(`${pyRepr(script)} exited with ${result.returncode}. `);
    }
    logger.debug(`Exited with ${result.returncode}`);
    logger.debug(result.stdout);
    logger.debug(result.stderr);
    logger.dedent();
  }
  logger.dedent();
}

/**
 * Run the setup hooks.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {boolean} [dryRun] `true` for a dry run.
 */
function runSetupHooks(config, currentVersion, dryRun = false) {
  const env = getSetupHookEnv(config, currentVersion);
  if (config.setup_hooks.length) {
    logger.info(`${dryRun ? "Would run" : "Running"} setup hooks:`);
  } else {
    logger.info("No setup hooks defined");
    return;
  }
  runHooks(
    config.setup_hooks,
    env,
    dryRun,
    config.allow_shell_hooks,
    config.allow_shell_hooks ? null : hookContext(config, currentVersion)
  );
}

/**
 * Run the pre-commit hooks.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @param {boolean} [dryRun] `true` for a dry run.
 */
function runPreCommitHooks(config, currentVersion, newVersion, dryRun = false) {
  const env = getPreCommitHookEnv(config, currentVersion, newVersion);
  if (config.pre_commit_hooks.length) {
    logger.info(`${dryRun ? "Would run" : "Running"} pre-commit hooks:`);
  } else {
    logger.info("No pre-commit hooks defined");
    return;
  }
  runHooks(
    config.pre_commit_hooks,
    env,
    dryRun,
    config.allow_shell_hooks,
    config.allow_shell_hooks ? null : hookContext(config, currentVersion, newVersion)
  );
}

/**
 * Run the post-commit hooks.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @param {boolean} [dryRun] `true` for a dry run.
 */
function runPostCommitHooks(config, currentVersion, newVersion, dryRun = false) {
  const env = getPostCommitHookEnv(config, currentVersion, newVersion);
  if (config.post_commit_hooks.length) {
    logger.info(`${dryRun ? "Would run" : "Running"} post-commit hooks:`);
  } else {
    logger.info("No post-commit hooks defined");
    return;
  }
  runHooks(
    config.post_commit_hooks,
    env,
    dryRun,
    config.allow_shell_hooks,
    config.allow_shell_hooks ? null : hookContext(config, currentVersion, newVersion)
  );
}

module.exports = {
  PREFIX,
  hasShellSyntax,
  runCommand,
  baseEnv,
  scmEnv,
  versionEnv,
  newVersionEnv,
  hookContext,
  formatHooks,
  getSetupHookEnv,
  getPreCommitHookEnv,
  getPostCommitHookEnv,
  runHooks,
  runSetupHooks,
  runPreCommitHooks,
  runPostCommitHooks,
};

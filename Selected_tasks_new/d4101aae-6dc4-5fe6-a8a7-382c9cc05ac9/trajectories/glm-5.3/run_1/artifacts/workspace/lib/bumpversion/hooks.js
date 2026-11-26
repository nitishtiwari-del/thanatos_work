/**
 * Implementation of the hook interface, mirroring `bumpversion/hooks.py`.
 */

const { spawnSync } = require("node:child_process");
const { compile: reCompile } = require("../py/regex.js");
const { getContext } = require("./context.js");
const { HookError } = require("./exceptions.js");
const { getIndentedLogger } = require("./ui.js");
const { shlexSplit } = require("./scm/git.js");

const PREFIX = "BVHOOK_";

const logger = getIndentedLogger("bumpversion.hooks");

/** Matches shell metacharacters that require shell=True to function correctly. */
const SHELL_SYNTAX_RE = reCompile("[|;&`$<>()\\n\\r]");

/**
 * Return True if the command string contains shell metacharacters.
 *
 * @param {string} script The script.
 * @returns {boolean} Whether it has shell syntax.
 */
function hasShellSyntax(script) {
  return SHELL_SYNTAX_RE.search(script) !== null;
}

/**
 * Quote a string for the shell, like Python's `shlex.quote`.
 *
 * @param {string} s The string.
 * @returns {string} The quoted string.
 */
function shlexQuote(s) {
  if (s === "") return "''";
  const unsafe = /[^a-zA-Z0-9_@%+=:,./-]/;
  if (!unsafe.test(s)) {
    return s;
  }
  // Use single quotes, and handle single quotes specially.
  return `'${s.split("'").join("'\\''")}'`;
}

/**
 * Run a command using argv-based execution (shell=False), like `run_command`.
 *
 * @param {string} script The script.
 * @param {object|null} [environment] The environment.
 * @returns {{stdout: string, stderr: string, returncode: number}} The completed process.
 * @throws {TypeError} When `script` is not a string or `environment` is not a dict.
 */
function runHookCommand(script, environment = null) {
  const { pyTruth, pyTypeName } = require("../py/values.js");
  if (typeof script !== "string") {
    throw new TypeError(`\`script\` must be a string, not ${pyTypeName(script)}`);
  }
  if (
    pyTruth(environment) &&
    !(environment !== null && typeof environment === "object" && !Array.isArray(environment))
  ) {
    throw new TypeError(`\`environment\` must be a dict, not ${pyTypeName(environment)}`);
  }
  const args = shlexSplit(script);
  const result = spawnSync(args[0], args.slice(1), {
    env: environment === null ? undefined : environment,
    encoding: "utf8",
  });
  return {
    stdout: result.stdout ?? "",
    stderr: result.stderr ?? "",
    returncode: result.status ?? 1,
  };
}

/**
 * Run a command through the shell, like `subprocess.run(..., shell=True)`.
 *
 * @param {string} script The script.
 * @param {object|null} env The environment.
 * @returns {{stdout: string, stderr: string, returncode: number}} The completed process.
 */
function runShellCommand(script, env) {
  const result = spawnSync(script, {
    env: env === null ? undefined : env,
    encoding: "utf8",
    shell: true,
  });
  return {
    stdout: result.stdout ?? "",
    stderr: result.stderr ?? "",
    returncode: result.status ?? 1,
  };
}

/**
 * Provide the base environment variables, like `base_env`.
 *
 * @param {object} config The configuration.
 * @returns {Object<string, string>} The environment.
 */
function baseEnv(config) {
  const { pyNow, pyNowUTC } = require("../py/values.js");
  return {
    [`${PREFIX}NOW`]: pyNow().isoformat(),
    [`${PREFIX}UTCNOW`]: pyNowUTC().isoformat(),
    ...process.env,
    ...scmEnv(config),
  };
}

/**
 * Provide the scm environment variables, like `scm_env`.
 *
 * @param {object} config The configuration.
 * @returns {Object<string, string>} The environment.
 */
function scmEnv(config) {
  const { pyStr } = require("../py/values.js");
  const scm = config.scmInfo;
  return {
    [`${PREFIX}COMMIT_SHA`]: scm.commitSha || "",
    [`${PREFIX}SHORT_COMMIT_SHA`]: scm.shortCommitSha || "",
    [`${PREFIX}DISTANCE_TO_LATEST_TAG`]: String(scm.distanceToLatestTag) || "0",
    [`${PREFIX}IS_DIRTY`]: pyStr(scm.dirty),
    [`${PREFIX}BRANCH_NAME`]: scm.branchName || "",
    [`${PREFIX}SHORT_BRANCH_NAME`]: scm.shortBranchName || "",
    [`${PREFIX}CURRENT_VERSION`]: scm.currentVersion || "",
    [`${PREFIX}CURRENT_TAG`]: scm.currentTag || "",
  };
}

/**
 * Provide the environment variables for each version component, like `version_env`.
 *
 * @param {object} version The version.
 * @param {string} versionPrefix The version prefix.
 * @returns {Object<string, string>} The environment.
 */
function versionEnv(version, versionPrefix) {
  const out = {};
  for (const part of version) {
    out[`${PREFIX}${versionPrefix}${part.toUpperCase()}`] = version.get(part).value;
  }
  return out;
}

/**
 * Provide the environment dictionary for new_version, like `new_version_env`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @returns {Object<string, string>} The environment.
 */
function newVersionEnv(config, currentVersion, newVersion) {
  const { formatTemplate } = require("../py/format.js");
  const ctx = getContext(config, currentVersion, newVersion);
  const newVersionString = config.versionConfig.serialize(newVersion, ctx);
  ctx.set("new_version", newVersionString);
  const newVersionTag = formatTemplate(config.tagName, ctx);
  return {
    [`${PREFIX}NEW_VERSION`]: newVersionString,
    [`${PREFIX}NEW_TAG`]: newVersionTag,
    [`${PREFIX}NEW_VERSION_TAG`]: newVersionTag,
  };
}

/**
 * Build a context dictionary for formatting hook command strings, like `hook_context`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object|null} [newVersion] The new version.
 * @returns {Object<string, string>} The context.
 */
function hookContext(config, currentVersion, newVersion = null) {
  const ctx = { current_version: config.currentVersion || "" };
  for (const part of currentVersion) {
    ctx[`current_${part}`] = currentVersion.get(part).value;
  }

  if (newVersion !== null) {
    const baseCtx = getContext(config, currentVersion, newVersion);
    ctx.new_version = config.versionConfig.serialize(newVersion, baseCtx);
    for (const part of newVersion) {
      ctx[`new_${part}`] = newVersion.get(part).value;
    }
  }

  return ctx;
}

/**
 * Replace known version placeholders in hook command strings, like `format_hooks`.
 *
 * @param {string[]} hooks The hooks.
 * @param {Object<string, string>} context The context.
 * @returns {string[]} The formatted hooks.
 */
function formatHooks(hooks, context) {
  if (!context || Object.keys(context).length === 0) {
    return hooks;
  }
  const pattern = reCompile("\\{(\\w+)\\}");
  return hooks.map((hook) =>
    pattern.sub((m) => {
      const key = m.group(1);
      if (!(key in context)) {
        return m.group(0);
      }
      return shlexQuote(String(context[key]));
    }, hook),
  );
}

/**
 * Provide the environment dictionary for `setup_hook`s, like `get_setup_hook_env`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @returns {Object<string, string>} The environment.
 */
function getSetupHookEnv(config, currentVersion) {
  return { ...baseEnv(config), ...scmEnv(config), ...versionEnv(currentVersion, "CURRENT_") };
}

/**
 * Provide the environment dictionary for `pre_commit_hook`s.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @returns {Object<string, string>} The environment.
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
 * Provide the environment dictionary for `post_commit_hook`s.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @returns {Object<string, string>} The environment.
 */
function getPostCommitHookEnv(config, currentVersion, newVersion) {
  return {
    ...baseEnv(config),
    ...scmEnv(config),
    ...versionEnv(currentVersion, "CURRENT_"),
    ...versionEnv(newVersion, "NEW_"),
    ...newVersionEnv(config, currentVersion, newVersion),
  };
}

/**
 * Run a list of command-line programs, like `run_hooks`.
 *
 * @param {string[]} hooks The hooks.
 * @param {Object<string, string>} env The environment.
 * @param {boolean} [dryRun] Whether this is a dry run.
 * @param {boolean} [allowShellHooks] Whether shell syntax is allowed.
 * @param {Object<string, string>|null} [context] The placeholder context.
 */
function runHooks(hooks, env, dryRun = false, allowShellHooks = false, context = null) {
  let hookList = hooks;
  if (context !== null && !allowShellHooks) {
    hookList = formatHooks(hooks, context);
  }

  const { pyRepr } = require("../py/values.js");
  refs.logger.indent();
  for (const script of hookList) {
    if (dryRun) {
      refs.logger.info(`Would run ${pyRepr(script)}`);
      continue;
    }
    refs.logger.info(`Running ${pyRepr(script)}`);
    refs.logger.indent();
    let result;
    if (hasShellSyntax(script)) {
      if (!allowShellHooks) {
        throw new HookError(
          `Hook ${pyRepr(script)} contains shell syntax (pipes, redirects, or variable expansion). ` +
            `Set \`allow_shell_hooks = true\` in your configuration to enable shell execution, ` +
            `or rewrite the hook as an explicit command without shell syntax.`,
        );
      }
      refs.logger.warning(`Hook ${pyRepr(script)} uses shell syntax. Consider rewriting as an explicit command.`);
      result = refs.runShellCommand(script, env);
    } else {
      result = refs.runHookCommand(script, env);
    }
    if (result.returncode !== 0) {
      refs.logger.warning(result.stdout);
      refs.logger.warning(result.stderr);
      throw new HookError(`${pyRepr(script)} exited with ${result.returncode}. `);
    }
    refs.logger.debug(`Exited with ${result.returncode}`);
    refs.logger.debug(result.stdout);
    refs.logger.debug(result.stderr);
    refs.logger.dedent();
  }
  refs.logger.dedent();
}

/**
 * Run the setup hooks, like `run_setup_hooks`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {boolean} [dryRun] Whether this is a dry run.
 */
function runSetupHooks(config, currentVersion, dryRun = false) {
  const env = refs.getSetupHookEnv(config, currentVersion);
  if (config.setupHooks.length > 0) {
    const running = dryRun ? "Would run" : "Running";
    refs.logger.info(`${running} setup hooks:`);
  } else {
    refs.logger.info("No setup hooks defined");
    return;
  }

  refs.runHooks(
    config.setupHooks,
    env,
    dryRun,
    config.allowShellHooks,
    config.allowShellHooks ? null : hookContext(config, currentVersion),
  );
}

/**
 * Run the pre-commit hooks, like `run_pre_commit_hooks`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @param {boolean} [dryRun] Whether this is a dry run.
 */
function runPreCommitHooks(config, currentVersion, newVersion, dryRun = false) {
  const env = refs.getPreCommitHookEnv(config, currentVersion, newVersion);

  if (config.preCommitHooks.length > 0) {
    const running = dryRun ? "Would run" : "Running";
    refs.logger.info(`${running} pre-commit hooks:`);
  } else {
    refs.logger.info("No pre-commit hooks defined");
    return;
  }

  refs.runHooks(
    config.preCommitHooks,
    env,
    dryRun,
    config.allowShellHooks,
    config.allowShellHooks ? null : hookContext(config, currentVersion, newVersion),
  );
}

/**
 * Run the post-commit hooks, like `run_post_commit_hooks`.
 *
 * @param {object} config The configuration.
 * @param {object} currentVersion The current version.
 * @param {object} newVersion The new version.
 * @param {boolean} [dryRun] Whether this is a dry run.
 */
function runPostCommitHooks(config, currentVersion, newVersion, dryRun = false) {
  const env = refs.getPostCommitHookEnv(config, currentVersion, newVersion);

  if (config.postCommitHooks.length > 0) {
    const running = dryRun ? "Would run" : "Running";
    refs.logger.info(`${running} post-commit hooks:`);
  } else {
    refs.logger.info("No post-commit hooks defined");
    return;
  }

  refs.runHooks(
    config.postCommitHooks,
    env,
    dryRun,
    config.allowShellHooks,
    config.allowShellHooks ? null : hookContext(config, currentVersion, newVersion),
  );
}

/**
 * The module's patchable references, like the module namespace
 * `unittest.mock.patch` replaces. Internal calls go through this object.
 */
const refs = {
  logger,
  runHookCommand,
  runShellCommand,
  runHooks,
  getSetupHookEnv,
  getPreCommitHookEnv,
  getPostCommitHookEnv,
};

module.exports = {
  refs,
  PREFIX,
  baseEnv,
  formatHooks,
  getPreCommitHookEnv,
  getPostCommitHookEnv,
  getSetupHookEnv,
  hasShellSyntax,
  hookContext,
  newVersionEnv,
  runHookCommand,
  runHooks,
  runShellCommand,
  runPostCommitHooks,
  runPreCommitHooks,
  runSetupHooks,
  scmEnv,
  shlexQuote,
  versionEnv,
};

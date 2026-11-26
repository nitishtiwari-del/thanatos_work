/**
 * Module for creating a new config file, mirroring
 * `bumpversion/config/create.py`.
 */

const fs = require("node:fs");

/**
 * Create a new configuration as a TOML document, like `create_configuration`.
 *
 * @param {string} destination `stdout` or a path to a new or existing file.
 * @param {boolean} prompt `True` if the user should be prompted for input.
 * @returns {object} The TOML document structure with the updated configuration.
 */
function createConfiguration(destination, prompt) {
  const { config, destinationConfig } = getDefaultsFromDest(destination);

  if (prompt) {
    const promptModule = module.exports;
    const allowDirtyDefault = config.allow_dirty ? "(Y/n)" : "(y/N)";
    const answers = promptModule.questionary
      .form({
        current_version: questionary.text("What is the current version?", {
          default: config.current_version,
          instruction:
            "If omitted, use the project.version key in pyproject.toml. (Does not support dynamically set versions.)",
        }),
        commit: questionary.confirm("Commit changes made when bumping to version control?", {
          default: config.commit,
        }),
        allow_dirty: questionary.confirm("Allow dirty working directory when bumping?", {
          default: config.allow_dirty,
          instruction: `If you are also creating or modifying other files (e.g. a CHANGELOG), say Yes. ${allowDirtyDefault} `,
        }),
        tag: questionary.confirm("Tag changes made when bumping in version control?", { default: config.tag }),
        commit_args: questionary.text("Any extra arguments to pass to the commit command?", {
          default: config.commit_args || "",
          instruction: "For example, `--no-verify` is useful if you have a pre-commit hook. ",
        }),
      })
      .ask();
    Object.assign(config, answers);
  }

  for (const [key, val] of Object.entries(config)) {
    if (key === "current_version" && !val) {
      continue;
    }
    destinationConfig.get("tool").get("bumpversion").set(key, val === null ? "" : val);
  }

  return destinationConfig;
}

/**
 * The interactive prompt, like the `questionary` module. A form is built from
 * the questions and answered by reading from the terminal.
 */
const questionary = {
  /**
   * Build a text question.
   *
   * @param {string} text The question.
   * @param {object} [opts] The options.
   * @returns {object} The question.
   */
  text(text, opts = {}) {
    return { type: "text", text, ...opts };
  },

  /**
   * Build a confirmation question.
   *
   * @param {string} text The question.
   * @param {object} [opts] The options.
   * @returns {object} The question.
   */
  confirm(text, opts = {}) {
    return { type: "confirm", text, ...opts };
  },

  /**
   * Build a form from the questions.
   *
   * @param {Object<string, object>} questions The questions by key.
   * @returns {{ask: Function}} The form.
   */
  form(questions) {
    return {
      ask: () => {
        const readline = require("node:readline");
        const rl = readline.createInterface({ input: process.stdin, output: process.stderr });
        const answers = {};
        for (const [key, question] of Object.entries(questions)) {
          answers[key] = askQuestion(rl, question);
        }
        rl.close();
        return answers;
      },
    };
  },
};

/**
 * Ask a single question, using the default when the input is empty.
 *
 * @param {object} rl The readline interface.
 * @param {object} question The question.
 * @returns {string|boolean} The answer.
 */
function askQuestion(rl, question) {
  const instruction = question.instruction ? ` (${question.instruction})` : "";
  const hint = question.type === "confirm" ? (question.default ? "Y/n" : "y/N") : question.default;
  process.stderr.write(`${question.text}${instruction} [${hint}]: `);
  let answer = "";
  try {
    answer = rl.question("");
  } catch {
    answer = "";
  }
  if (answer === "") {
    return question.default;
  }
  if (question.type === "confirm") {
    return ["y", "yes", "Y", "YES"].includes(answer.trim());
  }
  return answer;
}

/**
 * Get the default configuration and the configuration from the destination,
 * like `get_defaults_from_dest`.
 *
 * @param {string} destination The destination.
 * @returns {{config: object, destinationConfig: object}} The config and document.
 */
function getDefaultsFromDest(destination) {
  const toml = require("../../toml/index.js");
  const { DEFAULTS } = require("./index.js");

  const config = { ...DEFAULTS };
  let destinationConfig;
  if (fs.existsSync(destination)) {
    destinationConfig = toml.parse(fs.readFileSync(destination, "utf-8"));
  } else {
    destinationConfig = toml.document();
  }

  if (!destinationConfig.has("tool")) destinationConfig.set("tool", toml.document());
  if (!destinationConfig.get("tool").has("bumpversion")) destinationConfig.get("tool").set("bumpversion", toml.document());
  const existingConfig = destinationConfig.get("tool").get("bumpversion");
  if (existingConfig && Object.keys(existingConfig.unwrap ? existingConfig.unwrap() : existingConfig).length > 0) {
    const existing = existingConfig.unwrap ? existingConfig.unwrap() : existingConfig;
    for (const [key, value] of Object.entries(existing)) {
      config[key] = value;
    }
  }

  const projectConfig = destinationConfig.has("project") ? destinationConfig.get("project").get("version") : undefined;
  config.current_version = config.current_version || projectConfig || "0.1.0";
  delete config.scm_info;
  delete config.pep621_info;
  delete config.parts;
  delete config.files;

  return { config, destinationConfig };
}

module.exports = {
  questionary,
  createConfiguration,
  getDefaultsFromDest,
};

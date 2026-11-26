"use strict";

const { Group } = require("../click/core");
const { printWarning } = require("./ui");

/**
 * A group that accepts an unambiguous prefix of a command name as an alias.
 *
 * If there were a command called `push`, it would accept `pus` as an alias (so
 * long as it was unique). An unknown name falls back to the `bump` command.
 */
class AliasedGroup extends Group {
  /**
   * Return the command for a name, resolving prefixes and falling back to `bump`.
   *
   * @param {object} ctx The click context.
   * @param {string} cmdName The command name typed by the user.
   * @returns {object|null} The command, or `null` when there is none.
   */
  getCommand(ctx, cmdName) {
    const found = super.getCommand(ctx, cmdName);
    if (found !== null) return found;
    const matches = this.listCommands(ctx).filter((name) => name.startsWith(cmdName));
    if (!matches.length) {
      const args = [cmdName, ...ctx.args];
      const newCtx = this.makeContext(ctx.infoName, args, ctx);
      return super.getCommand(newCtx, "bump");
    }
    if (matches.length === 1) return super.getCommand(ctx, matches[0]);
    ctx.fail(`Too many matches: ${matches.slice().sort().join(", ")}`);
    return null;
  }

  /**
   * Find the command and make sure the full command name is returned.
   *
   * @param {object} ctx The click context.
   * @param {string[]} args The remaining arguments.
   * @returns {[string, object, string[]]} The name, the command and the arguments.
   */
  resolveCommand(ctx, args) {
    const originalArgs = args.slice();
    const [, cmd, remaining] = super.resolveCommand(ctx, args);
    if (cmd && cmd.name === "bump" && JSON.stringify(remaining) !== JSON.stringify(originalArgs)) {
      const index = originalArgs.indexOf("bump");
      if (index !== -1) originalArgs.splice(index, 1);
      else {
        printWarning(
          "Calling bumpversion without a subcommand is deprecated. Please use `bump-my-version bump` instead"
        );
      }
      return [cmd.name, cmd, originalArgs];
    }
    return [cmd ? cmd.name : null, cmd, remaining];
  }
}

module.exports = { AliasedGroup };

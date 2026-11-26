// Port of `Command::debug_assert`: the checks on the interface itself that clap runs in debug
// builds and that the `verify_cli` test relies on.

import { ACTION, takesValue } from './definition.js';

function check(condition, message) {
  if (!condition) {
    throw new Error(`invalid command line interface: ${message}`);
  }
}

function assertArgument(cmd, arg, seen) {
  const where = `${cmd.name} argument '${arg.id}'`;
  check(typeof arg.id === 'string' && arg.id.length > 0, `${cmd.name} has an argument without a name`);
  check(!seen.ids.has(arg.id), `${where} is declared twice`);
  seen.ids.add(arg.id);

  check(typeof arg.help === 'string' && arg.help.length > 0, `${where} has no help`);
  check(Object.values(ACTION).includes(arg.action), `${where} has an unknown action`);

  if (arg.short !== null) {
    check(arg.short.length === 1, `${where} has a short that is not a single character`);
    check(!seen.shorts.has(arg.short), `${where} reuses the short '-${arg.short}'`);
    seen.shorts.add(arg.short);
  }
  if (arg.long !== null) {
    check(!seen.longs.has(arg.long), `${where} reuses the long '--${arg.long}'`);
    seen.longs.add(arg.long);
  }

  if (arg.positional) {
    check(arg.short === null && arg.long === null, `${where} is positional and has a flag`);
    check(Number.isInteger(arg.index) && arg.index > 0, `${where} has no index`);
    check(!seen.indices.has(arg.index), `${where} reuses index ${arg.index}`);
    seen.indices.add(arg.index);
  } else {
    check(arg.short !== null || arg.long !== null, `${where} is not positional and has no flag`);
    check(arg.index === null, `${where} is not positional and has an index`);
  }

  check(arg.minValues <= arg.maxValues, `${where} accepts fewer values than it requires`);
  if (arg.numValues !== null) {
    check(
      arg.numValues === arg.minValues && arg.numValues === arg.maxValues,
      `${where} has a fixed number of values that contradicts its range`,
    );
  }

  const flagAction = arg.action === ACTION.help || arg.action === ACTION.version;
  check(flagAction !== takesValue(arg), `${where} is a flag and takes a value`);

  if (takesValue(arg)) {
    check(arg.positional || arg.valueName !== null, `${where} takes a value but names none`);
  } else {
    check(arg.valueName === null, `${where} names a value but takes none`);
    check(arg.defaultValue === null, `${where} has a default value but takes none`);
    check(arg.possibleValues === null, `${where} has possible values but takes none`);
  }

  if (arg.possibleValues !== null) {
    check(arg.possibleValues.length > 0, `${where} has an empty list of possible values`);
    check(new Set(arg.possibleValues).size === arg.possibleValues.length, `${where} repeats a possible value`);
    if (arg.defaultValue !== null) {
      check(arg.possibleValues.includes(arg.defaultValue), `${where} defaults to an impossible value`);
    }
  }
}

export function debugAssert(cmd) {
  check(typeof cmd.name === 'string' && cmd.name.length > 0, 'a command has no name');
  check(typeof cmd.about === 'string' && cmd.about.length > 0, `command '${cmd.name}' has no about`);

  const seen = { ids: new Set(), shorts: new Set(), longs: new Set(), indices: new Set() };
  for (const arg of cmd.args) {
    assertArgument(cmd, arg, seen);
  }

  const indices = [...seen.indices].sort((left, right) => left - right);
  indices.forEach((index, position) => {
    check(index === position + 1, `command '${cmd.name}' skips positional index ${position + 1}`);
  });

  if (!cmd.disableHelpFlag) {
    check(seen.longs.has('help'), `command '${cmd.name}' has no help flag`);
  }
  if (cmd.subcommandRequired) {
    check(cmd.subcommands.length > 0, `command '${cmd.name}' requires a subcommand but has none`);
  }

  const names = new Set();
  for (const subcommand of cmd.subcommands) {
    check(!names.has(subcommand.name), `subcommand '${subcommand.name}' is declared twice`);
    names.add(subcommand.name);
    debugAssert(subcommand);
  }
}

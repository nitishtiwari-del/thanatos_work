// Port of clap's usage string creation (output/usage.rs), reduced to the
// features vivid uses: no groups, no required arguments, no overrides.

import { trimEndStr } from './textwrap.js';

// `Usage::create_usage_with_title`: "Usage: <usage>"
export function createUsageWithTitle(cmd, used) {
  const usage = createUsageNoTitle(cmd, used);
  return usage === null ? null : `Usage: ${usage}`;
}

// `Usage::create_usage_no_title`
export function createUsageNoTitle(cmd, used) {
  let styled = '';
  if (used.length === 0) {
    styled = writeHelpUsage(cmd, used);
  } else {
    styled = writeSmartUsage(cmd, used);
  }
  return trimEndStr(styled);
}

// `Usage::write_help_usage`
function writeHelpUsage(cmd, used) {
  let styled = writeArgUsage(cmd, used, true);
  styled += writeSubcommandUsage(cmd);
  return styled;
}

// `Usage::write_smart_usage`
function writeSmartUsage(cmd, used) {
  let styled = writeArgUsage(cmd, used, true);
  if (cmd.subcommandRequired) {
    styled += '<COMMAND>';
  }
  return styled;
}

// `Usage::write_arg_usage`
function writeArgUsage(cmd, used, inclReqs) {
  let styled = '';
  const binName = cmd.getUsageNameFallback();
  if (binName !== '') {
    styled += `${binName} `;
  }

  if (used.length === 0 && needsOptionsTag(cmd)) {
    styled += '[OPTIONS] ';
  }

  styled += writeArgs(cmd, used, !inclReqs);
  return styled;
}

// `Usage::write_subcommand_usage`
function writeSubcommandUsage(cmd) {
  if (cmd.hasVisibleSubcommands()) {
    if (cmd.subcommandRequired) {
      return '<COMMAND>';
    }
    return '[COMMAND]';
  }
  return '';
}

// `Usage::needs_options_tag`
function needsOptionsTag(cmd) {
  for (const f of cmd.getNonPositionals()) {
    if (f.long === 'help' || f.long === 'version') {
      continue;
    }
    switch (f.action) {
      case 'Help':
      case 'Version':
        continue;
      default:
        break;
    }
    if (f.hide) {
      continue;
    }
    if (f.required) {
      continue;
    }
    return true;
  }
  return false;
}

// `Usage::write_args`: render the `used` args (vivid has no required args, so
// `unrolled_reqs` is empty). `FlatSet` iterates its options sorted.
function writeArgs(cmd, incls, forceOptional) {
  let styled = '';
  const requiredOpts = new Set();
  const requiredPositionals = [];
  for (const req of incls) {
    const arg = cmd.find(req);
    if (arg === null) {
      continue;
    }
    const stylized = arg.stylized(!forceOptional);
    if (arg.index !== null) {
      const newLen = arg.index + 1;
      while (requiredPositionals.length < newLen) {
        requiredPositionals.push(null);
      }
      requiredPositionals[arg.index] = stylized;
    } else {
      requiredOpts.add(stylized);
    }
  }

  for (const pos of cmd.getPositionals()) {
    if (pos.hide) {
      continue;
    }
    const index = pos.index;
    const newLen = index + 1;
    while (requiredPositionals.length < newLen) {
      requiredPositionals.push(null);
    }
    if (requiredPositionals[index] === null) {
      requiredPositionals[index] = pos.stylized(false);
    }
  }

  if (!forceOptional) {
    for (const arg of [...requiredOpts].sort()) {
      styled += arg;
      styled += ' ';
    }
  }
  for (const arg of requiredPositionals) {
    if (arg !== null) {
      styled += arg;
      styled += ' ';
    }
  }
  return styled;
}

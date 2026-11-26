// Port of the subset of clap's `Command`/`Arg` builder used by vivid.

export class Arg {
  constructor(id) {
    this.id = id;
    this.long = null;
    this.short = null;
    this.help = null;
    this.longHelp = null;
    this.action = null;
    this.valueName = null;
    this.possibleValues = []; // [{ name, help, hide }]
    this.defaultValues = [];
    this.index = null; // positional index (1-based), null until built
    this.numArgs = null; // set during build (Arg::_build)
    this.required = false;
    this.hide = false;
  }

  // `Arg::_build`: fill in the action and `num_args`.
  build() {
    if (this.action === null) {
      if (this.numArgs !== null && this.numArgs.min === 0 && this.numArgs.max === 0) {
        this.action = 'SetTrue';
      } else if (this.isPositional() && this.numArgs !== null &&
        this.numArgs.max === Number.POSITIVE_INFINITY) {
        this.action = 'Append';
      } else {
        this.action = 'Set';
      }
    }
    if (this.numArgs === null) {
      if (this.action === 'Set' || this.action === 'Append') {
        this.numArgs = { min: 1, max: 1 };
      } else {
        this.numArgs = { min: 0, max: 0 };
      }
    }
    return this;
  }

  long_(long) {
    this.long = long;
    return this;
  }

  short_(short) {
    this.short = short;
    return this;
  }

  help_(help) {
    this.help = help;
    return this;
  }

  longHelp_(longHelp) {
    this.longHelp = longHelp;
    return this;
  }

  action_(action) {
    this.action = action;
    return this;
  }

  valueName_(valueName) {
    this.valueName = valueName;
    return this;
  }

  possibleValues_(values) {
    this.possibleValues = values.map((v) => ({ name: v, help: null, hide: false }));
    return this;
  }

  defaultValue_(value) {
    this.defaultValues = [value];
    return this;
  }

  index_(index) {
    this.index = index;
    return this;
  }

  numArgs_(numArgs) {
    this.numArgs = numArgs;
    return this;
  }

  isPositional() {
    return this.long === null && this.short === null;
  }

  takesValue() {
    // `is_takes_value_set`: `num_args.takes_values()` (`max != 0`).
    return this.numArgs.max !== 0;
  }

  // `Arg::to_string` (`Display for Arg`): `stylized(plain, None)`.
  toString() {
    return this.stylized(null);
  }

  // `Arg::stylized`: "--long" (or "-s") plus the value suffix.
  stylized(required) {
    let s = '';
    if (this.long !== null) {
      s += `--${this.long}`;
    } else if (this.short !== null) {
      s += `-${this.short}`;
    }
    return s + this.stylizedArgSuffix(required);
  }

  // `Arg::stylize_arg_suffix`
  stylizedArgSuffix(required) {
    let styled = '';
    if (this.takesValue() && !this.isPositional()) {
      const isOptionalVal = this.numArgs.min === 0;
      if (isOptionalVal) {
        styled += ' [';
      } else {
        styled += ' ';
      }
    }
    if (this.takesValue() || this.isPositional()) {
      const req = required === null ? this.required : required;
      styled += this.renderArgVal(req);
    } else if (this.action === 'Count') {
      styled += '...';
    }
    if (this.takesValue() && !this.isPositional() && this.numArgs.min === 0) {
      styled += ']';
    }
    return styled;
  }

  // `Arg::render_arg_val`
  renderArgVal(required) {
    let rendered = '';
    const numVals = this.numArgs;

    let valNames = [this.valueName !== null ? this.valueName : this.id];
    if (valNames.length === 1) {
      const min = Math.max(1, numVals.min);
      const valName = valNames[0];
      valNames = new Array(min).fill(valName);
    }

    const minVals = numVals.min;
    for (let n = 0; n < valNames.length; n += 1) {
      const valName = valNames[n];
      const isOptionalVal = minVals === 0;
      const isPastMin = minVals <= n;
      const isOptional = this.isPositional()
        ? !required || isPastMin
        : !isOptionalVal && isPastMin;
      const argName = isOptional ? `[${valName}]` : `<${valName}>`;
      if (n !== 0) {
        rendered += ' ';
      }
      rendered += argName;
    }

    let extraValues = false;
    extraValues = extraValues || valNames.length < numVals.max;
    if (this.isPositional() && this.action === 'Append') {
      extraValues = true;
    }
    if (extraValues) {
      rendered += '...';
    }

    return rendered;
  }

  isMultiple() {
    return this.action === 'Append' || this.numArgs.max > 1;
  }
}

export class Command {
  constructor(name) {
    this.name = name;
    this.about = null;
    this.longAbout = null;
    this.version = null;
    this.args = [];
    this.subcommands = [];
    this.subcommandRequired = false;
    this.inferSubcommands = false;
    this.maxTermWidth = null;
    this.disableHelpFlag = false;
    this.disableVersionFlag = false;
    this.disableHelpSubcommand = false;
    this.binName = null;
    this.displayName = null;
    this.beforeHelp = null;
    this.afterHelp = null;
    this.usageName = null;
    this.built = false;
    this.longHelpExists = false;
  }

  about_(about) {
    this.about = about;
    return this;
  }

  version_(version) {
    this.version = version;
    return this;
  }

  arg(arg) {
    this.args.push(arg);
    return this;
  }

  subcommand(cmd) {
    this.subcommands.push(cmd);
    return this;
  }

  subcommandRequired_() {
    this.subcommandRequired = true;
    return this;
  }

  inferSubcommands_() {
    this.inferSubcommands = true;
    return this;
  }

  maxTermWidth_(width) {
    this.maxTermWidth = width;
    return this;
  }

  // `_build_self`: add the default help/version flags and the help subcommand,
  // build the args and number the positionals.
  build() {
    if (this.built) {
      return this;
    }
    this.built = true;

    if (this.subcommands.length === 0) {
      this.disableHelpSubcommand = true;
    }

    this.longHelpExists = this.computeLongHelpExists();

    if (!this.disableHelpFlag) {
      const arg = new Arg('help').short_('h').long_('help').action_('Help');
      if (this.longHelpExists) {
        arg.help_("Print help (see more with '--help')");
        arg.longHelp_("Print help (see a summary with '-h')");
      } else {
        arg.help_('Print help');
      }
      this.args.push(arg);
    }
    if (!this.disableVersionFlag) {
      const arg = new Arg('version').short_('V').long_('version')
        .action_('Version')
        .help_('Print version');
      this.args.push(arg);
    }
    if (!this.disableHelpSubcommand) {
      const helpSubcmd = new Command('help')
        .about_('Print this message or the help of the given subcommand(s)')
        .arg(new Arg('subcommand')
          .action_('Append')
          .numArgs_({ min: 0, max: Number.POSITIVE_INFINITY })
          .valueName_('COMMAND')
          .help_('Print help for the subcommand(s)'));
      helpSubcmd.disableHelpFlag = true;
      helpSubcmd.disableVersionFlag = true;
      helpSubcmd.version = null;
      this.subcommands.push(helpSubcmd);
    }

    let posCounter = 1;
    for (const a of this.args) {
      a.build();
      if (a.isPositional() && a.index === null) {
        a.index = posCounter;
        posCounter += 1;
      }
    }

    return this;
  }

  computeLongHelpExists() {
    const shouldLong = (v) => !v.hide &&
      (v.longHelp !== null ||
        v.possibleValues.some((pv) => !pv.hide && pv.help !== null));
    return this.longAbout !== null || this.args.some(shouldLong);
  }

  find(id) {
    return this.args.find((a) => a.id === id) ?? null;
  }

  findLong(long) {
    return this.args.find((a) => a.long === long) ?? null;
  }

  findShort(short) {
    return this.args.find((a) => a.short === short) ?? null;
  }

  findIndex(index) {
    return this.args.find((a) => a.index === index) ?? null;
  }

  getPositionals() {
    return this.args.filter((a) => a.isPositional());
  }

  getNonPositionals() {
    return this.args.filter((a) => !a.isPositional());
  }

  longs() {
    return this.args.filter((a) => a.long !== null).map((a) => a.long);
  }

  allSubcommandNames() {
    return this.subcommands.map((sc) => sc.name);
  }

  findSubcommand(name) {
    return this.subcommands.find((sc) => sc.name === name) ?? null;
  }

  hasSubcommands() {
    return this.subcommands.length > 0;
  }

  hasVisibleSubcommands() {
    return this.subcommands.some((sc) => !sc.hide);
  }

  hasPositionals() {
    return this.args.some((a) => a.isPositional());
  }

  getBinNameFallback() {
    return this.binName ?? this.name;
  }

  getUsageNameFallback() {
    return this.usageName ?? this.getBinNameFallback();
  }

  getDisplayNameFallback() {
    return this.displayName ?? this.name;
  }

  // `_build_subcommand`: set bin/display/usage names and build the subcommand.
  buildSubcommand(name) {
    const sc = this.findSubcommand(name);
    if (sc === null) {
      return null;
    }
    if (sc.binName === null) {
      sc.binName = this.binName !== null ? `${this.binName} ${sc.name}` : sc.name;
    }
    if (sc.displayName === null) {
      const selfDisplayName = this.displayName ?? this.name;
      const sep = selfDisplayName.length > 0 ? '-' : '';
      sc.displayName = `${selfDisplayName}${sep}${sc.name}`;
    }
    if (sc.usageName === null) {
      sc.usageName = `${this.getUsageNameFallback()} ${sc.name}`;
    }
    sc.build();
    return sc;
  }

  // `Command::debug_assert`: verify the consistency of the command tree.
  debugAssert() {
    this.buildAll();
    const problems = [];
    const seenIds = new Set();
    const seenLongs = new Set();
    const seenShorts = new Set();
    for (const a of this.args) {
      if (seenIds.has(a.id)) {
        problems.push(`duplicate argument id '${a.id}'`);
      }
      seenIds.add(a.id);
      if (a.long !== null) {
        if (seenLongs.has(a.long)) {
          problems.push(`duplicate long flag '--${a.long}'`);
        }
        seenLongs.add(a.long);
      }
      if (a.short !== null) {
        if (seenShorts.has(a.short)) {
          problems.push(`duplicate short flag '-${a.short}'`);
        }
        seenShorts.add(a.short);
      }
    }
    const seenNames = new Set();
    for (const sc of this.subcommands) {
      if (seenNames.has(sc.name)) {
        problems.push(`duplicate subcommand '${sc.name}'`);
      }
      seenNames.add(sc.name);
    }
    let posCounter = 1;
    for (const a of this.getPositionals()) {
      if (a.index !== posCounter) {
        problems.push(`positional argument '${a.id}' has index ${a.index}, expected ${posCounter}`);
      }
      posCounter += 1;
    }
    if (problems.length > 0) {
      throw new Error(`Command '${this.name}' debug assert failed: ${problems.join(', ')}`);
    }
  }

  buildAll() {
    this.build();
    for (const sc of this.subcommands) {
      // Only names that the parser would reach need building; building all is
      // safe and matches `_build_all`.
      const built = this.buildSubcommand(sc.name);
      if (built !== null) {
        built.debugAssert();
      }
    }
  }
}

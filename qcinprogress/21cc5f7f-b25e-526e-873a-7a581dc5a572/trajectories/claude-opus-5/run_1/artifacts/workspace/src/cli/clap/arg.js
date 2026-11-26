// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/** What happens when an argument is encountered on the command line. */
export const ArgAction = Object.freeze({
  /** Store a single value; a second occurrence is an error. */
  Set: 'Set',
  /** Collect every occurrence. */
  Append: 'Append',
  /** Store `true`; a second occurrence is an error. */
  SetTrue: 'SetTrue',
  /** Print help, long when requested through the long flag. */
  Help: 'Help',
  /** Print the version. */
  Version: 'Version',
});

/** The declaration of a single command-line argument. */
export class Arg {
  /**
   * @param {string} id
   */
  constructor(id) {
    /** @type {string} */
    this.id = id;
    /** @type {string|null} */
    this.shortName = null;
    /** @type {string|null} */
    this.longName = null;
    /** @type {string|null} */
    this.valueNameText = null;
    /** @type {string|null} */
    this.helpText = null;
    /** @type {string|null} */
    this.longHelpText = null;
    /** @type {string} */
    this.actionKind = ArgAction.Set;
    /** @type {boolean} */
    this.isRequired = false;
    /** @type {string[]|null} */
    this.possibleValues = null;
    /** @type {boolean} */
    this.ignoresCase = false;
    /** @type {string|null} */
    this.defaultValueText = null;
    /** @type {boolean} */
    this.isHidden = false;
    /** @type {boolean} */
    this.hidesDefaultValue = false;
    /** @type {boolean} */
    this.hidesPossibleValues = false;
    /** @type {number|null} */
    this.displayOrder = null;
    /** @type {number|null} */
    this.index = null;
  }

  /**
   * @param {string} id
   * @returns {Arg}
   */
  static new(id) {
    return new Arg(id);
  }

  /** @returns {Arg} an independent copy of this declaration */
  clone() {
    return Object.assign(new Arg(this.id), this);
  }

  /**
   * @param {string} character
   * @returns {Arg}
   */
  short(character) {
    this.shortName = character;
    return this;
  }

  /**
   * @param {string} name
   * @returns {Arg}
   */
  long(name) {
    this.longName = name;
    return this;
  }

  /**
   * @param {string} name
   * @returns {Arg}
   */
  valueName(name) {
    this.valueNameText = name;
    return this;
  }

  /**
   * @param {string} text
   * @returns {Arg}
   */
  help(text) {
    this.helpText = text;
    return this;
  }

  /**
   * @param {string} text
   * @returns {Arg}
   */
  longHelp(text) {
    this.longHelpText = text;
    return this;
  }

  /**
   * @param {string} kind one of the {@link ArgAction} values
   * @returns {Arg}
   */
  action(kind) {
    this.actionKind = kind;
    return this;
  }

  /**
   * @param {boolean} required
   * @returns {Arg}
   */
  required(required) {
    this.isRequired = required;
    return this;
  }

  /**
   * @param {string[]} values
   * @returns {Arg}
   */
  valueParser(values) {
    this.possibleValues = values;
    return this;
  }

  /**
   * @param {boolean} ignore
   * @returns {Arg}
   */
  ignoreCase(ignore) {
    this.ignoresCase = ignore;
    return this;
  }

  /**
   * @param {string} value
   * @returns {Arg}
   */
  defaultValue(value) {
    this.defaultValueText = value;
    return this;
  }

  /**
   * @param {boolean} hide
   * @returns {Arg}
   */
  hide(hide) {
    this.isHidden = hide;
    return this;
  }

  /**
   * @param {boolean} hide
   * @returns {Arg}
   */
  hideDefaultValue(hide) {
    this.hidesDefaultValue = hide;
    return this;
  }

  /**
   * @param {boolean} hide
   * @returns {Arg}
   */
  hidePossibleValues(hide) {
    this.hidesPossibleValues = hide;
    return this;
  }

  /** @returns {boolean} whether this is a positional argument */
  isPositional() {
    return this.shortName === null && this.longName === null;
  }

  /** @returns {boolean} whether this argument consumes a value */
  takesValue() {
    return this.actionKind === ArgAction.Set || this.actionKind === ArgAction.Append;
  }

  /** @returns {boolean} whether this argument may appear more than once */
  isMultiple() {
    return this.actionKind === ArgAction.Append;
  }

  /** @returns {string} the placeholder used for this argument's value */
  placeholder() {
    return this.valueNameText ?? this.id;
  }

  /** @returns {number} the sort order used when laying out help */
  effectiveDisplayOrder() {
    return this.displayOrder ?? 999;
  }

  /**
   * Render the argument the way the library does in usage strings and error
   * messages: `--long <value>`, `-s <value>` or `[positional]...`.
   *
   * @param {boolean} [asRequired] render a positional as if it were required,
   *   which is what usage strings do for arguments that were provided
   * @returns {string}
   */
  stylized(asRequired = false) {
    if (this.isPositional()) {
      const required = this.isRequired || asRequired;
      const name = required ? `<${this.placeholder()}>` : `[${this.placeholder()}]`;
      return this.isMultiple() ? `${name}...` : name;
    }
    const flag = this.longName !== null ? `--${this.longName}` : `-${this.shortName}`;
    return this.takesValue() ? `${flag} <${this.placeholder()}>` : flag;
  }

  /**
   * @param {boolean} useLong
   * @returns {string} the help text to show
   */
  aboutText(useLong) {
    if (useLong) {
      return this.longHelpText ?? this.helpText ?? '';
    }
    return this.helpText ?? this.longHelpText ?? '';
  }

  /**
   * Whether the presence of this argument means the command has long help that
   * differs from its short help.
   *
   * @returns {boolean}
   */
  contributesLongHelp() {
    return this.longHelpText !== null;
  }
}

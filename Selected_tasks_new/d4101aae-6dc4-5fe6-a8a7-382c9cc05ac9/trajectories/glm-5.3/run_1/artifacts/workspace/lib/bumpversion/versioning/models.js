/**
 * Models for managing versioning of software projects, mirroring
 * `bumpversion/versioning/models.py`.
 */

const { InvalidVersionPartError, PyValueError } = require("../exceptions.js");
const { PyKeyError } = require("../utils.js");
const { keyValString } = require("../utils.js");
const { pyRepr } = require("../../py/values.js");
const { formatValue } = require("../../py/format.js");
const { CalVerFunction, NumericFunction, ValuesFunction } = require("./functions.js");

/**
 * Represent part of a version number.
 *
 * Determines the part function that rules how the part behaves when increased
 * or reset, based on the configuration given.
 */
/**
 * Parse a string like Python's `int`, or return null on failure.
 *
 * @param {string} value The string.
 * @returns {bigint|null} The integer, or null.
 */
function pyIntOrNone(value) {
  const trimmed = value.trim();
  const match = /^[+-]?[0-9_]+$/.exec(trimmed);
  if (!match) return null;
  const cleaned = trimmed.replace(/_/g, "");
  try {
    return BigInt(cleaned);
  } catch {
    return null;
  }
}

class VersionComponent {
  /**
   * @param {object} [opts] Component values.
   * @param {string[]|null} [opts.values] The possible values.
   * @param {string|null} [opts.optionalValue] The value that may be omitted.
   * @param {string|number|null} [opts.firstValue] The first value to increment from.
   * @param {boolean} [opts.independent] Whether the component is independent.
   * @param {boolean} [opts.alwaysIncrement] Whether the component always increments.
   * @param {string|null} [opts.calverFormat] The CalVer format string.
   * @param {string|null} [opts.source] The value source.
   * @param {string|number|null} [opts.value] The current value.
   */
  constructor({
    values = null,
    optionalValue = null,
    firstValue = null,
    independent = false,
    alwaysIncrement = false,
    calverFormat = null,
    source = null,
    value = null,
  } = {}) {
    const { pydanticBool } = require("../../py/values.js");
    this._value = value === null || value === undefined ? null : String(value);
    /** @type {object|null} */
    this.func = null;
    const alwaysIncrementBool = pydanticBool(alwaysIncrement, "always_increment");
    this.alwaysIncrement = alwaysIncrementBool;
    this.independent = alwaysIncrementBool ? true : pydanticBool(independent, "independent");
    this.source = source;
    this.calverFormat = calverFormat;
    if (values) {
      const strValues = values.map((v) => String(v));
      const strOptionalValue = optionalValue === null || optionalValue === undefined ? null : String(optionalValue);
      const strFirstValue = firstValue === null || firstValue === undefined ? null : String(firstValue);
      this.func = new ValuesFunction(strValues, strOptionalValue, strFirstValue);
    } else if (calverFormat) {
      this.func = new CalVerFunction(calverFormat);
      this._value = this._value || this.func.firstValue;
    } else {
      this.func = new NumericFunction(optionalValue, firstValue || "0");
    }
  }

  /**
   * The value of the part.
   */
  get value() {
    return this._value || this.func.optionalValue;
  }

  /**
   * Return a copy of the part.
   *
   * @returns {VersionComponent} The copy.
   */
  copy() {
    return new VersionComponent({
      values: this.func instanceof ValuesFunction ? this.func.values : null,
      optionalValue: this.func.optionalValue,
      firstValue: this.func.firstValue,
      independent: this.independent,
      alwaysIncrement: this.alwaysIncrement,
      calverFormat: this.calverFormat,
      source: this.source,
      value: this._value,
    });
  }

  /**
   * Return a part with bumped value.
   *
   * @returns {VersionComponent} The bumped part.
   */
  bump() {
    const newComponent = this.copy();
    newComponent._value = this.func.bump(this.value);
    return newComponent;
  }

  /**
   * Return a part set to the given value, raising if the value is invalid.
   *
   * @param {string} value The value.
   * @returns {VersionComponent} The new part.
   */
  bumpTo(value) {
    const strValue = String(value);
    this.func.validate(strValue);
    const newComponent = this.copy();
    newComponent._value = strValue;
    return newComponent;
  }

  /**
   * Return a part with the first value.
   *
   * @returns {VersionComponent} The new part.
   */
  null() {
    const newComponent = this.copy();
    newComponent._value = this.func.firstValue;
    return newComponent;
  }

  /**
   * Whether the part is optional.
   */
  get isOptional() {
    return this.value === this.func.optionalValue;
  }

  /**
   * Whether the part is independent of the other parts.
   */
  get isIndependent() {
    return this.independent;
  }

  /**
   * Format the component like Python's `__format__`.
   *
   * @param {string} formatSpec The format spec.
   * @returns {string} The formatted value.
   */
  pyFormat(formatSpec) {
    const asInt = /^-?\d+$/.test(this.value) ? parseInt(this.value, 10) : null;
    if (asInt === null) return this.value;
    return formatValue(asInt, formatSpec);
  }

  /**
   * The Python `repr` of the component.
   */
  [Symbol.for("nodejs.util.inspect.custom")]() {
    return `<bumpversion.VersionPart:${this.func.constructor.name}:${this.value}>`;
  }

  /**
   * The Python `repr` of the component.
   *
   * @returns {string} The representation.
   */
  repr() {
    return `<bumpversion.VersionPart:${this.func.constructor.name}:${this.value}>`;
  }

  /**
   * Format the component like Python's `__format__`: as an integer when the
   * value parses as one, otherwise as the string value.
   *
   * @param {string} [formatSpec] The format specification.
   * @returns {string} The formatted value.
   */
  pyFormat(formatSpec = "") {
    const { formatInt } = require("../../py/format.js");
    const val = pyIntOrNone(this.value);
    if (val === null) return this.value;
    return formatInt(val, formatSpec);
  }

  /**
   * Whether another component has the same value.
   *
   * @param {*} other The other component.
   * @returns {boolean} Whether they are equal.
   */
  equals(other) {
    return other instanceof VersionComponent ? this.value === other.value : false;
  }
}

/**
 * Configuration of a version component, read from the configuration file.
 */
class VersionComponentSpec {
  /**
   * @param {object} [opts] The configuration values.
   */
  constructor(opts = {}) {
    const {
      values = null,
      optionalValue = null,
      firstValue = null,
      independent = false,
      alwaysIncrement = false,
      calverFormat = null,
      dependsOn = null,
    } = opts;
    const { pydanticBool } = require("../../py/values.js");
    this.values = values;
    this.optionalValue = optionalValue;
    this.firstValue = firstValue;
    this.independent = pydanticBool(independent, "independent");
    // Set always_increment to True if calver_format is present and the field is
    // not given, like the model validator.
    this.alwaysIncrement =
      calverFormat && !Object.hasOwn(opts, "alwaysIncrement")
        ? true
        : pydanticBool(alwaysIncrement, "always_increment");
    this.calverFormat = calverFormat;
    this.dependsOn = dependsOn;
  }

  /**
   * Generate a version component from the configuration.
   *
   * @param {string|number|null} [value] The component's value.
   * @returns {VersionComponent} The component.
   */
  createComponent(value = null) {
    return new VersionComponent({
      values: this.values,
      optionalValue: this.optionalValue,
      firstValue: this.firstValue,
      independent: this.independent,
      alwaysIncrement: this.alwaysIncrement,
      calverFormat: this.calverFormat,
      value,
    });
  }

  /**
   * The pydantic model dump, like `model_dump` in mode `python`.
   *
   * @returns {object} The dumped fields.
   */
  modelDump() {
    return {
      values: this.values === null ? null : [...this.values],
      optional_value: this.optionalValue ?? null,
      first_value: this.firstValue ?? null,
      independent: this.independent,
      always_increment: this.alwaysIncrement,
      calver_format: this.calverFormat ?? null,
      depends_on: this.dependsOn ?? null,
    };
  }
}

/**
 * The specification of a version's components and their relationships.
 */
class VersionSpec {
  /**
   * @param {object} components The component configurations.
   * @param {string[]|null} [order] The component order.
   */
  constructor(components, order = null) {
    if (!components || Object.keys(components).length === 0) {
      throw new PyValueError("A VersionSpec must have at least one component.");
    }
    if (!order || order.length === 0) order = Object.keys(components);
    const componentKeys = new Set(Object.keys(components));
    if ([...new Set(order)].filter((name) => !componentKeys.has(name)).length > 0) {
      throw new PyValueError("The order of components refers to items that are not in your components.");
    }
    this.componentConfigs = components;
    this.order = order;
    /** @type {Object<string, string[]>} */
    this.dependencyMap = {};
    let previousComponent = this.order[0];
    this.alwaysIncrement = Object.entries(components)
      .filter(([, config]) => config.alwaysIncrement)
      .map(([name]) => name);
    for (const component of this.order.slice(1)) {
      if (components[component].independent) continue;
      if (components[component].dependsOn) {
        if (!this.dependencyMap[components[component].dependsOn]) this.dependencyMap[components[component].dependsOn] = [];
        this.dependencyMap[components[component].dependsOn].push(component);
      } else {
        if (!this.dependencyMap[previousComponent]) this.dependencyMap[previousComponent] = [];
        this.dependencyMap[previousComponent].push(component);
      }
      previousComponent = component;
    }
  }

  /**
   * Generate a version from the given values.
   *
   * @param {object} values The component values.
   * @returns {Version} The version.
   */
  createVersion(values) {
    const components = {};
    for (const [key, compConfig] of Object.entries(this.componentConfigs)) {
      components[key] = compConfig.createComponent(values[key] !== undefined ? values[key] : null);
    }
    return new Version(this, components);
  }

  /**
   * The parts that depend on the given part.
   *
   * @param {string} componentName The part name.
   * @returns {string[]} The dependents, in the order the traversal finds them.
   */
  getDependents(componentName) {
    const stack = [...(this.dependencyMap[componentName] || [])];
    const visited = [];
    while (stack.length > 0) {
      const e = stack.pop();
      if (!visited.includes(e)) {
        visited.push(e);
        stack.unshift(...(this.dependencyMap[e] || []));
      }
    }
    return visited;
  }
}

/**
 * The specification of a version and its parts.
 */
class Version {
  /**
   * @param {VersionSpec} versionSpec The version specification.
   * @param {Object<string, VersionComponent>} components The components.
   * @param {string|null} [original] The original string.
   */
  constructor(versionSpec, components, original = null) {
    this.versionSpec = versionSpec;
    this.components = components;
    this.original = original;
  }

  /**
   * The values of the parts.
   *
   * @returns {Object<string, VersionComponent>} The components.
   */
  values() {
    return { ...this.components };
  }

  /**
   * Get a component by name, like `__getitem__`.
   *
   * @param {string} key The name.
   * @returns {VersionComponent} The component.
   */
  get(key) {
    if (!Object.hasOwn(this.components, key)) throw new PyKeyError(key);
    return this.components[key];
  }

  /**
   * The number of components, like `__len__`.
   */
  get length() {
    return Object.keys(this.components).length;
  }

  /**
   * The component names, like `__iter__`.
   *
   * @returns {string[]} The names.
   */
  * [Symbol.iterator]() {
    yield* Object.keys(this.components);
  }

  /**
   * The Python `repr` of the version.
   *
   * @returns {string} The representation.
   */
  repr() {
    const plain = {};
    for (const [key, value] of Object.entries(this.components)) plain[key] = value.value;
    return `<bumpversion.Version:${keyValString(plain)}>`;
  }

  /**
   * Whether another version has the same component values.
   *
   * @param {*} other The other version.
   * @returns {boolean} Whether they are equal.
   */
  equals(other) {
    if (!(other instanceof Version)) return false;
    return Object.entries(this.components).every(([key, value]) => value.equals(other.components[key]));
  }

  /**
   * The names of the parts that are required.
   *
   * @returns {string[]} The names.
   */
  requiredComponents() {
    return Object.entries(this.components)
      .filter(([, value]) => value.value !== value.func.optionalValue)
      .map(([key]) => key);
  }

  /**
   * Increase the value of the specified component, reset its dependents, and
   * return a new version.
   *
   * @param {string} componentName The component name.
   * @returns {Version} The new version.
   */
  bump(componentName) {
    return this._change(componentName, (component) => component.bump());
  }

  /**
   * Set the specified component to a value, reset its dependents, and return
   * a new version.
   *
   * @param {string} componentName The component name.
   * @param {string} value The value.
   * @returns {Version} The new version.
   */
  bumpTo(componentName, value) {
    return this._change(componentName, (component) => component.bumpTo(value));
  }

  /**
   * Apply a change to the specified component, reset its dependents, and
   * return a new version.
   *
   * @param {string} componentName The component name.
   * @param {function(object): object} change The change to apply.
   * @returns {Version} The new version.
   */
  _change(componentName, change) {
    if (!(componentName in this.components)) {
      throw new InvalidVersionPartError(`No part named ${pyRepr(componentName)}`);
    }

    const newValues = { ...this.components };
    const [alwaysIncrValues, componentsToReset] = this._alwaysIncrement();
    Object.assign(newValues, alwaysIncrValues);

    if (!componentsToReset.has(componentName)) {
      newValues[componentName] = change(this.components[componentName]);
      for (const dependent of this.versionSpec.getDependents(componentName)) {
        componentsToReset.add(dependent);
      }
    }

    for (const component of componentsToReset) {
      if (!this.components[component].isIndependent) {
        newValues[component] = this.components[component].null();
      }
    }

    return new Version(this.versionSpec, newValues, this.original);
  }

  /**
   * The components that always increment and their dependents.
   *
   * @returns {[Object<string, object>, Set<string>]} The values and the dependents.
   */
  _alwaysIncrement() {
    const components = this.versionSpec.alwaysIncrement;
    const values = {};
    for (const name of components) values[name] = this.components[name].bump();
    const dependents = {};
    for (const name of components) dependents[name] = this.versionSpec.getDependents(name);
    for (const [componentName, value] of Object.entries(values)) {
      if (value.equals(this.components[componentName])) {
        delete dependents[componentName];
      }
    }
    const uniqueDependents = new Set();
    for (const list of Object.values(dependents)) {
      for (const name of list) uniqueDependents.add(name);
    }
    return [values, uniqueDependents];
  }
}

module.exports = {
  Version,
  VersionComponent,
  VersionComponentSpec,
  VersionSpec,
};

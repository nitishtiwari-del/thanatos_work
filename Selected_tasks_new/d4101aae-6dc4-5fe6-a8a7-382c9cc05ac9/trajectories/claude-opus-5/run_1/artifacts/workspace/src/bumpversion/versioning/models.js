"use strict";

const { InvalidVersionPartError } = require("../exceptions");
const { keyValString } = require("../utils");
const { formatValue } = require("../../py/format");
const { CalVerFunction, NumericFunction, ValuesFunction } = require("./functions");

/**
 * Part of a version number.
 *
 * Determines the part function that rules how the part behaves when increased
 * or reset based on the configuration given.
 */
class VersionComponent {
  /** @param {object} [options] The component configuration and value. */
  constructor(options = {}) {
    const {
      values = null,
      optionalValue = null,
      firstValue = null,
      independent = false,
      alwaysIncrement = false,
      calverFormat = null,
      source = null,
      value = null,
    } = options;
    this._value = value === null || value === undefined ? null : String(value);
    this.func = null;
    this.alwaysIncrement = alwaysIncrement;
    this.independent = alwaysIncrement ? true : independent;
    this.source = source;
    this.calverFormat = calverFormat;
    if (values && values.length) {
      const strValues = values.map((item) => String(item));
      const strOptional = optionalValue === null || optionalValue === undefined ? null : String(optionalValue);
      const strFirst = firstValue === null || firstValue === undefined ? null : String(firstValue);
      this.func = new ValuesFunction(strValues, strOptional, strFirst);
    } else if (calverFormat) {
      this.func = new CalVerFunction(calverFormat);
      this._value = this._value || this.func.firstValue;
    } else {
      this.func = new NumericFunction(optionalValue, firstValue || "0");
    }
  }

  /** @returns {string} The value of the part. */
  get value() {
    return this._value || this.func.optionalValue;
  }

  /** @returns {VersionComponent} A copy of the part. */
  copy() {
    return new VersionComponent({
      values: this.func._values || null,
      optionalValue: this.func.optionalValue,
      firstValue: this.func.firstValue,
      independent: this.independent,
      alwaysIncrement: this.alwaysIncrement,
      calverFormat: this.calverFormat,
      source: this.source,
      value: this._value,
    });
  }

  /** @returns {VersionComponent} A part with a bumped value. */
  bump() {
    const newComponent = this.copy();
    newComponent._value = this.func.bump(this.value);
    return newComponent;
  }

  /**
   * Return a part set to the given value.
   *
   * @param {string} value The new value.
   * @returns {VersionComponent} The new part.
   */
  bumpTo(value) {
    const text = String(value);
    this.func.validate(text);
    const newComponent = this.copy();
    newComponent._value = text;
    return newComponent;
  }

  /** @returns {VersionComponent} A part with the first value. */
  null() {
    const newComponent = this.copy();
    newComponent._value = this.func.firstValue;
    return newComponent;
  }

  /** @returns {boolean} Is the part optional? */
  get isOptional() {
    return this.value === this.func.optionalValue;
  }

  /** @returns {boolean} Is the part independent of the other parts? */
  get isIndependent() {
    return this.independent;
  }

  /**
   * Python's `format(component, spec)`: numeric values format as integers.
   *
   * @param {string} formatSpec The format specification.
   * @returns {string} The formatted value.
   */
  __format__(formatSpec) {
    if (!/^[+-]?\d+$/.test(this.value.trim())) return this.value;
    return formatValue(BigInt(this.value.trim()), formatSpec);
  }

  /** @returns {string} Python's `str()` of the component. */
  __str__() {
    return this.value;
  }

  /** @returns {string} Python's `repr()` of the component. */
  __repr__() {
    return `<bumpversion.VersionPart:${this.func.constructor.name}:${this.value}>`;
  }

  /**
   * Compare two components by value.
   *
   * @param {*} other The other component.
   * @returns {boolean} `true` when the values are equal.
   */
  equals(other) {
    return other instanceof VersionComponent ? this.value === other.value : false;
  }
}

/** Configuration of a version component, as read from the configuration file. */
class VersionComponentSpec {
  /** @param {object} [options] The component configuration. */
  constructor(options = {}) {
    const data = { ...options };
    if (data.calver_format && !("always_increment" in data)) data.always_increment = true;
    this.values = data.values ?? null;
    this.optional_value = data.optional_value === undefined ? null : data.optional_value;
    this.first_value = data.first_value === undefined ? null : data.first_value;
    this.independent = data.independent ?? false;
    this.always_increment = data.always_increment ?? false;
    this.calver_format = data.calver_format ?? null;
    this.depends_on = data.depends_on ?? null;
  }

  /**
   * Generate a version component from the configuration.
   *
   * @param {string|null} [value] The value of the component.
   * @returns {VersionComponent} The component.
   */
  createComponent(value = null) {
    return new VersionComponent({
      values: this.values,
      optionalValue: this.optional_value,
      firstValue: this.first_value,
      independent: this.independent,
      alwaysIncrement: this.always_increment,
      calverFormat: this.calver_format,
      value,
    });
  }

  /** @returns {object} The model dump used by `show`. */
  modelDump() {
    return {
      values: this.values,
      optional_value: this.optional_value,
      first_value: this.first_value,
      independent: this.independent,
      always_increment: this.always_increment,
      calver_format: this.calver_format,
      depends_on: this.depends_on,
    };
  }
}

/** The specification of a version's components and their relationships. */
class VersionSpec {
  /**
   * @param {Map<string, VersionComponentSpec>|object} components The components.
   * @param {string[]|null} [order] The order of the components.
   */
  constructor(components, order = null) {
    const entries = components instanceof Map ? components : new Map(Object.entries(components));
    if (!entries.size) throw new Error("A VersionSpec must have at least one component.");
    const componentOrder = order && order.length ? order : Array.from(entries.keys());
    for (const name of componentOrder) {
      if (!entries.has(name)) throw new Error("The order of components refers to items that are not in your components.");
    }
    this.componentConfigs = entries;
    this.order = componentOrder;
    this.dependencyMap = new Map();
    let previousComponent = this.order[0];
    this.alwaysIncrement = [];
    for (const [name, config] of entries) {
      if (config.always_increment) this.alwaysIncrement.push(name);
    }
    for (const component of this.order.slice(1)) {
      const config = entries.get(component);
      if (config.independent) continue;
      const key = config.depends_on ? config.depends_on : previousComponent;
      if (!this.dependencyMap.has(key)) this.dependencyMap.set(key, []);
      this.dependencyMap.get(key).push(component);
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
    const components = new Map();
    for (const [key, config] of this.componentConfigs) {
      const value = Object.prototype.hasOwnProperty.call(values, key) ? values[key] : undefined;
      components.set(key, config.createComponent(value === undefined ? null : value));
    }
    return new Version(this, components);
  }

  /**
   * The parts that depend on the given part.
   *
   * @param {string} componentName The component name.
   * @returns {string[]} The dependent components.
   */
  getDependents(componentName) {
    const stack = (this.dependencyMap.get(componentName) || []).slice();
    const visited = [];
    while (stack.length) {
      const element = stack.pop();
      if (!visited.includes(element)) {
        visited.push(element);
        const children = this.dependencyMap.get(element) || [];
        for (const child of children) stack.unshift(child);
      }
    }
    return visited;
  }
}

/** A version and its parts. */
class Version {
  /**
   * @param {VersionSpec} versionSpec The version specification.
   * @param {Map<string, VersionComponent>} components The components.
   * @param {string|null} [original] The original version string.
   */
  constructor(versionSpec, components, original = null) {
    this.versionSpec = versionSpec;
    this.components = components;
    this.original = original;
  }

  /** @returns {Map<string, VersionComponent>} The components. */
  values() {
    return new Map(this.components);
  }

  /** @returns {string[]} The component names. */
  keys() {
    return Array.from(this.components.keys());
  }

  /**
   * Get a component by name.
   *
   * @param {string} key The component name.
   * @returns {VersionComponent} The component.
   */
  get(key) {
    return this.components.get(key);
  }

  /** @returns {number} The number of components. */
  get length() {
    return this.components.size;
  }

  /** @returns {string} Python's `repr()` of the version. */
  __repr__() {
    return `<bumpversion.Version:${keyValString(this.components)}>`;
  }

  /**
   * Compare two versions by their component values.
   *
   * @param {*} other The other version.
   * @returns {boolean} `true` when all components are equal.
   */
  equals(other) {
    if (!(other instanceof Version)) return false;
    for (const [key, value] of this.components) {
      const otherValue = other.components.get(key);
      if (!otherValue || !value.equals(otherValue)) return false;
    }
    return true;
  }

  /** @returns {string[]} The names of the parts that are required. */
  requiredComponents() {
    const result = [];
    for (const [key, value] of this.components) {
      if (value.value !== value.func.optionalValue) result.push(key);
    }
    return result;
  }

  /**
   * Increase the value of the specified component and reset its dependents.
   *
   * @param {string} componentName The component to bump.
   * @returns {Version} The new version.
   */
  bump(componentName) {
    return this.change(componentName, (component) => component.bump());
  }

  /**
   * Set the specified component to a value and reset its dependents.
   *
   * @param {string} componentName The component to set.
   * @param {string} value The new value.
   * @returns {Version} The new version.
   */
  bumpTo(componentName, value) {
    return this.change(componentName, (component) => component.bumpTo(value));
  }

  /**
   * Apply a change to a component and reset its dependents.
   *
   * @param {string} componentName The component to change.
   * @param {Function} change The change to apply.
   * @returns {Version} The new version.
   */
  change(componentName, change) {
    if (!this.components.has(componentName)) {
      throw new InvalidVersionPartError(`No part named ${require("../../py/repr").pyRepr(componentName)}`);
    }
    const newValues = new Map(this.components);
    const [alwaysIncrValues, componentsToReset] = this.alwaysIncrementParts();
    for (const [key, value] of alwaysIncrValues) newValues.set(key, value);
    if (!componentsToReset.has(componentName)) {
      newValues.set(componentName, change(this.components.get(componentName)));
      for (const dependent of this.versionSpec.getDependents(componentName)) componentsToReset.add(dependent);
    }
    for (const component of componentsToReset) {
      if (!this.components.get(component).isIndependent) {
        newValues.set(component, this.components.get(component).null());
      }
    }
    return new Version(this.versionSpec, newValues, this.original);
  }

  /** @returns {Map<string, string[]>} The dependents of always-incrementing parts. */
  alwaysIncrDependencies() {
    const result = new Map();
    for (const name of this.versionSpec.alwaysIncrement) result.set(name, this.versionSpec.getDependents(name));
    return result;
  }

  /** @returns {Map<string, VersionComponent>} The bumped always-incrementing parts. */
  incrementAlwaysIncr() {
    const result = new Map();
    for (const name of this.versionSpec.alwaysIncrement) result.set(name, this.components.get(name).bump());
    return result;
  }

  /** @returns {[Map<string, VersionComponent>, Set<string>]} The always-incremented parts and their dependents. */
  alwaysIncrementParts() {
    const values = this.incrementAlwaysIncr();
    const dependents = this.alwaysIncrDependencies();
    for (const [componentName, value] of values) {
      if (value.equals(this.components.get(componentName))) dependents.delete(componentName);
    }
    const uniqueDependents = new Set();
    for (const list of dependents.values()) {
      for (const item of list) uniqueDependents.add(item);
    }
    return [values, uniqueDependents];
  }
}

module.exports = { VersionComponent, VersionComponentSpec, VersionSpec, Version };

/**
 * `java.lang.System`: the system property table and the host environment.
 *
 * The property table is the library's own, as the JVM's is: it is not
 * `process.env`, which only ever holds the host environment.
 */

const properties = new Map();

/** `System.getProperty(key)`: the property value, or null when it is not set. */
export function getProperty(key) {
  return properties.has(key) ? properties.get(key) : null;
}

/** `System.setProperty(key, value)`: returns the previous value, or null. */
export function setProperty(key, value) {
  const previous = getProperty(key);
  properties.set(key, value);
  return previous;
}

/** `System.clearProperty(key)`: returns the removed value, or null. */
export function clearProperty(key) {
  const previous = getProperty(key);
  properties.delete(key);
  return previous;
}

/** `System.getenv(key)`: the host environment variable, or null when unset. */
export function getenv(key) {
  return Object.prototype.hasOwnProperty.call(process.env, key)
    ? process.env[key]
    : null;
}

/** `System.getenv()`: the host environment as an array of key/value pairs. */
export function getenvEntries() {
  return Object.entries(process.env);
}

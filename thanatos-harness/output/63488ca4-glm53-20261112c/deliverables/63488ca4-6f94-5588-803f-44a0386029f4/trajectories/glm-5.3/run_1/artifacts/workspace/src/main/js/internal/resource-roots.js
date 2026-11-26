/**
 * The resource roots that replace the original's classpath.
 *
 * The roots are the registered ones, in registration order, followed by the
 * directories listed in the `DOTENV_CLASSPATH` environment variable (separated
 * by `:`), which are read when a file is loaded. A resource name is looked up
 * under each root in order, with one leading `/` dropped, and is found only as
 * a regular, readable file inside that root.
 */

import fs from "node:fs";
import constants from "node:constants";

/** The registered roots, in registration order. */
let registeredRoots = [];

/** The directories listed in `DOTENV_CLASSPATH`, read when a file is loaded. */
function envRoots() {
  const value = process.env.DOTENV_CLASSPATH;
  if (value === undefined || value === "") return [];
  return value.split(":").filter((root) => root !== "");
}

/**
 * All roots, in lookup order: the registered ones, then the environment ones.
 * @returns {string[]}
 */
export function allRoots() {
  return [...registeredRoots, ...envRoots()];
}

/** Replaces the registered roots. */
export function setClasspathRoots(roots) {
  registeredRoots = [...roots];
}

/** Adds a root, after the ones registered so far. */
export function addClasspathRoot(root) {
  registeredRoots.push(root);
}

/** Removes every registered root. */
export function clearClasspathRoots() {
  registeredRoots = [];
}

/** The registered roots, in registration order. */
export function classpathRoots() {
  return [...registeredRoots];
}

/**
 * Finds the resource named `name`, which is looked up under each root in order
 * with one leading `/` dropped, and reads its bytes.
 *
 * @param {string} name the resource name
 * @returns {Uint8Array} the resource's bytes
 * @throws {Error} with `code` "NOT_FOUND" when no root holds a regular, readable
 * file with that name
 */
export function readResource(name) {
  const relative = name.startsWith("/") ? name.substring(1) : name;
  for (const root of allRoots()) {
    const base = root.endsWith("/") ? root : root + "/";
    const candidate = base + relative;
    if (!isRegularReadableFile(candidate)) continue;
    return new Uint8Array(fs.readFileSync(candidate));
  }
  const error = new Error("resource not found: " + name);
  error.code = "NOT_FOUND";
  throw error;
}

/** Is the path a regular, readable file (following symbolic links)? */
function isRegularReadableFile(path) {
  let stats;
  try {
    stats = fs.statSync(path);
  } catch {
    return false;
  }
  if (!stats.isFile()) return false;
  try {
    fs.accessSync(path, constants.R_OK);
  } catch {
    return false;
  }
  return true;
}

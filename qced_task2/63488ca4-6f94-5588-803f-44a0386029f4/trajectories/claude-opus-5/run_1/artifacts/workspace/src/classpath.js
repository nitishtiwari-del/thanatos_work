/**
 * The resource roots, which take the place of the Java classpath.
 *
 * A resource is looked up under the registered roots, in registration order, and
 * then under the directories listed in the `DOTENV_CLASSPATH` environment
 * variable, which is read every time a file is loaded.
 */

const PATH_SEPARATOR = ":";

const registered = [];

/** Replaces the registered resource roots with the given directories. */
export function setClasspathRoots(dirs) {
  registered.length = 0;
  for (const dir of dirs) {
    registered.push(dir);
  }
}

/** Appends a directory to the registered resource roots. */
export function addClasspathRoot(dir) {
  registered.push(dir);
}

/** Removes every registered resource root. */
export function clearClasspathRoots() {
  registered.length = 0;
}

/** The registered resource roots, in registration order. */
export function classpathRoots() {
  return registered.slice();
}

/** The roots a lookup walks: the registered ones, then `DOTENV_CLASSPATH`. */
export function resourceRoots() {
  const fromEnvironment = (process.env.DOTENV_CLASSPATH ?? "")
    .split(PATH_SEPARATOR)
    .filter((dir) => dir !== "");
  return [...registered, ...fromEnvironment];
}

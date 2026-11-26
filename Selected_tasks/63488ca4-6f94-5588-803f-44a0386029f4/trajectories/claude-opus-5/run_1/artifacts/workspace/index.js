/**
 * dotenv-java
 * copyright 2021 - Carmine DiMascio
 * license - Apache 2.0
 *
 * Provides a system to manage environment variables using a .env file.
 */

export { Dotenv } from "./src/dotenv.js";
export { DotenvBuilder } from "./src/dotenv-builder.js";
export { DotenvEntry } from "./src/dotenv-entry.js";
export { DotenvException } from "./src/dotenv-exception.js";
export { UnsupportedOperationException } from "./src/internal/jdk/exceptions.js";
export { clearProperty, getProperty, setProperty } from "./src/system.js";
export {
  addClasspathRoot,
  classpathRoots,
  clearClasspathRoots,
  setClasspathRoots,
} from "./src/classpath.js";

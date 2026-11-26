/**
 * (Internal) Reads a .env file.
 */

import { DotenvException } from "../dotenv-exception.js";
import { loadFileFromClasspath } from "./classpath-helper.js";
import { exists, readAllLines } from "./jdk/files.js";
import { pathsGet, pathsGetUri } from "./jdk/paths.js";
import {
  removeFirstBeforeEnd,
  replaceAllLiteral,
  replaceFirstPrefix,
} from "./jdk/strings.js";
import { uriCreate } from "./jdk/uri.js";

const URI_PREFIXES = ["file:", "android.resource:", "jimfs:"];

/** The working directory, as `getPath(".").toAbsolutePath().normalize()` renders it. */
function workingDirectory() {
  return process.cwd();
}

export class DotenvReader {
  #directory;
  #filename;

  /**
   * @param {string} directory the directory containing the .env file
   * @param {string} filename the file name of the .env file e.g. .env
   */
  constructor(directory, filename) {
    this.#directory = directory;
    this.#filename = filename;
  }

  /**
   * (Internal) Reads the .env file.
   * @returns {string[]} the contents of each line in the .env file
   */
  read() {
    let dir = replaceAllLiteral(this.#directory, "\\", "/");
    dir = removeFirstBeforeEnd(dir, ".env");
    dir = removeFirstBeforeEnd(dir, "/");

    const location = `${dir}/${this.#filename}`;
    const lowerLocation = location.toLowerCase();
    const path = URI_PREFIXES.some((prefix) => lowerLocation.startsWith(prefix))
      ? pathsGetUri(uriCreate(location))
      : pathsGet(location);

    if (exists(path)) {
      return readAllLines(path);
    }

    try {
      return loadFileFromClasspath(replaceFirstPrefix(location, "./", "/"));
    } catch (error) {
      if (!(error instanceof DotenvException)) {
        throw error;
      }
      const cwdMessage = !path.isAbsolute()
        ? `(working directory: ${workingDirectory()})`
        : "";
      error.addSuppressed(
        new DotenvException(
          `Could not find ${path.toString()} on the file system ${cwdMessage}`,
        ),
      );
      throw error;
    }
  }
}

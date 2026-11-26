/**
 * (Internal) Loads a resource through the resource roots.
 *
 * Java reads a classpath resource with a `Scanner`, which decodes UTF-8 with
 * replacement and breaks lines on U+0085, U+2028 and U+2029 as well as on CR and
 * LF, and which stops once the rest of the resource holds no token.
 */

import { resourceRoots } from "../classpath.js";
import { DotenvException } from "../dotenv-exception.js";
import { decodeReplacing } from "./jdk/charset.js";
import { readResourceOrNull } from "./jdk/files.js";
import { scannerLines } from "./jdk/lines.js";

/** Whether the resource name stays under its root once `.` and `..` are applied. */
function staysUnderRoot(name) {
  let depth = 0;
  for (const segment of name.split("/")) {
    if (segment === "" || segment === ".") {
      continue;
    }
    if (segment === "..") {
      if (depth === 0) {
        return false;
      }
      depth--;
    } else {
      depth++;
    }
  }
  return true;
}

function findResource(name) {
  if (name === "" || !staysUnderRoot(name)) {
    return null;
  }
  for (const root of resourceRoots()) {
    const bytes = readResourceOrNull(`${root}/${name}`);
    if (bytes !== null) {
      return bytes;
    }
  }
  return null;
}

/**
 * Reads the resource at the given location and returns its lines.
 * @throws {DotenvException} when no root holds the resource
 */
export function loadFileFromClasspath(location) {
  const name = location.startsWith("/") ? location.slice(1) : location;
  const bytes = findResource(name);
  if (bytes === null) {
    throw new DotenvException(`Could not find ${location} on the classpath`);
  }
  return scannerLines(decodeReplacing(bytes));
}

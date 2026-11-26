/**
 * The original's `DotenvReader` and `ClasspathHelper`, which find the .env file
 * and turn it into lines.
 */

import fs from "node:fs";

import { readAllLines, scannerLines } from "./jdk-lines.js";
import { decodeUtf8 } from "./jdk-utf8.js";
import { isAbsolute, getPath, normalizedWorkingDirectory } from "./jdk-path.js";
import { createUri, pathsGetUri } from "./jdk-uri.js";
import { toLowerCase, dollarMatchesAt } from "./jdk-string.js";
import { readResource } from "./resource-roots.js";
import { DotenvException } from "./dotenv-exceptions.js";
import { IOException, AccessDeniedException } from "./jdk-exceptions.js";

/** Java's `String.replaceFirst` for the regex `\.env$` on a whole string. */
function removeTrailingDotEnv(s) {
  const n = s.length;
  for (let i = 0; i + 4 <= n; i++) {
    if (s.substring(i, i + 4) !== ".env") continue;
    if (dollarMatchesAt(s, i + 4)) return s.substring(0, i) + s.substring(i + 4);
  }
  return s;
}

/** Java's `String.replaceFirst` for the regex `/$` on a whole string. */
function removeTrailingSlash(s) {
  for (let i = 0; i < s.length; i++) {
    if (s.charCodeAt(i) === 0x2f && dollarMatchesAt(s, i + 1)) {
      return s.substring(0, i) + s.substring(i + 1);
    }
  }
  return s;
}

/** Java's `String.replaceFirst` for the regex `^\./` on a whole string. */
function replaceLeadingDotSlash(s) {
  return s.startsWith("./") ? "/" + s.substring(2) : s;
}

/**
 * Does `location`, lower-cased the way `String.toLowerCase` does it, start with
 * one of the prefixes that the original resolves as a URI?
 */
function isUriLocation(location) {
  const lower = toLowerCase(location);
  return (
    lower.startsWith("file:") ||
    lower.startsWith("android.resource:") ||
    lower.startsWith("jimfs:")
  );
}

/**
 * (Internal) Reads the .env file.
 *
 * @param {string} directory the directory containing the .env file
 * @param {string} filename the file name of the .env file e.g. .env
 * @returns {string[]} the contents of each line of the .env file
 * @throws {DotenvException} if a dotenv error occurs
 * @throws {import("./jdk-exceptions.js").JdkError} if a JDK error escapes the
 * original's `Paths.get` or `URI.create`
 */
export function read(directory, filename) {
  let dir = directory.split("\\").join("/");
  dir = removeTrailingDotEnv(dir);
  dir = removeTrailingSlash(dir);

  const location = dir + "/" + filename;
  const pathText = isUriLocation(location)
    ? pathsGetUri(createUri(location))
    : getPath(location);

  if (fileExists(pathText)) {
    return readAllLinesFromFile(pathText);
  }

  try {
    return readFromResourceRoots(location);
  } catch (e) {
    if (e instanceof DotenvException) {
      const cwd = normalizedWorkingDirectory(process.cwd());
      const cwdMessage = isAbsolute(pathText) ? "" : "(working directory: " + cwd + ")";
      e.addSuppressed(
        new DotenvException("Could not find " + pathText + " on the file system " + cwdMessage)
      );
      throw e;
    }
    throw e;
  }
}

/** `Files.exists`, which reports false whenever the file's existence is unknown. */
function fileExists(pathText) {
  try {
    fs.statSync(pathText);
    return true;
  } catch {
    return false;
  }
}

/**
 * `Files.readAllLines`, which reads the file as UTF-8 and throws the JDK's
 * `IOException` for a directory, a file that cannot be opened, or bytes that
 * are not valid UTF-8.
 *
 * @param {string} pathText
 * @returns {string[]}
 */
function readAllLinesFromFile(pathText) {
  let bytes;
  try {
    bytes = fs.readFileSync(pathText);
  } catch (e) {
    throw ioExceptionFor(e, pathText);
  }
  const content = decodeUtf8(new Uint8Array(bytes));
  return readAllLines(content);
}

/** Maps a file system error to the JDK's exception for it. */
function ioExceptionFor(e, pathText) {
  if (e.code === "EACCES" || e.code === "EPERM") {
    return new AccessDeniedException(pathText, null, null);
  }
  if (e.code === "EISDIR") {
    return new IOException("Is a directory");
  }
  return new IOException(e.message);
}

/**
 * `ClasspathHelper.loadFileFromClasspath`, which reads a resource with a
 * `java.util.Scanner`, and throws the missing-resource error the original
 * throws.
 *
 * @param {string} location the location, with a leading `./` replaced by `/`
 * @returns {string[]}
 */
function readFromResourceRoots(location) {
  const name = replaceLeadingDotSlash(location);
  let bytes;
  try {
    bytes = readResource(name);
  } catch (e) {
    if (e.code === "NOT_FOUND") {
      throw new DotenvException("Could not find " + name + " on the classpath");
    }
    throw e;
  }
  return scannerLines(bytes);
}

/**
 * Reproductions of the JDK exception classes that the original library can let
 * escape, with their simple class names and message text, so that failures
 * surface with the same `name` and `message` as on the JVM.
 */

/**
 * Base class for the JDK-named errors thrown by this package. Every error the
 * library throws for string arguments is an instance of a class that extends
 * `Error` and sets its `name` to the JDK exception's simple class name.
 */
export class JdkError extends Error {
  /**
   * @param {string} name the JDK exception's simple class name
   * @param {string|null} message the JDK exception's message (`getMessage()`)
   */
  constructor(name, message) {
    super(message);
    this.name = name;
  }
}

/**
 * The `java.io.IOException` family: the original's `DotenvParser` wraps these
 * in a `DotenvException` whose message is the exception's `toString()`.
 */
export class JdkIOException extends JdkError {
  /**
   * @param {string} name the JDK exception's simple class name
   * @param {string|null} message the JDK exception's message
   * @param {string} fullName the class name `toString()` prefixes the message with
   */
  constructor(name, message, fullName) {
    super(name, message);
    this.fullName = fullName;
  }

  /** The JDK's `Throwable.toString()`. */
  toString() {
    return this.fullName + (this.message === null ? "" : ": " + this.message);
  }
}

/**
 * `java.nio.file.InvalidPathException.getMessage()`
 * @private
 */
function invalidPathMessage(input, reason, index) {
  const sb = [];
  if (reason !== null) sb.push(reason);
  if (index !== null && index > -1) sb.push(" at index " + index);
  if (input !== null && input.length > 0) sb.push(": " + input);
  return sb.join("");
}

/** java.nio.charset.MalformedInputException */
export class MalformedInputException extends JdkIOException {
  constructor(inputLength) {
    super("MalformedInputException", "Input length = " + inputLength, "java.nio.charset.MalformedInputException");
  }
}

/** java.nio.file.InvalidPathException */
export class InvalidPathException extends JdkError {
  constructor(input, reason, index) {
    super("InvalidPathException", invalidPathMessage(input, reason, index));
  }

  toString() {
    return "java.nio.file.InvalidPathException: " + this.message;
  }
}

/** java.lang.IllegalArgumentException (e.g. from `URI.create`). */
export class IllegalArgumentException extends JdkError {
  constructor(message) {
    super("IllegalArgumentException", message);
  }
}

/** java.nio.file.FileSystemNotFoundException (from `Paths.get(URI)`). */
export class FileSystemNotFoundException extends JdkError {
  constructor(message) {
    super("FileSystemNotFoundException", message);
  }
}

/** java.io.IOException */
export class IOException extends JdkIOException {
  constructor(message) {
    super("IOException", message ?? null, "java.io.IOException");
  }
}

/**
 * Builds the JDK's `java.nio.file.FileSystemException.getMessage()` text.
 * @private
 */
function fileSystemExceptionMessage(file, other, reason) {
  if (file === null && other === null && reason === null) return null;
  const sb = [];
  if (file !== null) sb.push(file);
  if (other !== null) sb.push(" -> " + other);
  if (reason !== null) sb.push(": " + reason);
  return sb.join("");
}

/**
 * Base of java.nio.file's FileSystemException family. The subclass name is
 * set by the code that throws it (AccessDeniedException, NoSuchFileException, ...).
 */
export class FileSystemException extends JdkIOException {
  /**
   * @param {string} name the JDK exception's simple class name
   * @param {string|null} file the file involved
   * @param {string|null} other the other file involved
   * @param {string|null} reason the reason string
   */
  constructor(name, file, other, reason) {
    super(name, fileSystemExceptionMessage(file, other, reason), "java.nio.file." + name);
  }
}

/** java.nio.file.AccessDeniedException */
export class AccessDeniedException extends FileSystemException {
  constructor(file, other, reason) {
    super("AccessDeniedException", file, other, reason);
  }
}

/** java.nio.file.NoSuchFileException */
export class NoSuchFileException extends FileSystemException {
  constructor(file, other, reason) {
    super("NoSuchFileException", file, other, reason);
  }
}

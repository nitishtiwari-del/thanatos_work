/**
 * JDK exception classes.
 *
 * The library surfaces failures exactly as the Java library does: an error whose
 * `name` is the simple name of the Java class and whose `message` is the Java
 * `getMessage()` text. `javaClassName` holds the fully qualified Java name; it is
 * used to build the `Throwable.toString()` text that `DotenvException(Throwable)`
 * uses as its message.
 */

const simpleNameOf = (className) => className.slice(className.lastIndexOf(".") + 1);

/** Base class of every error modelled after a Java throwable. */
export class JavaError extends Error {
  static javaClassName = "java.lang.Throwable";

  #javaMessage;
  #suppressed = [];

  constructor(message = null) {
    super(message === null ? "" : message);
    this.#javaMessage = message;
    this.name = simpleNameOf(new.target.javaClassName);
  }

  /** The Java class name of this throwable, e.g. `java.io.IOException`. */
  get javaClassName() {
    return this.constructor.javaClassName;
  }

  /** The Java `getMessage()` value: a string, or null when Java has no message. */
  getMessage() {
    return this.#javaMessage;
  }

  addSuppressed(error) {
    this.#suppressed.push(error);
  }

  /** The errors suppressed by this one, as Java's `getSuppressed()` returns them. */
  getSuppressed() {
    return this.#suppressed.slice();
  }
}

/** The text Java's `Throwable.toString()` produces for the given error. */
export function javaToString(error) {
  if (error instanceof JavaError) {
    const message = error.getMessage();
    return message === null ? error.javaClassName : `${error.javaClassName}: ${message}`;
  }
  return error.message ? `${error.name}: ${error.message}` : String(error.name);
}

export class IllegalArgumentException extends JavaError {
  static javaClassName = "java.lang.IllegalArgumentException";
}

export class UnsupportedOperationException extends JavaError {
  static javaClassName = "java.lang.UnsupportedOperationException";
}

export class NumberFormatException extends IllegalArgumentException {
  static javaClassName = "java.lang.NumberFormatException";

  /** Mirrors `NumberFormatException.forCharSequence`. */
  static forCharSequence(s, beginIndex, endIndex, errorIndex) {
    return new NumberFormatException(
      `Error at index ${errorIndex - beginIndex} in: "${s.slice(beginIndex, endIndex)}"`,
    );
  }
}

export class StringIndexOutOfBoundsException extends JavaError {
  static javaClassName = "java.lang.StringIndexOutOfBoundsException";
}

export class IOException extends JavaError {
  static javaClassName = "java.io.IOException";
}

export class CharacterCodingException extends IOException {
  static javaClassName = "java.nio.charset.CharacterCodingException";
}

export class MalformedInputException extends CharacterCodingException {
  static javaClassName = "java.nio.charset.MalformedInputException";

  constructor(inputLength) {
    super(`Input length = ${inputLength}`);
    this.inputLength = inputLength;
  }
}

function fileSystemMessage(file, other, reason) {
  if (other === null && reason === null) {
    return file;
  }
  let message = file === null ? "" : file;
  if (other !== null) {
    message += ` -> ${other}`;
  }
  if (reason !== null) {
    message += `: ${reason}`;
  }
  return message;
}

export class FileSystemException extends IOException {
  static javaClassName = "java.nio.file.FileSystemException";

  constructor(file, other = null, reason = null) {
    super(fileSystemMessage(file, other, reason));
    this.file = file;
    this.other = other;
    this.reason = reason;
  }
}

export class NoSuchFileException extends FileSystemException {
  static javaClassName = "java.nio.file.NoSuchFileException";
}

export class AccessDeniedException extends FileSystemException {
  static javaClassName = "java.nio.file.AccessDeniedException";
}

export class FileSystemNotFoundException extends JavaError {
  static javaClassName = "java.nio.file.FileSystemNotFoundException";
}

export class InvalidPathException extends IllegalArgumentException {
  static javaClassName = "java.nio.file.InvalidPathException";

  constructor(input, reason, index = -1) {
    super(`${reason}${index > -1 ? ` at index ${index}` : ""}: ${input}`);
    this.input = input;
    this.reason = reason;
    this.index = index;
  }
}

export class URISyntaxException extends JavaError {
  static javaClassName = "java.net.URISyntaxException";

  constructor(input, reason, index = -1) {
    super(`${reason}${index > -1 ? ` at index ${index}` : ""}: ${input}`);
    this.input = input;
    this.reason = reason;
    this.index = index;
  }
}

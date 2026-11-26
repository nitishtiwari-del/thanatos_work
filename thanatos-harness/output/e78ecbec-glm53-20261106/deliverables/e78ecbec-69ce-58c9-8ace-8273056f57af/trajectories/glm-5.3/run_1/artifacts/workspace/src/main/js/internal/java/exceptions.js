/*
  Licensed to the Apache Software Foundation (ASF) under one or more
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The errors of the Java class library that the port relies on, each carrying the binary name of
 * the Java class it corresponds to. A message of {@code null} is reported for exceptions the
 * runtime raises without one, as {@code NullPointerException} is.
 */

/**
 * An error raised in Java: {@code className} is the binary name of the Java class, {@code message}
 * its message (possibly {@code null}).
 */
export class JavaError extends Error {
  #className;
  #message;
  #cause;

  /**
   * Constructs an error for a Java exception.
   *
   * @param {string} className binary name of the Java class, e.g. {@code java.lang.IllegalArgumentException}
   * @param {string|null} message the exception message as Java reports it
   * @param {JavaError|null} cause the exception this one wraps, if any
   */
  constructor(className, message, cause = null) {
    super(message ?? className);
    // the message the runtime reports may be null, which the own property of an Error hides
    delete this.message;
    this.#className = new.target.javaClassName ?? className;
    this.#message = message;
    this.#cause = cause;
  }

  /** The binary name of the Java class of this error. */
  get className() {
    return this.#className;
  }

  /** The message Java reports for this error, which may be {@code null}. */
  get message() {
    return this.#message;
  }

  /** The error this one wraps, as {@code Throwable.getCause()} gives it. */
  get cause() {
    return this.#cause;
  }

  /** The string {@code Throwable.toString()} gives, the class name followed by the message. */
  toJavaString() {
    const message = this.#message;
    return message == null ? this.#className : `${this.#className}: ${message}`;
  }
}

/**
 * Reports a thrown Java error with its {@code className} if it is one, and its constructor name
 * otherwise.
 *
 * @param {*} error the thrown value
 * @returns {{name: string, message: string}} the error a response reports
 */
export function errorView(error) {
  if (error instanceof JavaError) {
    return { name: error.className, message: error.message };
  }
  return { name: error?.constructor?.name ?? 'java.lang.Throwable', message: error?.message ?? String(error) };
}

/**
 * A runtime exception, which Java raises for a state it rejects. The class name is fixed by the subclass, so the first
 * argument of the constructor is the message.
 */
export class RuntimeException extends JavaError {
  static javaClassName = 'java.lang.RuntimeException';

  /**
   * Constructs the error of the class that raises it.
   *
   * @param {string|null} message the message Java reports
   * @param {JavaError|null} [cause] the error this one wraps, if any
   */
  constructor(message, cause = null) {
    super('java.lang.RuntimeException', message, cause);
  }
}
export class IllegalArgumentException extends RuntimeException {
  static javaClassName = 'java.lang.IllegalArgumentException';

  /**
   * Constructs the error Java throws for an argument it rejects.
   *
   * @param {string|null} message the message Java reports
   */
  constructor(message) {
    super(message);
  }
}
export class IllegalStateException extends RuntimeException {
  static javaClassName = 'java.lang.IllegalStateException';

  /**
   * Constructs the error Java throws for a state it rejects.
   *
   * @param {string|null} message the message Java reports
   */
  constructor(message) {
    super(message);
  }
}
export class UnsupportedOperationException extends RuntimeException {
  static javaClassName = 'java.lang.UnsupportedOperationException';

  /**
   * Constructs the error Java throws for an operation it does not implement.
   *
   * @param {string|null} message the message Java reports
   */
  constructor(message) {
    super(message);
  }
}
export class NumberFormatException extends IllegalArgumentException {
  static javaClassName = 'java.lang.NumberFormatException';

  /**
   * Constructs the error Java throws for a string that is not a number, with its message.
   *
   * @param {string|null} message the message Java reports
   */
  constructor(message) {
    super(message);
  }

  /**
   * Constructs the error Java throws for a string that is not a number of the given radix, which names the string.
   *
   * @param {string} input the string that cannot be parsed
   * @param {number} radix the radix, 10 for the message without a radix
   * @returns {NumberFormatException} the error
   */
  static forInputString(input, radix = 10) {
    return radix === 10 ? new NumberFormatException(`For input string: "${input}"`)
      : new NumberFormatException(`For input string: "${input}" under radix ${radix}`);
  }

  /** The error Java throws for a null string passed to a parser. */
  static forNullString() {
    return new NumberFormatException('Cannot parse null string');
  }
}
export class ArithmeticException extends RuntimeException {
  static javaClassName = 'java.lang.ArithmeticException';

  /**
   * Constructs the error Java throws for an arithmetic it cannot carry out.
   *
   * @param {string|null} message the message Java reports
   */
  constructor(message) {
    super(message);
  }
}
export class IndexOutOfBoundsException extends RuntimeException {
  static javaClassName = 'java.lang.IndexOutOfBoundsException';

  /**
   * Constructs the error Java 25 throws for an index that is out of bounds, which names the index and the length.
   *
   * @param {number} index the index
   * @param {number} length the length
   */
  constructor(index, length) {
    super(`Index ${index} out of bounds for length ${length}`);
  }

  /**
   * Constructs the error Java 25 throws for a range that is out of bounds, which names the range and the length.
   *
   * @param {number} start the start of the range
   * @param {number} end the end of the range
   * @param {number} length the length
   * @returns {IndexOutOfBoundsException} the error
   */
  static ofRange(start, end, length) {
    return new RangeOutOfBounds(start, end, length);
  }
}

/**
 * The error Java 25 throws for a range of a text that is out of bounds, which names the range and the length, as the
 * error the runtime's appendable raises.
 */
class RangeOutOfBounds extends RuntimeException {
  static javaClassName = 'java.lang.IndexOutOfBoundsException';

  /**
   * Constructs the error Java throws for a range that is out of bounds.
   *
   * @param {number} start the start of the range
   * @param {number} end the end of the range
   * @param {number} length the length
   */
  constructor(start, end, length) {
    super(`Range [${start}, ${end}) out of bounds for length ${length}`);
  }
}

/**
 * The error Java throws for an index of a string that is out of range, with the message of Java 25.
 */
export class StringIndexOutOfBoundsException extends RuntimeException {
  static javaClassName = 'java.lang.StringIndexOutOfBoundsException';

  /**
   * Constructs the error Java throws for a bad string index, which names the index and the length.
   *
   * @param {number} index the index that is out of range
   * @param {number} length the length of the string
   */
  constructor(index, length) {
    super(`Index ${index} out of bounds for length ${length}`);
  }
}
export class NegativeArraySizeException extends RuntimeException {
  static javaClassName = 'java.lang.NegativeArraySizeException';

  /**
   * Constructs the error Java throws for an array of a negative size, whose message is the size.
   *
   * @param {number} size the negative size
   */
  constructor(size) {
    super(String(size));
  }
}
export class NullPointerException extends RuntimeException {
  static javaClassName = 'java.lang.NullPointerException';

  /**
   * Constructs the error the JVM raises for a {@code null} reference, which has no message, and the error
   * {@code Objects.requireNonNull} raises, which names the value.
   *
   * @param {string|null} message the message Java reports
   */
  constructor(message = null) {
    super(message);
  }
}
export class ClassCastException extends RuntimeException {
  static javaClassName = 'java.lang.ClassCastException';

  /**
   * Constructs the error Java 25 throws for a failed cast, which names both classes.
   *
   * @param {string} from the binary name of the class of the value
   * @param {string} to the binary name of the class to cast to
   */
  constructor(from, to) {
    super(`Cannot cast ${from} to ${to}`);
  }
}
export class MalformedURLException extends JavaError {
  static javaClassName = 'java.net.MalformedURLException';

  constructor(message) {
    super('java.net.MalformedURLException', message);
  }
}
export class InvalidPathException extends RuntimeException {
  static javaClassName = 'java.nio.file.InvalidPathException';

  /**
   * Constructs the error Java throws for a path it cannot encode.
   *
   * @param {string} input the offending input
   * @param {string} reason the reason Java reports
   */
  constructor(input, reason) {
    super(reason == null || reason === '' ? input : `${reason}: ${input}`);
  }
}
export class TextParseException extends JavaError {
  static javaClassName = 'java.text.ParseException';

  /**
   * Constructs the error {@code java.text.ParseException} raises.
   *
   * @param {string} message the detail message
   */
  constructor(message) {
    super('java.text.ParseException', message);
  }
}
export class FileNotFoundException extends JavaError {
  static javaClassName = 'java.io.FileNotFoundException';

  /**
   * Constructs the error the runtime raises for a file it cannot open.
   *
   * @param {string} message the message the runtime reports
   */
  constructor(message) {
    super('java.io.FileNotFoundException', message);
  }
}

export class ReflectiveOperationException extends JavaError {
  static javaClassName = 'java.lang.ReflectiveOperationException';

  /**
   * Constructs the error Java throws for an operation on a class it cannot carry out.
   *
   * @param {string|null} message the message Java reports
   */
  constructor(message) {
    super('java.lang.ReflectiveOperationException', message);
  }
}
export class ClassNotFoundException extends ReflectiveOperationException {
  static javaClassName = 'java.lang.ClassNotFoundException';

  /**
   * Constructs the error Java throws for a class it cannot find, whose message is the name of the class.
   *
   * @param {string} className the name of the class
   */
  constructor(className) {
    super(className);
  }
}

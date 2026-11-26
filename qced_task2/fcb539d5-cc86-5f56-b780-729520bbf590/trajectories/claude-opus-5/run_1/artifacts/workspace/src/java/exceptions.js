/**
 * Emulation of the Java exception types whose textual form jHiccup and
 * HdrHistogram print, with Java's class hierarchy so that the ports can catch
 * the same families of exceptions. `toString()` reproduces
 * `java.lang.Throwable.toString()`.
 */

class JavaThrowable extends Error {
  static javaClassName = 'java.lang.Throwable';

  constructor(message) {
    super(message === undefined || message === null ? new.target.javaClassName : String(message));
    this.javaMessage = message === undefined ? null : message;
  }

  get javaClassName() {
    return this.constructor.javaClassName;
  }

  toString() {
    return this.javaMessage === null
      ? this.javaClassName
      : `${this.javaClassName}: ${this.javaMessage}`;
  }
}

/** Declares a Java exception class with the given name and super class. */
function define(javaClassName, SuperClass = JavaThrowable) {
  const exceptionClass = class extends SuperClass {};
  Object.defineProperty(exceptionClass, 'javaClassName', { value: javaClassName });
  Object.defineProperty(exceptionClass, 'name', { value: javaClassName });
  return exceptionClass;
}

const JavaException = define('java.lang.Exception');
const RuntimeException = define('java.lang.RuntimeException');

const IllegalArgumentException = define('java.lang.IllegalArgumentException', RuntimeException);
const NumberFormatException = define('java.lang.NumberFormatException', IllegalArgumentException);
const IllegalStateException = define('java.lang.IllegalStateException', RuntimeException);
const IndexOutOfBoundsException = define('java.lang.IndexOutOfBoundsException', RuntimeException);
const ArrayIndexOutOfBoundsException = define(
  'java.lang.ArrayIndexOutOfBoundsException',
  IndexOutOfBoundsException,
);
const NegativeArraySizeException = define('java.lang.NegativeArraySizeException', RuntimeException);
const NullPointerException = define('java.lang.NullPointerException', RuntimeException);
const UnsupportedOperationException = define(
  'java.lang.UnsupportedOperationException',
  RuntimeException,
);
const NoSuchElementException = define('java.util.NoSuchElementException', RuntimeException);
const InputMismatchException = define('java.util.InputMismatchException', NoSuchElementException);
const ConcurrentModificationException = define(
  'java.util.ConcurrentModificationException',
  RuntimeException,
);

const DataFormatException = define('java.util.zip.DataFormatException');
const FileNotFoundException = define('java.io.FileNotFoundException');

function isRuntimeException(e) {
  return e instanceof RuntimeException;
}

/** Renders a value the way Java renders a throwable inside string concatenation. */
function throwableToString(e) {
  if (e instanceof JavaThrowable) {
    return e.toString();
  }
  return `java.lang.RuntimeException: ${e && e.message ? e.message : String(e)}`;
}

export {
  JavaThrowable,
  JavaException,
  RuntimeException,
  IllegalArgumentException,
  IllegalStateException,
  NumberFormatException,
  IndexOutOfBoundsException,
  ArrayIndexOutOfBoundsException,
  NegativeArraySizeException,
  NullPointerException,
  UnsupportedOperationException,
  NoSuchElementException,
  InputMismatchException,
  ConcurrentModificationException,
  DataFormatException,
  FileNotFoundException,
  isRuntimeException,
  throwableToString,
};

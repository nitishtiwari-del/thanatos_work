'use strict';

// Minimal model of the subset of the Java exception hierarchy that the original
// jHiccup and HdrHistogram code depends on. Exception identity matters because
// the original catches specific types (RuntimeException, NoSuchElementException,
// DataFormatException, ...) and prints exceptions with Throwable.toString().

const SUPERCLASS = {
  'java.lang.Error': 'java.lang.Throwable',
  'java.lang.Exception': 'java.lang.Throwable',
  'java.io.IOException': 'java.lang.Exception',
  'java.io.FileNotFoundException': 'java.io.IOException',
  'java.util.zip.DataFormatException': 'java.lang.Exception',
  'java.lang.InterruptedException': 'java.lang.Exception',
  'java.net.UnknownHostException': 'java.io.IOException',
  'java.lang.RuntimeException': 'java.lang.Exception',
  'java.lang.IllegalArgumentException': 'java.lang.RuntimeException',
  'java.lang.NumberFormatException': 'java.lang.IllegalArgumentException',
  'java.lang.IllegalStateException': 'java.lang.RuntimeException',
  'java.lang.IndexOutOfBoundsException': 'java.lang.RuntimeException',
  'java.lang.ArrayIndexOutOfBoundsException': 'java.lang.IndexOutOfBoundsException',
  'java.lang.NullPointerException': 'java.lang.RuntimeException',
  'java.lang.UnsupportedOperationException': 'java.lang.RuntimeException',
  'java.nio.BufferUnderflowException': 'java.lang.RuntimeException',
  'java.nio.BufferOverflowException': 'java.lang.RuntimeException',
  'java.lang.NegativeArraySizeException': 'java.lang.RuntimeException',
  'java.util.NoSuchElementException': 'java.lang.RuntimeException',
  'java.util.InputMismatchException': 'java.util.NoSuchElementException',
  'java.util.ConcurrentModificationException': 'java.lang.RuntimeException',
};

class JavaThrowable extends Error {
  constructor(javaClassName, javaMessage) {
    super(javaMessage === undefined || javaMessage === null
      ? javaClassName
      : `${javaClassName}: ${javaMessage}`);
    this.javaClassName = javaClassName;
    this.javaMessage = javaMessage === undefined ? null : javaMessage;
  }

  // Throwable.toString()
  toString() {
    return this.javaMessage === null
      ? this.javaClassName
      : `${this.javaClassName}: ${this.javaMessage}`;
  }

  isInstanceOf(javaClassName) {
    let name = this.javaClassName;
    while (name) {
      if (name === javaClassName) {
        return true;
      }
      name = SUPERCLASS[name];
    }
    return false;
  }
}

function throwable(javaClassName) {
  return (message) => new JavaThrowable(javaClassName, message);
}

function isJavaThrowable(error, javaClassName) {
  return error instanceof JavaThrowable && error.isInstanceOf(javaClassName);
}

module.exports = {
  JavaThrowable,
  isJavaThrowable,
  exception: throwable('java.lang.Exception'),
  runtimeException: throwable('java.lang.RuntimeException'),
  illegalArgumentException: throwable('java.lang.IllegalArgumentException'),
  illegalStateException: throwable('java.lang.IllegalStateException'),
  numberFormatException: throwable('java.lang.NumberFormatException'),
  arrayIndexOutOfBoundsException: throwable('java.lang.ArrayIndexOutOfBoundsException'),
  indexOutOfBoundsException: throwable('java.lang.IndexOutOfBoundsException'),
  nullPointerException: throwable('java.lang.NullPointerException'),
  noSuchElementException: throwable('java.util.NoSuchElementException'),
  inputMismatchException: throwable('java.util.InputMismatchException'),
  dataFormatException: throwable('java.util.zip.DataFormatException'),
  ioException: throwable('java.io.IOException'),
  fileNotFoundException: throwable('java.io.FileNotFoundException'),
  concurrentModificationException: throwable('java.util.ConcurrentModificationException'),
  bufferUnderflowException: throwable('java.nio.BufferUnderflowException'),
  bufferOverflowException: throwable('java.nio.BufferOverflowException'),
};

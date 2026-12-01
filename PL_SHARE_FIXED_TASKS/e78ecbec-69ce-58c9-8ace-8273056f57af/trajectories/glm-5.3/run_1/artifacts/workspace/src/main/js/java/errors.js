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
 * Java exceptions as JavaScript errors. Every error carries the binary name of
 * the Java class it stands for, and the message {@code getMessage()} would give.
 * The reference command runs with -XX:-ShowCodeDetailsInExceptionMessages, so
 * exceptions the JVM raises itself (NullPointerException, ClassCastException, ...)
 * carry a null message.
 */

/** Base class of the Java exception errors. */
export class JavaError extends Error {
    /**
     * @param {string} className binary name of the Java exception class
     * @param {?string} message the exception message or null
     */
    constructor(className, message) {
        super(message === null || message === undefined ? null : String(message));
        this.name = 'JavaError';
        this.className = className;
        this.javaMessage = message === undefined ? null : message;
    }
    get message() {
        return this.javaMessage === null || this.javaMessage === undefined ? null : String(this.javaMessage);
    }
    set message(v) { this.javaMessage = v; }
    /**
     * The message getMessage() gives: null when the exception carries none.
     * @returns {?string} the message
     */
    getMessage() {
        return this.javaMessage === null || this.javaMessage === undefined ? null : String(this.javaMessage);
    }
    toString() {
        return `${this.className}${this.javaMessage === null ? '' : `: ${this.javaMessage}`}`;
    }
}

/** Class name helper for subclasses. */
function javaError(className) {
    return class extends JavaError {
        constructor(message) {
            super(className, message);
            this.name = className;
        }
    };
}

/** java.lang.NullPointerException. */
export const NullPointerException = javaError('java.lang.NullPointerException');

/** java.lang.RuntimeException. */
export const RuntimeException = javaError('java.lang.RuntimeException');

/** java.lang.IllegalStateException. */
export const IllegalStateException = javaError('java.lang.IllegalStateException');
/** java.lang.IllegalArgumentException. */
export const IllegalArgumentException = javaError('java.lang.IllegalArgumentException');
/** java.lang.UnsupportedOperationException. */
export const UnsupportedOperationException = javaError('java.lang.UnsupportedOperationException');
/** java.lang.IndexOutOfBoundsException. */
export const IndexOutOfBoundsException = javaError('java.lang.IndexOutOfBoundsException');
/** java.lang.StringIndexOutOfBoundsException. */
export const StringIndexOutOfBoundsException = javaError('java.lang.StringIndexOutOfBoundsException');
/** java.lang.ArrayIndexOutOfBoundsException. */
export const ArrayIndexOutOfBoundsException = javaError('java.lang.ArrayIndexOutOfBoundsException');
/** java.lang.ClassCastException. */
export const ClassCastException = javaError('java.lang.ClassCastException');
/** java.lang.NegativeArraySizeException. */
export const NegativeArraySizeException = javaError('java.lang.NegativeArraySizeException');
/** java.lang.NumberFormatException. */
export const NumberFormatException = javaError('java.lang.NumberFormatException');
/** java.net.MalformedURLException. */
export const MalformedURLException = javaError('java.net.MalformedURLException');
/** java.lang.ClassNotFoundException. */
export const ClassNotFoundException = javaError('java.lang.ClassNotFoundException');
/** java.nio.file.InvalidPathException. */
export const InvalidPathException = javaError('java.nio.file.InvalidPathException');
/** java.io.IOException. */
export const IOException = javaError('java.io.IOException');
/** java.lang.CloneNotSupportedException. */
export const CloneNotSupportedException = javaError('java.lang.CloneNotSupportedException');

/**
 * java.io.UncheckedIOException: an IOException wrapped in a RuntimeException.
 * Its message is the cause's message.
 */
export class UncheckedIOException extends JavaError {
    /**
     * @param {JavaError} cause the IOException
     */
    constructor(cause) {
        super('java.io.UncheckedIOException', cause.getMessage());
        this.name = 'java.io.UncheckedIOException';
        this.cause = cause;
    }

    /**
     * Gets the wrapped IOException.
     * @returns {JavaError} the cause
     */
    getCause() {
        return this.cause;
    }
}

/**
 * An arbitrary exception carrying a fully qualified class name and message.
 * Used for exception types the port does not model as a class of its own,
 * for example java.text.ParseException or java.net.MalformedURLException.
 */
export class NamedError extends JavaError {
    constructor(className, message) {
        super(className, message);
        this.name = className;
    }
}

/** java.util.IllegalFormatException family. */
export const UnknownFormatConversionException = javaError('java.util.UnknownFormatConversionException');
export const MissingFormatArgumentException = javaError('java.util.MissingFormatArgumentException');
export const MissingFormatWidthException = javaError('java.util.MissingFormatWidthException');
export const DuplicateFormatFlagsException = javaError('java.util.DuplicateFormatFlagsException');
export const FormatFlagsConversionMismatchException = javaError('java.util.FormatFlagsConversionMismatchException');
export const IllegalFormatConversionException = javaError('java.util.IllegalFormatConversionException');
export const IllegalFormatFlagsException = javaError('java.util.IllegalFormatFlagsException');
export const IllegalFormatPrecisionException = javaError('java.util.IllegalFormatPrecisionException');
export const IllegalFormatCodePointException = javaError('java.util.IllegalFormatCodePointException');
export const UnknownFormatFlagsException = javaError('java.util.UnknownFormatFlagsException');
export const UnknownFormatException = javaError('java.util.UnknownFormatException');

/**
 * Throws the Java NullPointerException the JVM would raise for dereferencing null.
 * @param {string} [message] the message, or null for a JVM-raised NPE
 */
export function npe(message = null) {
    throw new NullPointerException(message);
}

/**
 * Checks the argument for null the way Objects.requireNonNull does.
 * @param {*} o the value to check
 * @param {string} [message] the message of the exception
 */
export function requireNonNull(o, message) {
    if (o === null || o === undefined) {
        throw new NullPointerException(message);
    }
    return o;
}

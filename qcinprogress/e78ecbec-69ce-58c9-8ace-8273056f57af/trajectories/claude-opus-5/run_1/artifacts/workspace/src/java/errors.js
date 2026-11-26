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
 * The exceptions of the Java runtime that the library lets through, as `Error` subclasses that carry the Java binary
 * class name and the Java message.
 *
 * <p>
 * A {@link JavaThrowable} mirrors {@code java.lang.Throwable}: {@link JavaThrowable#getMessage} is the detail message
 * ({@code null} when there is none) and {@link JavaThrowable#toString} is the class name followed by the message, the
 * form that {@code new Exception(Throwable)} copies into its own message.
 * </p>
 *
 * @module
 */

/**
 * The root of the ported Java exceptions.
 */
export class JavaThrowable extends Error {
    /**
     * Constructs a throwable.
     *
     * @param {string} javaClass the binary name of the Java class.
     * @param {?string} [message] the detail message, or null.
     * @param {?JavaThrowable} [cause] the cause, or null.
     */
    constructor(javaClass, message = null, cause = null) {
        super(message === null ? undefined : message);
        /** The binary name of the Java class, as {@code getClass().getName()} gives it. */
        this.javaClass = javaClass;
        /** The Java detail message, or null when there is none. */
        this.javaMessage = message;
        /** The Java cause, or null when there is none. */
        this.javaCause = cause;
        this.name = javaClass;
    }

    /**
     * Gets the Java detail message.
     *
     * @return {?string} the detail message, or null.
     */
    getMessage() {
        return this.javaMessage;
    }

    /**
     * Gets the Java cause.
     *
     * @return {?JavaThrowable} the cause, or null.
     */
    getCause() {
        return this.javaCause;
    }

    /**
     * Formats this throwable as {@code Throwable.toString()} does.
     *
     * @return {string} the class name, followed by ": " and the message when there is one.
     */
    toString() {
        return this.javaMessage === null ? this.javaClass : `${this.javaClass}: ${this.javaMessage}`;
    }
}

/**
 * The exceptions that carry their class name down the chain of their superclasses, so that a subclass may name
 * itself.
 */
class DeclaredThrowable extends JavaThrowable {
    /**
     * Constructs an exception.
     *
     * @param {?string|JavaThrowable} message the detail message, or a cause whose {@code toString()} becomes the
     *        message.
     * @param {?JavaThrowable} cause the cause.
     * @param {string} javaClass the binary name of the Java class of the exception.
     */
    constructor(message, cause, javaClass) {
        if (message instanceof JavaThrowable) {
            super(javaClass, message.toString(), message);
        } else {
            super(javaClass, message, cause);
        }
    }
}

/**
 * Declares an exception class with a fixed Java binary name.
 *
 * @param {string} javaClass the binary name of the Java class.
 * @param {typeof DeclaredThrowable} [parent] the Java superclass.
 * @return {typeof DeclaredThrowable} the new class.
 */
function declare(javaClass, parent = DeclaredThrowable) {
    const cls = class extends parent {
        /**
         * Constructs an exception.
         *
         * @param {?string|JavaThrowable} [message] the detail message, or a cause whose {@code toString()} becomes
         *        the message.
         * @param {?JavaThrowable} [cause] the cause.
         * @param {string} [className] the binary name of the Java class of the exception, which a subclass gives.
         */
        constructor(message = null, cause = null, className = javaClass) {
            super(message, cause, className);
        }
    };
    Object.defineProperty(cls, 'name', { value: javaClass });
    Object.defineProperty(cls, 'javaClass', { value: javaClass });
    return cls;
}

export const RuntimeException = declare('java.lang.RuntimeException');
export const IllegalArgumentException = declare('java.lang.IllegalArgumentException', RuntimeException);
export const NumberFormatException = declare('java.lang.NumberFormatException', IllegalArgumentException);
export const IllegalStateException = declare('java.lang.IllegalStateException', RuntimeException);
export const NullPointerException = declare('java.lang.NullPointerException', RuntimeException);
export const UnsupportedOperationException = declare('java.lang.UnsupportedOperationException', RuntimeException);
export const IndexOutOfBoundsException = declare('java.lang.IndexOutOfBoundsException', RuntimeException);
export const StringIndexOutOfBoundsException = declare('java.lang.StringIndexOutOfBoundsException', IndexOutOfBoundsException);
export const ArrayIndexOutOfBoundsException = declare('java.lang.ArrayIndexOutOfBoundsException', IndexOutOfBoundsException);
export const NegativeArraySizeException = declare('java.lang.NegativeArraySizeException', RuntimeException);
export const ClassCastException = declare('java.lang.ClassCastException', RuntimeException);
export const ArithmeticException = declare('java.lang.ArithmeticException', RuntimeException);
export const NoSuchElementException = declare('java.util.NoSuchElementException', RuntimeException);
export const IOException = declare('java.io.IOException');
export const UncheckedIOException = declare('java.io.UncheckedIOException', RuntimeException);
export const MalformedURLException = declare('java.net.MalformedURLException', IOException);
export const InvalidPathException = declare('java.nio.file.InvalidPathException', IllegalArgumentException);
export const ClassNotFoundException = declare('java.lang.ClassNotFoundException');

/**
 * {@code java.text.ParseException}, which carries the offset at which parsing failed.
 */
export class TextParseException extends JavaThrowable {
    /**
     * Constructs a parse exception.
     *
     * @param {string} message the detail message.
     * @param {number} errorOffset the offset at which the error was found.
     */
    constructor(message, errorOffset) {
        super('java.text.ParseException', message);
        this.errorOffset = errorOffset;
    }
}

export const IllegalFormatException = declare('java.util.IllegalFormatException', IllegalArgumentException);
export const UnknownFormatConversionException = declare('java.util.UnknownFormatConversionException', IllegalFormatException);
export const IllegalFormatConversionException = declare('java.util.IllegalFormatConversionException', IllegalFormatException);
export const IllegalFormatCodePointException = declare('java.util.IllegalFormatCodePointException', IllegalFormatException);
export const MissingFormatArgumentException = declare('java.util.MissingFormatArgumentException', IllegalFormatException);
export const MissingFormatWidthException = declare('java.util.MissingFormatWidthException', IllegalFormatException);
export const IllegalFormatFlagsException = declare('java.util.IllegalFormatFlagsException', IllegalFormatException);
export const IllegalFormatPrecisionException = declare('java.util.IllegalFormatPrecisionException', IllegalFormatException);
export const IllegalFormatWidthException = declare('java.util.IllegalFormatWidthException', IllegalFormatException);
export const IllegalFormatArgumentIndexException = declare('java.util.IllegalFormatArgumentIndexException', IllegalFormatException);
export const FormatFlagsConversionMismatchException = declare('java.util.FormatFlagsConversionMismatchException', IllegalFormatException);
export const DuplicateFormatFlagsException = declare('java.util.DuplicateFormatFlagsException', IllegalFormatException);
export const UnknownFormatFlagsException = declare('java.util.UnknownFormatFlagsException', IllegalFormatException);

/**
 * Throws a {@code NullPointerException} with the message {@code Objects.requireNonNull} builds when the value is null.
 *
 * @template T
 * @param {T} value the value to test.
 * @param {string} message the message of the exception.
 * @return {T} the value.
 */
export function requireNonNull(value, message) {
    if (value === null || value === undefined) {
        throw new NullPointerException(message);
    }
    return value;
}

/**
 * Throws the {@code NullPointerException} the JVM raises for a dereference of null. Such exceptions carry no message
 * because the reference runs with -XX:-ShowCodeDetailsInExceptionMessages.
 *
 * @return {never} never returns.
 */
export function nullPointer() {
    throw new NullPointerException(null);
}

/**
 * Returns the Java exception an error of the JavaScript runtime stands for.
 *
 * <p>
 * The library leaves the values it is given unchecked in many places, so that a null reaches an operation that cannot
 * work with it. Java raises a {@code NullPointerException} without a message there, while JavaScript raises a
 * {@code TypeError} that names the operation; the two mean the same thing, so the first takes the place of the
 * second.
 * </p>
 *
 * @param {*} error the error that was raised.
 * @return {?JavaThrowable} the Java exception, or null when the error is none.
 */
export function asJavaThrowable(error) {
    if (error instanceof JavaThrowable) {
        return error;
    }
    if (error instanceof TypeError && /null|undefined/.test(error.message)) {
        return new NullPointerException(null);
    }
    if (error instanceof RangeError && /Invalid (?:string|array) length/.test(error.message)) {
        // A string or an array that JavaScript cannot hold is one the Java heap cannot hold either.
        return new JavaThrowable('java.lang.OutOfMemoryError', 'Requested array size exceeds VM limit');
    }
    return null;
}

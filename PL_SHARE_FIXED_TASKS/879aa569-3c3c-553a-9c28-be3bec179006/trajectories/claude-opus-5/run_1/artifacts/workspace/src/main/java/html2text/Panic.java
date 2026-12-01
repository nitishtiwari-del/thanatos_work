// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

/**
 * A failure at a point where the original implementation panics.
 *
 * <p>The original library aborts the rendering of a document at a handful of places where an
 * invariant does not hold (an unwrapped {@code None}, an index out of bounds, an unreachable
 * branch).  Those places throw this exception with the same message, so that callers can report
 * the failure in the same way.
 */
public class Panic extends RuntimeException {

    private static final long serialVersionUID = 1L;

    /**
     * Creates a panic with the given message.
     *
     * @param message the panic message
     */
    public Panic(String message) {
        super(message);
    }

    /**
     * Returns a panic for unwrapping a value which is not there.
     *
     * @return a new panic
     */
    public static Panic unwrapNone() {
        return new Panic("called `Option::unwrap()` on a `None` value");
    }

    /**
     * Returns a panic for unwrapping an error result.
     *
     * @param error the name of the error variant
     * @return a new panic
     */
    public static Panic unwrapError(String error) {
        return new Panic("called `Result::unwrap()` on an `Err` value: " + error);
    }

    /**
     * Returns a panic for an unreachable branch.
     *
     * @return a new panic
     */
    public static Panic unreachable() {
        return new Panic("internal error: entered unreachable code");
    }

    /**
     * Returns a panic for an index outside a collection.
     *
     * @param length the length of the collection
     * @param index the index used
     * @return a new panic
     */
    public static Panic indexOutOfBounds(long length, long index) {
        return new Panic("index out of bounds: the len is "
                + Long.toUnsignedString(length) + " but the index is " + Long.toUnsignedString(index));
    }
}

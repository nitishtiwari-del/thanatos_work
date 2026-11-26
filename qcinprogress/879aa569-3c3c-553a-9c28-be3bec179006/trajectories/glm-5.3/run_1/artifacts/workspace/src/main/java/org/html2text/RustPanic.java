// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

/**
 * A Rust panic raised by the library or the CLI program. The message is the
 * panic payload as Rust formats it, for example
 * {@code called `Result::unwrap()` on an `Err` value: TooNarrow}.
 */
public final class RustPanic extends RuntimeException {
    RustPanic(String message) {
        super(message, null, false, false);
    }

    /** Panic with the message a {@code panic!} would produce. */
    public static RustPanic of(String message) {
        return new RustPanic(message);
    }

    /** The panic from a failing {@code expect()} on an error value. */
    public static RustPanic expect(String what, Html2TextError error) {
        return new RustPanic(what + ": " + error.kind.errorName());
    }

    /** The panic from a failing {@code unwrap()} on an {@code Err} value. */
    public static RustPanic unwrap(Html2TextError error) {
        return new RustPanic("called `Result::unwrap()` on an `Err` value: "
                + error.kind.errorName());
    }

    /** The panic from an unimplemented code path ({@code unimplemented!()}). */
    public static RustPanic unimplemented(String what) {
        return new RustPanic("not implemented: " + what);
    }

    /** The panic from an assertion ({@code assert}!). */
    public static RustPanic assertFailed(String message) {
        return new RustPanic(message);
    }

    /** The panic from {@code unreachable!()}. */
    public static RustPanic unreachable() {
        return new RustPanic("internal error: entered unreachable code");
    }
}

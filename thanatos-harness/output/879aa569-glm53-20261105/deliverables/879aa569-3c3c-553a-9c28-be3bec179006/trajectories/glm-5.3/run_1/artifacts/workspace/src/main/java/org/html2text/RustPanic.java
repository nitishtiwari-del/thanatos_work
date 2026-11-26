package org.html2text;

/**
 * A panic in the library or the command program, with the message Rust's
 * panic handler would give.
 */
public class RustPanic extends RuntimeException {
    /** A panic with the given message. */
    public RustPanic(String message) {
        super(message);
    }
}

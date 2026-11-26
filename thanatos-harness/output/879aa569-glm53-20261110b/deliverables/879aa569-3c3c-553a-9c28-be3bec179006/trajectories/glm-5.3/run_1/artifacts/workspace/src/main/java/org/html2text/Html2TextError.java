// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

/**
 * The library's error type, mirroring html2text's {@code Error}. The name is
 * used by the command to identify the failure in its response, and the message
 * is the enum's {@code Display} text.
 */
public final class Html2TextError extends Exception {
    /** The error variants. */
    public enum Kind {
        /** The output width was too narrow to render to. */
        TOO_NARROW("TooNarrow", "Output width not wide enough."),
        /** CSS parse error. */
        CSS_PARSE_ERROR("CssParseError", "Invalid CSS"),
        /** A general error was encountered. */
        FAIL("Fail", "Unknown failure"),
        /** An I/O error. */
        IO_ERROR("IoError", "I/O error");

        private final String name;
        private final String message;

        Kind(String name, String message) {
            this.name = name;
            this.message = message;
        }

        /** The name used by the command for this error. */
        public String errorName() {
            return name;
        }

        /** The Display text of the error. */
        public String message() {
            return message;
        }
    }

    /** Which error this is. */
    public final Kind kind;

    private Html2TextError(Kind kind) {
        super(kind.message());
        this.kind = kind;
    }

    /** The library's {@code Error::TooNarrow}. */
    public static Html2TextError tooNarrow() {
        return new Html2TextError(Kind.TOO_NARROW);
    }

    /** The library's {@code Error::CssParseError}. */
    public static Html2TextError cssParseError() {
        return new Html2TextError(Kind.CSS_PARSE_ERROR);
    }

    /** The library's {@code Error::Fail}. */
    public static Html2TextError fail() {
        return new Html2TextError(Kind.FAIL);
    }

    /** The library's {@code Error::IoError}. */
    public static Html2TextError ioError() {
        return new Html2TextError(Kind.IO_ERROR);
    }

    @Override
    public String toString() {
        return kind.message();
    }
}

// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

/** Errors from reading or rendering HTML. */
public class Html2TextException extends Exception {

    private static final long serialVersionUID = 1L;

    /** The kinds of error the library reports. */
    public enum Kind {
        /** The output width was too narrow to render to. */
        TOO_NARROW("TooNarrow", "Output width not wide enough."),
        /** CSS parse error. */
        CSS_PARSE_ERROR("CssParseError", "Invalid CSS"),
        /** A general error was encountered. */
        FAIL("Fail", "Unknown failure");

        private final String name;
        private final String message;

        Kind(String name, String message) {
            this.name = name;
            this.message = message;
        }

        /**
         * Returns the name of this error kind, as the original error variant is called.
         *
         * @return the variant name
         */
        public String variantName() {
            return name;
        }

        /**
         * Returns the message shown for this error kind.
         *
         * @return the error message
         */
        public String message() {
            return message;
        }
    }

    private final Kind kind;

    /**
     * Creates an exception of the given kind.
     *
     * @param kind which error occurred
     */
    public Html2TextException(Kind kind) {
        super(kind.message());
        this.kind = kind;
    }

    /**
     * Returns which error occurred.
     *
     * @return the error kind
     */
    public Kind kind() {
        return kind;
    }

    /**
     * Returns an exception for an output width which is too narrow.
     *
     * @return a new exception
     */
    public static Html2TextException tooNarrow() {
        return new Html2TextException(Kind.TOO_NARROW);
    }

    /**
     * Returns an exception for CSS which could not be parsed.
     *
     * @return a new exception
     */
    public static Html2TextException cssParseError() {
        return new Html2TextException(Kind.CSS_PARSE_ERROR);
    }

    /**
     * Returns an exception for a general failure.
     *
     * @return a new exception
     */
    public static Html2TextException fail() {
        return new Html2TextException(Kind.FAIL);
    }
}

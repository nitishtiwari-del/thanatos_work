package org.html2text;

/**
 * An error from reading or rendering HTML.
 */
public final class HtmlError extends Exception {
    /** Why the rendering failed. */
    public enum Kind {
        /** The output width was too narrow to render to. */
        TOO_NARROW("Output width not wide enough."),
        /** CSS parse error. */
        CSS_PARSE_ERROR("Invalid CSS"),
        /** An general error was encountered. */
        FAIL("Unknown failure");

        private final String message;

        Kind(String message) {
            this.message = message;
        }

        /** The message the library's error gives. */
        public String message() {
            return message;
        }

        /** The name the command reports the error as. */
        public String errorName() {
            return switch (this) {
                case TOO_NARROW -> "TooNarrow";
                case CSS_PARSE_ERROR -> "CssParseError";
                case FAIL -> "Fail";
            };
        }
    }

    private final Kind kind;

    private HtmlError(Kind kind) {
        super(kind.message());
        this.kind = kind;
    }

    /** A new error of the given kind. */
    public static HtmlError of(Kind kind) {
        return new HtmlError(kind);
    }

    /** The kind of this error. */
    public Kind kind() {
        return kind;
    }

    /** The message the library's error {@code Display} gives. */
    @Override
    public String getMessage() {
        return kind.message();
    }

    /** The message a Rust {@code unwrap} panic would give for this error. */
    public String unwrapPanicMessage() {
        return "called `Result::unwrap()` on an `Err` value: " + kind.errorName();
    }

    /** The message a Rust {@code expect} panic would give for this error. */
    public String expectPanicMessage(String expectation) {
        return expectation + ": " + kind.errorName();
    }
}

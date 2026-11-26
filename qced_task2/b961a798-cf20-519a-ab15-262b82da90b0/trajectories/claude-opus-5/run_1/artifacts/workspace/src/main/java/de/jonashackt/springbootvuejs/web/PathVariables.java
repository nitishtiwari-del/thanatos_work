package de.jonashackt.springbootvuejs.web;

/** Converts path variables to the types the endpoints work with. */
public final class PathVariables {

    private PathVariables() {
    }

    /**
     * Converts a path variable to a {@code long} the way the API has always converted it:
     * whitespace is removed, a {@code 0x} or {@code #} prefix means hexadecimal, everything
     * else is read as a decimal number.
     *
     * @throws PathVariableException if the variable is no number
     */
    public static long asLong(String value) {
        StringBuilder withoutWhitespace = new StringBuilder(value.length());
        for (int i = 0; i < value.length(); i++) {
            if (!Character.isWhitespace(value.charAt(i))) {
                withoutWhitespace.append(value.charAt(i));
            }
        }
        String number = withoutWhitespace.toString();
        int signum = number.startsWith("-") ? 1 : 0;
        try {
            return number.startsWith("0x", signum) || number.startsWith("0X", signum)
                    || number.startsWith("#", signum)
                            ? Long.decode(number)
                            : Long.valueOf(number);
        } catch (NumberFormatException noNumber) {
            throw new PathVariableException("Path variable \"" + value + "\" is no number", noNumber);
        }
    }

    /** Signals a path variable that cannot be converted - the request is answered with HTTP 400. */
    public static class PathVariableException extends RuntimeException {
        PathVariableException(String message, Throwable cause) {
            super(message, cause);
        }
    }
}

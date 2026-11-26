package uk.gov.pay.ledger.web;

import java.text.ParseException;
import java.util.LinkedHashMap;
import java.util.Locale;
import java.util.Map;

/**
 * Reads a single HTTP header value the way the original service's JAX-RS runtime does (Jersey's
 * HttpHeaderReader): events are tokens, quoted strings, comments and single-character
 * separators; white space terminates a token and, when read as an event itself, is an error.
 */
class HeaderReader implements ParameterReader {

    private static final char[] WHITE_SPACE = {' ', '\t', '\r', '\n'};
    private static final String SEPARATORS = "()<>@,;:\\\"/[]?={}";

    private final String header;
    private final int length;
    private int index;
    private String value;

    HeaderReader(String header) {
        this.header = header == null ? "" : header;
        this.length = this.header.length();
    }

    /**
     * Skips white space and reports whether any characters remain.
     */
    public boolean hasNext() {
        return skipWhiteSpace();
    }

    /**
     * Whether the next character is the given separator, optionally skipping white space first
     * (without consuming anything).
     */
    public boolean hasNextSeparator(char separator, boolean skipWhiteSpace) {
        if (skipWhiteSpace) {
            skipWhiteSpace();
        }
        return index < length && header.charAt(index) == separator;
    }

    /**
     * Reads the next token, without skipping white space first: white space is an error.
     */
    public String nextToken() throws ParseException {
        Event event = next(false);
        if (event != Event.TOKEN) {
            throw new ParseException("Next event is not a Token", index);
        }
        return value;
    }

    /**
     * Reads and consumes the given separator, without skipping white space first.
     */
    public void nextSeparator(char separator) throws ParseException {
        Event event = next(false);
        if (event != Event.SEPARATOR) {
            throw new ParseException("Next event is not a Separator", index);
        }
        if (value.length() != 1 || value.charAt(0) != separator) {
            throw new ParseException("Next event is not a " + separator + " Separator", index);
        }
    }

    /**
     * Reads a token or a quoted string, without skipping white space first.
     */
    public String nextTokenOrQuotedString() throws ParseException {
        Event event = next(false);
        if (event == Event.TOKEN || event == Event.QUOTED_STRING) {
            return value;
        }
        throw new ParseException("Next event is not a Token or Quoted String", index);
    }

    /**
     * Reads and consumes the next event, whatever it is.
     */
    void nextEvent(boolean skipWhiteSpace) throws ParseException {
        next(skipWhiteSpace);
    }

    /**
     * Reads and consumes the next event, skipping white space first, as a list of parameters
     * does between its separators.
     */
    @Override
    public void next() throws ParseException {
        next(true);
    }

    /**
     * Reads the parameters of a media type, as Jersey's readParameters reads them from any
     * reader: each parameter is a name, the "=" separator and a token or quoted string;
     * consecutive parameter separators are consumed until a name begins.
     */
    static Map<String, String> readParameters(ParameterReader reader) throws ParseException {
        Map<String, String> parameters = null;
        while (reader.hasNext()) {
            reader.nextSeparator(';');
            while (reader.hasNextSeparator(';', true)) {
                reader.next();
            }
            if (!reader.hasNext()) {
                break;
            }
            String name = reader.nextToken().toLowerCase(Locale.ROOT);
            reader.nextSeparator('=');
            String value = reader.nextTokenOrQuotedString();
            if (parameters == null) {
                parameters = new LinkedHashMap<>();
            }
            parameters.put(name, value);
        }
        return parameters;
    }

    private Event next(boolean skipWhiteSpace) throws ParseException {
        if (skipWhiteSpace) {
            skipWhiteSpace();
        }
        if (index >= length) {
            throw new ParseException("End of header", index);
        }
        return process(header.charAt(index));
    }

    private Event process(char character) throws ParseException {
        if (character > 127) {
            index++;
            value = String.valueOf(character);
            return Event.CONTROL;
        }
        if (isWhiteSpace(character)) {
            throw new ParseException("White space not allowed", index);
        }
        if (character == '"') {
            processQuotedString();
            return Event.QUOTED_STRING;
        }
        if (character == '(') {
            throw new ParseException("Comments not allowed", index);
        }
        if (SEPARATORS.indexOf(character) >= 0) {
            index++;
            value = String.valueOf(character);
            return Event.SEPARATOR;
        }
        int start = index;
        index++;
        while (index < length && isToken(header.charAt(index))) {
            index++;
        }
        value = header.substring(start, index);
        return Event.TOKEN;
    }

    private void processQuotedString() throws ParseException {
        index++;
        int start = index;
        while (index < length) {
            char character = header.charAt(index);
            if (character == '\\') {
                index += 2;
                continue;
            }
            if (character == '"') {
                value = header.substring(start, index);
                index++;
                return;
            }
            index++;
        }
        throw new ParseException("Quoted String not closed", index);
    }

    private boolean skipWhiteSpace() {
        while (index < length && isWhiteSpace(header.charAt(index))) {
            index++;
        }
        return index < length;
    }

    private static boolean isWhiteSpace(char character) {
        for (char white : WHITE_SPACE) {
            if (character == white) {
                return true;
            }
        }
        return false;
    }

    private static boolean isToken(char character) {
        return character <= 127 && !isWhiteSpace(character)
                && SEPARATORS.indexOf(character) < 0 && character > 32 && character != 127;
    }

    private enum Event {
        TOKEN,
        SEPARATOR,
        QUOTED_STRING,
        CONTROL
    }

    /**
     * One element of a comma separated list, as Jersey's HttpHeaderListAdapter reads it: the
     * element ends where the next comma of the enclosing list begins, and reading past its end
     * is an error. The element is reset between the elements of the list.
     */
    class Element implements ParameterReader {

        private boolean terminated;

        void reset() {
            terminated = false;
        }

        @Override
        public boolean hasNext() {
            if (terminated || !HeaderReader.this.hasNext()) {
                return false;
            }
            if (HeaderReader.this.hasNextSeparator(',', true)) {
                terminated = true;
                return false;
            }
            return true;
        }

        @Override
        public boolean hasNextSeparator(char separator, boolean skipWhiteSpace) {
            if (terminated) {
                return false;
            }
            if (HeaderReader.this.hasNextSeparator(',', skipWhiteSpace)) {
                terminated = true;
                return false;
            }
            return HeaderReader.this.hasNextSeparator(separator, skipWhiteSpace);
        }

        @Override
        public String nextToken() throws ParseException {
            Event event = nextEvent();
            if (event != Event.TOKEN) {
                throw new ParseException("Next event is not a Token", index);
            }
            return value;
        }

        @Override
        public void nextSeparator(char separator) throws ParseException {
            Event event = nextEvent();
            if (event != Event.SEPARATOR) {
                throw new ParseException("Next event is not a Separator", index);
            }
            if (value.length() != 1 || value.charAt(0) != separator) {
                throw new ParseException("Next event is not a " + separator + " Separator", index);
            }
        }

        @Override
        public String nextTokenOrQuotedString() throws ParseException {
            Event event = nextEvent();
            if (event == Event.TOKEN || event == Event.QUOTED_STRING) {
                return value;
            }
            throw new ParseException("Next event is not a Token or Quoted String", index);
        }

        /**
         * Reads and consumes the next event, which the element has already peeked at.
         */
        void next(boolean skipWhiteSpace) throws ParseException {
            if (terminated) {
                throw new ParseException("End of header", index);
            }
            if (HeaderReader.this.hasNextSeparator(',', skipWhiteSpace)) {
                terminated = true;
                throw new ParseException("End of header", index);
            }
            HeaderReader.this.next(skipWhiteSpace);
        }

        @Override
        public void next() throws ParseException {
            next(true);
        }

        private Event nextEvent() throws ParseException {
            if (terminated) {
                throw new ParseException("End of header", index);
            }
            if (HeaderReader.this.hasNextSeparator(',', false)) {
                terminated = true;
                throw new ParseException("End of header", index);
            }
            return HeaderReader.this.next(false);
        }

        /**
         * Reads the parameters of the media type the element carries.
         */
        Map<String, String> readParameters() throws ParseException {
            return HeaderReader.readParameters(this);
        }
    }
}

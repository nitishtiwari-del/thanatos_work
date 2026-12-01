// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.command;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.OptionalLong;

/**
 * A JSON value, as the command's protocol needs it.
 *
 * <p>Objects keep the order their members were given in, so that a response is serialised with
 * its members in the order they are built.
 */
public sealed interface Json {

    /** The null value. */
    record Null() implements Json {
        /** The single null value. */
        public static final Null INSTANCE = new Null();
    }

    /**
     * A boolean.
     *
     * @param value the value
     */
    record Bool(boolean value) implements Json {
    }

    /**
     * An integer which fits in 64 bits.
     *
     * @param value the value
     * @param negative whether the value is negative, which distinguishes a signed integer from
     *     an unsigned one holding the same bits
     */
    record Int(long value, boolean negative) implements Json {
    }

    /**
     * A number which is not an integer.
     *
     * @param value the value
     */
    record Float(double value) implements Json {
    }

    /**
     * A string.
     *
     * @param value the value
     */
    record Str(String value) implements Json {
    }

    /**
     * An array.
     *
     * @param items the elements
     */
    record Arr(List<Json> items) implements Json {
    }

    /**
     * An object.
     *
     * @param members the members, in the order they were given
     */
    record Obj(Map<String, Json> members) implements Json {
    }

    /**
     * Returns a string value.
     *
     * @param value the string
     * @return the JSON value
     */
    static Json of(String value) {
        return new Str(value);
    }

    /**
     * Returns an integer value.
     *
     * @param value the integer
     * @return the JSON value
     */
    static Json of(long value) {
        return new Int(value, value < 0);
    }

    /**
     * Returns an object with the given members.
     *
     * @param keysAndValues the keys and values, in order
     * @return the JSON value
     */
    static Obj object(Object... keysAndValues) {
        Map<String, Json> members = new LinkedHashMap<>();
        for (int i = 0; i < keysAndValues.length; i += 2) {
            members.put((String) keysAndValues[i], (Json) keysAndValues[i + 1]);
        }
        return new Obj(members);
    }

    /**
     * Returns an array of the given values.
     *
     * @param items the elements
     * @return the JSON value
     */
    static Arr array(List<Json> items) {
        return new Arr(new ArrayList<>(items));
    }

    /**
     * Returns the string this value holds, or null if it is not a string.
     *
     * @return the string or null
     */
    default String asString() {
        return this instanceof Str str ? str.value() : null;
    }

    /**
     * Returns the boolean this value holds, or null if it is not a boolean.
     *
     * @return the boolean or null
     */
    default Boolean asBool() {
        return this instanceof Bool bool ? bool.value() : null;
    }

    /**
     * Returns the value as an unsigned 64 bit integer, if it is one.
     *
     * @return the integer, or an empty optional
     */
    default OptionalLong asU64() {
        if (this instanceof Int integer && !integer.negative()) {
            return OptionalLong.of(integer.value());
        }
        return OptionalLong.empty();
    }

    /**
     * Returns the elements of this value, or null if it is not an array.
     *
     * @return the elements or null
     */
    default List<Json> asArray() {
        return this instanceof Arr array ? array.items() : null;
    }

    /**
     * Returns the members of this value, or null if it is not an object.
     *
     * @return the members or null
     */
    default Map<String, Json> asObject() {
        return this instanceof Obj object ? object.members() : null;
    }

    /**
     * Returns whether this value is a string.
     *
     * @return true for a string
     */
    default boolean isString() {
        return this instanceof Str;
    }

    /**
     * Serialises this value compactly, as {@code serde_json::to_string} does.
     *
     * @return the JSON text
     */
    default String toJson() {
        StringBuilder result = new StringBuilder();
        write(result);
        return result.toString();
    }

    /**
     * Writes this value to a buffer.
     *
     * @param out where to write the JSON text
     */
    default void write(StringBuilder out) {
        switch (this) {
            case Null unused -> out.append("null");
            case Bool bool -> out.append(bool.value() ? "true" : "false");
            case Int integer -> out.append(integer.negative()
                    ? Long.toString(integer.value())
                    : Long.toUnsignedString(integer.value()));
            case Float number -> out.append(formatDouble(number.value()));
            case Str str -> writeString(out, str.value());
            case Arr array -> {
                out.append('[');
                boolean first = true;
                for (Json item : array.items()) {
                    if (!first) {
                        out.append(',');
                    }
                    first = false;
                    item.write(out);
                }
                out.append(']');
            }
            case Obj object -> {
                out.append('{');
                boolean first = true;
                for (Map.Entry<String, Json> entry : object.members().entrySet()) {
                    if (!first) {
                        out.append(',');
                    }
                    first = false;
                    writeString(out, entry.getKey());
                    out.append(':');
                    entry.getValue().write(out);
                }
                out.append('}');
            }
        }
    }

    private static String formatDouble(double value) {
        if (value == Math.rint(value) && !Double.isInfinite(value)) {
            return (long) value + ".0";
        }
        return Double.toString(value);
    }

    /** Writes a string with the escapes serde_json uses. */
    private static void writeString(StringBuilder out, String value) {
        out.append('"');
        for (int i = 0; i < value.length(); i++) {
            char c = value.charAt(i);
            switch (c) {
                case '"' -> out.append("\\\"");
                case '\\' -> out.append("\\\\");
                case '\b' -> out.append("\\b");
                case '\f' -> out.append("\\f");
                case '\n' -> out.append("\\n");
                case '\r' -> out.append("\\r");
                case '\t' -> out.append("\\t");
                default -> {
                    if (c < 0x20) {
                        out.append(String.format(java.util.Locale.ROOT, "\\u%04x", (int) c));
                    } else {
                        out.append(c);
                    }
                }
            }
        }
        out.append('"');
    }
}

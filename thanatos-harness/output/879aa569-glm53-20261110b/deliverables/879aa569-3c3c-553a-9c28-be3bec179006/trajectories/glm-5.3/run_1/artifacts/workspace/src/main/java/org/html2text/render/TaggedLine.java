// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

import java.util.ArrayList;
import java.util.List;

import org.html2text.Chars;
import org.html2text.UnicodeWidth;

/** A string with a tag, and helpers for lines made of them. */
public final class TaggedLine<T> {
    /** A string with metadata attached. */
    public static final class TaggedString<T> {
        /** The wrapped text. */
        public final String s;
        /** The metadata. */
        public final T tag;

        /** A tagged string. */
        public TaggedString(String s, T tag) {
            this.s = s;
            this.tag = tag;
        }

        /** The display width of the wrapped text, in columns. */
        public long width() {
            return UnicodeWidth.strWidth(s);
        }

        @Override
        public boolean equals(Object other) {
            if (!(other instanceof TaggedString<?> o)) {
                return false;
            }
            return s.equals(o.s) && tag.equals(o.tag);
        }

        @Override
        public int hashCode() {
            return s.hashCode() * 31 + tag.hashCode();
        }
    }

    /** An element of a line: a tagged string, or a fragment start marker. */
    public static final class Element<T> {
        /** The tagged string, or null for a fragment start. */
        public final TaggedString<T> str;
        /** The fragment name, or null for a string. */
        public final String fragment;

        private Element(TaggedString<T> str, String fragment) {
            this.str = str;
            this.fragment = fragment;
        }

        /** A tagged string element. */
        public static <T> Element<T> of(TaggedString<T> str) {
            return new Element<>(str, null);
        }

        /** A fragment start marker. */
        public static <T> Element<T> fragment(String name) {
            return new Element<>(null, name);
        }

        /** Whether this element is a fragment start marker. */
        public boolean isFragment() {
            return fragment != null;
        }

        /** The text content: the string, or empty for a fragment. */
        public String asString() {
            return str == null ? "" : str.s;
        }

        /** The display width of this element. */
        public long width() {
            return str == null ? 0 : str.width();
        }

        /** Convert to an element with a different tag type. */
        public <U> Element<U> mapTag(java.util.function.Function<T, U> f) {
            return str == null
                    ? Element.fragment(fragment)
                    : Element.of(new TaggedString<>(str.s, f.apply(str.tag)));
        }

        @Override
        public boolean equals(Object other) {
            if (!(other instanceof Element<?> o)) {
                return false;
            }
            if (str == null || o.str == null) {
                return str == o.str && java.util.Objects.equals(fragment, o.fragment);
            }
            return str.equals(o.str) && fragment == o.fragment;
        }

        @Override
        public int hashCode() {
            return (str == null ? 0 : str.hashCode()) * 31
                    + (fragment == null ? 0 : fragment.hashCode());
        }
    }

    private final List<Element<T>> v = new ArrayList<>();
    private long len;

    /** An empty line. */
    public TaggedLine() {
    }

    /** A line containing just the given string with the given tag. */
    public static <T> TaggedLine<T> fromString(String s, T tag) {
        TaggedLine<T> line = new TaggedLine<>();
        line.pushStr(new TaggedString<>(s, tag));
        return line;
    }

    /** Join the line into a string, ignoring tags and fragment markers. */
    public String toString() {
        StringBuilder s = new StringBuilder();
        for (Element<T> elt : v) {
            if (elt.str != null) {
                s.append(elt.str.s);
            }
        }
        return s.toString();
    }

    /** Whether the line has no content (fragment markers do not count). */
    public boolean isEmpty() {
        for (Element<T> elt : v) {
            if (elt.str != null) {
                return false;
            }
        }
        return true;
    }

    /** The number of characters (not columns) in the line's strings. */
    public List<Element<T>> elements() {
        return v;
    }

    /** Add a tagged string fragment to the line. */
    public void pushStr(TaggedString<T> ts) {
        if (!ts.s.isEmpty()) {
            len += UnicodeWidth.strWidth(ts.s);
            if (!v.isEmpty()) {
                Element<T> last = v.get(v.size() - 1);
                if (last.str != null && last.str.tag.equals(ts.tag)) {
                    v.set(v.size() - 1, Element.of(
                            new TaggedString<>(last.str.s + ts.s, ts.tag)));
                    return;
                }
            }
            v.add(Element.of(ts));
        }
    }

    /** Add a general element to the line. */
    public void push(Element<T> tle) {
        if (tle.str != null) {
            pushStr(tle.str);
        } else {
            v.add(tle);
        }
    }

    /** Push some whitespace. */
    public void pushWs(long count, T tag) {
        pushStr(new TaggedString<>(" ".repeat((int) count), tag));
    }

    /** Add a new fragment to the start of the line. */
    public void insertFront(TaggedString<T> ts) {
        len += UnicodeWidth.strWidth(ts.s);
        if (!v.isEmpty()) {
            Element<T> first = v.get(0);
            if (first.str != null && first.str.tag.equals(ts.tag)) {
                v.set(0, Element.of(new TaggedString<>(ts.s + first.str.s, ts.tag)));
                return;
            }
        }
        v.add(0, Element.of(ts));
    }

    /** Add a single character, as a code point, with a particular tag. */
    public void pushChar(int cp, T tag) {
        Integer w = UnicodeWidth.widthOf(cp);
        len += w == null ? 0 : w;
        String c = new String(Character.toChars(cp));
        if (!v.isEmpty()) {
            Element<T> last = v.get(v.size() - 1);
            if (last.str != null && last.str.tag.equals(tag)) {
                v.set(v.size() - 1, Element.of(
                        new TaggedString<>(last.str.s + c, last.str.tag)));
                return;
            }
        }
        v.add(Element.of(new TaggedString<>(c, tag)));
    }

    /** Drain the other line and use it to extend this one. */
    public void consume(TaggedLine<T> other) {
        for (Element<T> ts : other.removeItems()) {
            push(ts);
        }
    }

    /** Convert to a line with a different tag type. */
    public <U> TaggedLine<U> mapTag(java.util.function.Function<T, U> f) {
        TaggedLine<U> result = new TaggedLine<>();
        for (Element<T> elt : v) {
            result.v.add(elt.mapTag(f));
        }
        result.len = len;
        return result;
    }

    /** Remove and return all the elements, leaving the line empty. */
    public List<Element<T>> removeItems() {
        len = 0;
        List<Element<T>> items = new ArrayList<>(v);
        v.clear();
        return items;
    }

    /** The tagged strings in this line, ignoring fragments. */
    public List<TaggedString<T>> taggedStrings() {
        List<TaggedString<T>> result = new ArrayList<>();
        for (Element<T> elt : v) {
            if (elt.str != null) {
                result.add(elt.str);
            }
        }
        return result;
    }

    /** The width of the line in columns. */
    public long width() {
        long result = 0;
        for (TaggedString<T> ts : taggedStrings()) {
            result += ts.width();
        }
        return result;
    }

    /** The cached width of the line, as the original tracks it. */
    public long len() {
        return len;
    }

    /** Pad this line to the given width with spaces, if it is narrower. */
    public void padTo(long width, T tag) {
        long myWidth = width();
        if (org.html2text.USize.gt(width, myWidth)) {
            pushWs(width - myWidth, tag);
        }
    }

    /** Remove leading whitespace. */
    public void removeLeadingWhitespace() {
        int piecesToRemove = 0;
        long widthRemoved = 0;
        for (int i = 0; i < v.size(); i++) {
            Element<T> element = v.get(i);
            if (element.str == null) {
                // Don't do anything to fragments.
                break;
            }
            String trimmed = Chars.trimStart(element.str.s);
            if (trimmed.length() == element.str.s.length()) {
                // No more leading whitespace.
                break;
            }
            if (trimmed.isEmpty()) {
                // The piece would be empty.
                piecesToRemove += 1;
                widthRemoved += element.str.width();
            } else {
                // Shrink it to fit.
                long origWidth = element.str.width();
                v.set(i, Element.of(new TaggedString<>(trimmed, element.str.tag)));
                long newWidth = v.get(i).str.width();
                widthRemoved += origWidth - newWidth;
                break;
            }
        }
        if (piecesToRemove > 0) {
            v.subList(0, piecesToRemove).clear();
        }
        len -= widthRemoved;
    }

    /** Remove trailing spaces. */
    public void removeTrailingSpaces() {
        while (!v.isEmpty()) {
            Element<T> last = v.get(v.size() - 1);
            if (last.str == null) {
                break;
            }
            String piece = last.str.s;
            int end = piece.length();
            while (end > 0 && piece.charAt(end - 1) == ' ') {
                end--;
            }
            if (end == 0) {
                // Remove the whole last element.
                len -= last.str.width();
                v.remove(v.size() - 1);
            } else if (end == piece.length()) {
                // We're done.
                break;
            } else {
                TaggedString<T> trimmed = new TaggedString<>(piece.substring(0, end),
                        last.str.tag);
                len -= last.str.width() - trimmed.width();
                v.set(v.size() - 1, Element.of(trimmed));
                break;
            }
        }
    }

    /** Whether this line is equal to another. */
    @Override
    public boolean equals(Object other) {
        if (!(other instanceof TaggedLine<?>)) {
            return false;
        }
        TaggedLine<?> o = (TaggedLine<?>) other;
        return v.equals(o.v) && len == o.len;
    }

    /** A hash code for the line. */
    @Override
    public int hashCode() {
        return v.hashCode() * 31 + Long.hashCode(len);
    }
}

package org.html2text.render;

import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

import org.html2text.util.Text;
import org.html2text.util.UnicodeWidth;

/**
 * A line of tagged text, made of a list of tagged strings and fragment
 * markers.
 *
 * @param <T> the tag type
 */
public final class TaggedLine<T> {
    private final List<TaggedLineElement<T>> v = new ArrayList<>();
    private int len;

    /** An empty line. */
    public TaggedLine() {
    }

    /** A line with one tagged string in it. */
    public static <T> TaggedLine<T> fromString(String s, T tag) {
        TaggedLine<T> out = new TaggedLine<>();
        out.pushStr(new TaggedString<>(s, tag));
        return out;
    }

    /** The elements of this line, in order. */
    public List<TaggedLineElement<T>> elements() {
        return v;
    }

    /** Join the line into a string, ignoring the tags and markers. */
    public String toPlainText() {
        StringBuilder s = new StringBuilder();
        for (TaggedLineElement<T> elt : v) {
            if (elt instanceof TaggedLineElement.Str<T> str) {
                s.append(str.tagged().s());
            }
        }
        return s.toString();
    }

    /** The tagged strings of this line, ignoring any fragments. */
    public List<TaggedString<T>> taggedStrings() {
        List<TaggedString<T>> out = new ArrayList<>();
        for (TaggedLineElement<T> elt : v) {
            if (elt instanceof TaggedLineElement.Str<T> str) {
                out.add(str.tagged());
            }
        }
        return out;
    }

    /** True if the line has no text content. */
    public boolean isEmpty() {
        for (TaggedLineElement<T> elt : v) {
            if (elt.hasContent()) {
                return false;
            }
        }
        return true;
    }

    /** The number of columns the line occupies, as tracked while building. */
    public int len() {
        return len;
    }

    /** Add a new tagged string fragment to the line. */
    public void pushStr(TaggedString<T> ts) {
        if (!ts.s().isEmpty()) {
            len += UnicodeWidth.strWidth(ts.s());
            if (!v.isEmpty() && v.get(v.size() - 1) instanceof TaggedLineElement.Str<T> prev) {
                if (Objects.equals(prev.tagged().tag(), ts.tag())) {
                    TaggedString<T> merged = new TaggedString<>(prev.tagged().s() + ts.s(),
                            prev.tagged().tag());
                    v.set(v.size() - 1, new TaggedLineElement.Str<>(merged));
                    return;
                }
            }
            v.add(new TaggedLineElement.Str<>(ts));
        }
    }

    /** Add a new element to the line. */
    public void push(TaggedLineElement<T> elt) {
        if (elt instanceof TaggedLineElement.Str<T> str) {
            pushStr(str.tagged());
        } else {
            v.add(elt);
        }
    }

    /** Push some whitespace. */
    public void pushWs(int count, T tag) {
        pushStr(new TaggedString<>(" ".repeat(count), tag));
    }

    /** Add a new tagged string to the start of the line. */
    public void insertFront(TaggedString<T> ts) {
        len += UnicodeWidth.strWidth(ts.s());
        if (!v.isEmpty() && v.get(0) instanceof TaggedLineElement.Str<T> first) {
            if (Objects.equals(first.tagged().tag(), ts.tag())) {
                // Combine into one tagged string
                TaggedString<T> merged = new TaggedString<>(ts.s() + first.tagged().s(),
                        first.tagged().tag());
                v.set(0, new TaggedLineElement.Str<>(merged));
                return;
            }
        }
        v.add(0, new TaggedLineElement.Str<>(ts));
    }

    /** Add one character with a tag. */
    public void pushChar(int c, T tag) {
        len += Math.max(UnicodeWidth.charWidth(c), 0);
        if (!v.isEmpty() && v.get(v.size() - 1) instanceof TaggedLineElement.Str<T> prev) {
            if (Objects.equals(prev.tagged().tag(), tag)) {
                TaggedString<T> merged = new TaggedString<>(prev.tagged().s() + codePointStr(c),
                        prev.tagged().tag());
                v.set(v.size() - 1, new TaggedLineElement.Str<>(merged));
                return;
            }
        }
        v.add(new TaggedLineElement.Str<>(new TaggedString<>(codePointStr(c), tag)));
    }

    /** The string of one character, which may be a pair of surrogates. */
    private static String codePointStr(int c) {
        return new String(Character.toChars(c));
    }

    /** Take all the elements of another line and add them to this one. */
    public void consume(TaggedLine<T> other) {
        for (TaggedLineElement<T> elt : other.v) {
            push(elt);
        }
    }

    /** Convert to a line with a different tag type. */
    public <U> TaggedLine<U> mapTag(java.util.function.Function<T, U> f) {
        TaggedLine<U> out = new TaggedLine<>();
        for (TaggedLineElement<T> elt : v) {
            out.push(elt.mapTag(f));
        }
        out.len = len;
        return out;
    }

    /** Remove the contained items, and return them. */
    public List<TaggedLineElement<T>> removeItems() {
        len = 0;
        List<TaggedLineElement<T>> out = new ArrayList<>(v);
        v.clear();
        return out;
    }

    /** The width of the line in cells. */
    public int width() {
        int result = 0;
        for (TaggedString<T> ts : taggedStrings()) {
            result += ts.width();
        }
        return result;
    }

    /** Pad this line to the given width with spaces. */
    public void padTo(int width, T tag) {
        int myWidth = width();
        if (width > myWidth) {
            pushWs(width - myWidth, tag);
        }
    }

    /** Remove leading whitespace. */
    public void removeLeadingWhitespace() {
        int piecesToRemove = 0;
        int widthRemoved = 0;
        int index = 0;
        while (index < v.size()) {
            TaggedLineElement<T> element = v.get(index);
            if (element instanceof TaggedLineElement.Str<T> piece) {
                String trimmed = Text.trimStart(piece.tagged().s());
                int tlen = trimmed.length();
                int toffset = piece.tagged().s().length() - tlen;
                if (toffset == 0) {
                    // No more leading whitespace
                    break;
                }
                if (tlen == 0) {
                    // The piece would be empty.
                    piecesToRemove += 1;
                    widthRemoved += piece.width();
                } else {
                    // Shrink it to fit.
                    int origWidth = piece.width();
                    v.set(index, new TaggedLineElement.Str<>(new TaggedString<>(trimmed,
                            piece.tagged().tag())));
                    widthRemoved += origWidth - UnicodeWidth.strWidth(trimmed);
                    break;
                }
            } else {
                // Don't do anything to fragments
                break;
            }
            index++;
        }
        if (piecesToRemove > 0) {
            v.subList(0, piecesToRemove).clear();
        }
        len -= widthRemoved;
    }

    /** Remove trailing spaces. */
    public void removeTrailingSpaces() {
        while (!v.isEmpty() && v.get(v.size() - 1) instanceof TaggedLineElement.Str<T> piece) {
            String trimmed = Text.trimEndSpaces(piece.tagged().s());
            int tlen = trimmed.length();
            if (tlen == 0) {
                // Remove the whole last element.
                len -= piece.width();
                v.remove(v.size() - 1);
            } else if (tlen == piece.tagged().s().length()) {
                // We're done.
                break;
            } else {
                len -= piece.width() - UnicodeWidth.strWidth(trimmed);
                v.set(v.size() - 1, new TaggedLineElement.Str<>(
                        new TaggedString<>(trimmed, piece.tagged().tag())));
                break;
            }
        }
    }

    /** The characters of this line, ignoring any fragments. */
    public Iterable<Character> chars() {
        List<Character> out = new ArrayList<>();
        for (TaggedLineElement<T> elt : v) {
            if (elt instanceof TaggedLineElement.Str<T> str) {
                for (char c : str.tagged().s().toCharArray()) {
                    out.add(c);
                }
            }
        }
        return out;
    }

    @Override
    public String toString() {
        return toPlainText();
    }
}

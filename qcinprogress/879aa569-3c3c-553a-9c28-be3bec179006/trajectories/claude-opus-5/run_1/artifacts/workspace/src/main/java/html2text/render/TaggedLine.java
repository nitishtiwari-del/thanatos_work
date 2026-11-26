// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.function.Function;

import html2text.Chars;
import html2text.UnicodeWidth;
import html2text.Usize;

/**
 * A line of tagged text, composed of a set of tagged strings and fragment markers.
 *
 * @param <T> the type of the metadata
 */
public final class TaggedLine<T> {

    private List<TaggedLineElement<T>> elements = new ArrayList<>();

    /**
     * The width of the line, as the sum of the widths of the characters added to it.
     *
     * <p>This is the figure the original wraps text with; it can differ from {@link #width()},
     * which measures the strings as a whole, for text which contains sequences measured as one
     * unit.
     */
    private long length;

    /** Creates an empty line. */
    public TaggedLine() {
    }

    /**
     * Creates a line from a string and a tag.
     *
     * @param <T> the type of the metadata
     * @param text the text
     * @param tag the metadata
     * @return the new line
     */
    public static <T> TaggedLine<T> fromString(String text, T tag) {
        TaggedLine<T> line = new TaggedLine<>();
        line.elements.add(new TaggedLineElement.Str<>(new TaggedString<>(text, tag)));
        line.length = UnicodeWidth.strWidth(text);
        return line;
    }

    /**
     * Returns the length of the line as the renderer counts it.
     *
     * @return the length in cells
     */
    public long length() {
        return length;
    }

    /**
     * Joins the line into a string, ignoring the tags and markers.
     *
     * @return the text of the line
     */
    public String text() {
        StringBuilder result = new StringBuilder();
        for (TaggedLineElement<T> element : elements) {
            if (element instanceof TaggedLineElement.Str<T> str) {
                result.append(str.value().text());
            }
        }
        return result.toString();
    }

    /**
     * Returns whether the line has no content.
     *
     * @return true if the line is empty
     */
    public boolean isEmpty() {
        for (TaggedLineElement<T> element : elements) {
            if (element.hasContent()) {
                return false;
            }
        }
        return true;
    }

    /**
     * Adds a tagged string to the end of the line.
     *
     * @param taggedString the string to add
     */
    public void pushStr(TaggedString<T> taggedString) {
        if (taggedString.text().isEmpty()) {
            return;
        }
        length += UnicodeWidth.strWidth(taggedString.text());
        if (!elements.isEmpty()
                && elements.get(elements.size() - 1) instanceof TaggedLineElement.Str<T> last
                && last.value().tag().equals(taggedString.tag())) {
            last.value().setText(last.value().text() + taggedString.text());
            return;
        }
        elements.add(new TaggedLineElement.Str<>(taggedString));
    }

    /**
     * Adds an element to the end of the line.
     *
     * @param element the element to add
     */
    public void push(TaggedLineElement<T> element) {
        if (element instanceof TaggedLineElement.Str<T> str) {
            pushStr(str.value());
        } else {
            elements.add(element);
        }
    }

    /**
     * Adds some whitespace to the end of the line.
     *
     * @param count how many spaces
     * @param tag the metadata for the spaces
     */
    public void pushWhitespace(long count, T tag) {
        push(new TaggedLineElement.Str<>(new TaggedString<>(Usize.spaces(count), tag)));
    }

    /**
     * Adds a fragment to the start of the line.
     *
     * @param taggedString the string to add
     */
    public void insertFront(TaggedString<T> taggedString) {
        length += UnicodeWidth.strWidth(taggedString.text());
        if (!elements.isEmpty()
                && elements.get(0) instanceof TaggedLineElement.Str<T> first
                && first.value().tag().equals(taggedString.tag())) {
            first.value().setText(taggedString.text() + first.value().text());
            return;
        }
        elements.add(0, new TaggedLineElement.Str<>(taggedString));
    }

    /**
     * Adds a character with a particular tag to the line.
     *
     * @param codePoint the character to add
     * @param tag the metadata
     */
    public void pushChar(int codePoint, T tag) {
        length += UnicodeWidth.charWidthOrZero(codePoint);
        String text = new String(Character.toChars(codePoint));
        if (!elements.isEmpty()
                && elements.get(elements.size() - 1) instanceof TaggedLineElement.Str<T> last
                && last.value().tag().equals(tag)) {
            last.value().setText(last.value().text() + text);
            return;
        }
        elements.add(new TaggedLineElement.Str<>(new TaggedString<>(text, tag)));
    }

    /**
     * Drains another line and uses it to extend this one.
     *
     * @param other the line to drain
     */
    public void consume(TaggedLine<T> other) {
        List<TaggedLineElement<T>> drained = other.elements;
        other.elements = new ArrayList<>();
        for (TaggedLineElement<T> element : drained) {
            push(element);
        }
    }

    /**
     * Converts to a line with a different tag type.
     *
     * @param <U> the new tag type
     * @param function how to convert the tag
     * @return the converted line
     */
    public <U> TaggedLine<U> mapTag(Function<T, U> function) {
        TaggedLine<U> result = new TaggedLine<>();
        for (TaggedLineElement<T> element : elements) {
            result.elements.add(element.mapTag(function));
        }
        result.length = length;
        return result;
    }

    /**
     * Removes and returns the contained elements.
     *
     * @return the elements which were in the line
     */
    public List<TaggedLineElement<T>> removeItems() {
        List<TaggedLineElement<T>> result = elements;
        elements = new ArrayList<>();
        length = 0;
        return result;
    }

    /**
     * Returns the elements of this line.
     *
     * @return the elements
     */
    public List<TaggedLineElement<T>> elements() {
        return Collections.unmodifiableList(elements);
    }

    /**
     * Returns the tagged strings in this line, ignoring any fragments.
     *
     * @return the tagged strings
     */
    public List<TaggedString<T>> taggedStrings() {
        List<TaggedString<T>> result = new ArrayList<>();
        for (TaggedLineElement<T> element : elements) {
            if (element instanceof TaggedLineElement.Str<T> str) {
                result.add(str.value());
            }
        }
        return result;
    }

    /**
     * Returns the width of the line in cells, measuring each string as a whole.
     *
     * @return the width
     */
    public long width() {
        long result = 0;
        for (TaggedString<T> taggedString : taggedStrings()) {
            result += taggedString.width();
        }
        return result;
    }

    /**
     * Pads this line to a width with spaces, doing nothing if it is already that wide.
     *
     * @param width the width to pad to
     * @param tag the metadata for the padding
     */
    public void padTo(long width, T tag) {
        long myWidth = width();
        if (Usize.gt(width, myWidth)) {
            pushWhitespace(width - myWidth, tag);
        }
    }

    /** Removes leading whitespace from the line. */
    public void removeLeadingWhitespace() {
        int piecesToRemove = 0;
        long widthRemoved = 0;
        for (TaggedLineElement<T> element : elements) {
            if (element instanceof TaggedLineElement.Str<T> str) {
                TaggedString<T> piece = str.value();
                int offset = Chars.trimStartIndex(piece.text());
                if (offset == 0) {
                    // No more leading whitespace.
                    break;
                }
                if (offset == piece.text().length()) {
                    // The piece would be empty.
                    piecesToRemove++;
                    widthRemoved += piece.width();
                } else {
                    long originalWidth = piece.width();
                    piece.setText(piece.text().substring(offset));
                    widthRemoved += originalWidth - piece.width();
                    break;
                }
            } else {
                // Don't do anything to fragments.
                break;
            }
        }
        if (piecesToRemove > 0) {
            elements = new ArrayList<>(elements.subList(piecesToRemove, elements.size()));
        }
        length -= widthRemoved;
    }

    /** Removes trailing spaces from the line. */
    public void removeTrailingSpaces() {
        while (!elements.isEmpty()
                && elements.get(elements.size() - 1) instanceof TaggedLineElement.Str<T> str) {
            TaggedString<T> piece = str.value();
            int end = Chars.trimEndMatchesIndex(piece.text(), ' ');
            if (end == 0) {
                // Remove the whole last element.
                length -= piece.width();
                elements.remove(elements.size() - 1);
            } else if (end == piece.text().length()) {
                // We're done.
                break;
            } else {
                String trimmed = piece.text().substring(0, end);
                length -= piece.width() - UnicodeWidth.strWidth(trimmed);
                piece.setText(trimmed);
                break;
            }
        }
    }

    @Override
    public boolean equals(Object other) {
        return other instanceof TaggedLine<?> line && elements.equals(line.elements);
    }

    @Override
    public int hashCode() {
        return elements.hashCode();
    }

    @Override
    public String toString() {
        return "TaggedLine" + elements;
    }
}

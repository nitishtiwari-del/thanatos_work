package org.html2text.render;

import java.util.ArrayList;
import java.util.List;

import org.html2text.Colour;

/**
 * A decorator for text: it adds the prefix and suffix strings around the
 * rendered versions of some elements, and gives the annotations attached to
 * spans of text.
 *
 * <p>Decorating refers to adding extra text around the rendered version of
 * some elements, such as surrounding emphasised text with {@code *} like in
 * markdown: {@code Some *bold* text}.
 *
 * @param <A> the annotation type the decorator attaches to text
 */
public interface TextDecorator<A> {
    /** A prefix to add to the text, with the annotation it carries. */
    record Deco<A>(String text, A annotation) {
    }

    /** The default annotation, for text with no annotation of its own. */
    A defaultAnnotation();

    /** An annotation and rendering prefix for a link. */
    Deco<A> decorateLinkStart(String url);

    /** A suffix for after a link. */
    String decorateLinkEnd();

    /** An annotation and rendering prefix for em. */
    Deco<A> decorateEmStart();

    /** A suffix for after an em. */
    String decorateEmEnd();

    /** An annotation and rendering prefix for strong. */
    Deco<A> decorateStrongStart();

    /** A suffix for after a strong. */
    String decorateStrongEnd();

    /** An annotation and rendering prefix for strikeout. */
    Deco<A> decorateStrikeoutStart();

    /** A suffix for after a strikeout. */
    String decorateStrikeoutEnd();

    /** An annotation and rendering prefix for code. */
    Deco<A> decorateCodeStart();

    /** A suffix for after code. */
    String decorateCodeEnd();

    /** An annotation for the initial part of a preformatted line. */
    A decoratePreformatFirst();

    /** An annotation for a continuation line of a long preformatted line. */
    A decoratePreformatCont();

    /** An annotation and rendering prefix for an image. */
    Deco<A> decorateImage(String src, String title);

    /** The prefix string of a header of the given level. */
    String headerPrefix(int level);

    /** The prefix string of a quoted block. */
    String quotePrefix();

    /** The prefix string of an unordered list item. */
    String unorderedItemPrefix();

    /** The prefix string of the ordered list item with the given number. */
    String orderedItemPrefix(long i);

    /** A new decorator of the same type, for sub blocks. */
    TextDecorator<A> makeSubblockDecorator();

    /** An annotation for a foreground colour, or null for none. */
    default A pushColour(Colour colour) {
        return null;
    }

    /** Whether the last colour pushed was one of ours. */
    default boolean popColour() {
        return false;
    }

    /** An annotation for a background colour, or null for none. */
    default A pushBgcolour(Colour colour) {
        return null;
    }

    /** Whether the last background colour pushed was one of ours. */
    default boolean popBgcolour() {
        return false;
    }

    /** An annotation and rendering prefix for superscript text. */
    default Deco<A> decorateSuperscriptStart() {
        return new Deco<>("^{", defaultAnnotation());
    }

    /** A suffix for after superscript text. */
    default String decorateSuperscriptEnd() {
        return "}";
    }

    /**
     * Finish with a document, and return extra lines to add to the rendered
     * text: the footnotes for the links, in order.
     */
    default List<TaggedLine<A>> finalise(List<String> urls) {
        List<TaggedLine<A>> out = new ArrayList<>();
        for (int idx = 0; idx < urls.size(); idx++) {
            out.add(TaggedLine.fromString("[" + (idx + 1) + "]: " + urls.get(idx),
                    defaultAnnotation()));
        }
        return out;
    }
}

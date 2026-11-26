// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import java.util.ArrayList;
import java.util.List;

import html2text.Colour;

/**
 * Allows decorating and styling text.
 *
 * <p>Decorating refers to adding extra text around the rendered version of some elements, such
 * as surrounding emphasised text with {@code *} like in markdown: {@code Some *bold* text}.  The
 * decorations are formatted and wrapped along with the rest of the rendered text, which suits
 * rendering HTML to an environment where terminal attributes are not available.
 *
 * <p>In addition, a decorator can return annotations which will be associated with spans of
 * text.  This can be nothing at all, as for {@link PlainDecorator}, or a more featured type such
 * as {@link RichAnnotation}.  The annotated spans can be used by application code to add, for
 * example, terminal colours or underlines.
 */
public interface TextDecorator {

    /**
     * The text to render and the annotation to attach at the start of a span.
     *
     * @param text the text to render
     * @param annotation the annotation of the span
     */
    record Start(String text, Annotation annotation) {
    }

    /**
     * Returns the annotation and rendering prefix for a link.
     *
     * @param url the target of the link
     * @return the prefix and annotation
     */
    Start decorateLinkStart(String url);

    /**
     * Returns the suffix for after a link.
     *
     * @return the suffix
     */
    String decorateLinkEnd();

    /**
     * Returns the annotation and rendering prefix for emphasis.
     *
     * @return the prefix and annotation
     */
    Start decorateEmStart();

    /**
     * Returns the suffix for after emphasis.
     *
     * @return the suffix
     */
    String decorateEmEnd();

    /**
     * Returns the annotation and rendering prefix for strong text.
     *
     * @return the prefix and annotation
     */
    Start decorateStrongStart();

    /**
     * Returns the suffix for after strong text.
     *
     * @return the suffix
     */
    String decorateStrongEnd();

    /**
     * Returns the annotation and rendering prefix for struck out text.
     *
     * @return the prefix and annotation
     */
    Start decorateStrikeoutStart();

    /**
     * Returns the suffix for after struck out text.
     *
     * @return the suffix
     */
    String decorateStrikeoutEnd();

    /**
     * Returns the annotation and rendering prefix for code.
     *
     * @return the prefix and annotation
     */
    Start decorateCodeStart();

    /**
     * Returns the suffix for after code.
     *
     * @return the suffix
     */
    String decorateCodeEnd();

    /**
     * Returns the annotation for the initial part of a preformatted line.
     *
     * @return the annotation
     */
    Annotation decoratePreformatFirst();

    /**
     * Returns the annotation for a continuation line when a preformatted line doesn't fit.
     *
     * @return the annotation
     */
    Annotation decoratePreformatCont();

    /**
     * Returns the annotation and rendering text for an image.
     *
     * @param src the source of the image
     * @param title the title of the image
     * @return the text and annotation
     */
    Start decorateImage(String src, String title);

    /**
     * Returns the prefix for a header at a given level.
     *
     * @param level the header level
     * @return the prefix
     */
    String headerPrefix(long level);

    /**
     * Returns the prefix for a quoted block.
     *
     * @return the prefix
     */
    String quotePrefix();

    /**
     * Returns the prefix for an unordered list item.
     *
     * @return the prefix
     */
    String unorderedItemPrefix();

    /**
     * Returns the prefix for the ith ordered list item.
     *
     * @param index the item number
     * @return the prefix
     */
    String orderedItemPrefix(long index);

    /**
     * Returns a new decorator of the same type which can be used for sub blocks.
     *
     * @return the new decorator
     */
    TextDecorator makeSubblockDecorator();

    /**
     * Returns the annotation which stands for no annotation at all.
     *
     * @return the default annotation
     */
    Annotation defaultAnnotation();

    /**
     * Returns the annotation corresponding to adding a colour, or null.
     *
     * @param colour the colour
     * @return the annotation, or null if the decorator has none
     */
    default Annotation pushColour(Colour colour) {
        return null;
    }

    /**
     * Pops the last colour pushed, if one was pushed.
     *
     * @return true if a colour was pushed
     */
    default boolean popColour() {
        return false;
    }

    /**
     * Returns the annotation corresponding to adding a background colour, or null.
     *
     * @param colour the colour
     * @return the annotation, or null if the decorator has none
     */
    default Annotation pushBgColour(Colour colour) {
        return null;
    }

    /**
     * Pops the last background colour pushed, if one was pushed.
     *
     * @return true if a background colour was pushed
     */
    default boolean popBgColour() {
        return false;
    }

    /**
     * Returns the annotation and rendering prefix for superscript text.
     *
     * @return the prefix and annotation
     */
    default Start decorateSuperscriptStart() {
        return new Start("^{", defaultAnnotation());
    }

    /**
     * Returns the suffix for after superscript text.
     *
     * @return the suffix
     */
    default String decorateSuperscriptEnd() {
        return "}";
    }

    /**
     * Finishes a document, returning extra lines to add to the rendered text.
     *
     * <p>The urls are in the correct order for footnotes; if footnote references were not
     * included then this list will be empty.
     *
     * @param urls the targets of the links in the document
     * @return the lines to append
     */
    default List<TaggedLine<Annotation>> finalise(List<String> urls) {
        List<TaggedLine<Annotation>> result = new ArrayList<>();
        for (int i = 0; i < urls.size(); i++) {
            result.add(TaggedLine.fromString("[" + (i + 1) + "]: " + urls.get(i),
                    defaultAnnotation()));
        }
        return result;
    }
}

// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

import java.util.List;

import org.html2text.Colour;

/**
 * Allow decorating/styling text: adding extra text around the rendered
 * version of some elements, and attaching annotations to spans of text.
 */
public interface TextDecorator<A> {
    /** Return an annotation and rendering prefix for a link. */
    DecoratedText<A> decorateLinkStart(String url);

    /** Return a suffix for after a link. */
    String decorateLinkEnd();

    /** Return an annotation and rendering prefix for em. */
    DecoratedText<A> decorateEmStart();

    /** Return a suffix for after an em. */
    String decorateEmEnd();

    /** Return an annotation and rendering prefix for strong. */
    DecoratedText<A> decorateStrongStart();

    /** Return a suffix for after a strong. */
    String decorateStrongEnd();

    /** Return an annotation and rendering prefix for strikeout. */
    DecoratedText<A> decorateStrikeoutStart();

    /** Return a suffix for after a strikeout. */
    String decorateStrikeoutEnd();

    /** Return an annotation and rendering prefix for code. */
    DecoratedText<A> decorateCodeStart();

    /** Return a suffix for after a code. */
    String decorateCodeEnd();

    /** Return an annotation for the initial part of a preformatted line. */
    A decoratePreformatFirst();

    /** Return an annotation for a continuation line when a preformatted line doesn't fit. */
    A decoratePreformatCont();

    /** Return an annotation and rendering prefix for an image. */
    DecoratedText<A> decorateImage(String src, String title);

    /** Return prefix string of header in specific level. */
    String headerPrefix(long level);

    /** Return prefix string of quoted block. */
    String quotePrefix();

    /** Return prefix string of unordered list item. */
    String unorderedItemPrefix();

    /** Return prefix string of ith ordered list item. */
    String orderedItemPrefix(long i);

    /** Return a new decorator of the same type which can be used for sub blocks. */
    TextDecorator<A> makeSubblockDecorator();

    /** Return an annotation corresponding to adding colour, or null. */
    default A pushColour(Colour colour) {
        return null;
    }

    /** Pop the last colour pushed if we pushed one. */
    default boolean popColour() {
        return false;
    }

    /** Return an annotation corresponding to adding background colour, or null. */
    default A pushBgcolour(Colour colour) {
        return null;
    }

    /** Pop the last background colour pushed if we pushed one. */
    default boolean popBgcolour() {
        return false;
    }

    /** Return an annotation and rendering prefix for superscript text. */
    default DecoratedText<A> decorateSuperscriptStart() {
        return new DecoratedText<>("^{", defaultAnnotation());
    }

    /** Return a suffix for after a superscript. */
    default String decorateSuperscriptEnd() {
        return "}";
    }

    /**
     * Finish with a document, and return extra lines to add to the rendered
     * text: the footnotes for the given links.
     */
    default List<TaggedLine<A>> finalise(List<String> urls) {
        java.util.ArrayList<TaggedLine<A>> result = new java.util.ArrayList<>();
        for (int i = 0; i < urls.size(); i++) {
            result.add(TaggedLine.fromString("[" + (i + 1) + "]: " + urls.get(i),
                    defaultAnnotation()));
        }
        return result;
    }

    /** The default (empty) annotation of this decorator. */
    A defaultAnnotation();

    /** The default (empty) tag for the renderer's whitespace annotations. */
    default List<A> defaultTag() {
        return new java.util.ArrayList<>();
    }

    /** A rendering prefix and its annotation. */
    final class DecoratedText<A> {
        /** The text to add. */
        public final String text;
        /** The annotation for the added text. */
        public final A annotation;

        /** A decorated prefix. */
        public DecoratedText(String text, A annotation) {
            this.text = text;
            this.annotation = annotation;
        }
    }
}

// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

/**
 * A decorator which outputs plain UTF-8 text with no annotations. Markup is
 * rendered as text characters or footnotes.
 */
public final class PlainDecorator implements TextDecorator<Void> {
    /** Create a new PlainDecorator. */
    public PlainDecorator() {
    }

    @Override
    public DecoratedText<Void> decorateLinkStart(String url) {
        return new DecoratedText<>("[", null);
    }

    @Override
    public String decorateLinkEnd() {
        return "]";
    }

    @Override
    public DecoratedText<Void> decorateEmStart() {
        return new DecoratedText<>("", null);
    }

    @Override
    public String decorateEmEnd() {
        return "";
    }

    @Override
    public DecoratedText<Void> decorateStrongStart() {
        return new DecoratedText<>("", null);
    }

    @Override
    public String decorateStrongEnd() {
        return "";
    }

    @Override
    public DecoratedText<Void> decorateStrikeoutStart() {
        return new DecoratedText<>("", null);
    }

    @Override
    public String decorateStrikeoutEnd() {
        return "";
    }

    @Override
    public DecoratedText<Void> decorateCodeStart() {
        return new DecoratedText<>("", null);
    }

    @Override
    public String decorateCodeEnd() {
        return "";
    }

    @Override
    public Void decoratePreformatFirst() {
        return null;
    }

    @Override
    public Void decoratePreformatCont() {
        return null;
    }

    @Override
    public DecoratedText<Void> decorateImage(String src, String title) {
        return new DecoratedText<>("[" + title + "]", null);
    }

    @Override
    public String headerPrefix(long level) {
        return "#".repeat((int) level) + " ";
    }

    @Override
    public String quotePrefix() {
        return "> ";
    }

    @Override
    public String unorderedItemPrefix() {
        return "* ";
    }

    @Override
    public String orderedItemPrefix(long i) {
        return i + ". ";
    }

    @Override
    public TextDecorator<Void> makeSubblockDecorator() {
        return new PlainDecorator();
    }

    /** The plain decorator has no annotations. */
    public Void defaultAnnotation() {
        return null;
    }
}

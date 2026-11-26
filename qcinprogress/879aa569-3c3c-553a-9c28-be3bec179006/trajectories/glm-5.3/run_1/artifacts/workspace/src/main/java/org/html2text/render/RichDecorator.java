// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.render;

import org.html2text.Colour;

/** A decorator to generate rich text (styled) rather than pure text output. */
public final class RichDecorator implements TextDecorator<RichAnnotation> {
    /** Create a new RichDecorator with the default settings. */
    public RichDecorator() {
    }

    @Override
    public DecoratedText<RichAnnotation> decorateLinkStart(String url) {
        return new DecoratedText<>("", RichAnnotation.link(url));
    }

    @Override
    public String decorateLinkEnd() {
        return "";
    }

    @Override
    public DecoratedText<RichAnnotation> decorateEmStart() {
        return new DecoratedText<>("", RichAnnotation.EMPHASIS);
    }

    @Override
    public String decorateEmEnd() {
        return "";
    }

    @Override
    public DecoratedText<RichAnnotation> decorateStrongStart() {
        return new DecoratedText<>("", RichAnnotation.STRONG);
    }

    @Override
    public String decorateStrongEnd() {
        return "";
    }

    @Override
    public DecoratedText<RichAnnotation> decorateStrikeoutStart() {
        return new DecoratedText<>("", RichAnnotation.STRIKEOUT);
    }

    @Override
    public String decorateStrikeoutEnd() {
        return "";
    }

    @Override
    public DecoratedText<RichAnnotation> decorateCodeStart() {
        return new DecoratedText<>("", RichAnnotation.CODE);
    }

    @Override
    public String decorateCodeEnd() {
        return "";
    }

    @Override
    public RichAnnotation decoratePreformatFirst() {
        return RichAnnotation.preformat(false);
    }

    @Override
    public RichAnnotation decoratePreformatCont() {
        return RichAnnotation.preformat(true);
    }

    @Override
    public DecoratedText<RichAnnotation> decorateImage(String src, String title) {
        return new DecoratedText<>(title, RichAnnotation.image(src));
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
    public TextDecorator<RichAnnotation> makeSubblockDecorator() {
        return new RichDecorator();
    }

    @Override
    public RichAnnotation pushColour(Colour colour) {
        return RichAnnotation.colour(colour);
    }

    @Override
    public boolean popColour() {
        return true;
    }

    @Override
    public RichAnnotation pushBgcolour(Colour colour) {
        return RichAnnotation.bgColour(colour);
    }

    @Override
    public boolean popBgcolour() {
        return true;
    }


    /** The default annotation. */
    public RichAnnotation defaultAnnotation() {
        return RichAnnotation.DEFAULT;
    }
}

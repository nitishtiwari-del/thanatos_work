// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

/**
 * A decorator which outputs plain UTF-8 text with no annotations.
 *
 * <p>Markup is rendered as text characters or footnotes.
 */
public final class PlainDecorator implements TextDecorator {

    /** Creates a new plain decorator. */
    public PlainDecorator() {
    }

    @Override
    public Start decorateLinkStart(String url) {
        return new Start("[", Unit.INSTANCE);
    }

    @Override
    public String decorateLinkEnd() {
        return "]";
    }

    @Override
    public Start decorateEmStart() {
        return new Start("", Unit.INSTANCE);
    }

    @Override
    public String decorateEmEnd() {
        return "";
    }

    @Override
    public Start decorateStrongStart() {
        return new Start("", Unit.INSTANCE);
    }

    @Override
    public String decorateStrongEnd() {
        return "";
    }

    @Override
    public Start decorateStrikeoutStart() {
        return new Start("", Unit.INSTANCE);
    }

    @Override
    public String decorateStrikeoutEnd() {
        return "";
    }

    @Override
    public Start decorateCodeStart() {
        return new Start("", Unit.INSTANCE);
    }

    @Override
    public String decorateCodeEnd() {
        return "";
    }

    @Override
    public Annotation decoratePreformatFirst() {
        return Unit.INSTANCE;
    }

    @Override
    public Annotation decoratePreformatCont() {
        return Unit.INSTANCE;
    }

    @Override
    public Start decorateImage(String src, String title) {
        return new Start("[" + title + "]", Unit.INSTANCE);
    }

    @Override
    public String headerPrefix(long level) {
        return html2text.Usize.repeat("#", level) + " ";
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
    public String orderedItemPrefix(long index) {
        return index + ". ";
    }

    @Override
    public TextDecorator makeSubblockDecorator() {
        return new PlainDecorator();
    }

    @Override
    public Annotation defaultAnnotation() {
        return Unit.INSTANCE;
    }
}

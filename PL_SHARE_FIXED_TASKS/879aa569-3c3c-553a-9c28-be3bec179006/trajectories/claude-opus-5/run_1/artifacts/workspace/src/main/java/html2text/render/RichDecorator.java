// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import html2text.Colour;

/** A decorator which generates rich (styled) text rather than pure text output. */
public final class RichDecorator implements TextDecorator {

    /** Creates a new rich decorator with the default settings. */
    public RichDecorator() {
    }

    @Override
    public Start decorateLinkStart(String url) {
        return new Start("", new RichAnnotation.Link(url));
    }

    @Override
    public String decorateLinkEnd() {
        return "";
    }

    @Override
    public Start decorateEmStart() {
        return new Start("", RichAnnotation.Emphasis.INSTANCE);
    }

    @Override
    public String decorateEmEnd() {
        return "";
    }

    @Override
    public Start decorateStrongStart() {
        return new Start("", RichAnnotation.Strong.INSTANCE);
    }

    @Override
    public String decorateStrongEnd() {
        return "";
    }

    @Override
    public Start decorateStrikeoutStart() {
        return new Start("", RichAnnotation.Strikeout.INSTANCE);
    }

    @Override
    public String decorateStrikeoutEnd() {
        return "";
    }

    @Override
    public Start decorateCodeStart() {
        return new Start("", RichAnnotation.Code.INSTANCE);
    }

    @Override
    public String decorateCodeEnd() {
        return "";
    }

    @Override
    public Annotation decoratePreformatFirst() {
        return new RichAnnotation.Preformat(false);
    }

    @Override
    public Annotation decoratePreformatCont() {
        return new RichAnnotation.Preformat(true);
    }

    @Override
    public Start decorateImage(String src, String title) {
        return new Start(title, new RichAnnotation.Image(src));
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
        return new RichDecorator();
    }

    @Override
    public Annotation defaultAnnotation() {
        return RichAnnotation.Default.INSTANCE;
    }

    @Override
    public Annotation pushColour(Colour colour) {
        return new RichAnnotation.Fg(colour);
    }

    @Override
    public boolean popColour() {
        return true;
    }

    @Override
    public Annotation pushBgColour(Colour colour) {
        return new RichAnnotation.Bg(colour);
    }

    @Override
    public boolean popBgColour() {
        return true;
    }
}

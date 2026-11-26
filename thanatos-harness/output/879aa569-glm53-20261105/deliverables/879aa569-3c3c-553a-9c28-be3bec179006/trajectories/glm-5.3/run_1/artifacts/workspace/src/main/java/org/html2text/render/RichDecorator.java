package org.html2text.render;

import org.html2text.Colour;

/**
 * A decorator to generate rich text (styled) rather than pure text output.
 */
public final class RichDecorator implements TextDecorator<RichAnnotation> {
    /** A new rich decorator. */
    public RichDecorator() {
    }

    @Override
    public RichAnnotation defaultAnnotation() {
        return new RichAnnotation.Default();
    }

    @Override
    public Deco<RichAnnotation> decorateLinkStart(String url) {
        return new Deco<>("", new RichAnnotation.Link(url));
    }

    @Override
    public String decorateLinkEnd() {
        return "";
    }

    @Override
    public Deco<RichAnnotation> decorateEmStart() {
        return new Deco<>("", new RichAnnotation.Emphasis());
    }

    @Override
    public String decorateEmEnd() {
        return "";
    }

    @Override
    public Deco<RichAnnotation> decorateStrongStart() {
        return new Deco<>("", new RichAnnotation.Strong());
    }

    @Override
    public String decorateStrongEnd() {
        return "";
    }

    @Override
    public Deco<RichAnnotation> decorateStrikeoutStart() {
        return new Deco<>("", new RichAnnotation.Strikeout());
    }

    @Override
    public String decorateStrikeoutEnd() {
        return "";
    }

    @Override
    public Deco<RichAnnotation> decorateCodeStart() {
        return new Deco<>("", new RichAnnotation.Code());
    }

    @Override
    public String decorateCodeEnd() {
        return "";
    }

    @Override
    public RichAnnotation decoratePreformatFirst() {
        return new RichAnnotation.Preformat(false);
    }

    @Override
    public RichAnnotation decoratePreformatCont() {
        return new RichAnnotation.Preformat(true);
    }

    @Override
    public Deco<RichAnnotation> decorateImage(String src, String title) {
        return new Deco<>(title, new RichAnnotation.Image(src));
    }

    @Override
    public String headerPrefix(int level) {
        return "#".repeat(level) + " ";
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
        return this;
    }

    @Override
    public RichAnnotation pushColour(Colour colour) {
        return new RichAnnotation.Colour(colour);
    }

    @Override
    public boolean popColour() {
        return true;
    }

    @Override
    public RichAnnotation pushBgcolour(Colour colour) {
        return new RichAnnotation.BgColour(colour);
    }

    @Override
    public boolean popBgcolour() {
        return true;
    }
}

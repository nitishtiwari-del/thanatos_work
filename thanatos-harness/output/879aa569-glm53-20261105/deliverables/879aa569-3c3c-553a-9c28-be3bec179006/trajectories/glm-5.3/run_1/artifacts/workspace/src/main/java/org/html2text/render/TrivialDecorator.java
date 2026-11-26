package org.html2text.render;

/**
 * A decorator for use with a sub renderer which outputs plain UTF-8 text with
 * no annotations or markup, emitting only the literal text.
 */
public final class TrivialDecorator implements TextDecorator<Unit> {
    /** A new trivial decorator. */
    public TrivialDecorator() {
    }

    @Override
    public Unit defaultAnnotation() {
        return Unit.INSTANCE;
    }

    @Override
    public Deco<Unit> decorateLinkStart(String url) {
        return new Deco<>("", Unit.INSTANCE);
    }

    @Override
    public String decorateLinkEnd() {
        return "";
    }

    @Override
    public Deco<Unit> decorateEmStart() {
        return new Deco<>("", Unit.INSTANCE);
    }

    @Override
    public String decorateEmEnd() {
        return "";
    }

    @Override
    public Deco<Unit> decorateStrongStart() {
        return new Deco<>("", Unit.INSTANCE);
    }

    @Override
    public String decorateStrongEnd() {
        return "";
    }

    @Override
    public Deco<Unit> decorateStrikeoutStart() {
        return new Deco<>("", Unit.INSTANCE);
    }

    @Override
    public String decorateStrikeoutEnd() {
        return "";
    }

    @Override
    public Deco<Unit> decorateCodeStart() {
        return new Deco<>("", Unit.INSTANCE);
    }

    @Override
    public String decorateCodeEnd() {
        return "";
    }

    @Override
    public Unit decoratePreformatFirst() {
        return Unit.INSTANCE;
    }

    @Override
    public Unit decoratePreformatCont() {
        return Unit.INSTANCE;
    }

    @Override
    public Deco<Unit> decorateImage(String src, String title) {
        // FIXME: this should surely be the alt text, not the title text.
        return new Deco<>(title, Unit.INSTANCE);
    }

    @Override
    public String headerPrefix(int level) {
        return "";
    }

    @Override
    public String quotePrefix() {
        return "";
    }

    @Override
    public String unorderedItemPrefix() {
        return "";
    }

    @Override
    public String orderedItemPrefix(long i) {
        return "";
    }

    @Override
    public TextDecorator<Unit> makeSubblockDecorator() {
        return new TrivialDecorator();
    }
}

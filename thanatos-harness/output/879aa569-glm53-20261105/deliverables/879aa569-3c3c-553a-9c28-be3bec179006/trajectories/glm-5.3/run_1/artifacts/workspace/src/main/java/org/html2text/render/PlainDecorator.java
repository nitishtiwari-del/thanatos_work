package org.html2text.render;

/**
 * A decorator for plain text: markup is kept as literal text, such as the
 * markdown-like prefixes for headers and list items.
 */
public final class PlainDecorator implements TextDecorator<Unit> {
    /** A new plain decorator. */
    public PlainDecorator() {
    }

    @Override
    public Unit defaultAnnotation() {
        return Unit.INSTANCE;
    }

    @Override
    public Deco<Unit> decorateLinkStart(String url) {
        return new Deco<>("[", Unit.INSTANCE);
    }

    @Override
    public String decorateLinkEnd() {
        return "]";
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
        return new Deco<>("[" + title + "]", Unit.INSTANCE);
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
    public TextDecorator<Unit> makeSubblockDecorator() {
        return this;
    }
}

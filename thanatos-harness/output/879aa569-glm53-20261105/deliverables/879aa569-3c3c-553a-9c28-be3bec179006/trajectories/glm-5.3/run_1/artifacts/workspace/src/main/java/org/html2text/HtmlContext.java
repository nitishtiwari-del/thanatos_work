package org.html2text;

import org.html2text.css.StyleData;

/** Context used while building and rendering the tree. */
final class HtmlContext {
    StyleData styleData;
    boolean useDocCss;
    Integer maxWrapWidth;
    boolean padBlockWidth;
    boolean allowWidthOverflow;
    int minWrapWidth;
    boolean raw;
    boolean drawBorders;
    boolean fenceTables;
    boolean wrapLinks;
    boolean includeLinkFootnotes;
    boolean useUnicodeStrikeout;
    ImageRenderMode imageMode;

    /** The minimum width text is wrapped to by default. */
    static final int MIN_WIDTH = 3;

    /** An empty context with the default options. */
    static HtmlContext defaults() {
        HtmlContext out = new HtmlContext();
        out.styleData = new StyleData();
        out.useDocCss = false;
        out.maxWrapWidth = null;
        out.padBlockWidth = false;
        out.allowWidthOverflow = false;
        out.minWrapWidth = MIN_WIDTH;
        out.raw = false;
        out.drawBorders = true;
        out.fenceTables = false;
        out.wrapLinks = true;
        out.includeLinkFootnotes = false;
        out.useUnicodeStrikeout = true;
        out.imageMode = new ImageRenderMode.IgnoreEmpty();
        return out;
    }
}

// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import html2text.config.ImageRenderMode;
import html2text.css.StyleData;

/** The settings and style data used while a document is turned into a render tree. */
public final class HtmlContext {

    private StyleData styleData;
    private final boolean useDocCss;
    private final Long maxWrapWidth;
    private final boolean padBlockWidth;
    private final boolean allowWidthOverflow;
    private final long minWrapWidth;
    private final boolean raw;
    private final boolean drawBorders;
    private final boolean fenceTables;
    private final boolean wrapLinks;
    private final boolean includeLinkFootnotes;
    private final boolean useUnicodeStrikeout;
    private final ImageRenderMode imageMode;

    /**
     * Creates a context.
     *
     * @param styleData the stylesheets to apply
     * @param useDocCss whether the document's own CSS is used
     * @param maxWrapWidth the maximum text wrap width, or null
     * @param padBlockWidth whether lines are padded to the full width
     * @param allowWidthOverflow whether output may be wider than the given width
     * @param minWrapWidth the minimum width for text wrapping
     * @param raw whether table cells are rendered one after another
     * @param drawBorders whether table borders are drawn
     * @param fenceTables whether tables are wrapped in code fences
     * @param wrapLinks whether link footnotes are wrapped
     * @param includeLinkFootnotes whether footnotes are added for links
     * @param useUnicodeStrikeout whether struck out text uses combining characters
     * @param imageMode how images with no alt text are rendered
     */
    public HtmlContext(StyleData styleData, boolean useDocCss, Long maxWrapWidth,
            boolean padBlockWidth, boolean allowWidthOverflow, long minWrapWidth, boolean raw,
            boolean drawBorders, boolean fenceTables, boolean wrapLinks,
            boolean includeLinkFootnotes, boolean useUnicodeStrikeout,
            ImageRenderMode imageMode) {
        this.styleData = styleData;
        this.useDocCss = useDocCss;
        this.maxWrapWidth = maxWrapWidth;
        this.padBlockWidth = padBlockWidth;
        this.allowWidthOverflow = allowWidthOverflow;
        this.minWrapWidth = minWrapWidth;
        this.raw = raw;
        this.drawBorders = drawBorders;
        this.fenceTables = fenceTables;
        this.wrapLinks = wrapLinks;
        this.includeLinkFootnotes = includeLinkFootnotes;
        this.useUnicodeStrikeout = useUnicodeStrikeout;
        this.imageMode = imageMode;
    }

    /**
     * Returns the stylesheets to apply.
     *
     * @return the style data
     */
    public StyleData styleData() {
        return styleData;
    }

    /**
     * Replaces the stylesheets to apply.
     *
     * @param newStyleData the style data
     */
    public void setStyleData(StyleData newStyleData) {
        styleData = newStyleData;
    }

    /**
     * Returns whether the document's own CSS is used.
     *
     * @return true if document CSS is used
     */
    public boolean useDocCss() {
        return useDocCss;
    }

    /**
     * Returns the maximum text wrap width, or null.
     *
     * @return the wrap width or null
     */
    public Long maxWrapWidth() {
        return maxWrapWidth;
    }

    /**
     * Returns whether lines are padded to the full width.
     *
     * @return true if lines are padded
     */
    public boolean padBlockWidth() {
        return padBlockWidth;
    }

    /**
     * Returns whether output may be wider than the given width.
     *
     * @return true if overflow is allowed
     */
    public boolean allowWidthOverflow() {
        return allowWidthOverflow;
    }

    /**
     * Returns the minimum width for text wrapping.
     *
     * @return the minimum wrap width
     */
    public long minWrapWidth() {
        return minWrapWidth;
    }

    /**
     * Returns whether table cells are rendered one after another.
     *
     * @return true in raw mode
     */
    public boolean raw() {
        return raw;
    }

    /**
     * Returns whether table borders are drawn.
     *
     * @return true if borders are drawn
     */
    public boolean drawBorders() {
        return drawBorders;
    }

    /**
     * Returns whether tables are wrapped in code fences.
     *
     * @return true if tables are fenced
     */
    public boolean fenceTables() {
        return fenceTables;
    }

    /**
     * Returns whether link footnotes are wrapped.
     *
     * @return true if links are wrapped
     */
    public boolean wrapLinks() {
        return wrapLinks;
    }

    /**
     * Returns whether footnotes are added for links.
     *
     * @return true if footnotes are included
     */
    public boolean includeLinkFootnotes() {
        return includeLinkFootnotes;
    }

    /**
     * Returns whether struck out text uses combining characters.
     *
     * @return true if Unicode strikeout is used
     */
    public boolean useUnicodeStrikeout() {
        return useUnicodeStrikeout;
    }

    /**
     * Returns how images with no alt text are rendered.
     *
     * @return the image mode
     */
    public ImageRenderMode imageMode() {
        return imageMode;
    }
}

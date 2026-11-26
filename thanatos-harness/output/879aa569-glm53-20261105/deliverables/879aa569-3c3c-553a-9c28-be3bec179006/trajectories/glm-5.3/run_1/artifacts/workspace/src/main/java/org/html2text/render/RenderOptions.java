package org.html2text.render;

import org.html2text.ImageRenderMode;

/**
 * The options a renderer works with, from the configuration.
 */
public final class RenderOptions {
    /** The maximum text wrap width, or null for no maximum. */
    public Integer wrapWidth;
    /** Whether the output may be wider than the specified width. */
    public boolean allowWidthOverflow;
    /** Whether lines are always padded out to the full width. */
    public boolean padBlockWidth;
    /**
     * Raw extraction: text in table cells ends up rendered together; tables
     * are traversed as if they had a single column and every cell is its own
     * row.
     */
    public boolean raw;
    /** Whether table borders are drawn. */
    public boolean drawBorders;
    /** Whether tables are wrapped in code fences. */
    public boolean fenceTables;
    /** Whether links are wrapped as normal text. */
    public boolean wrapLinks;
    /** Whether footnotes are included for hyperlinks. */
    public boolean includeLinkFootnotes;
    /** Whether Unicode combining characters are used to strike out text. */
    public boolean useUnicodeStrikeout;
    /** How images with no alt text are handled. */
    public ImageRenderMode imgMode;

    /** The default options. */
    public static RenderOptions defaults() {
        RenderOptions out = new RenderOptions();
        out.wrapWidth = null;
        out.allowWidthOverflow = false;
        out.padBlockWidth = false;
        out.raw = false;
        out.drawBorders = true;
        out.fenceTables = false;
        out.wrapLinks = true;
        out.includeLinkFootnotes = false;
        out.useUnicodeStrikeout = true;
        out.imgMode = new ImageRenderMode.IgnoreEmpty();
        return out;
    }

    /** A copy of these options, as the original's {@code Clone} does it. */
    public RenderOptions copy() {
        RenderOptions out = new RenderOptions();
        out.wrapWidth = wrapWidth;
        out.allowWidthOverflow = allowWidthOverflow;
        out.padBlockWidth = padBlockWidth;
        out.raw = raw;
        out.drawBorders = drawBorders;
        out.fenceTables = fenceTables;
        out.wrapLinks = wrapLinks;
        out.includeLinkFootnotes = includeLinkFootnotes;
        out.useUnicodeStrikeout = useUnicodeStrikeout;
        out.imgMode = imgMode;
        return out;
    }
}

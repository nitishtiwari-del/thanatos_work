// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.render;

import html2text.config.ImageRenderMode;

/** The options a renderer works with. */
public final class RenderOptions {

    /**
     * The maximum text wrap width, or null.
     *
     * <p>If set, paragraphs of text will only be wrapped to that width or less, though the
     * overall width can be larger (for example for indented blocks or side by side table cells).
     */
    public Long wrapWidth;

    /** If true, allow the output to be wider than specified instead of failing. */
    public boolean allowWidthOverflow;

    /**
     * Whether to always pad lines out to the full width.
     *
     * <p>This may give a better output when the parent block has a background colour set.
     */
    public boolean padBlockWidth;

    /**
     * Raw extraction, which ensures text in table cells ends up rendered together.
     *
     * <p>Tables are traversed as if they had a single column and every cell were its own row.
     */
    public boolean raw;

    /** Whether to draw table borders. */
    public boolean drawBorders = true;

    /** Whether to wrap tables in code fences (triple backticks). */
    public boolean fenceTables;

    /** Whether to wrap links as normal text. */
    public boolean wrapLinks = true;

    /** Whether to include footnotes for hyperlinks. */
    public boolean includeLinkFootnotes;

    /** Whether to use Unicode combining characters for crossing text out. */
    public boolean useUnicodeStrikeout = true;

    /** How images with no alt text are rendered. */
    public ImageRenderMode imageMode = ImageRenderMode.ignoreEmpty();

    /** Creates options with the default settings. */
    public RenderOptions() {
    }

    /**
     * Returns a copy of these options.
     *
     * @return the copy
     */
    public RenderOptions copy() {
        RenderOptions result = new RenderOptions();
        result.wrapWidth = wrapWidth;
        result.allowWidthOverflow = allowWidthOverflow;
        result.padBlockWidth = padBlockWidth;
        result.raw = raw;
        result.drawBorders = drawBorders;
        result.fenceTables = fenceTables;
        result.wrapLinks = wrapLinks;
        result.includeLinkFootnotes = includeLinkFootnotes;
        result.useUnicodeStrikeout = useUnicodeStrikeout;
        result.imageMode = imageMode;
        return result;
    }
}

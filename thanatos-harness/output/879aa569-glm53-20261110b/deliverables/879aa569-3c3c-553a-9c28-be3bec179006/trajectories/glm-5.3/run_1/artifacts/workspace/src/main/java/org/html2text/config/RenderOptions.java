// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.config;

/** Options for one render, taken from the configuration. */
public final class RenderOptions {
    /** The maximum text wrap width, or null for the full width. */
    public Long wrapWidth;
    /** Whether to allow the output to be wider than specified. */
    public boolean allowWidthOverflow;
    /** Whether to always pad lines out to the full width. */
    public boolean padBlockWidth;
    /** Whether raw extraction mode is on. */
    public boolean raw;
    /** Whether to draw table borders. */
    public boolean drawBorders;
    /** Whether to wrap tables in code fences. */
    public boolean fenceTables;
    /** Whether to wrap links as normal text. */
    public boolean wrapLinks;
    /** Whether to include footnotes for hyperlinks. */
    public boolean includeLinkFootnotes;
    /** Whether to use Unicode combining characters to cross text out. */
    public boolean useUnicodeStrikeout;
    /** How images with no alt text are handled. */
    public ImageRenderMode imgMode;

    /** Copy these options. */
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
        result.imgMode = imgMode;
        return result;
    }
}

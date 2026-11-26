// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import org.html2text.css.StyleData;
import org.html2text.config.ImageRenderMode;

/** The configuration for one parse and render, as a mutable context. */
public final class HtmlContext {
    /** The default minimum wrap width. */
    public static final long MIN_WIDTH = 3;

    /** The stylesheets to apply. */
    public StyleData styleData = new StyleData();

    /** Take the stylesheets, leaving an empty one behind. */
    public StyleData takeStyleData() {
        StyleData result = styleData;
        styleData = new StyleData();
        return result;
    }
    /** Whether to use CSS from the document. */
    public boolean useDocCss;
    /** The maximum width to wrap text to, or null for the full width. */
    public Long maxWrapWidth;
    /** Whether to pad lines to the full render width. */
    public boolean padBlockWidth;
    /** Whether to allow output wider than the requested width. */
    public boolean allowWidthOverflow;
    /** The minimum width for text wrapping. */
    public long minWrapWidth;
    /** Whether raw extraction mode is on. */
    public boolean raw;
    /** Whether to draw table borders. */
    public boolean drawBorders;
    /** Whether to wrap tables in code fences. */
    public boolean fenceTables;
    /** Whether to wrap links. */
    public boolean wrapLinks;
    /** Whether to include footnotes for links. */
    public boolean includeLinkFootnotes;
    /** Whether to use Unicode combining characters to strike out text. */
    public boolean useUnicodeStrikeout;
    /** How images with no alt text are handled. */
    public ImageRenderMode imageMode;
}

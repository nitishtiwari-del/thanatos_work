// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.util.List;

/**
 * A cheap and cheerful estimate of the width of a block of content, used to
 * lay out tables and to size sub-blocks. Sizes are usize-like, matching the
 * original's wrapping arithmetic.
 */
public final class SizeEstimate {
    /** The estimated total size. */
    public long size;
    /** The narrowest possible width. */
    public long minWidth;
    /** The size of the prefix (e.g. quoting or list marker). */
    public long prefixSize;

    /** An empty estimate. */
    public SizeEstimate() {
    }

    /** An estimate with the given values. */
    public SizeEstimate(long size, long minWidth, long prefixSize) {
        this.size = size;
        this.minWidth = minWidth;
        this.prefixSize = prefixSize;
    }

    /** A copy of this estimate. */
    public SizeEstimate copy() {
        return new SizeEstimate(size, minWidth, prefixSize);
    }

    /** Combine two estimates stacked vertically: sum sizes, widest min width. */
    public SizeEstimate add(SizeEstimate other) {
        return new SizeEstimate(size + other.size,
                USize.max(minWidth, other.minWidth), 0);
    }

    /** Combine two estimates side by side: sizes and min widths add up. */
    public SizeEstimate addHor(SizeEstimate other) {
        return new SizeEstimate(size + other.size, minWidth + other.minWidth, 0);
    }

    /** Combine two estimates, taking the largest of each field. */
    public SizeEstimate max(SizeEstimate other) {
        return new SizeEstimate(
                USize.max(size, other.size), USize.max(minWidth, other.minWidth), 0);
    }

    /** Fold estimates stacked vertically, as the original's fold over add. */
    public static SizeEstimate foldVertical(List<SizeEstimate> estimates) {
        SizeEstimate result = new SizeEstimate();
        for (SizeEstimate estimate : estimates) {
            result = result.add(estimate);
        }
        return result;
    }
}

// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import html2text.Usize;

/**
 * An estimate of the size a node needs.
 *
 * @param size the rough overall size
 * @param minWidth the narrowest the node can be
 * @param prefixSize the size of the node's prefix; its use depends on the node type
 */
public record SizeEstimate(long size, long minWidth, long prefixSize) {

    /** An estimate of nothing at all. */
    public static final SizeEstimate ZERO = new SizeEstimate(0, 0, 0);

    /**
     * Combines two estimates into one, adding the sizes and taking the largest minimum width.
     *
     * @param other the estimate to add
     * @return the combined estimate
     */
    public SizeEstimate add(SizeEstimate other) {
        return new SizeEstimate(size + other.size, Usize.max(minWidth, other.minWidth), 0);
    }

    /**
     * Combines two estimates which need to be side by side, adding the minimum widths.
     *
     * @param other the estimate to add
     * @return the combined estimate
     */
    public SizeEstimate addHorizontal(SizeEstimate other) {
        return new SizeEstimate(size + other.size, minWidth + other.minWidth, 0);
    }

    /**
     * Combines two estimates by taking the maximum of each part.
     *
     * @param other the estimate to combine with
     * @return the combined estimate
     */
    public SizeEstimate max(SizeEstimate other) {
        return new SizeEstimate(Usize.max(size, other.size), Usize.max(minWidth, other.minWidth), 0);
    }

    /**
     * Returns this estimate with a different prefix size.
     *
     * @param newPrefixSize the prefix size
     * @return the new estimate
     */
    public SizeEstimate withPrefixSize(long newPrefixSize) {
        return new SizeEstimate(size, minWidth, newPrefixSize);
    }
}

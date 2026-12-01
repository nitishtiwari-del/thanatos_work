// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import java.util.ArrayList;
import java.util.List;

import html2text.css.ComputedStyle;

/** A cell of a table in the render tree. */
public final class RenderTableCell {

    private long colspan;
    private final long rowspan;
    private final List<RenderNode> content;
    private SizeEstimate sizeEstimate;
    /** The actual width to use. */
    private Long colWidth;
    /** The horizontal location of the cell. */
    private Long xPos;
    private final ComputedStyle style;
    private final boolean dummy;

    /**
     * Creates a cell.
     *
     * @param colspan how many columns the cell covers
     * @param rowspan how many rows the cell covers
     * @param content the content of the cell
     * @param style the style of the cell
     */
    public RenderTableCell(long colspan, long rowspan, List<RenderNode> content,
            ComputedStyle style) {
        this.colspan = colspan;
        this.rowspan = rowspan;
        this.content = content;
        this.style = style;
        this.dummy = false;
    }

    private RenderTableCell(long colspan) {
        this.colspan = colspan;
        this.rowspan = 1;
        this.content = new ArrayList<>();
        this.sizeEstimate = SizeEstimate.ZERO;
        this.style = new ComputedStyle();
        this.dummy = true;
    }

    /**
     * Makes a placeholder cell to cover for a cell above with a larger rowspan.
     *
     * @param colspan how many columns the cell covers
     * @return the placeholder cell
     */
    public static RenderTableCell dummy(long colspan) {
        return new RenderTableCell(colspan);
    }

    /**
     * Returns the estimated size of the cell, calculating it if necessary.
     *
     * @return the size estimate
     */
    public SizeEstimate sizeEstimate() {
        if (sizeEstimate == null) {
            SizeEstimate estimate = SizeEstimate.ZERO;
            for (RenderNode node : content) {
                estimate = estimate.add(node.sizeEstimate());
            }
            sizeEstimate = estimate;
        }
        return sizeEstimate;
    }

    /**
     * Returns how many columns the cell covers.
     *
     * @return the colspan
     */
    public long colspan() {
        return colspan;
    }

    /**
     * Sets how many columns the cell covers.
     *
     * @param newColspan the colspan
     */
    public void setColspan(long newColspan) {
        colspan = newColspan;
    }

    /**
     * Returns how many rows the cell covers.
     *
     * @return the rowspan
     */
    public long rowspan() {
        return rowspan;
    }

    /**
     * Returns the content of the cell.
     *
     * @return the content nodes
     */
    public List<RenderNode> content() {
        return content;
    }

    /**
     * Returns the width allocated to the cell, or null.
     *
     * @return the width or null
     */
    public Long colWidth() {
        return colWidth;
    }

    /**
     * Sets the width allocated to the cell.
     *
     * @param width the width
     */
    public void setColWidth(long width) {
        colWidth = width;
    }

    /**
     * Returns the horizontal position of the cell, or null.
     *
     * @return the position or null
     */
    public Long xPos() {
        return xPos;
    }

    /**
     * Sets the horizontal position of the cell.
     *
     * @param position the position
     */
    public void setXPos(long position) {
        xPos = position;
    }

    /**
     * Returns the style of the cell.
     *
     * @return the style
     */
    public ComputedStyle style() {
        return style;
    }

    /**
     * Returns whether this is a placeholder for a cell which spans into this row.
     *
     * @return true if the cell is a placeholder
     */
    public boolean isDummy() {
        return dummy;
    }
}

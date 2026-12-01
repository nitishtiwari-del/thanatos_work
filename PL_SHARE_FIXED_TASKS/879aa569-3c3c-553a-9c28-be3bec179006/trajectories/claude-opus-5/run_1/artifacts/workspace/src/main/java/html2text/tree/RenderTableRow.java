// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import java.util.ArrayList;
import java.util.List;

import html2text.Panic;
import html2text.Usize;
import html2text.css.ComputedStyle;

/** A row of a table in the render tree. */
public final class RenderTableRow {

    private List<RenderTableCell> cells;
    private List<Long> colSizes;
    private final ComputedStyle style;

    /**
     * Creates a row.
     *
     * @param cells the cells of the row
     * @param style the style of the row
     */
    public RenderTableRow(List<RenderTableCell> cells, ComputedStyle style) {
        this.cells = cells;
        this.style = style;
    }

    /**
     * Returns the cells of the row.
     *
     * @return the cells
     */
    public List<RenderTableCell> cells() {
        return cells;
    }

    /**
     * Replaces the cells of the row.
     *
     * @param newCells the new cells
     */
    public void setCells(List<RenderTableCell> newCells) {
        cells = newCells;
    }

    /**
     * Removes the cells from the row and returns them.
     *
     * @return the cells which were in the row
     */
    public List<RenderTableCell> drainCells() {
        List<RenderTableCell> result = cells;
        cells = new ArrayList<>();
        return result;
    }

    /**
     * Returns the style of the row.
     *
     * @return the style
     */
    public ComputedStyle style() {
        return style;
    }

    /**
     * Sets the widths of the columns of the table.
     *
     * @param sizes the column widths
     */
    public void setColSizes(List<Long> sizes) {
        colSizes = sizes;
    }

    /**
     * Counts the number of cells in the row, taking colspan into account.
     *
     * @return the number of columns covered
     */
    public long numCells() {
        long result = 0;
        for (RenderTableCell cell : cells) {
            result += Usize.max(cell.colspan(), 1);
        }
        return result;
    }

    /**
     * Returns the cells as render nodes, annotated with their widths.
     *
     * <p>Cells with no width allocated are skipped.
     *
     * @param vertical whether the cells are drawn vertically instead of side by side
     * @return the cells as nodes
     */
    public List<RenderNode> intoCells(boolean vertical) {
        List<RenderNode> result = new ArrayList<>();
        long columnNumber = 0;
        if (colSizes == null) {
            throw Panic.unwrapNone();
        }
        long xPos = 0;
        for (RenderTableCell cell : cells) {
            long colspan = cell.colspan();
            long colWidth;
            if (vertical) {
                colWidth = columnAt(columnNumber);
            } else {
                long end = columnNumber + colspan;
                if (Usize.gt(end, colSizes.size())) {
                    throw new Panic("range end index " + Long.toUnsignedString(end)
                            + " out of range for slice of length " + colSizes.size());
                }
                colWidth = 0;
                for (long index = columnNumber; Usize.lt(index, end); index++) {
                    colWidth += columnAt(index);
                }
            }
            // Skip any zero width columns.
            if (Usize.gt(colWidth, 0)) {
                long thisColWidth = colWidth + cell.colspan() - 1;
                cell.setColWidth(thisColWidth);
                cell.setXPos(xPos);
                xPos += thisColWidth + 1;
                result.add(RenderNode.styled(new RenderNodeInfo.TableCell(cell),
                        cell.style().copy()));
            }
            columnNumber += colspan;
        }
        return result;
    }

    private long columnAt(long index) {
        if (Usize.ge(index, colSizes.size())) {
            throw Panic.indexOutOfBounds(colSizes.size(), index);
        }
        return colSizes.get(Usize.toIndex(index));
    }
}

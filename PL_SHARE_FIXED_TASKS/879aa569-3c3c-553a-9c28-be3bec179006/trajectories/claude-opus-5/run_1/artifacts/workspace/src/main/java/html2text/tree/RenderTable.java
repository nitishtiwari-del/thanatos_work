// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.tree;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.TreeSet;

import html2text.Panic;
import html2text.Usize;
import html2text.css.ComputedStyle;

/** A table in the render tree, with the metadata needed to lay it out. */
public final class RenderTable {

    private final List<RenderTableRow> rows;
    private final long numColumns;
    private SizeEstimate sizeEstimate;

    /**
     * Creates a table with the given rows.
     *
     * <p>A vector sized by the column count is wanted later on, but occasionally something like
     * {@code colspan="1000000000"} turns up; this is handled by remapping the column ids to the
     * smallest values possible.  Tables with no explicit colspan are unchanged, but if there are
     * several columns each covered by a single cell on every row, they are collapsed into a
     * single column.  For example
     *
     * <pre>
     *    &lt;td&gt;&lt;td colspan=1000&gt;&lt;td&gt;
     *    &lt;td colspan=1000&gt;&lt;td&gt;&lt;td&gt;
     * </pre>
     *
     * <p>becomes the equivalent
     *
     * <pre>
     *    &lt;td&gt;&lt;td colspan=2&gt;&lt;td&gt;
     *    &lt;td colspan=2&gt;&lt;td&gt;&lt;td&gt;
     * </pre>
     *
     * @param rows the rows of the table
     */
    public RenderTable(List<RenderTableRow> rows) {
        this.rows = rows;

        // This will include 0 and the index after the last colspan.
        TreeSet<Long> colPositions = new TreeSet<>(Long::compareUnsigned);
        // Cells which have a rowspan > 1 from previous rows, as (rows left, column position,
        // colspan).  Before each row the overhangs are in reverse order so that they can be
        // popped off.
        List<long[]> overhangCells = new ArrayList<>();
        List<long[]> nextOverhangCells = new ArrayList<>();
        colPositions.add(0L);
        for (RenderTableRow row : rows) {
            long col = 0;
            List<RenderTableCell> newCells = new ArrayList<>();

            for (RenderTableCell cell : row.drainCells()) {
                while (!overhangCells.isEmpty()) {
                    long[] hanging = overhangCells.get(overhangCells.size() - 1);
                    if (Usize.le(hanging[1], col)) {
                        newCells.add(RenderTableCell.dummy(hanging[2]));
                        col += hanging[2];
                        colPositions.add(col);
                        overhangCells.remove(overhangCells.size() - 1);
                        if (Usize.gt(hanging[0], 1)) {
                            nextOverhangCells.add(new long[] {hanging[0] - 1, hanging[1], hanging[2]});
                        }
                    } else {
                        break;
                    }
                }
                if (Usize.gt(cell.rowspan(), 1)) {
                    nextOverhangCells.add(
                            new long[] {cell.rowspan() - 1, col, cell.colspan()});
                }
                col += cell.colspan();
                colPositions.add(col);
                newCells.add(cell);
            }
            // Handle remaining overhanging cells.
            while (!overhangCells.isEmpty()) {
                long[] hanging = overhangCells.remove(overhangCells.size() - 1);
                newCells.add(RenderTableCell.dummy(hanging[2]));
                col += hanging[2];
                colPositions.add(col);
                if (Usize.gt(hanging[0], 1)) {
                    nextOverhangCells.add(new long[] {hanging[0] - 1, hanging[1], hanging[2]});
                }
            }

            row.setCells(newCells);
            overhangCells = nextOverhangCells;
            nextOverhangCells = new ArrayList<>();
            java.util.Collections.reverse(overhangCells);
        }
        // Add new rows for any overhanging cells below the bottom.
        while (!overhangCells.isEmpty()) {
            List<RenderTableCell> newCells = new ArrayList<>();

            // Once we're past the end of the main rows, overhang rows can be coalesced.
            long rowIncrement = overhangCells.get(0)[0];
            for (long[] cell : overhangCells) {
                rowIncrement = Usize.min(rowIncrement, cell[0]);
            }

            while (!overhangCells.isEmpty()) {
                long[] hanging = overhangCells.remove(overhangCells.size() - 1);
                newCells.add(RenderTableCell.dummy(hanging[2]));
                if (Usize.gt(hanging[0], rowIncrement)) {
                    nextOverhangCells.add(
                            new long[] {hanging[0] - rowIncrement, hanging[1], hanging[2]});
                }
            }

            rows.add(new RenderTableRow(newCells, new ComputedStyle()));
            overhangCells = nextOverhangCells;
            nextOverhangCells = new ArrayList<>();
            java.util.Collections.reverse(overhangCells);
        }

        Map<Long, Long> colMap = new HashMap<>();
        long index = 0;
        for (Long position : colPositions) {
            colMap.put(position, index);
            index++;
        }

        for (RenderTableRow row : rows) {
            long position = 0;
            long mappedPosition = 0;
            for (RenderTableCell cell : row.cells()) {
                long nextPosition = position + Usize.max(cell.colspan(), 1);
                Long nextMappedPosition = colMap.get(nextPosition);
                if (nextMappedPosition == null) {
                    throw Panic.unwrapNone();
                }
                cell.setColspan(nextMappedPosition - mappedPosition);
                position = nextPosition;
                mappedPosition = nextMappedPosition;
            }
        }

        long columns = 0;
        for (RenderTableRow row : rows) {
            columns = Usize.max(columns, row.numCells());
        }
        this.numColumns = columns;
    }

    /**
     * Returns the rows of the table.
     *
     * @return the rows
     */
    public List<RenderTableRow> rows() {
        return rows;
    }

    /**
     * Returns how many columns the table has.
     *
     * @return the number of columns
     */
    public long numColumns() {
        return numColumns;
    }

    /**
     * Returns the rows as render nodes which know the column sizes required.
     *
     * @param colSizes the width of each column
     * @param vertical whether the cells are drawn vertically instead of side by side
     * @return the rows as nodes
     */
    public List<RenderNode> intoRows(List<Long> colSizes, boolean vertical) {
        List<RenderNode> result = new ArrayList<>();
        for (RenderTableRow row : rows) {
            row.setColSizes(new ArrayList<>(colSizes));
            result.add(RenderNode.styled(new RenderNodeInfo.TableRow(row, vertical),
                    row.style().copy()));
        }
        return result;
    }

    /**
     * Returns the estimated size of the table, calculating it if necessary.
     *
     * @param context the context the document is rendered in
     * @return the size estimate
     */
    public SizeEstimate calcSizeEstimate(HtmlContext context) {
        if (numColumns == 0) {
            sizeEstimate = SizeEstimate.ZERO;
            return sizeEstimate;
        }
        int columns = Usize.toIndex(numColumns);
        long[] sizes = new long[columns];
        long[] minWidths = new long[columns];

        // For now, a simple estimate based on adding up sub-parts.
        for (RenderTableRow row : rows) {
            long columnNumber = 0;
            for (RenderTableCell cell : row.cells()) {
                SizeEstimate cellSize = cell.sizeEstimate();
                for (long offset = 0; Usize.lt(offset, cell.colspan()); offset++) {
                    int index = Usize.toIndex(columnNumber + offset);
                    if (index >= columns) {
                        throw Panic.indexOutOfBounds(columns, columnNumber + offset);
                    }
                    sizes[index] += Usize.div(cellSize.size(), cell.colspan());
                    minWidths[index] = Usize.max(minWidths[index],
                            Usize.div(cellSize.minWidth(), cell.colspan()));
                }
                columnNumber += cell.colspan();
            }
        }
        long size = 0;
        long minWidth = 0;
        for (int i = 0; i < columns; i++) {
            size += sizes[i];
            minWidth += minWidths[i];
        }
        size += Usize.saturatingSub(numColumns, 1);
        minWidth += numColumns - 1;
        sizeEstimate = new SizeEstimate(size, minWidth, 0);
        return sizeEstimate;
    }

    /**
     * Returns the size estimate of the table if it has been calculated.
     *
     * @return the size estimate, or null
     */
    public SizeEstimate sizeEstimate() {
        return sizeEstimate;
    }
}

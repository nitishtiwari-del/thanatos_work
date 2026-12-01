// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.TreeSet;

/** A representation of a table in the render tree, with metadata. */
public final class RenderTable {
    /** The rows of the table. */
    public final List<Row> rows;
    /** The number of columns. */
    public final long numColumns;
    /** A memoised size estimate for the whole table. */
    private SizeEstimate sizeEstimate;

    /** A table with the given rows. */
    public RenderTable(List<Row> rows) {
        // We later on want to allocate a vector sized by the column count,
        // but occasionally we see something like colspan="1000000000". We
        // handle this by remapping the column ids to the smallest values
        // possible.
        //
        // Tables with no explicit colspan will be unchanged, but if there
        // are multiple columns each covered by a single <td> on every row,
        // they will be collapsed into a single column.
        //
        // This will include 0 and the index after the last colspan.
        TreeSet<Long> colPositions = new TreeSet<>();
        // Cells which have a rowspan > 1 from previous rows.
        // Each element is (rows_left, colpos, colspan); before each row the
        // overhangs are in reverse order so that they can be popped off.
        List<long[]> overhangCells = new ArrayList<>();
        List<long[]> nextOverhangCells = new ArrayList<>();
        colPositions.add(0L);
        for (Row row : rows) {
            long col = 0;
            List<Cell> newCells = new ArrayList<>();
            for (Cell cell : row.cells) {
                while (!overhangCells.isEmpty()) {
                    long[] hanging = overhangCells.get(overhangCells.size() - 1);
                    if (hanging[1] <= col) {
                        newCells.add(Cell.dummy(hanging[2]));
                        col += hanging[2];
                        colPositions.add(col);
                        overhangCells.remove(overhangCells.size() - 1);
                        if (hanging[0] > 1) {
                            hanging[0] -= 1;
                            nextOverhangCells.add(hanging);
                        }
                    } else {
                        break;
                    }
                }
                if (cell.rowspan > 1) {
                    nextOverhangCells.add(new long[] {cell.rowspan - 1, col, cell.colspan});
                }
                col += cell.colspan;
                colPositions.add(col);
                newCells.add(cell);
            }
            // Handle remaining overhanging cells.
            while (!overhangCells.isEmpty()) {
                long[] hanging = overhangCells.remove(overhangCells.size() - 1);
                newCells.add(Cell.dummy(hanging[2]));
                col += hanging[2];
                colPositions.add(col);
                if (hanging[0] > 1) {
                    hanging[0] -= 1;
                    nextOverhangCells.add(hanging);
                }
            }
            row.cells = newCells;
            overhangCells = nextOverhangCells;
            nextOverhangCells = new ArrayList<>();
            Collections.reverse(overhangCells);
        }
        // Add new rows for any overhanging cells below the bottom.
        while (!overhangCells.isEmpty()) {
            List<Cell> newCells = new ArrayList<>();
            // Once we're past the end of the main rows, we can coalesce
            // overhang rows.
            long rowIncrement = Long.MAX_VALUE;
            for (long[] cell : overhangCells) {
                rowIncrement = Long.min(rowIncrement, cell[0]);
            }
            while (!overhangCells.isEmpty()) {
                long[] hanging = overhangCells.remove(overhangCells.size() - 1);
                newCells.add(Cell.dummy(hanging[2]));
                if (hanging[0] > rowIncrement) {
                    hanging[0] -= rowIncrement;
                    nextOverhangCells.add(hanging);
                }
            }
            rows.add(new Row(newCells, new ComputedStyle()));
            overhangCells = nextOverhangCells;
            nextOverhangCells = new ArrayList<>();
            Collections.reverse(overhangCells);
        }

        // Map the column positions onto 0..n, in order.
        List<Long> positions = new ArrayList<>(colPositions);
        for (Row row : rows) {
            long pos = 0;
            long mappedPos = 0;
            for (Cell cell : row.cells) {
                long nextpos = pos + Long.max(cell.colspan, 1);
                int idx = positions.indexOf(nextpos);
                if (idx < 0) {
                    throw RustPanic.of("called `Option::unwrap()` on a `None` value");
                }
                long nextMappedPos = idx;
                cell.colspan = nextMappedPos - mappedPos;
                pos = nextpos;
                mappedPos = nextMappedPos;
            }
        }

        long numColumns = 0;
        for (Row row : rows) {
            numColumns = Long.max(numColumns, row.numCells());
        }
        this.rows = rows;
        this.numColumns = numColumns;
    }

    /** The rows of the table. */
    public List<Row> rows() {
        return rows;
    }

    /**
     * Consume this table and return the rows as render nodes, each knowing
     * the column sizes it needs.
     */
    public List<RenderNode> intoRows(List<Long> colSizes, boolean vert) {
        List<RenderNode> result = new ArrayList<>();
        for (Row row : rows) {
            row.colSizes = new ArrayList<>(colSizes);
            result.add(RenderNode.tableRow(row, vert, row.style.clone()));
        }
        return result;
    }

    /** Calculate (or return) the size estimate of the table. */
    public SizeEstimate calcSizeEstimate(HtmlContext context) {
        if (numColumns == 0) {
            SizeEstimate result = new SizeEstimate(0, 0, 0);
            sizeEstimate = result;
            return result;
        }
        List<SizeEstimate> sizes = new ArrayList<>();
        for (long i = 0; i < numColumns; i++) {
            sizes.add(new SizeEstimate());
        }
        // For now, a simple estimate based on adding up sub-parts.
        for (Row row : rows) {
            long colno = 0;
            for (Cell cell : row.cells) {
                SizeEstimate cellsize = cell.getSizeEstimate();
                for (long colnum = 0; colnum < cell.colspan; colnum++) {
                    SizeEstimate col = sizes.get((int) (colno + colnum));
                    col.size += div(cellsize.size, cell.colspan);
                    col.minWidth = USize.max(col.minWidth,
                            div(cellsize.minWidth, cell.colspan));
                }
                colno += cell.colspan;
            }
        }
        long size = 0;
        for (SizeEstimate s : sizes) {
            size += s.size;
        }
        size += Long.max(numColumns - 1, 0);
        long minWidth = 0;
        for (SizeEstimate s : sizes) {
            minWidth += s.minWidth;
        }
        minWidth += numColumns - 1;
        SizeEstimate result = new SizeEstimate(size, minWidth, 0);
        sizeEstimate = result;
        return result;
    }

    /** Divide as Rust does, panicking on a zero divisor. */
    static long div(long value, long divisor) {
        if (divisor == 0) {
            throw RustPanic.of("attempt to divide by zero");
        }
        return value / divisor;
    }

    /** A row of a table. */
    public static final class Row {
        /** The cells of the row. */
        public List<Cell> cells;
        /** The column sizes, set when the table is laid out. */
        public List<Long> colSizes;
        /** The row's style. */
        public ComputedStyle style;

        /** A row with the given cells and style. */
        public Row(List<Cell> cells, ComputedStyle style) {
            this.cells = cells;
            this.style = style;
        }

        /** The number of columns the row covers, taking colspan into account. */
        public long numCells() {
            long result = 0;
            for (Cell cell : cells) {
                result += Long.max(cell.colspan, 1);
            }
            return result;
        }

        /**
         * Return the cells as render nodes, annotated with their widths.
         * Cells with no width allocated are skipped.
         */
        public List<RenderNode> intoCells(boolean vertical) {
            List<RenderNode> result = new ArrayList<>();
            long colno = 0;
            long xPos = 0;
            for (Cell cell : cells) {
                long colspan = cell.colspan;
                long colWidth;
                if (vertical) {
                    colWidth = colSizes.get((int) colno);
                } else {
                    long total = 0;
                    for (long i = colno; i < colno + cell.colspan; i++) {
                        total += colSizes.get((int) i);
                    }
                    colWidth = total;
                }
                // Skip any zero-width columns.
                if (colWidth > 0) {
                    long thisColWidth = colWidth + cell.colspan - 1;
                    cell.colWidth = thisColWidth;
                    cell.xPos = xPos;
                    xPos += thisColWidth + 1;
                    result.add(RenderNode.tableCell(cell, cell.style.clone()));
                }
                colno += colspan;
            }
            return result;
        }
    }

    /** A cell of a table. */
    public static final class Cell {
        /** How many columns the cell spans. */
        public long colspan;
        /** How many rows the cell spans. */
        public long rowspan;
        /** The cell's content. */
        public List<RenderNode> content;
        /** A memoised size estimate for the cell. */
        private SizeEstimate sizeEstimate;
        /** The actual width to use, or null. */
        public Long colWidth;
        /** The X location, or null. */
        public Long xPos;
        /** The cell's style. */
        public ComputedStyle style;
        /** Whether this is a placeholder for a cell above with a larger rowspan. */
        public final boolean isDummy;

        /** A cell with the given properties. */
        public Cell(long colspan, long rowspan, List<RenderNode> content,
                ComputedStyle style, boolean isDummy) {
            this.colspan = colspan;
            this.rowspan = rowspan;
            this.content = content;
            this.style = style;
            this.isDummy = isDummy;
        }

        /** Make a placeholder cell to cover for a cell above with a larger rowspan. */
        public static Cell dummy(long colspan) {
            Cell cell = new Cell(colspan, 1, new ArrayList<>(), new ComputedStyle(), true);
            cell.sizeEstimate = new SizeEstimate();
            return cell;
        }

        /** Calculate (or return) the estimate size of the cell. */
        public SizeEstimate getSizeEstimate() {
            if (sizeEstimate != null) {
                return sizeEstimate;
            }
            SizeEstimate size = new SizeEstimate();
            for (RenderNode node : content) {
                size = size.add(node.getSizeEstimate());
            }
            sizeEstimate = size;
            return size;
        }
    }
}

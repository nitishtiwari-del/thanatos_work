package io.github.harmonica;

/**
 * A point containing the X, Y, Z coordinates of the point on a plane.
 *
 * <p>Like the Go struct it was ported from, a point is a mutable value that is
 * copied rather than shared: {@link #copy()} hands out an independent equal
 * point, and two points are equal when all three of their coordinates are.
 */
public final class Point {

    /** The X coordinate. */
    public double x;

    /** The Y coordinate. */
    public double y;

    /** The Z coordinate. */
    public double z;

    /**
     * Creates a point at the given coordinates.
     *
     * @param x the X coordinate
     * @param y the Y coordinate
     * @param z the Z coordinate
     */
    public Point(double x, double y, double z) {
        this.x = x;
        this.y = y;
        this.z = z;
    }

    /**
     * Returns an independent copy of this point.
     *
     * @return a new point with the same coordinates
     */
    public Point copy() {
        return new Point(x, y, z);
    }

    @Override
    public boolean equals(Object other) {
        if (!(other instanceof Point)) {
            return false;
        }
        Point that = (Point) other;
        return x == that.x && y == that.y && z == that.z;
    }

    @Override
    public int hashCode() {
        return Values.hash(x, y, z);
    }

    @Override
    public String toString() {
        return Values.text(x, y, z);
    }
}

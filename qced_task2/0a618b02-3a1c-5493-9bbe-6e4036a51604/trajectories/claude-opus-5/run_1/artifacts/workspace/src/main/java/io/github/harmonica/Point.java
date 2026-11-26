package io.github.harmonica;

/**
 * Point represents a point containing the x, y, z coordinates of the point on a plane.
 *
 * <p>Like the Go struct it was ported from, a point is a plain, mutable carrier of three
 * coordinates with value semantics: points are compared and copied by their coordinates.
 */
public final class Point {

    /** The x coordinate. */
    public double x;

    /** The y coordinate. */
    public double y;

    /** The z coordinate. */
    public double z;

    /**
     * Creates a new point.
     *
     * @param x the x coordinate
     * @param y the y coordinate
     * @param z the z coordinate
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

    /**
     * Compares this point with another value the way Go compares two {@code Point} struct values
     * with {@code ==}: coordinate by coordinate, so a point holding a NaN coordinate never equals
     * anything, and {@code -0.0} equals {@code 0.0}.
     *
     * @param other the value to compare with
     * @return whether {@code other} is a point with equal coordinates
     */
    @Override
    public boolean equals(Object other) {
        if (!(other instanceof Point that)) {
            return false;
        }
        return x == that.x && y == that.y && z == that.z;
    }

    @Override
    public int hashCode() {
        return 31 * (31 * hash(x) + hash(y)) + hash(z);
    }

    /**
     * Returns the text form Go prints for the corresponding {@code Point} struct value.
     *
     * @return the coordinates in braces, for instance {@code {1 2.5 -3}}
     */
    @Override
    public String toString() {
        return "{" + GoFloat.toString(x) + " " + GoFloat.toString(y) + " " + GoFloat.toString(z) + "}";
    }

    /** Hashes a coordinate so that the two zeros, which are equal, hash alike. */
    private static int hash(double value) {
        return Double.hashCode(value == 0.0 ? 0.0 : value);
    }
}

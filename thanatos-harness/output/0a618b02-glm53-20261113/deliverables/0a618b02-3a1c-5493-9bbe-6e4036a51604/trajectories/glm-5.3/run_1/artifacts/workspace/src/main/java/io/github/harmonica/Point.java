package io.github.harmonica;

/**
 * A point containing the x, y, z coordinates of the point on a plane.
 *
 * <p>Points have value semantics: they can be freely copied and compared like
 * plain values. Two points are equal exactly when their components are equal
 * by IEEE 754 comparison, so positive and negative zero are equal while
 * {@code NaN} is never equal to anything, not even to itself.
 */
public final class Point {

    /** The x coordinate. */
    public double x;

    /** The y coordinate. */
    public double y;

    /** The z coordinate. */
    public double z;

    /** Creates a point with the given coordinates. */
    public Point(double x, double y, double z) {
        this.x = x;
        this.y = y;
        this.z = z;
    }

    /** Returns an independent copy of this point. */
    public Point copy() {
        return new Point(x, y, z);
    }

    @Override
    public boolean equals(Object other) {
        if (!(other instanceof Point)) {
            return false;
        }
        Point point = (Point) other;
        return x == point.x && y == point.y && z == point.z;
    }

    @Override
    public int hashCode() {
        long bits = Double.doubleToLongBits(normalizedZero(x));
        int result = (int) (bits ^ (bits >>> 32));
        bits = Double.doubleToLongBits(normalizedZero(y));
        result = 31 * result + (int) (bits ^ (bits >>> 32));
        bits = Double.doubleToLongBits(normalizedZero(z));
        return 31 * result + (int) (bits ^ (bits >>> 32));
    }

    /**
     * Positive and negative zero are equal, so they must also have equal hash
     * codes.
     */
    private static double normalizedZero(double value) {
        return value == 0.0 ? 0.0 : value;
    }

    @Override
    public String toString() {
        return "{" + GoFormat.format(x) + " " + GoFormat.format(y) + " " + GoFormat.format(z) + "}";
    }
}

package io.github.harmonica;

/**
 * A vector carrying a magnitude and a direction, represented as a point from
 * the origin {@code (0, 0, 0)}: the magnitude is the euclidean distance from
 * the origin and the direction is the direction to the point from the origin.
 *
 * <p>Vectors have value semantics: they can be freely copied and compared like
 * plain values. Two vectors are equal exactly when their components are equal
 * by IEEE 754 comparison, so positive and negative zero are equal while
 * {@code NaN} is never equal to anything, not even to itself.
 */
public final class Vector {

    /** The x component. */
    public double x;

    /** The y component. */
    public double y;

    /** The z component. */
    public double z;

    /** Creates a vector with the given components. */
    public Vector(double x, double y, double z) {
        this.x = x;
        this.y = y;
        this.z = z;
    }

    /** Returns an independent copy of this vector. */
    public Vector copy() {
        return new Vector(x, y, z);
    }

    @Override
    public boolean equals(Object other) {
        if (!(other instanceof Vector)) {
            return false;
        }
        Vector vector = (Vector) other;
        return x == vector.x && y == vector.y && z == vector.z;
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

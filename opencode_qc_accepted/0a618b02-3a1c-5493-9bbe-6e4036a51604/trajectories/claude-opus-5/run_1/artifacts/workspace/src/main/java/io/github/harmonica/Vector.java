package io.github.harmonica;

/**
 * A vector carrying a magnitude and a direction. We represent the vector as a
 * point from the origin (0, 0) where the magnitude is the euclidean distance
 * from the origin and the direction is the direction to the point from the
 * origin.
 *
 * <p>Like the Go struct it was ported from, a vector is a mutable value that is
 * copied rather than shared: {@link #copy()} hands out an independent equal
 * vector, and two vectors are equal when all three of their components are.
 */
public final class Vector {

    /** The X component. */
    public double x;

    /** The Y component. */
    public double y;

    /** The Z component. */
    public double z;

    /**
     * Creates a vector with the given components.
     *
     * @param x the X component
     * @param y the Y component
     * @param z the Z component
     */
    public Vector(double x, double y, double z) {
        this.x = x;
        this.y = y;
        this.z = z;
    }

    /**
     * Returns an independent copy of this vector.
     *
     * @return a new vector with the same components
     */
    public Vector copy() {
        return new Vector(x, y, z);
    }

    @Override
    public boolean equals(Object other) {
        if (!(other instanceof Vector)) {
            return false;
        }
        Vector that = (Vector) other;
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

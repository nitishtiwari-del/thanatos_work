package io.github.harmonica;

/**
 * Vector represents a vector carrying a magnitude and a direction. We represent the vector as a
 * point from the origin (0, 0) where the magnitude is the euclidean distance from the origin and
 * the direction is the direction to the point from the origin.
 *
 * <p>Like the Go struct it was ported from, a vector is a plain, mutable carrier of three
 * components with value semantics: vectors are compared and copied by their components, and a
 * vector never equals a {@link Point}.
 */
public final class Vector {

    /** The x component. */
    public double x;

    /** The y component. */
    public double y;

    /** The z component. */
    public double z;

    /**
     * Creates a new vector.
     *
     * @param x the x component
     * @param y the y component
     * @param z the z component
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

    /**
     * Compares this vector with another value the way Go compares two {@code Vector} struct values
     * with {@code ==}: component by component, so a vector holding a NaN component never equals
     * anything, and {@code -0.0} equals {@code 0.0}.
     *
     * @param other the value to compare with
     * @return whether {@code other} is a vector with equal components
     */
    @Override
    public boolean equals(Object other) {
        if (!(other instanceof Vector that)) {
            return false;
        }
        return x == that.x && y == that.y && z == that.z;
    }

    @Override
    public int hashCode() {
        return 31 * (31 * hash(x) + hash(y)) + hash(z);
    }

    /**
     * Returns the text form Go prints for the corresponding {@code Vector} struct value.
     *
     * @return the components in braces, for instance {@code {0 9.81 0}}
     */
    @Override
    public String toString() {
        return "{" + GoFloat.toString(x) + " " + GoFloat.toString(y) + " " + GoFloat.toString(z) + "}";
    }

    /** Hashes a component so that the two zeros, which are equal, hash alike. */
    private static int hash(double value) {
        return Double.hashCode(value == 0.0 ? 0.0 : value);
    }
}

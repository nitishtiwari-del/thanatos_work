package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;

import org.junit.jupiter.api.Test;

/**
 * Tests {@code equals}, {@code hashCode} and {@code copy} against the value
 * semantics of the original's structs: equality is Go's {@code ==} on struct
 * values, so 0.0 equals -0.0 while NaN equals nothing, not even the same
 * object; equal values have equal hash codes; and a point never equals a
 * vector or null.
 */
class EqualityHashTest {

    private static final double NAN = Double.NaN;
    private static final double P0 = 0.0;
    private static final double N0 = -0.0;

    private static Point point(double x, double y, double z) {
        return new Point(x, y, z);
    }

    private static Vector vector(double x, double y, double z) {
        return new Vector(x, y, z);
    }

    @Test
    void testEqualPoints() {
        assertEquals(point(1, 2, 3), point(1, 2, 3), "identical values must be equal");
        assertEquals(point(1, 2, 3), new Point(1, 2, 3).copy(), "a copy must be equal");
        assertEquals(point(0, 0, 0), point(0, 0, 0));
        assertEquals(point(-1.5, 2.5, -3.5), point(-1.5, 2.5, -3.5));
        assertNotEquals(point(1, 2, 3), point(9, 2, 3), "x must matter");
        assertNotEquals(point(1, 2, 3), point(1, 9, 3), "y must matter");
        assertNotEquals(point(1, 2, 3), point(1, 2, 9), "z must matter");
    }

    @Test
    void testEqualVectors() {
        assertEquals(vector(1, 2, 3), vector(1, 2, 3), "identical values must be equal");
        assertEquals(vector(1, 2, 3), new Vector(1, 2, 3).copy(), "a copy must be equal");
        assertNotEquals(vector(1, 2, 3), vector(9, 2, 3), "x must matter");
        assertNotEquals(vector(1, 2, 3), vector(1, 9, 3), "y must matter");
        assertNotEquals(vector(1, 2, 3), vector(1, 2, 9), "z must matter");
    }

    @Test
    void testSignedZerosAreEqual() {
        // Go's float == : 0.0 == -0.0 is true, on every component.
        assertEquals(point(P0, P0, P0), point(N0, P0, P0), "-0.0 on x must equal 0.0");
        assertEquals(point(P0, P0, P0), point(P0, N0, P0), "-0.0 on y must equal 0.0");
        assertEquals(point(P0, P0, P0), point(P0, P0, N0), "-0.0 on z must equal 0.0");
        assertEquals(point(N0, N0, N0), point(P0, P0, P0), "all-negative zero equals all-positive zero");
        assertEquals(point(1, N0, 3), point(1, P0, 3));

        assertEquals(vector(P0, P0, P0), vector(N0, P0, P0), "-0.0 on x must equal 0.0");
        assertEquals(vector(P0, P0, P0), vector(P0, N0, P0), "-0.0 on y must equal 0.0");
        assertEquals(vector(P0, P0, P0), vector(P0, P0, N0), "-0.0 on z must equal 0.0");
        assertEquals(vector(N0, N0, N0), vector(P0, P0, P0), "all-negative zero equals all-positive zero");
        assertEquals(vector(1, N0, 3), vector(1, P0, 3));
    }

    @Test
    void testSignedZerosHaveEqualHashCodes() {
        // Equal values must have equal hash codes, including the zero signs.
        assertEquals(point(P0, P0, P0).hashCode(), point(N0, P0, P0).hashCode(),
                "hash code of -0.0 on x must match 0.0");
        assertEquals(point(P0, P0, P0).hashCode(), point(P0, N0, P0).hashCode(),
                "hash code of -0.0 on y must match 0.0");
        assertEquals(point(P0, P0, P0).hashCode(), point(P0, P0, N0).hashCode(),
                "hash code of -0.0 on z must match 0.0");
        assertEquals(point(N0, N0, N0).hashCode(), point(P0, P0, P0).hashCode());

        assertEquals(vector(P0, P0, P0).hashCode(), vector(N0, P0, P0).hashCode(),
                "hash code of -0.0 on x must match 0.0");
        assertEquals(vector(P0, P0, P0).hashCode(), vector(P0, N0, P0).hashCode(),
                "hash code of -0.0 on y must match 0.0");
        assertEquals(vector(P0, P0, P0).hashCode(), vector(P0, P0, N0).hashCode(),
                "hash code of -0.0 on z must match 0.0");
        assertEquals(vector(N0, N0, N0).hashCode(), vector(P0, P0, P0).hashCode());
    }

    @Test
    void testEqualValuesHaveEqualHashCodes() {
        for (double[] c : new double[][] {{1, 2, 3}, {-1.5, 2.5, 0}, {0, 0, 0},
                {1e300, -1e-300, 5}, {Double.POSITIVE_INFINITY, 1, Double.NEGATIVE_INFINITY}}) {
            assertEquals(point(c[0], c[1], c[2]).hashCode(), point(c[0], c[1], c[2]).hashCode(),
                    "equal points must have equal hash codes");
            assertEquals(vector(c[0], c[1], c[2]).hashCode(), vector(c[0], c[1], c[2]).hashCode(),
                    "equal vectors must have equal hash codes");
            assertEquals(point(c[0], c[1], c[2]).hashCode(),
                    point(c[0], c[1], c[2]).copy().hashCode(),
                    "a copy must have the same hash code");
        }
    }

    @Test
    void testSubnormals() {
        // Subnormal components compare like any other value.
        double minSub = Double.longBitsToDouble(0x1L);
        double sub = Double.longBitsToDouble(0x10L);
        assertEquals(point(minSub, 2, 3), point(minSub, 2, 3), "equal subnormals must be equal");
        assertEquals(point(sub, 2, 3), point(sub, 2, 3));
        assertEquals(point(1, minSub, 3), point(1, minSub, 3));
        assertEquals(point(1, 2, minSub), point(1, 2, minSub));
        assertNotEquals(point(minSub, 2, 3), point(0, 2, 3), "a subnormal is not zero");
        assertNotEquals(point(1, sub, 3), point(1, 0, 3), "a subnormal is not zero");
        assertNotEquals(point(1, 2, minSub), point(1, 2, 0), "a subnormal is not zero");
        assertNotEquals(point(minSub, 2, 3), point(sub, 2, 3));

        assertEquals(vector(minSub, 2, 3), vector(minSub, 2, 3), "equal subnormals must be equal");
        assertNotEquals(vector(minSub, 2, 3), vector(0, 2, 3), "a subnormal is not zero");
        assertNotEquals(vector(1, 2, minSub), vector(1, 2, 0), "a subnormal is not zero");
        assertNotEquals(vector(1, 2, minSub), vector(1, 2, minSub * 2), "subnormal ulps matter");

        // Equal subnormal values must have equal hash codes.
        assertEquals(point(minSub, 2, 3).hashCode(), point(minSub, 2, 3).hashCode(),
                "equal subnormals must hash equally");
        assertEquals(point(minSub, 2, 3).hashCode(), point(minSub, 2, 3).copy().hashCode());
        assertEquals(vector(minSub, minSub, minSub).hashCode(),
                vector(minSub, minSub, minSub).hashCode());
        assertEquals(point(1, 2, sub).hashCode(), point(1, 2, sub).copy().hashCode());
    }

    @Test
    void testNaNEqualsNothing() {
        // Go's float == : NaN is not equal to anything, not even itself.
        Point nanX = point(NAN, 2, 3);
        assertNotEquals(nanX, point(NAN, 2, 3), "NaN on x must not be equal");
        assertNotEquals(nanX, nanX, "a point with NaN must not equal itself");
        Point nanY = point(1, NAN, 3);
        assertNotEquals(nanY, point(1, NAN, 3), "NaN on y must not be equal");
        assertNotEquals(nanY, nanY, "a point with NaN must not equal itself");
        Point nanZ = point(1, 2, NAN);
        assertNotEquals(nanZ, point(1, 2, NAN), "NaN on z must not be equal");
        assertNotEquals(nanZ, nanZ, "a point with NaN must not equal itself");
        assertNotEquals(point(1, 2, 3), nanX);

        Vector vNanX = vector(NAN, 2, 3);
        assertNotEquals(vNanX, vector(NAN, 2, 3), "NaN on x must not be equal");
        assertNotEquals(vNanX, vNanX, "a vector with NaN must not equal itself");
        Vector vNanY = vector(1, NAN, 3);
        assertNotEquals(vNanY, vector(1, NAN, 3), "NaN on y must not be equal");
        assertNotEquals(vNanY, vNanY, "a vector with NaN must not equal itself");
        Vector vNanZ = vector(1, 2, NAN);
        assertNotEquals(vNanZ, vector(1, 2, NAN), "NaN on z must not be equal");
        assertNotEquals(vNanZ, vNanZ, "a vector with NaN must not equal itself");

        // Different NaN bit patterns must not be equal either.
        Point payloadNan = point(Double.longBitsToDouble(0x7ff8000000001234L), 2, 3);
        assertNotEquals(payloadNan, point(NAN, 2, 3));
        assertNotEquals(payloadNan, payloadNan);
    }

    @Test
    void testNaNHashCodesAreUsable() {
        // NaN never equals anything, so any hash code is acceptable, but the
        // same NaN value must hash consistently.
        Point a = point(NAN, 2, 3);
        assertEquals(a.hashCode(), point(NAN, 2, 3).hashCode(),
                "the same value must hash consistently");
    }

    @Test
    void testPointNeverEqualsVectorOrNull() {
        Point p = point(1, 2, 3);
        Vector v = vector(1, 2, 3);
        assertNotEquals(p, v, "a point must not equal a vector");
        assertNotEquals(v, p, "a vector must not equal a point");
        assertFalse(p.equals(null), "a point must not equal null");
        assertFalse(v.equals(null), "a vector must not equal null");
        assertFalse(p.equals(Integer.valueOf(1)), "a point must not equal an unrelated object");
        assertFalse(point(NAN, 2, 3).equals(null), "a NaN point must not equal null either");
    }

    @Test
    void testEqualsIsConsistentWithCopy() {
        Point p = point(1.25, -2.5, 3.75);
        assertEquals(p, p.copy(), "a copy must be equal to the original");
        assertEquals(p.hashCode(), p.copy().hashCode(), "hash codes must match");

        Vector v = vector(1.25, -2.5, 3.75);
        assertEquals(v, v.copy(), "a copy must be equal to the original");
        assertEquals(v.hashCode(), v.copy().hashCode(), "hash codes must match");
    }
}

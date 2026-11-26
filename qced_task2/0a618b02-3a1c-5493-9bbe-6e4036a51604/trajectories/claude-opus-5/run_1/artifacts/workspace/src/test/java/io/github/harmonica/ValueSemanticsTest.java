package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertNotSame;

import org.junit.jupiter.api.Test;

/**
 * Tests that points, vectors and projectiles keep the value semantics of the Go structs they were
 * ported from: values are copied in and out, and two of them are equal exactly when Go's {@code ==}
 * would say so.
 */
class ValueSemanticsTest {

    private static final double DELTA_TIME = Spring.fps(60);

    @Test
    void pointCopyIsAnIndependentEqualValue() {
        Point point = new Point(1, 2, 3);
        Point copy = point.copy();

        assertEquals(point, copy, "a copy equals its original");
        assertNotSame(point, copy, "a copy is a new value");

        copy.x = 9;
        copy.y = 9;
        copy.z = 9;

        assertEquals(new Point(1, 2, 3), point, "the original is untouched");
    }

    @Test
    void vectorCopyIsAnIndependentEqualValue() {
        Vector vector = new Vector(1, 2, 3);
        Vector copy = vector.copy();

        assertEquals(vector, copy, "a copy equals its original");
        assertNotSame(vector, copy, "a copy is a new value");

        copy.x = 9;
        copy.y = 9;
        copy.z = 9;

        assertEquals(new Vector(1, 2, 3), vector, "the original is untouched");
    }

    @Test
    void projectileCopiesTheValuesItIsGiven() {
        Point position = new Point(1, 2, 3);
        Vector velocity = new Vector(4, 5, 6);
        Vector acceleration = new Vector(7, 8, 9);
        Projectile projectile = new Projectile(DELTA_TIME, position, velocity, acceleration);

        position.x = 100;
        position.y = 100;
        position.z = 100;
        velocity.x = 100;
        velocity.y = 100;
        velocity.z = 100;
        acceleration.x = 100;
        acceleration.y = 100;
        acceleration.z = 100;

        assertEquals(new Point(1, 2, 3), projectile.position(), "position");
        assertEquals(new Vector(4, 5, 6), projectile.velocity(), "velocity");
        assertEquals(new Vector(7, 8, 9), projectile.acceleration(), "acceleration");
    }

    @Test
    void projectileHandsOutCopies() {
        Projectile projectile = new Projectile(
                DELTA_TIME, new Point(1, 2, 3), new Vector(4, 5, 6), new Vector(7, 8, 9));

        Point updated = projectile.update();
        Point position = projectile.position();
        Vector velocity = projectile.velocity();
        Vector acceleration = projectile.acceleration();

        assertNotSame(position, projectile.position(), "every call returns a new position");
        assertNotSame(velocity, projectile.velocity(), "every call returns a new velocity");
        assertNotSame(acceleration, projectile.acceleration(), "every call returns a new acceleration");

        updated.x = 100;
        updated.y = 100;
        updated.z = 100;
        position.x = -100;
        position.y = -100;
        position.z = -100;
        velocity.x = 100;
        velocity.y = 100;
        velocity.z = 100;
        acceleration.x = 100;
        acceleration.y = 100;
        acceleration.z = 100;

        assertEquals(
                new Point(1 + 4 * DELTA_TIME, 2 + 5 * DELTA_TIME, 3 + 6 * DELTA_TIME),
                projectile.position(),
                "position");
        assertEquals(
                new Vector(4 + 7 * DELTA_TIME, 5 + 8 * DELTA_TIME, 6 + 9 * DELTA_TIME),
                projectile.velocity(),
                "velocity");
        assertEquals(new Vector(7, 8, 9), projectile.acceleration(), "acceleration");
    }

    @Test
    void twoProjectilesWithTheSameSetupRunTheSame() {
        Point position = new Point(0, 0, 0);
        Vector velocity = new Vector(5, 5, 0);
        Projectile one = new Projectile(DELTA_TIME, position, velocity, Projectile.TERMINAL_GRAVITY);
        Projectile two = new Projectile(DELTA_TIME, position, velocity, Projectile.TERMINAL_GRAVITY);

        for (int i = 0; i < 10; i++) {
            assertEquals(one.update(), two.update(), "step " + i);
        }
    }

    @Test
    void equalityComparesEveryAxis() {
        assertEquals(new Point(1, 2, 3), new Point(1, 2, 3));
        assertNotEquals(new Point(1, 2, 3), new Point(9, 2, 3), "x differs");
        assertNotEquals(new Point(1, 2, 3), new Point(1, 9, 3), "y differs");
        assertNotEquals(new Point(1, 2, 3), new Point(1, 2, 9), "z differs");

        assertEquals(new Vector(1, 2, 3), new Vector(1, 2, 3));
        assertNotEquals(new Vector(1, 2, 3), new Vector(9, 2, 3), "x differs");
        assertNotEquals(new Vector(1, 2, 3), new Vector(1, 9, 3), "y differs");
        assertNotEquals(new Vector(1, 2, 3), new Vector(1, 2, 9), "z differs");
    }

    @Test
    void equalValuesShareTheirHashCode() {
        assertEquals(new Point(1, 2.5, -3).hashCode(), new Point(1, 2.5, -3).hashCode(), "points");
        assertEquals(new Vector(1, 2.5, -3).hashCode(), new Vector(1, 2.5, -3).hashCode(), "vectors");
        assertEquals(new Point(0.0, 0.0, 0.0).hashCode(), new Point(-0.0, -0.0, -0.0).hashCode(), "zeros");
    }

    @Test
    void pointsAndVectorsAreDifferentKindsOfValue() {
        assertNotEquals(new Point(1, 2, 3), new Vector(1, 2, 3), "a point is not a vector");
        assertNotEquals(new Vector(1, 2, 3), new Point(1, 2, 3), "a vector is not a point");
        assertNotEquals(new Point(1, 2, 3), null, "a point is not null");
        assertNotEquals(new Vector(1, 2, 3), null, "a vector is not null");
        assertNotEquals(new Point(1, 2, 3), "{1 2 3}", "a point is not its text");
    }

    @Test
    void theTwoZerosAreEqualAndNaNIsNotEqualToItself() {
        assertEquals(new Point(0.0, 0.0, 0.0), new Point(-0.0, -0.0, -0.0), "Go compares zeros equal");
        assertEquals(new Vector(0.0, 0.0, 0.0), new Vector(-0.0, -0.0, -0.0), "Go compares zeros equal");

        Point nan = new Point(Double.NaN, 2, 3);
        assertNotEquals(nan, nan.copy(), "a NaN coordinate never compares equal");
        assertNotEquals(new Vector(1, Double.NaN, 3), new Vector(1, Double.NaN, 3), "nor does a NaN component");
    }

    @Test
    void infinitiesCompareEqual() {
        assertEquals(
                new Point(Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY, 0),
                new Point(Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY, 0));
        assertNotEquals(
                new Point(Double.POSITIVE_INFINITY, 0, 0), new Point(Double.NEGATIVE_INFINITY, 0, 0));
    }
}
